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
		Type: 65, Name: name, Key: "sk-audit", Status: 0,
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
