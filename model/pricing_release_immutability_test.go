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
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// immutabilityFixture 写入一条已发布版本，返回其原始快照。
func immutabilityFixture(t *testing.T, db *gorm.DB, releaseID string, channelID int) PricingRelease {
	t.Helper()
	release := stagedRelease(releaseID, channelID, 3)
	release.ModelSetHash = "msh-1"
	release.PricingDataHash = "pdh-1"
	release.SourceVersions = `{"official":"v1","cost":"c1"}`
	require.NoError(t, db.Create(&release).Error)
	require.NoError(t, db.Model(&PricingRelease{}).
		Where("release_id = ?", releaseID).
		Updates(map[string]any{"status": PricingReleaseStatusActive, "published_at": 100}).Error)
	return release
}

// TestPublishedPricingReleaseIsImmutable 对应施工单 16.2.4 示例，
// 覆盖价格、维度、汇率、证据、删除与并发修改的全部语义字段。
func TestPublishedPricingReleaseIsImmutable(t *testing.T) {
	tests := []struct {
		name   string
		column string
		value  any
	}{
		{"price data hash", "pricing_data_hash", "new-price"},
		{"billing dimension rule", "rule_versions", `{"rule":"v2"}`},
		{"exchange rate version", "fx_version", "fx-tampered"},
		{"source evidence", "source_versions", `{"src":"v2"}`},
		{"model set hash", "model_set_hash", "msh-tampered"},
		{"model identity snapshot", "model_snapshot", `{"models":["tampered"]}`},
		{"model scope", "model_scope", `["tampered"]`},
		{"channel id", "channel_id", 99},
		{"created at", "created_at", 999},
		{"diff json", "diff_json", `{"changed":999}`},
		{"verification result", "verification_result", `[]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newPricingReleaseTestDB(t)
			immutabilityFixture(t, db, "rel-immutable", 7)

			err := db.Model(&PricingRelease{}).
				Where("release_id = ?", "rel-immutable").
				Update(tt.column, tt.value).Error
			require.Error(t, err, "已发布版本的语义字段必须不可修改")
			assert.True(t, errors.Is(err, ErrPricingReleaseImmutable),
				"必须返回不可变错误，实际为 %v", err)
		})
	}
}

// TestPricingReleaseLifecycleFieldsRemainMutable 证明守卫只拦语义字段，
// 不破坏 CAS 激活与缓存失效这两条合法生命周期路径。
func TestPricingReleaseLifecycleFieldsRemainMutable(t *testing.T) {
	db := newPricingReleaseTestDB(t)
	immutabilityFixture(t, db, "rel-lifecycle", 8)

	require.NoError(t, db.Model(&PricingRelease{}).
		Where("release_id = ?", "rel-lifecycle").
		Updates(map[string]any{
			"status":       PricingReleaseStatusSuperseded,
			"cache_status": "INVALIDATED",
		}).Error)

	var after PricingRelease
	require.NoError(t, db.Where("release_id = ?", "rel-lifecycle").First(&after).Error)
	assert.Equal(t, PricingReleaseStatusSuperseded, after.Status)
	assert.Equal(t, "INVALIDATED", after.CacheStatus)
	assert.Equal(t, "pdh-1", after.PricingDataHash, "生命周期更新不得改写内容哈希")
}

// TestPricingReleaseStructUpdateIsRejected 覆盖「普通管理员 / 自动更新 Worker」
// 把读回的版本结构体直接 Save 的绕过路径。
func TestPricingReleaseStructUpdateIsRejected(t *testing.T) {
	db := newPricingReleaseTestDB(t)
	release := immutabilityFixture(t, db, "rel-struct", 9)
	release.PricingDataHash = "tampered-by-worker"

	err := db.Save(&release).Error
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrPricingReleaseImmutable))
}

// TestPublishedPricingReleaseCannotBeDeleted 覆盖删除已发布版本。
func TestPublishedPricingReleaseCannotBeDeleted(t *testing.T) {
	db := newPricingReleaseTestDB(t)
	immutabilityFixture(t, db, "rel-delete", 10)

	for _, scope := range []string{"by id", "by channel"} {
		t.Run(scope, func(t *testing.T) {
			var err error
			if scope == "by id" {
				err = db.Where("release_id = ?", "rel-delete").Delete(&PricingRelease{}).Error
			} else {
				err = db.Where("channel_id = ?", 10).Delete(&PricingRelease{}).Error
			}
			require.Error(t, err)
			assert.True(t, errors.Is(err, ErrPricingReleaseImmutable))

			var count int64
			require.NoError(t, db.Model(&PricingRelease{}).
				Where("release_id = ?", "rel-delete").Count(&count).Error)
			assert.Equal(t, int64(1), count, "回滚/删除不得抹掉历史版本")
		})
	}
}

// TestConcurrentPublishedVersionMutationRejected 覆盖并发修改已发布版本：
// N 个 goroutine 同时改语义字段，必须全部被拒绝且原始值不变。
func TestConcurrentPublishedVersionMutationRejected(t *testing.T) {
	db := newPricingReleaseTestDB(t)
	// SQLite :memory: 每个新连接都是空库。并发 goroutine 会从连接池取到不同
	// 连接而报 "no such table"，这属于测试夹具缺陷而非产品行为；强制单连接
	// 才能在同一份 schema 上真实并发调用守卫。
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	immutabilityFixture(t, db, "rel-concurrent", 11)

	const workers = 8
	var wg sync.WaitGroup
	results := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx] = db.Model(&PricingRelease{}).
				Where("release_id = ?", "rel-concurrent").
				Update("pricing_data_hash", "tampered").Error
		}(i)
	}
	wg.Wait()
	for i, err := range results {
		require.Error(t, err, "并发修改 #%d 必须被拒绝", i)
		assert.True(t, errors.Is(err, ErrPricingReleaseImmutable))
	}

	var after PricingRelease
	require.NoError(t, db.Where("release_id = ?", "rel-concurrent").First(&after).Error)
	assert.Equal(t, "pdh-1", after.PricingDataHash)
}

// TestRollbackCreatesNewVersionInsteadOfMutating 覆盖 16.7：回滚创建新版本，
// 原版本保留、内容哈希不变。
func TestRollbackCreatesNewVersionInsteadOfMutating(t *testing.T) {
	db := newPricingReleaseTestDB(t)
	original := immutabilityFixture(t, db, "rel-v1", 12)
	require.NoError(t, db.Create(&[]PricingRelease{
		stagedRelease("rel-v2", 12, 4),
	}).Error)
	require.NoError(t, ActivatePricingRelease(db, "rel-v2", 12, 3))

	rollback, err := RollbackPricingRelease(db, 12, "rel-v1", 4)
	require.NoError(t, err)
	assert.NotNil(t, rollback)
	assert.Equal(t, "rel-v1", rollback.RolledBackFrom)

	var originalAfter PricingRelease
	require.NoError(t, db.Where("release_id = ?", original.ReleaseID).First(&originalAfter).Error)
	assert.Equal(t, original.PricingDataHash, originalAfter.PricingDataHash)
	assert.Equal(t, PricingReleaseStatusSuperseded, originalAfter.Status)

	var v2After PricingRelease
	require.NoError(t, db.Where("release_id = ?", "rel-v2").First(&v2After).Error)
	assert.NotEqual(t, PricingReleaseStatusActive, v2After.Status,
		"被回滚版本必须退出 ACTIVE 并保留在账本中（既有实现标记为 SUPERSEDED）")

	active, err := CurrentActivePricingReleaseFromDB(db, 12)
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Equal(t, rollback.ReleaseID, active.ReleaseID, "回滚后 ACTIVE 必须切换到新建的回滚版本")
}
