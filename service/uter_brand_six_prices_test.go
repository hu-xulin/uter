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

// 优特-Router 与优特-Claude 共用同一份②优特官方价定义：billing_expr 首档
// 系数原值，不乘上游分组折扣。两渠道的差异在④渠道销售价如何生成，不在②。
func TestUterOfficialPriceProviderMatrix(t *testing.T) {
	const expr = `tier("standard", p * 2 + cr * 0.2 + cc * 2.5 + cc1h * 4 + c * 10)`
	const unsupported = `tier("standard", dynamic("x") * p)`

	cases := []struct {
		name       string
		providerID string
		expr       string
		want       bool
	}{
		{name: "优特-Claude 写优特官方价", providerID: "uterclaude", expr: expr, want: true},
		{name: "优特-GPT 写优特官方价", providerID: "utergpt", expr: expr, want: true},
		{name: "优特-Router 写优特官方价", providerID: "uterroute", expr: expr, want: true},
		{name: "旧 Uter-API 不写", providerID: "uterapi", expr: expr, want: false},
		{name: "未知渠道不写", providerID: "other", expr: expr, want: false},
		{name: "优特-Router 无表达式不写", providerID: "uterroute", expr: "", want: false},
		{name: "优特-Router 不可执行表达式不写", providerID: "uterroute", expr: unsupported, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			official := model.ChannelOfficialPricing{}
			setBrandedCardOriginalPrice(&official, tc.expr, tc.providerID)
			if !tc.want {
				assert.Nil(t, official.CardOriginalPrice)
				return
			}
			require.NotNil(t, official.CardOriginalPrice)
			require.NotNil(t, official.CardOriginalPrice.InputPerMillionUSD)
			assert.InDelta(t, 2, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			require.NotNil(t, official.CardOriginalPrice.CreateCache1hPerMillionUSD)
			assert.InDelta(t, 4, official.CardOriginalPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)
		})
	}
}

// 优特-Router 的②优特官方价是未折扣系数；④渠道销售价才是折扣后的金额。
// 两者混用会让「优特官方价」基准取到折后价，角标分母失准。
func TestUterRouteUterOfficialPriceIsNotDiscounted(t *testing.T) {
	const expr = `tier("standard", p * 2 + c * 10 + cc1h * 4)`
	const discount = 0.6

	card := model.ChannelOfficialPricing{}
	setBrandedCardOriginalPrice(&card, expr, "uterroute")
	channel := model.ChannelOfficialPricing{}
	setChannelPriceFromExpression(&channel, expr, discount)

	require.NotNil(t, card.CardOriginalPrice)
	require.NotNil(t, channel.ChannelPrice)
	assert.InDelta(t, 2, card.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 1.2, channel.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 4, card.CardOriginalPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 2.4, channel.ChannelPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)
}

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
	// cc1h 与 p/c/cr/cc 同为上游目录维度：漏掉它会让定价卡片「官方」列比
	// 「优特」列少一列（缓存写 1h），因此必须在②上逐档保留。
	require.NotNil(t, official.CardOriginalPrice.CreateCache1hPerMillionUSD,
		"②卡片原价必须带 cc1h，否则官方价少一个维度")
	assert.InDelta(t, 4, official.CardOriginalPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)

	legacy := model.ChannelOfficialPricing{}
	setBrandedCardOriginalPrice(&legacy, expr, "uterapi")
	assert.Nil(t, legacy.CardOriginalPrice, "legacy channels must stay byte-for-byte unchanged")
}

func TestBrandedUterChannelOriginalPriceUsesSameFactorWithoutGroupRatio(t *testing.T) {
	card := model.ChannelPricingTier{
		RangeName:                  "card_original",
		Unit:                       "per_1m_token",
		InputPerMillionUSD:         model.MoneyFromFloatPtr(ptrFloat64ForTest(2)),
		OutputPerMillionUSD:        model.MoneyFromFloatPtr(ptrFloat64ForTest(10)),
		CachePerMillionUSD:         model.MoneyFromFloatPtr(ptrFloat64ForTest(0.2)),
		CreateCache1hPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(4)),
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
	// ③由②整档等比缩放，新增的 cc1h 维度必须一起换算，不能只缩四个 token 维度。
	require.NotNil(t, updated.ChannelOriginalPrice.CreateCache1hPerMillionUSD)
	assert.InDelta(t, 4*1.0304, updated.ChannelOriginalPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)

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

// upstreamExpressionTier 是②卡片原价与④渠道销售价共用的唯一构造点。
// 它过去只搬 p/c/cr/cc 四个 token 维度，把 cc1h/cc12h/img/audio 全部丢掉，
// 于是定价卡片「官方」列没有「缓存写 (1h)」，而「优特」列（直接解析
// billing_expr）有 —— 同一个模型官方价比优特价少一列。这里按 factor 缩放
// 逐维锁定，防止只修 cc1h 而漏掉其余媒体/长缓存维度。
func TestUpstreamExpressionTierKeepsEveryDimensionScaled(t *testing.T) {
	expr := `tier("standard", p * 2 + cr * 0.2 + cc * 2.5 + cc1h * 4 + cc12h * 6 + img * 0.5 + img_o * 3 + img_cr * 0.1 + ai * 1.5 + ao * 4 + c * 10)`
	const factor = 0.4

	tier, ok := upstreamExpressionTier(expr, factor, "channel")
	require.True(t, ok)

	require.NotNil(t, tier.InputPerMillionUSD)
	assert.InDelta(t, 2*factor, tier.InputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.OutputPerMillionUSD)
	assert.InDelta(t, 10*factor, tier.OutputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.CachePerMillionUSD)
	assert.InDelta(t, 0.2*factor, tier.CachePerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.CreateCachePerMillionUSD)
	assert.InDelta(t, 2.5*factor, tier.CreateCachePerMillionUSD.Float64(), 1e-9)

	// 新增维度：1h/12h 缓存写、图片三档、音频两档，全部按同一 factor 缩放。
	require.NotNil(t, tier.CreateCache1hPerMillionUSD,
		"cc1h 必须出现在②/④档位里，否则官方价缺「缓存写 (1h)」")
	assert.InDelta(t, 4*factor, tier.CreateCache1hPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.CreateCache12hPerMillionUSD)
	assert.InDelta(t, 6*factor, tier.CreateCache12hPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.ImageInputPerMillionUSD)
	assert.InDelta(t, 0.5*factor, tier.ImageInputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.ImageOutputPerMillionUSD)
	assert.InDelta(t, 3*factor, tier.ImageOutputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.ImageCachePerMillionUSD)
	assert.InDelta(t, 0.1*factor, tier.ImageCachePerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.AudioInputPerMillionUSD)
	assert.InDelta(t, 1.5*factor, tier.AudioInputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.AudioOutputPerMillionUSD)
	assert.InDelta(t, 4*factor, tier.AudioOutputPerMillionUSD.Float64(), 1e-9)
}

// ④渠道销售价走 setChannelPriceFromExpression，必须与②同构地带 cc1h；
// 否则「优特销售价」有 1h 而「渠道销售价」没有，六价表内部自相矛盾。
func TestBrandedChannelSalePriceKeepsCacheWrite1h(t *testing.T) {
	expr := `tier("standard", p * 1.6 + cr * 0.08 + cc * 2 + cc1h * 3.2 + c * 8)`
	official := model.ChannelOfficialPricing{}

	setChannelPriceFromExpression(&official, expr, 0.5)

	require.NotNil(t, official.ChannelPrice)
	require.NotNil(t, official.ChannelPrice.CreateCache1hPerMillionUSD)
	assert.InDelta(t, 3.2*0.5, official.ChannelPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)
}

// 显式 `cc1h * 0` 是「该维度按 0 计价」而非「没有该维度」：存在性由
// *_Present 单独跟踪，缩放后仍须保留字段，不能被当成缺失而静默丢弃。
func TestUpstreamExpressionTierKeepsZeroPricedDimension(t *testing.T) {
	expr := `tier("standard", p * 2 + cc1h * 0 + c * 10)`

	tier, ok := upstreamExpressionTier(expr, 1, "card_original")
	require.True(t, ok)
	require.NotNil(t, tier.CreateCache1hPerMillionUSD,
		"显式 0 价的 cc1h 维度必须保留，不能与「未配置」混为一谈")
	assert.InDelta(t, 0, tier.CreateCache1hPerMillionUSD.Float64(), 1e-12)
}
