package controller

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
)

// TestOfficialPricesCacheInvalidatesOnPricingCacheEpoch 固定自动更新与定价
// 广场官方参考价的一致性：自动更新写入新官方价会调用 InvalidatePricingCache，
// 递增定价版本号。定价广场的官方价派生缓存必须在版本号变化时立即失效，
// 而不是死守 20s TTL —— 否则新销售价会配上旧官方参考价，折扣角标偶发错误。
func TestOfficialPricesCacheInvalidatesOnPricingCacheEpoch(t *testing.T) {
	resetOfficialPricesCache()
	t.Cleanup(resetOfficialPricesCache)

	// 建一个确定性的 models.dev preset（默认 PricingSource），只含一个模型。
	seedPresetRatioCache(t, modelsDevPresetID, map[string]map[string]float64{
		"cache-epoch-model": {"model_price": 10},
	})

	first := cachedResolveOfficialPrices("models.dev")
	require.Equal(t, float64(10), first["cache-epoch-model"]["model_price"])

	// 不等待 TTL：直接改 preset 数据并模拟一次定价缓存失效（自动更新落库会做）。
	seedPresetRatioCache(t, modelsDevPresetID, map[string]map[string]float64{
		"cache-epoch-model": {"model_price": 20},
	})
	model.InvalidatePricingCache()

	second := cachedResolveOfficialPrices("models.dev")
	require.Equal(t, float64(20), second["cache-epoch-model"]["model_price"],
		"official price reference cache must rebuild after pricing cache invalidation, even inside its TTL")
}

// TestOfficialPricesCacheInvalidatesOnSingleDimension 锁定 D5 生产接线：派生缓存
// 必须同时校验 8 维失效快照。只递增一个维度（例如官方源 hash 变化）、PricingCache
// epoch 不变时，缓存也必须重建——否则多维失效契约是 dead code，单一来源变更
// 会在 TTL 窗口内继续用旧参考价算错折扣。
func TestOfficialPricesCacheInvalidatesOnSingleDimension(t *testing.T) {
	resetOfficialPricesCache()
	t.Cleanup(resetOfficialPricesCache)

	seedPresetRatioCache(t, modelsDevPresetID, map[string]map[string]float64{
		"cache-dim-model": {"model_price": 10},
	})

	first := cachedResolveOfficialPrices("models.dev")
	require.Equal(t, float64(10), first["cache-dim-model"]["model_price"])

	// 只替换 preset 原始数据，不调用 seedPresetRatioCache（它会 reset 缓存，
	// 那样就无法隔离出“维度失效”这一个变量），也不调用 InvalidatePricingCache。
	presetRatioCacheMu.Lock()
	presetRatioCache[modelsDevPresetID] = &presetRatioCacheEntry{
		data:      map[string]map[string]float64{"cache-dim-model": {"model_price": 30}},
		fetchedAt: time.Now(),
	}
	presetRatioCacheMu.Unlock()

	// 数据已变但缓存未失效、epoch 未变：此时必须仍命中旧值，证明测试前提成立。
	stillCached := cachedResolveOfficialPrices("models.dev")
	require.Equal(t, float64(10), stillCached["cache-dim-model"]["model_price"],
		"无失效信号时必须命中缓存旧值，否则本测试无法证明单维度失效的作用")

	// 仅递增一个失效维度：单维变化同时也必须递增持久化 epoch 以通知其它
	// 实例（由 model 层测试锁定）。这里断言本地 8 维快照已失效，缓存必须重建。
	snapshotBefore := model.CurrentCacheInvalidationSnapshot()
	model.InvalidateCacheDimension(model.CacheDimOfficialSource)
	require.True(t, snapshotBefore.IsStaleRelativeTo(model.CurrentCacheInvalidationSnapshot()),
		"单维失效必须让旧快照过期")

	second := cachedResolveOfficialPrices("models.dev")
	require.Equal(t, float64(30), second["cache-dim-model"]["model_price"],
		"single-dimension invalidation must rebuild cache even when epoch is unchanged")
}

// withOfficialPricesResolver 注入解析器并在测试结束后恢复，避免污染其它测试。
func withOfficialPricesResolver(t *testing.T, resolver func(string) map[string]map[string]float64) {
	t.Helper()
	previous := officialPricesResolver
	officialPricesResolver = resolver
	t.Cleanup(func() { officialPricesResolver = previous })
}

// TestOfficialPriceCacheRejectsStaleResultDuringResolve 锁定竞态修复：
// 解析期间版本变化时，旧价格不得被写入缓存并标记为新版本。
func TestOfficialPriceCacheRejectsStaleResultDuringResolve(t *testing.T) {
	resetOfficialPricesCache()
	t.Cleanup(resetOfficialPricesCache)

	attempts := 0
	withOfficialPricesResolver(t, func(string) map[string]map[string]float64 {
		attempts++
		if attempts == 1 {
			// 第一次解析期间发生官方来源变化，解析结果属于旧版本。
			model.InvalidateCacheDimension(model.CacheDimOfficialSource)
			return map[string]map[string]float64{
				"cache-dim-model": {"model_price": 10},
			}
		}
		return map[string]map[string]float64{
			"cache-dim-model": {"model_price": 20},
		}
	})

	result, err := cachedResolveOfficialPricesWithError("models.dev")
	require.NoError(t, err)
	require.Equal(t, float64(20), result["cache-dim-model"]["model_price"],
		"only the post-change price may be cached")
	require.GreaterOrEqual(t, attempts, 2, "stale attempt must be retried")

	key := normalizePricingSource("models.dev")
	officialPricesCache.RLock()
	entry := officialPricesCache.entries[key]
	officialPricesCache.RUnlock()
	require.Equal(t, model.OfficialPricingCacheEpoch(), entry.epoch,
		"cached official epoch must match the version the prices were resolved against")
	require.Equal(t, float64(20), entry.prices["cache-dim-model"]["model_price"],
		"old price must never be tagged with the new version")
}

// TestOfficialPriceCacheDoesNotStoreUnstableResult 锁定重试耗尽行为：
// 三次解析期间版本持续变化时返回明确错误，且不写入不确定结果。
func TestOfficialPriceCacheDoesNotStoreUnstableResult(t *testing.T) {
	resetOfficialPricesCache()
	t.Cleanup(resetOfficialPricesCache)

	withOfficialPricesResolver(t, func(string) map[string]map[string]float64 {
		model.InvalidateCacheDimension(model.CacheDimOfficialSource)
		return map[string]map[string]float64{
			"cache-dim-model": {"model_price": 10},
		}
	})

	result, err := cachedResolveOfficialPricesWithError("models.dev")
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrOfficialPricesCacheUnstable),
		"version churn must surface as a recognisable error")
	require.Nil(t, result, "no price may be returned when the version is unstable")

	officialPricesCache.RLock()
	entries := len(officialPricesCache.entries)
	officialPricesCache.RUnlock()
	require.Zero(t, entries, "unstable result must never be cached")
}

// TestOfficialPricesCacheIgnoresSalePriceInvalidation 锁定 503 根因修复：
// 售价写入只失效售价缓存，绝不能让官方价解析快照在 20 秒内反复失效。
func TestOfficialPricesCacheIgnoresSalePriceInvalidation(t *testing.T) {
	resetOfficialPricesCache()
	t.Cleanup(resetOfficialPricesCache)

	seedPresetRatioCache(t, modelsDevPresetID, map[string]map[string]float64{
		"sale-invalidation-model": {"model_price": 10},
	})
	first := cachedResolveOfficialPrices("models.dev")
	require.Equal(t, float64(10), first["sale-invalidation-model"]["model_price"])

	presetRatioCacheMu.Lock()
	presetRatioCache[modelsDevPresetID] = &presetRatioCacheEntry{
		data:      map[string]map[string]float64{"sale-invalidation-model": {"model_price": 30}},
		fetchedAt: time.Now(),
	}
	presetRatioCacheMu.Unlock()

	model.InvalidateSalePriceCaches()
	stillCached := cachedResolveOfficialPrices("models.dev")
	require.Equal(t, float64(10), stillCached["sale-invalidation-model"]["model_price"],
		"售价写入不得冲掉官方价缓存")

	model.InvalidateCacheDimension(model.CacheDimOfficialSource)
	afterOfficialSource := cachedResolveOfficialPrices("models.dev")
	require.Equal(t, float64(30), afterOfficialSource["sale-invalidation-model"]["model_price"],
		"官方源变化仍必须立即重建官方价缓存")
}
