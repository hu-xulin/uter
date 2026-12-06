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
	"sync/atomic"
	"time"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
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
	pricingCacheEpochKey         = "pricing"
	officialPricingCacheEpochKey = "official_pricing"
	// sharedEpochReadInterval 限制每实例读取持久版本的频率；失效写入仍立即
	// 递增本地 atomic，所以本实例不会因这个读取间隔而延迟失效。
	sharedEpochReadInterval = time.Second
	// PricingCacheTTL 是全站派生定价缓存统一 TTL。此前 controller 用 20s、
	// channel_model_pricing 用 30s，同一份价格在不同展示路径上新鲜度不一致。
	PricingCacheTTL = 20 * time.Second
)

var (
	sharedEpochValue          atomic.Uint64
	sharedEpochReadAt         atomic.Int64
	officialSharedEpochValue  atomic.Uint64
	officialSharedEpochReadAt atomic.Int64
)

// bumpPersistedCacheEpochWithError 在 DB 中原子递增指定共享版本并返回错误。
// 单维失效也必须调用它，否则其它实例在单维变化后不会重新计算派生缓存。
// 调用方必须感知错误：写失败意味着跨实例通知未发出，不能报告完整成功。
func bumpPersistedCacheEpochWithError(key string) error {
	if DB == nil {
		return errors.New("database is not initialized")
	}
	result := DB.Model(&PricingCacheEpochRow{}).
		Where("key = ?", key).
		UpdateColumn("value", gorm.Expr("value + 1"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		// 首行不存在：用显式 Create 判断是否是本实例创建。并发下另一实例
		// 可能已先插入，唯一键冲突时 Create 失败，必须回源做真正的原子递增；
		// 若失败来自表不可用等其它原因，回源同样会失败并如实返回，
		// 绝不把冲突或错误误报成版本已成功递增。
		row := PricingCacheEpochRow{Key: key, Value: 1}
		if createErr := DB.Create(&row).Error; createErr == nil {
			return nil // 本实例创建基线行，Value=1 即一次有效递增
		}
		retry := DB.Model(&PricingCacheEpochRow{}).
			Where("key = ?", key).
			UpdateColumn("value", gorm.Expr("value + 1"))
		if retry.Error != nil {
			return retry.Error
		}
		if retry.RowsAffected == 0 {
			return errors.New("shared pricing cache epoch row is missing after concurrent insert")
		}
	}
	return nil
}

// BumpPersistedPricingCacheEpochWithError 递增全价格共享版本。
func BumpPersistedPricingCacheEpochWithError() error {
	return bumpPersistedCacheEpochWithError(pricingCacheEpochKey)
}

// BumpPersistedOfficialPricingCacheEpochWithError 只递增官方价共享版本。
// 渠道售价写入不会触碰它，因此不会把官方价展示缓存冲成不稳定快照。
func BumpPersistedOfficialPricingCacheEpochWithError() error {
	return bumpPersistedCacheEpochWithError(officialPricingCacheEpochKey)
}

// BumpPersistedPricingCacheEpoch 是兼容包装：旧调用方保持无返回值签名，
// 但持久化失败必须记录可观测日志，不再静默吞掉。
func BumpPersistedPricingCacheEpoch() {
	if err := BumpPersistedPricingCacheEpochWithError(); err != nil {
		common.SysError(common.LogText("failed to bump shared pricing cache epoch: %s", err.Error()))
	}
}

// BumpPersistedOfficialPricingCacheEpoch 是官方价版本的兼容包装。
func BumpPersistedOfficialPricingCacheEpoch() {
	if err := BumpPersistedOfficialPricingCacheEpochWithError(); err != nil {
		common.SysError(common.LogText("failed to bump shared official pricing cache epoch: %s", err.Error()))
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
		// 首次建表前没有共享行是正常状态；其余读取失败必须可观测，
		// 调用方不得据此声称跨实例一致。
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			common.SysError(common.LogText("failed to read shared pricing cache epoch: %s", err.Error()))
		}
		return
	}
	// 单调性：DB 版本只允许向前同步，本地更高时不得回退。
	for {
		current := sharedEpochValue.Load()
		if row.Value <= current || sharedEpochValue.CompareAndSwap(current, row.Value) {
			break
		}
	}
}

// SyncSharedOfficialPricingCacheEpoch 只刷新官方价共享版本。
func SyncSharedOfficialPricingCacheEpoch() {
	if DB == nil {
		return
	}
	now := time.Now().UnixNano()
	last := officialSharedEpochReadAt.Load()
	if now-last < int64(sharedEpochReadInterval) && last > 0 {
		return
	}
	if !officialSharedEpochReadAt.CompareAndSwap(last, now) {
		return
	}
	var row PricingCacheEpochRow
	if err := DB.Where("key = ?", officialPricingCacheEpochKey).First(&row).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			common.SysError(common.LogText("failed to read shared official pricing cache epoch: %s", err.Error()))
		}
		return
	}
	for {
		current := officialSharedEpochValue.Load()
		if row.Value <= current || officialSharedEpochValue.CompareAndSwap(current, row.Value) {
			break
		}
	}
}

// OfficialPricingCacheEpoch 返回本实例看到的最新官方价共享版本。
func OfficialPricingCacheEpoch() uint64 {
	SyncSharedOfficialPricingCacheEpoch()
	return officialSharedEpochValue.Load()
}
