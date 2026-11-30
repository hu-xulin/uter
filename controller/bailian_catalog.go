package controller

import (
	"context"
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
)

// bailianIncludeCatalogModelsKey controls whether the official model catalog
// is merged into a Bailian channel's selectable model list. It is on by default
// so every model the console market publishes (including happyhorse) appears
// in the channel; set it to "false" to keep the old workspace-only list.
const bailianIncludeCatalogModelsKey = "BailianIncludeCatalogModels"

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
	catalog.ChannelID = channelID
	catalog.Region = service.BailianRegionOf(channel.GetBaseURL())
	if err := service.ApplyBailianOfficialPricingPage(c.Request.Context(), catalog); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	catalog.ReferencePrice = service.NormalizeBailianPrices(catalog)
	if err := service.SaveBailianCatalogSnapshot(catalog); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	// Make every catalog model selectable on this channel. Idempotent; a no-op
	// when BailianIncludeCatalogModels is explicitly disabled.
	if _, mergeErr := mergeBailianCatalogModels(channel, catalog); mergeErr != nil {
		common.SysError("merge bailian catalog models: " + mergeErr.Error())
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
		if channel.Type != constant.ChannelTypeAli {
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
		if channel.Type != constant.ChannelTypeAli {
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
	// The persisted snapshot stores model identities, not the in-memory
	// help-center price index. Re-read the authoritative price page before
	// writing pricing rows so models outside the scoped catalog API (for
	// example MiniMax channel quotes) are not dropped as unmatched.
	if err := service.ApplyBailianOfficialPricingPage(c.Request.Context(), catalog); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	result, err := service.ApplyBailianCatalog(catalog, channel.GetModels())
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	pricingRecords, pricingErr := applyBailianChannelPricing(catalog, channel.GetModels())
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
// This mirrors the Uter.api edit gate so both channel families fail closed.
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

// activateVerifiedBailianChannel is the single activation gate for a Bailian
// channel. It re-reads the channel, checks that every served model has an
// effective, billable channel-scoped price, then commits status=1, the ACTIVE
// pricing mode and enabled abilities in one transaction. Any failure leaves
// the channel disabled and CHANNEL_SCOPED_PENDING, so no global price can be
// used as a fallback.
func activateVerifiedBailianChannel(channelID int, status *service.BailianSyncStatus) {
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
	settings := channel.GetOtherSettings()
	settings.PricingMode = dto.ChannelPricingModeScopedActive
	raw, marshalErr := common.Marshal(settings)
	if marshalErr != nil {
		message := common.LogText("encode active pricing settings failed: %v", marshalErr)
		markBailianStep(status, "activate", "failed", message)
		verificationFailure(status, "activate", message)
		return
	}
	if err := model.ActivateVerifiedBailianChannel(channelID, string(raw)); err != nil {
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
	})
	service.RecordChannelSyncOutcome(
		channelID, "bailian", time.Now().Unix(), len(models), status.PricingRecords, 0, 0,
		string(snapshot), nil, model.ChannelSyncTypeModels, model.ChannelSyncTypePrices,
	)
	markBailianStep(status, "activate", "ok", "")
}

func markBailianStep(status *service.BailianSyncStatus, name, state, message string) {
	status.Steps[name] = service.BailianSyncStep{Status: state, Message: message, Finished: time.Now().UTC()}
}

// syncBailianAfterCreate runs after an Alibaba channel is created. The channel
// is inserted disabled and CHANNEL_SCOPED_PENDING; only a fully verified sync
// activates it. A failure at any step leaves the channel disabled and keeps
// the pending pricing mode, so the request router never falls back to a global
// price. Historical prices are never cleared on failure.
func syncBailianAfterCreate(channelID int) {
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

	// Every enabled key must be usable; a partial key set must not be merged
	// into a single authoritative authorisation catalogue. GetNextEnabledKey
	// fails when the multi-key pool has no enabled member.
	if _, _, keyErr := channel.GetNextEnabledKey(); keyErr != nil {
		message := keyErr.Error()
		if strings.TrimSpace(message) == "" {
			message = "no enabled API key"
		}
		mark("verify_keys", "failed", message)
		verificationFailure(status, "verify_keys", message)
		return
	}
	mark("verify_keys", "ok", "")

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

	key, _, apiErr := channel.GetNextEnabledKey()
	if apiErr != nil {
		message := "no enabled API key"
		mark("fetch_catalog", "failed", message)
		verificationFailure(status, "fetch_catalog", message)
		return
	}
	catalog, err := service.FetchBailianCatalog(ctx, channel.GetBaseURL(), strings.TrimSpace(key))
	if err != nil {
		mark("fetch_catalog", "failed", err.Error())
		verificationFailure(status, "fetch_catalog", err.Error())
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
	if err := service.SaveBailianCatalogSnapshot(catalog); err != nil {
		mark("fetch_catalog", "failed", err.Error())
		verificationFailure(status, "fetch_catalog", err.Error())
		return
	}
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

	result, err := service.ApplyBailianCatalog(catalog, channel.GetModels())
	if err != nil {
		mark("apply_metadata", "failed", err.Error())
		verificationFailure(status, "apply_metadata", err.Error())
		return
	}
	if records, pricingErr := applyBailianChannelPricing(catalog, channel.GetModels()); pricingErr != nil {
		mark("apply_prices", "failed", pricingErr.Error())
		verificationFailure(status, "apply_prices", pricingErr.Error())
	} else {
		status.PricingRecords = records
		mark("apply_prices", "ok", "")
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
		activateVerifiedBailianChannel(channelID, status)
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
	if err != nil || channel == nil || channel.Type != constant.ChannelTypeAli {
		return
	}
	mark := func(state, message string) {
		_ = service.UpdateBailianSyncStatus(channelID, func(status *service.BailianSyncStatus) {
			status.Steps["pricing_refresh"] = service.BailianSyncStep{
				Status: state, Message: message, Finished: time.Now().UTC(),
			}
		})
	}
	// The drawer invalidates `bailian-sync-status` after a save. Without a
	// step update here the panel kept showing the post-create result even
	// though this edit refreshed a different model set.
	mark("running", "")
	key, _, err := channel.GetNextEnabledKey()
	if err != nil {
		message := strings.TrimSpace(err.Error())
		if message == "" {
			message = "no enabled API key"
		}
		common.SysError(common.LogText("bailian update pricing skipped for channel %d: %s", channelID, message))
		mark("failed", message)
		return
	}
	catalog, err := service.FetchBailianCatalog(ctx, channel.GetBaseURL(), strings.TrimSpace(key))
	if err != nil {
		common.SysError(common.LogText("bailian update catalog failed for channel %d: %s", channelID, err.Error()))
		mark("failed", err.Error())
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
	if err := service.SaveBailianCatalogSnapshot(catalog); err != nil {
		common.SysError(common.LogText("bailian update snapshot failed for channel %d: %s", channelID, err.Error()))
		mark("failed", err.Error())
		return
	}
	applyResult, metadataErr := service.ApplyBailianCatalog(catalog, channel.GetModels())
	if metadataErr != nil {
		common.SysError(common.LogText("bailian update metadata failed for channel %d: %s", channelID, metadataErr.Error()))
	}
	pricingRecords, pricingErr := applyBailianChannelPricing(catalog, channel.GetModels())
	if pricingErr != nil {
		common.SysError(common.LogText("bailian update prices failed for channel %d: %s", channelID, pricingErr.Error()))
		mark("failed", pricingErr.Error())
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
	service.AutoVerifyChannelPricing(channelID)
	// A Bailian channel is never left enabled on an unverified price update.
	// Re-run the same per-model billing gate used at creation; failures keep
	// the current status untouched and leave the pending mode in place.
	channel, err = model.GetChannelById(channelID, true)
	if err == nil && channel != nil && channel.GetOtherSettings().PricingMode == dto.ChannelPricingModeScopedPending {
		activationStatus := &service.BailianSyncStatus{
			ChannelID: channelID,
			Steps:     map[string]service.BailianSyncStep{},
		}
		activateVerifiedBailianChannel(channelID, activationStatus)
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
func applyBailianChannelPricing(catalog *service.BailianCatalog, channelModels []string) (int, error) {
	records := service.BailianPricingRecords(catalog, channelModels)
	written, err := model.UpsertChannelOfficialPricing(records)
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
		catalog.ChannelID, "alibaba-bailian", channelModels, "bailian-",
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
