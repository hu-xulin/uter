package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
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

func TestDefaultScheduleForChannelType(t *testing.T) {
	// Uter-owned relays mirror upstream models by default.
	for _, channelType := range []int{constant.ChannelTypeUterAPI, constant.ChannelTypeUterRoute} {
		s := DefaultScheduleForChannelType(channelType)
		require.Equal(t, ChannelModelListModeUpstream, s.ModelListMode)
		require.Equal(t, DefaultOfficialSyncIntervalMinutes, s.OfficialSyncIntervalMinutes)
		require.Equal(t, DefaultChannelSyncIntervalMinutes, s.ChannelSyncIntervalMinutes)
	}
	// Every other channel (including Bailian) keeps the manual boundary.
	for _, channelType := range []int{constant.ChannelTypeAli, 1, 0} {
		s := DefaultScheduleForChannelType(channelType)
		require.Equal(t, ChannelModelListModeManual, s.ModelListMode)
		require.Equal(t, DefaultOfficialSyncIntervalMinutes, s.OfficialSyncIntervalMinutes)
		require.Equal(t, DefaultChannelSyncIntervalMinutes, s.ChannelSyncIntervalMinutes)
	}
	// The approved cadence defaults are 10 minutes.
	require.Equal(t, 10, DefaultOfficialSyncIntervalMinutes)
	require.Equal(t, 10, DefaultChannelSyncIntervalMinutes)
	// The parameterless fallback stays fail-closed to manual.
	require.Equal(t, ChannelModelListModeManual, DefaultChannelPricingSchedule().ModelListMode)
	require.Equal(t, "manual", DefaultModelListModeForChannelType(9999))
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

// A cross-process writer's channel entry must survive a schedule save made by
// a process whose in-memory OptionMap predates that write. Merging into the
// stale cache used to drop every channel this process had not loaded, which is
// how channel 2002 lost its automatic update entry.
func TestSetChannelPricingScheduleMergesPersistedChannelsNotStaleCache(t *testing.T) {
	previous := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previous })
	previousDB := model.DB
	t.Cleanup(func() { model.DB = previousDB })

	setupBatchPricingDB(t)
	require.NoError(t, model.UpdateOption(ChannelPricingScheduleKey,
		`{"channels":{"2002":{"enabled":true,"model_list_mode":"upstream","official_sync_interval_minutes":10}}}`))
	// Simulate a process that never loaded the persisted entry.
	common.OptionMap = map[string]string{}

	require.NoError(t, SetChannelPricingSchedule(1, ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeMultiply, Value: 0.6,
		ModelListMode: ChannelModelListModeUpstream,
	}))

	persisted, ok := GetChannelPricingSchedule(2002)
	require.True(t, ok, "the other process's channel entry must not be dropped")
	require.True(t, persisted.Enabled)
	require.Equal(t, ChannelModelListModeUpstream, persisted.ModelListMode)
	require.Equal(t, 10, persisted.OfficialSyncIntervalMinutes)

	saved, ok := GetChannelPricingSchedule(1)
	require.True(t, ok)
	require.Equal(t, 0.6, saved.Value)
}

func TestChannelModelListModeFailsClosedToManual(t *testing.T) {
	previous := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previous })

	require.Equal(t, ChannelModelListModeManual, normalizeChannelModelListMode(""))
	require.Equal(t, ChannelModelListModeManual, normalizeChannelModelListMode("bogus"))
	require.Equal(t, ChannelModelListModeUpstream, normalizeChannelModelListMode("UPSTREAM"))
	require.Equal(t, ChannelModelListModeManual, DefaultChannelPricingSchedule().ModelListMode)

	// No stored schedule, disabled updates and an unknown value all keep the
	// operator's manual selection as the absolute boundary.
	common.OptionMap = map[string]string{}
	require.False(t, ChannelAutoModelListSyncEnabled(1270))
	require.False(t, ChannelAutoModelListSyncEnabled(0))

	write := func(schedule ChannelPricingSchedule) {
		setting := ChannelPricingScheduleSetting{
			Channels: map[string]ChannelPricingSchedule{"1270": schedule},
		}
		raw, err := common.Marshal(setting)
		require.NoError(t, err)
		common.OptionMap = map[string]string{ChannelPricingScheduleKey: string(raw)}
	}

	write(ChannelPricingSchedule{Enabled: true, ApplyOnSync: true, ModelListMode: ChannelModelListModeManual})
	require.False(t, ChannelAutoModelListSyncEnabled(1270))

	write(ChannelPricingSchedule{Enabled: false, ApplyOnSync: true, ModelListMode: ChannelModelListModeUpstream})
	require.False(t, ChannelAutoModelListSyncEnabled(1270))

	write(ChannelPricingSchedule{Enabled: true, ApplyOnSync: true, ModelListMode: "bogus"})
	require.False(t, ChannelAutoModelListSyncEnabled(1270))

	write(ChannelPricingSchedule{Enabled: true, ApplyOnSync: true, ModelListMode: ChannelModelListModeUpstream})
	require.True(t, ChannelAutoModelListSyncEnabled(1270))
}

func TestSetChannelPricingScheduleValidatesModelListMode(t *testing.T) {
	previous := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previous })
	previousDB := model.DB
	t.Cleanup(func() { model.DB = previousDB })

	setupBatchPricingDB(t)
	common.OptionMap = map[string]string{}

	require.Error(t, SetChannelPricingSchedule(1, ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeMultiply, Value: 0.6,
		ModelListMode: "bogus",
	}))
	require.NoError(t, SetChannelPricingSchedule(1, ChannelPricingSchedule{
		Enabled: true, ApplyOnSync: true,
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeMultiply, Value: 0.6,
		ModelListMode: ChannelModelListModeUpstream,
	}))
	schedule, ok := GetChannelPricingSchedule(1)
	require.True(t, ok)
	require.Equal(t, ChannelModelListModeUpstream, schedule.ModelListMode)
	require.True(t, ChannelAutoModelListSyncEnabled(1))
}

func TestAutomaticChannelSyncAllowedHonorsDisabledSchedule(t *testing.T) {
	disabled := ChannelPricingSchedule{Enabled: false, ApplyOnSync: true}
	enabled := ChannelPricingSchedule{Enabled: true, ApplyOnSync: true}

	// Every timed sync (generic, Uter-API, Uter Route, Bailian) must stop when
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
