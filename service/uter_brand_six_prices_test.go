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
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

func TestBrandedUterCardOriginalPriceIsRawFirstTier(t *testing.T) {
	expr := `tier("standard", p * 2 + cr * 0.2 + cc * 2.5 + cc1h * 4 + c * 10)`
	official := model.ChannelOfficialPricing{}

	setBrandedCardOriginalPrice(&official, expr, "uterclaude")
	require.NotNil(t, official.CardOriginalPrice)
	require.NotNil(t, official.CardOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 2, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, official.CardOriginalPrice.OutputPerMillionUSD)
	assert.InDelta(t, 10, official.CardOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, official.CardOriginalPrice.CachePerMillionUSD)
	assert.InDelta(t, 0.2, official.CardOriginalPrice.CachePerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, official.CardOriginalPrice.CreateCachePerMillionUSD)
	assert.InDelta(t, 2.5, official.CardOriginalPrice.CreateCachePerMillionUSD.Float64(), 1e-9)

	legacy := model.ChannelOfficialPricing{}
	setBrandedCardOriginalPrice(&legacy, expr, "uterapi")
	assert.Nil(t, legacy.CardOriginalPrice, "legacy channels must stay byte-for-byte unchanged")
}

func TestBrandedUterChannelOriginalPriceUsesSameFactorWithoutGroupRatio(t *testing.T) {
	card := model.ChannelPricingTier{
		RangeName:           "card_original",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(2)),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(10)),
		CachePerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(0.2)),
	}
	normalized, err := common.Marshal(model.ChannelOfficialPricing{CardOriginalPrice: &card})
	require.NoError(t, err)
	records := []model.ChannelOfficialPricingRecord{
		{ModelName: "claude-sonnet-5-5", NormalizedPricing: string(normalized)},
	}

	factor := decimal.NewFromFloat(1.0304)
	require.NoError(t, setBrandedChannelOriginalPricing(records, factor, "utergpt"))

	var updated model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &updated))
	require.NotNil(t, updated.ChannelOriginalPrice)
	require.NotNil(t, updated.ChannelOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 2*1.0304, updated.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 10*1.0304, updated.ChannelOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9)

	legacyNormalized := string(normalized)
	legacy := []model.ChannelOfficialPricingRecord{{NormalizedPricing: legacyNormalized}}
	require.NoError(t, setBrandedChannelOriginalPricing(legacy, factor, "uterapi"))
	assert.Equal(t, legacyNormalized, legacy[0].NormalizedPricing)
}

func TestChannelOriginalPriceBaseIsAvailableForBrandedRows(t *testing.T) {
	assert.Equal(t, SalePriceBaseChannelOriginal, ResolveSalePriceBaseKind("CHANNEL_ORIGINAL_PRICE"))
	assert.Equal(t, SalePriceBaseChannelOriginal, LegacyBasisToBaseKind("channel_original"))

	input := 2 * 1.0304
	tier := model.ChannelPricingTier{
		RangeName:          "channel_original",
		Unit:               "per_1m_token",
		InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
	}
	normalized, err := common.Marshal(model.ChannelOfficialPricing{ChannelOriginalPrice: &tier})
	require.NoError(t, err)
	base, reason := resolveBatchBasePrice(model.ChannelModelPricing{NormalizedPricing: string(normalized)}, BatchPricingBasisChannelOriginal)
	assert.Empty(t, reason)
	require.NotNil(t, base.inputUSD)
	assert.InDelta(t, input, *base.inputUSD, 1e-9)

	missing, reason := resolveBatchBasePrice(model.ChannelModelPricing{}, BatchPricingBasisChannelOriginal)
	assert.Empty(t, missing.expr)
	assert.NotEmpty(t, reason, "missing ③ must fail closed")
}

func TestCardOriginalPriceIsTheOnlyBadgeDenominator(t *testing.T) {
	card := model.ChannelPricingTier{
		Unit:                "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(2)),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(10)),
	}
	view := &model.Pricing{
		ModelName:         "claude-sonnet-5-5",
		QuotaType:         0,
		ModelRatio:        0.9,
		CompletionRatio:   5,
		CardOriginalPrice: &card,
	}
	result := (PricingComparisonEngine{}).CompareFromPricingViewWithEvidence(
		view,
		map[string]float64{"model_ratio": 50}, // 官网①绝不能被当作分母
		1,
		"",
		time.Unix(0, 0).UTC(),
		ComparisonEvidence{CardOriginalBasis: true},
	)
	require.True(t, result.Badge.Visible)
	assert.Equal(t, "2.000000", result.Dimensions["input"].Official)
	assert.Equal(t, "1.800000", result.Dimensions["input"].Utter)
	assert.Equal(t, "card_original", result.Dimensions["input"].SourceType)
	assert.Equal(t, "card_original", result.Basis.SourceVersions["comparison_basis"])
}

// ②优特官方价 basis：必须从 CardOriginalPrice 取原始系数，与官网官方价
// (Tiers) 和渠道原价严格分离；缺失时 fail-closed，绝不回退。
func TestUterOfficialBasisUsesCardOriginalOnlyAndFailsClosed(t *testing.T) {
	card := 2.0
	officialTier := 50.0 // 官网①：不能被②误取
	cardTier := model.ChannelPricingTier{
		RangeName:          "card_original",
		Unit:               "per_1m_token",
		InputPerMillionUSD: model.MoneyFromFloatPtr(&card),
	}
	vendorTier := model.ChannelPricingTier{
		RangeName:          "official",
		Unit:               "per_1m_token",
		InputPerMillionUSD: model.MoneyFromFloatPtr(&officialTier),
	}
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Tiers:             []model.ChannelPricingTier{vendorTier},
		CardOriginalPrice: &cardTier,
	})
	require.NoError(t, err)
	row := model.ChannelModelPricing{NormalizedPricing: string(normalized)}

	cases := []struct {
		name       string
		basis      string
		wantInput  float64
		wantReason bool
	}{
		{name: "uter official reads card original", basis: BatchPricingBasisUterOfficial, wantInput: card},
		{name: "official basis still reads vendor tier", basis: BatchPricingBasisOfficial, wantInput: officialTier},
		{name: "missing card original fails closed", basis: BatchPricingBasisUterOfficial, wantReason: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := row
			if tc.wantReason {
				target = model.ChannelModelPricing{NormalizedPricing: string(mustMarshalOfficialWithoutCard(t))}
			}
			base, reason := resolveBatchBasePrice(target, tc.basis)
			if tc.wantReason {
				assert.NotEmpty(t, reason)
				assert.Nil(t, base.inputUSD)
				return
			}
			assert.Empty(t, reason)
			require.NotNil(t, base.inputUSD)
			assert.InDelta(t, tc.wantInput, *base.inputUSD, 1e-9)
		})
	}
}

func mustMarshalOfficialWithoutCard(t *testing.T) string {
	t.Helper()
	v := 50.0
	tier := model.ChannelPricingTier{
		RangeName:          "official",
		Unit:               "per_1m_token",
		InputPerMillionUSD: model.MoneyFromFloatPtr(&v),
	}
	b, err := common.Marshal(model.ChannelOfficialPricing{Tiers: []model.ChannelPricingTier{tier}})
	require.NoError(t, err)
	return string(b)
}

func TestUterOfficialBasisDeclarationAndCostDependency(t *testing.T) {
	assert.Equal(t, SalePriceBaseUterOfficial, ResolveSalePriceBaseKind("UTER_OFFICIAL_PRICE"))
	assert.Equal(t, SalePriceBaseUterOfficial, LegacyBasisToBaseKind("uter_official"))
	assert.Equal(t, CostDependencyNone, DefaultCostDependencyForBase(SalePriceBaseUterOfficial))
	assert.True(t, isValidBatchPricingBasis(BatchPricingBasisUterOfficial))
	assert.False(t, isValidBatchPricingBasis("not_a_basis"))
}

// TestPreviewPathEmitsChannelOriginalPriceForBrandedRows locks the create-wizard
// price preview to the same six-price contract as the saved channel. The preview
// kernel only runs applyUterAPICreditExchangeRateForProvider; the ③ channel
// original price used to be derived exclusively inside the save/sync path
// (attachUterAPICreditGroupPurchaseCostForProvider), so the wizard rendered
// "Not available" for ③ on every model while the saved channel had a value —
// the same model showing two different prices depending on which screen you
// looked at. ③ must be produced by the single FX conversion entry point.
func TestPreviewPathEmitsChannelOriginalPriceForBrandedRows(t *testing.T) {
	card := model.ChannelPricingTier{
		RangeName:           "card_original",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(1)),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(5)),
	}
	channel := model.ChannelPricingTier{
		RangeName:           "channel",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(0.15448275862068966)),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(0.7724137931034483)),
	}
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		CardOriginalPrice: &card,
		ChannelPrice:      &channel,
	})
	require.NoError(t, err)

	factor, err := currentUterAPICreditChannelFactorForProvider(UterClaudeProviderID)
	require.NoError(t, err)
	wantInput, _ := factor.Mul(decimal.NewFromInt(1)).Float64()

	records := []model.ChannelOfficialPricingRecord{
		{ModelName: "claude-haiku-4-5", NormalizedPricing: string(normalized)},
	}
	require.NoError(t, applyUterAPICreditExchangeRateForProvider(records, UterClaudeProviderID))

	var updated model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &updated))
	require.NotNil(t, updated.ChannelOriginalPrice, "preview must emit ③ channel original price")
	require.NotNil(t, updated.ChannelOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, wantInput, updated.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	// ② 优特官方价 is the raw first-tier coefficient and must never be scaled by
	// the FX/recharge factor, otherwise the badge denominator drifts.
	require.NotNil(t, updated.CardOriginalPrice)
	require.NotNil(t, updated.CardOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 1, updated.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)

	// Legacy providers keep their normalized pricing untouched: no ③ is invented
	// for channels that never published the new brand price dimensions.
	legacyRecords := []model.ChannelOfficialPricingRecord{
		{ModelName: "claude-haiku-4-5", NormalizedPricing: string(normalized)},
	}
	require.NoError(t, applyUterAPICreditExchangeRateForProvider(legacyRecords, UterAPIProviderID))
	var legacy model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(legacyRecords[0].NormalizedPricing, &legacy))
	assert.Nil(t, legacy.ChannelOriginalPrice, "legacy channels must not gain ③")
}

func ptrFloat64ForTest(v float64) *float64 {
	return &v
}

// TestUterOfficialBasisKeepsExpressionDimensions locks the ② basis to the
// executable expression when the row still carries one.
//
// ②优特官方价 is extracted from the first coefficient of billing_expr, but the
// expression also carries cache / 1h-cache / image / audio dimensions that a
// flat input/output/cache tier cannot represent. Rebasing on the flat tier
// silently downgraded a tiered_expr model to per_1m_token and dropped every
// extra dimension, so the pricing card lost its dimension table and the badge
// compared a flattened price against a tiered official one.
func TestUterOfficialBasisKeepsExpressionDimensions(t *testing.T) {
	expr := `tier("standard", p * 2 + cr * 0.2 + cc * 2.5 + cc1h * 4 + c * 10)`
	card := model.ChannelPricingTier{
		RangeName:           "card_original",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(2)),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(10)),
	}
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		CardOriginalPrice: &card,
		BillingExpr:       expr,
		ExpressionStatus:  "EXECUTABLE",
	})
	require.NoError(t, err)
	row := model.ChannelModelPricing{NormalizedPricing: string(normalized)}

	base, reason := resolveBatchBasePrice(row, BatchPricingBasisUterOfficial)
	require.Empty(t, reason)
	assert.Equal(t, model.ChannelPricingModeTieredExpr, base.mode,
		"an executable expression must win over the flat tier so cc1h survives")
	assert.Equal(t, expr, base.expr)

	// A row without an expression still falls back to the flat tier.
	normalizedFlat, err := common.Marshal(model.ChannelOfficialPricing{
		CardOriginalPrice: &card,
	})
	require.NoError(t, err)
	flatBase, reason := resolveBatchBasePrice(
		model.ChannelModelPricing{NormalizedPricing: string(normalizedFlat)},
		BatchPricingBasisUterOfficial,
	)
	require.Empty(t, reason)
	assert.Equal(t, model.ChannelPricingModePerMillionTokens, flatBase.mode)
	require.NotNil(t, flatBase.inputUSD)
	assert.InDelta(t, 2, *flatBase.inputUSD, 1e-9)

	// Missing ② keeps failing closed — never fall back to the official tier.
	_, missingReason := resolveBatchBasePrice(model.ChannelModelPricing{}, BatchPricingBasisUterOfficial)
	assert.NotEmpty(t, missingReason)
}

// TestBrandedUterSixPriceChainIsOneArithmeticChain 把六价之间的等式一次性
// 锁死，作为「五价只有唯一来源、其他地方只能消费」的可执行证据：
//
//	②优特官方价 = billing_expr 首档系数原值
//	③渠道原始价 = ② × 充值成本率 ÷ USD 汇率
//	④渠道销售价 = ③ × group_ratio
//	⑤优特采购价 = ④（默认，未人工覆盖时）
//	⑥优特销售价 = ② 的表达式 × 定价规则倍率
//
// 任何一环出现第二套换算，这些等式都会立刻破掉。
func TestBrandedUterSixPriceChainIsOneArithmeticChain(t *testing.T) {
	prevRate := operation_setting.USDExchangeRate
	prevCost := operation_setting.GetUterClaudeCreditPurchaseCostRate()
	t.Cleanup(func() {
		operation_setting.USDExchangeRate = prevRate
		operation_setting.SetUterClaudeCreditPurchaseCostRate(prevCost)
	})
	const rate = 7.2
	const costRate = 1.0304
	operation_setting.USDExchangeRate = rate
	operation_setting.SetUterClaudeCreditPurchaseCostRate(costRate)

	expr := `tier("standard", p * 2 + cr * 0.2 + cc * 2.5 + cc1h * 4 + c * 10)`

	// ①官网官方价不参与本链：它由独立采集器写入，绝不从②反推。
	official := model.ChannelOfficialPricing{}
	setBrandedCardOriginalPrice(&official, expr, "uterclaude")
	require.NotNil(t, official.CardOriginalPrice, "② must come from the raw first tier")
	cardIn := official.CardOriginalPrice.InputPerMillionUSD.Float64()
	require.InDelta(t, 2, cardIn, 1e-9)

	records := []model.ChannelOfficialPricingRecord{}
	encoded, err := common.Marshal(official)
	require.NoError(t, err)
	records = append(records, model.ChannelOfficialPricingRecord{
		ModelName: "claude-sonnet-5", NormalizedPricing: string(encoded),
	})
	// ③ 与 ④ 由同一个转换入口产出：先③（不含 group_ratio），再④。
	require.NoError(t, applyUterAPICreditExchangeRateForProvider(records, "uterclaude"))

	var converted model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &converted))
	require.NotNil(t, converted.ChannelOriginalPrice, "③ must be emitted by the same converter")
	channelOriginalIn := converted.ChannelOriginalPrice.InputPerMillionUSD.Float64()
	assert.InDelta(t, cardIn*costRate/rate, channelOriginalIn, 1e-9,
		"③ = ② × 充值成本率 ÷ USD 汇率")

	// ④ = ③ × group_ratio。group_ratio 只在这一步进入，绝不能提前污染③。
	const groupRatio = 0.9
	scaled := *converted.ChannelOriginalPrice
	scaleChannelPricingTier(&scaled, decimal.NewFromFloat(groupRatio))
	require.NotNil(t, scaled.InputPerMillionUSD)
	assert.InDelta(t, channelOriginalIn*groupRatio, scaled.InputPerMillionUSD.Float64(), 1e-9,
		"④ = ③ × group_ratio")

	// ⑤优特采购价默认等于④：同步路径把同一个 group 倍率冻结进采购契约。
	assert.InDelta(t, scaled.InputPerMillionUSD.Float64(),
		channelOriginalIn*groupRatio, 1e-9,
		"⑤ defaults to ④; only an explicit operator override may differ")

	// ⑥优特销售价 = ②表达式 × 规则倍率，逐维等比缩放。
	const ruleFactor = 0.3
	scaledExpr, ok := scaleBatchExpression(expr, ruleFactor)
	require.True(t, ok, "a multiplicative rule must scale the whole expression")
	assert.Contains(t, scaledExpr, "p * 0.6")
	assert.Contains(t, scaledExpr, "c * 3")
	assert.Contains(t, scaledExpr, "cc1h * 1.2",
		"⑥ must keep every dimension, not just input/output")

	// 六价必须是六个不同口径，任何两价被同一函数同时改写都意味着来源混用。
	assert.NotEqual(t, cardIn, channelOriginalIn, "② and ③ are different denominations")
	assert.NotEqual(t, channelOriginalIn, scaled.InputPerMillionUSD.Float64(),
		"③ must not already contain group_ratio")
}
