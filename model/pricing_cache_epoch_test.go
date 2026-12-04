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
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupPricingCacheEpochDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&PricingCacheEpochRow{}))
	previous := DB
	DB = db
	t.Cleanup(func() {
		DB = previous
		sharedEpochValue.Store(0)
		sharedEpochReadAt.Store(0)
	})
}

// TestPricingCacheEpochPersistsAcrossInstances 覆盖多实例共享：一个实例失效
// 后，另一个实例（用本地 shared 缓存为空模拟）能从 DB 读到同一个版本号。
func TestPricingCacheEpochPersistsAcrossInstances(t *testing.T) {
	setupPricingCacheEpochDB(t)

	var before PricingCacheEpochRow
	err := DB.Where("key = ?", pricingCacheEpochKey).First(&before).Error
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)

	InvalidatePricingCache()

	var persisted PricingCacheEpochRow
	require.NoError(t, DB.Where("key = ?", pricingCacheEpochKey).First(&persisted).Error)
	assert.Positive(t, persisted.Value)

	// 模拟另一实例首次读：清掉本地共享缓存后必须回源 DB。
	// 这里断言共享读取链路本身，而不是 PricingCacheEpoch() 的 max 结果——
	// 全量运行时本进程 local epoch 已被其它失效测试累积，天然大于新 DB 的基线。
	sharedEpochValue.Store(0)
	sharedEpochReadAt.Store(0)
	SyncSharedPricingCacheEpoch()
	assert.Equal(t, persisted.Value, sharedEpochValue.Load())

	// 再次失效后共享版本必须递增，不能停在旧值。
	InvalidatePricingCache()
	var after PricingCacheEpochRow
	require.NoError(t, DB.Where("key = ?", pricingCacheEpochKey).First(&after).Error)
	assert.Greater(t, after.Value, persisted.Value)

	sharedEpochValue.Store(0)
	sharedEpochReadAt.Store(0)
	SyncSharedPricingCacheEpoch()
	assert.Equal(t, after.Value, sharedEpochValue.Load())
}

// TestPricingCacheEpochFallsBackWithoutDB 保证无 DB 环境（单测、启动早期）
// 仍能拿到进程内版本，不会因为持久化不可用而返回 0 让派生缓存永不失效。
func TestPricingCacheEpochFallsBackWithoutDB(t *testing.T) {
	previous := DB
	DB = nil
	t.Cleanup(func() { DB = previous })

	local := pricingCacheEpoch.Load()
	assert.Equal(t, local, PricingCacheEpoch())
}

// TestPricingCacheTTLIsSingleSource 锁定 20s/30s 口径统一：派生定价缓存
// 与渠道价格存在缓存必须共用同一个 TTL 常量，避免同一价格在不同展示路径
// 上新鲜度不一致。
func TestPricingCacheTTLIsSingleSource(t *testing.T) {
	assert.Equal(t, 20*time.Second, PricingCacheTTL)
	assert.Equal(t, PricingCacheTTL, channelPricingCacheTTL)
	assert.Less(t, PricingCacheTTL, time.Minute)
}
