package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
	"gorm.io/gorm"
)

// bailianIncludeCatalogModelsKey controls whether the official model catalog
// is merged into a Bailian channel's selectable model list. It is on by default
// so every model the console market publishes (including happyhorse) appears
// in the channel; set it to "false" to keep the old workspace-only list.
const bailianIncludeCatalogModelsKey = "BailianIncludeCatalogModels"

// shouldRefreshBailianPricingAfterEdit scopes the post-edit catalog refresh to
// actual Model Studio endpoints. ChannelTypeAli is shared by non-Bailian
// providers; using the type alone made every such edit start a Bailian fetch
// and made the UI wait for a verification that could never succeed.
func shouldRefreshBailianPricingAfterEdit(channelType int, baseURL string) bool {
	return constant.IsBailianCustomWizardChannelType(channelType) && service.IsBailianBaseURL(baseURL)
}

// bailianCatalogModelsEnabled reports whether catalog-only models should be
// merged into the channel's model list. Default on; only an explicit "false"
// disables it.
func bailianCatalogModelsEnabled() bool {
	return bailianCatalogModelsEnabledFrom(common.GetOption(bailianIncludeCatalogModelsKey))
}

// bailianCatalogModelsEnabledFrom is the pure switch predicate, kept separate
// from option-store access so it can be unit-tested without a database.
func bailianCatalogModelsEnabledFrom(value string) bool {
	value = strings.TrimSpace(value)
	return value == "" || !strings.EqualFold(value, "false")
}

// bailianMergedModelNames applies the manual-selection boundary to the
// official catalog. A non-empty local list is authoritative: catalog refreshes
// may update prices for those models but must never append the whole catalogue.
// That auto-append turned a 31-model manual selection into all 278 models.
// Only an empty list may be seeded from the catalog.
func bailianMergedModelNames(localModels []string, catalog *service.BailianCatalog) (merged []string, changed bool) {
	if len(localModels) > 0 || catalog == nil {
		return localModels, false
	}
	catalogNames := make([]string, 0, len(catalog.Models))
	for _, item := range catalog.Models {
		name := strings.TrimSpace(item.Model)
		if name != "" {
			catalogNames = append(catalogNames, name)
		}
	}
	if len(catalogNames) == 0 {
		return localModels, false
	}
	merged = normalizeModelNames(catalogNames)
	return merged, len(merged) > 0
}

// bailianModelsAfterDiscovery keeps the operator's model selection exact.
// Discovery may seed a channel with no selection, but once models were chosen
// manually it must never append the upstream catalogue.
func bailianModelsAfterDiscovery(operatorModels, discovered []string) (merged []string, changed bool) {
	if len(operatorModels) > 0 {
		return operatorModels, false
	}
	merged = normalizeModelNames(discovered)
	return merged, len(merged) > 0
}

// bailianInitialModelNames seeds a brand-new channel with no operator
// selection from discovered and catalogued names. This is the only automatic
// write allowed to a Bailian model list and stops being legal as soon as a
// human has chosen anything.
func bailianInitialModelNames(operatorModels, discovered []string, catalog *service.BailianCatalog) []string {
	if len(operatorModels) > 0 {
		return operatorModels
	}
	seeded, _ := bailianModelsAfterDiscovery(nil, discovered)
	if catalog == nil {
		return seeded
	}
	catalogNames := make([]string, 0, len(catalog.Models))
	for _, item := range catalog.Models {
		if name := strings.TrimSpace(item.Model); name != "" {
			catalogNames = append(catalogNames, name)
		}
	}
	return mergeModelNames(seeded, catalogNames)
}

// mergeBailianCatalogModels merges the official catalog model names into the
// channel's model list so console-market models are selectable. It is
// idempotent (mergeModelNames dedups), never removes a workspace model, and
// reports whether the channel was changed. When the option is off it is a
// no-op.
func mergeBailianCatalogModels(channel *model.Channel, catalog *service.BailianCatalog) (bool, error) {
	if channel == nil || !bailianCatalogModelsEnabled() {
		return false, nil
	}
	local := channel.GetModels()
	merged, changed := bailianMergedModelNames(local, catalog)
	if !changed {
		return false, nil
	}
	channel.Models = strings.Join(merged, ",")
	if err := channel.Update(); err != nil {
		return false, err
	}
	model.InitChannelCache()
	return true, nil
}

type bailianCatalogSummary struct {
	Synced          bool     `json:"synced"`
	FetchedAt       string   `json:"fetched_at,omitempty"`
	BaseURL         string   `json:"base_url,omitempty"`
	Total           int      `json:"total"`
	ChannelID       int      `json:"channel_id,omitempty"`
	ChannelName     string   `json:"channel_name,omitempty"`
	ChannelModels   int      `json:"channel_models"`
	MatchedModels   int      `json:"matched_models"`
	UnmatchedModels []string `json:"unmatched_models"`
}

// bindBailianCatalogToChannel stamps the channel-scoped identity required by
// SaveBailianCatalogSnapshot. A manual refresh that omitted the fingerprint
// wrote a snapshot the apply step always rejected as belonging to another
// channel configuration.
func bindBailianCatalogToChannel(
	catalog *service.BailianCatalog,
	channel *model.Channel,
) string {
	if catalog == nil || channel == nil {
		return ""
	}
	catalog.ChannelID = channel.Id
	catalog.Region = service.BailianRegionOf(channel.GetBaseURL())
	catalog.ChannelConfigFingerprint = model.ChannelConfigFingerprint(channel)
	return catalog.ChannelConfigFingerprint
}

// RefreshBailianCatalog pulls all pages of GET /api/v1/models for one Bailian
// channel and stores the result as a reference snapshot. It deliberately does
// not write any model price; applying the catalog is a separate, explicit step.
func RefreshBailianCatalog(c *gin.Context) {
	var req struct {
		ChannelID int `json:"channel_id"`
	}
	_ = c.ShouldBindJSON(&req)
	channel, err := resolveBailianChannel(req.ChannelID)
	if err != nil || channel == nil {
		common.ApiErrorMsg(c, "Bailian channel not found")
		return
	}
	channelID := channel.Id
	key, _, apiErr := channel.GetNextEnabledKey()
	if apiErr != nil {
		common.ApiErrorMsg(c, "Bailian channel has no enabled API key")
		return
	}

	catalog, err := service.FetchBailianCatalog(c.Request.Context(), channel.GetBaseURL(), strings.TrimSpace(key))
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	// Make every catalog model selectable on this channel before stamping the
	// fingerprint, because the merge can change channel.Models and therefore
	// the identity the snapshot must match at apply time.
	if _, mergeErr := mergeBailianCatalogModels(channel, catalog); mergeErr != nil {
		common.SysError("merge bailian catalog models: " + mergeErr.Error())
	}
	configFingerprint := bindBailianCatalogToChannel(catalog, channel)
	if strings.TrimSpace(configFingerprint) == "" {
		common.ApiErrorMsg(c, "Bailian channel configuration fingerprint is unavailable")
		return
	}
	if err := service.ApplyBailianOfficialPricingPage(c.Request.Context(), catalog); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	catalog.ReferencePrice = service.NormalizeBailianPrices(catalog)
	if !bailianChannelConfigFingerprintStillCurrent(channelID, configFingerprint) {
		common.ApiErrorMsg(c, "Bailian channel configuration changed while refreshing the catalog; retry the refresh")
		return
	}
	if err := service.SaveBailianCatalogSnapshot(catalog); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	// Keep the status panel in sync with the manual refresh. The UI invalidates
	// `bailian-sync-status` after this action and reads its counts from there;
	// without this update the panel kept showing the stale post-create result.
	channelModels := channel.GetModels()
	// One matcher for every reported count. Exact-name loops here used to
	// disagree with the summary and apply steps for cmaas- prefixed, scoped
	// and dated model spellings.
	matched := service.BailianSeenChannelModels(catalog, channelModels)
	_ = service.UpdateBailianSyncStatus(channelID, func(status *service.BailianSyncStatus) {
		status.ActualModels = len(channelModels)
		status.CatalogModels = len(catalog.Models)
		status.MatchedModels = len(matched)
		status.ReferencePrices = len(catalog.ReferencePrice)
		status.Steps["fetch_catalog"] = service.BailianSyncStep{
			Status: "ok", Finished: time.Now().UTC(),
		}
	})
	c.JSON(http.StatusOK, gin.H{"success": true, "data": buildBailianCatalogSummary(catalog)})
}

// resolveBailianChannel returns the requested channel or the first enabled
// Alibaba channel. Channel IDs are not stable across rebuilds, so the default
// must not be hard-coded.
func resolveBailianChannel(channelID int) (*model.Channel, error) {
	if channelID > 0 {
		channel, err := model.GetChannelById(channelID, true)
		if err != nil || channel == nil {
			return nil, err
		}
		if !constant.IsBailianCustomWizardChannelType(channel.Type) {
			return nil, nil
		}
		return channel, nil
	}
	channels, err := model.GetAllChannels(0, 1000, true, true)
	if err != nil {
		return nil, err
	}
	var fallback *model.Channel
	for _, channel := range channels {
		if !constant.IsBailianCustomWizardChannelType(channel.Type) {
			continue
		}
		if channel.Status == 1 {
			return channel, nil
		}
		if fallback == nil {
			fallback = channel
		}
	}
	return fallback, nil
}

func buildBailianCatalogSummary(catalog *service.BailianCatalog) bailianCatalogSummary {
	summary := bailianCatalogSummary{
		Synced:          true,
		FetchedAt:       catalog.FetchedAt.Format("2006-01-02T15:04:05Z07:00"),
		BaseURL:         catalog.BaseURL,
		Total:           len(catalog.Models),
		ChannelID:       catalog.ChannelID,
		UnmatchedModels: []string{},
	}
	if catalog.ChannelID <= 0 {
		return summary
	}
	channel, err := model.GetChannelById(catalog.ChannelID, true)
	if err != nil || channel == nil {
		return summary
	}
	summary.ChannelName = channel.Name
	channelModels := channel.GetModels()
	seen := make(map[string]struct{})
	for _, name := range service.BailianSeenChannelModels(catalog, channelModels) {
		seen[name] = struct{}{}
	}
	summary.ChannelModels = len(channelModels)
	for _, name := range channelModels {
		if _, ok := seen[name]; ok {
			summary.MatchedModels++
			continue
		}
		summary.UnmatchedModels = append(summary.UnmatchedModels, name)
	}
	sort.Strings(summary.UnmatchedModels)
	return summary
}

// ApplyBailianCatalog fills metadata for the channel's actual models from the
// saved official snapshot and configures their prices automatically. It never
// adds catalog-only models to the channel and never overwrites operator prices.
func ApplyBailianCatalog(c *gin.Context) {
	var req struct {
		ChannelID int `json:"channel_id"`
	}
	_ = c.ShouldBindJSON(&req)
	channel, err := resolveBailianChannel(req.ChannelID)
	if err != nil || channel == nil {
		common.ApiErrorMsg(c, "Bailian channel not found")
		return
	}
	catalog := service.LoadBailianCatalogSnapshotForChannel(channel.Id)
	if catalog == nil {
		common.ApiErrorMsg(c, "Bailian catalog has not been synced yet")
		return
	}
	catalog.ChannelID = channel.Id
	configFingerprint := model.ChannelConfigFingerprint(channel)
	if strings.TrimSpace(catalog.ChannelConfigFingerprint) == "" ||
		catalog.ChannelConfigFingerprint != configFingerprint {
		common.ApiErrorMsg(c, "Bailian catalog snapshot does not match the current channel credentials or model mapping; refresh the catalog first")
		return
	}
	pricingBase, baseErr := service.CaptureUterRoutePricingBase(channel.Id)
	if baseErr != nil {
		common.ApiErrorMsg(c, baseErr.Error())
		return
	}
	// The persisted snapshot stores model identities, not the in-memory
	// help-center price index. Re-read the authoritative price page before
	// writing pricing rows so models outside the scoped catalog API (for
	// example MiniMax channel quotes) are not dropped as unmatched.
	if err := service.ApplyBailianOfficialPricingPage(c.Request.Context(), catalog); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	if !bailianChannelConfigFingerprintStillCurrent(channel.Id, configFingerprint) {
		common.ApiErrorMsg(c, "Bailian channel configuration changed while refreshing prices; retry the apply operation")
		return
	}
	result, err := service.ApplyBailianCatalog(catalog, channel.GetModels())
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	pricingRecords, pricingErr := applyBailianChannelPricing(
		catalog, channel.GetModels(), channel.GetModelMapping(), pricingBase, configFingerprint,
	)
	if pricingErr != nil {
		common.SysError("persist bailian channel pricing: " + pricingErr.Error())
	}
	goControllerTask(func() {
		syncLocalizedDescriptions(context.Background(), channel.GetModels())
	})
	_ = service.UpdateBailianSyncStatus(channel.Id, func(status *service.BailianSyncStatus) {
		status.MatchedModels = result.MatchedModels
		status.UnmatchedModels = result.UnmatchedModels
		status.PricingRecords = pricingRecords
		if result.Metadata != nil {
			status.MetadataCreated = len(result.Metadata.CreatedModels)
			status.MetadataUpdated = len(result.Metadata.UpdatedModels)
		}
		status.Steps["apply_metadata"] = service.BailianSyncStep{
			Status: "ok", Finished: time.Now().UTC(),
		}
		status.Steps["apply_prices"] = service.BailianSyncStep{
			Status:   successOrFailedText(pricingErr),
			Message:  errorText(pricingErr),
			Finished: time.Now().UTC(),
		}
	})
	response := gin.H{
		"success": pricingErr == nil,
		"data": gin.H{
			"apply":           result,
			"pricing_records": pricingRecords,
			"pricing_error":   errorText(pricingErr),
		},
	}
	if pricingErr != nil {
		// Metadata was applied but the channel has no verified sale price.
		// The UI must not report "Synced" and leave the operator assuming the
		// channel can bill requests.
		response["message"] = common.LogText("Bailian pricing was not persisted: %v", pricingErr)
	}
	c.JSON(http.StatusOK, response)
}

func successOrFailedText(err error) string {
	if err != nil {
		return "failed"
	}
	return "ok"
}

// bailianPricingInputsChanged reports whether an edit invalidates the verified
// Bailian price rows: the key or the endpoint (region + workspace) decides
// which catalogue and quote was authorised. Masked keys mean "unchanged".
// This mirrors the Uter-API edit gate so both channel families fail closed.
func bailianPricingInputsChanged(updated *model.Channel, origin *model.Channel, requestData map[string]any) bool {
	if updated == nil || origin == nil {
		return false
	}
	if _, ok := requestData["key"]; ok && channelKeyCredentialChanged(updated.Key, origin.Key) {
		return true
	}
	if _, ok := requestData["base_url"]; ok {
		if strings.TrimSpace(updated.GetBaseURL()) != strings.TrimSpace(origin.GetBaseURL()) {
			return true
		}
	}
	return false
}

// invalidateBailianVerification marks a channel's verified price snapshot stale
// after its key or workspace changed. The channel is parked disabled and in
// CHANNEL_SCOPED_PENDING so no stale row can be billed before re-verification.
func invalidateBailianVerification(channelID int, reason string) {
	_ = service.UpdateBailianSyncStatus(channelID, func(status *service.BailianSyncStatus) {
		status.State = service.BailianSyncStatePending
		status.FailureStep = ""
		status.FailureReason = ""
		status.Steps = map[string]service.BailianSyncStep{}
		status.ReferencePrices = 0
		status.PricingRecords = 0
	})
	common.SysError(common.LogText(
		"Bailian verification invalidated: channel_id=%d, reason=%s", channelID, reason,
	))
}

// GetBailianRegions publishes the backend region table as the single source
// of truth for the console. The frontend must not keep a second, divergent
// copy of the host rules (in particular the workspace-free US endpoint).
func GetBailianRegions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"regions": service.BailianRegionSpecs(),
		},
	})
}

// GetBailianSyncStatus returns the last sync result for one channel. When the
// caller omits channel_id the global row is returned for backward
// compatibility, but the console always passes the channel ID so concurrent
// Bailian channels cannot display each other's outcome.
func GetBailianSyncStatus(c *gin.Context) {
	channelID, _ := strconv.Atoi(c.Query("channel_id"))
	var status *service.BailianSyncStatus
	if channelID > 0 {
		status = service.LoadBailianSyncStatusForChannel(channelID)
	} else {
		status = service.LoadBailianSyncStatus()
	}
	scheduled := service.LoadBailianUpstreamSyncStatus()
	if status == nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{
			"synced": false, "channel_id": channelID, "scheduled": scheduled,
		}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{
		"post_create": status, "scheduled": scheduled,
	}})
}

// verificationFailure records the first blocking step and message. A channel
// that reaches the end of the sync with a failure stays disabled and pending.
func verificationFailure(status *service.BailianSyncStatus, step, message string) {
	if status.FailureStep == "" {
		status.FailureStep = step
		status.FailureReason = message
	}
}

// bailianGuardFromStatus reads the persisted verification guard before any
// network work. A channel without a generation/fingerprint is never eligible
// for automatic activation.
func bailianGuardFromStatus(channelID int, status *service.BailianSyncStatus, step string) (model.ChannelActivationGuard, bool) {
	guard := model.ChannelActivationGuard{}
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		message := "channel not found"
		markBailianStep(status, step, "failed", message)
		verificationFailure(status, step, message)
		return guard, false
	}
	state := model.ChannelVerificationStateOf(channel)
	if state.Generation <= 0 || strings.TrimSpace(state.Fingerprint) == "" {
		message := "channel has no verification generation/fingerprint"
		markBailianStep(status, step, "failed", message)
		verificationFailure(status, step, message)
		return guard, false
	}
	return model.ChannelActivationGuard{Generation: state.Generation, Fingerprint: state.Fingerprint}, true
}

// bailianConfigStillCurrent re-checks the guard after each long-running step.
// A key rotation, endpoint/workspace switch or model-list edit must invalidate
// the in-flight task immediately, not only at the moment it started.
func bailianConfigStillCurrent(channelID int, guard model.ChannelActivationGuard, status *service.BailianSyncStatus, step string) bool {
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		message := "channel not found during configuration re-check"
		markBailianStep(status, step, "failed", message)
		verificationFailure(status, step, message)
		return false
	}
	state := model.ChannelVerificationStateOf(channel)
	if state.Generation != guard.Generation ||
		(strings.TrimSpace(guard.Fingerprint) != "" && state.Fingerprint != guard.Fingerprint) {
		message := "channel configuration changed during verification"
		markBailianStep(status, step, "failed", message)
		verificationFailure(status, step, message)
		return false
	}
	return true
}

// rebindBailianVerification refreshes the fingerprint after the verification
// task itself seeds the model list. Only the task's own, already-checked
// config version may be rebound; an operator edit bumps the generation and is
// rejected before this point.
func rebindBailianVerification(channelID int, generation int64, status *service.BailianSyncStatus, step string) (model.ChannelActivationGuard, bool) {
	if !bailianConfigStillCurrent(channelID, model.ChannelActivationGuard{Generation: generation}, status, step) {
		return model.ChannelActivationGuard{}, false
	}
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		message := "channel not found while rebinding verification"
		markBailianStep(status, step, "failed", message)
		verificationFailure(status, step, message)
		return model.ChannelActivationGuard{}, false
	}
	settings := channel.GetOtherSettings()
	settings.BailianVerification = &dto.ChannelVerificationState{
		Generation:  generation,
		Fingerprint: model.ChannelConfigFingerprint(channel),
		Status:      dto.ChannelVerificationPending,
	}
	channel.SetOtherSettings(settings)
	if err := channel.Update(); err != nil {
		markBailianStep(status, step, "failed", err.Error())
		verificationFailure(status, step, err.Error())
		return model.ChannelActivationGuard{}, false
	}
	model.InitChannelCache()
	return model.ChannelActivationGuard{
		Generation:  generation,
		Fingerprint: settings.BailianVerification.Fingerprint,
	}, true
}

// activateVerifiedBailianChannel is the single activation gate for a Bailian
// channel. It re-reads the channel, re-checks the generation/fingerprint and
// the exact price snapshot, then commits status=1, the ACTIVE pricing mode and
// enabled abilities in one transaction. Any failure leaves the channel
// disabled and CHANNEL_SCOPED_PENDING, so no global price can be fallback.
func activateVerifiedBailianChannel(
	channelID int,
	status *service.BailianSyncStatus,
	guard model.ChannelActivationGuard,
	targetStatus int,
) {
	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		markBailianStep(status, "activate", "failed", "channel not found")
		verificationFailure(status, "activate", "channel not found")
		return
	}
	models := channel.GetModels()
	if len(models) == 0 {
		markBailianStep(status, "activate", "failed", "no models selected for billing verification")
		verificationFailure(status, "activate", "no models selected for billing verification")
		return
	}
	if missing := unbillableChannelModels(channelID, models); len(missing) > 0 {
		message := common.LogText("pricing verification failed for models: %s", strings.Join(missing, ","))
		markBailianStep(status, "activate", "failed", message)
		verificationFailure(status, "activate", message)
		return
	}
	if !bailianConfigStillCurrent(channelID, guard, status, "activate") {
		return
	}
	snapshotID, snapshotErr := model.ChannelBailianPriceSnapshotID(channelID, models)
	if snapshotErr != nil || snapshotID != guard.SnapshotID {
		message := "verified price snapshot changed before activation"
		markBailianStep(status, "activate", "failed", message)
		verificationFailure(status, "activate", message)
		return
	}
	guard.SnapshotID = snapshotID
	settings := channel.GetOtherSettings()
	settings.PricingMode = dto.ChannelPricingModeScopedActive
	settings.BailianVerification = &dto.ChannelVerificationState{
		Generation:  guard.Generation,
		Fingerprint: guard.Fingerprint,
		SnapshotID:  guard.SnapshotID,
		Status:      dto.ChannelVerificationActive,
	}
	raw, marshalErr := common.Marshal(settings)
	if marshalErr != nil {
		message := common.LogText("encode active pricing settings failed: %v", marshalErr)
		markBailianStep(status, "activate", "failed", message)
		verificationFailure(status, "activate", message)
		return
	}
	if err := model.ActivateVerifiedBailianChannelWithStatus(channelID, string(raw), guard, targetStatus); err != nil {
		message := common.LogText("activate verified channel failed: %v", err)
		markBailianStep(status, "activate", "failed", message)
		verificationFailure(status, "activate", message)
		return
	}
	model.InitChannelCache()
	// Persist a verification snapshot and audit record so a later price change
	// or key rotation can be traced back to the exact state that was activated.
	snapshot, _ := common.Marshal(map[string]any{
		"models": len(models), "pricing_verified": len(models),
		"region": service.BailianRegionOf(channel.GetBaseURL()), "mode": dto.ChannelPricingModeScopedActive,
		"generation": guard.Generation, "fingerprint": guard.Fingerprint, "snapshot_id": snapshotID,
	})
	service.RecordChannelSyncOutcome(
		channelID, service.UterBailianProviderID, time.Now().Unix(), len(models), status.PricingRecords, 0, 0,
		string(snapshot), nil, model.ChannelSyncTypeModels, model.ChannelSyncTypePrices,
	)
	markBailianStep(status, "activate", "ok", "")
}

func markBailianStep(status *service.BailianSyncStatus, name, state, message string) {
	status.Steps[name] = service.BailianSyncStep{Status: state, Message: message, Finished: time.Now().UTC()}
}

type bailianKeyRef struct {
	Index       int
	Key         string
	Fingerprint string
}

// enabledBailianKeys enumerates every enabled credential instead of asking the
// router for one usable key. A channel is only activatable when all of them
// have the same catalogue permissions.
func enabledBailianKeys(channel *model.Channel) []bailianKeyRef {
	if channel == nil {
		return nil
	}
	keys := channel.GetKeys()
	statusList := channel.ChannelInfo.MultiKeyStatusList
	getStatus := func(index int) int {
		if statusList == nil {
			return common.ChannelStatusEnabled
		}
		if status, ok := statusList[index]; ok {
			return status
		}
		return common.ChannelStatusEnabled
	}
	out := make([]bailianKeyRef, 0, len(keys))
	for index, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" || getStatus(index) != common.ChannelStatusEnabled {
			continue
		}
		out = append(out, bailianKeyRef{
			Index:       index,
			Key:         key,
			Fingerprint: service.UpstreamAPIKeyFingerprint(key),
		})
	}
	return out
}

// bailianCatalogSignature digests the authoritative model catalogue returned
// to one key. It covers model identity, provider/deployment scope, capabilities
// and published prices, so two keys with different permissions cannot be
// silently merged into one "complete" catalogue.
func bailianCatalogSignature(catalog *service.BailianCatalog) string {
	if catalog == nil {
		return ""
	}
	raw, err := common.Marshal(struct {
		Total  int                    `json:"total"`
		Models []service.BailianModel `json:"models"`
	}{Total: catalog.Total, Models: catalog.Models})
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func bailianVerificationReason(err error) string {
	if err == nil {
		return ""
	}
	reason := strings.NewReplacer("\n", " ", "\r", " ").Replace(strings.TrimSpace(err.Error()))
	if len(reason) > 300 {
		reason = reason[:300] + "..."
	}
	return reason
}

// verifyBailianKeys probes each enabled key independently and records a safe
// per-key result. FetchBailianCatalog performs a real authenticated workspace
// request, so a 401 (bad key), 403 (no workspace permission) or a different
// model set is detected before the channel can be activated.
func verifyBailianKeys(ctx context.Context, channel *model.Channel, status *service.BailianSyncStatus, guard model.ChannelActivationGuard) (*service.BailianCatalog, bool) {
	refs := enabledBailianKeys(channel)
	if len(refs) == 0 {
		message := "no enabled API key"
		markBailianStep(status, "verify_keys", "failed", message)
		verificationFailure(status, "verify_keys", message)
		return nil, false
	}
	status.KeyVerifications = make([]service.BailianKeyVerification, 0, len(refs))
	var primary *service.BailianCatalog
	var baseline string
	blocked := false
	for _, ref := range refs {
		result := service.BailianKeyVerification{
			Index:          ref.Index,
			KeyFingerprint: ref.Fingerprint,
			Status:         "failed",
			VerifiedAt:     time.Now().UTC(),
			Generation:     guard.Generation,
			Fingerprint:    guard.Fingerprint,
		}
		catalog, err := service.FetchBailianCatalog(ctx, channel.GetBaseURL(), ref.Key)
		if err != nil {
			result.Reason = bailianVerificationReason(err)
			status.KeyVerifications = append(status.KeyVerifications, result)
			blocked = true
			continue
		}
		signature := bailianCatalogSignature(catalog)
		result.Status = "ok"
		result.ModelCount = len(catalog.Models)
		result.ModelSetHash = signature
		status.KeyVerifications = append(status.KeyVerifications, result)
		if primary == nil {
			primary = catalog
			baseline = signature
		} else if signature != baseline {
			blocked = true
		}
	}
	if blocked {
		message := fmt.Sprintf("one or more enabled keys failed authorization or expose a different catalogue (%d keys checked)", len(refs))
		markBailianStep(status, "verify_keys", "failed", message)
		verificationFailure(status, "verify_keys", message)
		return nil, false
	}
	message := fmt.Sprintf("%d enabled keys verified with identical catalogue permissions", len(refs))
	markBailianStep(status, "verify_keys", "ok", message)
	return primary, true
}

// syncBailianAfterCreate runs after an Alibaba channel is created. The channel
// is inserted disabled and CHANNEL_SCOPED_PENDING; only a fully verified sync
// activates it. A failure at any step leaves the channel disabled and keeps
// the pending pricing mode, so the request router never falls back to a global
// price. Historical prices are never cleared on failure.
func syncBailianAfterCreate(channelID int, restoreStatus ...int) {
	targetStatus := common.ChannelStatusEnabled
	if len(restoreStatus) > 0 {
		targetStatus = restoreStatus[0]
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	status := &service.BailianSyncStatus{
		ChannelID: channelID,
		StartedAt: time.Now().UTC(),
		State:     service.BailianSyncStateRunning,
		Steps:     map[string]service.BailianSyncStep{},
	}
	mark := func(name, state, message string) {
		markBailianStep(status, name, state, message)
	}
	defer func() {
		// Derive the outcome from the recorded steps, never from FinishedAt.
		// A failed price write after a successful catalog apply is a partial
		// success and must not be shown as "Synced".
		state, failureStep, failureReason := service.DeriveBailianSyncState(status.Steps)
		status.State = state
		if status.FailureStep == "" {
			status.FailureStep, status.FailureReason = failureStep, failureReason
		}
		if failureReason != "" {
			status.FailureReason = failureReason
		}
		switch state {
		case service.BailianSyncStateSuccess, service.BailianSyncStatePartialSuccess, service.BailianSyncStateFailed:
			status.FinishedAt = time.Now().UTC()
		}
		if err := service.SaveBailianSyncStatus(status); err != nil {
			common.SysError("save bailian sync status: " + err.Error())
		}
	}()

	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil {
		mark("channel", "failed", "channel not found")
		verificationFailure(status, "channel", "channel not found")
		return
	}
	// Verify endpoint before any request. An unknown region stays UNSPECIFIED
	// and must never produce a Beijing price.
	baseURL := channel.GetBaseURL()
	if !service.IsBailianBaseURL(baseURL) {
		message := "endpoint is not a recognised Bailian Model Studio host"
		mark("verify_endpoint", "failed", message)
		verificationFailure(status, "verify_endpoint", message)
		return
	}
	if service.BailianRegionOf(baseURL) == service.BailianRegionUnspecified {
		message := "Bailian region is unspecified; refusing to derive prices"
		mark("verify_endpoint", "failed", message)
		verificationFailure(status, "verify_endpoint", message)
		return
	}
	mark("verify_endpoint", "ok", "")

	guard, guardOK := bailianGuardFromStatus(channelID, status, "verify_config")
	if !guardOK {
		return
	}
	// Capture the price-version base before any catalog/key network request.
	// Capturing immediately before commit would let a slow stale fetch overwrite
	// a newer price release that completed while this task was in flight.
	pricingBase, baseErr := service.CaptureUterRoutePricingBase(channelID)
	if baseErr != nil {
		mark("capture_price_version", "failed", baseErr.Error())
		verificationFailure(status, "capture_price_version", baseErr.Error())
		return
	}

	// Every enabled key is probed independently. A partial key set is never
	// merged into one authoritative catalogue: any 401, 403 or model-set
	// difference keeps the channel disabled and pending.
	catalog, keysOK := verifyBailianKeys(ctx, channel, status, guard)
	if !keysOK {
		return
	}
	if !bailianConfigStillCurrent(channelID, guard, status, "verify_keys") {
		return
	}

	// Remember whether the operator picked anything at create time. Catalog
	// discovery may only seed an empty list; an explicit selection is final.
	initialModelsEmpty := len(channel.GetModels()) == 0

	if discovered, err := fetchChannelUpstreamModelIDs(channel); err != nil {
		mark("discover_models", "failed", err.Error())
		verificationFailure(status, "discover_models", err.Error())
	} else if len(discovered) > 0 {
		// Merge, never replace: the create request may already carry task-plugin
		// models (happyhorse/wan) or third-party aliases the workspace catalog
		// cannot return. Overwriting would silently drop them from routing.
		merged, changed := bailianModelsAfterDiscovery(channel.GetModels(), discovered)
		status.ActualModels = len(merged)
		if changed {
			channel.Models = strings.Join(merged, ",")
			if err := channel.Update(); err != nil {
				mark("discover_models", "failed", err.Error())
				verificationFailure(status, "discover_models", err.Error())
			} else {
				model.InitChannelCache()
				mark("discover_models", "ok", "")
			}
		} else {
			mark("discover_models", "ok", "")
		}
	} else {
		mark("discover_models", "ok", "no models returned")
	}
	// Discovery may legitimately seed an initially empty model list. Rebind the
	// guard to that task-owned change so it is not mistaken for an operator edit.
	if status.FailureStep == "" {
		var rebindOK bool
		guard, rebindOK = rebindBailianVerification(channelID, guard.Generation, status, "discover_models")
		if !rebindOK {
			return
		}
	}
	if !bailianConfigStillCurrent(channelID, guard, status, "fetch_catalog") {
		return
	}
	catalog.ChannelID = channelID
	catalog.Region = service.BailianRegionOf(channel.GetBaseURL())
	if err := service.ApplyBailianOfficialPricingPage(ctx, catalog); err != nil {
		mark("fetch_catalog", "failed", err.Error())
		verificationFailure(status, "fetch_catalog", err.Error())
		return
	}
	catalog.ReferencePrice = service.NormalizeBailianPrices(catalog)
	// The first catalog read may seed a channel that had no manual selection.
	// Any later read is price-only: it must never re-expand a human's selection.
	if initialModelsEmpty && bailianCatalogModelsEnabled() {
		seeded := bailianInitialModelNames(nil, channel.GetModels(), catalog)
		if len(seeded) != len(channel.GetModels()) {
			channel.Models = strings.Join(seeded, ",")
			if err := channel.Update(); err != nil {
				common.SysError("seed bailian catalog models: " + err.Error())
				mark("merge_catalog_models", "failed", err.Error())
				verificationFailure(status, "merge_catalog_models", err.Error())
			} else {
				model.InitChannelCache()
				mark("merge_catalog_models", "ok", "")
			}
		} else {
			mark("merge_catalog_models", "ok", "")
		}
		status.ActualModels = len(channel.GetModels())
	} else if merged, mergeErr := mergeBailianCatalogModels(channel, catalog); mergeErr != nil {
		common.SysError("merge bailian catalog models: " + mergeErr.Error())
		mark("merge_catalog_models", "failed", mergeErr.Error())
		verificationFailure(status, "merge_catalog_models", mergeErr.Error())
	} else {
		mark("merge_catalog_models", "ok", "")
		if merged {
			status.ActualModels = len(channel.GetModels())
		}
	}
	status.CatalogModels = len(catalog.Models)
	status.ReferencePrices = len(catalog.ReferencePrice)
	mark("fetch_catalog", "ok", "")
	if status.FailureStep == "" {
		var mergeRebindOK bool
		guard, mergeRebindOK = rebindBailianVerification(channelID, guard.Generation, status, "merge_catalog_models")
		if !mergeRebindOK {
			return
		}
	}
	if !bailianConfigStillCurrent(channelID, guard, status, "apply_metadata") {
		return
	}

	result, err := service.ApplyBailianCatalog(catalog, channel.GetModels())
	if err != nil {
		mark("apply_metadata", "failed", err.Error())
		verificationFailure(status, "apply_metadata", err.Error())
		return
	}
	if records, pricingErr := applyBailianChannelPricing(
		catalog, channel.GetModels(), channel.GetModelMapping(), pricingBase, guard.Fingerprint,
	); pricingErr != nil {
		mark("apply_prices", "failed", pricingErr.Error())
		verificationFailure(status, "apply_prices", pricingErr.Error())
	} else {
		status.PricingRecords = records
		mark("apply_prices", "ok", "")
		catalog.ChannelConfigFingerprint = guard.Fingerprint
		if saveErr := service.SaveBailianCatalogSnapshot(catalog); saveErr != nil {
			mark("save_catalog_snapshot", "failed", saveErr.Error())
			verificationFailure(status, "save_catalog_snapshot", saveErr.Error())
		}
	}
	goControllerTask(func() {
		syncLocalizedDescriptions(context.Background(), channel.GetModels())
	})
	status.MatchedModels = result.MatchedModels
	status.UnmatchedModels = result.UnmatchedModels
	if result.Metadata != nil {
		status.MetadataCreated = len(result.Metadata.CreatedModels)
		status.MetadataUpdated = len(result.Metadata.UpdatedModels)
	}
	mark("apply_metadata", "ok", "")

	// Only activate when every earlier step succeeded; a partial price write
	// or a failed metadata apply must never enable the channel.
	if status.FailureStep == "" {
		if !bailianConfigStillCurrent(channelID, guard, status, "apply_prices") {
			return
		}
		snapshotID, snapshotErr := model.ChannelBailianPriceSnapshotID(channelID, channel.GetModels())
		if snapshotErr != nil {
			message := "price snapshot verification failed: " + snapshotErr.Error()
			mark("apply_prices", "failed", message)
			verificationFailure(status, "apply_prices", message)
			return
		}
		guard.SnapshotID = snapshotID
		activateVerifiedBailianChannel(channelID, status, guard, targetStatus)
	}
}

// syncBailianPricingAfterUpdate refreshes prices for the model list that was
// just saved. Unlike syncBailianAfterCreate it never discovers or rewrites
// channel.Models: an operator may have just added task-plugin models that the
// workspace list does not return, and removing them would be worse than a
// stale price. Failures are logged only; the channel edit itself has already
// succeeded and the scheduled upstream task will retry.
func syncBailianPricingAfterUpdate(channelID int) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	channel, err := model.GetChannelById(channelID, true)
	if err != nil || channel == nil || !constant.IsBailianCustomWizardChannelType(channel.Type) {
		return
	}
	// Price-only re-verification must restore the channel's pre-refresh status,
	// not assume every existing Bailian channel should be enabled.
	targetStatus := channel.Status
	mark := func(state, message string) {
		_ = service.UpdateBailianSyncStatus(channelID, func(status *service.BailianSyncStatus) {
			if status.Steps == nil {
				status.Steps = map[string]service.BailianSyncStep{}
			}
			status.Steps["pricing_refresh"] = service.BailianSyncStep{
				Status: state, Message: message, Finished: time.Now().UTC(),
			}
		})
	}
	mark("running", "")

	// Freeze both the durable pricing version and the full channel identity
	// before any network fetch. A one-key refresh or a base captured after fetch
	// could publish another credential's quote over a newer release.
	pricingBase, err := service.CaptureUterRoutePricingBase(channelID)
	if err != nil {
		mark("failed", err.Error())
		return
	}
	startFingerprint := model.ChannelConfigFingerprint(channel)
	state := model.ChannelVerificationStateOf(channel)
	verification := &service.BailianSyncStatus{
		ChannelID: channelID,
		Steps:     map[string]service.BailianSyncStep{},
	}
	guard := model.ChannelActivationGuard{
		Generation:  state.Generation,
		Fingerprint: startFingerprint,
	}
	catalog, keysOK := verifyBailianKeys(ctx, channel, verification, guard)
	persistKeyChecks := func() {
		_ = service.UpdateBailianSyncStatus(channelID, func(status *service.BailianSyncStatus) {
			status.KeyVerifications = verification.KeyVerifications
			if status.Steps == nil {
				status.Steps = map[string]service.BailianSyncStep{}
			}
			for name, step := range verification.Steps {
				status.Steps[name] = step
			}
		})
	}
	if !keysOK {
		persistKeyChecks()
		message := verification.FailureReason
		if message == "" {
			message = "one or more enabled Bailian keys failed catalogue verification"
		}
		mark("failed", message)
		return
	}
	persistKeyChecks()
	if !bailianChannelConfigFingerprintStillCurrent(channelID, startFingerprint) {
		mark("failed", "Bailian channel configuration changed during key verification")
		return
	}

	catalog.ChannelID = channelID
	catalog.Region = service.BailianRegionOf(channel.GetBaseURL())
	if err := service.ApplyBailianOfficialPricingPage(ctx, catalog); err != nil {
		common.SysError(common.LogText("bailian update pricing page failed for channel %d: %s", channelID, err.Error()))
		mark("failed", err.Error())
		return
	}
	catalog.ReferencePrice = service.NormalizeBailianPrices(catalog)
	if !bailianChannelConfigFingerprintStillCurrent(channelID, startFingerprint) {
		mark("failed", "Bailian channel configuration changed before pricing apply")
		return
	}

	applyResult, metadataErr := service.ApplyBailianCatalog(catalog, channel.GetModels())
	if metadataErr != nil {
		common.SysError(common.LogText("bailian update metadata failed for channel %d: %s", channelID, metadataErr.Error()))
	}
	if !bailianChannelConfigFingerprintStillCurrent(channelID, startFingerprint) {
		mark("failed", "Bailian channel configuration changed before price commit")
		return
	}
	pricingRecords, pricingErr := applyBailianChannelPricing(
		catalog, channel.GetModels(), channel.GetModelMapping(), pricingBase, startFingerprint,
	)
	if pricingErr != nil {
		common.SysError(common.LogText("bailian update prices failed for channel %d: %s", channelID, pricingErr.Error()))
		mark("failed", pricingErr.Error())
		return
	}
	if !bailianChannelConfigFingerprintStillCurrent(channelID, startFingerprint) {
		mark("failed", "Bailian channel configuration changed after price commit")
		return
	}
	catalog.ChannelConfigFingerprint = startFingerprint
	if saveErr := service.SaveBailianCatalogSnapshot(catalog); saveErr != nil {
		common.SysError(common.LogText("bailian update snapshot failed for channel %d: %s", channelID, saveErr.Error()))
		mark("failed", saveErr.Error())
		return
	}
	matched := service.BailianSeenChannelModels(catalog, channel.GetModels())
	_ = service.UpdateBailianSyncStatus(channelID, func(status *service.BailianSyncStatus) {
		status.ActualModels = len(channel.GetModels())
		status.CatalogModels = len(catalog.Models)
		status.MatchedModels = len(matched)
		status.ReferencePrices = len(catalog.ReferencePrice)
		status.PricingRecords = pricingRecords
		if applyResult.Metadata != nil {
			status.MetadataCreated = len(applyResult.Metadata.CreatedModels)
			status.MetadataUpdated = len(applyResult.Metadata.UpdatedModels)
		}
		status.Steps["fetch_catalog"] = service.BailianSyncStep{
			Status: "ok", Finished: time.Now().UTC(),
		}
		status.Steps["apply_metadata"] = service.BailianSyncStep{
			Status: successOrFailedText(metadataErr), Message: errorText(metadataErr), Finished: time.Now().UTC(),
		}
		status.Steps["pricing_refresh"] = service.BailianSyncStep{
			Status: "ok", Finished: time.Now().UTC(),
		}
	})
	verifyResult := service.AutoVerifyChannelPricing(channelID)
	if verifyFailure := service.ChannelPricingVerificationFailure(verifyResult, nil); verifyFailure != nil {
		message := verifyFailure.Error()
		mark("failed", message)
		_ = service.UpdateBailianSyncStatus(channelID, func(status *service.BailianSyncStatus) {
			status.State = service.BailianSyncStateFailed
			status.FailureStep = "pricing_verify"
			status.FailureReason = message
		})
		common.SysError(common.LogText("bailian update pricing verification failed for channel %d: %s", channelID, message))
		return
	}
	// A Bailian channel is never left enabled on an unverified price update.
	// Re-run the same per-model billing gate used at creation; failures keep
	// the current status untouched and leave the pending mode in place.
	channel, err = model.GetChannelById(channelID, true)
	if err == nil && channel != nil && channel.GetOtherSettings().PricingMode == dto.ChannelPricingModeScopedPending {
		activationStatus := &service.BailianSyncStatus{
			ChannelID: channelID,
			Steps:     map[string]service.BailianSyncStep{},
		}
		state := model.ChannelVerificationStateOf(channel)
		guard := model.ChannelActivationGuard{Generation: state.Generation, Fingerprint: state.Fingerprint}
		snapshotID, snapshotErr := model.ChannelBailianPriceSnapshotID(channelID, channel.GetModels())
		if snapshotErr != nil {
			message := "price snapshot verification failed: " + snapshotErr.Error()
			markBailianStep(activationStatus, "activate", "failed", message)
			verificationFailure(activationStatus, "activate", message)
		} else {
			guard.SnapshotID = snapshotID
			activateVerifiedBailianChannel(channelID, activationStatus, guard, targetStatus)
		}
		_ = service.UpdateBailianSyncStatus(channelID, func(status *service.BailianSyncStatus) {
			for name, step := range activationStatus.Steps {
				status.Steps[name] = step
			}
			if activationStatus.FailureStep != "" {
				status.State = service.BailianSyncStateFailed
				status.FailureStep = activationStatus.FailureStep
				status.FailureReason = activationStatus.FailureReason
			}
		})
	}
}

// bailianChannelConfigFingerprintStillCurrent is the optimistic identity guard
// for a price-only refresh. It intentionally compares the full persisted
// channel fingerprint rather than trusting the caller's possibly stale struct.
func bailianChannelConfigFingerprintStillCurrent(channelID int, expected string) bool {
	if channelID <= 0 || strings.TrimSpace(expected) == "" {
		return false
	}
	channel, err := model.GetChannelById(channelID, true)
	return err == nil && channel != nil && model.ChannelConfigFingerprint(channel) == expected
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// applyBailianChannelPricing persists the Bailian official catalog price into
// the channel-isolated pricing table and then automatically configures every
// model that has one unambiguous price, so no operator click is required.
// Operator, batch and scheduled prices are never overwritten.
func applyBailianChannelPricing(
	catalog *service.BailianCatalog,
	channelModels []string,
	modelMapping string,
	expectedBase string,
	expectedConfigFingerprint string,
) (int, error) {
	records := service.BailianPricingRecords(catalog, channelModels, modelMapping)
	if len(records) == 0 {
		return 0, nil
	}
	identityModels := service.BailianSeenChannelModels(catalog, channelModels)
	if len(identityModels) == 0 {
		identityModels = channelModels
	}
	identityCommit := func(tx *gorm.DB) (map[string]string, error) {
		// 价格版本提交同时服务 relay 与 channel_settings 两个 id 空间；
		// settings 渠道不能在 relay channels 表里做身份校验。
		live, err := model.GetChannelByIDForPricingInTx(tx, catalog.ChannelID, true)
		if err != nil {
			return nil, err
		}
		if live == nil {
			return nil, fmt.Errorf("channel %d not found for pricing identity", catalog.ChannelID)
		}
		if expectedConfigFingerprint != "" &&
			model.ChannelConfigFingerprint(live) != expectedConfigFingerprint {
			return nil, fmt.Errorf("Bailian channel configuration changed during pricing fetch; refusing stale publish")
		}
		return nil, nil
	}
	written, err := service.CommitAutomaticPricingVersionWithOptions(
		catalog.ChannelID,
		"bailian-catalog-apply",
		service.AutomaticPricingVersionLabel("bailian-catalog-apply", catalog.FetchedAt),
		expectedBase,
		records,
		identityModels,
		service.AutomaticPricingCommitOptions{IdentityCommit: identityCommit},
	)
	if err != nil {
		return 0, err
	}
	if _, _, err := service.SeedBailianInternalPricing(catalog.ChannelID, channelModels, false); err != nil {
		return written, err
	}
	// Clear only auto-derived prices for models the channel no longer serves.
	// Doing this after a successful upsert/seed keeps a failed sync from wiping
	// every billable Bailian price, and never touches operator/batch prices.
	if _, err := model.ClearAutoDerivedInternalExcept(
		catalog.ChannelID, service.UterBailianProviderID, channelModels, "bailian-",
	); err != nil {
		return written, err
	}
	return written, nil
}

// RefreshBailianCatalog pulls all pages of GET /api/v1/models for one Bailian
// channel and stores the result as a reference snapshot. It deliberately does
// not write any model price; applying the catalog is a separate, explicit step.

// GetBailianCatalogCoverage reports the channel's served models against the
// latest public catalog snapshot, including unmatched-model review actions.
// GET /api/channel/:id/bailian/coverage
func GetBailianCatalogCoverage(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	report, err := service.BuildBailianCatalogCoverageWithContext(c.Request.Context(), channelID)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, report)
}
