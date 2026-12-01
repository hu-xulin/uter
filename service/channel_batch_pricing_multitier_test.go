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
package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// bailianMultiTierRow mirrors a real Alibaba Bailian video model: the official
// list price is a two-resolution tier, and the derived sale price is an
// EXECUTABLE tiered_expr equal to the official amounts (no default markup).
func bailianMultiTierRow(t *testing.T) model.ChannelModelPricing {
	t.Helper()
	official720 := 0.09009009009009009
	official1080 := 0.15015015015015015
	normalized := model.ChannelOfficialPricing{
		Currency: "CNY", Unit: "per_second", PriceKind: "OFFICIAL_LIST",
		Source: "bailian-channel",
		Tiers: []model.ChannelPricingTier{
			{RangeName: "Default|有声视频|720P", Unit: "per_second", PerUnitUSD: model.MoneyFromFloatPtr(&official720)},
			{RangeName: "Default|有声视频|1080P", Unit: "per_second", PerUnitUSD: model.MoneyFromFloatPtr(&official1080)},
		},
		ComponentPrices: []model.ChannelPricingComponent{
			{Type: "video_ratio_720p", Unit: "per_second", USD: model.MoneyFromFloat(official720)},
			{Type: "video_ratio_1080p", Unit: "per_second", USD: model.MoneyFromFloat(official1080)},
		},
	}
	normalizedRaw, err := common.Marshal(normalized)
	require.NoError(t, err)
	internal := model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: `tier("bailian-video", u("seconds") * (u("resolution") == "720P" ? 0.09009009 : 0.15015015))`,
		Source:      "bailian-channel",
	}
	internalRaw, err := common.Marshal(internal)
	require.NoError(t, err)
	return model.ChannelModelPricing{
		ChannelId: 1302, ModelName: "wan2.6-i2v", Provider: "Alibaba Bailian",
		Currency: "USD", PricingSource: "bailian-channel",
		NormalizedPricing: string(normalizedRaw),
		InternalPricing:   string(internalRaw),
		PricingStatus:     model.ChannelPricingStatusConfigured,
	}
}

// Regression: an operator setting "official basis x0.6" on a multi-tier
// Bailian model must scale EVERY official tier, not skip the row. Before the
// fix resolveBatchBasePrice returned "multiple official price tiers require
// review" and the batch applied to 0 models.
func TestResolveBatchBasePriceBailianMultiTierOfficialUsesExpression(t *testing.T) {
	row := bailianMultiTierRow(t)
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Empty(t, reason, "multi-tier official price with executable sale expression must not be skipped")
	require.Equal(t, model.ChannelPricingModeTieredExpr, base.mode)
	require.NotEmpty(t, base.expr)
	// The base expression must be the OFFICIAL price, so applying x0.6 yields
	// 0.6x the official price on every tier.
	require.Contains(t, base.expr, "0.09009009")
	require.Contains(t, base.expr, "0.15015015")
}

// Regression: batch multiply on the multi-tier official base scales every
// resolution coefficient (0.09->0.054, 0.15->0.09), keeping the expression
// executable.
func TestApplyBatchRuleBailianMultiTierScalesEveryTier(t *testing.T) {
	row := bailianMultiTierRow(t)
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Empty(t, reason)

	factor, ok := batchExpressionFactor(BatchPricingModeMultiply, 0.6)
	require.True(t, ok)
	scaled, ok := scaleBatchExpression(base.expr, factor)
	require.True(t, ok)
	require.Contains(t, scaled, "0.05405405")
	require.Contains(t, scaled, "0.09009009")
	require.True(t, NormalizeUpstreamExpression(scaled).Executable)
}
