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
	var targetChannel *model.Channel
	discountGroup := strings.TrimSpace(req.DiscountGroup)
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
		targetChannel = channel
		if discountGroup == "" {
			discountGroup = service.GetGenericUpstreamBillingGroup(channel.Id)
		}
		if discountGroup == "" {
			common.ApiErrorMsg(c, "Uter Route channel has no upstream billing group")
			return
		}
	}

	// SSRF boundary: the configured endpoint is the only legal target. A public
	// HTTPS endpoint is accepted directly; a private or plain-HTTP endpoint is
	// a self-hosted gateway and needs the administrator allowlist.
	if strings.TrimSpace(req.BaseURL) == "" {
		req.BaseURL = service.UterRouteUpstreamBaseURL()
	}
	if err := service.ValidateUterRouteFetchEndpoint(req.BaseURL); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	// The live document is still read for group validation and UI summary only.
	// Price rows are written exclusively by Uter Route's isolated snapshot/version
	// task; the shared Uter catalog engine must never own channel 65 rows.
	snapshot, err := service.FetchUterRouteUpstream(c.Request.Context(), req.BaseURL)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	if requestedGroup := strings.TrimSpace(req.DiscountGroup); requestedGroup != "" {
		if !service.IsUterRouteDiscountGroup(snapshot, requestedGroup) {
			common.ApiErrorMsg(c, fmt.Sprintf("unknown Uter Route discount group %q", requestedGroup))
			return
		}
	}
	data := uterRouteUpstreamSummary(snapshot)
	data["channel_id"] = req.ChannelID
	data["channel_pricing_repriced"] = 0
	data["drift_reviews"] = 0
	data["changes"] = 0
	data["changes_preview"] = []any{}
	if targetChannel != nil {
		var written int
		var syncErr error
		var status *service.UterRouteUpstreamSyncStatus
		if len(targetChannel.GetModels()) == 0 || targetChannel.GetOtherSettings().Draft {
			// A draft has no operator-selected model boundary yet. The dedicated
			// bootstrap may adopt the authorized catalogue once; later refreshes
			// must never expand the selection. It still commits through the same
			// isolated snapshot and version CAS as every other Uter Route write.
			status, syncErr = service.RunUterRouteBootstrapSyncForChannelWithGroup(c.Request.Context(), targetChannel.Id, discountGroup)
		} else {
			status, syncErr = service.RunUterRouteUpstreamSyncForChannelWithGroup(c.Request.Context(), targetChannel.Id, discountGroup)
		}
		if status != nil {
			written = status.Written
			data["channel_pricing_repriced"] = status.Repriced
			data["drift_reviews"] = status.Reviews
			data["changes"] = status.Changes
		}
		if syncErr != nil {
			common.ApiErrorMsg(c, syncErr.Error())
			return
		}
		data["channel_pricing_written"] = written
	}
	data["discount_group"] = discountGroup
	data["discount_groups"] = service.UterRouteDiscountGroups(snapshot)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// GetUterRouteUpstreamSnapshot returns a live, read-only view of the configured
// Dreamrouter catalogue. The persisted snapshot is owned by Uter Route's
// dedicated sync task; this endpoint exists only so the channel panel can
// still list groups and models.
//
// GET /api/upstream/uterroute/snapshot
func GetUterRouteUpstreamSnapshot(c *gin.Context) {
	baseURL := service.UterRouteUpstreamBaseURL()
	if baseURL == "" {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"synced": false}})
		return
	}
	if err := service.ValidateUterRouteFetchEndpoint(baseURL); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	snapshot, err := service.FetchUterRouteUpstream(c.Request.Context(), baseURL)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	channelID, _ := strconv.Atoi(c.Query("channel_id"))
	discountGroup := ""
	if channelID > 0 {
		discountGroup = service.GetGenericUpstreamBillingGroup(channelID)
	}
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
