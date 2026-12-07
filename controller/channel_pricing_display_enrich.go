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
	"github.com/uter-ai/uter/service"
)

// officialReferenceSource marks a value that came from the multi-source
// cross-validation chain (models.dev / basellm preset, vendor site, or an
// explicitly qualified upstream reference) rather than the channel's own
// normalized payload.
const officialReferenceSource = "uter-official-reference"

// officialTierIsReferenceIdentity 判断官方价字段当前承载的是「参考价」身份：
// 渠道倍率推导（RATIO_ONLY）或历史快照（HISTORICAL_SNAPSHOT）。这两类金额
// 不是官方真源，必须允许被官方参考链覆盖。
//
// BILLING_EXPRESSION 不在此列：它是上游完整的可执行计费规则，维度比聚合
// 参考价更全，覆盖会丢维度；它的官方身份问题由计费门禁单独处理。
func officialTierIsReferenceIdentity(official *model.ChannelOfficialPricing) bool {
	if official == nil {
		return false
	}
	switch official.PriceKind {
	case "RATIO_ONLY", "HISTORICAL_SNAPSHOT":
		return true
	default:
		return false
	}
}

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
		// 官方价必须优先来自官方真源。渠道行自带的 ratio 推导价 / 历史快照
		// 是「参考价」身份（RATIO_ONLY / HISTORICAL_SNAPSHOT / BILLING_EXPRESSION），
		// 不能因为「已有 tiers」就把真源查询整个跳过——那会让渠道倍率长期
		// 冒充官方价。真源命中时覆盖参考价；真源缺失时保留参考价并继续标记
		// 待审，绝不凭空造官方价。
		if view.Official != nil && len(view.Official.Tiers) > 0 && !officialTierIsReferenceIdentity(view.Official) {
			continue
		}
		// 官方价必须走全局唯一参考链的同一套模型名候选规则（大小写、日期后缀、
		// 前缀归一），不能按原始名字精确查 map：上游把 MiniMax-M2.5 写成
		// MiniMax-M2.5、官方目录里是 minimax-m2.5，精确查找会让官方价静默丢失，
		// 只剩渠道倍率参考价。Uter-API / 百炼 / Uter Route 必须同一条规则。
		var entry map[string]float64
		for _, candidate := range service.OfficialCatalogReferenceCandidates(view.ModelName) {
			if found, ok := reference[candidate]; ok && len(found) > 0 {
				entry = found
				break
			}
		}
		if len(entry) == 0 {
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
		// officialTierFromReference 现在只接受绝对价格字段，derived 恒为 false。
		// 保留该兼容分支以避免顺带改变四返回值签名；倍率推导值已在函数内部
		// fail-closed 拒绝，不可能再以 OFFICIAL_RATIO 混入官方绝对价对象。
		// 绝对价 tier 来自参考源而非第一手官网 URL，PriceKind 留空由来源门控拒绝。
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
		// the Uter-API price preview cannot tell the model is priceable.
		view.PriceShape, view.PriceSupported = classifyOfficialPricingShape(view.Official)
	}
}

// officialTierFromReference converts a resolveOfficialPrices() reference entry
// into a displayable official tier. It is a pure function so it can be tested
// without a live preset cache.
//
// 唯一的官方价换算走 resolveOfficialUSD；定价页与渠道价格预览共用该契约，
// 本函数不再维护第二套字段映射。per_second / per_call / per_image 是独立的
// 计费形态，没有 token input 基准，按各自绝对价字段处理。
//
// 第四个返回值 derived 为兼容旧签名保留，恒为 false：这里只使用官方参考链
// （厂商详情 / 聚合源）经唯一契约 resolveOfficialUSD 展开的第一手绝对标价，
// 绝不是上游渠道的计费表达式系数，也不是 preset 的 model_ratio 推导值；
// 两者都不会进入官方绝对价对象。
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

	inputUSD, ok := resolveOfficialUSD(entry, officialDimInput)
	if !ok {
		return model.ChannelPricingTier{}, "", false, false
	}
	tier := model.ChannelPricingTier{
		RangeName: "Default", Unit: "per_1m_token",
	}
	inputMoney := model.MoneyFromFloat(inputUSD)
	tier.InputPerMillionUSD = &inputMoney
	if output, ok := resolveOfficialUSD(entry, officialDimOutput); ok {
		value := model.MoneyFromFloat(output)
		tier.OutputPerMillionUSD = &value
	}
	if cache, ok := resolveOfficialUSD(entry, officialDimCache); ok {
		value := model.MoneyFromFloat(cache)
		tier.CachePerMillionUSD = &value
	}
	if write, ok := resolveOfficialUSD(entry, officialDimCreateCache); ok {
		value := model.MoneyFromFloat(write)
		tier.CreateCachePerMillionUSD = &value
	}
	if write1h, ok := resolveOfficialUSD(entry, officialDimCreateCache1h); ok {
		value := model.MoneyFromFloat(write1h)
		tier.CreateCache1hPerMillionUSD = &value
	}
	return tier, "per_1m_token", true, false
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
	if provider == service.UterBailianProviderID {
		return true
	}
	return strings.Contains(source, "help.aliyun.com")
}
