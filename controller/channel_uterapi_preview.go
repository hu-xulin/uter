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
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// enrichUterAPIPricePreviewOfficial applies the same global official-price
// priority chain used by every other channel view. Uter-API is a dedicated
// channel: its upstream catalogue publishes a channel quote, while the official
// reference must come from the vendor site / Models.dev / LiteLLM / upstream
// fallback chain. This is display-only and never changes the billable price.
func enrichUterAPIPricePreviewOfficial(views []channelModelPricingView) {
	pricingSource := normalizePricingSource(common.OptionMap["PricingSource"])
	enrichChannelPricingOfficial(views, resolveOfficialPrices(pricingSource))
}

// GetUterAPIPricePreview returns the official and channel prices a billing
// group would receive, derived from the public catalogue. It never writes
// pricing rows: both creation and editing use it as a read-only preview.
//
// uterAPISeedModels chooses the models materialized by the seed endpoint.
// Creation passes the current form selection because the draft channel may
// not have been refreshed yet. A nil request list means "not provided" and
// keeps the saved channel models; an explicit empty list writes nothing.
// This endpoint never deletes existing rows and must not be called by the
// edit flow before the operator saves the channel.
func uterAPISeedModels(channelModels, requested []string) []string {
	if requested == nil {
		return channelModels
	}
	seen := make(map[string]bool, len(requested))
	result := make([]string, 0, len(requested))
	for _, raw := range requested {
		model := strings.TrimSpace(raw)
		if model == "" || seen[model] {
			continue
		}
		seen[model] = true
		result = append(result, model)
	}
	return result
}

func GetUterAPIPricePreview(c *gin.Context) {
	group := strings.TrimSpace(c.Query("group"))
	requestedType, _ := strconv.Atoi(c.Query("type"))
	channelType, validType := resolveRequestedUterCreateChannelType(requestedType)
	if !validType {
		common.ApiErrorMsg(c, "unsupported Uter-API channel type")
		return
	}
	// The create wizard must preview the authenticated catalogue the saved
	// channel will actually price against. Keys stay server-side; the browser
	// never receives them, only the resulting prices.
	ctx, _ := service.WithUterAPIUpstreamCache(c.Request.Context())
	keys := make([]string, 0)
	switch channelType {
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
		common.ApiErrorMsg(c, "unsupported Uter channel type")
		return
	}
	base := uterapiBaseURLForChannelType(channelType)
	// 预览必须使用渠道自己的 compile-time 身份，与创建/刷新路径一致：
	// type 66/67 若按 "uterapi" 预览会丢失 card_original_price（优特官方价），
	// 六价卡片维度不齐。
	providerID := service.UterAPIProviderID
	switch channelType {
	case constant.ChannelTypeUterClaude:
		providerID = service.UterClaudeProviderID
	case constant.ChannelTypeUterGPT:
		providerID = service.UterGPTProviderID
	}
	preview, err := service.PreviewUterAPIPriceCatalogWithProvider(ctx, base, group, providerID, keys...)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	items := make([]channelModelPricingView, 0, len(preview.Records))
	for _, record := range preview.Records {
		items = append(items, channelModelPricingToView(service.PreviewRecordToPricingRow(record)))
	}
	enrichUterAPIPricePreviewOfficial(items)
	common.ApiSuccess(c, gin.H{
		"group":         preview.Group,
		"group_name":    preview.GroupName,
		"ratio":         preview.Ratio,
		"currency":      preview.Currency,
		"fetched_at":    preview.FetchedAt,
		"authenticated": preview.Authenticated,
		"items":         items,
	})
}

// SeedUterAPIPricePreview writes the wizard's read-only price preview into the
// draft channel. Batch pricing operates on persisted channel rows; without
// this bridge, applying a rule in the create wizard updates zero models while
// the same rule works after the authoritative create-time sync. Editing a
// saved channel must use the read-only preview instead: the form selection
// and billing group are not committed until the operator presses Save.
func SeedUterAPIPricePreview(c *gin.Context) {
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
	channel, err := model.GetChannelById(channelID, true)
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
