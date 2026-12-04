package service

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// batchDimensionOfficialRecord 构造一条带 input/output/cache_read/cache_write
// 四个维度的官方价记录，用于验证逐维倍率不会被单一 value 覆盖。
func batchDimensionOfficialRecord(channelID int, modelName string) model.ChannelOfficialPricingRecord {
	input, output, cache, cacheWrite := 3.0, 6.0, 0.3, 3.75
	normalized := model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		Tiers: []model.ChannelPricingTier{{
			RangeName:                "Default",
			InputPerMillionUSD:       model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD:      model.MoneyFromFloatPtr(&output),
			CachePerMillionUSD:       model.MoneyFromFloatPtr(&cache),
			CreateCachePerMillionUSD: model.MoneyFromFloatPtr(&cacheWrite),
			Unit:                     "per_1m_token",
		}},
	}
	encoded, _ := common.Marshal(normalized)
	return model.ChannelOfficialPricingRecord{
		ChannelId:         channelID,
		Provider:          "test",
		ModelName:         modelName,
		Currency:          "USD",
		OfficialPricing:   `{}`,
		NormalizedPricing: string(encoded),
		Source:            "test",
		FetchedAt:         100,
	}
}

func readDimensionInternalPricing(t *testing.T, channelID int, modelName string) model.ChannelInternalPricing {
	t.Helper()
	row, err := model.GetChannelModelPricing(channelID, modelName)
	require.NoError(t, err)
	require.NotNil(t, row)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	return internal
}

func readDimensionInternalPricingFor(t *testing.T, identity model.ChannelPricingIdentity) model.ChannelInternalPricing {
	t.Helper()
	row, err := model.GetChannelModelPricingFor(identity)
	require.NoError(t, err)
	require.NotNil(t, row)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	return internal
}

func TestBatchPricingDimensionValuesAreAppliedPerDimension(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchDimensionOfficialRecord(1, "gpt-dim"),
	})
	require.NoError(t, err)

	_, err = ApplyChannelBatchPricingWithOptions(1, BatchPricingOptions{
		Models: []string{"gpt-dim"},
		Basis:  BatchPricingBasisOfficial,
		Mode:   BatchPricingModeDiscount,
		// 全局值只作为未声明维度的兜底；四个维度各自声明不同倍率。
		Value: 0.9,
		DimensionValues: map[string]float64{
			"input":       0.5,
			"output":      0.8,
			"cache_read":  0.25,
			"cache_write": 0.6,
		},
	})
	require.NoError(t, err)

	internal := readDimensionInternalPricing(t, 1, "gpt-dim")
	require.NotNil(t, internal.InputUSDPerMillion)
	require.NotNil(t, internal.OutputUSDPerMillion)
	require.NotNil(t, internal.CacheUSDPerMillion)
	require.NotNil(t, internal.CreateCacheUSDPerMillion)

	assert.InDelta(t, 3*0.5, internal.InputUSDPerMillion.Float64(), 1e-9,
		"input 必须使用自己的倍率，不能被 output 倍率覆盖")
	assert.InDelta(t, 6*0.8, internal.OutputUSDPerMillion.Float64(), 1e-9,
		"output 必须使用自己的倍率")
	assert.InDelta(t, 0.3*0.25, internal.CacheUSDPerMillion.Float64(), 1e-9,
		"cache_read 必须使用自己的倍率")
	assert.InDelta(t, 3.75*0.6, internal.CreateCacheUSDPerMillion.Float64(), 1e-9,
		"cache_write 必须使用自己的倍率")
}

func TestBatchPricingDimensionValuesDefaultToGlobalValue(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchDimensionOfficialRecord(2, "gpt-default"),
	})
	require.NoError(t, err)

	_, err = ApplyChannelBatchPricingWithOptions(2, BatchPricingOptions{
		Models:          []string{"gpt-default"},
		Basis:           BatchPricingBasisOfficial,
		Mode:            BatchPricingModeDiscount,
		Value:           0.5,
		DimensionValues: map[string]float64{"output": 0.9},
	})
	require.NoError(t, err)

	internal := readDimensionInternalPricing(t, 2, "gpt-default")
	assert.InDelta(t, 3*0.5, internal.InputUSDPerMillion.Float64(), 1e-9,
		"未声明维度必须沿用全局倍率")
	assert.InDelta(t, 6*0.9, internal.OutputUSDPerMillion.Float64(), 1e-9,
		"已声明维度必须使用自己的倍率")
}

func TestBatchPricingDimensionValuesRejectInvalidDeclarations(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchDimensionOfficialRecord(3, "gpt-invalid"),
	})
	require.NoError(t, err)

	cases := []struct {
		name   string
		values map[string]float64
		reason string
	}{
		{"未知维度名", map[string]float64{"prompt": 0.5}, "unknown price dimension"},
		{"空维度名", map[string]float64{"": 0.5}, "dimension name must not be empty"},
		{"折扣倍率为零", map[string]float64{"input": 0}, "value must be greater than zero"},
		{"折扣倍率为负", map[string]float64{"output": -0.2}, "value must be greater than zero"},
		{"折扣倍率 NaN", map[string]float64{"cache_read": math.NaN()}, "value must be a finite number"},
		{"折扣倍率 Inf", map[string]float64{"cache_write": math.Inf(1)}, "value must be a finite number"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ApplyChannelBatchPricingWithOptions(3, BatchPricingOptions{
				Models:          []string{"gpt-invalid"},
				Basis:           BatchPricingBasisOfficial,
				Mode:            BatchPricingModeDiscount,
				Value:           0.5,
				DimensionValues: tc.values,
			})
			require.Error(t, err, "非法逐维声明必须 fail-closed")
			assert.Contains(t, err.Error(), tc.reason)
		})
	}
}

func TestBatchPricingTierDimensionValuesOverrideGlobalDimensionValues(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchDimensionOfficialRecord(4, "gpt-tier"),
	})
	require.NoError(t, err)

	// 档位级覆盖只在 tiered_table 形态下生效，先写入一条两档的销售价，
	// 再用 current basis 让批量引擎按档位处理。
	input, output := 3.0, 6.0
	identity := model.ChannelPricingIdentity{ChannelId: 4, Provider: "test", ModelName: "gpt-tier"}
	require.NoError(t, model.SetChannelInternalPricingFor(identity, model.ChannelInternalPricing{
		Mode:   model.ChannelPricingModeTieredTable,
		Source: "batch",
		Tiers: []model.ChannelInternalPricingTier{
			{RangeName: "Default", Unit: model.ChannelPricingModePerMillionTokens,
				InputUSDPerMillion: model.MoneyFromFloatPtr(&input), OutputUSDPerMillion: model.MoneyFromFloatPtr(&output)},
		},
	}))

	_, err = ApplyChannelBatchPricingWithOptions(4, BatchPricingOptions{
		Models:          []string{"gpt-tier"},
		Basis:           BatchPricingBasisCurrent,
		Mode:            BatchPricingModeDiscount,
		Value:           0.5,
		DimensionValues: map[string]float64{"input": 0.5, "output": 0.5},
		TierRules: []BatchTierRule{{
			RangeName:       "Default",
			Mode:            BatchPricingModeDiscount,
			Value:           0.7,
			DimensionValues: map[string]float64{"output": 0.4},
		}},
	})
	require.NoError(t, err)

	internal := readDimensionInternalPricingFor(t, identity)
	require.Len(t, internal.Tiers, 1)
	assert.InDelta(t, 3*0.7, internal.Tiers[0].InputUSDPerMillion.Float64(), 1e-9,
		"档位未声明的维度沿用档位全局倍率 0.7")
	assert.InDelta(t, 6*0.4, internal.Tiers[0].OutputUSDPerMillion.Float64(), 1e-9,
		"档位级逐维声明必须压过档位全局倍率")
}

func TestSelectBatchTierRulePrefersMostSpecificRule(t *testing.T) {
	rules := []BatchTierRule{
		{
			Mode:  BatchPricingModeMultiply,
			Value: 0.9,
		},
		{
			RangeName: "long",
			Mode:      BatchPricingModeMultiply,
			Value:     0.5,
		},
		{
			RangeName: "long",
			TimeBand:  "extended",
			Mode:      BatchPricingModeMultiply,
			Value:     0.3,
		},
	}

	selected, err := selectBatchTierRule(
		rules,
		"long",
		"extended",
	)

	require.NoError(t, err)
	require.NotNil(t, selected)
	assert.Equal(t, 0.3, selected.Value)
}

func TestSelectBatchTierRuleDoesNotDependOnArrayOrder(t *testing.T) {
	first := []BatchTierRule{
		{
			Mode:  BatchPricingModeMultiply,
			Value: 0.9,
		},
		{
			RangeName: "long",
			Mode:      BatchPricingModeMultiply,
			Value:     0.5,
		},
	}

	second := []BatchTierRule{
		first[1],
		first[0],
	}

	a, err := selectBatchTierRule(first, "long", "default")
	require.NoError(t, err)

	b, err := selectBatchTierRule(second, "long", "default")
	require.NoError(t, err)

	require.NotNil(t, a)
	require.NotNil(t, b)

	assert.Equal(t, a.Mode, b.Mode)
	assert.Equal(t, a.Value, b.Value)
}

func TestSelectBatchTierRuleRejectsEqualSpecificityConflict(t *testing.T) {
	rules := []BatchTierRule{
		{
			RangeName: "long",
			Mode:      BatchPricingModeMultiply,
			Value:     0.5,
		},
		{
			TimeBand: "extended",
			Mode:     BatchPricingModeMultiply,
			Value:    0.7,
		},
	}

	selected, err := selectBatchTierRule(
		rules,
		"long",
		"extended",
	)

	assert.Nil(t, selected)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ambiguous tier pricing rules")
}

func TestSelectBatchTierRuleUsesGlobalRuleOnlyAsFallback(t *testing.T) {
	rules := []BatchTierRule{
		{
			Mode:  BatchPricingModeMultiply,
			Value: 0.9,
		},
		{
			RangeName: "short",
			Mode:      BatchPricingModeMultiply,
			Value:     0.7,
		},
	}

	selected, err := selectBatchTierRule(
		rules,
		"long",
		"default",
	)

	require.NoError(t, err)
	require.NotNil(t, selected)
	assert.Equal(t, 0.9, selected.Value)
}

func TestValidateBatchTierRuleSelectorsRejectsDuplicates(t *testing.T) {
	err := validateBatchTierRuleSelectors([]BatchTierRule{
		{
			RangeName: "long",
			Mode:      BatchPricingModeMultiply,
			Value:     0.5,
		},
		{
			RangeName: " LONG ",
			Mode:      BatchPricingModeMultiply,
			Value:     0.7,
		},
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate tier rule selector")
}

func TestValidateBatchTierRuleSelectorsAllowsDifferentSelectors(t *testing.T) {
	err := validateBatchTierRuleSelectors([]BatchTierRule{
		{
			RangeName: "long",
			Mode:      BatchPricingModeMultiply,
			Value:     0.5,
		},
		{
			TimeBand: "extended",
			Mode:     BatchPricingModeMultiply,
			Value:    0.7,
		},
	})

	require.NoError(t, err)
}

func TestResolveBatchTierDimensionValuePriority(t *testing.T) {
	batchDimensions := map[string]float64{
		"input":  0.8,
		"output": 0.7,
	}

	tierRule := &BatchTierRule{
		RangeName: "long",
		Mode:      BatchPricingModeMultiply,
		Value:     0.6,
		DimensionValues: map[string]float64{
			"output": 0.4,
		},
	}

	assert.Equal(
		t,
		0.6,
		resolveBatchTierDimensionValue(
			tierRule,
			batchDimensions,
			0.9,
			"input",
		),
		"档位已命中但未声明该维度时只能回落到档位全局倍率，不能继承批量逐维倍率",
	)

	assert.Equal(
		t,
		0.4,
		resolveBatchTierDimensionValue(
			tierRule,
			batchDimensions,
			0.9,
			"output",
		),
	)

	assert.Equal(
		t,
		0.8,
		resolveBatchTierDimensionValue(
			nil,
			batchDimensions,
			0.9,
			"input",
		),
	)

	assert.Equal(
		t,
		0.9,
		resolveBatchTierDimensionValue(
			nil,
			nil,
			0.9,
			"input",
		),
	)
}

func TestResolveBatchTierDimensionValueTreatsExplicitOneAsDeclared(t *testing.T) {
	tierRule := &BatchTierRule{
		RangeName: "long",
		Mode:      BatchPricingModeMultiply,
		Value:     0.5,
		DimensionValues: map[string]float64{
			"output": 1,
		},
	}

	assert.Equal(t, 1.0, resolveBatchTierDimensionValue(
		tierRule, map[string]float64{"output": 0.2}, 0.9, "output",
	), "档位显式倍率 1 不能被当成缺失")
	assert.Equal(t, 1.0, resolveBatchTierDimensionValue(
		nil, map[string]float64{"output": 1}, 0.9, "output",
	), "批量显式倍率 1 不能被当成缺失")
}

func TestBatchPricingRejectsExplicitZeroTierValue(t *testing.T) {
	setupBatchPricingDB(t)

	_, err := ApplyChannelBatchPricingWithOptions(8, BatchPricingOptions{
		Models: []string{"gpt-zero-tier"},
		Basis:  BatchPricingBasisOfficial,
		Mode:   BatchPricingModeMultiply,
		Value:  0.9,
		TierRules: []BatchTierRule{{
			RangeName: "Default",
			Mode:      BatchPricingModeMultiply,
			Value:     0,
		}},
	})
	require.Error(t, err, "显式倍率 0 必须被规则校验拒绝，不得静默回退")
	assert.Contains(t, err.Error(), "greater than zero")
}

func TestBatchPricingRuleFingerprintIgnoresTierRuleArrayOrder(t *testing.T) {
	first := BatchPricingOptions{
		Basis: BatchPricingBasisOfficial,
		Mode:  BatchPricingModeMultiply,
		Value: 1.1,
		TierRules: []BatchTierRule{
			{RangeName: "long", Mode: BatchPricingModeMultiply, Value: 0.5},
			{RangeName: "short", Mode: BatchPricingModeMultiply, Value: 0.8},
		},
	}

	second := first
	second.TierRules = []BatchTierRule{
		first.TierRules[1],
		first.TierRules[0],
	}

	a, err := batchPricingRuleFingerprint(1, first)
	require.NoError(t, err)

	b, err := batchPricingRuleFingerprint(1, second)
	require.NoError(t, err)

	assert.Equal(t, a, b)
}

func TestBatchPricingRuleFingerprintChangesWhenValueChanges(t *testing.T) {
	first := BatchPricingOptions{
		Basis: BatchPricingBasisChannel,
		Mode:  BatchPricingModeMultiply,
		Value: 1.1,
	}

	second := first
	second.Value = 1.2

	a, err := batchPricingRuleFingerprint(1, first)
	require.NoError(t, err)

	b, err := batchPricingRuleFingerprint(1, second)
	require.NoError(t, err)

	assert.NotEqual(t, a, b)
}

func TestBatchPricingRuleFingerprintChangesWhenDimensionValueChanges(t *testing.T) {
	first := BatchPricingOptions{
		Basis:           BatchPricingBasisOfficial,
		Mode:            BatchPricingModeMultiply,
		Value:           1.1,
		DimensionValues: map[string]float64{"input": 0.8},
	}

	second := first
	second.DimensionValues = map[string]float64{"input": 0.9}

	a, err := batchPricingRuleFingerprint(1, first)
	require.NoError(t, err)

	b, err := batchPricingRuleFingerprint(1, second)
	require.NoError(t, err)

	assert.NotEqual(t, a, b)
}

func TestBatchPricingRuleFingerprintCoversEveryRuleField(t *testing.T) {
	base := BatchPricingOptions{
		Basis:          BatchPricingBasisOfficial,
		BasePriceKind:  "OFFICIAL_PRICE",
		Mode:           BatchPricingModeMultiply,
		Value:          1.1,
		Models:         []string{"model-a"},
		ModelPrefixes:  []string{"gpt-"},
		Providers:      []string{"openai"},
		Regions:        []string{"us"},
		Deployments:    []string{"d1"},
		PricingSources: []string{"official"},
		Dimensions:     []string{"input"},
		DimensionValues: map[string]float64{
			"input": 0.8,
		},
		TierRules:       []BatchTierRule{{RangeName: "long", Mode: BatchPricingModeMultiply, Value: 0.5}},

		OverwriteManual: false,
		ProtectionMode:  BatchProtectionModePartial,
		ApprovalNote:    "note",
	}
	baseHash, err := batchPricingRuleFingerprint(1, base)
	require.NoError(t, err)

	margin := 0.1
	mutations := []struct {
		name      string
		channelID int
		mutate    func(*BatchPricingOptions)
	}{
		{"channel_id", 2, func(o *BatchPricingOptions) {}},
		{"basis", 1, func(o *BatchPricingOptions) { o.Basis = BatchPricingBasisChannel }},
		{"base_price_kind", 1, func(o *BatchPricingOptions) { o.BasePriceKind = "UPSTREAM_QUOTE" }},
		{"mode", 1, func(o *BatchPricingOptions) { o.Mode = BatchPricingModeDiscount }},
		{"models", 1, func(o *BatchPricingOptions) { o.Models = []string{"model-b"} }},
		{"model_prefixes", 1, func(o *BatchPricingOptions) { o.ModelPrefixes = []string{"claude-"} }},
		{"providers", 1, func(o *BatchPricingOptions) { o.Providers = []string{"anthropic"} }},
		{"regions", 1, func(o *BatchPricingOptions) { o.Regions = []string{"cn"} }},
		{"deployments", 1, func(o *BatchPricingOptions) { o.Deployments = []string{"d2"} }},
		{"pricing_sources", 1, func(o *BatchPricingOptions) { o.PricingSources = []string{"channel"} }},
		{"dimensions", 1, func(o *BatchPricingOptions) { o.Dimensions = []string{"output"} }},
		{"tier_rules", 1, func(o *BatchPricingOptions) {
			o.TierRules = []BatchTierRule{{RangeName: "short", Mode: BatchPricingModeMultiply, Value: 0.5}}
		}},
		{"overwrite_manual", 1, func(o *BatchPricingOptions) { o.OverwriteManual = true }},
		{"min_margin_rate", 1, func(o *BatchPricingOptions) { o.MinMarginRate = &margin }},
		{"protection_mode", 1, func(o *BatchPricingOptions) { o.ProtectionMode = BatchProtectionModeStrict }},
		{"approval_note", 1, func(o *BatchPricingOptions) { o.ApprovalNote = "other note" }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			options := base
			tc.mutate(&options)
			hash, err := batchPricingRuleFingerprint(tc.channelID, options)
			require.NoError(t, err)
			assert.NotEqual(t, baseHash, hash, "%s 变化必须使规则快照失效", tc.name)
		})
	}
}

func TestBatchPricingRejectsInvalidTierRules(t *testing.T) {
	cases := []struct {
		name   string
		rule   BatchTierRule
		reason string
	}{
		{"B08 不支持的档位模式", BatchTierRule{
			RangeName: "Default", Mode: "bogus", Value: 0.5,
		}, RuleReasonModeUnsupported},
		{"B09 档位倍率 NaN", BatchTierRule{
			RangeName: "Default", Mode: BatchPricingModeMultiply, Value: math.NaN(),
		}, RuleReasonValueInvalid},
		{"B10 档位倍率 Infinity", BatchTierRule{
			RangeName: "Default", Mode: BatchPricingModeMultiply, Value: math.Inf(1),
		}, RuleReasonValueInvalid},
		{"档位逐维倍率非法", BatchTierRule{
			RangeName: "Default", Mode: BatchPricingModeMultiply, Value: 0.5,
			DimensionValues: map[string]float64{"input": math.NaN()},
		}, RuleReasonValueInvalid},
		{"discount_plus 不允许档位覆盖", BatchTierRule{
			RangeName: "Default", Mode: BatchPricingModeDiscountPlus, Value: 0.1,
		}, "discount plus is only supported"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupBatchPricingDB(t)
			_, err := ApplyChannelBatchPricingWithOptions(10, BatchPricingOptions{
				Models:    []string{"gpt-invalid-tier"},
				Basis:     BatchPricingBasisOfficial,
				Mode:      BatchPricingModeMultiply,
				Value:     1,
				TierRules: []BatchTierRule{tc.rule},
			})
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.reason)
		})
	}
}

func TestBatchPricingTierConflictBlocksWrite(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchDimensionOfficialRecord(12, "gpt-conflict"),
	})
	require.NoError(t, err)

	input, output := 3.0, 6.0
	identity := model.ChannelPricingIdentity{
		ChannelId: 12, Provider: "test", ModelName: "gpt-conflict",
	}
	require.NoError(t, model.SetChannelInternalPricingFor(identity, model.ChannelInternalPricing{
		Mode:   model.ChannelPricingModeTieredTable,
		Source: "batch",
		Tiers: []model.ChannelInternalPricingTier{{
			RangeName: "long", TimeBand: "long",
			Unit:                model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion:  model.MoneyFromFloatPtr(&input),
			OutputUSDPerMillion: model.MoneyFromFloatPtr(&output),
		}},
	}))

	result, err := ApplyChannelBatchPricingWithOptions(12, BatchPricingOptions{
		Models: []string{"gpt-conflict"},
		Basis:  BatchPricingBasisCurrent,
		Mode:   BatchPricingModeMultiply,
		Value:  0.5,
		TierRules: []BatchTierRule{
			{RangeName: "long", Mode: BatchPricingModeMultiply, Value: 0.5},
			{TimeBand: "long", Mode: BatchPricingModeMultiply, Value: 0.7},
		},
	})
	require.NoError(t, err)
	require.Zero(t, result.Updated, "同级规则冲突必须整批阻断")
	require.Len(t, result.Skipped, 1)
	assert.Contains(t, result.Skipped[0].Reason, RuleReasonSelectorAmbiguous)
	assert.True(t, result.Skipped[0].Failure)

	stored := readDimensionInternalPricingFor(t, identity)
	require.Len(t, stored.Tiers, 1)
	assert.Equal(t, 3.0, stored.Tiers[0].InputUSDPerMillion.Float64(),
		"冲突时不得写入部分计算结果")
}

func TestBatchPricingApplyRejectsStaleRuleSnapshot(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchDimensionOfficialRecord(9, "gpt-snapshot"),
	})
	require.NoError(t, err)

	previewOptions := BatchPricingOptions{
		Models: []string{"gpt-snapshot"},
		Basis:  BatchPricingBasisOfficial,
		Mode:   BatchPricingModeMultiply,
		Value:  1.1,
		DryRun: true,
	}
	preview, err := ApplyChannelBatchPricingWithOptions(9, previewOptions)
	require.NoError(t, err)
	require.NotEmpty(t, preview.RuleHash)
	require.NotEmpty(t, preview.Items)

	staleOptions := previewOptions
	staleOptions.DryRun = false
	staleOptions.Value = 1.2
	staleOptions.ExpectedRuleHash = preview.RuleHash
	staleOptions.ExpectedVersions = map[string]string{
		"gpt-snapshot": preview.Items[0].Version,
	}
	_, err = ApplyChannelBatchPricingWithOptions(9, staleOptions)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "RULE_SNAPSHOT_CHANGED")

	row, err := model.GetChannelModelPricing(9, "gpt-snapshot")
	require.NoError(t, err)
	assert.Empty(t, row.InternalPricing, "规则快照变化时必须整批阻断，不得写入价格")

	applyOptions := previewOptions
	applyOptions.DryRun = false
	applyOptions.ExpectedRuleHash = preview.RuleHash
	applyOptions.ExpectedVersions = staleOptions.ExpectedVersions
	applied, err := ApplyChannelBatchPricingWithOptions(9, applyOptions)
	require.NoError(t, err)
	assert.Equal(t, 1, applied.Updated)
	assert.Equal(t, preview.RuleHash, applied.RuleHash)
}

func TestManualBatchPricingConfigCarriesDimensionValues(t *testing.T) {
	rule := channelManualBatchPricingRule{basis: BatchPricingBasisOfficial, mode: BatchPricingModeDiscount, value: 0.6, valid: true}
	config := channelManualBatchPricingConfig{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.6,
		Scope:           "all",
		DimensionValues: map[string]float64{"input": 0.5, "output": 0.8},
	}
	options, ok := manualBatchPricingOptions(config, []string{"gpt-a"}, rule)
	require.True(t, ok)
	assert.Equal(t, map[string]float64{"input": 0.5, "output": 0.8}, options.DimensionValues)

	// 复制语义：修改 options 不得回写 config。
	options.DimensionValues["input"] = 0.1
	assert.Equal(t, 0.5, config.DimensionValues["input"], "逐维声明必须复制，避免共享 map 被改写")
}
