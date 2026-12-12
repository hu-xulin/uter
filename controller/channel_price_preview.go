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
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

type channelPricePreviewRequest struct {
	Type          int                         `json:"type"`
	BaseURL       string                      `json:"base_url"`
	Key           string                      `json:"key"`
	Group         string                      `json:"group"`
	DiscountGroup string                      `json:"discount_group"`
	Models        []string                    `json:"models"`
	ModelMapping  string                      `json:"model_mapping"`
	PricingRule   *service.PreviewPricingRule `json:"pricing_rule"`
}

// enrichChannelPreviewOfficial applies the shared global official-price
// priority chain to a preview built from an unsaved channel. Display-only:
// it never changes a billable price or writes a row.
func enrichChannelPreviewOfficial(views []channelModelPricingView) {
	pricingSource := normalizePricingSource(common.OptionMap["PricingSource"])
	enrichChannelPricingOfficial(views, resolveOfficialPrices(pricingSource))
}

// PreviewChannelPrices returns the official price, channel price and discount
// an unsaved channel would receive, derived from the live upstream catalogue.
//
// The create wizard needs real prices before it can configure pricing, but it
// must not persist a draft channel just to read price rows. This endpoint
// takes the form's connection fields, reuses each provider's read-only fetcher
// and returns the same view shape as the saved-channel pricing table. It never
// writes a channel, a pricing row or a pricing version.
func PreviewChannelPrices(c *gin.Context) {
	var req channelPricePreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	if req.Type <= 0 {
		common.ApiErrorMsg(c, "Channel type is required")
		return
	}
	rows, err := service.PreviewChannelPriceRows(
		c.Request.Context(),
		service.ChannelPricePreviewInput{
			Type:          req.Type,
			BaseURL:       req.BaseURL,
			Keys:          splitPreviewChannelKeys(req.Key),
			Group:         req.Group,
			DiscountGroup: req.DiscountGroup,
			Models:        req.Models,
			ModelMapping:  req.ModelMapping,
			Rule:          req.PricingRule,
		},
	)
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

func splitPreviewChannelKeys(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

// PreviewSavedChannelPrices is the edit-mode counterpart of
// PreviewChannelPrices. The edit drawer only holds a masked key, so the
// browser must never send credentials for a live channel. This endpoint reads
// the saved channel server-side (including its plaintext key, which is never
// returned to the browser), reuses the exact same read-only fetchers and
// official-price enrichment as the create wizard, and writes nothing: no
// channel row, no pricing row, no version. It exists so an operator can see
// the current official/channel prices before pressing Update, without a save
// rewriting the live channel behind an uncommitted draft.
type previewSavedChannelPricesRequest struct {
	Models []string `json:"models"`
}

func PreviewSavedChannelPrices(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelID <= 0 {
		common.ApiErrorMsg(c, "Invalid channel id")
		return
	}
	saved, err := model.GetChannelById(channelID, true)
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

// parseSavedPreviewModels splits a saved channel's newline/comma separated
// model list. It trims blanks and drops duplicates while preserving order.
func parseSavedPreviewModels(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == ',' || r == ' '
	})
	out := make([]string, 0, len(fields))
	seen := make(map[string]bool, len(fields))
	for _, field := range fields {
		modelName := strings.TrimSpace(field)
		if modelName == "" || seen[modelName] {
			continue
		}
		seen[modelName] = true
		out = append(out, modelName)
	}
	return out
}
