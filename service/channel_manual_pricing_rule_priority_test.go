package service

import (
	"fmt"
	"testing"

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

	updated := repriceChangedChannel(1262, []string{"model-a"}, hidden)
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

func TestScheduledBatchPricingOptionsUsesScheduleWithoutManualConfig(t *testing.T) {
	setupManualPricingRuleDB(t)
	hidden := ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeMultiply, Value: 1.1,
	}
	options := ScheduledBatchPricingOptions(9999, []string{"model-a"}, hidden)
	require.Equal(t, BatchPricingBasisChannel, options.Basis)
	require.Equal(t, BatchPricingModeMultiply, options.Mode)
	require.Equal(t, 1.1, options.Value)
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
