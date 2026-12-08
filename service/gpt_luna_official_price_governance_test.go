package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func lunaOfficialReferences() map[string]map[string]float64 {
	return map[string]map[string]float64{
		"gpt-6-luna": {
			"model_ratio":        0.05,
			"completion_ratio":   5,
			"cache_ratio":        0.1,
			"create_cache_ratio": 1.25,
		},
		"gpt-5.6-luna": {
			"model_ratio":        0.1,
			"completion_ratio":   6,
			"cache_ratio":        0.1,
			"create_cache_ratio": 1.25,
		},
	}
}

func lunaUpstreamQuoteRow(modelName string) model.ChannelModelPricing {
	return model.ChannelModelPricing{
		ChannelId:     1375,
		Provider:      "uterapi",
		ModelName:     modelName,
		PricingSource: "uterapi:/api/pricing",
		NormalizedPricing: `{
			"source":"uterapi:/api/pricing","price_kind":"BILLING_EXPRESSION","unit":"expression",
			"tiers":null,
			"channel_price":{"range_name":"channel","input_per_million_usd":0.12,"output_per_million_usd":0.6,"unit":"per_1m_token"},
			"billing_expr":"len <= 272000 ? tier(\"0_272k\", p * 2 + cr * 0.2 + cc * 2.5 + c * 10) : tier(\"272k_plus\", p * 4 + cr * 0.4 + cc * 5 + c * 15)",
			"expression_status":"EXECUTABLE","discount_group":"Codex Pro","discount_ratio":0.4,
			"billing_mode":"tiered_expr"
		}`,
	}
}

// 用户反馈的 GPT-Pro/Max/Ultra luna 错价必须按 P0/P1/P2 官方参考价重算，
// 不能沿用上游 sol 档或渠道折扣表达式。
func TestResolveBatchBasePriceLunaUsesGatedOfficialReference(t *testing.T) {
	cases := []struct {
		name   string
		input  float64
		output float64
		cache  float64
		write  float64
	}{
		{name: "gpt-6-luna", input: 0.1, output: 0.5, cache: 0.01, write: 0.125},
		{name: "gpt-5.6-luna", input: 0.2, output: 1.2, cache: 0.02, write: 0.25},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base, reason := resolveBatchBasePriceWithReferences(
				lunaUpstreamQuoteRow(tc.name), BatchPricingBasisOfficial, lunaOfficialReferences(),
			)
			require.Empty(t, reason)
			require.Equal(t, model.ChannelPricingModePerMillionTokens, base.mode)
			require.NotNil(t, base.inputUSD)
			require.NotNil(t, base.outputUSD)
			require.NotNil(t, base.cacheUSD)
			require.NotNil(t, base.cacheWriteUSD)
			assert.InDelta(t, tc.input, *base.inputUSD, 1e-9)
			assert.InDelta(t, tc.output, *base.outputUSD, 1e-9)
			assert.InDelta(t, tc.cache, *base.cacheUSD, 1e-9)
			assert.InDelta(t, tc.write, *base.cacheWriteUSD, 1e-9)
		})
	}
}

func TestResolveBatchBasePriceRejectsLunaUpstreamQuoteWithoutOfficialReference(t *testing.T) {
	base, reason := resolveBatchBasePriceWithReferences(
		lunaUpstreamQuoteRow("gpt-6-luna"), BatchPricingBasisOfficial, nil,
	)
	require.Empty(t, base.expr, "a gateway quote must never become an official billing expression")
	require.Contains(t, reason, "upstream channel expression is not a vendor official price")
}

func TestLunaOfficialReferenceExpressionUsesVendorPrice(t *testing.T) {
	entry, ok := authoritativeOfficialReference("gpt-6-luna", lunaOfficialReferences())
	require.True(t, ok)
	tier, _, ok := officialReferenceTier(entry)
	require.True(t, ok)
	view := model.ChannelOfficialPricing{
		Currency: "USD", Unit: tier.Unit,
		Source: officialReferencePricingSource,
		Tiers:  []model.ChannelPricingTier{tier},
	}
	internal := officialReferenceExpression(view, 100, "uterapi")
	require.NotEmpty(t, internal)
	assert.Contains(t, internal, `p * 0.1`)
	assert.Contains(t, internal, `cr * 0.01`)
	assert.Contains(t, internal, `cc * 0.125`)
	assert.Contains(t, internal, `c * 0.5`)
}

func TestApplyGroupRatioToLunaUsesOfficialReferenceTier(t *testing.T) {
	entry, ok := authoritativeOfficialReference("gpt-6-luna", lunaOfficialReferences())
	require.True(t, ok)
	tier, _, ok := officialReferenceTier(entry)
	require.True(t, ok)
	view := model.ChannelOfficialPricing{
		Currency: "USD", Unit: tier.Unit,
		Source: officialReferencePricingSource,
		Tiers:  []model.ChannelPricingTier{tier},
		// 这条残留的上游表达式属于 sol 档报价，不能被当作 luna 的渠道价来源。
		BillingExpr:      `tier("base", p * 2 + c * 10)`,
		ExpressionStatus: "EXECUTABLE",
		PriceKind:        "BILLING_EXPRESSION",
	}
	encoded, err := common.Marshal(view)
	require.NoError(t, err)
	record := model.ChannelOfficialPricingRecord{
		ChannelId:         1377,
		Provider:          "uterapi",
		ModelName:         "gpt-6-luna",
		OfficialPricing:   `{}`,
		NormalizedPricing: string(encoded),
		Source:            "uterapi:/api/pricing",
	}

	ratio := 0.3
	applyGroupRatioToRecord(&record, "Codex-高级", ratio)

	var got model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &got))
	require.NotNil(t, got.ChannelPrice)
	require.NotNil(t, got.ChannelPrice.InputPerMillionUSD)
	require.NotNil(t, got.ChannelPrice.OutputPerMillionUSD)
	assert.InDelta(t, 0.03, got.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 0.15, got.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9)
	// 方案 §4.4：别名派生价必须标记 DERIVED_FROM_OFFICIAL + UNVERIFIED，
	// 防止推导价被冒充为已验证的真实采购成本或官方价。
	assert.Equal(t, model.PriceDerivationDerivedFromOfficial, got.Derivation)
	assert.Equal(t, string(model.PriceVerificationUnverifiedValue), got.VerificationStatus)
	assert.Equal(t, model.PriceKindClassUpstreamQuote, model.ClassifyPriceKind(got.PriceKind).Class)
}

func TestApplyGroupRatioToNativeQuoteModelUsesExpression(t *testing.T) {
	// claude-sonnet-5-5 shape: the row's own upstream expression is the real
	// quote. Its cache dimension (0.2) differs from the gated vendor reference
	// (0.1) while the input basis matches, so the channel quote must follow the
	// expression, not the reference tier (audit 2026-12-02, defect D2).
	view := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "expression",
		Source: officialReferencePricingSource,
		Tiers: func() []model.ChannelPricingTier {
			input := model.MoneyFromFloat(2)
			output := model.MoneyFromFloat(10)
			cache := model.MoneyFromFloat(0.1)
			createCache := model.MoneyFromFloat(2.5)
			return []model.ChannelPricingTier{{
				RangeName: "Default", Unit: "per_1m_token",
				InputPerMillionUSD:       &input,
				OutputPerMillionUSD:      &output,
				CachePerMillionUSD:       &cache,
				CreateCachePerMillionUSD: &createCache,
			}}
		}(),
		BillingExpr:      `tier("standard", p * 2 + cr * 0.2 + cc * 2.5 + c * 10)`,
		ExpressionStatus: "EXECUTABLE",
	}
	encoded, err := common.Marshal(view)
	require.NoError(t, err)
	record := model.ChannelOfficialPricingRecord{
		ChannelId:         1391,
		Provider:          "uterapi",
		ModelName:         "claude-sonnet-5-5",
		OfficialPricing:   `{}`,
		NormalizedPricing: string(encoded),
		Source:            "uterapi:/api/pricing",
	}

	applyGroupRatioToRecord(&record, "Claude-Basic", 0.9)

	var got model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &got))
	require.NotNil(t, got.ChannelPrice)
	require.NotNil(t, got.ChannelPrice.CachePerMillionUSD)
	assert.InDelta(t, 1.8, got.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 0.18, got.ChannelPrice.CachePerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 9, got.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9)
	// 反向对照：原生报价走自身表达式，不是官方价推导，不得带派生标记。
	assert.Empty(t, got.Derivation, "原生渠道报价不得标记 DERIVED_FROM_OFFICIAL")
	assert.Empty(t, got.VerificationStatus, "原生渠道报价不得被降级为 UNVERIFIED")
}

func TestParseModelsDevGatedLunaKeepsOfficialProviderIdentity(t *testing.T) {
	doc := `{
		"openai": {
			"doc": "https://platform.openai.com/docs/pricing",
			"models": {
				"gpt-6-luna": {"cost": {"input": 0.1, "output": 0.5, "cache_read": 0.01, "cache_write": 0.125}},
				"gpt-6-sol": {"cost": {"input": 2, "output": 10}}
			}
		},
		"reseller-a": {
			"doc": "https://reseller.example/pricing",
			"models": {
				"gpt-6-luna": {"cost": {"input": 0.01, "output": 0.02}}
			}
		}
	}`
	out, err := parseModelsDevOfficialGated(doc)
	require.NoError(t, err)
	require.Contains(t, out, "gpt-6-luna")
	assert.InDelta(t, 0.05, out["gpt-6-luna"]["model_ratio"], 1e-9)
	assert.InDelta(t, 5, out["gpt-6-luna"]["completion_ratio"], 1e-9)
	assert.InDelta(t, 0.1, out["gpt-6-luna"]["cache_ratio"], 1e-9)
	assert.InDelta(t, 1.25, out["gpt-6-luna"]["create_cache_ratio"], 1e-9)
	assert.InDelta(t, 1, out["gpt-6-sol"]["model_ratio"], 1e-9)
}

// TestGenericPricingDeclaredServingModel locks the alias-declaration contract
// at the upstream parser boundary. The prose note is consumed only as a
// display fact; no price coefficient is taken from it.
func TestGenericPricingDeclaredServingModel(t *testing.T) {
	cases := []struct {
		name        string
		modelName   string
		description string
		want        string
	}{
		{
			name:        "luna declares sol as serving and billing model",
			modelName:   "gpt-6-luna",
			description: "gpt-6-luna 目前由 gpt-6-sol 提供：请求会转给 gpt-6-sol，返回的模型名也是 gpt-6-sol，按 gpt-6-sol 的价格计费。",
			want:        "gpt-6-sol",
		},
		{
			name:        "conflicting prose is ignored",
			modelName:   "gpt-6-luna",
			description: "目前由 gpt-6-sol 提供，请求会转给 gpt-6-terra，按 gpt-6-sol 的价格计费。",
			want:        "",
		},
		{
			name:        "self reference is not an alias",
			modelName:   "gpt-6-sol",
			description: "gpt-6-sol 目前由 GPT-6-SOL 提供，按 gpt-6-sol 的价格计费。",
			want:        "",
		},
		{
			name:        "ordinary description carries no alias",
			modelName:   "gpt-6-luna",
			description: "高性价比模型，适合代码与办公。",
			want:        "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := GenericPricingEntry{
				ModelName:   tc.modelName,
				Description: tc.description,
				BillingMode: "tiered_expr",
				BillingExpr: `tier("base", p * 1 + c * 1)`,
			}
			view, _, _ := genericOfficialPricing(entry, 1000, 500000)
			raw, err := common.Marshal(view)
			require.NoError(t, err)
			var decoded model.ChannelOfficialPricing
			require.NoError(t, common.UnmarshalJsonStr(string(raw), &decoded))
			assert.Equal(t, tc.want, decoded.DeclaredServingModel)
		})
	}
}

func TestGenericLunaRecordUsesGatedOfficialReferenceEndToEnd(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/litellm" {
			_, _ = w.Write([]byte(`{}`))
			return
		}
		_, _ = w.Write([]byte(`{
			"openai": {
				"doc": "https://platform.openai.com/docs/pricing",
				"models": {
					"gpt-6-luna": {"cost": {"input": 0.1, "output": 0.5, "cache_read": 0.01, "cache_write": 0.125}}
				}
			}
		}`))
	}))
	defer server.Close()
	resetOfficialPricingCachesForTest()
	defer resetOfficialPricingCachesForTest()
	setOfficialPricingURLForTest("models.dev-all", server.URL+"/models.dev")
	setOfficialPricingURLForTest("litellm", server.URL+"/litellm")
	require.NotEmpty(t, AggregatedOfficialReference(context.Background()))

	expression := `len <= 272000 ? tier("0_272k", p * 2 + cr * 0.2 + cc * 2.5 + c * 10) : tier("272k_plus", p * 4 + cr * 0.4 + cc * 5 + c * 15)`
	records := GenericChannelPricingRecordsWithMapping(
		1375, []string{"gpt-6-luna"}, []GenericPricingEntry{{
			ModelName: "gpt-6-luna", QuotaType: 0,
			BillingMode: "tiered_expr", BillingExpr: expression,
		}}, time.Unix(100, 0), 500000, true, "uterapi", "",
	)
	require.Len(t, records, 1)

	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
	require.Len(t, official.Tiers, 1)
	require.NotNil(t, official.Tiers[0].InputPerMillionUSD)
	require.NotNil(t, official.Tiers[0].OutputPerMillionUSD)
	assert.InDelta(t, 0.1, official.Tiers[0].InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 0.5, official.Tiers[0].OutputPerMillionUSD.Float64(), 1e-9)
	assert.Equal(t, officialReferencePricingSource, official.Source)
	assert.Equal(t, officialReferencePricingSource+"#expression", func() string {
		var internal model.ChannelInternalPricing
		require.NoError(t, common.UnmarshalJsonStr(records[0].InternalPricing, &internal))
		return internal.Source
	}())

	row := model.ChannelModelPricing{
		ChannelId:         records[0].ChannelId,
		Provider:          records[0].Provider,
		ModelName:         records[0].ModelName,
		PricingSource:     records[0].Source,
		NormalizedPricing: records[0].NormalizedPricing,
	}
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Empty(t, reason)
	require.NotNil(t, base.inputUSD)
	assert.InDelta(t, 0.1, *base.inputUSD, 1e-9)
}
