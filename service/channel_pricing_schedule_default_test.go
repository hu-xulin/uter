package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// The fallback rule must sell at the channel quote plus 10% of the official
// price, and must be enabled/apply-on-sync so scheduled syncs actually apply
// it. Manual rules always take precedence over this default.
func TestDefaultChannelPricingSchedule(t *testing.T) {
	s := DefaultChannelPricingSchedule()
	require.True(t, s.Enabled)
	require.True(t, s.ApplyOnSync)
	require.Equal(t, BatchPricingBasisChannel, s.Basis)
	require.Equal(t, BatchPricingModeDiscountPlus, s.Mode)
	require.Equal(t, 0.1, s.Value)
	require.Equal(t, "auto", s.ReviewMode)
	// The default must be a valid rule per the same gate the engine uses.
	require.NoError(t, validateBatchRule(s.Mode, s.Value))
}

func TestResolveChannelPricingScheduleManualWins(t *testing.T) {
	previous := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previous })

	manual := ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisOfficial,
		Mode:  BatchPricingModeMultiply, Value: 0.3,
	}
	setting := ChannelPricingScheduleSetting{
		Channels: map[string]ChannelPricingSchedule{"1270": manual},
	}
	raw, err := common.Marshal(setting)
	require.NoError(t, err)
	common.OptionMap = map[string]string{ChannelPricingScheduleKey: string(raw)}

	// A configured channel resolves to its manual rule even though the
	// fallback is discount_plus/0.1.
	resolved, explicit := ResolveChannelPricingSchedule(1270)
	require.True(t, explicit)
	require.Equal(t, BatchPricingBasisOfficial, resolved.Basis)
	require.Equal(t, BatchPricingModeMultiply, resolved.Mode)
	require.Equal(t, 0.3, resolved.Value)

	// An unconfigured channel falls back to the shared default.
	fallback, explicit := ResolveChannelPricingSchedule(9999)
	require.False(t, explicit)
	require.Equal(t, DefaultChannelPricingSchedule(), fallback)
}

func TestSetChannelPricingScheduleAcceptsDiscountPlus(t *testing.T) {
	previous := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previous })
	previousDB := model.DB
	t.Cleanup(func() { model.DB = previousDB })

	setupBatchPricingDB(t)
	common.OptionMap = map[string]string{}

	// discount_plus on the channel basis is a valid manual rule.
	require.NoError(t, SetChannelPricingSchedule(1, ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisChannel,
		Mode:  BatchPricingModeDiscountPlus, Value: 0.1,
	}))

	// discount_plus on a current-price basis is meaningless and stays blocked.
	require.Error(t, SetChannelPricingSchedule(1, ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisCurrent,
		Mode:  BatchPricingModeDiscountPlus, Value: 0.1,
	}))
}
