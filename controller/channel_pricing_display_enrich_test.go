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
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
)

func TestEnrichChannelPricingOfficial(t *testing.T) {
	t.Run("does not promote ratio-derived reference to official price", func(t *testing.T) {
		views := []channelModelPricingView{{ModelName: "deepseek-v4-pro", FetchedAt: 100}}
		ref := map[string]map[string]float64{
			"deepseek-v4-pro": {
				"model_ratio":      0.6665,
				"completion_ratio": 3,
				"cache_ratio":      0.2,
			},
		}
		enrichChannelPricingOfficial(views, ref)

		require.Nil(t, views[0].Official,
			"ratio-derived amount must not be written into official price")
		require.Empty(t, views[0].PriceShape)
		require.False(t, views[0].PriceSupported)
	})

	t.Run("does not overwrite an authoritative official tier", func(t *testing.T) {
		existing := model.MoneyFromFloat(9.9)
		views := []channelModelPricingView{{
			ModelName: "qwen3.8-flash",
			Official: &model.ChannelOfficialPricing{
				Source:    "https://help.aliyun.com/zh/model-studio/model-pricing",
				Unit:      "per_1m_token",
				Tiers:     []model.ChannelPricingTier{{RangeName: "official", Unit: "per_1m_token", InputPerMillionUSD: &existing}},
				PriceKind: "OFFICIAL_LIST",
			},
		}}
		ref := map[string]map[string]float64{"qwen3.8-flash": {"model_ratio": 0.06}}
		enrichChannelPricingOfficial(views, ref)

		require.InDelta(t, 9.9, views[0].Official.Tiers[0].InputPerMillionUSD.Float64(), 1e-9)
		require.Equal(t, "OFFICIAL_LIST", views[0].Official.PriceKind)
	})

	t.Run("leaves a model without any trusted reference unavailable", func(t *testing.T) {
		views := []channelModelPricingView{{ModelName: "kimi-k3"}}
		ref := map[string]map[string]float64{"deepseek-v4-pro": {"model_ratio": 0.6}}
		enrichChannelPricingOfficial(views, ref)

		require.Nil(t, views[0].Official)
	})

	t.Run("maps per-second reference without inventing a token price", func(t *testing.T) {
		views := []channelModelPricingView{{ModelName: "wan3.0-video"}}
		ref := map[string]map[string]float64{"wan3.0-video": {"official_price_per_second": 0.0895522}}
		enrichChannelPricingOfficial(views, ref)

		require.NotNil(t, views[0].Official)
		require.Equal(t, "per_second", views[0].Official.Unit)
		require.NotNil(t, views[0].Official.Tiers[0].PerUnitUSD)
		require.InDelta(t, 0.0895522, views[0].Official.Tiers[0].PerUnitUSD.Float64(), 1e-9)
		require.Nil(t, views[0].Official.Tiers[0].InputPerMillionUSD)
		require.Equal(t, "per_second", views[0].PriceShape)
		require.True(t, views[0].PriceSupported)
	})

	t.Run("maps per-image reference without inventing a token price", func(t *testing.T) {
		views := []channelModelPricingView{{ModelName: "qwen-image-3.0"}}
		ref := map[string]map[string]float64{"qwen-image-3.0": {"official_price_per_image": 0.02}}
		enrichChannelPricingOfficial(views, ref)

		require.NotNil(t, views[0].Official)
		require.Equal(t, "per_image", views[0].Official.Unit)
		require.NotNil(t, views[0].Official.Tiers[0].PerUnitUSD)
		require.InDelta(t, 0.02, views[0].Official.Tiers[0].PerUnitUSD.Float64(), 1e-9)
		require.Nil(t, views[0].Official.Tiers[0].InputPerMillionUSD)
	})
}

func TestEnrichBailianCatalogChannelQuote(t *testing.T) {
	const helpSource = "https://help.aliyun.com/zh/model-studio/model-pricing"

	t.Run("Alibaba-owned model exposes catalog price as channel quote", func(t *testing.T) {
		value := model.MoneyFromFloat(0.1199)
		views := []channelModelPricingView{{
			ModelName:     "qwen3.8-flash",
			Provider:      "alibaba-bailian",
			PricingSource: helpSource,
			Official: &model.ChannelOfficialPricing{
				Source: helpSource,
				Tiers:  []model.ChannelPricingTier{{RangeName: "official", Unit: "per_1m_token", InputPerMillionUSD: &value}},
			},
		}}
		enrichBailianCatalogChannelQuote(views)

		require.NotNil(t, views[0].UpstreamQuote)
		require.Equal(t, "CHANNEL_CATALOG", views[0].UpstreamQuote.PriceBasis)
		require.Equal(t, bailianCatalogSource, views[0].UpstreamQuote.Source)
	})

	t.Run("happyhorse family is covered (catalog price is channel price)", func(t *testing.T) {
		// Regression: happyhorse-1.0-i2v was previously missed by the old
		// qwen/qwan-only prefix list and rendered "Not available".
		value := model.MoneyFromFloat(0.1349)
		views := []channelModelPricingView{{
			ModelName:     "happyhorse-1.0-i2v",
			Provider:      "alibaba-bailian",
			PricingSource: helpSource,
			Official: &model.ChannelOfficialPricing{
				Source: helpSource,
				Unit:   "per_second",
				Tiers:  []model.ChannelPricingTier{{RangeName: "Default|720P", Unit: "per_second", PerUnitUSD: &value}},
			},
		}}
		enrichBailianCatalogChannelQuote(views)

		require.NotNil(t, views[0].UpstreamQuote)
		require.Equal(t, "CHANNEL_CATALOG", views[0].UpstreamQuote.PriceBasis)
		require.Equal(t, bailianCatalogSource, views[0].UpstreamQuote.Source)
		require.NotNil(t, views[0].UpstreamQuote.PerUnitUSD)
	})

	t.Run("third-party needs_review row uses its own channel quote tier", func(t *testing.T) {
		// deepseek-v4-pro: CHANNEL_QUOTE with real channel_price_tiers but
		// needs_review (unsupported time band). The catalog channel tier must
		// become a displayable CHANNEL_CATALOG quote.
		in := model.MoneyFromFloat(1.7991)
		out := model.MoneyFromFloat(3.5982)
		views := []channelModelPricingView{{
			ModelName:     "deepseek-v4-pro",
			Provider:      "alibaba-bailian",
			PricingSource: helpSource,
			PricingStatus: "needs_review",
			Official: &model.ChannelOfficialPricing{
				Source: helpSource,
				ChannelPriceTiers: []model.ChannelPricingTier{{
					Unit: "per_1m_token", InputPerMillionUSD: &in, OutputPerMillionUSD: &out,
				}},
			},
		}}
		enrichBailianCatalogChannelQuote(views)

		require.NotNil(t, views[0].UpstreamQuote)
		require.Equal(t, "CHANNEL_CATALOG", views[0].UpstreamQuote.PriceBasis)
		require.Equal(t, bailianCatalogSource, views[0].UpstreamQuote.Source)
		require.NotNil(t, views[0].UpstreamQuote.InputPerMillionUSD)
		require.Equal(t, "needs_review", views[0].PricingStatus, "display enrichment must not clear the gate")
	})

	t.Run("per-image model falls back to catalog tier", func(t *testing.T) {
		perImage := model.MoneyFromFloat(0.002999)
		views := []channelModelPricingView{{
			ModelName:     "qwen-image-3.0",
			Provider:      "alibaba-bailian",
			PricingSource: helpSource,
			PricingStatus: "needs_review",
			Official: &model.ChannelOfficialPricing{
				Source: helpSource,
				Unit:   "per_image",
				Tiers:  []model.ChannelPricingTier{{Unit: "per_image", InputPerMillionUSD: &perImage}},
			},
		}}
		enrichBailianCatalogChannelQuote(views)

		require.NotNil(t, views[0].UpstreamQuote)
		require.Equal(t, "CHANNEL_CATALOG", views[0].UpstreamQuote.PriceBasis)
		require.Equal(t, "per_image", views[0].UpstreamQuote.Unit)
	})

	t.Run("replaces OFFICIAL_REFERENCE placeholder but keeps derived quotes", func(t *testing.T) {
		value := model.MoneyFromFloat(0.12)
		base := channelModelPricingView{
			ModelName:     "qwen3.8-flash",
			Provider:      "alibaba-bailian",
			PricingSource: helpSource,
			Official: &model.ChannelOfficialPricing{
				Tiers: []model.ChannelPricingTier{{Unit: "per_1m_token", InputPerMillionUSD: &value}},
			},
		}

		placeholder := base
		placeholder.UpstreamQuote = &channelUpstreamQuoteView{PriceBasis: "OFFICIAL_REFERENCE"}
		placeholderViews := []channelModelPricingView{placeholder}
		enrichBailianCatalogChannelQuote(placeholderViews)
		require.Equal(t, "CHANNEL_CATALOG", placeholderViews[0].UpstreamQuote.PriceBasis)

		derived := base
		derived.UpstreamQuote = &channelUpstreamQuoteView{PriceBasis: "DERIVED_FROM_RATIOS", Source: "uterroute-official"}
		derivedViews := []channelModelPricingView{derived}
		enrichBailianCatalogChannelQuote(derivedViews)
		require.Equal(t, "DERIVED_FROM_RATIOS", derivedViews[0].UpstreamQuote.PriceBasis)
		require.Equal(t, "uterroute-official", derivedViews[0].UpstreamQuote.Source)
	})

	// 历史快照里可能残留 OFFICIAL_REFERENCE 占位符；百炼富化不得把它改写成
	// CHANNEL_CATALOG。生产代码已不再生成该 basis，这里只锁历史数据兼容性。
	t.Run("non-Bailian legacy OFFICIAL_REFERENCE row is untouched", func(t *testing.T) {
		value := model.MoneyFromFloat(0.09)
		views := []channelModelPricingView{{
			ModelName:     "claude-fable-5",
			Provider:      "uterroute",
			PricingSource: "uterroute-expression",
			PricingStatus: "needs_review",
			Official: &model.ChannelOfficialPricing{
				Source: "uterroute-expression",
				Tiers:  []model.ChannelPricingTier{{Unit: "per_1m_token", InputPerMillionUSD: &value}},
			},
			UpstreamQuote: &channelUpstreamQuoteView{PriceBasis: "OFFICIAL_REFERENCE", Source: "uterroute-expression"},
		}}
		enrichBailianCatalogChannelQuote(views)
		require.Equal(t, "OFFICIAL_REFERENCE", views[0].UpstreamQuote.PriceBasis, "Uter Route legacy fallback must stay non-displayable")
	})
}

// 倍率字段只能作为推导依据，不得进入官方绝对价对象。
func TestOfficialTierFromReferenceRejectsRatioFields(t *testing.T) {
	cases := []struct {
		name  string
		entry map[string]float64
	}{
		{name: "model ratio", entry: map[string]float64{"model_ratio": 0.06}},
		{name: "official ratio", entry: map[string]float64{"official_ratio": 0.06}},
		{name: "completion ratio only", entry: map[string]float64{"completion_ratio": 3}},
		{name: "cache ratio only", entry: map[string]float64{"cache_ratio": 0.2}},
		{name: "create cache ratio only", entry: map[string]float64{"create_cache_ratio": 0.4}},
		{name: "ratios mixed", entry: map[string]float64{
			"model_ratio": 0.06, "completion_ratio": 3, "cache_ratio": 0.2,
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, ok, derived := officialTierFromReference(tc.entry)
			require.False(t, ok)
			require.False(t, derived)
		})
	}
}
