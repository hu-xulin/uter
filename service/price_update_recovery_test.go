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
	"errors"
	"math/rand"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestClassifyPriceUpdateErrorMatrix(t *testing.T) {
	cases := []struct {
		name  string
		err   error
		class PriceUpdateErrorClass
	}{
		{"transient timeout", errors.New("upstream timeout"), ErrorTransient},
		{"transient rate limit", errors.New("rate limit exceeded"), ErrorTransient},
		{"permanent not found", model.ErrPriceUpdateRunNotFound, ErrorPermanent},
		{"evidence", errors.New("evidence stale"), ErrorEvidence},
		{"policy review", errors.New("needs approval"), ErrorPolicy},
		{"publish verification", ErrPublishVerificationFailed, ErrorPublish},
		{"cache", ErrCacheInvalidationPending, ErrorCache},
		{"unknown", errors.New("something odd"), ErrorUnknown},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.class, ClassifyPriceUpdateError(tt.err))
		})
	}
}

func TestShouldRetryPolicy(t *testing.T) {
	policy := DefaultRetryPolicy()
	require.True(t, ShouldRetry(ErrorTransient, 0, policy))
	require.True(t, ShouldRetry(ErrorCache, 1, policy))
	require.False(t, ShouldRetry(ErrorPermanent, 0, policy))
	require.False(t, ShouldRetry(ErrorEvidence, 0, policy))
	require.False(t, ShouldRetry(ErrorPolicy, 0, policy))
	require.False(t, ShouldRetry(ErrorTransient, policy.MaxAttempts, policy))
	require.False(t, ShouldRetry(ErrorTransient, 0, RetryPolicy{MaxAttempts: 0}))
}

func TestRetryDelayExponentialWithJitterBound(t *testing.T) {
	policy := RetryPolicy{MaxAttempts: 5, InitialDelay: "100", MaxDelay: "400", JitterRatio: "0.2"}
	rng := rand.New(rand.NewSource(42))
	d1 := RetryDelay(ErrorTransient, 1, policy, rng)
	d2 := RetryDelay(ErrorTransient, 2, policy, rng)
	require.Greater(t, d2, d1)
	require.LessOrEqual(t, RetryDelay(ErrorTransient, 10, policy, rng), 480*time.Millisecond)
}

func TestRecordPriceUpdateFailureWritesDeadLetterFields(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		require.NoError(t, model.CreatePriceUpdateRun(model.DB, model.PriceUpdateRun{
			RunID: "run-fail-1", ChannelID: 20, Status: model.RunChangeDetected,
		}))
		require.NoError(t, RecordPriceUpdateFailure("run-fail-1", model.RunChangeDetected, errors.New("upstream timeout"), 2))
		run, err := model.GetPriceUpdateRun(model.DB, "run-fail-1")
		require.NoError(t, err)
		require.Equal(t, model.RunFailed, run.Status)
		require.Equal(t, "TRANSIENT", run.ErrorCode)
		require.Equal(t, "CHANGE_DETECTED", run.FailedStage)
		require.Equal(t, 2, run.AttemptCount)
		require.Equal(t, "MANUAL_REVIEW", run.RecoveryAction)
		require.Greater(t, run.LastAttemptAt, int64(0))
	})

	withPriceUpdateRunDB(t, func() {
		require.NoError(t, model.CreatePriceUpdateRun(model.DB, model.PriceUpdateRun{
			RunID: "run-fail-2", ChannelID: 21, Status: model.RunChangeDetected,
		}))
		require.NoError(t, RecordPriceUpdateFailure("run-fail-2", model.RunChangeDetected, errors.New("needs approval"), 1))
		run, err := model.GetPriceUpdateRun(model.DB, "run-fail-2")
		require.NoError(t, err)
		require.Equal(t, model.RunBlocked, run.Status)
		require.Equal(t, "WAIT_APPROVAL", run.RecoveryAction)
	})
}

func withPriceUpdateCacheRetryOption(t *testing.T, raw string) {
	t.Helper()
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = make(map[string]string)
	}
	previous, existed := common.OptionMap[PriceUpdateCacheRetryOptionKey]
	if raw == "" {
		delete(common.OptionMap, PriceUpdateCacheRetryOptionKey)
	} else {
		common.OptionMap[PriceUpdateCacheRetryOptionKey] = raw
	}
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		if existed {
			common.OptionMap[PriceUpdateCacheRetryOptionKey] = previous
		} else {
			delete(common.OptionMap, PriceUpdateCacheRetryOptionKey)
		}
		common.OptionMapRWMutex.Unlock()
	})
}

func withPriceUpdateCacheRetryDB(t *testing.T, fn func()) {
	t.Helper()
	previousDB := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.PricingRelease{}))
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })
	fn()
}

func TestPriceUpdateCacheRetryConfigMatrix(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		interval time.Duration
		limit    int
	}{
		{"default when empty", "", time.Minute, 50},
		{"custom values", `{"interval_ms":"1500","batch_limit":"7"}`, 1500 * time.Millisecond, 7},
		{"invalid values fall back", `{"interval_ms":"nope","batch_limit":"zero"}`, time.Minute, 50},
		{"negative values fall back", `{"interval_ms":"-1","batch_limit":"-2"}`, time.Minute, 50},
		{"batch limit capped", `{"interval_ms":"2000","batch_limit":"9999"}`, 2 * time.Second, priceUpdateCacheRetryMaxLimit},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			withPriceUpdateCacheRetryOption(t, tt.raw)
			interval, limit := priceUpdateCacheRetryConfig()
			require.Equal(t, tt.interval, interval)
			require.Equal(t, tt.limit, limit)
		})
	}
}

func TestRunPriceUpdateCacheRetryOnceKeepsFailureAndRecovers(t *testing.T) {
	withPriceUpdateCacheRetryOption(t, `{"interval_ms":"1000","batch_limit":"3"}`)
	withPriceUpdateCacheRetryDB(t, func() {
		require.NoError(t, model.DB.Create(&model.PricingRelease{
			ReleaseID:   "rel-cache-retry-1",
			ChannelID:   31,
			Status:      model.PricingReleaseStatusActive,
			CacheStatus: "INVALIDATION_PENDING",
		}).Error)

		// 没有持久化 epoch 表时，跨实例失效通知必然失败；已发布版本不得回滚，
		// 状态必须保留 PENDING 供下一周期重试。
		runPriceUpdateCacheRetryOnce()
		var release model.PricingRelease
		require.NoError(t, model.DB.Where("release_id = ?", "rel-cache-retry-1").First(&release).Error)
		require.Equal(t, "INVALIDATION_PENDING", release.CacheStatus)
		require.Equal(t, model.PricingReleaseStatusActive, release.Status)

		require.NoError(t, model.DB.AutoMigrate(&model.PricingCacheEpochRow{}))
		runPriceUpdateCacheRetryOnce()
		require.NoError(t, model.DB.Where("release_id = ?", "rel-cache-retry-1").First(&release).Error)
		require.Equal(t, "INVALIDATED", release.CacheStatus)

		// 幂等：已经恢复的记录不再被扫描成待重试。
		retried, recovered, errs := RetryPendingCacheInvalidations(3)
		require.Zero(t, retried)
		require.Zero(t, recovered)
		require.Empty(t, errs)
	})
}
