package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// P0-C：自动定价的官方价输入必须 FRESH-only。STALE（刷新失败的
// last-known-good）可展示，但绝不能进入初始售价 / 批量基础价计算；
// EXPIRED 一律拒绝。
func TestAuditP0AutoPricingUsesOnlyFreshOfficialReferences(t *testing.T) {
	cache := &officialReferenceCache{entries: map[string]officialReferenceCacheEntry{}, refreshing: map[string]bool{}}
	sources := []officialPricingSource{
		{id: "fresh-src", urls: []string{"https://example.com/fresh"}},
		{id: "stale-src", urls: []string{"https://example.com/stale"}},
		{id: "expired-src", urls: []string{"https://example.com/expired"}},
	}
	freshKey := officialSourceKey(sources[0])
	staleKey := officialSourceKey(sources[1])
	expiredKey := officialSourceKey(sources[2])
	cache.finishRefresh(freshKey, map[string]map[string]float64{
		"fresh-model": {"model_ratio": 1.0, "completion_ratio": 1.0},
	}, nil, nil)
	cache.finishRefresh(staleKey, map[string]map[string]float64{
		"stale-model": {"model_ratio": 1.0, "completion_ratio": 1.0},
	}, nil, nil)
	cache.finishRefresh(expiredKey, map[string]map[string]float64{
		"expired-model": {"model_ratio": 1.0, "completion_ratio": 1.0},
	}, nil, nil)

	// stale-src 处于 TTL 外、硬过期内；expired-src 超过硬过期。
	cache.mu.Lock()
	stale := cache.entries[staleKey]
	stale.fetchedAt = time.Now().Add(-vendorOfficialPricingCacheTTL - time.Minute)
	cache.entries[staleKey] = stale
	expired := cache.entries[expiredKey]
	expired.fetchedAt = time.Now().Add(-officialPricingHardExpiry - time.Minute)
	cache.entries[expiredKey] = expired
	cache.mu.Unlock()

	refs := authoritativeFreshOfficialReferences(sources, cache)

	require.Contains(t, refs, "fresh-model", "FRESH 官方价必须可用于自动定价")
	require.NotContains(t, refs, "stale-model", "STALE 官方价不得进入自动定价输入")
	require.NotContains(t, refs, "expired-model", "EXPIRED 官方价不得进入自动定价输入")
}
