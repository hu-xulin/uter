/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// Regression for channel 1262: the operator saved "channel discount_plus 0.1"
// in the Configure prices panel, but a stale ChannelPricingSchedule entry
// (channel/multiply/1.1) kept repricing it on every sync to 0.066 instead of
// 0.07. The panel rule must be the authority for basis/mode/value; the legacy
// entry may only keep cadence/enablement.
func TestResolveSchedulePanelRuleBeatsStaleSchedule(t *testing.T) {
	previousDB := model.DB
	previousOptions := common.OptionMap
	t.Cleanup(func() {
		model.DB = previousDB
		common.OptionMap = previousOptions
	})

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}))
	model.DB = db

	// Legacy schedule: the stale multiply/1.1 rule, with a distinct cadence.
	setting := ChannelPricingScheduleSetting{Channels: map[string]ChannelPricingSchedule{
		"1262": {
			Enabled: true, ApplyOnSync: true,
			Basis: BatchPricingBasisChannel, Mode: BatchPricingModeMultiply, Value: 1.1,
			OfficialSyncIntervalMinutes: 10, ChannelSyncIntervalMinutes: 10,
			ReviewMode: "auto",
		},
	}}
	raw, err := common.Marshal(setting)
	require.NoError(t, err)
	common.OptionMap = map[string]string{ChannelPricingScheduleKey: string(raw)}

	// Panel rule saved by SaveChannelBatchPricingConfig.
	require.NoError(t, db.Create(&model.Channel{
		Id:            1262,
		OtherSettings: `{"batch_pricing_config":{"basis":"channel","mode":"discount_plus","value":"0.1","scope":"all","overwrite_manual":false}}`,
	}).Error)

	resolved, explicit := ResolveChannelPricingSchedule(1262)
	require.True(t, explicit)
	require.Equal(t, BatchPricingBasisChannel, resolved.Basis)
	require.Equal(t, BatchPricingModeDiscountPlus, resolved.Mode)
	require.InDelta(t, 0.1, resolved.Value, 1e-9)
	// Cadence/enablement still come from the legacy schedule.
	require.Equal(t, 10, resolved.OfficialSyncIntervalMinutes)
	require.True(t, resolved.ApplyOnSync)
}

// A channel with no panel rule keeps cadence/review behavior but no longer
// inherits a hidden sale-price rule. The panel rule is the only price authority.
func TestResolveScheduleWithoutPanelRuleHasNoPriceRule(t *testing.T) {
	previousDB := model.DB
	previousOptions := common.OptionMap
	t.Cleanup(func() {
		model.DB = previousDB
		common.OptionMap = previousOptions
	})

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}))
	model.DB = db

	setting := ChannelPricingScheduleSetting{Channels: map[string]ChannelPricingSchedule{
		"1270": {
			Enabled: true, ApplyOnSync: true,
			Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeMultiply, Value: 0.3,
		},
	}}
	raw, err := common.Marshal(setting)
	require.NoError(t, err)
	common.OptionMap = map[string]string{ChannelPricingScheduleKey: string(raw)}

	resolved, explicit := ResolveChannelPricingSchedule(1270)
	require.True(t, explicit)
	require.Equal(t, BatchPricingModeNone, resolved.Mode)
	require.Empty(t, resolved.Basis)
	require.Zero(t, resolved.Value)
	require.False(t, resolved.ApplyOnSync)
}
