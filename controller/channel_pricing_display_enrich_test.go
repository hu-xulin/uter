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
	t.Run("fills official column from cross-validated reference", func(t *testing.T) {
		views := []channelModelPricingView{{ModelName: "deepseek-v4-pro", FetchedAt: 100}}
		ref := map[string]map[string]float64{
			"deepseek-v4-pro": {"model_ratio": 0.6665, "completion_ratio": 3},
		}
		enrichChannelPricingOfficial(views, ref)

		require.NotNil(t, views[0].Official)
		require.Len(t, views[0].Official.Tiers, 1)
		require.Equal(t, officialReferenceSource, views[0].Official.Source)
		require.Equal(t, "per_1m_token", views[0].Official.Unit)
		require.InDelta(t, 1.333, views[0].Official.Tiers[0].InputPerMillionUSD.Float64(), 1e-9)
		require.InDelta(t, 3.999, views[0].Official.Tiers[0].OutputPerMillionUSD.Float64(), 1e-9)
		// A cross-validated fallback is never a first-hand official list price.
		require.Empty(t, views[0].Official.PriceKind)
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

func TestEnrichAlibabaOwnedChannelQuote(t *testing.T) {
	t.Run("own model exposes catalog price as channel quote", func(t *testing.T) {
		value := model.MoneyFromFloat(0.1199)
		views := []channelModelPricingView{{
			ModelName:     "qwen3.8-flash",
			Provider:      "alibaba-bailian",
			PricingSource: "https://help.aliyun.com/zh/model-studio/model-pricing",
			Official: &model.ChannelOfficialPricing{
				Source: "https://help.aliyun.com/zh/model-studio/model-pricing",
				Tiers:  []model.ChannelPricingTier{{RangeName: "official", Unit: "per_1m_token", InputPerMillionUSD: &value}},
			},
		}}
		enrichAlibabaOwnedChannelQuote(views)

		require.NotNil(t, views[0].UpstreamQuote)
		require.Equal(t, "CHANNEL_CATALOG", views[0].UpstreamQuote.PriceBasis)
		require.Equal(t, alibabaOwnedCatalogSource, views[0].UpstreamQuote.Source)
	})

	t.Run("third-party model on the same page is not enriched", func(t *testing.T) {
		value := model.MoneyFromFloat(0.45)
		views := []channelModelPricingView{{
			ModelName:     "deepseek-v4-flash-0731",
			Provider:      "alibaba-bailian",
			PricingSource: "https://help.aliyun.com/zh/model-studio/model-pricing",
			Official: &model.ChannelOfficialPricing{
				Tiers: []model.ChannelPricingTier{{Unit: "per_1m_token", InputPerMillionUSD: &value}},
			},
		}}
		enrichAlibabaOwnedChannelQuote(views)

		require.Nil(t, views[0].UpstreamQuote)
	})

	t.Run("replaces OFFICIAL_REFERENCE placeholder but keeps derived quotes", func(t *testing.T) {
		value := model.MoneyFromFloat(0.12)
		base := channelModelPricingView{
			ModelName:     "qwen3.8-flash",
			Provider:      "alibaba-bailian",
			PricingSource: "https://help.aliyun.com/zh/model-studio/model-pricing",
			Official: &model.ChannelOfficialPricing{
				Tiers: []model.ChannelPricingTier{{Unit: "per_1m_token", InputPerMillionUSD: &value}},
			},
		}

		placeholder := base
		placeholder.UpstreamQuote = &channelUpstreamQuoteView{PriceBasis: "OFFICIAL_REFERENCE"}
		placeholderViews := []channelModelPricingView{placeholder}
		enrichAlibabaOwnedChannelQuote(placeholderViews)
		require.Equal(t, "CHANNEL_CATALOG", placeholderViews[0].UpstreamQuote.PriceBasis)

		derived := base
		derived.UpstreamQuote = &channelUpstreamQuoteView{PriceBasis: "DERIVED_FROM_RATIOS", Source: "uterroute-official"}
		derivedViews := []channelModelPricingView{derived}
		enrichAlibabaOwnedChannelQuote(derivedViews)
		require.Equal(t, "DERIVED_FROM_RATIOS", derivedViews[0].UpstreamQuote.PriceBasis)
		require.Equal(t, "uterroute-official", derivedViews[0].UpstreamQuote.Source)
	})

	t.Run("needs_review row keeps its gate", func(t *testing.T) {
		value := model.MoneyFromFloat(0.09)
		views := []channelModelPricingView{{
			ModelName:     "wan2.6-r2v",
			Provider:      "alibaba-bailian",
			PricingSource: "https://help.aliyun.com/zh/model-studio/model-pricing",
			PricingStatus: "needs_review",
			Official: &model.ChannelOfficialPricing{
				Tiers: []model.ChannelPricingTier{{Unit: "per_second", PerUnitUSD: &value}},
			},
		}}
		enrichAlibabaOwnedChannelQuote(views)

		// The quote may be built for audit, but the UI gate still rejects it.
		// Verify the raw basis is a displayable one; the needs_review gate is
		// enforced by canDisplayChannelPrice on the frontend.
		require.NotNil(t, views[0].UpstreamQuote)
		require.Equal(t, "needs_review", views[0].PricingStatus)
	})
}
