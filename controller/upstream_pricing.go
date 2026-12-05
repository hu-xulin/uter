package controller

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// SyncUterRouteUpstream fetches UterRoute's public pricing document into
// an isolated snapshot. It never writes ModelRatio, ModelPrice,
// billing_expr, or another channel's configuration.
//
// POST /api/upstream/uterroute/sync
func SyncUterRouteUpstream(c *gin.Context) {
	var req struct {
		BaseURL       string `json:"base_url"`
		ChannelID     int    `json:"channel_id"`
		DiscountGroup string `json:"discount_group"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorStatus(c, http.StatusBadRequest, err)
		return
	}
	if req.ChannelID < 0 {
		common.ApiErrorStatus(c, http.StatusBadRequest, fmt.Errorf("invalid channel_id"))
		return
	}

	// Even a one-off sync without a channel must target the deployment's
	// configured Uter Route endpoint. Otherwise a caller can point the parser
	// at an arbitrary host (including loopback) with no channel-level check.
	if strings.TrimSpace(req.BaseURL) != "" && !service.IsUterRouteEndpoint(req.BaseURL) {
		common.ApiErrorMsg(c, "The selected Base URL is not the configured Uter Route endpoint")
		return
	}
	releaseProcessLock, acquiredProcessLock := service.AcquireUterRouteUpstreamSyncProcessLock()
	if !acquiredProcessLock {
		common.ApiErrorMsg(c, service.ErrPricingSyncInProgress.Error())
		return
	}
	defer releaseProcessLock()

	// The process mutex alone cannot guard two gateway instances. The audit
	// history is a read-modify-write option, so a concurrent manual sync on
	// another instance would silently drop the other instance's change records.
	releaseInstanceLock, acquiredInstanceLock, lockErr := service.AcquireUterRouteUpstreamSyncLock(c.Request.Context())
	if lockErr != nil {
		common.ApiError(c, lockErr)
		return
	}
	if !acquiredInstanceLock {
		common.ApiErrorMsg(c, "Uter Route upstream sync is running on another instance")
		return
	}
	defer releaseInstanceLock()

	var channelModels []string
	var modelMapping string
	var targetChannel *model.Channel
	expectedIdentity := ""
	// P0-02: capture the durable active price version at task start, before the
	// network fetch below. This is the CAS base the candidate is prepared
	// against; a base read at commit time would let a slow sync overwrite a
	// faster one that committed in between.
	expectedBase := ""
	discountGroup := service.UterRouteDiscountGroupDefault
	if req.ChannelID > 0 {
		channel, err := model.GetChannelById(req.ChannelID, true)
		if err != nil || channel == nil {
			common.ApiErrorMsg(c, "Channel not found")
			return
		}
		// Channel identity is authoritative: only a real Uter Route channel can
		// own Uter Route price rows. A caller-supplied URL can never turn a
		// different provider's channel into one.
		if channel.Type != constant.ChannelTypeUterRoute {
			common.ApiErrorMsg(c, "Only an Uter Route channel can sync Uter Route prices")
			return
		}
		channelBaseURL := strings.TrimSpace(channel.GetBaseURL())
		if !service.IsUterRouteEndpoint(channelBaseURL) {
			common.ApiErrorMsg(c, "The channel Base URL is not the configured Uter Route endpoint")
			return
		}
		// The request URL is a consistency assertion, not an override. Exact
		// origin matching rejects same-host/different-port and path tricks that
		// hostname-only checks accept.
		if supplied := strings.TrimSpace(req.BaseURL); supplied != "" {
			if !service.IsUterRouteEndpoint(supplied) ||
				!sameUterRouteSyncOrigin(supplied, channelBaseURL) {
				common.ApiErrorMsg(c, "The requested Base URL does not match the channel Base URL")
				return
			}
		}
		// Fetch from the channel's stored endpoint, never from the request.
		req.BaseURL = channelBaseURL
		release, acquired, lockErr := service.AcquireChannelPricingSyncLock(req.ChannelID)
		if lockErr != nil {
			common.ApiError(c, lockErr)
			return
		}
		if !acquired {
			common.ApiErrorMsg(c, service.ErrPricingSyncInProgress.Error())
			return
		}
		defer release()
		targetChannel = channel
		expectedIdentity = model.ChannelConfigFingerprint(channel)
		channelModels = channel.GetModels()
		modelMapping = channel.GetModelMapping()
		discountGroup = service.GetUterRouteDiscountGroup(req.ChannelID)
		capturedBase, baseErr := service.CaptureUterRoutePricingBase(req.ChannelID)
		if baseErr != nil {
			common.ApiError(c, baseErr)
			return
		}
		expectedBase = capturedBase
	}

	// SSRF boundary: the configured endpoint is the only legal target. A public
	// HTTPS endpoint is accepted directly; a private or plain-HTTP endpoint is
	// a self-hosted gateway and needs the administrator allowlist.
	if err := service.ValidateUterRouteFetchEndpoint(req.BaseURL); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	previous := service.LoadUterRouteUpstreamSnapshot()
	snapshot, err := service.FetchUterRouteUpstream(c.Request.Context(), req.BaseURL)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	// Validate the requested discount group against the live snapshot before it
	// is persisted or used. A typo must not disable billing on every model and
	// then stick in the channel configuration.
	requestedGroup := strings.TrimSpace(req.DiscountGroup)
	if requestedGroup != "" {
		if !service.IsUterRouteDiscountGroup(snapshot, requestedGroup) {
			common.ApiErrorMsg(c, fmt.Sprintf("unknown Uter Route discount group %q", requestedGroup))
			return
		}
		discountGroup = requestedGroup
	}
	// A requested group is not persisted here. It is committed together with
	// the price rows derived from it below, so a write failure can never leave
	// the new group active against old prices.
	var changes []service.UpstreamPriceChange
	// The first pull establishes the baseline; reporting 86 "model_added"
	// entries for it would only be noise.
	if previous != nil {
		changes = service.DiffUterRouteUpstream(previous, snapshot)
	}
	channelPricingWritten := 0
	channelPricingRepriced := 0
	driftReviewCount := 0
	if targetChannel != nil {
		// The scheduled sync prunes models the upstream hides from its price
		// page. The manual panel sync used to keep them enabled and could write
		// price rows for models Uter does not publish.
		service.PruneHiddenUterRouteModels(targetChannel, snapshot.ExcludedModels)
		channelModels = targetChannel.GetModels()
		modelMapping = targetChannel.GetModelMapping()
		records, recordErr := service.UterRouteChannelPricingRecordsWithMapping(
			snapshot, targetChannel.Id, channelModels, discountGroup, modelMapping,
		)
		if recordErr != nil {
			common.ApiErrorMsg(c, recordErr.Error())
			return
		}
		// Second line of defence: UterRoute official prices are exempt from the
		// strict cross-check, so drift above the threshold is escalated to a
		// human review before the manual path applies any sale-price rule.
		driftReviews, driftErr := service.RecordUterRouteDriftReviews(
			previous, snapshot, targetChannel.Id, channelModels, modelMapping, 0,
		)
		if driftErr != nil {
			common.SysError(common.LogText("uterroute drift review failed: channel_id=%d error=%v", targetChannel.Id, driftErr))
		}
		// P0-01: the pricing version transaction is the SINGLE writer of price
		// rows, ACTIVE state, catalogue binding and — when the operator switched
		// group — the discount-group option. There is no bare upsert before the
		// gates/CAS run, so a rejected candidate leaves the old prices, old
		// group and old version intact. Records were derived from the effective
		// group above (requestedGroup already folded into discountGroup).
		var extraOptions map[string]string
		if requestedGroup != "" {
			groupOption, optErr := service.UterRouteDiscountGroupOptionValue(targetChannel.Id, requestedGroup)
			if optErr != nil {
				common.ApiError(c, optErr)
				return
			}
			extraOptions = groupOption
		}
		written, repriced, commitErr := service.CommitUterRoutePricingVersionAndReprice(
			targetChannel.Id, channelModels, snapshot, records, expectedBase, extraOptions, expectedIdentity,
		)
		if commitErr != nil {
			common.ApiErrorMsg(c, commitErr.Error())
			return
		}
		channelPricingWritten = written
		channelPricingRepriced = repriced
		driftReviewCount = driftReviews
	}
	// One transaction for snapshot + history removes the old half-state window
	// where a failed history write left changes invisible against a new snapshot.
	// Commit it only after channel rows are written: a failed upsert must leave
	// this revision in the diff baseline so the next sync can retry it.
	if err := service.CommitUterRouteSnapshotAndHistory(snapshot, changes); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	data := uterRouteUpstreamSummary(snapshot)
	data["channel_id"] = req.ChannelID
	data["channel_pricing_written"] = channelPricingWritten
	data["channel_pricing_repriced"] = channelPricingRepriced
	data["drift_reviews"] = driftReviewCount
	data["discount_group"] = discountGroup
	data["discount_groups"] = service.UterRouteDiscountGroups(snapshot)
	data["changes"] = len(changes)
	data["changes_preview"] = previewChanges(changes)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// GetUterRouteUpstreamSnapshot returns the last isolated UterRoute
// snapshot and its per-model records.
//
// GET /api/upstream/uterroute/snapshot
func GetUterRouteUpstreamSnapshot(c *gin.Context) {
	snapshot := service.LoadUterRouteUpstreamSnapshot()
	if snapshot == nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"synced": false}})
		return
	}
	channelID, _ := strconv.Atoi(c.Query("channel_id"))
	discountGroup := service.GetUterRouteDiscountGroup(channelID)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{
		"synced":          true,
		"summary":         uterRouteUpstreamSummary(snapshot),
		"models":          snapshot.Models,
		"discount_group":  discountGroup,
		"discount_groups": service.UterRouteDiscountGroups(snapshot),
	}})
}

func uterRouteUpstreamSummary(snapshot *service.UpstreamSnapshot) gin.H {
	return gin.H{
		"provider_id":       snapshot.ProviderID,
		"fetched_at":        snapshot.FetchedAt.Format(time.RFC3339),
		"pricing_version":   snapshot.PricingVersion,
		"source_endpoint":   snapshot.SourceEndpoint,
		"price_basis":       snapshot.PriceBasis,
		"models":            len(snapshot.Models),
		"groups":            len(snapshot.GroupRatio),
		"group_overrides":   len(snapshot.GroupGroupRatio),
		"auto_groups":       len(snapshot.AutoGroups),
		"official_prices":   "AVAILABLE_OR_DERIVED",
		"discounted_prices": "RATIO_DERIVED",
	}
}

// sameUterRouteSyncOrigin compares the full origin and refuses paths, query
// strings and fragments. It prevents a request-side URL from steering the
// catalogue fetch even when it resolves to the configured hostname.
func sameUterRouteSyncOrigin(left, right string) bool {
	parse := func(raw string) (string, bool) {
		parsed, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return "", false
		}
		if parsed.Path != "" && parsed.Path != "/" {
			return "", false
		}
		if parsed.RawQuery != "" || parsed.Fragment != "" {
			return "", false
		}
		return strings.ToLower(parsed.Scheme) + "://" +
			strings.ToLower(strings.TrimSuffix(parsed.Host, ".")), true
	}
	a, okA := parse(left)
	b, okB := parse(right)
	return okA && okB && a == b
}

func previewChanges(changes []service.UpstreamPriceChange) []service.UpstreamPriceChange {
	const limit = 20
	if len(changes) <= limit {
		return changes
	}
	return changes[:limit]
}

// GetUterRouteEndpoint returns the configured operational endpoint so the admin
// console can recognise Uter Route channels without hardcoding a supplier host.
func GetUterRouteEndpoint(c *gin.Context) {
	common.ApiSuccess(c, gin.H{
		"base_url": service.UterRouteUpstreamBaseURL(),
		"host":     service.UterRouteUpstreamHost(),
	})
}
