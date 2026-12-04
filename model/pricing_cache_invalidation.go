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

// InvalidateCacheDimension 递增指定失效维度的版本号。
// 调用方（来源抓取/汇率更新/规则发布）在写入成功后必须调用，主动失效派生缓存。
func InvalidateCacheDimension(dim CacheInvalidationDimension) {
	cacheInvalidationMu.Lock()
	defer cacheInvalidationMu.Unlock()
	cacheInvalidationVersions[dim]++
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

// BumpAllCacheInvalidationDimensions 用于全量重算后的一次性失效。
// InvalidatePricingCache 的调用方可在写入成功后调用本函数，覆盖全部维度。
func BumpAllCacheInvalidationDimensions() {
	for _, dim := range []CacheInvalidationDimension{
		CacheDimOfficialSource, CacheDimUpstreamQuote, CacheDimPurchaseCost,
		CacheDimPricingRule, CacheDimFX, CacheDimModelMapping,
		CacheDimExpression, CacheDimRelease,
	} {
		InvalidateCacheDimension(dim)
	}
}

// pricingCacheEpochBumpCounter 仅用于测试断言 InvalidatePricingCache 仍生效（兼容旧 epoch）。
var pricingCacheEpochBumpCounter atomic.Uint64
