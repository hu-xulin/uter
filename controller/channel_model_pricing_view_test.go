package controller

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

func TestChannelModelPricingViewExposesUterRouteQuote(t *testing.T) {
	ratio, completion, cache := 2.5, 5.0, 0.1
	raw, err := common.Marshal(service.UpstreamModelRecord{
		ProviderID: "uterroute", ModelName: "gpt-a",
		ModelRatio: &ratio, CompletionRatio: &completion, CacheRatio: &cache,
	})
	require.NoError(t, err)

	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 7, ModelName: "gpt-a", Provider: "uterroute",
		OfficialPricing: string(raw), NormalizedPricing: `{}`,
	})
	require.NotNil(t, view.UpstreamQuote)
	require.Equal(t, "DERIVED_FROM_RATIOS", view.UpstreamQuote.PriceBasis)
	require.Equal(t, 5.0, view.UpstreamQuote.InputPerMillionUSD.Float64())
	require.Equal(t, 25.0, view.UpstreamQuote.OutputPerMillionUSD.Float64())
	require.Equal(t, 0.5, view.UpstreamQuote.CachePerMillionUSD.Float64())
}

func TestChannelModelPricingViewExposesModelProvider(t *testing.T) {
	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 11, ModelName: "happyhorse-1.0-t2v",
		Provider: "alibaba-bailian", ModelProvider: "happyhorse",
	})
	require.Equal(t, "happyhorse", view.ModelProvider)
}

func TestChannelModelPricingViewFlagsStaleUpstreamPrice(t *testing.T) {
	fresh := channelModelPricingToView(model.ChannelModelPricing{FetchedAt: time.Now().Unix()})
	require.False(t, fresh.Stale)

	stale := channelModelPricingToView(model.ChannelModelPricing{
		FetchedAt: time.Now().Add(-72 * time.Hour).Unix(),
	})
	require.True(t, stale.Stale)
	require.GreaterOrEqual(t, stale.FetchedAgeHours, int64(71))

	unknown := channelModelPricingToView(model.ChannelModelPricing{})
	require.False(t, unknown.Stale, "a record without a fetch time is not labelled stale")
}

func TestChannelModelPricingViewExposesAbsoluteProviderQuote(t *testing.T) {
	input, output := 2.0, 4.0
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		ChannelPriceTiers: []model.ChannelPricingTier{{
			Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
		}},
	})
	require.NoError(t, err)

	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 8, ModelName: "qwen-max", Provider: "alibaba-bailian",
		NormalizedPricing: string(normalized),
	})
	require.NotNil(t, view.UpstreamQuote)
	require.Equal(t, "CHANNEL_CATALOG", view.UpstreamQuote.PriceBasis)
	require.Equal(t, 2.0, view.UpstreamQuote.InputPerMillionUSD.Float64())
	require.Equal(t, 4.0, view.UpstreamQuote.OutputPerMillionUSD.Float64())
}

func floatPtr(value float64) *float64 { return &value }

// needs_review 的 Uter Route 行可能同时带有 billing_expr 解析出的权威官方价
// 与过时的 model_ratio。渠道报价不得用过时 ratio 重新推导并遮蔽解析价——
// 否则 claude-haiku-5-5 会显示 0.5/2.5，而非正确的 0.1/0.5。
func TestChannelModelPricingViewNeverShadowsParsedOfficialWithStaleRatio(t *testing.T) {
	staleRatio, completion := 0.25, 5.0
	raw, err := common.Marshal(service.UpstreamModelRecord{
		ProviderID: "uterroute", ModelName: "claude-haiku-5-5",
		ModelRatio: &staleRatio, CompletionRatio: &completion,
		OfficialPrice: &service.UpstreamPriceLine{
			Input: floatPtr(0.1), Output: floatPtr(0.5), Unit: "per_1m_token", Currency: "USD",
		},
		PriceStatus: "DERIVED_FROM_EXPR", PriceBasis: service.UpstreamPriceBasisRatioOnly,
	})
	require.NoError(t, err)

	input, output := 0.1, 0.5
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD", Source: "uterroute-expression",
		Tiers: []model.ChannelPricingTier{{
			Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
		}},
	})
	require.NoError(t, err)

	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 1241, ModelName: "claude-haiku-5-5", Provider: "uterroute",
		OfficialPricing: string(raw), NormalizedPricing: string(normalized),
		PricingStatus: "needs_review",
	})
	require.Nil(t, view.UpstreamQuote,
		"解析出的官方价不得回填渠道报价字段；过时 ratio 也不得重新推导并冒充渠道价")
	require.NotNil(t, view.Official, "官方价必须继续保留在官方字段中")
	require.InDelta(t, 0.1, view.Official.Tiers[0].InputPerMillionUSD.Float64(), 1e-9)
}

// 完全没有已解析的官方 tier 时，仍按既有约定（model_ratio 1 = $2/1M）推导并标注来源，
// 保证纯 ratio 渠道的展示契约不被本次修复破坏。
func TestChannelModelPricingViewStillDerivesRatioWithoutOfficialTier(t *testing.T) {
	ratio, completion := 2.5, 5.0
	raw, err := common.Marshal(service.UpstreamModelRecord{
		ProviderID: "uterroute", ModelName: "ratio-only",
		ModelRatio: &ratio, CompletionRatio: &completion,
	})
	require.NoError(t, err)

	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 7, ModelName: "ratio-only", Provider: "uterroute",
		OfficialPricing: string(raw), NormalizedPricing: `{}`,
	})
	require.NotNil(t, view.UpstreamQuote)
	require.Equal(t, "DERIVED_FROM_RATIOS", view.UpstreamQuote.PriceBasis)
	require.InDelta(t, 5.0, view.UpstreamQuote.InputPerMillionUSD.Float64(), 1e-9)
	require.InDelta(t, 25.0, view.UpstreamQuote.OutputPerMillionUSD.Float64(), 1e-9)
}

// 只有官方标价、没有真实渠道报价时，upstream_quote 必须为 nil。
// 旧实现会把 official.Tiers[0] 标成 OFFICIAL_REFERENCE 回填渠道报价字段，
// 即使前端隐藏它，后端数据结构仍構成价格身份混淆，已彻底删除该回退。
func TestChannelModelPricingViewOmitsOfficialFallbackBasis(t *testing.T) {
	input, output := 10.0, 50.0
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD", Source: "uterroute-expression",
		Tiers: []model.ChannelPricingTier{{
			Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
		}},
		NeedsReview:   true,
		ReviewReasons: []string{"NO_UPSTREAM_DISCOUNT"},
	})
	require.NoError(t, err)

	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 1245, ModelName: "claude-fable-5", Provider: "uterroute",
		NormalizedPricing: string(normalized), PricingStatus: "needs_review",
	})
	require.Nil(t, view.UpstreamQuote,
		"official price must never be returned as upstream channel quote")
	require.NotNil(t, view.Official)
	require.Equal(t, 10.0, view.Official.Tiers[0].InputPerMillionUSD.Float64())
	require.Equal(t, 50.0, view.Official.Tiers[0].OutputPerMillionUSD.Float64())
}

func TestChannelModelPricingViewExposesDiscountedChannelQuote(t *testing.T) {
	input, output, discount := 6.0, 30.0, 0.6
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		Tiers: []model.ChannelPricingTier{{
			Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(10)), OutputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(50)),
		}},
		ChannelPrice: &model.ChannelPricingTier{
			Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
		},
		DiscountRatio: &discount,
		Source:        "uterroute-official",
	})
	require.NoError(t, err)

	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 9, ModelName: "claude-a", Provider: "uterroute",
		NormalizedPricing: string(normalized),
	})
	require.NotNil(t, view.UpstreamQuote)
	require.Equal(t, "CHANNEL_DISCOUNT", view.UpstreamQuote.PriceBasis)
	require.Equal(t, 6.0, view.UpstreamQuote.InputPerMillionUSD.Float64())
	require.Equal(t, 30.0, view.UpstreamQuote.OutputPerMillionUSD.Float64())
	require.Equal(t, 0.6, *view.UpstreamQuote.DiscountRatio)
}

// 渠道售价必须逐维透传 1h/12h 缓存写与图片输出/缓存：定价预览与详情页
// 一旦少了这些维度，就会出现「原价有值、售价无值」的展示缺陷。
func TestChannelModelPricingViewCarriesLongCacheAndImageQuoteDimensions(t *testing.T) {
	input, output, cache, cacheWrite := 0.6726457399103141, 3.3632286995515703, 0.0672645739910314, 0.8408071748878926
	cache1h, cache12h := 1.3452914798206281, 2.0
	imageOut, imageCache := 30.0, 1.5
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		ChannelPrice: &model.ChannelPricingTier{
			Unit:                        "per_1m_token",
			InputPerMillionUSD:          model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD:         model.MoneyFromFloatPtr(&output),
			CachePerMillionUSD:          model.MoneyFromFloatPtr(&cache),
			CreateCachePerMillionUSD:    model.MoneyFromFloatPtr(&cacheWrite),
			CreateCache1hPerMillionUSD:  model.MoneyFromFloatPtr(&cache1h),
			CreateCache12hPerMillionUSD: model.MoneyFromFloatPtr(&cache12h),
			ImageOutputPerMillionUSD:    model.MoneyFromFloatPtr(&imageOut),
			ImageCachePerMillionUSD:     model.MoneyFromFloatPtr(&imageCache),
		},
		Source: "uterclaude:/api/pricing",
	})
	require.NoError(t, err)

	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 2002, ModelName: "claude-opus-4-6", Provider: "uterclaude",
		NormalizedPricing: string(normalized),
	})
	require.NotNil(t, view.UpstreamQuote)
	quote := view.UpstreamQuote
	require.NotNil(t, quote.CreateCache1hPerMillionUSD)
	require.InDelta(t, 1.3452914798206281, quote.CreateCache1hPerMillionUSD.Float64(), 1e-12)
	require.NotNil(t, quote.CreateCache12hPerMillionUSD)
	require.InDelta(t, 2.0, quote.CreateCache12hPerMillionUSD.Float64(), 1e-12)
	require.NotNil(t, quote.ImageOutputPerMillionUSD)
	require.InDelta(t, 30.0, quote.ImageOutputPerMillionUSD.Float64(), 1e-12)
	require.NotNil(t, quote.ImageCachePerMillionUSD)
	require.InDelta(t, 1.5, quote.ImageCachePerMillionUSD.Float64(), 1e-12)

	require.Len(t, quote.Tiers, 1)
	tier := quote.Tiers[0]
	require.NotNil(t, tier.CreateCache1hPerMillionUSD)
	require.InDelta(t, 1.3452914798206281, tier.CreateCache1hPerMillionUSD.Float64(), 1e-12)
	require.NotNil(t, tier.ImageOutputPerMillionUSD)
	require.InDelta(t, 30.0, tier.ImageOutputPerMillionUSD.Float64(), 1e-12)
}

func TestChannelModelPricingViewExposesEveryUpstreamQuoteTier(t *testing.T) {
	lowInput, lowOutput := 1.0, 2.0
	highInput, highOutput := 2.0, 4.0
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		ChannelPriceTiers: []model.ChannelPricingTier{
			{RangeName: "0-32K", Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&lowInput), OutputPerMillionUSD: model.MoneyFromFloatPtr(&lowOutput)},
			{RangeName: "32K-128K", Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&highInput), OutputPerMillionUSD: model.MoneyFromFloatPtr(&highOutput)},
		},
	})
	require.NoError(t, err)
	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 10, ModelName: "qwen-tiered", Provider: "alibaba-bailian",
		NormalizedPricing: string(normalized),
	})
	require.NotNil(t, view.UpstreamQuote)
	require.Len(t, view.UpstreamQuote.Tiers, 2)
	require.Equal(t, "0-32K", view.UpstreamQuote.Tiers[0].RangeName)
	require.Equal(t, "32K-128K", view.UpstreamQuote.Tiers[1].RangeName)
	require.Equal(t, 2.0, view.UpstreamQuote.Tiers[1].InputPerMillionUSD.Float64())
}

func TestChannelModelPricingViewKeepsMediaAndThinkingQuoteFields(t *testing.T) {
	perImage := 0.04
	input, image, thinkingOut, thinkingCache := 1.0, 3.0, 4.0, 0.5
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		ChannelPriceTiers: []model.ChannelPricingTier{
			{RangeName: "image", Unit: "per_image", PerUnitUSD: model.MoneyFromFloatPtr(&perImage)},
			{
				RangeName: "text", Unit: "per_1m_token",
				InputPerMillionUSD: model.MoneyFromFloatPtr(&input), ImageInputPerMillionUSD: model.MoneyFromFloatPtr(&image),
				ThinkingOutputPerMillionUSD: model.MoneyFromFloatPtr(&thinkingOut), ThinkingCachePerMillionUSD: model.MoneyFromFloatPtr(&thinkingCache),
			},
		},
	})
	require.NoError(t, err)
	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 11, ModelName: "vision-a", Provider: "uterapi",
		NormalizedPricing: string(normalized),
	})
	require.NotNil(t, view.UpstreamQuote)
	require.Len(t, view.UpstreamQuote.Tiers, 2)
	imageTier := view.UpstreamQuote.Tiers[0]
	require.Equal(t, "per_image", imageTier.Unit)
	require.NotNil(t, imageTier.PerUnitUSD)
	require.InDelta(t, 0.04, imageTier.PerUnitUSD.Float64(), 1e-9)
	textTier := view.UpstreamQuote.Tiers[1]
	require.NotNil(t, textTier.ImageInputPerMillionUSD)
	require.InDelta(t, 3.0, textTier.ImageInputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, textTier.ThinkingOutputPerMillionUSD)
	require.InDelta(t, 4.0, textTier.ThinkingOutputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, textTier.ThinkingCachePerMillionUSD)
	require.InDelta(t, 0.5, textTier.ThinkingCachePerMillionUSD.Float64(), 1e-9)
}

func TestChannelPricingAnomaliesOnlyForConfirmedAbsence(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		fetchedAt  int64
		reasons    []string
		pricingSrc string
		want       []string
	}{
		{
			name: "bailian catalog has no price", source: "bailian-channel",
			fetchedAt: 100, reasons: []string{"catalog lists no price"}, pricingSrc: "bailian-channel",
			want: []string{priceAnomalyOfficialUnavailable, priceAnomalyChannelUnavailable},
		},
		{
			name: "official help page has no price", source: "https://help.aliyun.com/pricing",
			fetchedAt: 100, reasons: []string{"catalog lists no price"}, pricingSrc: "https://help.aliyun.com/pricing",
			want: []string{priceAnomalyOfficialUnavailable},
		},
		{
			name: "uterroute has no discount", source: "uterroute:/api/pricing",
			fetchedAt: 100, reasons: []string{"NO_UPSTREAM_DISCOUNT"}, pricingSrc: "uterroute:/api/pricing",
			want: []string{priceAnomalyChannelUnavailable},
		},
		{
			name: "generic upstream has no ratio or price", source: "newapi:/api/pricing",
			fetchedAt: 100, reasons: []string{"NO_USABLE_RATIO"}, pricingSrc: "newapi:/api/pricing",
			want: []string{priceAnomalyOfficialUnavailable, priceAnomalyChannelUnavailable},
		},
		{
			name: "our conversion failure is not confirmed absence", source: "bailian-channel",
			fetchedAt: 100, reasons: []string{"CNY quote has no valid USD exchange rate"}, pricingSrc: "bailian-channel",
			want: nil,
		},
		{
			name: "failed lookup has no fetched evidence", source: "newapi:/api/pricing",
			fetchedAt: 0, reasons: []string{"NO_USABLE_RATIO"}, pricingSrc: "newapi:/api/pricing",
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			official := model.ChannelOfficialPricing{
				Source: tt.source, FetchedAt: tt.fetchedAt, ReviewReasons: tt.reasons,
			}
			got := channelPricingAnomalies(model.ChannelModelPricing{
				FetchedAt: 100, PricingSource: tt.pricingSrc,
			}, &official)
			require.Equal(t, tt.want, got)
		})
	}
}

// 标注门禁必须与卡片共用同一个第一手官方快照判定：历史 review_reasons
// 不能再把帮助中心已解析出价格的模型标注为「无官方价」。
func TestChannelPricingAnomaliesUsesSharedOfficialDisplayGate(t *testing.T) {
	// §5.3：同一份百炼帮助中心快照，只有阿里自有模型可进入官方价证据；
	// 第三方模型只能保留渠道报价身份，不得清除「无官方价」标注。
	const helpCenterSnapshot = `{"price_kind":"CHANNEL_QUOTE",` +
		`"source":"https://help.aliyun.com/zh/model-studio/model-pricing",` +
		`"verification_status":"VERIFIED","freshness_state":"CURRENT_VERIFIED",` +
		`"unit":"per_1m_token","tiers":null,` +
		`"channel_price":{"range_name":"Default","unit":"per_1m_tokens",` +
		`"input_per_million_usd":2.3988,"raw_components":[{"type":"input_token",` +
		`"name":"model studio help-center price","raw_amount":16,"raw_currency":"CNY",` +
		`"normalized_currency":"USD","normalized_usd":2.3988,` +
		`"price_source":"bailian-channel"}]}}`

	cases := []struct {
		name          string
		modelName     string
		modelProvider string
		want          []string
	}{
		{
			name:          "alibaba owned model clears stale annotation",
			modelName:     "qwen-plus",
			modelProvider: "qwen",
			want:          nil,
		},
		{
			name:          "third party model stays channel quote",
			modelName:     "deepseek-v3",
			modelProvider: "deepseek",
			want:          []string{priceAnomalyOfficialUnavailable},
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			normalized := `{"model_name":"` + tt.modelName + `",` +
				`"model_provider":"` + tt.modelProvider + `",` +
				strings.TrimPrefix(helpCenterSnapshot, `{`)
			official := model.ChannelOfficialPricing{
				Source:        "https://help.aliyun.com/zh/model-studio/model-pricing",
				FetchedAt:     100,
				ReviewReasons: []string{"catalog lists no price"},
			}
			got := channelPricingAnomalies(model.ChannelModelPricing{
				FetchedAt:         100,
				PricingSource:     "https://help.aliyun.com/zh/model-studio/model-pricing",
				NormalizedPricing: normalized,
			}, &official)
			require.Equal(t, tt.want, got)
		})
	}
}

// 过期证据即使来源身份与金额都合格，也不能把模型标注成"有当前官方价"。
func TestChannelPricingAnomaliesKeepsAnnotationForStaleOfficialEvidence(t *testing.T) {
	const staleSnapshot = `{"price_kind":"CHANNEL_QUOTE",` +
		`"source":"https://help.aliyun.com/zh/model-studio/model-pricing",` +
		`"verification_status":"STALE","freshness_state":"LAST_KNOWN_GOOD",` +
		`"unit":"per_1m_token","tiers":null,` +
		`"channel_price":{"range_name":"Default","unit":"per_1m_tokens",` +
		`"input_per_million_usd":2.3988,"raw_components":[{"type":"input_token",` +
		`"name":"model studio help-center price","raw_amount":16,"raw_currency":"CNY",` +
		`"normalized_currency":"USD","normalized_usd":2.3988,` +
		`"price_source":"bailian-channel"}]}}`
	normalized := `{"model_name":"qwen-plus","model_provider":"qwen",` +
		strings.TrimPrefix(staleSnapshot, `{`)
	official := model.ChannelOfficialPricing{
		Source:        "https://help.aliyun.com/zh/model-studio/model-pricing",
		FetchedAt:     100,
		ReviewReasons: []string{"catalog lists no price"},
	}
	got := channelPricingAnomalies(model.ChannelModelPricing{
		FetchedAt:         100,
		PricingSource:     "https://help.aliyun.com/zh/model-studio/model-pricing",
		NormalizedPricing: normalized,
	}, &official)
	require.Equal(t, []string{priceAnomalyOfficialUnavailable}, got)
}

func TestChannelModelPricingViewExposesConfirmedAbsenceAnomalies(t *testing.T) {
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD", Source: "bailian-channel", FetchedAt: 100,
		NeedsReview: true, ReviewReasons: []string{"catalog lists no price"},
	})
	require.NoError(t, err)
	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 12, ModelName: "unpriced-model", Provider: "alibaba-bailian",
		NormalizedPricing: string(normalized), PricingSource: "bailian-channel", FetchedAt: 100,
	})
	require.Equal(t, []string{
		priceAnomalyOfficialUnavailable, priceAnomalyChannelUnavailable,
	}, view.PriceAnomalies)
}

// Persisted channel pricing must be marked stale relative to its configured
// official refresh cadence, not a global 48-hour constant. Otherwise a default
// 10-minute schedule can display nearly two days of missing updates as fresh.
func TestChannelModelPricingViewUsesConfiguredStalenessWindow(t *testing.T) {
	fetchedAt := time.Now().Add(-25 * time.Minute).Unix()
	row := model.ChannelModelPricing{FetchedAt: fetchedAt}

	defaultCadence := channelModelPricingToViewWithStaleAfter(row, 20*time.Minute)
	require.True(t, defaultCadence.Stale, "25 minutes exceeds two 10-minute refresh intervals")

	customCadence := channelModelPricingToViewWithStaleAfter(row, 40*time.Minute)
	require.False(t, customCadence.Stale, "25 minutes is within two 20-minute refresh intervals")
}

// A recently refreshed channel quote must not mask an older official source
// snapshot stored in the same normalized pricing row.
func TestChannelModelPricingViewUsesOldestIndependentSourceTimestamp(t *testing.T) {
	freshRowAt := time.Now().Unix()
	staleOfficialAt := time.Now().Add(-90 * time.Minute).Unix()
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD", FetchedAt: staleOfficialAt,
		Tiers: []model.ChannelPricingTier{{
			Unit: "per_1m_token", InputPerMillionUSD: func() *model.Money {
				m := model.MoneyFromFloat(1)
				return &m
			}(),
		}},
	})
	require.NoError(t, err)

	view := channelModelPricingToViewWithStaleAfter(model.ChannelModelPricing{
		FetchedAt: freshRowAt, NormalizedPricing: string(normalized),
	}, 20*time.Minute)
	require.True(t, view.Stale,
		"a fresh row timestamp cannot make an independently stale official quote look current")
	require.GreaterOrEqual(t, view.FetchedAgeHours, int64(1))
}

func TestChannelModelPricingViewExposesUpstreamGroupIdentity(t *testing.T) {
	view := channelModelPricingToView(model.ChannelModelPricing{
		ChannelId: 65, ModelName: "claude-fable-5", Provider: "uterroute",
		ConditionKey: model.UpstreamGroupConditionKey("claude-aws"),
	})
	require.Equal(t, model.UpstreamGroupConditionKey("claude-aws"), view.ConditionKey)
	require.Equal(t, "claude-aws", view.UpstreamGroup)

	ungrouped := channelModelPricingToView(model.ChannelModelPricing{ModelName: "legacy"})
	require.Empty(t, ungrouped.ConditionKey)
	require.Empty(t, ungrouped.UpstreamGroup)

	require.Equal(t, model.UpstreamGroupConditionKey("ccmax"),
		channelPricingRequestConditionKey("", "ccmax"))
	require.Equal(t, model.UpstreamGroupConditionKey("claude"),
		channelPricingRequestConditionKey(model.UpstreamGroupConditionKey("claude"), ""))
}
