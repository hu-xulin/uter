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
	"sync"
	"sync/atomic"
)

// CacheInvalidationDimension 是能影响价格结果的失效维度（方案 §11）。
// 20 秒 TTL 只是刷新策略，不是价格准确性的证明——任一维度变化都必须主动失效。
type CacheInvalidationDimension string

const (
	CacheDimOfficialSource CacheInvalidationDimension = "official_source_hash"
	CacheDimUpstreamQuote  CacheInvalidationDimension = "upstream_quote_version"
	CacheDimPurchaseCost   CacheInvalidationDimension = "purchase_cost_version"
	CacheDimPricingRule    CacheInvalidationDimension = "pricing_rule_version"
	CacheDimFX             CacheInvalidationDimension = "fx_version"
	CacheDimModelMapping   CacheInvalidationDimension = "model_mapping_version"
	CacheDimExpression     CacheInvalidationDimension = "expression_version"
	CacheDimRelease        CacheInvalidationDimension = "active_release_id"
)

var (
	cacheInvalidationMu       sync.RWMutex
	cacheInvalidationVersions = map[CacheInvalidationDimension]uint64{}
)

// allCacheInvalidationDimensions 是八维失效的单一维度清单。
// 单维与全量失效共用它，避免两处清单漂移导致某个维度漏通知。
func allCacheInvalidationDimensions() []CacheInvalidationDimension {
	return []CacheInvalidationDimension{
		CacheDimOfficialSource, CacheDimUpstreamQuote, CacheDimPurchaseCost,
		CacheDimPricingRule, CacheDimFX, CacheDimModelMapping,
		CacheDimExpression, CacheDimRelease,
	}
}

// officialPricingCacheDimensions 是官方价成品真正依赖的三维。渠道售价写入
// 不得递增这三维，否则定价页官方价缓存会被无关写操作反复冲掉。
func officialPricingCacheDimensions() []CacheInvalidationDimension {
	return []CacheInvalidationDimension{CacheDimOfficialSource, CacheDimModelMapping, CacheDimRelease}
}

// salePriceCacheDimensions 是售价/渠道价派生缓存依赖、但不影响官方价的维度。
func salePriceCacheDimensions() []CacheInvalidationDimension {
	return []CacheInvalidationDimension{
		CacheDimUpstreamQuote, CacheDimPurchaseCost, CacheDimPricingRule,
		CacheDimFX, CacheDimExpression,
	}
}

// IsOfficialPricingCacheDimension 供调用方判断某次失效是否会触及官方价。
func IsOfficialPricingCacheDimension(dim CacheInvalidationDimension) bool {
	for _, known := range officialPricingCacheDimensions() {
		if known == dim {
			return true
		}
	}
	return false
}

// OfficialPricingCacheInvalidationSnapshot 只返回官方价相关三维的版本快照。
func OfficialPricingCacheInvalidationSnapshot() CacheInvalidationSnapshot {
	cacheInvalidationMu.RLock()
	defer cacheInvalidationMu.RUnlock()
	out := make(map[CacheInvalidationDimension]uint64, len(officialPricingCacheDimensions()))
	for _, dim := range officialPricingCacheDimensions() {
		out[dim] = cacheInvalidationVersions[dim]
	}
	return CacheInvalidationSnapshot{Versions: out}
}

// isKnownPricingDimension 拒绝未知维度，防止拼写错误产生一个本地版本却
// 没有任何派生缓存检查它，形成静默失效。
func isKnownPricingDimension(dim CacheInvalidationDimension) bool {
	for _, known := range allCacheInvalidationDimensions() {
		if known == dim {
			return true
		}
	}
	return false
}

// IsKnownCacheInvalidationDimension 供 service 层发布后失效校验维度使用。
func IsKnownCacheInvalidationDimension(dim CacheInvalidationDimension) bool {
	return isKnownPricingDimension(dim)
}

// InvalidateCacheDimension 递增指定失效维度的版本号，并把变化通知其它实例。
// 调用方（来源抓取/汇率更新/规则发布）在写入成功后必须调用，主动失效派生缓存。
func InvalidateCacheDimension(dim CacheInvalidationDimension) {
	if !isKnownPricingDimension(dim) {
		return
	}
	cacheInvalidationMu.Lock()
	cacheInvalidationVersions[dim]++
	cacheInvalidationMu.Unlock()

	// 单维变化也必须通知其它实例：本地进程内版本无法跨实例传播。
	BumpPersistedPricingCacheEpoch()
	if IsOfficialPricingCacheDimension(dim) {
		BumpPersistedOfficialPricingCacheEpoch()
	}
}

// InvalidateSalePriceCaches 只失效渠道售价/优特价派生缓存。它不触碰官方价
// 三维与官方价共享版本，因此不会让 `/api/pricing` 的官方价快照失效。
func InvalidateSalePriceCaches() {
	for _, dim := range salePriceCacheDimensions() {
		InvalidateCacheDimension(dim)
	}
}

// CacheInvalidationSnapshot 是当前所有维度的版本号快照。
// 派生缓存读取时记录快照，比对时发现任一维度版本变化即失效为 STALE。
type CacheInvalidationSnapshot struct {
	Versions map[CacheInvalidationDimension]uint64
}

// CurrentCacheInvalidationSnapshot 返回当前失效版本快照（读时拷贝，避免竞态）。
func CurrentCacheInvalidationSnapshot() CacheInvalidationSnapshot {
	cacheInvalidationMu.RLock()
	defer cacheInvalidationMu.RUnlock()
	out := make(map[CacheInvalidationDimension]uint64, len(cacheInvalidationVersions))
	for k, v := range cacheInvalidationVersions {
		out[k] = v
	}
	return CacheInvalidationSnapshot{Versions: out}
}

// IsStaleRelativeTo 判断本快照相对当前是否已过期（任一维度版本上升）。
func (s CacheInvalidationSnapshot) IsStaleRelativeTo(current CacheInvalidationSnapshot) bool {
	for dim, version := range s.Versions {
		if current.Versions[dim] != version {
			return true
		}
	}
	// 新增维度（当前有、快照无）也必须视为过期，防止漏记维度绕过失效。
	for dim := range current.Versions {
		if _, exists := s.Versions[dim]; !exists {
			return true
		}
	}
	return false
}

// bumpAllLocalDimensions 批量递增八维本地版本，不访问数据库。
func bumpAllLocalDimensions() {
	cacheInvalidationMu.Lock()
	for _, dim := range allCacheInvalidationDimensions() {
		cacheInvalidationVersions[dim]++
	}
	cacheInvalidationMu.Unlock()
}

// BumpAllCacheInvalidationDimensionsWithError 全量失效并要求持久化通知成功。
// 本地八维一次性递增，持久化 epoch 只发一次通知，供生产发布路径感知失败。
func BumpAllCacheInvalidationDimensionsWithError() error {
	bumpAllLocalDimensions()
	if err := BumpPersistedPricingCacheEpochWithError(); err != nil {
		return err
	}
	return BumpPersistedOfficialPricingCacheEpochWithError()
}

// BumpAllCacheInvalidationDimensions 是兼容包装：旧调用方保持无返回值签名，
// 但持久化失败会记录可观测日志。
func BumpAllCacheInvalidationDimensions() {
	bumpAllLocalDimensions()
	BumpPersistedPricingCacheEpoch()
	BumpPersistedOfficialPricingCacheEpoch()
}

// pricingCacheEpochBumpCounter 仅用于测试断言 InvalidatePricingCache 仍生效（兼容旧 epoch）。
var pricingCacheEpochBumpCounter atomic.Uint64
