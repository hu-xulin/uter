package service

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func setupManualPricingRuleDB(t *testing.T) {
	t.Helper()
	setupBatchPricingDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}))
}

func seedManualPricingRuleChannel(t *testing.T, id int, settings string) {
	t.Helper()
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:            id,
		Type:          1,
		Status:        1,
		Name:          fmt.Sprintf("manual-rule-channel-%d", id),
		OtherSettings: settings,
	}).Error)
}

func setHiddenPricingSchedule(t *testing.T, channelID int, schedule ChannelPricingSchedule) {
	t.Helper()
	previous := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previous })
	raw, err := common.Marshal(ChannelPricingScheduleSetting{
		Channels: map[string]ChannelPricingSchedule{
			fmt.Sprintf("%d", channelID): schedule,
		},
	})
	require.NoError(t, err)
	common.OptionMap = map[string]string{ChannelPricingScheduleKey: string(raw)}
}

func manualRulePricingRecord(channelID int, modelName string, officialInput, channelInput float64) model.ChannelOfficialPricingRecord {
	officialOutput, channelOutput := officialInput*2, channelInput*2
	officialTier := model.ChannelPricingTier{
		RangeName:           "Default",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(&officialInput),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(&officialOutput),
	}
	channelTier := model.ChannelPricingTier{
		RangeName:           "Default",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(&channelInput),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(&channelOutput),
	}
	normalized := model.ChannelOfficialPricing{
		Currency:          "USD",
		Unit:              "per_1m_token",
		PriceKind:         "OFFICIAL_ABSOLUTE",
		Tiers:             []model.ChannelPricingTier{officialTier},
		ChannelPriceTiers: []model.ChannelPricingTier{channelTier},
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

func TestManualBatchPricingConfigWinsOverHiddenSchedule(t *testing.T) {
	setupManualPricingRuleDB(t)
	hidden := ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeMultiply, Value: 1.1,
		OfficialSyncIntervalMinutes: 10, ChannelSyncIntervalMinutes: 10,
	}
	setHiddenPricingSchedule(t, 1262, hidden)
	seedManualPricingRuleChannel(t, 1262, `{"batch_pricing_config":{"basis":"channel","mode":"discount_plus","value":"0.1","overwrite_manual":false,"protection_mode":"partial"}}`)

	resolved, explicit := ResolveChannelPricingSchedule(1262)
	require.True(t, explicit, "manual pricing config must be treated as explicit")
	require.Equal(t, BatchPricingBasisChannel, resolved.Basis)
	require.Equal(t, BatchPricingModeDiscountPlus, resolved.Mode)
	require.Equal(t, 0.1, resolved.Value)
	require.True(t, resolved.ApplyOnSync, "automatic-update behavior must come from the schedule")
	require.Equal(t, 10, resolved.OfficialSyncIntervalMinutes)

	options := ScheduledBatchPricingOptions(1262, []string{"model-a"}, hidden)
	require.Equal(t, BatchPricingBasisChannel, options.Basis)
	require.Equal(t, BatchPricingModeDiscountPlus, options.Mode)
	require.Equal(t, 0.1, options.Value)
	require.False(t, options.OverwriteManual, "automatic sync must never replace hand-edited model prices")
}

func TestRepriceChangedChannelUsesManualRuleNotHiddenSchedule(t *testing.T) {
	setupManualPricingRuleDB(t)
	hidden := ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeMultiply, Value: 1.1,
	}
	setHiddenPricingSchedule(t, 1262, hidden)
	seedManualPricingRuleChannel(t, 1262, `{"batch_pricing_config":{"basis":"channel","mode":"discount_plus","value":"0.1","overwrite_manual":false,"protection_mode":"partial"}}`)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		manualRulePricingRecord(1262, "model-a", 3, 2),
	})
	require.NoError(t, err)

	updated, err := repriceChangedChannel(1262, []string{"model-a"}, hidden)
	require.NoError(t, err)
	require.Equal(t, 1, updated)

	rows, err := model.ListChannelModelPricing(1262)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	var pricing model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(rows[0].InternalPricing, &pricing))
	require.Equal(t, 2.3, pricing.InputUSDPerMillion.Float64(), "channel 2 + official 3 * 0.1")
	require.Equal(t, 4.6, pricing.OutputUSDPerMillion.Float64(), "channel 4 + official 6 * 0.1")
	require.Contains(t, pricing.Note, "batch: channel discount_plus 0.1000")
}

func TestScheduledBatchPricingOptionsFailsClosedWithoutPanelRule(t *testing.T) {
	setupManualPricingRuleDB(t)
	hidden := ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeMultiply, Value: 1.1,
	}
	options := ScheduledBatchPricingOptions(9999, []string{"model-a"}, hidden)
	require.Equal(t, BatchPricingModeNone, options.Mode, "hidden schedule must never calculate a sale price")
	require.Empty(t, options.Basis)
	require.Zero(t, options.Value)
}

func TestScheduledBatchPricingOptionsRejectsEmptyModels(t *testing.T) {
	setupManualPricingRuleDB(t)
	seedManualPricingRuleChannel(t, 1263, `{"batch_pricing_config":{"basis":"channel","mode":"discount_plus","value":"0.1","scope":"all"}}`)
	options := ScheduledBatchPricingOptions(1263, nil, ChannelPricingSchedule{Enabled: true, ApplyOnSync: true})
	require.Equal(t, BatchPricingModeNone, options.Mode, "empty selection must never be expanded to the whole channel")
}

func TestPanelRuleWorksWithoutStoredSchedule(t *testing.T) {
	setupManualPricingRuleDB(t)
	seedManualPricingRuleChannel(t, 1264, `{"batch_pricing_config":{"basis":"channel","mode":"discount_plus","value":"0.1","scope":"all"}}`)
	resolved, explicit := ResolveChannelPricingSchedule(1264)
	require.True(t, explicit)
	require.True(t, resolved.ApplyOnSync)
	require.Equal(t, BatchPricingModeDiscountPlus, resolved.Mode)
}

func TestMalformedManualBatchPricingConfigFailsClosed(t *testing.T) {
	setupManualPricingRuleDB(t)
	hidden := ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeMultiply, Value: 1.1,
	}
	setHiddenPricingSchedule(t, 1262, hidden)
	seedManualPricingRuleChannel(t, 1262, `{"batch_pricing_config":{"basis":"channel","mode":"bogus","value":"0.1"}}`)

	resolved, explicit := ResolveChannelPricingSchedule(1262)
	require.True(t, explicit)
	require.Equal(t, BatchPricingModeNone, resolved.Mode)
	require.False(t, resolved.ApplyOnSync)

	options := ScheduledBatchPricingOptions(1262, []string{"model-a"}, hidden)
	require.Equal(t, BatchPricingModeNone, options.Mode)
}

func TestBailianAutoRepriceUsesPanelRuleOnly(t *testing.T) {
	setupManualPricingRuleDB(t)
	seedManualPricingRuleChannel(t, 1265, `{"batch_pricing_config":{"basis":"official","mode":"discount","value":"0.5","scope":"models","selected_models":["qwen-plus"]}}`)
	options := ScheduledBatchPricingOptions(1265, []string{"qwen-plus"}, ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeMultiply, Value: 1.1,
	})
	require.Equal(t, BatchPricingModeDiscount, options.Mode)
	require.InDelta(t, 0.5, options.Value, 1e-9)
	require.Equal(t, []string{"qwen-plus"}, options.Models)
	require.False(t, options.OverwriteManual, "automatic sync must preserve hand-edited Bailian prices")
}

func TestManualSelectedModelScopeDoesNotWidenToWholeChannel(t *testing.T) {
	setupManualPricingRuleDB(t)
	hidden := ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeMultiply, Value: 1.1,
	}
	seedManualPricingRuleChannel(t, 1262, `{"batch_pricing_config":{"basis":"channel","mode":"discount_plus","value":"0.1","scope":"models","selected_models":["model-a"]}}`)

	options := ScheduledBatchPricingOptions(1262, []string{"model-b"}, hidden)
	require.Equal(t, BatchPricingModeNone, options.Mode, "no selected model changed must not reprice all models")
}

func TestScheduledBatchPricingOptionsDoesNotExpandManualModelScope(t *testing.T) {
	setupManualPricingRuleDB(t)

	seedManualPricingRuleChannel(
		t,
		1270,
		`{
          "batch_pricing_config": {
            "basis": "channel",
            "mode": "multiply",
            "value": "1.1",
            "scope": "models",
            "selected_models": ["model-a"],
            "overwrite_manual": false
          }
        }`,
	)

	options := ScheduledBatchPricingOptions(
		1270,
		[]string{"model-a", "model-b"},
		ChannelPricingSchedule{},
	)

	require.Equal(t, []string{"model-a"}, options.Models)
	require.False(t, options.OverwriteManual)
}

func TestScheduledBatchPricingOptionsRejectsEmptyChangedModels(t *testing.T) {
	setupManualPricingRuleDB(t)

	seedManualPricingRuleChannel(
		t,
		1271,
		`{
          "batch_pricing_config": {
            "basis": "channel",
            "mode": "multiply",
            "value": "1.1",
            "scope": "all"
          }
        }`,
	)

	options := ScheduledBatchPricingOptions(
		1271,
		nil,
		ChannelPricingSchedule{},
	)

	assert.Equal(t, BatchPricingModeNone, options.Mode)
	assert.Empty(t, options.Models)
}

func TestManualModelPriceUsesStableOwnership(t *testing.T) {
	cases := []struct {
		name     string
		owner    string
		source   string
		note     string
		raw      string
		expected bool
	}{
		{name: "A01 单模型人工售价", source: "manual", note: "operator saved", expected: true},
		{name: "A04 审批售价", source: "review-approved", expected: true},
		{name: "A04 批量审批售价", source: "batch-approved", expected: true},
		{name: "A05 来源为空的历史售价", source: "", expected: true},
		{name: "A05 未知来源的历史售价", source: "legacy-import", expected: true},
		{name: "批量规则售价可被下次批量规则更新", source: "batch", note: "batch: multiply 0.9", expected: false},
		{name: "自动同步售价可被自动更新", source: "newapi-expression", expected: false},
		{name: "篡改 Note 不能绕过人工保护", source: "manual", note: "batch: multiply 0.9", expected: true},
		{name: "残留 AUTO owner 不能绕过人工保护", owner: model.ChannelPricingOwnerAuto, source: "manual", expected: true},
		{name: "显式 OPERATOR owner 优先于自动来源", owner: model.ChannelPricingOwnerOperator, source: "newapi-expression", expected: true},
		{name: "A06 无法解析的价格 JSON", raw: "{broken", expected: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row := model.ChannelModelPricing{
				PricingStatus: model.ChannelPricingStatusConfigured,
				PricingOwner:  tc.owner,
			}
			if tc.raw != "" {
				row.InternalPricing = tc.raw
			} else {
				encoded, err := common.Marshal(model.ChannelInternalPricing{
					Mode:   model.ChannelPricingModePerMillionTokens,
					Source: tc.source,
					Note:   tc.note,
				})
				require.NoError(t, err)
				row.InternalPricing = string(encoded)
			}
			assert.Equal(t, tc.expected, manualModelPrice(row))
		})
	}
}

func TestRepriceChangedChannelPreservesProtectedPrices(t *testing.T) {
	cases := []struct {
		name      string
		channelID int
		source    string
	}{
		{"A01 人工售价不被自动更新覆盖", 1272, "manual"},
		{"A04 审批售价不被自动更新覆盖", 1273, "review-approved"},
		{"A04 批量审批售价不被自动更新覆盖", 1274, "batch-approved"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupManualPricingRuleDB(t)
			seedManualPricingRuleChannel(t, tc.channelID,
				`{"batch_pricing_config":{"basis":"channel","mode":"discount_plus","value":"0.1","scope":"models","selected_models":["model-a"],"overwrite_manual":false}}`)
			_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
				manualRulePricingRecord(tc.channelID, "model-a", 3, 2),
			})
			require.NoError(t, err)

			input, output := 2.0, 4.0
			identity := model.ChannelPricingIdentity{
				ChannelId: tc.channelID, Provider: "test", ModelName: "model-a",
			}
			require.NoError(t, model.SetChannelInternalPricingFor(identity, model.ChannelInternalPricing{
				Mode:                model.ChannelPricingModePerMillionTokens,
				InputUSDPerMillion:  model.MoneyFromFloatPtr(&input),
				OutputUSDPerMillion: model.MoneyFromFloatPtr(&output),
				Source:              tc.source,
				// 备注伪装成批量写入，验证所有权不再依赖可编辑的 Note。
				Note: "batch: tampered note must not bypass protection",
			}))

			updated, err := repriceChangedChannel(
				tc.channelID,
				[]string{"model-a"},
				ChannelPricingSchedule{ApplyOnSync: true},
			)
			require.NoError(t, err)
			require.Equal(t, 0, updated, "受保护售价不得被自动更新覆盖")

			row, err := model.GetChannelModelPricingFor(identity)
			require.NoError(t, err)
			require.NotNil(t, row)
			var internal model.ChannelInternalPricing
			require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
			require.Equal(t, 2.0, internal.InputUSDPerMillion.Float64())
			require.Equal(t, 4.0, internal.OutputUSDPerMillion.Float64())
		})
	}
}
