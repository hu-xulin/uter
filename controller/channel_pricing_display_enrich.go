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

// Display-only enrichment for the channel-management "get prices" preview.
//
// It never touches the billable internal price, never clears a needs_review
// gate and never fabricates a price. It only makes an already cross-validated
// official reference visible in the official-price column when the channel's
// own normalized row carries no official tier.
package controller

import (
	"strings"

	"github.com/uter-ai/uter/model"
)

// officialReferenceSource marks a value that came from the multi-source
// cross-validation chain (models.dev / basellm preset, vendor site, or an
// explicitly qualified upstream reference) rather than the channel's own
// normalized payload.
const officialReferenceSource = "uter-official-reference"

// enrichChannelPricingOfficial fills the official-price column for rows whose
// own normalized payload has no official tier. The reference map is built by
// resolveOfficialPrices: preset, vendor and upstream sources are merged there
// with a documented priority, so this function only performs the display
// mapping. A missing reference stays missing — no value is invented.
func enrichChannelPricingOfficial(
	views []channelModelPricingView,
	reference map[string]map[string]float64,
) {
	if len(reference) == 0 {
		return
	}
	for i := range views {
		view := &views[i]
		if view.Official != nil && len(view.Official.Tiers) > 0 {
			continue
		}
		entry, ok := reference[view.ModelName]
		if !ok || len(entry) == 0 {
			continue
		}
		tier, unit, ok := officialTierFromReference(entry)
		if !ok {
			continue
		}
		if view.Official == nil {
			view.Official = &model.ChannelOfficialPricing{
				Currency:           "USD",
				NormalizedCurrency: "USD",
				Source:             officialReferenceSource,
				FetchedAt:          view.FetchedAt,
			}
		}
		view.Official.Tiers = []model.ChannelPricingTier{tier}
		view.Official.Unit = unit
		view.Official.Source = officialReferenceSource
		// A reference-filled tier is not a first-hand official list price; keep
		// PriceKind empty so cross-check logic never treats it as authoritative.
		view.Official.PriceKind = ""
	}
}

// officialTierFromReference maps one cross-validated reference entry into the
// display tier shape. It mirrors the plaza's field contract and stays pure so
// it can be regression-tested without a live preset cache.
func officialTierFromReference(entry map[string]float64) (model.ChannelPricingTier, string, bool) {
	if entry == nil {
		return model.ChannelPricingTier{}, "", false
	}
	if perSecond, ok := entry["official_price_per_second"]; ok && perSecond > 0 {
		value := model.MoneyFromFloat(perSecond)
		return model.ChannelPricingTier{
			RangeName: "Default", Unit: "per_second", PerUnitUSD: &value,
		}, "per_second", true
	}
	if modelPrice, ok := entry["model_price"]; ok && modelPrice > 0 {
		value := model.MoneyFromFloat(modelPrice)
		return model.ChannelPricingTier{
			RangeName: "Default", Unit: "per_call", PerUnitUSD: &value,
		}, "per_call", true
	}
	if perImage, ok := entry["official_price_per_image"]; ok && perImage > 0 {
		value := model.MoneyFromFloat(perImage)
		return model.ChannelPricingTier{
			RangeName: "Default", Unit: "per_image", PerUnitUSD: &value,
		}, "per_image", true
	}
	ratio, ok := entry["model_ratio"]
	if !ok || ratio <= 0 {
		return model.ChannelPricingTier{}, "", false
	}
	input := model.MoneyFromFloat(ratio * 2)
	tier := model.ChannelPricingTier{
		RangeName: "Default", Unit: "per_1m_token", InputPerMillionUSD: &input,
	}
	if completion, ok := entry["completion_ratio"]; ok && completion > 0 {
		output := model.MoneyFromFloat(input.Float64() * completion)
		tier.OutputPerMillionUSD = &output
	}
	if cache, ok := entry["cache_ratio"]; ok && cache > 0 {
		value := model.MoneyFromFloat(input.Float64() * cache)
		tier.CachePerMillionUSD = &value
	}
	if createCache, ok := entry["create_cache_ratio"]; ok && createCache > 0 {
		value := model.MoneyFromFloat(input.Float64() * createCache)
		tier.CreateCachePerMillionUSD = &value
	}
	return tier, "per_1m_token", true
}

// enrichAlibabaOwnedChannelQuote makes the official catalog price visible in
// the channel-price column for Alibaba-owned models. On Bailian the catalog
// price is both the vendor list price and the channel's own quote, so the
// OFFICIAL_REFERENCE basis would otherwise be rejected by the display
// whitelist and render as "Not available". The marker source makes the special
// case auditable. needs_review rows stay gated by canDisplayChannelPrice.
func enrichAlibabaOwnedChannelQuote(views []channelModelPricingView) {
	for i := range views {
		view := &views[i]
		if !isBailianOwnedCatalogRow(*view) {
			continue
		}
		if view.Official == nil || len(view.Official.Tiers) == 0 {
			continue
		}
		// An OFFICIAL_REFERENCE quote is produced for rows with no channel
		// discount, but the display whitelist rejects it. For Alibaba-owned
		// models that basis is wrong in the first place: the catalog price is
		// the channel's own quote. Replace only that non-displayable basis;
		// a real CHANNEL_CATALOG / CHANNEL_DISCOUNT quote is left untouched.
		if view.UpstreamQuote != nil {
			basis := view.UpstreamQuote.PriceBasis
			// Leave authoritative quotes and explicitly derived/quoted bases
			// alone: only OFFICIAL_REFERENCE is a placeholder that this
			// special case can legitimately replace.
			if basis != "" && basis != "OFFICIAL_REFERENCE" {
				continue
			}
		}
		tier := view.Official.Tiers[0]
		view.UpstreamQuote = quoteFromTier(tier, "CHANNEL_CATALOG", alibabaOwnedCatalogSource, nil)
	}
}

const alibabaOwnedCatalogSource = "aliyun-official-catalog"

// isBailianOwnedCatalogRow identifies a Bailian row whose price is the vendor's
// own official list price. Provider is authoritative; a bare help-center URL
// source with an empty provider is accepted for legacy rows.
func isBailianOwnedCatalogRow(view channelModelPricingView) bool {
	provider := strings.ToLower(strings.TrimSpace(view.Provider))
	source := strings.ToLower(strings.TrimSpace(view.PricingSource))
	if provider == "alibaba-bailian" {
		return isAlibabaOwnedModelName(view.ModelName)
	}
	return strings.Contains(source, "help.aliyun.com") && isAlibabaOwnedModelName(view.ModelName)
}

// isAlibabaOwnedModelName covers the Alibaba model families published on the
// Bailian help-center page. Third-party families (deepseek, glm, kimi, ...)
// are deliberately excluded: their catalog price is a channel quote, not an
// official list price, even when served from the same page.
func isAlibabaOwnedModelName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	for _, prefix := range []string{"qwen", "qwq", "qvq", "wan", "wanx", "tongyi"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}
