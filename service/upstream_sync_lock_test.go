package service

import (
	"context"
	"errors"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/glebarez/sqlite"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"gorm.io/gorm"
)

func TestAcquireUpstreamSyncLockRejectsSecondInstanceAndReleases(t *testing.T) {
	// Drain cache-sync goroutines left by earlier service tests before changing
	// the process-wide Redis configuration they may still be reading.
	model.WaitCacheSyncForTest()
	server := miniredis.RunT(t)
	previousEnabled, previousRDB := common.RedisEnabled, common.RDB
	common.RedisEnabled = true
	common.RDB = redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() {
		// Do not restore shared Redis globals while asynchronous cache syncs
		// from this test (or a future extension of it) are still in flight.
		model.WaitCacheSyncForTest()
		common.RedisEnabled = previousEnabled
		common.RDB = previousRDB
	})

	ctx := context.Background()
	release, ok, err := acquireUpstreamSyncLock(ctx, "test-provider")
	require.NoError(t, err)
	require.True(t, ok)

	secondRelease, secondOK, secondErr := acquireUpstreamSyncLock(ctx, "test-provider")
	require.NoError(t, secondErr)
	require.False(t, secondOK, "another instance must not re-enter the same sync")
	require.Nil(t, secondRelease)

	release()
	release, ok, err = acquireUpstreamSyncLock(ctx, "test-provider")
	require.NoError(t, err)
	require.True(t, ok, "released lock must be reusable")
	release()
}

func TestUpstreamSyncLockFailsClosedWhenAllBackendsMissing(t *testing.T) {
	model.WaitCacheSyncForTest()
	previousEnabled, previousRDB := common.RedisEnabled, common.RDB
	common.RedisEnabled = false
	common.RDB = nil
	previousDB := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	model.DB = db
	t.Cleanup(func() {
		model.WaitCacheSyncForTest()
		common.RedisEnabled = previousEnabled
		common.RDB = previousRDB
		model.DB = previousDB
	})

	release, acquired, err := acquireUpstreamSyncLock(context.Background(), "missing-backend")
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrUpstreamSyncLockUnavailable))
	require.False(t, acquired)
	require.Nil(t, release)
}
