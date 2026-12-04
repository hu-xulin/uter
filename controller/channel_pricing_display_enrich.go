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
		tier, unit, ok, derived := officialTierFromReference(entry)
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
		// 倍率换算价（ratio*2）必须带 OFFICIAL_RATIO 身份：派生价、不可作官方
		// 标价（ClassifyPriceKind → UPSTREAM_QUOTE + OfficialEligible=false）。
		// 留空会让它以 UNCLASSIFIED 出现在官方区块，违反 H8 单一真源。绝对价
		// tier 来自参考源而非第一手官网 URL，仍保持空值由来源门控拒绝。
		if derived {
			view.Official.PriceKind = "OFFICIAL_RATIO"
		} else {
			view.Official.PriceKind = ""
		}
		// Keep the shape/price_supported flags in sync with the tier that was
		// just filled. These flags are derived in channelModelPricingToView
		// from the row's own normalized payload, which by definition had no
		// usable official tier on the enrich path (that is why we are here).
		// Without this refresh an enriched row carries a fully populated
		// official price but reports price_supported=false, so callers such as
		// the Uter.api price preview cannot tell the model is priceable.
		view.PriceShape, view.PriceSupported = classifyOfficialPricingShape(view.Official)
	}
}

// officialTierFromReference maps one cross-validated reference entry into the
// display tier shape. It mirrors the plaza's field contract and stays pure so
// it can be regression-tested without a live preset cache.
// 第三个返回值 derived 标记该 tier 是否由倍率换算而来。倍率换算价必须带
// OFFICIAL_RATIO 身份（派生价、不可作官方标价），绝不能因为没有 PriceKind 就
// 以 UNCLASSIFIED 出现在官方区块（审计 §3.4 / H8 单一真源）。
func officialTierFromReference(entry map[string]float64) (model.ChannelPricingTier, string, bool, bool) {
	if entry == nil {
		return model.ChannelPricingTier{}, "", false, false
	}
	if perSecond, ok := entry["official_price_per_second"]; ok && perSecond > 0 {
		value := model.MoneyFromFloat(perSecond)
		return model.ChannelPricingTier{
			RangeName: "Default", Unit: "per_second", PerUnitUSD: &value,
		}, "per_second", true, false
	}
	if modelPrice, ok := entry["model_price"]; ok && modelPrice > 0 {
		value := model.MoneyFromFloat(modelPrice)
		return model.ChannelPricingTier{
			RangeName: "Default", Unit: "per_call", PerUnitUSD: &value,
		}, "per_call", true, false
	}
	if perImage, ok := entry["official_price_per_image"]; ok && perImage > 0 {
		value := model.MoneyFromFloat(perImage)
		return model.ChannelPricingTier{
			RangeName: "Default", Unit: "per_image", PerUnitUSD: &value,
		}, "per_image", true, false
	}
	ratio, ok := entry["model_ratio"]
	if !ok || ratio <= 0 {
		return model.ChannelPricingTier{}, "", false, false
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
	return tier, "per_1m_token", true, true
}

// enrichBailianCatalogChannelQuote makes the help.aliyun.com catalog price
// visible in the channel-price column for Bailian rows. Bailian is both the
// official seller and the channel: for Alibaba-owned models the catalog price
// is simultaneously the vendor list price and the channel's own quote, and for
// third-party models hosted on Bailian the catalog price IS the channel quote.
//
// This is display-only: it never clears a needs_review gate, never writes an
// internal/billable price and never touches model/pricing.go's single display
// contract. It only rebuilds the non-displayable OFFICIAL_REFERENCE fallback
// into a displayable CHANNEL_CATALOG basis sourced from the same help page,
// so the operator can verify the price the catalog actually published.
//
// Two rows are left untouched:
//   - a real CHANNEL_CATALOG / CHANNEL_DISCOUNT quote (already authoritative);
//   - a DERIVED_FROM_RATIOS quote from a different provider (Uter Route).
func enrichBailianCatalogChannelQuote(views []channelModelPricingView) {
	for i := range views {
		view := &views[i]
		if !isBailianCatalogRow(*view) {
			continue
		}
		if view.UpstreamQuote != nil {
			basis := view.UpstreamQuote.PriceBasis
			// A genuine upstream quote must not be replaced by a catalog tier.
			// Only the OFFICIAL_REFERENCE placeholder (no channel discount row)
			// or a missing quote is legitimately filled here.
			if basis != "" && basis != "OFFICIAL_REFERENCE" {
				continue
			}
		}
		// Prefer the channel-specific tiers from the same normalized row
		// (third-party models carry a real Bailian channel quote there), then
		// fall back to the catalog tier (Alibaba-owned models, whose catalog
		// price is the channel price itself).
		if view.Official == nil {
			continue
		}
		tier, source := bailianCatalogQuoteTier(view.Official)
		if tier == nil {
			continue
		}
		view.UpstreamQuote = quoteFromTier(*tier, "CHANNEL_CATALOG", source, nil)
	}
}

// bailianCatalogQuoteTier picks the price tier that represents Bailian's
// channel quote from one normalized row. Channel price tiers win; the catalog
// tier is the fallback for Alibaba-owned models that publish one price only.
func bailianCatalogQuoteTier(official *model.ChannelOfficialPricing) (*model.ChannelPricingTier, string) {
	if len(official.ChannelPriceTiers) > 0 {
		tier := official.ChannelPriceTiers[0]
		return &tier, bailianCatalogSource
	}
	if official.ChannelPrice != nil {
		tier := *official.ChannelPrice
		return &tier, bailianCatalogSource
	}
	if len(official.Tiers) > 0 {
		tier := official.Tiers[0]
		return &tier, bailianCatalogSource
	}
	return nil, ""
}

const bailianCatalogSource = "aliyun-help-center-catalog"

// isBailianCatalogRow identifies a row whose price comes from the Bailian
// help-center catalog. Provider is authoritative; a bare help-center URL
// source with an empty provider is accepted for legacy rows. Both Alibaba-owned
// and third-party models are included: on Bailian both catalog prices are real
// channel quotes (see enrichBailianCatalogChannelQuote).
func isBailianCatalogRow(view channelModelPricingView) bool {
	provider := strings.ToLower(strings.TrimSpace(view.Provider))
	source := strings.ToLower(strings.TrimSpace(view.PricingSource))
	if provider == "alibaba-bailian" {
		return true
	}
	return strings.Contains(source, "help.aliyun.com")
}
