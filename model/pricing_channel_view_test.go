package model

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/setting/billing_setting"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// Regression: the channel-filtered plaza view used to be built from a separate
// PricingChannelPrice map, while the top-level "all channels" card was built
// from another copy that global billing settings could overwrite. The same
// configured channel price therefore rendered two different prices. Both views
// must now come from channelPriceDisplayView and agree field for field.
func TestPricingChannelViewsShareOnePriceContract(t *testing.T) {
	resetPricingEndpointTestTables(t)
	require.NoError(t, DB.AutoMigrate(&ChannelModelPricing{}))

	require.NoError(t, DB.Create(&Channel{
		Id:     1234,
		Type:   constant.ChannelTypeUterRoute,
		Key:    "key-1234",
		Status: common.ChannelStatusEnabled,
		Name:   "优特精选",
	}).Error)

	expr := `((tier("base", p * 10 + c * 50 + cr * 1 + cc * 12.5)) * 0.6) * 1.1`
	// gpt-6-astra has a built-in global expression. A configured channel price
	// must win over it, otherwise "all channels" shows the catalogue expression
	// while the channel filter shows the real discounted channel expression.
	insertPricingEndpointAbility(t, 1234, "gpt-6-astra")
	insertPricingEndpointAbility(t, 1234, "review-model")
	insertPricingEndpointAbility(t, 1234, "review-model-with-stale-price")
	insertPricingEndpointAbility(t, 1234, "token-model")

	encodedExpr, err := common.Marshal(ChannelInternalPricing{
		Mode:        ChannelPricingModeTieredExpr,
		BillingExpr: expr,
		Source:      "uterroute-discount",
	})
	require.NoError(t, err)
	// image_output_per_million_usd exercises the visual-dimension official
	// price that tiered image models (gemini-nano-banana / 3.1-flash-image)
	// publish. It must reach the channel entry as a preset-style ratio.
	normalized := `{"currency":"USD","unit":"expression","tiers":[{"range_name":"base","input_per_million_usd":10,"output_per_million_usd":50,"cache_per_million_usd":1,"create_cache_per_million_usd":12.5,"image_output_per_million_usd":250,"unit":"per_1m_token"}]}`
	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId:         1234,
		Provider:          "uterroute",
		ModelName:         "gpt-6-astra",
		InternalPricing:   string(encodedExpr),
		NormalizedPricing: normalized,
		PricingStatus:     ChannelPricingStatusConfigured,
	}).Error)
	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId:     1234,
		Provider:      "uterroute",
		ModelName:     "review-model",
		PricingStatus: ChannelPricingStatusNeedsReview,
	}).Error)
	// Batch-synced review rows may still carry a stale internal price in the
	// database. The pricing view must ignore it just like an empty review row.
	staleReviewPrice, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(float64Ptr(1)),
		OutputUSDPerMillion: MoneyFromFloatPtr(float64Ptr(4)),
		Source:              "batch",
	})
	require.NoError(t, err)
	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId:         1234,
		Provider:          "uterroute",
		ModelName:         "review-model-with-stale-price",
		InternalPricing:   string(staleReviewPrice),
		NormalizedPricing: normalized,
		PricingStatus:     ChannelPricingStatusNeedsReview,
	}).Error)
	encodedToken, err := common.Marshal(ChannelInternalPricing{
		Mode:                     ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:       MoneyFromFloatPtr(float64Ptr(2)),
		OutputUSDPerMillion:      MoneyFromFloatPtr(float64Ptr(8)),
		CacheUSDPerMillion:       MoneyFromFloatPtr(float64Ptr(0.2)),
		CreateCacheUSDPerMillion: MoneyFromFloatPtr(float64Ptr(0.5)),
	})
	require.NoError(t, err)
	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId:         1234,
		Provider:          "uterroute",
		ModelName:         "token-model",
		InternalPricing:   string(encodedToken),
		NormalizedPricing: normalized,
		PricingStatus:     ChannelPricingStatusConfigured,
	}).Error)

	globalExpr, _ := billing_setting.GetBillingExpr("gpt-6-astra")
	require.NotEmpty(t, globalExpr, "fixture must exercise a model with a built-in global expression")
	require.NotEqual(t, globalExpr, expr)

	InvalidatePricingCache()
	byName := map[string]Pricing{}
	for _, pricing := range GetPricing() {
		byName[pricing.ModelName] = pricing
	}

	expression := byName["gpt-6-astra"]
	entry, ok := expression.ChannelPrices["优特精选"]
	require.True(t, ok)
	assert.Equal(t, expr, expression.BillingExpr, "channel expression must beat the built-in global expression")
	assert.Equal(t, expr, entry.BillingExpr)
	assert.Equal(t, billing_setting.BillingModeTieredExpr, expression.BillingMode)
	assert.Equal(t, billing_setting.BillingModeTieredExpr, entry.BillingMode)
	assert.Equal(t, 0, expression.QuotaType)
	assert.Equal(t, 0, entry.QuotaType)
	assert.True(t, expression.ChannelPricingTiered)
	assert.Equal(t, ChannelPricingStatusConfigured, expression.ChannelPricingStatus)
	assert.Equal(t, ChannelPricingStatusConfigured, entry.Status)
	assert.Equal(t, 5.0, expression.ChannelOfficialModelRatio)
	assert.Equal(t, 5.0, entry.OfficialModelRatio)
	assert.Equal(t, 5.0, expression.ChannelOfficialCompletionRatio)
	assert.Equal(t, 5.0, entry.OfficialCompletionRatio)
	assert.Equal(t, 0.1, expression.ChannelOfficialCacheRatio)
	assert.Equal(t, 0.1, entry.OfficialCacheRatio)
	assert.Equal(t, 1.25, expression.ChannelOfficialCreateCacheRatio)
	assert.Equal(t, 1.25, entry.OfficialCreateCacheRatio)
	// Visual-dimension official ratio must travel the same GetPricing() path so
	// the plaza can show an official image-output price and a discount badge.
	require.NotNil(t, entry.OfficialImageOutputRatio)
	assert.InDelta(t, 25.0, *entry.OfficialImageOutputRatio, 1e-12, "250 / 10")
	require.NotNil(t, expression.ChannelOfficialImageOutputRatio)
	assert.InDelta(t, 25.0, *expression.ChannelOfficialImageOutputRatio, 1e-12)

	token := byName["token-model"]
	tokenEntry, ok := token.ChannelPrices["优特精选"]
	require.True(t, ok)
	assert.Equal(t, token.QuotaType, tokenEntry.QuotaType)
	assert.Equal(t, token.ModelRatio, tokenEntry.ModelRatio)
	assert.Equal(t, token.CompletionRatio, tokenEntry.CompletionRatio)
	assert.Equal(t, token.CacheRatio, float64Ptr(tokenEntry.CacheRatio))
	assert.Equal(t, token.CreateCacheRatio, float64Ptr(tokenEntry.CreateCacheRatio))
	assert.Empty(t, token.BillingExpr, "flat channel token price must clear the global expression")

	review := byName["review-model"]
	reviewEntry, ok := review.ChannelPrices["优特精选"]
	require.True(t, ok)
	assert.Equal(t, -1, reviewEntry.QuotaType)
	assert.Equal(t, ChannelPricingStatusNeedsReview, reviewEntry.Status, "review status must reach the channel view")

	staleReview := byName["review-model-with-stale-price"]
	staleEntry, ok := staleReview.ChannelPrices["优特精选"]
	require.True(t, ok)
	assert.Equal(t, -1, staleEntry.QuotaType, "a review row's stale internal price must not become billable")
	assert.Zero(t, staleEntry.ModelRatio)
	assert.Equal(t, ChannelPricingStatusNeedsReview, staleEntry.Status)
}

// Regression: the top-level Pricing view (used when no channel filter is
// active) must carry the full official tier list, not just the single
// per-second value. Without it the card shows one official tier while the
// sale price has two, producing a bogus markup badge.
func TestApplyChannelPriceDisplayCarriesOfficialTiers(t *testing.T) {
	tiers := []PricingOfficialTier{
		{Label: "720P", USD: 0.13513513513513514},
		{Label: "1080P", USD: 0.24024024024024024},
	}
	entry := channelPriceDisplayView("E2E-百炼", channelInternalPrice{
		quotaType:     2,
		perSecondUSD:  0.08108108108108108,
		officialTiers: tiers,
	})
	require.Len(t, entry.OfficialTiers, 2)
	var pricing Pricing
	applyChannelPriceDisplay(&pricing, entry)
	require.Len(t, pricing.ChannelOfficialTiers, 2)
	assert.Equal(t, "720P", pricing.ChannelOfficialTiers[0].Label)
	assert.InDelta(t, 0.13513513513513514, pricing.ChannelOfficialTiers[0].USD, 1e-12)
	assert.Equal(t, "1080P", pricing.ChannelOfficialTiers[1].Label)
	assert.InDelta(t, 0.24024024024024024, pricing.ChannelOfficialTiers[1].USD, 1e-12)
}

// Channels are isolated: the top-level fields are a compatibility default chosen
// by channel ID, while each channel keeps its own view in ChannelPrices.
func TestPricingTopLevelUsesDeterministicChannelPriceView(t *testing.T) {
	resetPricingEndpointTestTables(t)
	require.NoError(t, DB.AutoMigrate(&ChannelModelPricing{}))
	for _, channel := range []struct {
		id   int
		name string
	}{
		{1401, "渠道 A"},
		{1402, "渠道 B"},
	} {
		require.NoError(t, DB.Create(&Channel{
			Id: channel.id, Type: constant.ChannelTypeUterRoute,
			Key: fmt.Sprintf("key-%d", channel.id), Status: common.ChannelStatusEnabled,
			Name: channel.name,
		}).Error)
		insertPricingEndpointAbility(t, channel.id, "best-channel-price-model")
	}
	encoded := func(input, output float64) string {
		raw, err := common.Marshal(ChannelInternalPricing{
			Mode:                ChannelPricingModePerMillionTokens,
			InputUSDPerMillion:  MoneyFromFloatPtr(float64Ptr(input)),
			OutputUSDPerMillion: MoneyFromFloatPtr(float64Ptr(output)),
			Source:              "uterroute-discount",
		})
		require.NoError(t, err)
		return string(raw)
	}
	for _, row := range []ChannelModelPricing{
		{ChannelId: 1401, Provider: "uterroute", ModelName: "best-channel-price-model",
			InternalPricing: encoded(2, 8), PricingStatus: ChannelPricingStatusConfigured},
		{ChannelId: 1402, Provider: "uterroute", ModelName: "best-channel-price-model",
			InternalPricing: encoded(1, 4), PricingStatus: ChannelPricingStatusConfigured},
	} {
		require.NoError(t, DB.Create(&row).Error)
	}
	InvalidatePricingCache()

	byName := map[string]Pricing{}
	for _, pricing := range GetPricing() {
		byName[pricing.ModelName] = pricing
	}
	pricing, ok := byName["best-channel-price-model"]
	require.True(t, ok)
	require.Len(t, pricing.ChannelPrices, 2)
	assert.Equal(t, "渠道 A", pricing.ChannelPriceName)
	assert.Equal(t, 1.0, pricing.ModelRatio)
	assert.Equal(t, 0.5, pricing.ChannelPrices["渠道 B"].ModelRatio)
	assert.Equal(t, 1.0, pricing.ChannelPrices["渠道 A"].ModelRatio)
}

func float64Ptr(v float64) *float64 {
	return &v
}

// Regression: non-Alibaba Bailian models store their help-center quote in
// ChannelPriceTiers. That is a channel price, so the plaza must not present it
// as an official reference price.
func TestChannelPriceDisplayViewUsesStoredPerUnitFallback(t *testing.T) {
	cases := []struct {
		name      string
		raw       string
		wantField string
		wantValue float64
		quotaType int
	}{
		{
			name: "per_second",
			raw: `{"currency":"USD","normalized_currency":"USD","unit":"per_second",` +
				`"tiers":[{"range_name":"Default","unit":"per_second","input_per_million_usd":0.0000330827}]}`,
			wantField: "official_per_second_usd",
			wantValue: 0.0000330827,
			quotaType: 2,
		},
		{
			name: "per_image",
			raw: `{"currency":"USD","normalized_currency":"USD","unit":"per_image",` +
				`"tiers":[{"range_name":"Default","unit":"per_image","input_per_million_usd":0.0030075}]}`,
			wantField: "official_model_price",
			wantValue: 0.0030075,
			quotaType: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view, err := channelPricingOfficialView(tc.raw)
			require.NoError(t, err)
			price := channelInternalPrice{
				quotaType:    tc.quotaType,
				officialTier: view.tier,
				officialUnit: view.unit,
			}
			entry := channelPriceDisplayView("优特-百炼", price)
			if tc.wantField == "official_per_second_usd" {
				assert.InDelta(t, tc.wantValue, entry.OfficialPerSecondUSD, 1e-12)
				assert.Zero(t, entry.OfficialModelRatio)
			} else {
				assert.InDelta(t, tc.wantValue, entry.OfficialModelPrice, 1e-12)
				assert.Zero(t, entry.OfficialModelRatio)
			}
		})
	}
}

func TestChannelPricingOfficialViewIgnoresChannelPriceTiers(t *testing.T) {
	// 10 CNY input / 30 CNY output per million tokens, converted to USD at 7.3,
	// in the exact shape bailianOfficialPricing persists (Tiers empty).
	raw := `{"currency":"CNY","source_currency":"CNY","normalized_currency":"USD",` +
		`"price_kind":"CHANNEL_QUOTE","source":"https://help.aliyun.com/zh/model-studio/model-pricing",` +
		`"unit":"per_1m_token","tiers":[],` +
		`"channel_price":{"range_name":"Default","unit":"per_1m_token",` +
		`"input_per_million_usd":1.36986301369863,"output_per_million_usd":4.10958904109589},` +
		`"channel_price_tiers":[{"range_name":"Default","unit":"per_1m_token",` +
		`"input_per_million_usd":1.36986301369863,"output_per_million_usd":4.10958904109589}]}`
	view, err := channelPricingOfficialView(raw)
	require.Error(t, err, "Bailian channel quotes must not become official tiers")
	assert.Nil(t, view.tier)
	assert.Empty(t, view.unit)
}

// Regression: Uter Route per-second task models (e.g. MiniMax-H3-Max) publish
// the authoritative official price as a tiered_expr with one price per video
// resolution, but only carry a single `base` row in tiers[]. The base row is
// the default (768p) tier, so reading tiers[] alone drops the 480p official
// price and the card shows one official tier against two sale tiers — producing
// a misleading single "-40%" instead of a per-tier comparison. The full tier
// list must be lifted from billing_expr so every tier keeps its own official
// price and markup.
func TestChannelPricingOfficialViewLiftsTiersFromBillingExpr(t *testing.T) {
	raw := `{"currency":"USD","unit":"expression","price_kind":"BILLING_EXPRESSION",` +
		`"tiers":[{"range_name":"base","per_unit_usd":0.0746268657,"unit":"per_second"}],` +
		`"billing_mode":"tiered_expr",` +
		`"billing_expr":"has(lower(param(\"metadata.parameters.resolution\")), \"480\") || has(lower(param(\"metadata.resolution\")), \"480\") || has(lower(param(\"size\")), \"480\") ? tier(\"480p\", duration * 0.0492537313) : tier(\"768p\", duration * 0.0746268657)",` +
		`"source":"uterroute-expression"}`
	view, err := channelPricingOfficialView(raw)
	require.NoError(t, err)
	require.Len(t, view.official, 2, "both official tiers must be lifted from billing_expr")
	assert.Equal(t, "480p", view.official[0].Label)
	assert.InDelta(t, 0.0492537313, view.official[0].USD, 1e-9)
	assert.Equal(t, "768p", view.official[1].Label)
	assert.InDelta(t, 0.0746268657, view.official[1].USD, 1e-9)
}

// Regression: Bailian/Uter Route video models (wan3.0-video, wan3.0-video-prime)
// wrap the duration in a default-fallback ternary — `(duration > 0 ? duration : 5)
// * <usd>` — instead of a bare `duration * <usd>`. Their normalized_pricing
// tiers[] only carries the single `base` (720P) row, so the first lifting regex
// missed all three official resolutions and the card advertised three Uter
// tiers against one official price. Every branch must be lifted with its own
// label and USD, independent of the fallback seconds constant.
func TestChannelPricingOfficialViewLiftsParenthesizedDurationTiers(t *testing.T) {
	raw := `{"currency":"USD","unit":"expression","price_kind":"BILLING_EXPRESSION",` +
		`"tiers":[{"range_name":"base","per_unit_usd":0.0895522,"unit":"per_second"}],` +
		`"billing_mode":"tiered_expr",` +
		`"billing_expr":"has(lower(param(\"size\")), \"1080\") ? tier(\"1080p\", (duration > 0 ? duration : 5) * 0.1791045) : has(lower(param(\"size\")), \"480\") ? tier(\"480p\", (duration > 0 ? duration : 5) * 0.0447761) : tier(\"720p\", (duration > 0 ? duration : 5) * 0.0895522)",` +
		`"source":"uterroute-expression"}`
	view, err := channelPricingOfficialView(raw)
	require.NoError(t, err)
	require.Len(t, view.official, 3, "all three official resolution tiers must be lifted from billing_expr")
	assert.Equal(t, "1080p", view.official[0].Label)
	assert.InDelta(t, 0.1791045, view.official[0].USD, 1e-9)
	assert.Equal(t, "480p", view.official[1].Label)
	assert.InDelta(t, 0.0447761, view.official[1].USD, 1e-9)
	assert.Equal(t, "720p", view.official[2].Label)
	assert.InDelta(t, 0.0895522, view.official[2].USD, 1e-9)

	// The lifted tiers must reach the exact display contract the card reads
	// (channel_official_tiers), otherwise the backend fix never surfaces.
	entry := channelPriceDisplayView("E2E-百炼", channelInternalPrice{
		quotaType:     2,
		officialTier:  view.tier,
		officialUnit:  view.unit,
		officialTiers: view.official,
	})
	require.Len(t, entry.OfficialTiers, 3)
	assert.Equal(t, "1080p", entry.OfficialTiers[0].Label)
	assert.InDelta(t, 0.1791045, entry.OfficialTiers[0].USD, 1e-9)
	assert.Equal(t, "480p", entry.OfficialTiers[1].Label)
	assert.InDelta(t, 0.0447761, entry.OfficialTiers[1].USD, 1e-9)
	assert.Equal(t, "720p", entry.OfficialTiers[2].Label)
	assert.InDelta(t, 0.0895522, entry.OfficialTiers[2].USD, 1e-9)
}

// Same fail-closed contract as the bare-duration case: a different fallback
// seconds value is still a valid tier, while a non-positive coefficient and a
// repeated label must never advertise a wrong official price.
func TestChannelPricingOfficialViewParenthesizedDurationFailClosed(t *testing.T) {
	raw := `{"currency":"USD","unit":"expression","tiers":[{"range_name":"base","per_unit_usd":0.1,"unit":"per_second"}],` +
		`"billing_expr":"tier(\"a\", (duration > 0 ? duration : 10) * 0.2) : tier(\"skip\", (duration > 0 ? duration : 5) * -1) : tier(\"a\", (duration > 0 ? duration : 5) * 0.3) : tier(\"b\", (duration > 0 ? duration : 5) * 0.4)",` +
		`"source":"x"}`
	view, err := channelPricingOfficialView(raw)
	require.NoError(t, err)
	require.Len(t, view.official, 2, "negative coefficient and duplicate label are dropped")
	assert.Equal(t, "a", view.official[0].Label)
	assert.InDelta(t, 0.2, view.official[0].USD, 1e-9)
	assert.Equal(t, "b", view.official[1].Label)
	assert.InDelta(t, 0.4, view.official[1].USD, 1e-9)
}

// An expression with a single tier must not fabricate extra tiers, and a
// non-positive / unparseable coefficient must be rejected (fail-closed) so a
// malformed upstream rule never advertises a wrong official price.
func TestChannelPricingOfficialViewBillingExprTiersFailClosed(t *testing.T) {
	raw := `{"currency":"USD","unit":"expression","tiers":[{"range_name":"base","per_unit_usd":0.1,"unit":"per_second"}],` +
		`"billing_expr":"tier(\"only\", duration * 0.1)", "source":"x"}`
	view, err := channelPricingOfficialView(raw)
	require.NoError(t, err)
	assert.Len(t, view.official, 1, "a single-tier expression keeps one tier")

	badRaw := `{"currency":"USD","unit":"expression","tiers":[{"range_name":"base","per_unit_usd":0.1,"unit":"per_second"}],` +
		`"billing_expr":"tier(\"a\", duration * 0.2) : tier(\"b\", duration * -1)", "source":"x"}`
	badView, err := channelPricingOfficialView(badRaw)
	require.NoError(t, err)
	for _, tier := range badView.official {
		assert.Greater(t, tier.USD, 0.0, "non-positive coefficients must be dropped")
	}
}

// 百炼 token 行（阿里自有 qwen 模型）把帮助中心价写入 channel_price，tiers 为空。
// 这类快照必须进入卡片解析，并把第一手来源标记随统一显示契约下发；第三方
// 模型即使来自同一页面也只能保持 CHANNEL_QUOTE（方案 §5.3）。
func TestChannelPricingOfficialViewLiftsAlibabaOwnedHelpCenterChannelPrice(t *testing.T) {
	raw := `{"currency":"CNY","normalized_currency":"USD","unit":"per_1m_token",` +
		`"price_kind":"CHANNEL_QUOTE","source":"https://help.aliyun.com/zh/model-studio/model-pricing",` +
		`"model_name":"qwen-plus","model_provider":"qwen",` +
		`"verification_status":"VERIFIED","freshness_state":"CURRENT_VERIFIED",` +
		`"tiers":null,"channel_price":{"range_name":"Default","unit":"per_1m_tokens",` +
		`"input_per_million_usd":2.39880059970015,"output_per_million_usd":8.395802098950524,` +
		`"raw_components":[{"type":"input_token","name":"model studio help-center price",` +
		`"raw_amount":16,"raw_currency":"CNY","normalized_currency":"USD",` +
		`"normalized_usd":2.39880059970015,"price_source":"bailian-channel"}]}}`
	require.True(t, ChannelOfficialReferenceAvailable(raw),
		"help-center snapshot must pass the shared official-reference gate")

	view, err := channelPricingOfficialView(raw)
	require.NoError(t, err)
	require.NotNil(t, view.tier)
	assert.True(t, view.authoritative)
	assert.Equal(t, "per_1m_tokens", view.unit)
	require.Len(t, view.official, 1)
	assert.InDelta(t, 2.39880059970015, view.official[0].USD, 1e-12)

	entry := channelPriceDisplayView("优特-百炼", channelInternalPrice{
		quotaType:        0,
		officialTier:     view.tier,
		officialUnit:     view.unit,
		officialTiers:    view.official,
		officialVerified: view.authoritative,
		officialSource:   view.source,
	})
	assert.True(t, entry.OfficialVerified)
	assert.True(t, IsBailianHelpCenterOfficialSource(entry.OfficialSource))
	assert.Equal(t, "per_1m_tokens", entry.OfficialUnit)
	assert.InDelta(t, 1.199400299850075, entry.OfficialModelRatio, 1e-12)
}

// 方案 §5.3：glm-5.3-prime 是智谱第三方模型，百炼帮助中心价只能作为渠道报价。
// 即使快照带有 help-center 证据与可展示金额，也不得取得官方价身份或角标资格。
func TestBailianHelpCenterPriceNeverPromotesThirdPartyModel(t *testing.T) {
	raw := `{"currency":"CNY","normalized_currency":"USD","unit":"per_1m_token",` +
		`"price_kind":"CHANNEL_QUOTE","source":"https://help.aliyun.com/zh/model-studio/model-pricing",` +
		`"model_name":"glm-5.3-prime","model_provider":"zhipu",` +
		`"tiers":null,"channel_price":{"range_name":"Default","unit":"per_1m_tokens",` +
		`"input_per_million_usd":2.39880059970015,"output_per_million_usd":8.395802098950524,` +
		`"raw_components":[{"type":"input_token","name":"model studio help-center price",` +
		`"raw_amount":16,"raw_currency":"CNY","normalized_currency":"USD",` +
		`"normalized_usd":2.39880059970015,"price_source":"bailian-channel"}]}}`
	assert.False(t, ChannelOfficialReferenceAvailable(raw),
		"第三方模型的百炼价格不得成为官方价证据")
	assert.False(t, ChannelPricingOfficialDisplayAvailable(raw),
		"第三方模型的百炼价格不得获得官方价角标资格")
}

func TestChannelOfficialReferenceAvailableRejectsPlainChannelQuote(t *testing.T) {
	raw := `{"price_kind":"CHANNEL_QUOTE","source":"https://help.aliyun.com/zh/model-studio/model-pricing",` +
		`"verification_status":"VERIFIED","freshness_state":"CURRENT_VERIFIED",` +
		`"tiers":[{"range_name":"Default","unit":"per_1m_tokens",` +
		`"input_per_million_usd":9,"raw_components":[{"type":"input_token",` +
		`"name":"channel quote","raw_amount":9,"raw_currency":"CNY",` +
		`"normalized_usd":1.35,"price_source":"third-party-channel"}]}]}`
	assert.False(t, ChannelOfficialReferenceAvailable(raw),
		"a plain channel quote must not be promoted to an official price")
	assert.False(t, ChannelPricingOfficialDisplayAvailable(raw),
		"a plain channel quote is not a current official price even when it carries verified-looking amounts")
}

func TestChannelPricingOfficialDisplayAvailableRejectsEmptyTier(t *testing.T) {
	raw := `{"price_kind":"OFFICIAL_LIST",` +
		`"source":"https://example.com/pricing","tiers":[{"range_name":"Default",` +
		`"unit":"per_image","raw_components":[]}]}`
	assert.False(t, ChannelPricingOfficialDisplayAvailable(raw),
		"a tier without any positive amount must not be annotated as priced")
}

// Regression: Bailian multi-tier per-second models (e.g. happyhorse-1.0-i2v)
// store the converted official amount in raw_components[].normalized_usd, not
// in tier.per_unit_usd. Without lifting that value the plaza falls back to an
// unrelated global preset (CNY 0.9 shown as $0.9/s) and loses the official row.
func TestChannelPriceDisplayViewLiftsNormalizedUSDFromRawComponents(t *testing.T) {
	raw := `{"currency":"CNY","source_currency":"CNY","normalized_currency":"USD",` +
		`"fx_rate_to_usd":6.66,"unit":"per_second",` +
		`"tiers":[{"range_name":"Default|720P","unit":"per_second",` +
		`"raw_price_types":["video_ratio_720p"],` +
		`"raw_components":[{"type":"video_ratio_720p","raw_amount":0.9,` +
		`"raw_currency":"CNY","normalized_usd":0.13513513513513514}]},` +
		`{"range_name":"Default|1080P","unit":"per_second",` +
		`"raw_price_types":["video_ratio_1080p"],` +
		`"raw_components":[{"type":"video_ratio_1080p","raw_amount":1.6,` +
		`"raw_currency":"CNY","normalized_usd":0.24024024024024024}]}]}`
	view, err := channelPricingOfficialView(raw)
	require.NoError(t, err)
	require.NotNil(t, view.tier)
	price := channelInternalPrice{
		quotaType:     2,
		officialTier:  view.tier,
		officialUnit:  view.unit,
		officialTiers: view.official,
	}
	entry := channelPriceDisplayView("E2E-百炼", price)
	assert.InDelta(t, 0.13513513513513514, entry.OfficialPerSecondUSD, 1e-12,
		"official per-second must come from normalized_usd, not the raw CNY amount")
	// Every tier must reach the display contract with its own label and USD,
	// so the plaza card can show 720P/1080P separately and compute each tier's
	// markup against the matching official tier instead of a single 720P value.
	require.Len(t, entry.OfficialTiers, 2, "both official tiers must be carried to the card")
	assert.Equal(t, "720P", entry.OfficialTiers[0].Label)
	assert.InDelta(t, 0.13513513513513514, entry.OfficialTiers[0].USD, 1e-12)
	assert.Equal(t, "1080P", entry.OfficialTiers[1].Label)
	assert.InDelta(t, 0.24024024024024024, entry.OfficialTiers[1].USD, 1e-12)
}

// Regression: Bailian image models (qwen-image-3.0/pro) publish two raw
// components in one per_image tier — `input_token` (the per-input-image
// charge, ¥0.02) and `image_standard` (the actual generation price, ¥0.25/¥0.5).
// The tier's per_unit_usd was written from whichever component came first
// (input_token), so the official list advertised $0.002994 instead of the
// $0.037425/$0.074850 generation price — ~12-25x too low. The generation
// component is authoritative for a per_image tier and must win, and each
// range (1k/2k) must keep its own price. This is the display-side counterpart
// of the fetchAlibabaOfficialReference fix.
func TestChannelPricingOfficialViewPerImagePrefersGenerationComponent(t *testing.T) {
	raw := `{"currency":"CNY","source_currency":"CNY","normalized_currency":"USD",` +
		`"fx_rate_to_usd":6.68,"unit":"per_image","price_kind":"OFFICIAL_LIST",` +
		`"tiers":[` +
		`{"range_name":"Default|1k","unit":"per_image","per_unit_usd":0.0029940119760479044,` +
		`"raw_components":[{"type":"input_token","raw_amount":0.02,"normalized_usd":0.0029940119760479044},` +
		`{"type":"image_standard","raw_amount":0.25,"normalized_usd":0.037425149700598806}]},` +
		`{"range_name":"Default|2k","unit":"per_image","per_unit_usd":0.0029940119760479044,` +
		`"raw_components":[{"type":"input_token","raw_amount":0.02,"normalized_usd":0.0029940119760479044},` +
		`{"type":"image_standard","raw_amount":0.5,"normalized_usd":0.07485029940119761}]}]}`
	view, err := channelPricingOfficialView(raw)
	require.NoError(t, err)
	require.Len(t, view.official, 2, "both 1k and 2k image tiers must be published")
	assert.Equal(t, "1k", view.official[0].Label)
	assert.InDelta(t, 0.037425149700598806, view.official[0].USD, 1e-12,
		"generation price must win over the per-input-image charge")
	assert.Equal(t, "2k", view.official[1].Label)
	assert.InDelta(t, 0.07485029940119761, view.official[1].USD, 1e-12)
}

// TestChannelPriceDisplayViewKeepsVisualOfficialRatios locks the image-output
// official-price chain for tiered-expression image models (gemini-nano-banana,
// gemini-3.1-flash-image). The normalized_pricing tier publishes every absolute
// USD dimension; the display view must convert each visual/long-cache dimension
// into the preset-style ratio (dimension / input) so the plaza can reconstruct
// the official price and render a discount badge. Before the fix only the token
// dimensions were carried, so the card showed "$15 / -" with no -50% badge.
func TestChannelPriceDisplayViewKeepsVisualOfficialRatios(t *testing.T) {
	cases := []struct {
		name           string
		normalized     string
		wantImageOut   float64
		wantCreate1h   float64
		wantAudioOut   float64
		nilImageOutput bool
	}{
		{
			name: "gemini-nano-banana-2.1",
			normalized: `{"currency":"USD","unit":"expression","tiers":[{"range_name":"base",` +
				`"input_per_million_usd":1.5,"output_per_million_usd":7.5,` +
				`"image_output_per_million_usd":30,"unit":"per_1m_token"}]}`,
			wantImageOut: 20, // 30 / 1.5
		},
		{
			name: "gemini-3.1-flash-image",
			normalized: `{"currency":"USD","unit":"expression","tiers":[{"range_name":"base",` +
				`"input_per_million_usd":0.5,"output_per_million_usd":0.75,` +
				`"cache_per_million_usd":0.5,"create_cache_per_million_usd":0.75,` +
				`"create_cache_1h_per_million_usd":1.5,` +
				`"image_output_per_million_usd":120,` +
				`"audio_input_per_million_usd":0.25,"audio_output_per_million_usd":0.5,` +
				`"unit":"per_1m_token"}]}`,
			wantImageOut: 240, // 120 / 0.5
			wantCreate1h: 3,   // 1.5 / 0.5
			wantAudioOut: 1,   // 0.5 / 0.5
		},
		{
			name: "unpriced dimension stays nil",
			normalized: `{"currency":"USD","unit":"expression","tiers":[{"range_name":"base",` +
				`"input_per_million_usd":2,"output_per_million_usd":8,"unit":"per_1m_token"}]}`,
			nilImageOutput: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view, err := channelPricingOfficialView(tc.normalized)
			require.NoError(t, err)
			entry := channelPriceDisplayView("优特-精选", channelInternalPrice{
				quotaType:     0,
				officialTier:  view.tier,
				officialUnit:  view.unit,
				officialTiers: view.official,
			})
			if tc.nilImageOutput {
				assert.Nil(t, entry.OfficialImageOutputRatio,
					"a dimension the upstream never priced must stay nil, not fall back")
				return
			}
			require.NotNil(t, entry.OfficialImageOutputRatio)
			assert.InDelta(t, tc.wantImageOut, *entry.OfficialImageOutputRatio, 1e-12)
			if tc.wantCreate1h > 0 {
				require.NotNil(t, entry.OfficialCreateCache1hRatio)
				assert.InDelta(t, tc.wantCreate1h, *entry.OfficialCreateCache1hRatio, 1e-12)
			}
			if tc.wantAudioOut > 0 {
				require.NotNil(t, entry.OfficialAudioCompletionRatio)
				assert.InDelta(t, tc.wantAudioOut, *entry.OfficialAudioCompletionRatio, 1e-12)
			}
		})
	}
}

// 以下三个用例共享同一份来源身份合格、金额为正的 OFFICIAL_LIST 证据，
// 只改变验证状态与新鲜度，证明标注门禁拒绝的是过期证据本身，
// 而不是来源身份检查误伤。
func officialDisplayEvidence(status, freshness string) string {
	return `{"price_kind":"OFFICIAL_LIST",` +
		`"source":"https://vendor.example/pricing",` +
		`"model_name":"test-model","model_provider":"test-provider",` +
		`"currency":"USD","unit":"per_1m_token",` +
		`"verification_status":"` + status + `","freshness_state":"` + freshness + `",` +
		`"tiers":[{"range_name":"Default","unit":"per_1m_token",` +
		`"input_per_million_usd":1.25,"output_per_million_usd":5,` +
		`"raw_components":[{"type":"input_token","name":"official list price",` +
		`"raw_amount":1.25,"raw_currency":"USD","normalized_currency":"USD",` +
		`"normalized_usd":1.25}]}]}`
}

func TestChannelPricingOfficialDisplayAvailableRejectsStaleEvidence(t *testing.T) {
	raw := officialDisplayEvidence("STALE", "LAST_KNOWN_GOOD")

	assert.False(
		t,
		ChannelPricingOfficialDisplayAvailable(raw),
		"历史可信但已过期的价格不能被判定为当前官方价",
	)
}

func TestChannelPricingOfficialDisplayAvailableRejectsVerifiedStale(t *testing.T) {
	raw := officialDisplayEvidence("VERIFIED", "STALE")

	assert.False(
		t,
		ChannelPricingOfficialDisplayAvailable(raw),
		"VERIFIED 不能覆盖 STALE 新鲜度",
	)
}

func TestChannelPricingOfficialDisplayAvailableAcceptsCurrentVerified(t *testing.T) {
	raw := officialDisplayEvidence("VERIFIED", "CURRENT_VERIFIED")

	assert.True(
		t,
		ChannelPricingOfficialDisplayAvailable(raw),
		"当前有效且来源身份合格的官方价必须可用",
	)
}

func TestUterRouteSixPriceDisplayUsesStoredRealUSDWithoutFX(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 6.69
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	cardInput := 4.0
	cardOutput := 20.0
	normalized, err := common.Marshal(ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "expression",
		CardOriginalPrice: &ChannelPricingTier{
			RangeName:           "card_original",
			Unit:                "per_1m_token",
			InputPerMillionUSD:  MoneyFromFloatPtr(&cardInput),
			OutputPerMillionUSD: MoneyFromFloatPtr(&cardOutput),
		},
		ChannelOriginalPrice: &ChannelPricingTier{
			RangeName:           "channel_original",
			Unit:                "per_1m_token",
			InputPerMillionUSD:  MoneyFromFloatPtr(&cardInput),
			OutputPerMillionUSD: MoneyFromFloatPtr(&cardOutput),
		},
		CardOriginalTiers: []PricingOfficialTier{{
			Label:    "base",
			USD:      cardInput,
			Currency: "USD",
			Source:   "billing_expr",
		}},
	})
	require.NoError(t, err)
	saleInput := 0.418535127
	saleOutput := 2.092675635
	internal, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(&saleInput),
		OutputUSDPerMillion: MoneyFromFloatPtr(&saleOutput),
	})
	require.NoError(t, err)

	rows := []ChannelModelPricing{
		{
			ChannelId:         1,
			Provider:          "uterroute",
			ModelName:         "router-real-usd-basis",
			NormalizedPricing: string(normalized),
			InternalPricing:   string(internal),
			PricingStatus:     ChannelPricingStatusConfigured,
		},
		{
			ChannelId:         2,
			Provider:          "uterclaude",
			ModelName:         "claude-stored-basis",
			NormalizedPricing: string(normalized),
			InternalPricing:   string(internal),
			PricingStatus:     ChannelPricingStatusConfigured,
		},
	}
	best, _, _, _ := buildChannelInternalPriceViews(
		map[int]string{1: "Uter-Router", 2: "Uter-Claude"}, rows,
	)
	router := channelPriceDisplayView("Uter-Router", best["router-real-usd-basis"])
	require.NotNil(t, router.CardOriginalPrice)
	require.NotNil(t, router.CardOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 4, router.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9,
		"②已是真实美元，显示层不得二次除以汇率")
	require.NotNil(t, router.ChannelOriginalPrice)
	require.NotNil(t, router.ChannelOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 4, router.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	require.Len(t, router.CardOriginalTiers, 1)
	assert.InDelta(t, 4, router.CardOriginalTiers[0].USD, 1e-9)

	claude := channelPriceDisplayView("Uter-Claude", best["claude-stored-basis"])
	require.NotNil(t, claude.CardOriginalPrice)
	require.NotNil(t, claude.CardOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 4, claude.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9,
		"非 Uter-Router 渠道不得被 FX 转换影响")
	assert.InDelta(t, 4, claude.CardOriginalTiers[0].USD, 1e-9)

	var stored ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(rows[0].NormalizedPricing, &stored))
	require.NotNil(t, stored.CardOriginalPrice)
	require.NotNil(t, stored.CardOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 4, stored.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9,
		"normalized_pricing 必须继续保留 ② 原始系数供审计/定价消费")
}

func TestUterRouteSixPriceDisplayIgnoresFXRate(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 0
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	cardInput := 4.0
	normalized, err := common.Marshal(ChannelOfficialPricing{
		CardOriginalPrice: &ChannelPricingTier{
			RangeName:          "card_original",
			Unit:               "per_1m_token",
			InputPerMillionUSD: MoneyFromFloatPtr(&cardInput),
		},
		ChannelOriginalPrice: &ChannelPricingTier{
			RangeName:          "channel_original",
			Unit:               "per_1m_token",
			InputPerMillionUSD: MoneyFromFloatPtr(&cardInput),
		},
		CardOriginalTiers: []PricingOfficialTier{{
			Label: "base", USD: cardInput, Currency: "USD", Source: "billing_expr",
		}},
	})
	require.NoError(t, err)
	internal, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(&cardInput),
		OutputUSDPerMillion: MoneyFromFloatPtr(float64Ptr(20)),
	})
	require.NoError(t, err)

	best, _, _, _ := buildChannelInternalPriceViews(
		map[int]string{1: "Uter-Router"},
		[]ChannelModelPricing{{
			ChannelId:         1,
			Provider:          "uterroute",
			ModelName:         "router-invalid-fx",
			NormalizedPricing: string(normalized),
			InternalPricing:   string(internal),
			PricingStatus:     ChannelPricingStatusConfigured,
		}},
	)
	view := channelPriceDisplayView("Uter-Router", best["router-invalid-fx"])
	require.NotNil(t, view.CardOriginalPrice, "②已是真实美元，显示不再依赖汇率")
	require.NotNil(t, view.ChannelOriginalPrice)
	require.Len(t, view.CardOriginalTiers, 1)
	assert.InDelta(t, 4, view.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 4, view.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 4, view.CardOriginalTiers[0].USD, 1e-9)
}

func TestUterRouteDisplayConsumesMirrorPriceView(t *testing.T) {
	view := UterRouteMirrorPriceView{
		Currency: "USD",
		Catalogue: []UterRouteMirrorViewDimension{
			{Key: "input", Present: true, Value: 4, Unit: "usd_per_1m_token"},
			{Key: "output", Present: true, Value: 20, Unit: "usd_per_1m_token"},
		},
		Tiers: []UterRouteMirrorViewTier{
			{Label: "480p", Dimensions: []UterRouteMirrorViewDimension{{Key: "per_second", Present: true, Value: 0.049, Unit: "usd_per_second"}}},
			{Label: "768p", Dimensions: []UterRouteMirrorViewDimension{{Key: "per_second", Present: true, Value: 0.074, Unit: "usd_per_second"}}},
		},
		Completeness: UterRouteMirrorViewCompleteness{
			ExpectedTierCalls: 2, ResolvedTierCalls: 2, VerbatimOK: true,
		},
	}
	encoded, err := common.Marshal(view)
	require.NoError(t, err)
	legacyInput := 999.0
	normalized, err := common.Marshal(ChannelOfficialPricing{
		MirrorPriceView: encoded,
		CardOriginalPrice: &ChannelPricingTier{
			InputPerMillionUSD: MoneyFromFloatPtr(&legacyInput),
		},
	})
	require.NoError(t, err)

	card, original, tiers := channelSixPriceDisplayViews(ChannelModelPricing{
		Provider: "uterroute", NormalizedPricing: string(normalized),
	})
	require.NotNil(t, card)
	require.NotNil(t, card.InputPerMillionUSD)
	assert.InDelta(t, 4, card.InputPerMillionUSD.Float64(), 1e-9, "②必须消费镜像视图而不是旧标量")
	assert.InDelta(t, 20, card.OutputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, original)
	assert.InDelta(t, 4, original.InputPerMillionUSD.Float64(), 1e-9)
	require.Len(t, tiers, 2)
	assert.Equal(t, "480p", tiers[0].Label)
	assert.Equal(t, "768p", tiers[1].Label)

	// 非法币种口径的视图禁止消费，防止汇率换算回流到角标分母。
	view.FXApplied = true
	encoded, err = common.Marshal(view)
	require.NoError(t, err)
	normalized, err = common.Marshal(ChannelOfficialPricing{
		MirrorPriceView: encoded,
		CardOriginalPrice: &ChannelPricingTier{
			InputPerMillionUSD: MoneyFromFloatPtr(&legacyInput),
		},
	})
	require.NoError(t, err)
	card, _, _ = channelSixPriceDisplayViews(ChannelModelPricing{
		Provider: "uterroute", NormalizedPricing: string(normalized),
	})
	require.NotNil(t, card)
	assert.InDelta(t, 999, card.InputPerMillionUSD.Float64(), 1e-9, "非法视图必须回退旧字段")
}
