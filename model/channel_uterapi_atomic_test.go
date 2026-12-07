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
	"github.com/uter-ai/uter/relaykit/dto"
)

func setupUterAPIAtomicTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Channel{}, &Ability{}, &Option{}, &ChannelModelPricing{}, &SystemTask{}))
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

func setupBailianActivationFixture(t *testing.T) (Channel, ChannelActivationGuard, string) {
	t.Helper()
	setupUterAPIAtomicTestDB(t)

	require.NoError(t, BatchInsertChannelsAsDisabled([]Channel{{
		Name:   "bailian-activate-gate",
		Type:   constant.ChannelTypeUterBailian,
		Key:    "local-test-key",
		Models: "qwen-plus",
	}}))
	var stored Channel
	require.NoError(t, DB.First(&stored, "name = ?", "bailian-activate-gate").Error)

	inputPrice, outputPrice := 1.0, 2.0
	internal, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(&inputPrice),
		OutputUSDPerMillion: MoneyFromFloatPtr(&outputPrice),
		Source:              "test",
	})
	require.NoError(t, err)
	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId:       stored.Id,
		Provider:        "alibaba-bailian",
		ModelName:       "qwen-plus",
		PricingStatus:   ChannelPricingStatusConfigured,
		InternalPricing: string(internal),
	}).Error)

	fingerprint := ChannelConfigFingerprint(&stored)
	settings := stored.GetOtherSettings()
	settings.PricingMode = dto.ChannelPricingModeScopedPending
	settings.BailianVerification = &dto.ChannelVerificationState{
		Generation:  1,
		Fingerprint: fingerprint,
		Status:      dto.ChannelVerificationPending,
	}
	stored.SetOtherSettings(settings)
	require.NoError(t, DB.Save(&stored).Error)

	snapshotID, err := ChannelBailianPriceSnapshotID(stored.Id, stored.GetModels())
	require.NoError(t, err)
	guard := ChannelActivationGuard{Generation: 1, Fingerprint: fingerprint, SnapshotID: snapshotID}

	active := stored.GetOtherSettings()
	active.PricingMode = dto.ChannelPricingModeScopedActive
	active.BailianVerification = &dto.ChannelVerificationState{
		Generation: guard.Generation, Fingerprint: guard.Fingerprint,
		SnapshotID: guard.SnapshotID, Status: dto.ChannelVerificationActive,
	}
	raw, err := common.Marshal(active)
	require.NoError(t, err)
	return stored, guard, string(raw)
}

func TestActivateVerifiedBailianChannelRequiresActiveScopedMode(t *testing.T) {
	stored, guard, activeSettings := setupBailianActivationFixture(t)

	// A pending payload must never activate a Bailian channel.
	require.Error(t, ActivateVerifiedBailianChannel(stored.Id, `{"pricing_mode":"CHANNEL_SCOPED_PENDING"}`, guard))
	require.NoError(t, DB.First(&stored, "id = ?", stored.Id).Error)
	assert.Equal(t, common.ChannelStatusUnknown, stored.Status)

	require.NoError(t, ActivateVerifiedBailianChannel(stored.Id, activeSettings, guard))
	require.NoError(t, DB.First(&stored, "id = ?", stored.Id).Error)
	assert.Equal(t, common.ChannelStatusEnabled, stored.Status)

	var abilities []Ability
	require.NoError(t, DB.Where("channel_id = ?", stored.Id).Find(&abilities).Error)
	require.NotEmpty(t, abilities)
	for _, ability := range abilities {
		assert.True(t, ability.Enabled)
	}
}

func TestActivateVerifiedBailianChannelRejectsStaleGuard(t *testing.T) {
	stored, guard, activeSettings := setupBailianActivationFixture(t)

	cases := []struct {
		name  string
		guard ChannelActivationGuard
	}{
		{"old generation", ChannelActivationGuard{Generation: guard.Generation - 1, Fingerprint: guard.Fingerprint, SnapshotID: guard.SnapshotID}},
		{"changed fingerprint", ChannelActivationGuard{Generation: guard.Generation, Fingerprint: "stale", SnapshotID: guard.SnapshotID}},
		{"changed price snapshot", ChannelActivationGuard{Generation: guard.Generation, Fingerprint: guard.Fingerprint, SnapshotID: "stale"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Error(t, ActivateVerifiedBailianChannel(stored.Id, activeSettings, tc.guard))
			var current Channel
			require.NoError(t, DB.First(&current, "id = ?", stored.Id).Error)
			assert.Equal(t, common.ChannelStatusUnknown, current.Status, "stale task must not activate")
		})
	}
}

func TestActivateVerifiedBailianChannelRejectsPriceChangeBeforeActivation(t *testing.T) {
	stored, guard, activeSettings := setupBailianActivationFixture(t)

	require.NoError(t, DB.Model(&ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", stored.Id, "qwen-plus").
		Update("internal_pricing", `{"mode":"changed"}`).Error)

	require.Error(t, ActivateVerifiedBailianChannel(stored.Id, activeSettings, guard))
	var current Channel
	require.NoError(t, DB.First(&current, "id = ?", stored.Id).Error)
	assert.Equal(t, common.ChannelStatusUnknown, current.Status)

	var abilities []Ability
	require.NoError(t, DB.Where("channel_id = ?", stored.Id).Find(&abilities).Error)
	for _, ability := range abilities {
		assert.False(t, ability.Enabled, "a rejected activation must not partially enable abilities")
	}
}

func TestActivateVerifiedBailianChannelRejectsNonPendingChannel(t *testing.T) {
	stored, guard, activeSettings := setupBailianActivationFixture(t)
	require.NoError(t, DB.Model(&Channel{}).Where("id = ?", stored.Id).
		Update("status", common.ChannelStatusEnabled).Error)

	require.Error(t, ActivateVerifiedBailianChannel(stored.Id, activeSettings, guard))
	var current Channel
	require.NoError(t, DB.First(&current, "id = ?", stored.Id).Error)
	assert.Equal(t, common.ChannelStatusEnabled, current.Status)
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

// Bailian's verification guard must be invalidated by model mapping and
// per-key authorization changes, not only raw API key/base URL/model strings.
func TestChannelConfigFingerprintIncludesMappingAndMultiKeyAuthorization(t *testing.T) {
	baseURL := "https://ws-a.cn-beijing.maas.aliyuncs.com/compatible-mode/v1"
	mappingA := `{"alias-a":"qwen-plus"}`
	channel := &Channel{
		Key: "sk-a\nsk-b", BaseURL: &baseURL, Models: "alias-a",
		ModelMapping: &mappingA,
		ChannelInfo: ChannelInfo{
			IsMultiKey: true, MultiKeySize: 2,
			MultiKeyStatusList: map[int]int{0: 1, 1: 1},
		},
	}
	original := ChannelConfigFingerprint(channel)
	require.NotEmpty(t, original)

	mappingB := `{"alias-a":"qwen-max"}`
	channel.ModelMapping = &mappingB
	assert.NotEqual(t, original, ChannelConfigFingerprint(channel),
		"changing a model alias target changes the quote identity")
	channel.ModelMapping = &mappingA

	channel.ChannelInfo.MultiKeyStatusList = map[int]int{0: 1, 1: 2}
	assert.NotEqual(t, original, ChannelConfigFingerprint(channel),
		"disabling one key changes the set of credentials allowed to fetch prices")
	channel.ChannelInfo.MultiKeyStatusList = map[int]int{0: 1, 1: 1}

	channel.Type = 99
	assert.NotEqual(t, original, ChannelConfigFingerprint(channel),
		"changing provider type changes the catalog identity")
	channel.Type = 0

	channel.Group = "premium"
	assert.NotEqual(t, original, ChannelConfigFingerprint(channel),
		"changing the channel group changes the price identity")
	channel.Group = ""

	setting := `{"workspace_id":"workspace-a"}`
	channel.Setting = &setting
	assert.NotEqual(t, original, ChannelConfigFingerprint(channel),
		"changing provider workspace settings changes the price identity")
	channel.Setting = nil

	headerOverride := `{"Authorization":"Bearer rotated"}`
	channel.HeaderOverride = &headerOverride
	assert.NotEqual(t, original, ChannelConfigFingerprint(channel),
		"changing provider authorization headers changes the price identity")
}

func TestActivateVerifiedBailianChannelPreservesOriginallyDisabledStatus(t *testing.T) {
	stored, guard, activeSettings := setupBailianActivationFixture(t)

	require.NoError(t, ActivateVerifiedBailianChannelWithStatus(
		stored.Id, activeSettings, guard, common.ChannelStatusUnknown,
	))
	var current Channel
	require.NoError(t, DB.First(&current, "id = ?", stored.Id).Error)
	assert.Equal(t, common.ChannelStatusUnknown, current.Status,
		"successful re-verification must not re-enable an operator-disabled channel")
	assert.Equal(t, dto.ChannelPricingModeScopedActive, current.GetOtherSettings().PricingMode)

	var abilities []Ability
	require.NoError(t, DB.Where("channel_id = ?", stored.Id).Find(&abilities).Error)
	require.NotEmpty(t, abilities)
	for _, ability := range abilities {
		assert.False(t, ability.Enabled)
	}
}
