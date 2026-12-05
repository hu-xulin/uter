package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// 审计报告官方价 P1：TTL 过期后刷新失败不得让已验证的官方价凭空消失。
// 缓存应保留 last-known-good 并标 STALE；超过硬过期才禁止使用。
func TestAuditP1OfficialCacheKeepsStaleAfterFailedRefresh(t *testing.T) {
	cache := &officialReferenceCache{entries: map[string]officialReferenceCacheEntry{}, refreshing: map[string]bool{}}
	prices := map[string]map[string]float64{"m": {"model_ratio": 1.25}}
	cache.finishRefresh("src", prices, nil, nil)

	// 把条目时间推到 TTL 之外、硬过期之内，模拟刷新失败后的陈旧条目。
	cache.mu.Lock()
	entry := cache.entries["src"]
	entry.fetchedAt = time.Now().Add(-vendorOfficialPricingCacheTTL - time.Minute)
	cache.entries["src"] = entry
	cache.mu.Unlock()

	got, freshness := cache.snapshotWithFreshness("src")
	require.True(t, freshness == officialPriceFresh || freshness == officialPriceStale,
		"TTL 之后、硬过期之前必须仍可读取 last-known-good")
	require.InDelta(t, 1.25, got["m"]["model_ratio"], 1e-9)
	require.Equal(t, officialPriceStale, freshness, "过期条目必须显式标记 STALE，不得伪报 FRESH")

	// 超过硬过期后禁止使用。
	cache.mu.Lock()
	entry = cache.entries["src"]
	entry.fetchedAt = time.Now().Add(-officialPricingHardExpiry - time.Minute)
	cache.entries["src"] = entry
	cache.mu.Unlock()
	_, freshness = cache.snapshotWithFreshness("src")
	require.Equal(t, officialPriceExpired, freshness, "硬过期后不得把陈旧价当最新价使用")
}
