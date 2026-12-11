package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// scheduledUterRoutePricingModels enforces the manual-selection boundary for
// scheduled refreshes. Creation/edit may bootstrap an empty channel model list;
// a recurring sync may not expand it behind the operator's back.
func scheduledUterRoutePricingModels(channel *model.Channel, allowBootstrap bool) ([]string, error) {
	if channel == nil {
		return nil, errors.New("channel is required for Uter Route pricing sync")
	}
	if len(channel.GetModels()) == 0 && !allowBootstrap {
		return nil, errors.New("no manually selected models for scheduled Uter Route pricing sync")
	}
	return channel.GetModels(), nil
}

// UterRouteUpstreamSyncStatusKey stores the last isolated-catalog run.
const UterRouteUpstreamSyncStatusKey = "UterRouteUpstreamSyncStatus"

// UterRouteUpstreamSyncStatus is operator-visible sync telemetry.
type UterRouteUpstreamSyncStatus struct {
	StartedAt   time.Time `json:"started_at"`
	FinishedAt  time.Time `json:"finished_at"`
	Success     bool      `json:"success"`
	Models      int       `json:"models"`
	Channels    int       `json:"channels"`
	Written     int       `json:"written"`
	Scheduled   int       `json:"scheduled"`
	Reviews     int       `json:"reviews"`
	DueChannels int       `json:"due_channels"`
	Changes     int       `json:"changes"`
	// Repriced counts models whose sale price was recalculated from the
	// channel's configured pricing rule after an official/channel price change.
	Repriced int      `json:"repriced"`
	Errors   []string `json:"errors,omitempty"`
}

var uterRouteUpstreamSyncMu sync.Mutex

// AcquireUterRouteUpstreamSyncProcessLock serializes the manual panel sync
// with the scheduled task. The distributed lock alone only excludes other
// instances; without this process lock both paths can read the same previous
// snapshot and write history/snapshot in an interleaved order.
func AcquireUterRouteUpstreamSyncProcessLock() (func(), bool) {
	if !uterRouteUpstreamSyncMu.TryLock() {
		return nil, false
	}
	return uterRouteUpstreamSyncMu.Unlock, true
}

// UterRouteUpstreamSyncTask polls the isolated catalog sync every minute;
// each channel is actually refreshed at its own model/official/channel
// cadence. It never writes global ModelRatio / ModelPrice / billing_expr.
func UterRouteUpstreamSyncTask() {
	for range time.NewTicker(1 * time.Minute).C {
		if _, err := runUterRouteUpstreamSync(context.Background(), false, 0, false, ""); err != nil {
			common.SysError(common.LogText("uterroute upstream sync failed: %s", err.Error()))
		}
	}
}

// RunUterRouteUpstreamSync forces a full isolated sync. The scheduled task
// uses runUterRouteUpstreamSync(ctx, false, 0) and respects the per-channel
// model/official/channel cadences.
func RunUterRouteUpstreamSync(ctx context.Context) (*UterRouteUpstreamSyncStatus, error) {
	return runUterRouteUpstreamSync(ctx, true, 0, false, "")
}

// RunUterRouteUpstreamSyncForChannel forces one immediate cycle for a single
// channel. A manual trigger must not pull cadences for unrelated channels.
func RunUterRouteUpstreamSyncForChannel(ctx context.Context, channelID int) (*UterRouteUpstreamSyncStatus, error) {
	return RunUterRouteUpstreamSyncForChannelWithGroup(ctx, channelID, "")
}

// RunUterRouteUpstreamSyncForChannelWithGroup is the operator group-switch
// entry. The validated group is used to derive prices and is committed in the
// same transaction as the price rows, so a failed write leaves the old group.
func RunUterRouteUpstreamSyncForChannelWithGroup(ctx context.Context, channelID int, group string) (*UterRouteUpstreamSyncStatus, error) {
	if channelID <= 0 {
		return nil, fmt.Errorf("channel id is required")
	}
	return runUterRouteUpstreamSync(ctx, true, channelID, false, group)
}

// RunUterRouteBootstrapSyncForChannel is the create-wizard boundary. A draft
// has no operator-selected model list yet, so the dedicated Uter Route writer
// may adopt the authorized catalogue once. It still uses the same isolated
// snapshot, version CAS and identity checks as every other Uter Route write.
func RunUterRouteBootstrapSyncForChannel(ctx context.Context, channelID int) (*UterRouteUpstreamSyncStatus, error) {
	return RunUterRouteBootstrapSyncForChannelWithGroup(ctx, channelID, "")
}

// RunUterRouteBootstrapSyncForChannelWithGroup binds the create-wizard group
// switch to the same atomic version commit as the initial catalogue rows.
func RunUterRouteBootstrapSyncForChannelWithGroup(ctx context.Context, channelID int, group string) (*UterRouteUpstreamSyncStatus, error) {
	if channelID <= 0 {
		return nil, fmt.Errorf("channel id is required")
	}
	return runUterRouteUpstreamSync(ctx, true, channelID, true, group)
}

type uterRouteChannelSyncState struct {
	OfficialSyncAt int64 `json:"official_sync_at"`
	ChannelSyncAt  int64 `json:"channel_sync_at"`
	Failures       int   `json:"failures,omitempty"`
	NextAttemptAt  int64 `json:"next_attempt_at,omitempty"`
}

type uterRouteChannelSyncStateSetting struct {
	Channels map[string]uterRouteChannelSyncState `json:"channels"`
}

const uterRouteChannelSyncStateKey = model.UterRouteChannelSyncStateOptionKey

type uterRouteDueChannel struct {
	channel     *model.Channel
	schedule    ChannelPricingSchedule
	officialDue bool
	channelDue  bool
}

func (d uterRouteDueChannel) anyDue() bool {
	return d.officialDue || d.channelDue
}

func loadUterRouteChannelSyncState() uterRouteChannelSyncStateSetting {
	setting := uterRouteChannelSyncStateSetting{Channels: map[string]uterRouteChannelSyncState{}}
	raw := strings.TrimSpace(common.GetOption(uterRouteChannelSyncStateKey))
	if raw != "" {
		_ = common.UnmarshalJsonStr(raw, &setting)
	}
	if setting.Channels == nil {
		setting.Channels = map[string]uterRouteChannelSyncState{}
	}
	return setting
}

func saveUterRouteChannelSyncState(setting uterRouteChannelSyncStateSetting) {
	raw, err := common.Marshal(setting)
	if err != nil {
		return
	}
	if err := model.UpdateOption(uterRouteChannelSyncStateKey, string(raw)); err != nil {
		common.SysError(common.LogText("persist uterroute channel sync state failed: %v", err))
	}
}

const maxUterRouteSyncBackoffMinutes = 60

// advanceUterRouteChannelSyncState writes the failure counter and next attempt
// that the scheduler already reads. Without it a broken channel retries every
// minute forever and the sync status cannot explain the repeated attempts.
func advanceUterRouteChannelSyncState(state *uterRouteChannelSyncState, succeeded bool, now time.Time) {
	if state == nil {
		return
	}
	if succeeded {
		state.Failures = 0
		state.NextAttemptAt = 0
		return
	}
	state.Failures++
	backoff := state.Failures
	if backoff > maxUterRouteSyncBackoffMinutes {
		backoff = maxUterRouteSyncBackoffMinutes
	}
	state.NextAttemptAt = now.Add(time.Duration(backoff) * time.Minute).Unix()
}

func runUterRouteUpstreamSync(ctx context.Context, force bool, channelID int, allowBootstrap bool, requestedGroup string) (*UterRouteUpstreamSyncStatus, error) {
	if allowBootstrap && channelID > 0 {
		channel, err := model.GetChannelByIDForPricing(channelID, true)
		if err != nil {
			return nil, err
		}
		if channel == nil || channel.Type != constant.ChannelTypeUterRoute {
			return nil, fmt.Errorf("channel %d is not an Uter Route channel", channelID)
		}
	}
	if !uterRouteUpstreamSyncMu.TryLock() {
		return nil, fmt.Errorf("uterroute upstream sync is already running")
	}
	defer uterRouteUpstreamSyncMu.Unlock()

	releaseLock, acquired, err := AcquireUterRouteUpstreamSyncLock(ctx)
	if err != nil {
		return nil, err
	}
	if !acquired {
		return nil, fmt.Errorf("uterroute upstream sync is running on another instance")
	}
	defer releaseLock()

	status := &UterRouteUpstreamSyncStatus{StartedAt: time.Now().UTC()}
	channels, err := uterRouteUpstreamChannels(allowBootstrap)
	if err != nil {
		status.FinishedAt = time.Now().UTC()
		status.Errors = append(status.Errors, err.Error())
		saveUterRouteUpstreamSyncStatus(status)
		return status, err
	}
	if channelID > 0 {
		filtered := make([]*model.Channel, 0, 1)
		for _, channel := range channels {
			if channel.Id == channelID {
				filtered = append(filtered, channel)
				break
			}
		}
		if len(filtered) == 0 {
			return nil, fmt.Errorf("channel %d is not an Uter Route channel", channelID)
		}
		channels = filtered
	}
	status.Channels = len(channels)
	if len(channels) == 0 {
		status.Success = true
		status.FinishedAt = time.Now().UTC()
		saveUterRouteUpstreamSyncStatus(status)
		return status, nil
	}

	now := time.Now().UTC()
	states := loadUterRouteChannelSyncState()
	dueChannels := make([]uterRouteDueChannel, 0, len(channels))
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
		due := uterRouteDueChannel{channel: channel, schedule: schedule}
		if force {
			due.officialDue, due.channelDue = true, true
		} else {
			due.officialDue = now.Unix()-state.OfficialSyncAt >= int64(officialInterval)*60
			due.channelDue = now.Unix()-state.ChannelSyncAt >= int64(channelInterval)*60
		}
		if due.anyDue() {
			dueChannels = append(dueChannels, due)
		}
	}
	status.DueChannels = len(dueChannels)
	if len(dueChannels) == 0 {
		status.Success = true
		status.FinishedAt = time.Now().UTC()
		saveUterRouteUpstreamSyncStatus(status)
		return status, nil
	}

	// §15.3：为每条 Uter Route 渠道建立独立 run 并冻结配置快照。
	// run 建立失败的渠道必须从本轮剔除，禁止无快照参与发布。
	runs := make(map[int]*model.PriceUpdateRun, len(dueChannels))
	tracked := make([]uterRouteDueChannel, 0, len(dueChannels))
	trackFailure := func(channelID int, stage string, cause error) {
		run := runs[channelID]
		if run == nil {
			return
		}
		if trackErr := MarkPriceUpdateRunFailure(run.RunID, stage, cause); trackErr != nil {
			status.Errors = append(status.Errors, fmt.Sprintf("channel %d: run failure tracking: %v", channelID, trackErr))
		}
	}
	failAllRuns := func(stage string, cause error) {
		for channelID := range runs {
			trackFailure(channelID, stage, cause)
		}
	}
	for _, due := range dueChannels {
		run, runErr := BeginPriceUpdateRun(due.channel, "uterroute-upstream", map[bool]string{true: "manual", false: "interval"}[force && channelID > 0])
		if runErr != nil {
			status.Errors = append(status.Errors, fmt.Sprintf("channel %d: %v", due.channel.Id, runErr))
			continue
		}
		runs[due.channel.Id] = run
		tracked = append(tracked, due)
	}
	dueChannels = tracked
	status.DueChannels = len(dueChannels)
	if len(dueChannels) == 0 {
		status.FinishedAt = time.Now().UTC()
		saveUterRouteUpstreamSyncStatus(status)
		return status, fmt.Errorf("uterroute upstream sync completed with %d error(s)", len(status.Errors))
	}

	// Capture each channel's durable active version at TASK START, before the
	// network fetch below. This is the base the candidate is prepared against:
	// reading it at commit time would let a slow task that fetched an old
	// catalogue pass the CAS using a fast task's newer version as its base.
	pricingBases := make(map[int]string, len(dueChannels))
	channelIdentity := make(map[int]string, len(dueChannels))
	baseReady := make([]uterRouteDueChannel, 0, len(dueChannels))
	for _, due := range dueChannels {
		channelIdentity[due.channel.Id] = model.ChannelConfigFingerprint(due.channel)
		base, baseErr := CaptureUterRoutePricingBase(due.channel.Id)
		if baseErr != nil {
			trackFailure(due.channel.Id, "LOAD_SCOPE", baseErr)
			status.Errors = append(status.Errors, fmt.Sprintf("channel %d: %v", due.channel.Id, baseErr))
			stateKey := fmt.Sprintf("%d", due.channel.Id)
			state := states.Channels[stateKey]
			advanceUterRouteChannelSyncState(&state, false, now)
			states.Channels[stateKey] = state
			RecordChannelSyncOutcome(due.channel.Id, "uterroute", now.Unix(), 0, 0, 0, 0, "", baseErr, model.ChannelSyncTypePrices)
			continue
		}
		pricingBases[due.channel.Id] = base
		baseReady = append(baseReady, due)
	}
	dueChannels = baseReady
	status.DueChannels = len(dueChannels)
	if len(dueChannels) == 0 {
		saveUterRouteChannelSyncState(states)
		status.FinishedAt = time.Now().UTC()
		status.Success = len(status.Errors) == 0
		saveUterRouteUpstreamSyncStatus(status)
		return status, errors.New("no Uter Route channel had a valid pricing base")
	}

	snapshot, err := FetchUterRouteUpstream(ctx, "")
	if err != nil {
		failAllRuns("FETCH_SOURCE", err)
		status.FinishedAt = time.Now().UTC()
		status.Errors = append(status.Errors, err.Error())
		saveUterRouteUpstreamSyncStatus(status)
		return status, err
	}
	status.Models = len(snapshot.Models)

	// 保真镜像门禁：在二次校验与任何写库之前执行，失败整批 fail-closed。
	gate := ValidateUterRouteMirror(snapshot)
	if !gate.OK {
		gateErr := fmt.Errorf("uterroute mirror gate failed: %s", UterRouteMirrorFailureText(gate))
		failAllRuns("VALIDATE_MIRROR", gateErr)
		status.Errors = append(status.Errors, gateErr.Error())
		status.FinishedAt = time.Now().UTC()
		saveUterRouteUpstreamSyncStatus(status)
		return status, gateErr
	}

	var changes []UpstreamPriceChange
	previous := LoadUterRouteUpstreamSnapshot()
	if previous != nil {
		changes = DiffUterRouteUpstream(previous, snapshot)
		changes = append(changes, diffUterRouteRawFields(previous, snapshot, changes)...)
		status.Changes = len(changes)
	}
	// Persist the snapshot and its audited history in one transaction: a
	// partial write used to either hide these changes forever or re-emit them
	// against the stale snapshot on the next diff.
	if err := CommitUterRouteSnapshotAndHistory(snapshot, changes); err != nil {
		failAllRuns("VALIDATE_EVIDENCE", err)
		status.Errors = append(status.Errors, err.Error())
		status.FinishedAt = time.Now().UTC()
		saveUterRouteUpstreamSyncStatus(status)
		return status, err
	}

	written := 0
	for _, due := range dueChannels {
		channel := due.channel
		pruneHiddenUterRouteModels(channel, snapshot.ExcludedModels)
		state := states.Channels[fmt.Sprintf("%d", channel.Id)]
		if due.officialDue || due.channelDue {
			// A scheduled refresh is not allowed to bootstrap the model list.
			// Only the creation/edit step may write an initial list when the
			// operator has not chosen models yet.
			manualModels, modelsErr := UterRouteMirrorPricingModels(snapshot, channel, allowBootstrap)
			if modelsErr != nil {
				trackFailure(channel.Id, "LOAD_SCOPE", modelsErr)
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d: %v", channel.Id, modelsErr))
				RecordChannelSyncOutcome(channel.Id, "uterroute", now.Unix(), 0, 0, 0, 0, "", modelsErr, model.ChannelSyncTypePrices)
				advanceUterRouteChannelSyncState(&state, false, now)
				states.Channels[fmt.Sprintf("%d", channel.Id)] = state
				continue
			}
			// A controller-supplied group is already validated against the live
			// catalogue. It stays a candidate until the version commit succeeds,
			// so a failed price write leaves the previous group in place.
			selectedGroup := strings.TrimSpace(requestedGroup)
			if selectedGroup == "" {
				selectedGroup = GetUterRouteDiscountGroup(channel.Id)
			}
			// Batch redirects replace the channel's model list with request
			// aliases. Price rows must be keyed by those aliases or the pricing
			// panel reports every redirected model as unavailable.
			records, recordErr := UterRouteChannelPricingRecordsForAllGroupsWithMapping(
				snapshot, channel.Id, manualModels, selectedGroup,
				channel.GetModelMapping(),
			)
			if recordErr != nil {
				trackFailure(channel.Id, "NORMALIZE", recordErr)
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d: %v", channel.Id, recordErr))
				RecordChannelSyncOutcome(channel.Id, "uterroute", now.Unix(), 0, 0, 0, 0, "", recordErr, model.ChannelSyncTypePrices)
				advanceUterRouteChannelSyncState(&state, false, now)
				states.Channels[fmt.Sprintf("%d", channel.Id)] = state
				continue
			}
			// Keep the fetched internal price on the records. The commit below
			// validates the candidate version with buildVersionChecks, which
			// requires every non-review row to carry a sale price (sale_price
			// gate). Stripping InternalPricing here made that gate fail for
			// every Uter Route channel and aborted the sync before the reprice
			// step, so automatic updates never applied the operator's rule.
			// UpsertChannelOfficialPricing already protects operator/batch
			// prices via PricingOwner (replaceable=false), so a quote-derived
			// price can never overwrite a hand-edited or batch-configured sale
			// price. The reprice step below remains the authoritative writer
			// for channels whose official/channel price actually changed.
			before := channelOfficialPriceSnapshot(channel.Id)
			// Second verification before any price is persisted: re-fetch the
			// upstream in a brand-new context so operation-level caches cannot
			// return the very snapshot we are trying to verify. Both official and
			// channel prices must agree across the two independent fetches; a
			// rejected row never reaches the sale-price path.
			verified := VerifyAndFilterPricingRecords(context.Background(), channel.Id, records,
				func(vctx context.Context) ([]model.ChannelOfficialPricingRecord, error) {
					fresh, err := FetchUterRouteUpstream(vctx, channel.GetBaseURL())
					if err != nil {
						return nil, err
					}
					return UterRouteChannelPricingRecordsForAllGroupsWithMapping(
						fresh, channel.Id, manualModels,
						selectedGroup, channel.GetModelMapping(),
					)
				})
			if len(verified) == 0 && len(records) > 0 {
				verifyErr := errors.New("all Uter Route price records failed second verification; nothing written")
				trackFailure(channel.Id, "VALIDATE_EVIDENCE", verifyErr)
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d: %v", channel.Id, verifyErr))
				RecordChannelSyncOutcome(channel.Id, "uterroute", now.Unix(), len(records), 0, 0, 0, "", verifyErr, model.ChannelSyncTypePrices)
				advanceUterRouteChannelSyncState(&state, false, now)
				states.Channels[fmt.Sprintf("%d", channel.Id)] = state
				continue
			}
			records = verified
			// P0-01: CommitUterRoutePricingVersion is the SINGLE price-row
			// writer. There is deliberately no upsert before it. A bare upsert
			// here would overwrite the active price rows before the version
			// gates/CAS ran, so a rejected candidate could not be rolled back
			// and "keep the old version on failure" would be false. The version
			// transaction writes price rows, ACTIVE state and the catalogue
			// binding together (see ActivatePricingVersion).
			// The scheduled task commits through the same pricing version
			// state machine as the manual sync. A failed candidate is recorded
			// as FAILED and leaves the active version untouched.
			var extraOptions map[string]string
			if strings.TrimSpace(requestedGroup) != "" {
				groupOptions, groupOptErr := UterRouteDiscountGroupOptionValue(channel.Id, selectedGroup)
				if groupOptErr != nil {
					trackFailure(channel.Id, "LOAD_SCOPE", groupOptErr)
					status.Errors = append(status.Errors,
						fmt.Sprintf("channel %d discount group option: %v", channel.Id, groupOptErr))
					advanceUterRouteChannelSyncState(&state, false, now)
					states.Channels[fmt.Sprintf("%d", channel.Id)] = state
					continue
				}
				extraOptions = groupOptions
			}
			if versionErr := CommitUterRoutePricingVersionWithIdentity(
				channel.Id, snapshot, records, pricingBases[channel.Id], extraOptions, channelIdentity[channel.Id], runs[channel.Id].RunID,
			); versionErr != nil {
				trackFailure(channel.Id, "PUBLISH", versionErr)
				status.Errors = append(status.Errors,
					fmt.Sprintf("channel %d pricing version: %v", channel.Id, versionErr))
				RecordChannelSyncOutcome(channel.Id, "uterroute", now.Unix(), len(records), 0, 0, 0, "", versionErr, model.ChannelSyncTypePrices)
				advanceUterRouteChannelSyncState(&state, false, now)
				states.Channels[fmt.Sprintf("%d", channel.Id)] = state
				continue
			}
			written += len(records)
			// CommitUterRoutePricingVersion 是唯一原子发布入口；成功后登记 PUBLISHED。
			if trackErr := MarkPriceUpdatePublished(runs[channel.Id].RunID); trackErr != nil {
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d: publish tracking: %v", channel.Id, trackErr))
			}
			// An official or channel price change must flow through to the sale
			// price using the rule configured in the pricing step. Only the
			// models whose reference price actually moved are repriced, and the
			// rule never overwrites a hand-edited price.
			after := channelOfficialPriceSnapshot(channel.Id)
			changed := channelOfficialPriceChanged(before, after, channel.GetModels())
			// Second line of defence: UterRoute official prices are exempt from
			// the strict sale-price cross-check, so an abnormal upstream unit
			// price needs a drift alert + human confirmation before the
			// scheduled rule may apply it.
			driftReviews, driftErr := UterRouteMirrorDriftReviews(
				previous, snapshot, channel.Id, channel.GetModels(),
				channel.GetModelMapping(), due.schedule.ThresholdPercent,
			)
			if driftErr != nil {
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d drift review: %v", channel.Id, driftErr))
			}
			if driftReviews > 0 {
				status.Reviews += driftReviews
			}
			repriceSchedule, _ := UterRouteMirrorRepriceSchedule(channel.Id, due.schedule)
			repriced, repriceErr := repriceChangedChannel(channel.Id, changed, repriceSchedule)
			status.Repriced += repriced
			verifyResult, verifyErr := AutoVerifyChannelPricingWithContext(ctx, channel.Id)
			verifyFailure := ChannelPricingVerificationFailure(verifyResult, verifyErr)
			if repriceErr != nil {
				trackFailure(channel.Id, "CALCULATE_PRICE", repriceErr)
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d: %v", channel.Id, repriceErr))
				if verifyFailure != nil {
					status.Errors = append(status.Errors, fmt.Sprintf("channel %d verification: %v", channel.Id, verifyFailure))
				}
				RecordChannelSyncOutcome(channel.Id, "uterroute", now.Unix(), len(records), len(records), repriced, driftReviews, "", repriceErr, model.ChannelSyncTypePrices)
				advanceUterRouteChannelSyncState(&state, false, now)
				states.Channels[fmt.Sprintf("%d", channel.Id)] = state
				continue
			}
			if verifyFailure != nil {
				trackFailure(channel.Id, "POST_PUBLISH_VERIFY", verifyFailure)
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d verification: %v", channel.Id, verifyFailure))
				RecordChannelSyncOutcome(channel.Id, "uterroute", now.Unix(), len(records), len(records), repriced, driftReviews, "", verifyFailure, model.ChannelSyncTypePrices)
				advanceUterRouteChannelSyncState(&state, false, now)
				states.Channels[fmt.Sprintf("%d", channel.Id)] = state
				continue
			}
			// A degraded (PARTIAL/SKIPPED) verification is recorded in the sync
			// summary so the console cannot read a normal sync as fully verified.
			verifySummary := ChannelPricingVerificationSummary(verifyResult)
			RecordChannelSyncOutcome(channel.Id, "uterroute", now.Unix(), len(records), len(records), repriced, driftReviews, verifySummary, nil, model.ChannelSyncTypePrices)
			if trackErr := CompletePriceUpdateRun(runs[channel.Id].RunID); trackErr != nil {
				status.Errors = append(status.Errors, fmt.Sprintf("channel %d: completion tracking: %v", channel.Id, trackErr))
			}
			if due.officialDue {
				state.OfficialSyncAt = now.Unix()
			}
			if due.channelDue {
				state.ChannelSyncAt = now.Unix()
			}
			advanceUterRouteChannelSyncState(&state, true, now)
		}
		states.Channels[fmt.Sprintf("%d", channel.Id)] = state
	}
	saveUterRouteChannelSyncState(states)
	status.Written = written
	status.Success = len(status.Errors) == 0
	status.FinishedAt = time.Now().UTC()
	saveUterRouteUpstreamSyncStatus(status)
	if !status.Success {
		return status, fmt.Errorf("uterroute upstream sync completed with %d error(s)", len(status.Errors))
	}
	// 价格落库成功后触发后置元数据/描述补全钩子。此前该钩子只被定义、
	// 从未被任何同步路径调用（controller/model_desc_sync.go 的 init 注册了
	// 实现却始终空转），导致上游新增、官方目录里没有的模型在 models 表
	// 无记录、定价页卡片长期显示「暂无描述」。钩子异步且不阻塞本同步，
	// 只补描述文本与元数据行，不碰任何价格；LLM 补描述仍受管理员开关
	// ModelDescriptionGenerateEnabled 约束。
	if len(snapshot.Models) > 0 {
		metas := make([]SyncedModelMeta, 0, len(snapshot.Models))
		for _, item := range snapshot.Models {
			name := strings.TrimSpace(item.ModelName)
			if name == "" {
				continue
			}
			metas = append(metas, SyncedModelMeta{
				Name:       name,
				VendorName: strings.TrimSpace(item.VendorName),
			})
		}
		runPricingPostSyncHook(metas)
	}
	return status, nil
}

func uterRouteUpstreamChannels(includeDrafts bool) ([]*model.Channel, error) {
	channels, err := model.AllChannelsForPricingBackground(1000)
	if err != nil {
		return nil, err
	}
	out := make([]*model.Channel, 0)
	for _, channel := range channels {
		if channel == nil {
			continue
		}
		if !includeDrafts && channel.Status != 1 {
			continue
		}
		if IsUterRouteHost(channel.GetBaseURL()) {
			out = append(out, channel)
		}
	}
	return out, nil
}

func saveUterRouteUpstreamSyncStatus(status *UterRouteUpstreamSyncStatus) {
	raw, err := common.Marshal(status)
	if err != nil {
		common.SysError(common.LogText("marshal uterroute upstream sync status failed: %v", err))
		return
	}
	if err := model.UpdateOption(UterRouteUpstreamSyncStatusKey, string(raw)); err != nil {
		common.SysError(common.LogText("persist uterroute upstream sync status failed: %v", err))
	}
}

// LoadUterRouteUpstreamSyncStatus returns the last isolated sync status.
func LoadUterRouteUpstreamSyncStatus() *UterRouteUpstreamSyncStatus {
	raw := strings.TrimSpace(common.GetOption(UterRouteUpstreamSyncStatusKey))
	if raw == "" {
		return nil
	}
	var status UterRouteUpstreamSyncStatus
	if err := common.Unmarshal([]byte(raw), &status); err != nil {
		return nil
	}
	return &status
}

// channelOfficialPricePoint is the per-model reference used to decide whether
// an upstream sync actually changed a price. Both the undiscounted official
// tier and the discounted channel tier are captured, so a change in either the
// official price or the channel quote triggers a sale-price recalculation.
type channelOfficialPricePoint struct {
	official    float64
	channel     float64
	fingerprint string
}

// channelOfficialPriceFingerprint serializes the full official and channel
// tiers. Comparing only the primary input amount misses upstream changes to
// completion/cache/cache-write coefficients, which change the charged total
// without moving the headline price.
func channelOfficialPriceFingerprint(official, channel *model.ChannelPricingTier) string {
	encoded, err := common.Marshal([]any{official, channel})
	if err != nil {
		return ""
	}
	return string(encoded)
}

// channelOfficialPriceFingerprintFull serializes the complete official and
// channel quote that drives sale-price computation. Upstream channel prices
// frequently arrive as multiple ChannelPriceTiers (tiered/阶梯报价) rather
// than a single ChannelPrice, and a discount ratio can also change the charged
// amount. Comparing only ChannelPrice (as channelOfficialPriceFingerprint does)
// makes a tiers-only upstream change invisible to change detection, so the
// configured batch rule never reprices and the plaza keeps showing a stale
// sale price and discount. This full fingerprint is used by the sync snapshot
// to close that gap.
func channelOfficialPriceFingerprintFull(view model.ChannelOfficialPricing) string {
	// Include every field that can change a billable quote or its source
	// contract. Fetch timestamps and display-only review prose are excluded so
	// an unchanged upstream price does not trigger a needless sale-price write.
	encoded, err := common.Marshal(struct {
		Currency           string                          `json:"currency,omitempty"`
		SourceCurrency     string                          `json:"source_currency,omitempty"`
		NormalizedCurrency string                          `json:"normalized_currency,omitempty"`
		CurrencyInferred   bool                            `json:"currency_inferred,omitempty"`
		FXRateToUSD        float64                         `json:"fx_rate_to_usd,omitempty"`
		FXSource           string                          `json:"fx_source,omitempty"`
		FXTimestamp        int64                           `json:"fx_timestamp,omitempty"`
		Unit               string                          `json:"unit,omitempty"`
		Tiers              []model.ChannelPricingTier      `json:"tiers,omitempty"`
		BillingMode        string                          `json:"billing_mode,omitempty"`
		BillingExpr        string                          `json:"billing_expr,omitempty"`
		ExpressionHash     string                          `json:"expression_hash,omitempty"`
		ExpressionStatus   string                          `json:"expression_status,omitempty"`
		PriceKind          string                          `json:"price_kind,omitempty"`
		ChannelPrice       *model.ChannelPricingTier       `json:"channel_price,omitempty"`
		ChannelTiers       []model.ChannelPricingTier      `json:"channel_tiers,omitempty"`
		ComponentPrices    []model.ChannelPricingComponent `json:"component_prices,omitempty"`
		RatioBasis         *model.ChannelRatioBasis        `json:"ratio_basis,omitempty"`
		DiscountGroup      string                          `json:"discount_group,omitempty"`
		DiscountModelGroup string                          `json:"discount_model_group,omitempty"`
		DiscountRatio      *float64                        `json:"discount_ratio,omitempty"`
		UpstreamGroupRatio *float64                        `json:"upstream_group_ratio,omitempty"`
		EffectiveFrom      int64                           `json:"effective_from,omitempty"`
		EffectiveUntil     int64                           `json:"effective_until,omitempty"`
		Source             string                          `json:"source,omitempty"`
		SourceURL          string                          `json:"source_url,omitempty"`
		Derivation         string                          `json:"derivation,omitempty"`
		NeedsReview        bool                            `json:"needs_review,omitempty"`
		// RawUpstreamCanonical 只纳入 xxapi 系的规范化行级原文（方案 §7.6）：
		// 单一判定源 = 规范化行级原文；UterRoute 的原文未规范化，纳入会造成
		// 伪变更，按 provider 门控排除；抓取元数据永不进入指纹。
		RawUpstreamCanonical common.RawMessage `json:"raw_upstream_canonical,omitempty"`
	}{
		RawUpstreamCanonical: xxapiFingerprintRawUpstream(view),
		Currency:             view.Currency, SourceCurrency: view.SourceCurrency,
		NormalizedCurrency: view.NormalizedCurrency, CurrencyInferred: view.CurrencyInferred,
		FXRateToUSD: view.FXRateToUSD, FXSource: view.FXSource, FXTimestamp: view.FXTimestamp,
		Unit: view.Unit, Tiers: view.Tiers, BillingMode: view.BillingMode,
		BillingExpr: view.BillingExpr, ExpressionHash: view.ExpressionHash,
		ExpressionStatus: view.ExpressionStatus, PriceKind: view.PriceKind,
		ChannelPrice: view.ChannelPrice, ChannelTiers: view.ChannelPriceTiers,
		ComponentPrices: view.ComponentPrices, RatioBasis: view.RatioBasis,
		DiscountGroup: view.DiscountGroup, DiscountModelGroup: view.DiscountModelGroup,
		DiscountRatio: view.DiscountRatio, UpstreamGroupRatio: view.UpstreamGroupRatio,
		EffectiveFrom: view.EffectiveFrom, EffectiveUntil: view.EffectiveUntil,
		Source: view.Source, SourceURL: view.SourceURL, Derivation: view.Derivation,
		NeedsReview: view.NeedsReview,
	})
	if err != nil {
		return ""
	}
	return string(encoded)
}

// officialTierPrimaryUSD extracts the primary USD amount of one official tier.
func officialTierPrimaryUSD(tier *model.ChannelPricingTier) float64 {
	if tier == nil {
		return 0
	}
	if tier.InputPerMillionUSD != nil && tier.InputPerMillionUSD.Float64() > 0 {
		return tier.InputPerMillionUSD.Float64()
	}
	if tier.PerUnitUSD != nil && tier.PerUnitUSD.Float64() > 0 {
		return tier.PerUnitUSD.Float64()
	}
	return 0
}

// channelOfficialPriceSnapshot reads the current official + channel prices for
// every model of one channel. It is the "before" half of change detection.
func channelOfficialPriceSnapshot(channelID int) map[string]channelOfficialPricePoint {
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return nil
	}
	out := make(map[string]channelOfficialPricePoint, len(rows))
	for _, row := range rows {
		var view model.ChannelOfficialPricing
		if common.UnmarshalJsonStr(row.NormalizedPricing, &view) != nil {
			continue
		}
		// Expression-only, channel-quote-only and component-only models are
		// billable contracts too. Requiring an official absolute tier here
		// silently omitted them from change detection and left their sale prices
		// stale when the executable quote changed.
		if len(view.Tiers) == 0 && view.ChannelPrice == nil &&
			len(view.ChannelPriceTiers) == 0 && len(view.ComponentPrices) == 0 &&
			strings.TrimSpace(view.BillingExpr) == "" && view.RatioBasis == nil {
			continue
		}
		channelPrimary := view.ChannelPrice
		if channelPrimary == nil && len(view.ChannelPriceTiers) > 0 {
			channelPrimary = &view.ChannelPriceTiers[0]
		}
		var officialPrimary *model.ChannelPricingTier
		if len(view.Tiers) > 0 {
			officialPrimary = &view.Tiers[0]
		}
		out[row.ModelName] = channelOfficialPricePoint{
			official:    officialTierPrimaryUSD(officialPrimary),
			channel:     officialTierPrimaryUSD(channelPrimary),
			fingerprint: channelOfficialPriceFingerprintFull(view),
		}
	}
	return out
}

// channelOfficialPriceChanged reports whether the official or channel price of
// any tracked model moved. A new model is a change too: it needs an initial
// sale price from the configured rule. Only models the channel actually serves
// are compared, so removing a price row from the upstream does not reprice an
// unrelated model.
func channelOfficialPriceChanged(
	before, after map[string]channelOfficialPricePoint,
	served []string,
) []string {
	changed := make([]string, 0)
	seen := make(map[string]bool, len(after))
	for _, name := range served {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		now, exists := after[name]
		if !exists {
			continue
		}
		was, existed := before[name]
		if !existed || now.fingerprint != was.fingerprint {
			changed = append(changed, name)
			continue
		}
		// A failed fingerprint serialization must not silently disable change
		// detection; fall back to the legacy primary-amount comparison.
		if now.fingerprint == "" &&
			(math.Abs(now.official-was.official) > 1e-12 ||
				math.Abs(now.channel-was.channel) > 1e-12) {
			changed = append(changed, name)
		}
	}
	return changed
}

// repriceChangedChannel applies the channel's configured batch pricing rule to
// the models whose official/channel price changed. It never overwrites a
// hand-edited price (OverwriteManual stays false) and is a no-op when no rule
// is configured or ApplyOnSync is off.
//
// A partial write is a FAILURE, not a success: skipped/conflicted rows keep
// stale prices. The caller must see the error so it does not advance the sync
// watermark and strand those models on the old price forever.
func repriceChangedChannel(channelID int, changed []string, schedule ChannelPricingSchedule) (int, error) {
	if len(changed) == 0 || !schedule.ApplyOnSync {
		return 0, nil
	}
	// A model escalated to a human pricing review (drift above threshold,
	// manual mode) must not be silently repriced before that human decides.
	changed = excludeModelsAwaitingReview(changed, ListChannelPricingReviews(channelID))
	if len(changed) == 0 {
		return 0, nil
	}
	options := ScheduledBatchPricingOptions(channelID, changed, schedule)
	mode := strings.TrimSpace(options.Mode)
	if mode == "" || mode == BatchPricingModeNone {
		if reason := strings.TrimSpace(options.ScopeReason); reason != "" {
			common.SysError(common.LogText(
				"scheduled pricing skipped: channel_id=%d %s", channelID, reason,
			))
		}
		return 0, nil
	}
	result, err := ApplyChannelBatchPricingWithOptions(channelID, options)
	if err != nil {
		common.SysError(common.LogText("apply scheduled pricing after upstream sync failed: channel_id=%d error=%v", channelID, err))
		return 0, err
	}
	failures, details := scheduledRepriceFailures(result)
	if failures > 0 {
		return result.Updated, fmt.Errorf(
			"scheduled pricing partially failed: %d/%d rows repriced, %d real failures: %s",
			result.Updated, len(changed), failures, strings.Join(details, "; "),
		)
	}
	return result.Updated, nil
}

// scheduledRepriceFailures separates real write failures from legitimate
// no-ops. Kept pure so the failure contract is testable without a DB.
func scheduledRepriceFailures(result *BatchPricingResult) (int, []string) {
	if result == nil {
		return 0, nil
	}
	failures := len(result.Conflicts)
	details := append([]string(nil), result.Conflicts...)
	for _, skipped := range result.Skipped {
		if !skipped.Failure {
			// Expected skips (hand-edited price, unsupported rule, absent
			// reference price) are legitimate no-ops, not a failed sync.
			continue
		}
		failures++
		details = append(details, skipped.ModelName+": "+skipped.Reason)
	}
	return failures, details
}

// mergeChannelModelNames returns upstream models the channel does not list
// yet, preserving the configured order and never dropping a model.
func mergeChannelModelNames(existing, upstream []string) []string {
	seen := make(map[string]bool, len(existing))
	for _, name := range existing {
		name = strings.TrimSpace(name)
		if name != "" {
			seen[name] = true
		}
	}
	added := make([]string, 0)
	for _, name := range upstream {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		added = append(added, name)
	}
	return added
}
