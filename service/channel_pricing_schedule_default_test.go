package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// The fallback carries cadence/review behavior only. No sale-price rule is
// implied: the operator's panel rule is the sole automatic price authority.
func TestDefaultChannelPricingSchedule(t *testing.T) {
	s := DefaultChannelPricingSchedule()
	require.True(t, s.Enabled)
	require.False(t, s.ApplyOnSync)
	require.Empty(t, s.Basis)
	require.Equal(t, BatchPricingModeNone, s.Mode)
	require.Zero(t, s.Value)
	require.Equal(t, "auto", s.ReviewMode)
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

	// A stored schedule with no panel rule carries only cadence/review behavior;
	// it must not supply a sale-price formula.
	resolved, explicit := ResolveChannelPricingSchedule(1270)
	require.True(t, explicit)
	require.Equal(t, BatchPricingModeNone, resolved.Mode)
	require.Empty(t, resolved.Basis)
	require.Zero(t, resolved.Value)

	// An unconfigured channel falls back to the cadence-only default.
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

func TestAutomaticChannelSyncAllowedHonorsDisabledSchedule(t *testing.T) {
	disabled := ChannelPricingSchedule{Enabled: false, ApplyOnSync: true}
	enabled := ChannelPricingSchedule{Enabled: true, ApplyOnSync: true}

	// Every timed sync (generic, Uter.api, Uter Route, Bailian) must stop when
	// an explicitly stored schedule is disabled, even if a valid panel rule is
	// present and ResolveChannelPricingSchedule therefore sets ApplyOnSync.
	require.False(t, automaticChannelSyncAllowed(disabled, true, false, 0))
	require.True(t, automaticChannelSyncAllowed(enabled, true, false, 0))

	// An unconfigured channel uses the cadence-only default and stays eligible.
	require.True(t, automaticChannelSyncAllowed(DefaultChannelPricingSchedule(), false, false, 0))

	// A single-channel forced refresh is an operator action, not a timed sync.
	require.True(t, automaticChannelSyncAllowed(disabled, true, true, 42))
	// A global force without a channel id must not bypass the disable switch.
	require.False(t, automaticChannelSyncAllowed(disabled, true, true, 0))
}
