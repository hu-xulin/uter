package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestUterRouteOfficialPriceChangeDetection(t *testing.T) {
	before := map[string]channelOfficialPricePoint{
		"model-a": {official: 10, channel: 8},
		"model-b": {official: 20, channel: 16},
		"model-c": {official: 30, channel: 24},
	}
	after := map[string]channelOfficialPricePoint{
		"model-a": {official: 12, channel: 8},  // 官方价变化 → 需重算
		"model-b": {official: 20, channel: 14}, // 渠道价变化 → 需重算
		"model-c": {official: 30, channel: 24}, // 无变化 → 跳过
		"model-d": {official: 40, channel: 32}, // 新增 → 需重算
	}
	served := []string{"model-a", "model-b", "model-c", "model-d"}
	changed := channelOfficialPriceChanged(before, after, served)
	require.ElementsMatch(t, []string{"model-a", "model-b", "model-d"}, changed)

	// 未服务的模型即使变化也不触发重算。
	changed = channelOfficialPriceChanged(before, after, []string{"model-c"})
	require.Empty(t, changed)
}

func TestUterRouteOfficialPriceChangeDetectsNonPrimaryTierChanges(t *testing.T) {
	// 上游只改 output/cache 系数时，主输入价不变，但结算总价会变，必须触发重算。
	tier := func(input, output float64) *model.ChannelPricingTier {
		return &model.ChannelPricingTier{
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
		}
	}
	beforeTier := tier(10, 20)
	afterTier := tier(10, 30)
	before := map[string]channelOfficialPricePoint{
		"model-x": {
			official:    10,
			channel:     8,
			fingerprint: channelOfficialPriceFingerprint(beforeTier, beforeTier),
		},
	}
	after := map[string]channelOfficialPricePoint{
		"model-x": {
			official:    10,
			channel:     8,
			fingerprint: channelOfficialPriceFingerprint(afterTier, beforeTier),
		},
	}
	require.Equal(t, []string{"model-x"}, channelOfficialPriceChanged(before, after, []string{"model-x"}))
}

func TestUterRouteRepriceChangedChannelRespectsManualPrice(t *testing.T) {
	setupManualPricingRuleDB(t)
	seedManualPricingRuleChannel(t, 1, `{"batch_pricing_config":{"basis":"official","mode":"discount","value":"0.5","scope":"all"}}`)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchOfficialRecord(1, "model-a"),
		batchOfficialRecord(1, "model-b"),
	})
	require.NoError(t, err)

	schedule := ChannelPricingSchedule{
		ApplyOnSync: true, Basis: BatchPricingBasisOfficial,
		Mode: BatchPricingModeDiscount, Value: 0.5,
	}
	updated, err := repriceChangedChannel(1, []string{"model-a", "model-b"}, schedule)
	require.NoError(t, err)
	require.Equal(t, 2, updated, "both auto-priced models must be repriced")

	rows, err := model.ListChannelModelPricing(1)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	for _, row := range rows {
		var pricing model.ChannelInternalPricing
		require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &pricing))
		require.Equal(t, 1.5, pricing.InputUSDPerMillion.Float64(), "official 3 * 0.5")
	}

	// 手填价不能被自动重算覆盖。
	require.NoError(t, model.SetChannelInternalPricing(1, "model-a", model.ChannelInternalPricing{
		Mode:                model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  model.MoneyFromFloatPtr(floatPtrForTest(9)),
		OutputUSDPerMillion: model.MoneyFromFloatPtr(floatPtrForTest(18)),
		Source:              "operator", Note: "manual",
	}))
	beforeRows, err := model.ListChannelModelPricing(1)
	require.NoError(t, err)
	manualPrice := ""
	for _, row := range beforeRows {
		if row.ModelName == "model-a" {
			manualPrice = row.InternalPricing
		}
	}
	updated, err = repriceChangedChannel(1, []string{"model-a", "model-b"}, schedule)
	require.NoError(t, err)
	require.Equal(t, 1, updated, "only the non-manual model should be repriced")
	afterRows, err := model.ListChannelModelPricing(1)
	require.NoError(t, err)
	for _, row := range afterRows {
		if row.ModelName == "model-a" {
			require.Equal(t, manualPrice, row.InternalPricing, "hand-edited price must survive")
		}
	}
}

func TestUterRouteRepriceNoOpWithoutRule(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchOfficialRecord(1, "model-a"),
	})
	require.NoError(t, err)
	for _, tc := range []struct {
		name     string
		changed  []string
		schedule ChannelPricingSchedule
	}{
		{"disabled schedule", []string{"model-a"}, ChannelPricingSchedule{}},
		{"apply on sync off", []string{"model-a"}, ChannelPricingSchedule{ApplyOnSync: true}},
		{"mode none", []string{"model-a"}, ChannelPricingSchedule{ApplyOnSync: true, Mode: BatchPricingModeNone}},
		{"no changed models", nil, ChannelPricingSchedule{ApplyOnSync: true, Mode: BatchPricingModeDiscount, Value: 0.5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			updated, err := repriceChangedChannel(1, tc.changed, tc.schedule)
			require.NoError(t, err)
			require.Equal(t, 0, updated)
		})
	}
}

func floatPtrForTest(v float64) *float64 { return &v }

// TestScheduledRepriceFailuresSeparatesExpectedSkips 固定自动更新失败判定：
// 手填价保护、规则不适用属于正常 no-op；写入失败与版本冲突必须让调用方
// 感知，否则同步水位会推进，错误价将永久停留在旧值上。
func TestScheduledRepriceFailuresSeparatesExpectedSkips(t *testing.T) {
	cases := []struct {
		name       string
		result     BatchPricingResult
		wantCount  int
		wantDetail []string
	}{
		{
			name: "只有正常跳过",
			result: BatchPricingResult{Skipped: []BatchPricingSkipped{
				{ModelName: "model-a", Reason: "manual model price preserved"},
				{ModelName: "model-b", Reason: "official basis unavailable"},
			}},
			wantCount: 0,
		},
		{
			name: "写入失败必须计数",
			result: BatchPricingResult{Skipped: []BatchPricingSkipped{
				{ModelName: "model-a", Reason: "manual model price preserved"},
				{ModelName: "model-b", Reason: "database is locked", Failure: true},
			}},
			wantCount:  1,
			wantDetail: []string{"model-b: database is locked"},
		},
		{
			name: "版本冲突必须计数",
			result: BatchPricingResult{
				Conflicts: []string{"model-a|provider||"},
				Skipped: []BatchPricingSkipped{
					{ModelName: "model-a", Reason: "price changed after preview; re-run the preview", Failure: true},
				},
			},
			wantCount:  2,
			wantDetail: []string{"model-a|provider||", "model-a: price changed after preview; re-run the preview"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			count, details := scheduledRepriceFailures(&tc.result)
			require.Equal(t, tc.wantCount, count)
			require.Equal(t, tc.wantDetail, details)
		})
	}
}
