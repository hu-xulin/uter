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

// bailianPerImageRow mirrors qwen-image-3.0-pro: 优特官方价(card_original_price)
// 的标量 per_unit_usd 取的是 input_token 价, 真正的图像生成费在
// component_prices 里按 1k/2k 分档. 批量定价必须以组件价重建表达式, 否则
// 销售价会用文本价记 per_call, 图像主费完全丢失.
func bailianPerImageRow(t *testing.T) model.ChannelModelPricing {
	t.Helper()
	inputUSD := 0.0029940119760479
	standard1k := 0.0374251497005988
	standard2k := 0.0748502994011976
	card := model.ChannelPricingTier{
		RangeName: "card_original", Unit: "per_image",
		PerUnitUSD: model.MoneyFromFloatPtr(&inputUSD),
	}
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_image", PriceKind: "OFFICIAL_LIST",
		Source:            "bailian-channel",
		CardOriginalPrice: &card,
		ComponentPrices: []model.ChannelPricingComponent{
			{Name: "1k", Type: "image_standard", Unit: "per_image", USD: model.MoneyFromFloat(standard1k)},
			{Name: "2k", Type: "image_standard", Unit: "per_image", USD: model.MoneyFromFloat(standard2k)},
		},
	}
	normalizedRaw, err := common.Marshal(normalized)
	require.NoError(t, err)
	return model.ChannelModelPricing{
		ChannelId: 1508, ModelName: "qwen-image-3.0-pro", Provider: "uterbailian",
		Currency: "USD", PricingSource: "bailian-channel",
		NormalizedPricing: string(normalizedRaw),
		PricingStatus:     model.ChannelPricingStatusConfigured,
	}
}

// Regression: 优特官方价 basis 下, per-image 模型必须以组件价重建可执行
// 表达式基准, 而不是退回 input_token 标量的 per_call. 修复前
// resolveBatchBasePrice 走 batchBaseFromTier 得到 0.002994 的 per_image,
// 批量 x0.8 后写成 per_call=0.0024, 图像费 0.0374/0.0749 全部丢失.
func TestResolveBatchBasePriceBailianPerImageUsesComponents(t *testing.T) {
	row := bailianPerImageRow(t)
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisUterOfficial)
	require.Empty(t, reason, "per-image official price with components must not fall back to scalar tier")
	require.Equal(t, model.ChannelPricingModeTieredExpr, base.mode)
	require.NotEmpty(t, base.expr)
	require.Contains(t, base.expr, "0.0374251497005988")
	require.Contains(t, base.expr, "0.0748502994011976")
	require.True(t, NormalizeUpstreamExpression(base.expr).Executable)
}

// 横向覆盖: per_second 视频任务同样必须以组件价重建多分辨率表达式,
// 而不是退回标量 per_second(input_token 价).
func TestResolveBatchBasePriceBailianPerSecondUsesComponents(t *testing.T) {
	inputUSD := 0.0029940119760479
	card := model.ChannelPricingTier{
		RangeName: "card_original", Unit: "per_second",
		PerUnitUSD: model.MoneyFromFloatPtr(&inputUSD),
	}
	p720 := 0.09009009
	p1080 := 0.15015015
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_second", PriceKind: "OFFICIAL_LIST",
		Source: "bailian-channel", CardOriginalPrice: &card,
		ComponentPrices: []model.ChannelPricingComponent{
			{Type: "video_ratio_720p", Unit: "per_second", USD: model.MoneyFromFloat(p720)},
			{Type: "video_ratio_1080p", Unit: "per_second", USD: model.MoneyFromFloat(p1080)},
		},
	}
	normalizedRaw, err := common.Marshal(normalized)
	require.NoError(t, err)
	row := model.ChannelModelPricing{
		ChannelId: 1508, ModelName: "wan2.6-i2v", Provider: "uterbailian",
		Currency: "USD", PricingSource: "bailian-channel",
		NormalizedPricing: string(normalizedRaw),
		PricingStatus:     model.ChannelPricingStatusConfigured,
	}
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisUterOfficial)
	require.Empty(t, reason)
	require.Equal(t, model.ChannelPricingModeTieredExpr, base.mode)
	require.Contains(t, base.expr, "0.09009009")
	require.Contains(t, base.expr, "0.15015015")
	require.True(t, NormalizeUpstreamExpression(base.expr).Executable)
}

// fail-closed: 任务型 card 若组件价无法重建表达式, 不得静默退回文本标量.
func TestResolveBatchBasePriceBailianTaskRejectsUnreconstructableComponents(t *testing.T) {
	inputUSD := 0.0029940119760479
	card := model.ChannelPricingTier{
		RangeName: "card_original", Unit: "per_image",
		PerUnitUSD: model.MoneyFromFloatPtr(&inputUSD),
	}
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_image", PriceKind: "OFFICIAL_LIST",
		Source: "bailian-channel", CardOriginalPrice: &card,
		ComponentPrices: []model.ChannelPricingComponent{
			{Type: "unknown_variant", Unit: "per_image", USD: model.MoneyFromFloat(0.03)},
		},
	}
	normalizedRaw, err := common.Marshal(normalized)
	require.NoError(t, err)
	row := model.ChannelModelPricing{
		ChannelId: 1508, ModelName: "unknown-task", Provider: "uterbailian",
		Currency: "USD", PricingSource: "bailian-channel",
		NormalizedPricing: string(normalizedRaw),
		PricingStatus:     model.ChannelPricingStatusConfigured,
	}
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisUterOfficial)
	require.Empty(t, base.expr)
	require.NotEmpty(t, reason, "unreconstructable task components must fail closed, not fall back to text scalar")
}

// 根因回归：②卡片原价的 cc1h/cc12h/img_o/img_cr 在平面 ChannelInternalPricing
// 里没有字段。若本行没有可执行表达式，批量定价必须从 card tier 现场组装
// 等价表达式逐系数缩放，不能退回 batchBaseFromTier 静默丢维度。
func TestResolveBatchBasePriceUterOfficialKeepsUnsupportedFlatDimensions(t *testing.T) {
	input := 2.0
	output := 8.0
	cache1h := 4.0
	cache12h := 6.0
	imageOutput := 12.0
	imageCache := 1.0
	card := model.ChannelPricingTier{
		RangeName:                   "card_original",
		Unit:                        "per_1m_token",
		InputPerMillionUSD:          model.MoneyFromFloatPtr(&input),
		OutputPerMillionUSD:         model.MoneyFromFloatPtr(&output),
		CreateCache1hPerMillionUSD:  model.MoneyFromFloatPtr(&cache1h),
		CreateCache12hPerMillionUSD: model.MoneyFromFloatPtr(&cache12h),
		ImageOutputPerMillionUSD:    model.MoneyFromFloatPtr(&imageOutput),
		ImageCachePerMillionUSD:     model.MoneyFromFloatPtr(&imageCache),
	}
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", PriceKind: "OFFICIAL_LIST",
		Source: "bailian-channel", CardOriginalPrice: &card,
	}
	normalizedRaw, err := common.Marshal(normalized)
	require.NoError(t, err)
	row := model.ChannelModelPricing{
		ChannelId: 1508, ModelName: "qwen3.8-max", Provider: "uterbailian",
		Currency: "USD", PricingSource: "bailian-channel",
		NormalizedPricing: string(normalizedRaw),
		PricingStatus:     model.ChannelPricingStatusConfigured,
	}

	base, reason := resolveBatchBasePrice(row, BatchPricingBasisUterOfficial)
	require.Empty(t, reason)
	require.Equal(t, model.ChannelPricingModeTieredExpr, base.mode)
	require.NotEmpty(t, base.expr)
	for _, term := range []string{"cc1h * 4", "cc12h * 6", "img_o * 12", "img_cr * 1"} {
		require.Contains(t, base.expr, term)
	}
	require.True(t, NormalizeUpstreamExpression(base.expr).Executable)
}

// 同类 fail-closed：含 thinking 条件分支的 hybrid tier 不能被无条件系数
// 表达式偷换语义；宁可停下进人工审核，也不能写出丢维度的销售价。
func TestResolveBatchBasePriceUterOfficialRejectsHybridFlatDimensions(t *testing.T) {
	input := 2.0
	cache12h := 6.0
	thinkingInput := 3.0
	card := model.ChannelPricingTier{
		RangeName:                   "card_original",
		Unit:                        "per_1m_token",
		InputPerMillionUSD:          model.MoneyFromFloatPtr(&input),
		CreateCache12hPerMillionUSD: model.MoneyFromFloatPtr(&cache12h),
		ThinkingInputPerMillionUSD:  model.MoneyFromFloatPtr(&thinkingInput),
	}
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", PriceKind: "OFFICIAL_LIST",
		Source: "bailian-channel", CardOriginalPrice: &card,
	}
	normalizedRaw, err := common.Marshal(normalized)
	require.NoError(t, err)
	row := model.ChannelModelPricing{
		ChannelId: 1508, ModelName: "hybrid-model", Provider: "uterbailian",
		Currency: "USD", PricingSource: "bailian-channel",
		NormalizedPricing: string(normalizedRaw),
		PricingStatus:     model.ChannelPricingStatusConfigured,
	}

	base, reason := resolveBatchBasePrice(row, BatchPricingBasisUterOfficial)
	require.Empty(t, base.expr)
	require.NotEmpty(t, reason, "hybrid tier must fail closed instead of losing thinking dimensions")
}
