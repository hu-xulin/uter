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
*/
package service

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func gormOpenIdentityTestDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&model.SystemTaskLock{}); err != nil {
		return nil, err
	}
	return db, nil
}

// P0-2a: a missing or unavailable lock backend must never silently degrade to
// an unlocked sync. Two instances in that state would both write prices and
// the stale one could overwrite the current one.
func TestRound2ChannelPricingLockFailsClosedWithoutDB(t *testing.T) {
	model.WaitCacheSyncForTest()
	previous := model.DB
	model.DB = nil
	t.Cleanup(func() { model.DB = previous })

	release, acquired, err := acquireChannelPricingSyncLock(42)
	require.ErrorIs(t, err, ErrChannelPricingLockUnavailable)
	require.False(t, acquired, "fail-open must not report a lock as acquired")
	require.Nil(t, release, "fail-open must not return a usable release function")
}

// P0-2b: with no cross-instance backend at all (Redis down AND no DB lock
// table), provider syncs must fail closed rather than run unlocked.
func TestRound2UpstreamSyncLockFailsClosedWithoutAnyBackend(t *testing.T) {
	model.WaitCacheSyncForTest()
	prevEnabled, prevRDB := common.RedisEnabled, common.RDB
	prevDB := model.DB
	common.RedisEnabled = false
	common.RDB = nil
	model.DB = nil
	t.Cleanup(func() {
		model.WaitCacheSyncForTest()
		common.RedisEnabled = prevEnabled
		common.RDB = prevRDB
		model.DB = prevDB
	})

	release, acquired, err := acquireUpstreamSyncLock(context.Background(), "round2-failclosed")
	require.ErrorIs(t, err, ErrUpstreamSyncLockUnavailable)
	require.False(t, acquired, "no backend must not report a lock as acquired")
	require.Nil(t, release)
}

// P0-2c: Redis down but a durable DB lock table present must fall back to the
// DB lock (still cross-instance), not fail and not run unlocked.
func TestRound2UpstreamSyncLockFallsBackToDB(t *testing.T) {
	model.WaitCacheSyncForTest()
	db, err := gormOpenIdentityTestDB()
	require.NoError(t, err)
	prevDB := model.DB
	model.DB = db
	prevEnabled, prevRDB := common.RedisEnabled, common.RDB
	common.RedisEnabled = false
	common.RDB = nil
	t.Cleanup(func() {
		model.WaitCacheSyncForTest()
		model.DB = prevDB
		common.RedisEnabled = prevEnabled
		common.RDB = prevRDB
	})

	ctx := context.Background()
	release, acquired, err := acquireUpstreamSyncLock(ctx, "round2-db-fallback")
	require.NoError(t, err)
	require.True(t, acquired)
	_, second, err := acquireUpstreamSyncLock(ctx, "round2-db-fallback")
	require.NoError(t, err)
	require.False(t, second, "DB fallback must still be mutually exclusive")
	release()
}
