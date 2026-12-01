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
// priority chain used by every other channel view. Uter.api is a dedicated
// channel: its upstream catalogue publishes a channel quote, while the official
// reference must come from the vendor site / Models.dev / LiteLLM / upstream
// fallback chain. This is display-only and never changes the billable price.
func enrichUterAPIPricePreviewOfficial(views []channelModelPricingView) {
	pricingSource := normalizePricingSource(common.OptionMap["PricingSource"])
	enrichChannelPricingOfficial(views, resolveOfficialPrices(pricingSource))
}

// GetUterAPIPricePreview returns the official and channel prices a billing
// group would receive, derived from the public catalogue before a channel is
// created. It never writes pricing rows: the create flow performs its own
// authoritative sync and verification.
func GetUterAPIPricePreview(c *gin.Context) {
	group := strings.TrimSpace(c.Query("group"))
	// The create wizard must preview the authenticated catalogue the saved
	// channel will actually price against. Keys stay server-side; the browser
	// never receives them, only the resulting prices.
	keys := make([]string, 0)
	credentials := service.SubscriptionChannelProviderCredentials()
	if slot, ok := credentials.SlotForGroup(group); ok {
		keys = append(keys, slot.Keys...)
	}
	if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
		keys = append(keys, credentials.APIKey)
	}
	base := uterapiBaseURL()
	ctx, _ := service.WithUterAPIUpstreamCache(c.Request.Context())
	preview, err := service.PreviewUterAPIPriceCatalogWithBaseURL(ctx, base, group, keys...)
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
// the same rule works after the authoritative create-time sync.
func SeedUterAPIPricePreview(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		Group string `json:"group"`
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
	if channel.Type != constant.ChannelTypeUterAPI {
		common.ApiErrorT(c, "Only Uter.api channels can seed a price preview")
		return
	}
	keys := make([]string, 0)
	credentials := service.SubscriptionChannelProviderCredentials()
	if slot, ok := credentials.SlotForGroup(group); ok {
		keys = append(keys, slot.Keys...)
	}
	if len(keys) == 0 && strings.TrimSpace(credentials.APIKey) != "" {
		keys = append(keys, credentials.APIKey)
	}
	ctx, _ := service.WithUterAPIUpstreamCache(c.Request.Context())
	written, err := service.SeedUterAPIPreviewPricing(
		ctx, channelID, uterapiBaseURL(), group, channel.GetModels(), keys...,
	)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"channel_id": channelID, "seeded": written})
}
