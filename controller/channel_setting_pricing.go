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
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// The handlers in this file are the Channel Settings page's own copies of the
// pricing handlers that the relay Channels page owns. They read and write the
// channel_settings table only. A shared handler would resolve the id against
// the channels table and either return "record not found" for every settings
// channel or, once the two id sequences meet, silently edit a relay channel.

// GetChannelSettingBatchPricingConfig returns the batch-pricing rule stored on
// the settings row. It mirrors GetChannelBatchPricingConfig field for field so
// the pricing panel behaves identically on both pages.
func GetChannelSettingBatchPricingConfig(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelSettingAsChannel(id, true)
	if err != nil || channel == nil {
		common.ApiErrorMsg(c, "Channel not found")
		return
	}
	settings := parseSettingsMap(channel.OtherSettings)
	raw, exists := settings[batchPricingConfigKey]
	if !exists || raw == nil {
		common.ApiSuccess(c, gin.H{"config": nil})
		return
	}
	common.ApiSuccess(c, gin.H{"config": raw})
}

// SaveChannelSettingBatchPricingConfig persists the batch-pricing rule on the
// settings row. Validation is shared with the relay handler on purpose: a rule
// that the relay page rejects must be rejected here too, while the write stays
// confined to channel_settings.
func SaveChannelSettingBatchPricingConfig(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var config ChannelBatchPricingConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		common.ApiError(c, err)
		return
	}
	if service.ResolveSalePriceBaseKind(config.BasePriceKind) == service.SalePriceBaseUnspecified {
		common.ApiErrorMsg(c, "base_price_kind must be explicitly declared")
		return
	}
	if err := service.ValidateMinMarginPercent(config.MinMarginPercent); err != nil {
		if coded, ok := service.IsChannelPricingScheduleError(err); ok {
			common.ApiErrorI18n(c, coded.Key)
			return
		}
		common.ApiErrorMsg(c, err.Error())
		return
	}

	channel, err := model.GetChannelSettingAsChannel(id, true)
	if err != nil || channel == nil {
		common.ApiErrorMsg(c, "Channel not found")
		return
	}
	settings := parseSettingsMap(channel.OtherSettings)
	settings[batchPricingConfigKey] = config
	merged := marshalSettingsMap(settings)

	// Only the settings column is written, so no zero-valued channel field can
	// be persisted by a partial update.
	if err := model.UpdateChannelSettingColumns(id, map[string]any{"settings": merged}); err != nil {
		common.ApiError(c, err)
		return
	}
	// The rule feeds the sale-price derivation, so the pricing-rule cache
	// dimension must be invalidated exactly like on the relay page.
	model.InvalidateCacheDimension(model.CacheDimPricingRule)
	recordManageAudit(c, "channel_setting.batch_pricing_config.save", map[string]any{"id": id})
	common.ApiSuccess(c, gin.H{"id": id, "saved": true})
}

// GetChannelSettingUpstreamParity is the Channel Settings twin of GetChannelUpstreamParity. It resolves the id
// against channel_settings only; the service calls below already operate
// on per-channel tables whose ids are isolated by ChannelSettingIDBase.
func GetChannelSettingUpstreamParity(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	// The parity fetch needs the channel's real key to discover the Uter-API
	// group-authorized catalog subset. The key is only used for the upstream
	// request and is never serialized into the parity response.
	channel, err := model.GetChannelSettingAsChannel(id, true)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	rows, err := model.ListChannelModelPricing(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	// Manual parity and post-sync verification must compare the same universe:
	// Uter-API keys see only their group-authorized subset, not the account-wide
	// pricing document. FetchChannelParityCatalog owns that contract, and
	// NormalizeParityRowsForChannel resolves request aliases the same way the
	// auto verifier does.
	parityRows := service.NormalizeParityRowsForChannel(channel, rows)
	upstreamModels, catalogErr := service.FetchChannelParityCatalog(c.Request.Context(), channel)
	report := service.BuildUpstreamParityReport(id, channel.Name, parityRows, time.Now().UTC())
	if catalogErr != nil {
		// Keep the stored-row report usable, but never claim catalog parity.
		report.CatalogError = catalogErr.Error()
	} else {
		report = service.BuildUpstreamParityReportWithCatalog(id, channel.Name, parityRows, upstreamModels, time.Now().UTC())
	}
	common.ApiSuccess(c, report)
}

// SeedChannelSettingUterAPIPricePreview is the Channel Settings twin of SeedUterAPIPricePreview. It resolves the id
// against channel_settings only; the service calls below already operate
// on per-channel tables whose ids are isolated by ChannelSettingIDBase.
func SeedChannelSettingUterAPIPricePreview(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		Group  string   `json:"group"`
		Models []string `json:"models"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	group := strings.TrimSpace(req.Group)
	if group == "" {
		group = strings.TrimSpace(c.Query("group"))
	}
	channel, err := model.GetChannelSettingAsChannel(channelID, true)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	if !constant.IsUterAPIChannelType(channel.Type) &&
		!constant.IsUterClaudeChannelType(channel.Type) &&
		!constant.IsUterGPTChannelType(channel.Type) {
		common.ApiErrorT(c, "Only Uter-API channels can seed a price preview")
		return
	}
	ctx, _ := service.WithUterAPIUpstreamCache(c.Request.Context())
	keys := make([]string, 0)
	switch channel.Type {
	case constant.ChannelTypeUterAPI:
		credentials := service.UterAPIChannelProviderCredentials()
		if slot, ok := service.ResolveUterAPISlotForGroup(ctx, credentials, group); ok {
			keys = append(keys, slot.Keys...)
		}
		if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
			keys = append(keys, credentials.APIKey)
		}
	case constant.ChannelTypeUterClaude:
		credentials := service.UterClaudeChannelProviderCredentials()
		if slot, ok := service.ResolveUterClaudeSlotForGroup(ctx, credentials, group); ok {
			keys = append(keys, slot.Keys...)
		}
		if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
			keys = append(keys, credentials.APIKey)
		}
	case constant.ChannelTypeUterGPT:
		credentials := service.UterGPTChannelProviderCredentials()
		if slot, ok := service.ResolveUterGPTSlotForGroup(ctx, credentials, group); ok {
			keys = append(keys, slot.Keys...)
		}
		if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
			keys = append(keys, credentials.APIKey)
		}
	default:
		common.ApiErrorT(c, "Only Uter-API channels can seed a price preview")
		return
	}
	models := uterAPISeedModels(channel.GetModels(), req.Models)
	written, err := service.SeedUterAPIPreviewPricingWithMapping(
		ctx, channelID, uterapiBaseURLForChannelType(channel.Type), group, models, channel.GetModelMapping(), keys...,
	)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "seeded": written})
}

// PreviewSavedChannelSettingPrices is the Channel Settings twin of PreviewSavedChannelPrices. It resolves the id
// against channel_settings only; the service calls below already operate
// on per-channel tables whose ids are isolated by ChannelSettingIDBase.
func PreviewSavedChannelSettingPrices(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorMsg(c, "Invalid channel id")
		return
	}
	saved, err := model.GetChannelSettingAsChannel(channelID, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	var req previewSavedChannelPricesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	models := append([]string(nil), req.Models...)
	if len(models) == 0 {
		models = parseSavedPreviewModels(saved.Models)
	}
	input := service.ChannelPricePreviewInput{
		Type:          saved.Type,
		BaseURL:       saved.GetBaseURL(),
		Keys:          splitPreviewChannelKeys(saved.Key),
		Group:         saved.Group,
		DiscountGroup: service.GetUterRouteDiscountGroup(channelID),
		Models:        models,
		ModelMapping:  saved.GetModelMapping(),
	}
	rows, err := service.PreviewChannelPriceRows(c.Request.Context(), input)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	views := make([]channelModelPricingView, 0, len(rows))
	for _, row := range rows {
		views = append(views, channelModelPricingToView(row))
	}
	enrichChannelPreviewOfficial(views)
	common.ApiSuccess(c, gin.H{"items": views})
}

// ApproveChannelSettingPricingReviews is the Channel Settings twin of ApproveChannelPricingReviews. It resolves the id
// against channel_settings only; the service calls below already operate
// on per-channel tables whose ids are isolated by ChannelSettingIDBase.
func ApproveChannelSettingPricingReviews(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelSettingAsChannel(channelID, true)
	if err != nil || channel == nil {
		common.ApiErrorMsg(c, "Channel not found")
		return
	}
	schedule, ok := service.ResolveChannelPricingSchedule(channelID)
	if !ok || !schedule.Enabled {
		common.ApiErrorMsg(c, "No enabled pricing schedule for this channel")
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = c.ShouldBindJSON(&req)
	if err := service.ValidateChannelPricingReviewsCurrent(channelID); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	options := service.ScheduledBatchPricingOptions(channelID, channel.GetModels(), schedule)
	mode := strings.TrimSpace(options.Mode)
	if mode == "" || mode == service.BatchPricingModeNone {
		common.ApiErrorMsg(c, "No valid pricing rule configured in the channel pricing panel")
		return
	}
	result, err := service.ApplyChannelBatchPricingWithOptions(channelID, options)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	decided, err := service.DecideChannelPricingReviews(
		channelID, model.ChannelPricingReviewStatusApproved,
		c.GetInt("id"), c.GetString("username"), strings.TrimSpace(req.Note),
	)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "updated": result.Updated, "reviewed": decided})
}

// RunChannelSettingPricingUpdateNow is the Channel Settings twin of RunChannelPricingUpdateNow. It resolves the id
// against channel_settings only; the service calls below already operate
// on per-channel tables whose ids are isolated by ChannelSettingIDBase.
func RunChannelSettingPricingUpdateNow(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if service.ChannelAutoModelListSyncEnabled(channelID) {
		channel, channelErr := model.GetChannelSettingAsChannel(channelID, true)
		if channelErr != nil || channel == nil {
			common.ApiErrorMsg(c, "channel not found")
			return
		}
		settings := channel.GetOtherSettings()
		if _, _, modelErr := checkAndPersistChannelUpstreamModelUpdatesWithContext(
			c.Request.Context(), channel, &settings, true, true,
		); modelErr != nil {
			common.ApiErrorMsg(c, modelErr.Error())
			return
		}
	}
	result, err := service.RunChannelPricingUpdateNow(c.Request.Context(), channelID)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, result)
}

// SyncChannelSettingGenericPricing is the Channel Settings twin of SyncGenericChannelPricing. It resolves the id
// against channel_settings only; the service calls below already operate
// on per-channel tables whose ids are isolated by ChannelSettingIDBase.
func SyncChannelSettingGenericPricing(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelSettingAsChannel(channelID, true)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	// Bailian prices come from the operator-authorized help-center page and
	// the channel catalog. The generic newapi path has no official-list context
	// and writes supplier quotes plus a placeholder tiered expression, which
	// poisons the pricing page. Reject it explicitly so a manual sync cannot
	// recreate the double-identity rows.
	if constant.IsBailianCustomWizardChannelType(channel.Type) {
		common.ApiErrorMsg(c, "Bailian channels must use the dedicated catalog price sync")
		return
	}
	if strings.TrimSpace(channel.GetBaseURL()) == "" {
		common.ApiErrorMsg(c, "Channel base URL is required")
		return
	}
	var req struct {
		// ApplyModels imports the catalogue model ids into the channel. It is
		// opt-in so a price refresh never silently enables new models.
		ApplyModels bool `json:"apply_models"`
	}
	_ = c.ShouldBindJSON(&req)

	startedAt := time.Now().Unix()
	written, discovered, syncErr := service.SyncGenericChannelPricingWithModels(c.Request.Context(), channel)
	provider := service.UpstreamProviderForChannel(channel.Type, channel.GetBaseURL()).ID
	summary := ""
	if syncErr == nil {
		summary = fmt.Sprintf(`{"written":%d,"models":%d}`, written, len(discovered))
	}
	service.RecordChannelSyncOutcome(channel.Id, provider, startedAt, len(discovered), written, 0, 0, summary, syncErr, model.ChannelSyncTypePrices)
	if syncErr != nil {
		common.ApiErrorMsg(c, syncErr.Error())
		return
	}

	applied := 0
	if req.ApplyModels && len(discovered) > 0 {
		added, addErr := service.AppendChannelModelNames(channel, discovered)
		if addErr != nil {
			common.ApiError(c, addErr)
			return
		}
		applied = added
	}
	common.ApiSuccess(c, gin.H{
		"channel_id": channelID, "written": written,
		"models": discovered, "models_added": applied,
	})
}

// ReconcileChannelSettingBillingSamples is the Channel Settings twin of ReconcileChannelBillingSamples. It resolves the id
// against channel_settings only; the service calls below already operate
// on per-channel tables whose ids are isolated by ChannelSettingIDBase.
func ReconcileChannelSettingBillingSamples(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelSettingAsChannel(id, true)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	var req struct {
		Samples []service.UpstreamBillingSample `json:"samples"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	report, err := service.ReconcileUpstreamBillingSamples(channel, req.Samples)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, report)
}

// ImportChannelSettingUpstreamInvoice is the Channel Settings twin of ImportChannelUpstreamInvoice. It resolves the id
// against channel_settings only; the service calls below already operate
// on per-channel tables whose ids are isolated by ChannelSettingIDBase.
func ImportChannelSettingUpstreamInvoice(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelSettingAsChannel(id, true)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	var req service.UpstreamInvoiceImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	result, err := service.ImportUpstreamBillingInvoice(channel, req)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, result)
}
