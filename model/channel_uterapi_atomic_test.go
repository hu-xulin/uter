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
package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
)

func setupUterAPIAtomicTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Channel{}, &Ability{}, &Option{}))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })
}

func TestBatchInsertChannelsAsDisabledNeverExposesEnabledRow(t *testing.T) {
	setupUterAPIAtomicTestDB(t)

	require.NoError(t, BatchInsertChannelsAsDisabled([]Channel{{
		Name:   "uterapi-atomic",
		Type:   constant.ChannelTypeUterAPI,
		Key:    "local-test-key",
		Models: "demo-model",
	}}))

	var stored Channel
	require.NoError(t, DB.First(&stored, "name = ?", "uterapi-atomic").Error)
	assert.Equal(t, common.ChannelStatusUnknown, stored.Status, "channel must be disabled at first commit")

	var abilities []Ability
	require.NoError(t, DB.Where("channel_id = ?", stored.Id).Find(&abilities).Error)
	require.NotEmpty(t, abilities)
	for _, ability := range abilities {
		assert.False(t, ability.Enabled, "abilities must be disabled at first commit")
	}
}

func TestActivateVerifiedBailianChannelRequiresActiveScopedMode(t *testing.T) {
	setupUterAPIAtomicTestDB(t)

	require.NoError(t, BatchInsertChannelsAsDisabled([]Channel{{
		Name:   "bailian-activate-gate",
		Type:   constant.ChannelTypeAli,
		Key:    "local-test-key",
		Models: "qwen-plus",
	}}))

	var stored Channel
	require.NoError(t, DB.First(&stored, "name = ?", "bailian-activate-gate").Error)

	// A pending or empty payload must never activate a Bailian channel: the
	// activation gate is fail-closed and preserves the disabled state.
	require.Error(t, ActivateVerifiedBailianChannel(stored.Id, `{"pricing_mode":"CHANNEL_SCOPED_PENDING"}`))
	require.NoError(t, DB.First(&stored, "id = ?", stored.Id).Error)
	assert.Equal(t, common.ChannelStatusUnknown, stored.Status)

	require.NoError(t, ActivateVerifiedBailianChannel(stored.Id, `{"pricing_mode":"CHANNEL_SCOPED_ACTIVE"}`))
	require.NoError(t, DB.First(&stored, "id = ?", stored.Id).Error)
	assert.Equal(t, common.ChannelStatusEnabled, stored.Status)

	var abilities []Ability
	require.NoError(t, DB.Where("channel_id = ?", stored.Id).Find(&abilities).Error)
	require.NotEmpty(t, abilities)
	for _, ability := range abilities {
		assert.True(t, ability.Enabled)
	}
}

func TestActivateVerifiedUterAPIChannelUpdatesStatusSettingsAndAbilitiesTogether(t *testing.T) {
	setupUterAPIAtomicTestDB(t)

	require.NoError(t, BatchInsertChannelsAsDisabled([]Channel{{
		Name:   "uterapi-activate",
		Type:   constant.ChannelTypeUterAPI,
		Key:    "local-test-key",
		Models: "demo-model",
	}}))
	var stored Channel
	require.NoError(t, DB.First(&stored, "name = ?", "uterapi-activate").Error)

	require.NoError(t, ActivateVerifiedUterAPIChannel(stored.Id, `{"pricing_mode":"scoped_active"}`))

	require.NoError(t, DB.First(&stored, "id = ?", stored.Id).Error)
	assert.Equal(t, common.ChannelStatusEnabled, stored.Status)
	assert.JSONEq(t, `{"pricing_mode":"scoped_active"}`, stored.OtherSettings)

	var abilities []Ability
	require.NoError(t, DB.Where("channel_id = ?", stored.Id).Find(&abilities).Error)
	require.NotEmpty(t, abilities)
	for _, ability := range abilities {
		assert.True(t, ability.Enabled)
	}
}
