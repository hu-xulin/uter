package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"gorm.io/gorm"
)

const (
	BailianUpstreamSyncStatusKey = "BailianUpstreamSyncStatus"
	bailianChannelSyncStateKey   = model.BailianChannelSyncStateOptionKey
)

type BailianUpstreamSyncStatus struct {
	StartedAt   time.Time `json:"started_at"`
	FinishedAt  time.Time `json:"finished_at"`
	Success     bool      `json:"success"`
	State       string    `json:"state,omitempty"`
	FailedStep  string    `json:"failed_step,omitempty"`
	Models      int       `json:"models"`
	Channels    int       `json:"channels"`
	Written     int       `json:"written"`
	Scheduled   int       `json:"scheduled"`
	Repriced    int       `json:"repriced"`
	Reviews     int       `json:"reviews"`
	DueChannels int       `json:"due_channels"`
	Changes     int       `json:"changes"`
	Errors      []string  `json:"errors,omitempty"`
}

// BailianUpstreamSyncTask refreshes official model metadata and prices for
// Alibaba Model Studio channels. It never writes global model ratios.
func BailianUpstreamSyncTask() {
	for range time.NewTicker(time.Minute).C {
		AutoConfigureBailianPrices()
		if _, err := runBailianUpstreamSync(context.Background(), false, 0); err != nil {
			common.SysError(common.LogText("bailian upstream sync failed: %s", err.Error()))
		}
	}
}

// AutoConfigureBailianPrices refreshes catalog metadata and official data for
// the operator's selected models. It deliberately does not derive a sale
// price: the price rule saved in the create/edit pricing panel is the only
// automatic sale-price writer, applied in RunBailianUpstreamSync after the
// official/channel quotes change.
func AutoConfigureBailianPrices() {
	channels := bailianUpstreamChannels()
	// Rewrite stored prices from the saved snapshot once per process so a
	// catalog parser change (a newly supported unit, for example) reaches every
	// row without waiting for the next upstream pull.
	bailianSchemaReapply.Do(func() {
		for _, channel := range channels {
			reapplyBailianCatalogPricing(channel)
		}
	})
	for _, channel := range channels {
		// Pick up a pricing source change from the saved snapshot.
		reapplyBailianCatalogPricingIfStale(channel)
		if _, err := model.ClearAutoDerivedInternalExcept(channel.Id, UterBailianProviderID, channel.GetModels(), "bailian-"); err != nil {
			common.SysError(common.LogText("bailian stale auto price cleanup failed for channel %d: %s", channel.Id, err.Error()))
		}
	}
}

var bailianSchemaReapply sync.Once

// reapplyBailianCatalogPricing rewrites stored prices from the saved catalog
// snapshot. Operator prices survive because only catalog fields are written.
func reapplyBailianCatalogPricing(channel *model.Channel) {
	if channel == nil || channel.Id <= 0 {
		return
	}
	catalog := LoadBailianCatalogSnapshotForChannel(channel.Id)
	if catalog == nil || strings.TrimSpace(catalog.ChannelConfigFingerprint) == "" ||
		catalog.ChannelConfigFingerprint != model.ChannelConfigFingerprint(channel) {
		// Legacy/unbound snapshots and snapshots from a previous credential,
		// mapping or key-authorization set are never allowed to publish.
		return
	}
	catalog.ChannelID = channel.Id
	augmentBailianCatalogWithStoredModels(catalog, channel.Id)
	records := BailianPricingRecords(catalog, channel.GetModels(), channel.GetModelMapping())
	if len(records) == 0 {
		return
	}
	baseVersion, err := CaptureUterRoutePricingBase(channel.Id)
	if err != nil {
		common.SysError(common.LogText("bailian catalog reapply base capture failed for channel %d: %s", channel.Id, err.Error()))
		return
	}
	identityModels := BailianSeenChannelModels(catalog, channel.GetModels())
	identityCommit := func(tx *gorm.DB) (map[string]string, error) {
		// 与自动同步提交共用 id-space-aware 身份校验；settings 渠道必须
		// 从 channel_settings 读取，不能在 relay channels 表里查。
		live, err := model.GetChannelByIDForPricingInTx(tx, channel.Id, true)
		if err != nil {
			return nil, err
		}
		if live == nil {
			return nil, fmt.Errorf("channel %d not found for pricing identity", channel.Id)
		}
		if model.ChannelConfigFingerprint(live) != catalog.ChannelConfigFingerprint {
			return nil, errors.New("Bailian catalog snapshot belongs to a different channel configuration")
		}
		return nil, nil
	}
	if _, err := CommitAutomaticPricingVersionWithOptions(
		channel.Id,
		"bailian-catalog-reapply",
		automaticPricingVersionLabel("bailian-catalog", catalog.FetchedAt),
		baseVersion,
		records,
		identityModels,
		AutomaticPricingCommitOptions{IdentityCommit: identityCommit},
	); err != nil {
		common.SysError(common.LogText("bailian catalog reapply failed for channel %d: %s", channel.Id, err.Error()))
	}
}

// augmentBailianCatalogWithStoredModels keeps models the latest catalog no
// longer lists (but the channel still serves) priceable from their stored raw
// payload instead of leaving stale review reasons behind.
func augmentBailianCatalogWithStoredModels(catalog *BailianCatalog, channelID int) {
	known := make(map[string]bool, len(catalog.Models))
	for _, item := range catalog.Models {
		known[item.Model] = true
	}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return
	}
	for _, row := range rows {
		if known[row.ModelName] || strings.TrimSpace(row.OfficialPricing) == "" {
			continue
		}
		// A row older than the current snapshot may contain a quote that the
		// latest official page no longer publishes. Never resurrect stale prices.
		if !catalog.FetchedAt.IsZero() && row.FetchedAt < catalog.FetchedAt.Unix() {
			continue
		}
		var item BailianModel
		if err := common.UnmarshalJsonStr(row.OfficialPricing, &item); err != nil {
			continue
		}
		if strings.TrimSpace(item.Model) == "" {
			continue
		}
		catalog.Models = append(catalog.Models, item)
		known[item.Model] = true
		known[row.ModelName] = true
	}
}

// reapplyBailianCatalogPricingIfStale rewrites stored prices when they predate
// the current catalog source.
func reapplyBailianCatalogPricingIfStale(channel *model.Channel) {
	rows, err := model.ListChannelModelPricing(channel.Id)
	if err != nil {
		common.SysError(common.LogText("bailian auto pricing list failed for channel %d: %s", channel.Id, err.Error()))
		return
	}
	served := make(map[string]bool)
	for _, name := range channel.GetModels() {
		served[strings.TrimSpace(name)] = true
	}
	catalog := LoadBailianCatalogSnapshotForChannel(channel.Id)
	if catalog == nil || strings.TrimSpace(catalog.ChannelConfigFingerprint) == "" ||
		catalog.ChannelConfigFingerprint != model.ChannelConfigFingerprint(channel) {
		return
	}
	currentSource := bailianCatalogSource
	if catalog != nil && strings.TrimSpace(catalog.OfficialPricingSource) != "" {
		currentSource = catalog.OfficialPricingSource
	}
	for _, row := range rows {
		// Orphan rows outside the channel's model list are never rewritten, so
		// they must not keep triggering a reapply on every tick.
		if !served[row.ModelName] {
			continue
		}
		if strings.TrimSpace(row.NormalizedPricing) != "" &&
			row.PricingSource != currentSource && row.PricingSource != bailianCatalogSource {
			reapplyBailianCatalogPricing(channel)
			return
		}
	}
}

// bailianChannelConfigFingerprintStillCurrent checks the live persisted
// identity after network fetches; the commit transaction repeats this check
// atomically to close the final time-of-check/time-of-use window.
func bailianChannelConfigFingerprintStillCurrent(channelID int, expected string) bool {
	if channelID <= 0 || strings.TrimSpace(expected) == "" {
		return false
	}
	channel, err := model.GetChannelByIDForPricing(channelID, true)
	return err == nil && channel != nil && model.ChannelConfigFingerprint(channel) == expected
}

// RunBailianUpstreamSync forces a full sync when force is true.
func RunBailianUpstreamSync(ctx context.Context, force bool) (*BailianUpstreamSyncStatus, error) {
	return runBailianUpstreamSync(ctx, force, 0)
}

// RunBailianUpstreamSyncForChannel forces one immediate cycle for a single
// Bailian channel without touching other channels' cadences.
func RunBailianUpstreamSyncForChannel(ctx context.Context, channelID int) (*BailianUpstreamSyncStatus, error) {
	if channelID <= 0 {
		return nil, fmt.Errorf("channel id is required")
	}
	return runBailianUpstreamSync(ctx, true, channelID)
}

func runBailianUpstreamSync(ctx context.Context, force bool, channelID int) (*BailianUpstreamSyncStatus, error) {
	releaseLock, acquired, err := acquireUpstreamSyncLock(ctx, "bailian-upstream")
	if err != nil {
		return nil, err
	}
	if !acquired {
		return nil, fmt.Errorf("bailian upstream sync is running on another instance")
	}
	defer releaseLock()

	status := &BailianUpstreamSyncStatus{StartedAt: time.Now().UTC()}
	channels := bailianUpstreamChannels()
	if channelID > 0 {
		filtered := make([]*model.Channel, 0, 1)
		for _, channel := range channels {
			if channel.Id == channelID {
				filtered = append(filtered, channel)
				break
			}
		}
		if len(filtered) == 0 {
			return nil, fmt.Errorf("channel %d is not a Bailian channel", channelID)
		}
		channels = filtered
	}
	status.Channels = len(channels)
	now := time.Now().UTC()
	states := loadBailianChannelSyncState()
	due := make([]uterRouteDueChannel, 0, len(channels))
	for _, channel := range channels {
		schedule, explicit := ResolveChannelPricingSchedule(channel.Id)
		if !automaticChannelSyncAllowed(schedule, explicit, force, channelID) {
			continue
		}
		_, officialInterval, channelInterval := schedule.EffectiveIntervals()
		state := states.Channels[fmt.Sprintf("%d", channel.Id)]
		if !force && state.NextAttemptAt > now.Unix() {
			continue
		}
		item := uterRouteDueChannel{channel: channel, schedule: schedule}
		if force {
			item.officialDue, item.channelDue = true, true
		} else {
			item.officialDue = now.Unix()-state.OfficialSyncAt >= int64(officialInterval)*60
			item.channelDue = now.Unix()-state.ChannelSyncAt >= int64(channelInterval)*60
		}
		if item.anyDue() {
			due = append(due, item)
		}
	}
	status.DueChannels = len(due)
	if len(due) == 0 {
		status.Success = true
		status.State = BailianSyncStateSuccess
		status.FinishedAt = time.Now().UTC()
		saveBailianUpstreamSyncStatus(status)
		return status, nil
	}

	for _, item := range due {
		channel := item.channel
		channelKey := fmt.Sprintf("%d", channel.Id)
		state := states.Channels[channelKey]
		// §15.3：每条同步路径建立独立 run；配置快照在抓取前冻结。
		run, runErr := BeginPriceUpdateRun(channel, "bailian-upstream", map[bool]string{true: "manual", false: "interval"}[force && channelID > 0])
		if runErr != nil {
			status.Errors = append(status.Errors, fmt.Sprintf("channel %d: %v", channel.Id, runErr))
			continue
		}
		trackFailure := func(stage string, cause error) {
			if trackErr := MarkPriceUpdateRunFailure(run.RunID, stage, cause); trackErr != nil {
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d: run failure tracking: %v", channel.Id, trackErr))
			}
		}
		fail := func(err error) {
			trackFailure("FETCH_OR_VALIDATE", err)
			status.Errors = append(status.Errors, fmt.Sprintf("channel %d: %v", channel.Id, err))
			recordBailianSyncFailure(&state, now)
			RecordChannelSyncOutcome(channel.Id, UterBailianProviderID, now.Unix(), 0, 0, 0, 0, "", err,
				model.ChannelSyncTypeModels, model.ChannelSyncTypePrices)
			states.Channels[channelKey] = state
		}
		// An edit may have changed the key, workspace or model list while this
		// cycle was queued. Discard the stale task instead of letting it write
		// prices derived from authoritative data that no longer applies.
		if saved, ok := states.Identities[channelKey]; ok {
			current := bailianChannelFingerprintOf(channel)
			if saved != (bailianChannelFingerprint{}) && saved != current {
				trackFailure("STALE_SYNC", errors.New("stale sync skipped (key, endpoint or models changed)"))
				status.Errors = append(status.Errors, fmt.Sprintf(
					"channel %d: stale sync skipped (key, endpoint or models changed)", channel.Id,
				))
				continue
			}
		}
		// Capture before the upstream fetch so a stale task cannot publish
		// against a newer active version when it finally commits.
		baseVersion, baseErr := CaptureUterRoutePricingBase(channel.Id)
		if baseErr != nil {
			fail(baseErr)
			continue
		}
		if item.officialDue || item.channelDue {
			key, _, apiErr := channel.GetNextEnabledKey()
			if apiErr != nil {
				fail(fmt.Errorf("no enabled API key"))
				continue
			}
			catalog, fetchErr := FetchBailianCatalog(ctx, channel.GetBaseURL(), strings.TrimSpace(key))
			if fetchErr != nil {
				fail(fetchErr)
				continue
			}
			catalog.ChannelID = channel.Id
			catalog.Region = BailianRegionOf(channel.GetBaseURL())
			catalog.ChannelConfigFingerprint = model.ChannelConfigFingerprint(channel)
			if priceErr := ApplyBailianOfficialPricingPage(ctx, catalog); priceErr != nil {
				fail(priceErr)
				continue
			}
			catalog.ReferencePrice = NormalizeBailianPrices(catalog)
			seenModels := BailianSeenChannelModels(catalog, channel.GetModels())
			previous := LoadBailianCatalogSnapshotForChannel(channel.Id)
			changes := bailianCatalogChanges(previous, catalog, channel.GetModels())
			status.Changes += len(changes)
			status.Models = len(catalog.Models)
			if !bailianChannelConfigFingerprintStillCurrent(channel.Id, catalog.ChannelConfigFingerprint) {
				fail(errors.New("Bailian channel configuration changed during catalog fetch"))
				continue
			}
			if _, applyErr := ApplyBailianCatalog(catalog, channel.GetModels()); applyErr != nil {
				fail(applyErr)
				continue
			}
			before := channelOfficialPriceSnapshot(channel.Id)
			records := BailianPricingRecords(catalog, channel.GetModels())
			// Second verification: re-fetch the Bailian catalog and its official
			// help-center page in a fresh context, then compare both official and
			// channel prices before anything is persisted.
			verified := VerifyAndFilterPricingRecords(context.Background(), channel.Id, records,
				func(vctx context.Context) ([]model.ChannelOfficialPricingRecord, error) {
					// Force a fresh help-center page so the official-price half
					// of the comparison is really against the website, not the
					// same TTL snapshot that produced the row under test.
					resetBailianOfficialPricingPageCache()
					fresh, err := FetchBailianCatalog(vctx, channel.GetBaseURL(), strings.TrimSpace(key))
					if err != nil {
						return nil, err
					}
					fresh.ChannelID = channel.Id
					fresh.Region = BailianRegionOf(channel.GetBaseURL())
					if err := ApplyBailianOfficialPricingPage(vctx, fresh); err != nil {
						return nil, err
					}
					fresh.ReferencePrice = NormalizeBailianPrices(fresh)
					return BailianPricingRecords(fresh, channel.GetModels(), channel.GetModelMapping()), nil
				})
			if len(verified) == 0 && len(records) > 0 {
				fail(fmt.Errorf("all %d Bailian price records failed second verification; nothing written", len(records)))
				continue
			}
			// Persist only the catalog whose official/channel quotes passed the
			// independent second verification. Saving before this point let the
			// periodic reapply path publish an unverified snapshot after a failed
			// verification run.
			if saveErr := SaveBailianCatalogSnapshot(catalog); saveErr != nil {
				fail(saveErr)
				continue
			}
			identityModels := seenModels
			if len(identityModels) == 0 {
				identityModels = channel.GetModels()
			}
			identityCommit := func(tx *gorm.DB) (map[string]string, error) {
				// 价格版本提交被 relay 与 channel_settings 两个 id 空间共用；
				// settings 渠道（>=ChannelSettingIDBase）不能在 relay channels
				// 表里查，否则身份校验必然 record not found 并使发布回滚。
				live, err := model.GetChannelByIDForPricingInTx(tx, channel.Id, true)
				if err != nil {
					return nil, err
				}
				if live == nil {
					return nil, fmt.Errorf("channel %d not found for pricing identity", channel.Id)
				}
				if model.ChannelConfigFingerprint(live) != catalog.ChannelConfigFingerprint {
					return nil, errors.New("Bailian channel configuration changed during pricing verification")
				}
				return nil, nil
			}
			written, recordErr := CommitAutomaticPricingVersionWithOptions(
				channel.Id,
				"bailian-upstream",
				automaticPricingVersionLabel("bailian-upstream", catalog.FetchedAt),
				baseVersion,
				verified,
				identityModels,
				AutomaticPricingCommitOptions{IdentityCommit: identityCommit, SourceRunID: run.RunID},
			)
			if recordErr != nil {
				fail(recordErr)
				continue
			}
			status.Written += written
			// CommitAutomaticPricingVersion 是唯一原子发布入口；成功后才登记 PUBLISHED。
			if trackErr := MarkPriceUpdatePublished(run.RunID); trackErr != nil {
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d: publish tracking: %v", channel.Id, trackErr))
			}
			if len(seenModels) > 0 {
				if _, _, _, lifecycleErr := model.ApplyChannelLifecycleSnapshot(
					channel.Id, seenModels, now.Unix(), model.ChannelModelMissingDisableThreshold,
				); lifecycleErr != nil {
					fail(lifecycleErr)
					continue
				}
			}
			// Only the models actually selected by the operator and whose
			// official/channel quote moved may be repriced. The sale price is
			// computed by the panel rule through the shared entry point.
			after := channelOfficialPriceSnapshot(channel.Id)
			changed := channelOfficialPriceChanged(before, after, channel.GetModels())
			repriced, repriceErr := repriceChangedChannel(channel.Id, changed, item.schedule)
			status.Repriced += repriced
			verifyResult, verifyErr := AutoVerifyChannelPricingWithContext(ctx, channel.Id)
			verifyFailure := ChannelPricingVerificationFailure(verifyResult, verifyErr)
			summary, _ := common.Marshal(map[string]any{
				"models": len(catalog.Models), "written": written,
				"changes": len(changes), "repriced": repriced,
				"verification": ChannelPricingVerificationSummary(verifyResult),
			})
			if repriceErr != nil {
				trackFailure("CALCULATE_PRICE", repriceErr)
				fail(repriceErr)
				if verifyFailure != nil {
					trackFailure("POST_PUBLISH_VERIFY", verifyFailure)
					fail(verifyFailure)
				}
				RecordChannelSyncOutcome(channel.Id, UterBailianProviderID, now.Unix(), len(catalog.Models), written, repriced, 0,
					string(summary), repriceErr, model.ChannelSyncTypeModels, model.ChannelSyncTypePrices)
				continue
			}
			if verifyFailure != nil {
				trackFailure("POST_PUBLISH_VERIFY", verifyFailure)
				fail(verifyFailure)
				RecordChannelSyncOutcome(channel.Id, UterBailianProviderID, now.Unix(), len(catalog.Models), written, repriced, 0,
					string(summary), verifyFailure, model.ChannelSyncTypeModels, model.ChannelSyncTypePrices)
				continue
			}
			RecordChannelSyncOutcome(channel.Id, UterBailianProviderID, now.Unix(), len(catalog.Models), written, repriced, 0,
				string(summary), nil, model.ChannelSyncTypeModels, model.ChannelSyncTypePrices)
			if trackErr := CompletePriceUpdateRun(run.RunID); trackErr != nil {
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d: completion tracking: %v", channel.Id, trackErr))
			}
			state.Failures = 0
			state.NextAttemptAt = 0
			if item.officialDue {
				state.OfficialSyncAt = now.Unix()
			}
			if item.channelDue {
				state.ChannelSyncAt = now.Unix()
			}
			states.Channels[channelKey] = state
			states.Identities[channelKey] = bailianChannelFingerprintOf(channel)
		}
	}
	saveBailianChannelSyncState(states)
	status.Success = len(status.Errors) == 0
	status.FinishedAt = time.Now().UTC()
	// A finished_at timestamp alone must never be read as success. The state
	// distinguishes full success from a partial write so the console cannot
	// report "Synced" after some channels failed.
	if status.Success {
		status.State = BailianSyncStateSuccess
	} else {
		status.State = BailianSyncStatePartialSuccess
		status.FailedStep = "upstream_channels"
	}
	saveBailianUpstreamSyncStatus(status)
	if !status.Success {
		return status, fmt.Errorf("bailian upstream sync completed with %d error(s)", len(status.Errors))
	}
	return status, nil
}

func recordBailianSyncFailure(state *uterRouteChannelSyncState, now time.Time) {
	state.Failures++
	backoff := time.Minute << min(state.Failures-1, 6)
	if backoff > time.Hour {
		backoff = time.Hour
	}
	state.NextAttemptAt = now.Add(backoff).Unix()
}

func bailianUpstreamChannels() []*model.Channel {
	channels, err := model.AllChannelsForPricingBackground(1000)
	if err != nil {
		return nil
	}
	out := make([]*model.Channel, 0)
	for _, channel := range channels {
		if channel == nil || channel.Status != 1 {
			continue
		}
		// Type 17 was reverted to upstream new-api semantics and must never
		// consume Bailian data, even when its base URL points at a workspace.
		if channel.Type == constant.ChannelTypeAli {
			continue
		}
		if _, _, ok := ParseBailianWorkspace(channel.GetBaseURL()); ok {
			out = append(out, channel)
		}
	}
	return out
}

// bailianChannelFingerprint binds a saved sync snapshot to the configuration
// that produced it. An in-flight sync that started before an edit must not
// overwrite a newer snapshot with stale prices. The API key is represented by
// an irreversible SHA-256 fingerprint only — this option is an ordinary,
// non-secret row and must never carry plaintext credentials.
type bailianChannelFingerprint struct {
	KeyFingerprint string `json:"key_fingerprint"`
	Base           string `json:"base"`
	Models         string `json:"models"`
}

func bailianChannelKeyFingerprint(key string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(key)))
	return hex.EncodeToString(sum[:])
}

func bailianChannelFingerprintOf(channel *model.Channel) bailianChannelFingerprint {
	if channel == nil {
		return bailianChannelFingerprint{}
	}
	return bailianChannelFingerprint{
		KeyFingerprint: bailianChannelKeyFingerprint(channel.Key),
		Base:           strings.TrimSpace(channel.GetBaseURL()),
		Models:         strings.TrimSpace(channel.Models),
	}
}

type bailianChannelSyncStateSetting struct {
	Channels   map[string]uterRouteChannelSyncState `json:"channels"`
	Identities map[string]bailianChannelFingerprint `json:"identities,omitempty"`
}

func loadBailianChannelSyncState() bailianChannelSyncStateSetting {
	setting := bailianChannelSyncStateSetting{
		Channels:   map[string]uterRouteChannelSyncState{},
		Identities: map[string]bailianChannelFingerprint{},
	}
	raw := strings.TrimSpace(common.GetOption(bailianChannelSyncStateKey))
	if raw != "" {
		_ = common.UnmarshalJsonStr(raw, &setting)
	}
	if setting.Channels == nil {
		setting.Channels = map[string]uterRouteChannelSyncState{}
	}
	if setting.Identities == nil {
		setting.Identities = map[string]bailianChannelFingerprint{}
	}
	return setting
}

func saveBailianChannelSyncState(setting bailianChannelSyncStateSetting) {
	raw, err := common.Marshal(setting)
	if err != nil {
		return
	}
	if err := model.UpdateOption(bailianChannelSyncStateKey, string(raw)); err != nil {
		common.SysError(common.LogText("persist bailian channel sync state failed: %v", err))
	}
}

func saveBailianUpstreamSyncStatus(status *BailianUpstreamSyncStatus) {
	raw, err := common.Marshal(status)
	if err != nil {
		return
	}
	if err := model.UpdateOption(BailianUpstreamSyncStatusKey, string(raw)); err != nil {
		common.SysError(common.LogText("persist bailian sync status failed: %v", err))
	}
}

// LoadBailianUpstreamSyncStatus returns the last scheduled/manual sync outcome.
func LoadBailianUpstreamSyncStatus() *BailianUpstreamSyncStatus {
	raw := strings.TrimSpace(common.GetOption(BailianUpstreamSyncStatusKey))
	if raw == "" {
		return nil
	}
	var status BailianUpstreamSyncStatus
	if err := common.Unmarshal([]byte(raw), &status); err != nil {
		return nil
	}
	return &status
}

// bailianCatalogChanges compares the normalized first tier of every model the
// channel serves. Missing absolute prices never become a numeric change.
func bailianCatalogChanges(previous, next *BailianCatalog, channelModels []string) []UpstreamPriceChange {
	if previous == nil || next == nil {
		return nil
	}
	oldPrices := bailianNormalizedPrices(previous, channelModels)
	newPrices := bailianNormalizedPrices(next, channelModels)
	now := time.Now().UTC()
	changes := make([]UpstreamPriceChange, 0)
	for name, current := range newPrices {
		before, ok := oldPrices[name]
		if !ok {
			continue
		}
		for _, field := range []string{"input", "output", "per_call"} {
			oldValue, newValue := before[field], current[field]
			if oldValue == nil || newValue == nil || *oldValue == *newValue {
				continue
			}
			oldCopy, newCopy := *oldValue, *newValue
			changes = append(changes, UpstreamPriceChange{
				ProviderID: UterBailianProviderID, ModelID: name, Kind: "price_changed",
				Field: field, Old: &oldCopy, New: &newCopy, DetectedAt: now,
			})
		}
	}
	return changes
}

// moneyFloatPtr converts a stored Money pointer into a float64 snapshot for
// change detection only. Billing never reads this value.
func moneyFloatPtr(value *model.Money) *float64 {
	if value == nil {
		return nil
	}
	f := value.Float64()
	return &f
}

func bailianNormalizedPrices(catalog *BailianCatalog, channelModels []string) map[string]map[string]*float64 {
	out := make(map[string]map[string]*float64)
	for _, record := range BailianPricingRecords(catalog, channelModels) {
		var normalized model.ChannelOfficialPricing
		if err := common.UnmarshalJsonStr(record.NormalizedPricing, &normalized); err != nil {
			continue
		}
		tiers := normalized.ChannelPriceTiers
		if len(tiers) == 0 && normalized.ChannelPrice != nil {
			tiers = []model.ChannelPricingTier{*normalized.ChannelPrice}
		}
		if len(tiers) == 0 {
			tiers = normalized.Tiers
		}
		if len(tiers) == 0 {
			continue
		}
		tier := tiers[0]
		out[record.ModelName] = map[string]*float64{
			"input":    moneyFloatPtr(tier.InputPerMillionUSD),
			"output":   moneyFloatPtr(tier.OutputPerMillionUSD),
			"per_call": moneyFloatPtr(tier.PerUnitUSD),
		}
	}
	return out
}
