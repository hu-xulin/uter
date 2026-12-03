package service

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestResolveBatchBasePriceBailianUsesChannelCatalog(t *testing.T) {
	row := model.ChannelModelPricing{
		ModelName: "qwen-plus",
		NormalizedPricing: `{
			"currency":"USD","unit":"per_1m_token","channel_price_tiers":[
				{"range_name":"Default","input_per_million_usd":0.8,"output_per_million_usd":2,"unit":"per_1m_token"}
			]
		}`,
	}
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisChannel)
	require.Empty(t, reason)
	require.Equal(t, model.ChannelPricingModePerMillionTokens, base.mode)
	require.NotNil(t, base.inputUSD)
	require.Equal(t, 0.8, *base.inputUSD)
	require.NotNil(t, base.outputUSD)
	require.Equal(t, 2.0, *base.outputUSD)

	_, reason = resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.NotEmpty(t, reason, "Bailian must not present its channel quote as an official vendor price")
}

func TestResolveBatchBasePriceUterRouteRejectsOfficialBasis(t *testing.T) {
	row := model.ChannelModelPricing{
		ModelName: "gpt-a",
		NormalizedPricing: `{
			"price_basis":"UPSTREAM_RATIO_ONLY","quota_type":0,
			"model_ratio":2.5,"completion_ratio":5
		}`,
	}
	_, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Contains(t, reason, "absolute official price unavailable")

	base, reason := resolveBatchBasePrice(row, BatchPricingBasisChannel)
	require.Empty(t, reason)
	require.Equal(t, model.ChannelPricingModePerMillionTokens, base.mode)
	require.NotNil(t, base.inputUSD)
	require.Equal(t, 5.0, *base.inputUSD)
	require.NotNil(t, base.outputUSD)
	require.Equal(t, 25.0, *base.outputUSD)
}

func TestResolveBatchBasePriceUterRoutePerCall(t *testing.T) {
	row := model.ChannelModelPricing{
		ModelName: "image-a",
		NormalizedPricing: `{
			"price_basis":"UPSTREAM_RATIO_ONLY","quota_type":1,
			"model_price":0.04
		}`,
	}
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisChannel)
	require.Empty(t, reason)
	require.Equal(t, model.ChannelPricingModePerCall, base.mode)
	require.NotNil(t, base.perCallUSD)
	require.Equal(t, 0.04, *base.perCallUSD)
}

func TestResolveBatchBasePriceWithoutAnyPrice(t *testing.T) {
	_, reason := resolveBatchBasePrice(model.ChannelModelPricing{ModelName: "empty"}, BatchPricingBasisOfficial)
	require.Contains(t, reason, "no absolute official price")
}

func TestApplyBatchRuleModes(t *testing.T) {
	cases := []struct {
		mode  string
		value float64
		want  float64
		ok    bool
	}{
		{BatchPricingModeDiscount, 0.6, 1.2, true},
		{BatchPricingModeMarkup, 0.1, 2.2, true},
		{BatchPricingModeMultiply, 0.8, 1.6, true},
		{BatchPricingModeAdd, 0.5, 2.5, true},
		{BatchPricingModeFixed, 3, 3, true},
		{BatchPricingModeNone, 0, 2, true},
		{BatchPricingModeAdd, -3, 0, false},
	}
	for _, tc := range cases {
		got, ok := applyBatchRule(2, tc.mode, tc.value)
		require.Equal(t, tc.ok, ok, tc.mode)
		if tc.ok {
			require.InDelta(t, tc.want, got, 1e-9, tc.mode)
		}
	}
}

func TestMatchesModelPrefixes(t *testing.T) {
	require.True(t, matchesModelPrefixes("gpt-5", []string{"gpt-"}))
	require.True(t, matchesModelPrefixes("Claude-4", []string{"claude-"}))
	require.False(t, matchesModelPrefixes("gemini-2", []string{"gpt-", "claude-"}))
	require.False(t, matchesModelPrefixes("gpt-5", nil))
}

func TestChannelPricingScheduleEffectiveIntervals(t *testing.T) {
	model, official, channel := (ChannelPricingSchedule{}).EffectiveIntervals()
	require.Equal(t, DefaultModelSyncIntervalMinutes, model)
	require.Equal(t, DefaultOfficialSyncIntervalMinutes, official)
	require.Equal(t, DefaultChannelSyncIntervalMinutes, channel)

	model, official, channel = (ChannelPricingSchedule{
		ModelSyncIntervalMinutes:    60,
		OfficialSyncIntervalMinutes: 120,
		ChannelSyncIntervalMinutes:  30,
	}).EffectiveIntervals()
	require.Equal(t, 60, model)
	require.Equal(t, 120, official)
	require.Equal(t, 30, channel)
}

func TestNormalizeChannelPricingSchedule(t *testing.T) {
	// A channel that never saved a cadence is read back as a zero-value
	// struct; enabling it used to fail basis/mode validation.
	normalized := normalizeChannelPricingSchedule(ChannelPricingSchedule{Enabled: true})
	require.Equal(t, BatchPricingBasisOfficial, normalized.Basis)
	require.Equal(t, BatchPricingModeMultiply, normalized.Mode)
	require.Equal(t, 0.6, normalized.Value)
	require.Equal(t, "auto", normalized.ReviewMode)
	require.True(t, normalized.Enabled)

	// Explicit values must survive normalization, including a zero fixed price.
	explicit := normalizeChannelPricingSchedule(ChannelPricingSchedule{
		Enabled:    true,
		Basis:      BatchPricingBasisChannel,
		Mode:       BatchPricingModeFixed,
		Value:      0,
		ReviewMode: "manual",
	})
	require.Equal(t, BatchPricingBasisChannel, explicit.Basis)
	require.Equal(t, BatchPricingModeFixed, explicit.Mode)
	require.Equal(t, 0.0, explicit.Value)
	require.Equal(t, "manual", explicit.ReviewMode)
}

func TestClassifyModelCategory(t *testing.T) {
	cases := map[string]string{
		"gpt-5":             "text",
		"text-embedding-v3": "embedding",
		"qwen3-asr-flash":   "audio",
		"cosyvoice-v2":      "audio",
		"wan2.2-t2v-plus":   "video",
		"kling-v2":          "video",
		"qwen-image-plus":   "image",
		"flux-1.1-pro":      "image",
	}
	for name, want := range cases {
		if got := ClassifyModelCategory(name); got != want {
			t.Fatalf("ClassifyModelCategory(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestResolveBatchBasePriceMultiTierTaskExpressions(t *testing.T) {
	// 输入来源：百炼官方价目录为每个分辨率档位写一条 tier；值形态：两档同价、
	// 两档不同价、无法组成可执行表达式；字段联动：official basis；状态流：
	// official_only 行在应用批量规则前必须能被定价；端到端：断言返回表达式。
	cases := []struct {
		name           string
		normalized     string
		wantReason     string
		wantExprPart   string
		wantMode       string
		wantNotFlatten bool
	}{
		{
			name: "two equal image tiers become executable expression",
			normalized: `{"currency":"USD","unit":"per_image","price_kind":"OFFICIAL_LIST",
				"tiers":[
					{"range_name":"Default|1k","unit":"per_image","per_unit_usd":0.027027027027027025},
					{"range_name":"Default|2k","unit":"per_image","per_unit_usd":0.027027027027027025}
				],
				"component_prices":[
					{"type":"image_standard","unit":"per_image","usd":0.027027027027027025},
					{"type":"image_standard","unit":"per_image","usd":0.027027027027027025}
				]}`,
			wantExprPart:   `0.027027027027027025 : 0.027027027027027025`,
			wantMode:       model.ChannelPricingModeTieredExpr,
			wantNotFlatten: true,
		},
		{
			name: "two distinct image tiers keep both amounts",
			normalized: `{"currency":"USD","unit":"per_image","price_kind":"OFFICIAL_LIST",
				"tiers":[
					{"range_name":"Default|1k","unit":"per_image","per_unit_usd":0.03753753753753754},
					{"range_name":"Default|2k","unit":"per_image","per_unit_usd":0.07507507507507508}
				],
				"component_prices":[
					{"type":"image_standard","unit":"per_image","usd":0.03753753753753754},
					{"type":"image_standard","unit":"per_image","usd":0.07507507507507508}
				]}`,
			wantExprPart:   `u("output_image_type") == "qima_output_2k" ? 0.07507507507507508 : 0.03753753753753754`,
			wantMode:       model.ChannelPricingModeTieredExpr,
			wantNotFlatten: true,
		},
		{
			name: "multi tier without usable components stays in review",
			normalized: `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST",
				"tiers":[
					{"range_name":"short","input_per_million_usd":1,"output_per_million_usd":2,"unit":"per_1m_token"},
					{"range_name":"long","input_per_million_usd":2,"output_per_million_usd":4,"unit":"per_1m_token"}
				]}`,
			wantReason: "multiple official price tiers require review",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base, reason := resolveBatchBasePrice(model.ChannelModelPricing{
				ModelName:         "qwen-image-3.0",
				NormalizedPricing: tc.normalized,
			}, BatchPricingBasisOfficial)
			if tc.wantReason != "" {
				require.Contains(t, reason, tc.wantReason)
				return
			}
			require.Empty(t, reason)
			require.Equal(t, tc.wantMode, base.mode)
			require.Contains(t, base.expr, tc.wantExprPart)
			require.False(t, base.inputUSD != nil, "multi-tier task price must not be flattened to a scalar")
		})
	}
}

func TestResolveBatchBasePriceRejectsLossyShapes(t *testing.T) {
	cases := []struct {
		name       string
		normalized string
		reason     string
	}{
		{
			name: "multiple tiers",
			normalized: `{"currency":"USD","unit":"per_1m_token","tiers":[
				{"range_name":"short","input_per_million_usd":1,"output_per_million_usd":2,"unit":"per_1m_token"},
				{"range_name":"long","input_per_million_usd":2,"output_per_million_usd":4,"unit":"per_1m_token"}
			]}`,
			reason: "multiple official price tiers",
		},
		{
			name: "ambiguous shape",
			normalized: `{"currency":"USD","unit":"mixed","tiers":[
				{"range_name":"mixed","input_per_million_usd":1,"per_unit_usd":0.1,"unit":"mixed"}
			]}`,
			reason: "ambiguous price shape",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, reason := resolveBatchBasePrice(model.ChannelModelPricing{
				ModelName: "m", NormalizedPricing: tc.normalized,
			}, BatchPricingBasisOfficial)
			require.Contains(t, reason, tc.reason)
		})
	}
}

func TestResolveBatchBasePriceChannelBasisUsesPurchasePrice(t *testing.T) {
	row := model.ChannelModelPricing{
		ModelName: "gpt-priced",
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token",
			"tiers":[{"range_name":"base","input_per_million_usd":2,"output_per_million_usd":4,"unit":"per_1m_token"}],
			"channel_price":{"range_name":"channel","input_per_million_usd":1.2,"output_per_million_usd":2.4,"unit":"per_1m_token"}}`,
	}
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisChannel)
	require.Empty(t, reason)
	require.NotNil(t, base.inputUSD)
	assert.Equal(t, 1.2, *base.inputUSD)
	require.NotNil(t, base.outputUSD)
	assert.Equal(t, 2.4, *base.outputUSD)

	// Without a purchase price the channel basis must not reuse the list price.
	row.NormalizedPricing = `{"currency":"USD","unit":"per_1m_token",
		"tiers":[{"range_name":"base","input_per_million_usd":2,"output_per_million_usd":4,"unit":"per_1m_token"}]}`
	_, reason = resolveBatchBasePrice(row, BatchPricingBasisChannel)
	require.Contains(t, reason, "no upstream purchase price")

	// The official basis still uses the list price.
	base, reason = resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Empty(t, reason)
	assert.Equal(t, 2.0, *base.inputUSD)
}

func TestResolveBatchBasePriceSupportsPerSecond(t *testing.T) {
	base, reason := resolveBatchBasePrice(model.ChannelModelPricing{
		ModelName: "video-a",
		NormalizedPricing: `{"currency":"USD","unit":"per_second","tiers":[
			{"range_name":"video","per_unit_usd":0.08,"unit":"per_second"}
		]}`,
	}, BatchPricingBasisOfficial)
	require.Empty(t, reason)
	require.Equal(t, model.ChannelPricingModePerSecond, base.mode)
	require.NotNil(t, base.perSecondUSD)
	require.Equal(t, 0.08, *base.perSecondUSD)
}

func TestResolveBatchBasePriceSupportsPerImageAsPerCall(t *testing.T) {
	base, reason := resolveBatchBasePrice(model.ChannelModelPricing{
		ModelName: "image-a",
		NormalizedPricing: `{"currency":"USD","unit":"per_image","tiers":[
			{"range_name":"image","per_unit_usd":0.04,"unit":"per_image"}
		]}`,
	}, BatchPricingBasisOfficial)
	require.Empty(t, reason)
	require.Equal(t, model.ChannelPricingModePerCall, base.mode)
	require.NotNil(t, base.perCallUSD)
	require.Equal(t, 0.04, *base.perCallUSD)
}

func TestResolveBatchBasePriceComponentOnlyImageUsesExpression(t *testing.T) {
	// wan2.2-t2i-flash publishes its per-image quote only as a price component, so
	// the official tier looks empty. The rule must still scale that quote instead
	// of leaving the model on an unscaled official price.
	row := model.ChannelModelPricing{
		ModelName: "image-component-only",
		NormalizedPricing: `{"currency":"USD","unit":"per_image","price_kind":"OFFICIAL_LIST",
			"tiers":[{"range_name":"image","unit":"per_image"}],
			"component_prices":[{"type":"image_standard","unit":"per_image","usd":0.04}]}`,
	}
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Empty(t, reason)
	require.Equal(t, model.ChannelPricingModeTieredExpr, base.mode)
	assert.Contains(t, base.expr, `u("image_count") * 0.04`)

	// A component list that cannot form an executable rule stays blocked.
	row.NormalizedPricing = `{"currency":"USD","unit":"per_image","price_kind":"OFFICIAL_LIST",
		"tiers":[{"range_name":"image","unit":"per_image"}],
		"component_prices":[{"type":"image_thinking","unit":"per_image","usd":0.04}]}`
	_, reason = resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Contains(t, reason, "price tier has no usable amount")
}

func TestResolveBatchBasePriceRejectsChannelRatioAsOfficial(t *testing.T) {
	row := model.ChannelModelPricing{
		ModelName: "ratio-only",
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token","price_kind":"CHANNEL_RATIO",
			"ratio_basis":{"raw_ratio":2.5,"basis_usd_per_million":2,"formula":"usd = ratio * 2","formula_version":"newapi-ratio-v1","result_input_usd_per_million":5},
			"tiers":[{"range_name":"base","input_per_million_usd":5,"output_per_million_usd":20,"unit":"per_1m_token"}]}`,
	}
	_, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Contains(t, reason, "official basis unavailable: channel ratio")

	row.NormalizedPricing = `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_ABSOLUTE",
		"tiers":[{"range_name":"base","input_per_million_usd":5,"output_per_million_usd":20,"unit":"per_1m_token"}]}`
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Empty(t, reason)
	require.Equal(t, 5.0, *base.inputUSD)
}

func TestResolveBatchBasePriceAcceptsOfficialList(t *testing.T) {
	row := model.ChannelModelPricing{
		ModelName: "official-list",
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_LIST",
			"source":"https://help.aliyun.com/zh/model-studio/model-pricing",
			"tiers":[{"range_name":"base","input_per_million_usd":1.5,"output_per_million_usd":4.5,"unit":"per_1m_token"}]}`,
	}
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Empty(t, reason)
	require.Equal(t, 1.5, *base.inputUSD)
	require.Equal(t, 4.5, *base.outputUSD)
}

func TestResolveCurrentBatchBasePriceCarriesModalityDimensions(t *testing.T) {
	row := model.ChannelModelPricing{
		ModelName: "omni-a",
		InternalPricing: `{"mode":"per_1m_token","input_per_million_usd":2,"output_per_million_usd":4,
			"image_input_per_million_usd":1.5,"thinking_input_per_million_usd":3,
			"thinking_output_per_million_usd":6,"thinking_cache_per_million_usd":0.5,
			"thinking_create_cache_per_million_usd":2.5,"thinking_image_input_per_million_usd":2.2,
			"multi_input_output_per_million_usd":5,"thinking_multi_input_output_per_million_usd":7}`,
	}
	base, reason := resolveCurrentBatchBasePrice(row)
	require.Empty(t, reason)
	require.Equal(t, 1.5, *base.imageInputUSD)
	require.Equal(t, 3.0, *base.thinkingInputUSD)
	require.Equal(t, 6.0, *base.thinkingOutputUSD)
	require.Equal(t, 0.5, *base.thinkingCacheUSD)
	require.Equal(t, 2.5, *base.thinkingCreateCacheUSD)
	require.Equal(t, 2.2, *base.thinkingImageInputUSD)
	require.Equal(t, 5.0, *base.multiInputOutputUSD)
	require.Equal(t, 7.0, *base.thinkingMultiInputOutputUSD)
}

func TestResolveBatchBasePriceIncludesCacheComponents(t *testing.T) {
	base, reason := resolveBatchBasePrice(model.ChannelModelPricing{
		ModelName: "gpt-a",
		NormalizedPricing: `{"currency":"USD","unit":"per_1m_token","tiers":[
			{"range_name":"base","input_per_million_usd":2,"output_per_million_usd":4,"cache_per_million_usd":1,"create_cache_per_million_usd":2.5,"unit":"per_1m_token"}
		]}`,
	}, BatchPricingBasisOfficial)
	require.Empty(t, reason)
	require.NotNil(t, base.cacheUSD)
	require.Equal(t, 1.0, *base.cacheUSD)
	require.NotNil(t, base.cacheWriteUSD)
	require.Equal(t, 2.5, *base.cacheWriteUSD)
}

// TestValidateBatchRuleBoundaryMatrix 用表驱动固定自动更新规则的数值边界：
// 折扣/倍率/固定价不得归零或溢出，NaN/Inf 与超大有限值一律拒绝。
func TestValidateBatchRuleBoundaryMatrix(t *testing.T) {
	cases := []struct {
		name    string
		mode    string
		value   float64
		wantErr bool
	}{
		{name: "折扣零值必须拒绝", mode: BatchPricingModeDiscount, value: 0, wantErr: true},
		{name: "倍率零值必须拒绝", mode: BatchPricingModeMultiply, value: 0, wantErr: true},
		{name: "固定价零值必须拒绝", mode: BatchPricingModeFixed, value: 0, wantErr: true},
		{name: "正常折扣允许", mode: BatchPricingModeDiscount, value: 0.6},
		{name: "正常固定价允许", mode: BatchPricingModeFixed, value: 4},
		{name: "折扣 NaN 必须拒绝", mode: BatchPricingModeDiscount, value: math.NaN(), wantErr: true},
		{name: "倍率正无穷必须拒绝", mode: BatchPricingModeMultiply, value: math.Inf(1), wantErr: true},
		{name: "固定价负无穷必须拒绝", mode: BatchPricingModeFixed, value: math.Inf(-1), wantErr: true},
		{name: "超大有限倍率必须拒绝", mode: BatchPricingModeMultiply, value: 1e12, wantErr: true},
		{name: "超大有限加价必须拒绝", mode: BatchPricingModeAdd, value: 1e12, wantErr: true},
		{name: "加价负值允许", mode: BatchPricingModeAdd, value: -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateBatchRule(tc.mode, tc.value)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

// TestManualPricingFloatFiniteMatrix 固定手工规则里文本数值的解析边界：
// ParseFloat("NaN")/("Inf") 返回 nil error，必须在业务层显式拒绝。
func TestManualPricingFloatFiniteMatrix(t *testing.T) {
	cases := []struct {
		input    any
		want     float64
		wantOkay bool
	}{
		{input: "0.8", want: 0.8, wantOkay: true},
		{input: " 1.1 ", want: 1.1, wantOkay: true},
		{input: "NaN", wantOkay: false},
		{input: "Inf", wantOkay: false},
		{input: "-Inf", wantOkay: false},
		{input: "1e309", wantOkay: false},
		{input: "", wantOkay: false},
		{input: "abc", wantOkay: false},
		{input: math.Inf(1), wantOkay: false},
		{input: math.NaN(), wantOkay: false},
	}
	for _, tc := range cases {
		t.Run(anyLabel(tc.input), func(t *testing.T) {
			got, ok := manualPricingFloat(tc.input)
			require.Equal(t, tc.wantOkay, ok)
			if tc.wantOkay {
				require.Equal(t, tc.want, got)
			}
		})
	}
}

func anyLabel(value any) string {
	switch typed := value.(type) {
	case string:
		if typed == "" {
			return "empty"
		}
		return typed
	default:
		return "non-string"
	}
}

func TestManualBatchPricingRejectsNonFiniteMargin(t *testing.T) {
	config := channelManualBatchPricingConfig{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
	}
	rule := normalizeManualBatchPricingRule(config)
	require.True(t, rule.valid)

	nanConfig := config
	nanConfig.MinMarginPercent = "NaN"
	_, ok := manualBatchPricingOptions(nanConfig, []string{"model-a"}, rule)
	require.False(t, ok, "NaN margin must not become a non-finite MinMarginRate")

	infConfig := config
	infConfig.MinMarginPercent = "Inf"
	_, ok = manualBatchPricingOptions(infConfig, []string{"model-a"}, rule)
	require.False(t, ok)

	nanRule := normalizeManualBatchPricingRule(channelManualBatchPricingConfig{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: "NaN",
	})
	require.False(t, nanRule.valid, "NaN rule value must not be accepted as a valid panel rule")
}

// TestRoundPriceKeepsLargeFiniteValue 固定极端金额边界：放大取整不得把有限值
// 变成 Inf，也不得在后续 MoneyFromFloat 中静默归零。
func TestRoundPriceKeepsLargeFiniteValue(t *testing.T) {
	require.Equal(t, 1.25, roundPrice(1.250000000004))
	require.Equal(t, 1e308, roundPrice(1e308))
	require.False(t, math.IsInf(roundPrice(math.MaxFloat64/2), 0))
}

// TestSetChannelPricingScheduleBoundaryMatrix 覆盖自动更新计划写入的异常输入：
// 间隔、阈值、审核模式都必须有界，禁用状态也不能写入非法同步间隔。
func TestSetChannelPricingScheduleBoundaryMatrix(t *testing.T) {
	setupBatchPricingDB(t)
	previousOptions := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previousOptions })
	common.OptionMap = map[string]string{}

	valid := func() ChannelPricingSchedule {
		return ChannelPricingSchedule{
			Enabled: true, Basis: BatchPricingBasisOfficial,
			Mode: BatchPricingModeMultiply, Value: 0.6,
		}
	}
	cases := []struct {
		name    string
		mutate  func(*ChannelPricingSchedule)
		wantErr bool
	}{
		{name: "合法计划允许", mutate: func(*ChannelPricingSchedule) {}},
		{name: "总间隔超过一年拒绝", mutate: func(s *ChannelPricingSchedule) { s.IntervalMinutes = maxChannelPricingIntervalMinutes + 1 }, wantErr: true},
		{name: "官方价同步间隔超过一年拒绝", mutate: func(s *ChannelPricingSchedule) { s.OfficialSyncIntervalMinutes = maxChannelPricingIntervalMinutes + 1 }, wantErr: true},
		{name: "渠道价同步间隔负数拒绝", mutate: func(s *ChannelPricingSchedule) { s.ChannelSyncIntervalMinutes = -1 }, wantErr: true},
		{name: "阈值超过百分比拒绝", mutate: func(s *ChannelPricingSchedule) { s.ThresholdPercent = 100.1 }, wantErr: true},
		{name: "阈值 NaN 拒绝", mutate: func(s *ChannelPricingSchedule) { s.ThresholdPercent = math.NaN() }, wantErr: true},
		{name: "未知审核模式拒绝", mutate: func(s *ChannelPricingSchedule) { s.ReviewMode = "bogus" }, wantErr: true},
		{name: "禁用计划仍拒绝负间隔", mutate: func(s *ChannelPricingSchedule) { s.Enabled = false; s.OfficialSyncIntervalMinutes = -1 }, wantErr: true},
		{name: "禁用计划仍拒绝未知审核模式", mutate: func(s *ChannelPricingSchedule) { s.Enabled = false; s.ReviewMode = "bogus" }, wantErr: true},
	}
	for index, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			schedule := valid()
			tc.mutate(&schedule)
			channelID := index + 1
			err := SetChannelPricingSchedule(channelID, schedule)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

// TestManualBatchPricingModelListBoundaryMatrix 固定模型列表的异常形态：
// 空白、重复、大小写和分隔符都不得扩大自动更新范围，也不得重复应用同一规则。
func TestManualBatchPricingModelListBoundaryMatrix(t *testing.T) {
	require.Equal(t,
		[]string{"a", "b", "c-x|d"},
		splitManualBatchPricingList(" a, b; a\n b\r\n c-x|d "),
	)

	config := channelManualBatchPricingConfig{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount,
		Value: 0.5, Scope: "models",
		SelectedModels: []string{" model-a ", "model-b", "model-b", "", "MODEL-C"},
	}
	rule := normalizeManualBatchPricingRule(config)
	require.True(t, rule.valid)

	options, ok := manualBatchPricingOptions(config,
		[]string{"model-a", " model-b ", "MODEL-C", "model-d", "model-b"}, rule)
	require.True(t, ok)
	require.Equal(t, []string{"model-a", "model-b", "MODEL-C"}, options.Models,
		"duplicates must be removed and case must remain exact")

	_, ok = manualBatchPricingOptions(config, []string{"other-model"}, rule)
	require.False(t, ok, "no selected-model overlap must be a no-op, not all models")

	_, ok = manualBatchPricingOptions(config, nil, rule)
	require.False(t, ok, "empty changed models must be a no-op")
}
