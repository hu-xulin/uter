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
	"sync/atomic"
	"time"

	"gorm.io/gorm"
)

// PricingCacheEpochRow 是跨实例共享的定价版本号（单行）。
//
// 进程内 atomic 只能通知本实例；多实例部署时，实例 A 发布/改价后实例 B 仍会
// 在 TTL 内用旧官方参考价算折扣。把版本号落到数据库后，所有实例都能在
// 1 秒内观察到变化。八维失效快照仍保留本进程内的精细判定，epoch 作为跨实例
// 兜底，两者任一变化都会让派生缓存重建。
type PricingCacheEpochRow struct {
	ID        uint64 `gorm:"primaryKey"`
	Key       string `gorm:"size:32;uniqueIndex"`
	Value     uint64
	UpdatedAt int64
}

func (PricingCacheEpochRow) TableName() string { return "pricing_cache_epochs" }

const (
	pricingCacheEpochKey = "pricing"
	// sharedEpochReadInterval 限制每实例读取持久版本的频率；失效写入仍立即
	// 递增本地 atomic，所以本实例不会因这个读取间隔而延迟失效。
	sharedEpochReadInterval = time.Second
	// PricingCacheTTL 是全站派生定价缓存统一 TTL。此前 controller 用 20s、
	// channel_model_pricing 用 30s，同一份价格在不同展示路径上新鲜度不一致。
	PricingCacheTTL = 20 * time.Second
)

var (
	sharedEpochValue  atomic.Uint64
	sharedEpochReadAt atomic.Int64
)

// BumpPersistedPricingCacheEpoch 在 DB 中原子递增共享版本。
// 写入失败只影响跨实例通知，本地 atomic 仍已递增，本实例行为不变。
func BumpPersistedPricingCacheEpoch() {
	if DB == nil {
		return
	}
	err := DB.Model(&PricingCacheEpochRow{}).
		Where("key = ?", pricingCacheEpochKey).
		UpdateColumn("value", gorm.Expr("value + 1")).Error
	if err != nil {
		return
	}
	// 首行不存在时插入基线；竞态下唯一键冲突可忽略，另一个实例已写入。
	if err := DB.Where("key = ?", pricingCacheEpochKey).
		FirstOrCreate(&PricingCacheEpochRow{Key: pricingCacheEpochKey, Value: 1}).Error; err != nil {
		return
	}
}

// SyncSharedPricingCacheEpoch 从 DB 刷新本实例看到的共享版本。
func SyncSharedPricingCacheEpoch() {
	if DB == nil {
		return
	}
	now := time.Now().UnixNano()
	last := sharedEpochReadAt.Load()
	if now-last < int64(sharedEpochReadInterval) && last > 0 {
		return
	}
	if !sharedEpochReadAt.CompareAndSwap(last, now) {
		return
	}
	var row PricingCacheEpochRow
	if err := DB.Where("key = ?", pricingCacheEpochKey).First(&row).Error; err != nil {
		return
	}
	sharedEpochValue.Store(row.Value)
}
