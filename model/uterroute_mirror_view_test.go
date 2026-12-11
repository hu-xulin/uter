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

// cache_storage（缓存存储价，绝对 USD 单价）是与 cache_read（缓存读取价）
// 完全不同的独立计费维度。UterRoute 镜像视图里两者同时存在；若把
// cache_storage 写进 CachePerMillionUSD，会按维度顺序覆盖已正确解析的
// cache_read，导致 gemini-3.1-flash-lite 的②渠道原价/④渠道售价 cache
// 从 0.025/0.01875 被污染成 0.5/0.375，折扣比例算成 20 倍。
// 本守卫锁死两个转换入口：cache_read 只能来自 cache_read。
func TestUterRouteMirrorCacheStorageMustNotOverrideCacheRead(t *testing.T) {
	// Catalogue / GroupPrice 维度按字母序：cache_read 在 cache_storage 之前，
	// 复现真实 gemini-3.1-flash-lite 的覆盖条件。
	dims := []UterRouteMirrorViewDimension{
		{Key: "input", Present: true, Value: 0.25},
		{Key: "output", Present: true, Value: 1.5},
		{Key: "cache_read", Present: true, Value: 0.025},
		{Key: "cache_storage", Present: true, Value: 0.5},
	}

	t.Run("CardTier", func(t *testing.T) {
		view := &UterRouteMirrorPriceView{Catalogue: dims}
		tier := view.CardTier()
		require.NotNil(t, tier)
		require.NotNil(t, tier.CachePerMillionUSD)
		assert.InDelta(t, 0.025, tier.CachePerMillionUSD.Float64(), 1e-9,
			"②渠道原价的 cache 只能是 cache_read，不能被 cache_storage 覆盖")
	})

	t.Run("mirrorDimsToTier", func(t *testing.T) {
		tier := mirrorDimsToTier(dims)
		require.NotNil(t, tier)
		require.NotNil(t, tier.CachePerMillionUSD)
		assert.InDelta(t, 0.025, tier.CachePerMillionUSD.Float64(), 1e-9,
			"④渠道售价的 cache 只能是 cache_read，不能被 cache_storage 覆盖")
	})
}
