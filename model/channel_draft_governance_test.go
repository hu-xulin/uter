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
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/relaykit/dto"
)

func round2DraftGovDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&Channel{}, &Ability{}, &ChannelModelPricing{}, &ChannelPricingReview{},
		&Task{}, &ChannelPricingHistory{}, &Option{},
	))
	previous := DB
	DB = db
	t.Cleanup(func() {
		DB = previous
		if sqlDB, e := db.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func round2OldDraft(t *testing.T, db *gorm.DB, name string) Channel {
	t.Helper()
	ch := Channel{
		Type: 1002, Name: name, Key: "sk-audit", Status: 0,
		CreatedTime:   time.Now().Add(-72 * time.Hour).Unix(),
		OtherSettings: `{"draft":true}`,
	}
	require.NoError(t, db.Create(&ch).Error)
	// GORM applies the schema default status=1 on insert; a real draft is
	// forced back to disabled inside InsertDraftChannel.
	require.NoError(t, db.Model(&Channel{}).Where("id = ?", ch.Id).Update("status", 0).Error)
	return ch
}

func round2DraftStillExists(t *testing.T, db *gorm.DB, id int) bool {
	t.Helper()
	var count int64
	require.NoError(t, db.Model(&Channel{}).Where("id = ?", id).Count(&count).Error)
	return count > 0
}

// R2-06a: an expired draft with an operator price is not abandoned work.
// Cleanup must leave it alone so the manual decision is not silently lost.
func TestRound2DraftCleanupProtectsManualPricing(t *testing.T) {
	db := round2DraftGovDB(t)
	ch := round2OldDraft(t, db, "manual price draft")
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: ch.Id, ModelName: "m-a", PricingStatus: ChannelPricingStatusConfigured,
		InternalPricing: `{"mode":"per_call","per_call_usd":1,"source":"manual"}`,
		PricingOwner:    ChannelPricingOwnerOperator, PricingVersion: "v1",
	}).Error)

	_, err := DeleteExpiredDraftChannels(time.Now())

	require.NoError(t, err)
	assert.True(t, round2DraftStillExists(t, db, ch.Id),
		"a draft carrying an operator price must not be cleaned up")
}

// R2-06b: a pending price review is an unfinished human decision.
func TestRound2DraftCleanupProtectsPendingReview(t *testing.T) {
	db := round2DraftGovDB(t)
	ch := round2OldDraft(t, db, "pending review draft")
	require.NoError(t, db.Create(&ChannelPricingReview{
		ChannelID: ch.Id, ModelName: "m-a", Field: "model_ratio",
		Status: ChannelPricingReviewStatusPending, CreatedAt: time.Now().Unix(),
	}).Error)

	_, err := DeleteExpiredDraftChannels(time.Now())

	require.NoError(t, err)
	assert.True(t, round2DraftStillExists(t, db, ch.Id),
		"a draft with a pending review must not be cleaned up")
}

// R2-06c: deleting a channel that owns an in-flight task would strand the task.
func TestRound2DraftCleanupProtectsActiveTask(t *testing.T) {
	db := round2DraftGovDB(t)
	ch := round2OldDraft(t, db, "active task draft")
	require.NoError(t, db.Create(&Task{
		TaskID: "task-round2-1", ChannelId: ch.Id, Status: TaskStatusInProgress,
	}).Error)

	_, err := DeleteExpiredDraftChannels(time.Now())

	require.NoError(t, err)
	assert.True(t, round2DraftStillExists(t, db, ch.Id),
		"a draft with an active task must not be cleaned up")
}

// R2-06d: an abandoned draft with no protected asset is still reclaimable.
func TestRound2DraftCleanupRemovesAbandonedDraft(t *testing.T) {
	db := round2DraftGovDB(t)
	ch := round2OldDraft(t, db, "abandoned draft")

	deleted, err := DeleteExpiredDraftChannels(time.Now())

	require.NoError(t, err)
	assert.Positive(t, deleted)
	assert.False(t, round2DraftStillExists(t, db, ch.Id))
}

// An activation payload is built from a channel snapshot taken before the
// operator's last save, so it may only overwrite the settings it owns. Writing
// the whole payload used to resurrect the draft marker a concurrent publish had
// just cleared, and to erase the saved batch-pricing rule.
func TestMergeActivationSettingsAppliesOnlyOwnedKeys(t *testing.T) {
	merged := mergeActivationSettings(
		`{"draft":false,"pricing_mode":"CHANNEL_SCOPED_PENDING","batch_pricing_config":{"value":"0.8"}}`,
		`{"draft":true,"pricing_mode":"CHANNEL_SCOPED_ACTIVE","bailian_verification":{"generation":7,"status":"active"}}`,
	)
	var settings map[string]any
	require.NoError(t, common.Unmarshal([]byte(merged), &settings))
	assert.Equal(t, dto.ChannelPricingModeScopedActive, settings["pricing_mode"])
	assert.Equal(t, false, settings["draft"], "activation must not resurrect the draft marker")
	assert.Equal(t, map[string]any{"value": "0.8"}, settings["batch_pricing_config"])
	require.NotNil(t, settings["bailian_verification"])
}

// Unparseable stored settings must not lose the activation payload.
func TestMergeActivationSettingsFallsBackToIncoming(t *testing.T) {
	incoming := `{"pricing_mode":"CHANNEL_SCOPED_ACTIVE"}`
	assert.Equal(t, incoming, mergeActivationSettings(`{`, incoming))
}

// The draft marker may only be preserved while the channel is still pending.
// Once it is enabled, re-applying a stale marker would make the live channel
// unde-draftable and reusable as a create-wizard draft carrier.
func TestPreserveDraftSettingIgnoresEnabledOrigin(t *testing.T) {
	pending := &Channel{Status: common.ChannelStatusUnknown, OtherSettings: `{"draft":true}`}
	target := &Channel{OtherSettings: `{"pricing_mode":"CHANNEL_SCOPED_PENDING"}`}
	target.PreserveDraftSetting(pending, true)
	assert.Contains(t, target.OtherSettings, `"draft":true`)

	published := &Channel{Status: common.ChannelStatusEnabled, OtherSettings: `{"draft":true}`}
	live := &Channel{OtherSettings: `{"pricing_mode":"CHANNEL_SCOPED_ACTIVE"}`}
	live.PreserveDraftSetting(published, true)
	assert.NotContains(t, live.OtherSettings, `"draft":true`,
		"an enabled channel must not be turned back into a draft")
}

func TestPreserveDraftSettingClearsStalePublishedSnapshot(t *testing.T) {
	published := &Channel{Status: common.ChannelStatusEnabled, OtherSettings: `{"pricing_mode":"CHANNEL_SCOPED_ACTIVE"}`}
	staleEditor := &Channel{OtherSettings: `{"draft":true,"pricing_mode":"CHANNEL_SCOPED_PENDING"}`}

	staleEditor.PreserveDraftSetting(published, true)

	settings := staleEditor.GetOtherSettings()
	assert.False(t, settings.Draft, "a pre-publish editor snapshot must not resurrect the draft marker")
	assert.Equal(t, dto.ChannelPricingModeScopedPending, settings.PricingMode,
		"this guard owns only the draft marker; pricing-mode preservation stays in its own gate")
}

// Every settings writer parses the whole struct and re-marshals it, so a key
// the struct does not model disappears from the row on an unrelated edit.
// The batch-pricing rule is the only automatic sale-price authority and must
// survive such a round-trip.
func TestOtherSettingsRoundTripKeepsBatchPricingRule(t *testing.T) {
	channel := Channel{OtherSettings: `{"pricing_mode":"CHANNEL_SCOPED_PENDING","batch_pricing_config":{"basis":"official","mode":"multiply","value":"0.8"}}`}
	settings := channel.GetOtherSettings()
	settings.PricingMode = dto.ChannelPricingModeScopedActive
	channel.SetOtherSettings(settings)

	var raw map[string]any
	require.NoError(t, common.Unmarshal([]byte(channel.OtherSettings), &raw))
	assert.Equal(t, dto.ChannelPricingModeScopedActive, raw["pricing_mode"])
	assert.Equal(t, map[string]any{
		"basis": "official", "mode": "multiply", "value": "0.8",
	}, raw["batch_pricing_config"])
}
