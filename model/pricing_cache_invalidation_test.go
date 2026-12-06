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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCacheInvalidationDimensions 覆盖每个失效维度变化都能让旧快照变 STALE。
func TestCacheInvalidationDimensions(t *testing.T) {
	dims := []CacheInvalidationDimension{
		CacheDimOfficialSource, CacheDimUpstreamQuote, CacheDimPurchaseCost,
		CacheDimPricingRule, CacheDimFX, CacheDimModelMapping,
		CacheDimExpression, CacheDimRelease,
	}
	require.Len(t, dims, 8, "方案 §11 要求 8 个失效维度")
	for _, dim := range dims {
		t.Run(string(dim), func(t *testing.T) {
			before := CurrentCacheInvalidationSnapshot()
			InvalidateCacheDimension(dim)
			after := CurrentCacheInvalidationSnapshot()
			assert.True(t, before.IsStaleRelativeTo(after), "%s 变化必须让旧快照失效", dim)
			assert.False(t, after.IsStaleRelativeTo(after), "同一快照不得判定为过期")
		})
	}
}

// TestCacheInvalidationDetectsNewDimension 防止新增维度后旧快照漏记绕过失效。
func TestCacheInvalidationDetectsNewDimension(t *testing.T) {
	old := CacheInvalidationSnapshot{Versions: map[CacheInvalidationDimension]uint64{CacheDimFX: 1}}
	current := CacheInvalidationSnapshot{Versions: map[CacheInvalidationDimension]uint64{
		CacheDimFX: 1, CacheDimPricingRule: 1,
	}}
	assert.True(t, old.IsStaleRelativeTo(current), "新增失效维度必须让旧快照过期")
}

// TestCacheInvalidationSnapshotIsCopy 锁定快照是拷贝，避免并发读写竞态导致失效漏判。
func TestCacheInvalidationSnapshotIsCopy(t *testing.T) {
	snap := CurrentCacheInvalidationSnapshot()
	snap.Versions[CacheDimRelease] = 99999
	current := CurrentCacheInvalidationSnapshot()
	assert.NotEqual(t, uint64(99999), current.Versions[CacheDimRelease], "快照必须是拷贝")
}

// TestInvalidatePricingCacheBumpsAllDimensions 锁定生产接线：全量定价缓存失效
// 必须同时递增全部 8 个维度，否则只记录快照的派生缓存（比较 API、官方价证据
// 缓存）不会失效，D5 的多维失效形同虚设。审计发现的原缺陷正是此调用缺失。
func TestInvalidatePricingCacheBumpsAllDimensions(t *testing.T) {
	dims := []CacheInvalidationDimension{
		CacheDimOfficialSource, CacheDimUpstreamQuote, CacheDimPurchaseCost,
		CacheDimPricingRule, CacheDimFX, CacheDimModelMapping,
		CacheDimExpression, CacheDimRelease,
	}
	before := CurrentCacheInvalidationSnapshot()
	counterBefore := pricingCacheEpochBumpCounter.Load()

	InvalidatePricingCache()

	after := CurrentCacheInvalidationSnapshot()
	counterAfter := pricingCacheEpochBumpCounter.Load()
	require.Greater(t, counterAfter, counterBefore, "InvalidatePricingCache 必须递增 epoch bump 计数器")
	for _, dim := range dims {
		assert.Greater(t, after.Versions[dim], before.Versions[dim], "%s 必须随全量失效递增", dim)
	}
	assert.True(t, before.IsStaleRelativeTo(after), "全量失效后旧快照必须过期")
}

// TestInvalidateSalePriceCachesDoesNotTouchOfficialIdentity 锁定官方价缓存
// 分区：售价写入必须失效售价维度，但不得让官方价三维快照过期。
func TestInvalidateSalePriceCachesDoesNotTouchOfficialIdentity(t *testing.T) {
	officialBefore := OfficialPricingCacheInvalidationSnapshot()
	fullBefore := CurrentCacheInvalidationSnapshot()

	InvalidateSalePriceCaches()

	officialAfter := OfficialPricingCacheInvalidationSnapshot()
	fullAfter := CurrentCacheInvalidationSnapshot()
	assert.False(t, officialBefore.IsStaleRelativeTo(officialAfter),
		"售价写入不得递增官方价三维")
	assert.True(t, fullBefore.IsStaleRelativeTo(fullAfter),
		"售价写入仍必须失效售价相关维度")
}

// TestOfficialSyncWriteInvalidatesOnlyCarriedDimensions 锁定方案 §11 的单维
// 生产者：官方同步批次必须失效官方源维度；只有实际携带渠道报价或表达式时
// 才递增对应维度，避免无关批次让比较缓存无谓抖动。
func TestOfficialSyncWriteInvalidatesOnlyCarriedDimensions(t *testing.T) {
	cases := []struct {
		name           string
		record         ChannelOfficialPricingRecord
		wantUpstream   bool
		wantExpression bool
	}{
		{
			name: "官方价批次",
			record: ChannelOfficialPricingRecord{
				ChannelId: 1, NormalizedPricing: `{"currency":"USD","unit":"per_1m_token"}`,
			},
		},
		{
			name: "渠道报价与表达式批次",
			record: ChannelOfficialPricingRecord{
				ChannelId:         1,
				NormalizedPricing: `{"currency":"USD","channel_price":{"unit":"per_1m_token"},"billing_expr":"p * 2"}`,
				InternalPricing:   `{"mode":"tiered_expr","billing_expr":"p * 2"}`,
			},
			wantUpstream:   true,
			wantExpression: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 精确比较全局版本会被其他测试的后台全量失效干扰；这里直接锁定
			// 批次内容判定，确保生产者只在实际携带字段时递增对应维度。
			assert.Equal(t, tc.wantUpstream, recordsCarryUpstreamQuote([]ChannelOfficialPricingRecord{tc.record}))
			assert.Equal(t, tc.wantExpression, recordsCarryExpression([]ChannelOfficialPricingRecord{tc.record}))
			before := CurrentCacheInvalidationSnapshot().Versions[CacheDimOfficialSource]
			InvalidateChannelPricingWriteCaches([]ChannelOfficialPricingRecord{tc.record}, 0)
			after := CurrentCacheInvalidationSnapshot().Versions[CacheDimOfficialSource]
			assert.Greater(t, after, before)
		})
	}
}
