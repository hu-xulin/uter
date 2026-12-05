package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	"github.com/uter-ai/uter/setting/operation_setting"
)

func TestBailianTierExpressionPreservesContextTiers(t *testing.T) {
	low := 2.0
	lowOut := 8.0
	high := 4.0
	highOut := 16.0
	tiers := []model.ChannelPricingTier{
		{RangeName: "0-32K", MinInputTokens: 0, MaxInputTokens: 32000, Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&low), OutputPerMillionUSD: model.MoneyFromFloatPtr(&lowOut)},
		{RangeName: "32K-128K", MinInputTokens: 32001, MaxInputTokens: 128000, Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&high), OutputPerMillionUSD: model.MoneyFromFloatPtr(&highOut)},
	}
	expr := bailianTierExpression(tiers)
	require.NotEmpty(t, expr)
	snap := &billingexpr.BillingSnapshot{
		ExprString:   expr,
		ExprHash:     billingexpr.ExprHashString(expr),
		QuotaPerUnit: common.QuotaPerUnit,
		ExprVersion:  billingexpr.ExprVersion(expr),
	}
	short, err := billingexpr.ComputeTieredQuotaWithRequest(snap, billingexpr.TokenParams{P: 1000, C: 1000, Len: 1000}, billingexpr.RequestInput{})
	require.NoError(t, err)
	require.Equal(t, "0-32K", short.MatchedTier)
	require.InDelta(t, (1000*low+1000*lowOut)/1_000_000*common.QuotaPerUnit, short.ActualQuotaBeforeGroup, 1e-6)

	long, err := billingexpr.ComputeTieredQuotaWithRequest(snap, billingexpr.TokenParams{P: 1000, C: 1000, Len: 50000}, billingexpr.RequestInput{})
	require.NoError(t, err)
	require.Equal(t, "32K-128K", long.MatchedTier)
	require.InDelta(t, (1000*high+1000*highOut)/1_000_000*common.QuotaPerUnit, long.ActualQuotaBeforeGroup, 1e-6)
}

func TestBailianInternalPricingSkipsMultimodalShapes(t *testing.T) {
	view := model.ChannelOfficialPricing{Tiers: []model.ChannelPricingTier{
		{RangeName: "Default", Unit: "每次", PerUnitUSD: nil},
	}}
	require.Empty(t, bailianInternalPricing(view))
}

func TestBailianTierExpressionRejectsUnsupportedTimeBands(t *testing.T) {
	input := 1.0
	tiers := []model.ChannelPricingTier{
		{RangeName: "Default", TimeBand: "峰时", Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&input)},
		{RangeName: "Default", TimeBand: "非峰时", Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&input)},
	}
	require.Empty(t, bailianTierExpression(tiers))
}

func TestBailianTierExpressionEvaluatesPeakAndOffpeak(t *testing.T) {
	peakInput, peakOutput := 2.0, 8.0
	offInput, offOutput := 1.0, 4.0
	tiers := []model.ChannelPricingTier{
		{RangeName: "Default", TimeBand: "peak", Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&peakInput), OutputPerMillionUSD: model.MoneyFromFloatPtr(&peakOutput)},
		{RangeName: "Default", TimeBand: "offpeak", Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&offInput), OutputPerMillionUSD: model.MoneyFromFloatPtr(&offOutput)},
	}
	expr := bailianTierExpression(tiers)
	require.NotEmpty(t, expr)
	snap := &billingexpr.BillingSnapshot{
		ExprString: expr, ExprHash: billingexpr.ExprHashString(expr),
		QuotaPerUnit: common.QuotaPerUnit, ExprVersion: billingexpr.ExprVersion(expr),
	}
	result, err := billingexpr.ComputeTieredQuotaWithRequest(snap,
		billingexpr.TokenParams{P: 1000, C: 1000, Len: 1000}, billingexpr.RequestInput{})
	require.NoError(t, err)
	location, err := time.LoadLocation("Asia/Shanghai")
	require.NoError(t, err)
	hour := time.Now().In(location).Hour()
	offpeak := hour >= 22 || hour < 8
	if offpeak {
		require.Equal(t, "offpeak:Default", result.MatchedTier)
		require.InDelta(t, (1000*offInput+1000*offOutput)/1_000_000*common.QuotaPerUnit, result.ActualQuotaBeforeGroup, 1e-6)
		return
	}
	require.Equal(t, "peak:Default", result.MatchedTier)
	require.InDelta(t, (1000*peakInput+1000*peakOutput)/1_000_000*common.QuotaPerUnit, result.ActualQuotaBeforeGroup, 1e-6)
}

func TestBailianTierExpressionIncludesCacheCreation(t *testing.T) {
	input := 2.0
	output := 8.0
	cache := 0.4
	createCache := 2.5
	tiers := []model.ChannelPricingTier{{
		RangeName: "Default", Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(&output), CachePerMillionUSD: model.MoneyFromFloatPtr(&cache), CreateCachePerMillionUSD: model.MoneyFromFloatPtr(&createCache),
	}}
	expr := bailianTierExpression(tiers)
	require.NotEmpty(t, expr)
	assert.Contains(t, expr, "cr * 0.4")
	assert.Contains(t, expr, "cc * 2.5")
}

func TestBailianPricingRecordsResolvesExplicitAliases(t *testing.T) {
	prev := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7
	t.Cleanup(func() { operation_setting.USDExchangeRate = prev })

	catalog := &BailianCatalog{
		ChannelID: 7,
		Region:    BailianRegionBeijing,
		FetchedAt: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC),
		Models: []BailianModel{
			{Model: "qwen3.8-flash", Provider: "qwen", Prices: []BailianPriceRange{{
				RangeName: "Default", Prices: []BailianPrice{
					{Type: "input_token", Price: "7", PriceUnit: "每百万tokens", TimeBand: "standard"},
					{Type: "output_token", Price: "21", PriceUnit: "每百万tokens", TimeBand: "standard"},
				},
			}}},
			{Model: "qwen-plus", Provider: "qwen", Prices: []BailianPriceRange{{
				RangeName: "Default", Prices: []BailianPrice{
					{Type: "input_token", Price: "14", PriceUnit: "每百万tokens", TimeBand: "standard"},
					{Type: "output_token", Price: "42", PriceUnit: "每百万tokens", TimeBand: "standard"},
				},
			}}},
		},
	}
	records := BailianPricingRecords(catalog, []string{
		"cmaas-qwen3.8-flash", "qwen-plus-2025-11-05", "unknown-model",
	})
	require.Len(t, records, 2, "explicit aliases resolve, unknown names do not")
	byName := map[string]model.ChannelOfficialPricingRecord{}
	for _, record := range records {
		byName[record.ModelName] = record
	}
	require.Contains(t, byName, "cmaas-qwen3.8-flash")
	require.Contains(t, byName, "qwen-plus-2025-11-05")
	require.Contains(t, byName["cmaas-qwen3.8-flash"].OfficialPricing, "qwen3.8-flash")
}

func TestBailianInternalPricingKeepsAudioAndPerSecondDimensions(t *testing.T) {
	input, output := 2.0, 8.0
	audioIn, audioOut := 16.0, 32.0
	view := model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		ChannelPriceTiers: []model.ChannelPricingTier{{
			RangeName:                "Default",
			Unit:                     "per_1m_token",
			InputPerMillionUSD:       model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD:      model.MoneyFromFloatPtr(&output),
			AudioInputPerMillionUSD:  model.MoneyFromFloatPtr(&audioIn),
			AudioOutputPerMillionUSD: model.MoneyFromFloatPtr(&audioOut),
		}},
	}
	encoded := bailianInternalPricing(view)
	require.NotEmpty(t, encoded)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(encoded, &internal))
	require.Equal(t, model.ChannelPricingModePerMillionTokens, internal.Mode)
	require.NotNil(t, internal.AudioInputUSDPerMillion)
	require.NotNil(t, internal.AudioOutputUSDPerMillion)
	assert.InDelta(t, 16, internal.AudioInputUSDPerMillion.Float64(), 1e-9)
	assert.InDelta(t, 32, internal.AudioOutputUSDPerMillion.Float64(), 1e-9)
	billing, err := model.NormalizeChannelInternalPricing(&internal)
	require.NoError(t, err)
	require.NotNil(t, billing.AudioRatio)
	require.NotNil(t, billing.AudioCompletionRatio)
	assert.InDelta(t, 8, *billing.AudioRatio, 1e-9)
	assert.InDelta(t, 4, *billing.AudioCompletionRatio, 1e-9)

	perSecond := 0.05
	secondView := model.ChannelOfficialPricing{
		Currency: "USD",
		ChannelPriceTiers: []model.ChannelPricingTier{{
			RangeName: "Default", Unit: "per_second", PerUnitUSD: model.MoneyFromFloatPtr(&perSecond),
		}},
	}
	secondEncoded := bailianInternalPricing(secondView)
	require.NotEmpty(t, secondEncoded)
	var secondInternal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(secondEncoded, &secondInternal))
	require.Equal(t, model.ChannelPricingModePerSecond, secondInternal.Mode)
	require.NotNil(t, secondInternal.PerSecondUSD)
	assert.InDelta(t, perSecond, secondInternal.PerSecondUSD.Float64(), 1e-9)
}

func TestBailianThinkingExpressionUsesReasoningTokens(t *testing.T) {
	input, output, thinkingOutput := 2.0, 2.0, 8.0
	tiers := []model.ChannelPricingTier{{
		RangeName: "Default", Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(&output), ThinkingOutputPerMillionUSD: model.MoneyFromFloatPtr(&thinkingOutput),
	}}
	expr := bailianTierExpression(tiers)
	require.NotEmpty(t, expr)
	snap := &billingexpr.BillingSnapshot{
		ExprString: expr, ExprHash: billingexpr.ExprHashString(expr),
		QuotaPerUnit: common.QuotaPerUnit, ExprVersion: billingexpr.ExprVersion(expr),
	}
	normal, err := billingexpr.ComputeTieredQuotaWithRequest(snap,
		billingexpr.TokenParams{P: 1000, C: 1000, Len: 1000}, billingexpr.RequestInput{})
	require.NoError(t, err)
	require.InDelta(t, (1000*input+1000*output)/1_000_000*common.QuotaPerUnit, normal.ActualQuotaBeforeGroup, 1e-6)

	thinking, err := billingexpr.ComputeTieredQuotaWithRequest(snap,
		billingexpr.TokenParams{P: 1000, C: 1000, Len: 1000, RT: 600}, billingexpr.RequestInput{})
	require.NoError(t, err)
	require.InDelta(t, (1000*input+1000*thinkingOutput)/1_000_000*common.QuotaPerUnit, thinking.ActualQuotaBeforeGroup, 1e-6)
}

func TestBailianImageTaskExpressionsUsePluginFacts(t *testing.T) {
	qima := bailianImageTaskExpression([]model.ChannelPricingComponent{
		{Type: "qima_output_1k", Unit: "per_image", USD: model.MoneyFromFloat(0.02)},
		{Type: "qima_output_2k", Unit: "per_image", USD: model.MoneyFromFloat(0.18)},
		{Type: "qima_input_1k", Unit: "per_image", USD: model.MoneyFromFloat(0.01)},
		{Type: "qima_input_2k", Unit: "per_image", USD: model.MoneyFromFloat(0.05)},
	})
	require.NotEmpty(t, qima)
	cost, _, err := billingexpr.RunExprWithRequest(qima, billingexpr.TokenParams{}, billingexpr.RequestInput{
		Usage: map[string]any{
			"image_count": 2, "input_image_count": 1, "output_image_type": "qima_output_2k",
		},
	})
	require.NoError(t, err)
	require.InDelta(t, 2*0.18+0.05, cost, 1e-9)

	zimage := bailianImageTaskExpression([]model.ChannelPricingComponent{
		{Type: "image_standard", Unit: "per_image", USD: model.MoneyFromFloat(0.1)},
		{Type: "image_thinking", Unit: "per_image", USD: model.MoneyFromFloat(0.2)},
	})
	require.NotEmpty(t, zimage)
	cost, _, err = billingexpr.RunExprWithRequest(zimage, billingexpr.TokenParams{}, billingexpr.RequestInput{
		Usage: map[string]any{"image_count": 3, "prompt_extend": true},
	})
	require.NoError(t, err)
	require.InDelta(t, 3*0.2, cost, 1e-9)
}

// The official help page writes context ranges with a Unicode ≤ (for example
// `0<Token≤32K`). If the range parser misses it, every tier gets MaxInputTokens
// 0 and the generated expression is `true ? cheapest : ...`, silently billing
// every long-context request at the cheapest tier.
func TestBailianOfficialUnicodeRangeNamesSelectTheRightTier(t *testing.T) {
	// The catalog Provider establishes Alibaba ownership; qwen-plus alone is
	// only an alias and must not be trusted as proof of official identity.
	item := BailianModel{Model: "qwen-plus", Provider: "qwen", Prices: []BailianPriceRange{
		{RangeName: "0<Token≤32K", Prices: []BailianPrice{
			{Type: "input_token", Price: "2", PriceUnit: "每百万tokens", Currency: "CNY"},
			{Type: "output_token", Price: "8", PriceUnit: "每百万tokens", Currency: "CNY"},
		}},
		{RangeName: "32K<Token≤128K", Prices: []BailianPrice{
			{Type: "input_token", Price: "4", PriceUnit: "每百万tokens", Currency: "CNY"},
			{Type: "output_token", Price: "16", PriceUnit: "每百万tokens", Currency: "CNY"},
		}},
	}}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
	require.Empty(t, view.ReviewReasons, view.ReviewReasons)
	require.Len(t, view.Tiers, 2)
	require.EqualValues(t, 32*1024, view.Tiers[0].MaxInputTokens)
	require.EqualValues(t, 128*1024, view.Tiers[1].MaxInputTokens)

	expr := bailianTierExpression(view.Tiers)
	require.NotEmpty(t, expr)
	snap := &billingexpr.BillingSnapshot{
		ExprString: expr, ExprHash: billingexpr.ExprHashString(expr),
		QuotaPerUnit: common.QuotaPerUnit, ExprVersion: billingexpr.ExprVersion(expr),
	}
	long, err := billingexpr.ComputeTieredQuotaWithRequest(snap, billingexpr.TokenParams{P: 1000, C: 1000, Len: 50000}, billingexpr.RequestInput{})
	require.NoError(t, err)
	assert.Equal(t, "32K<Token≤128K", long.MatchedTier)
}
