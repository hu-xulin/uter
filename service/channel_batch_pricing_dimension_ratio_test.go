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
