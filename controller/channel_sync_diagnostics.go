/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package controller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

type syncDiagnosticCheck struct {
	Status     string         `json:"status"`
	Code       string         `json:"code,omitempty"`
	Source     string         `json:"source,omitempty"`
	Count      int            `json:"count"`
	Message    string         `json:"message,omitempty"`
	Error      string         `json:"error,omitempty"`
	FetchedAt  int64          `json:"fetched_at,omitempty"`
	DurationMS int64          `json:"duration_ms,omitempty"`
	Details    map[string]any `json:"details,omitempty"`
}

type channelSyncDiagnostics struct {
	ChannelID   int                      `json:"channel_id"`
	ChannelName string                   `json:"channel_name"`
	Provider    service.UpstreamProvider `json:"provider"`
	CheckedAt   int64                    `json:"checked_at"`
	Models      syncDiagnosticCheck      `json:"models"`
	Official    syncDiagnosticCheck      `json:"official_pricing"`
	// OfficialResolution 回答「已落库的官方侧金额是从哪里解析出来的」
	// （UPSTREAM / VENDOR_PAGE / AGGREGATE / RATIO_ONLY / NONE）。它与 Official
	// （上游定价文档是否声明官方价字段）是两个正交事实，必须分开报告：
	// 网关没有 official_price 字段不代表这一行没有厂商页面标价，反之倍率换算价
	// 也不能被上游字段名当成官方标价。
	OfficialResolution syncDiagnosticCheck `json:"official_resolution"`
	ChannelPrice       syncDiagnosticCheck `json:"channel_pricing"`
	Warnings           []string            `json:"warnings,omitempty"`
	WarningCodes       []string            `json:"warning_codes,omitempty"`
}

// ChannelSyncDiagnostics probes the real model and price sources of one
// channel without writing prices. Each source reports independently so a
// pricing failure never hides a successful model discovery.
//
// POST /api/channel/:id/sync_diagnostics
func ChannelSyncDiagnostics(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelById(id, true)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	baseURL := ""
	if channel.BaseURL != nil {
		baseURL = strings.TrimSpace(*channel.BaseURL)
	}
	provider := service.UpstreamProviderForChannel(channel.Type, baseURL)
	result := channelSyncDiagnostics{
		ChannelID:   channel.Id,
		ChannelName: channel.Name,
		Provider:    provider,
		CheckedAt:   time.Now().Unix(),
	}

	started := time.Now()
	modelIDs, modelErr := fetchChannelUpstreamModelIDs(channel)
	result.Models = syncDiagnosticCheck{
		Source:     "/v1/models",
		Count:      len(modelIDs),
		DurationMS: time.Since(started).Milliseconds(),
	}
	if modelErr != nil {
		result.Models.Status = "FAILED"
		result.Models.Code = "failed"
		result.Models.Error = sanitizeFetchModelsError(modelErr, channel.Key).Error()
	} else {
		result.Models.Status = "FETCHED"
		result.Models.Code = "discovered"
		result.Models.Message = fmt.Sprintf("Discovered %d upstream model(s)", len(modelIDs))
		sample := modelIDs
		if len(sample) > 20 {
			sample = sample[:20]
		}
		result.Models.Details = map[string]any{"sample": sample}
	}

	// Diagnostics follow the price source, not the channel's capability
	// descriptor: a Uter channel hosted on Uter Route still reads official
	// prices from the Uter Route snapshot.
	switch {
	case service.IsUterRouteHost(baseURL):
		result.Official, result.ChannelPrice = uterRouteDiagnostics()
	case provider.ID == service.UterBailianProviderID:
		result.Official, result.ChannelPrice = bailianDiagnostics(channel.Id)
	default:
		result.Official, result.ChannelPrice = genericPriceDiagnostics(c, channel)
	}
	result.OfficialResolution = officialResolutionCheck(channel.Id)
	if records := channelPricingCheck(channel.Id); records != nil {
		result.ChannelPrice.Details = records
		applyChannelPricingStatus(&result.ChannelPrice, records)
	}

	if result.Models.Status == "FAILED" {
		result.Warnings = append(result.Warnings, "Model discovery failed; check Base URL, key and channel type.")
		result.WarningCodes = append(result.WarningCodes, "model_discovery_failed")
	}
	// 「上游没有声明官方价字段」只有在官方侧真的没有金额时才是问题。倍率换算与
	// 第三方汇编都各自有独立提示，不再共用 official_pricing_unavailable，避免把
	// 已经落库的厂商页面价误报成「官方价格不可用」。
	switch {
	case result.OfficialResolution.Code == "none" &&
		(result.Official.Status == "UNSUPPORTED" || result.Official.Status == "FAILED"):
		result.Warnings = append(result.Warnings, "Official pricing is unavailable; do not treat it as verified.")
		result.WarningCodes = append(result.WarningCodes, "official_pricing_unavailable")
	case result.OfficialResolution.Code == "ratio_only":
		result.Warnings = append(result.Warnings,
			"Official amounts are converted from ratios, not published as a vendor list price; they stay UNVERIFIED.")
		result.WarningCodes = append(result.WarningCodes, "official_pricing_derived")
	case result.OfficialResolution.Code == "aggregate":
		result.Warnings = append(result.Warnings,
			"Official amounts come from a third-party compilation, not the model vendor's own page.")
		result.WarningCodes = append(result.WarningCodes, "official_pricing_third_party")
	}
	if result.ChannelPrice.Status == "FAILED" {
		result.Warnings = append(result.Warnings, "Channel pricing failed; existing prices were not changed.")
		result.WarningCodes = append(result.WarningCodes, "channel_pricing_failed")
	}
	common.ApiSuccess(c, result)
}

func uterRouteDiagnostics() (syncDiagnosticCheck, syncDiagnosticCheck) {
	official := syncDiagnosticCheck{Source: "uterroute:/api/pricing"}
	channel := syncDiagnosticCheck{Source: "channel_model_pricing"}
	snapshot := service.LoadUterRouteUpstreamSnapshot()
	if snapshot == nil {
		official.Status = "NOT_CONFIGURED"
		official.Code = "not_configured"
		official.Message = "No Uter Route catalog synced yet."
		return official, channel
	}
	withPrice := 0
	derived := 0
	for _, item := range snapshot.Models {
		if item.OfficialPrice != nil {
			withPrice++
		}
		if item.PriceStatus == "DERIVED_FROM_RATIOS" {
			derived++
		}
	}
	official.Status = "FETCHED"
	official.Code = "official_prices"
	official.Count = withPrice
	official.FetchedAt = snapshot.FetchedAt.Unix()
	official.Message = fmt.Sprintf("%d of %d models expose an official price", withPrice, len(snapshot.Models))
	official.Details = map[string]any{
		"upstream_official_fields": withPrice,
		"derived_from_ratios":      derived,
		"total":                    len(snapshot.Models),
	}
	return official, channel
}

func bailianDiagnostics(channelID int) (syncDiagnosticCheck, syncDiagnosticCheck) {
	official := syncDiagnosticCheck{Source: "bailian-catalog"}
	channel := syncDiagnosticCheck{Source: "channel_model_pricing"}
	catalog := service.LoadBailianCatalogSnapshotForChannel(channelID)
	if catalog == nil {
		catalog = service.LoadBailianCatalogSnapshot()
	}
	if catalog == nil {
		official.Status = "NOT_CONFIGURED"
		official.Code = "not_configured"
		official.Message = "No Bailian catalog synced yet."
		return official, channel
	}
	official.Status = "FETCHED"
	official.Code = "catalog"
	official.Count = len(catalog.Models)
	official.FetchedAt = catalog.FetchedAt.Unix()
	official.Message = fmt.Sprintf("Catalog contains %d model(s)", len(catalog.Models))
	return official, channel
}

func genericPriceDiagnostics(c *gin.Context, channel *model.Channel) (syncDiagnosticCheck, syncDiagnosticCheck) {
	official := syncDiagnosticCheck{Source: "generic:/api/pricing"}
	channelCheck := syncDiagnosticCheck{Source: "generic:/api/pricing"}
	baseURL := ""
	if channel.BaseURL != nil {
		baseURL = strings.TrimRight(strings.TrimSuffix(strings.TrimSpace(*channel.BaseURL), "/v1"), "/")
	}
	if baseURL == "" || len(channel.GetKeys()) == 0 {
		channelCheck.Status = "NOT_CONFIGURED"
		channelCheck.Message = "Base URL and API key are required for pricing sync."
		official.Status = "NOT_CONFIGURED"
		official.Message = channelCheck.Message
		return official, channelCheck
	}
	started := time.Now()
	total, officialCount, err := probeGenericPricing(c.Request.Context(), baseURL+"/api/pricing", channel.GetKeys())
	channelCheck.DurationMS = time.Since(started).Milliseconds()
	if err != nil {
		channelCheck.Status = "FAILED"
		channelCheck.Error = err.Error()
		official.Status = "FAILED"
		official.Error = err.Error()
		return official, channelCheck
	}
	channelCheck.Status = "FETCHED"
	channelCheck.Count = total
	channelCheck.Message = fmt.Sprintf("Fetched %d pricing entries", total)
	official.Status = "FETCHED"
	official.Count = officialCount
	official.Details = map[string]any{"upstream_official_fields": officialCount, "total": total}
	official.Message = fmt.Sprintf("%d of %d entries expose an official price", officialCount, total)
	if officialCount == 0 {
		// 这只说明「上游文档没有声明官方价字段」。这一行是否仍有官方金额，
		// 由 official_resolution 检查独立报告（参考链可能已写入厂商页面标价）。
		official.Status = "UNSUPPORTED"
		official.Code = "no_upstream_official_field"
		official.Message = "The upstream pricing payload declares no official_price/official_ratio field."
	}
	return official, channelCheck
}

func channelPricingCheck(channelID int) map[string]any {
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	configured := 0
	officialOnly := 0
	needsReview := 0
	for _, row := range rows {
		switch row.PricingStatus {
		case model.ChannelPricingStatusConfigured:
			configured++
		case model.ChannelPricingStatusNeedsReview:
			needsReview++
		default:
			officialOnly++
		}
	}
	return map[string]any{
		"total":         len(rows),
		"configured":    configured,
		"official_only": officialOnly,
		"needs_review":  needsReview,
	}
}

// officialResolutionCheck 统计该渠道已落库价格行的官方金额出处分布。多行渠道
// 取占比最高的一档作为该渠道的口径；并列时按可靠性顺序取更可靠的一档。没有
// 任何官方档位时才是 none——「上游没声明字段」与「金额是倍率换算」都不算缺失。
func officialResolutionCheck(channelID int) syncDiagnosticCheck {
	check := syncDiagnosticCheck{Source: "channel_model_pricing"}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		check.Status = "FAILED"
		check.Code = "none"
		check.Error = err.Error()
		return check
	}
	counts := map[model.OfficialPriceResolution]int{}
	for _, row := range rows {
		var view model.ChannelOfficialPricing
		if common.UnmarshalJsonStr(row.NormalizedPricing, &view) != nil ||
			len(view.Tiers) == 0 {
			counts[model.OfficialResolutionNone]++
			continue
		}
		counts[model.ResolveOfficialPriceResolution(view)]++
	}
	order := []model.OfficialPriceResolution{
		model.OfficialResolutionVendorPage, model.OfficialResolutionUpstream,
		model.OfficialResolutionAggregate, model.OfficialResolutionRatioOnly,
	}
	resolution := model.OfficialResolutionNone
	best := 0
	for _, candidate := range order {
		if counts[candidate] > best {
			resolution, best = candidate, counts[candidate]
		}
	}
	status := map[model.OfficialPriceResolution]string{
		model.OfficialResolutionVendorPage: "OK",
		model.OfficialResolutionUpstream:   "OK",
		model.OfficialResolutionAggregate:  "THIRD_PARTY",
		model.OfficialResolutionRatioOnly:  "DERIVED",
		model.OfficialResolutionNone:       "NONE",
	}
	code := map[model.OfficialPriceResolution]string{
		model.OfficialResolutionVendorPage: "vendor_page",
		model.OfficialResolutionUpstream:   "upstream",
		model.OfficialResolutionAggregate:  "aggregate",
		model.OfficialResolutionRatioOnly:  "ratio_only",
		model.OfficialResolutionNone:       "none",
	}
	message := map[model.OfficialPriceResolution]string{
		model.OfficialResolutionVendorPage: "Official amounts are the model vendor's published list price.",
		model.OfficialResolutionUpstream:   "Official amounts come from the upstream pricing document.",
		model.OfficialResolutionAggregate:  "Official amounts come from a third-party compilation.",
		model.OfficialResolutionRatioOnly:  "Official amounts are converted from ratios, not a published list price.",
		model.OfficialResolutionNone:       "No channel row carries an official price tier yet.",
	}
	check.Status = status[resolution]
	check.Code = code[resolution]
	if resolution == model.OfficialResolutionNone {
		best = counts[model.OfficialResolutionNone]
	}
	check.Count = best
	check.Message = message[resolution]
	if len(rows) == 0 {
		check.Status = "NOT_CONFIGURED"
	}
	check.Details = map[string]any{
		"total":       len(rows),
		"vendor_page": counts[model.OfficialResolutionVendorPage],
		"upstream":    counts[model.OfficialResolutionUpstream],
		"aggregate":   counts[model.OfficialResolutionAggregate],
		"ratio_only":  counts[model.OfficialResolutionRatioOnly],
		"none":        counts[model.OfficialResolutionNone],
	}
	return check
}

func applyChannelPricingStatus(check *syncDiagnosticCheck, details map[string]any) {
	total, _ := details["total"].(int)
	configured, _ := details["configured"].(int)
	officialOnly, _ := details["official_only"].(int)
	needsReview, _ := details["needs_review"].(int)
	check.Count = total
	check.Code = "records"
	check.Message = fmt.Sprintf(
		"%d records: %d configured, %d official-only, %d needs review",
		total, configured, officialOnly, needsReview,
	)
	switch {
	case total == 0:
		check.Status = "NOT_CONFIGURED"
	case needsReview > 0:
		check.Status = "NEEDS_REVIEW"
	case configured > 0:
		check.Status = "FETCHED"
	default:
		check.Status = "OFFICIAL_ONLY"
	}
}

// probeGenericPricing performs a read-only GET of a new-api compatible pricing
// document. It returns the entry count and how many carry an official price.
func probeGenericPricing(ctx context.Context, endpoint string, keys []string) (int, int, error) {
	if len(keys) == 0 {
		return 0, 0, errors.New("no channel key")
	}
	var lastErr error
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		requestCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
		if err != nil {
			cancel()
			return 0, 0, err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Accept", "application/json")
		res, err := service.GetSSRFProtectedHTTPClient().Do(req)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		status := res.StatusCode
		body, readErr := io.ReadAll(io.LimitReader(res.Body, 8<<20))
		res.Body.Close()
		cancel()
		if status < http.StatusOK || status >= http.StatusMultipleChoices {
			lastErr = fmt.Errorf("status %d", status)
			continue
		}
		if readErr != nil {
			lastErr = readErr
			continue
		}
		var payload struct {
			Data []map[string]any `json:"data"`
		}
		if err := common.Unmarshal(body, &payload); err != nil {
			lastErr = fmt.Errorf("invalid JSON response")
			continue
		}
		official := 0
		for _, item := range payload.Data {
			if _, ok := item["official_price"]; ok {
				official++
				continue
			}
			if _, ok := item["official_ratio"]; ok {
				official++
			}
		}
		return len(payload.Data), official, nil
	}
	if lastErr == nil {
		lastErr = errors.New("no usable channel key")
	}
	return 0, 0, lastErr
}
