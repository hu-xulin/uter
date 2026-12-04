package controller

import (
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

	// 仅递增一个失效维度，epoch 保持不变，隔离出 8 维快照的独立效果。
	epochBefore := model.PricingCacheEpoch()
	model.InvalidateCacheDimension(model.CacheDimOfficialSource)
	require.Equal(t, epochBefore, model.PricingCacheEpoch(), "本测试必须保持 epoch 不变以隔离单维度效果")

	second := cachedResolveOfficialPrices("models.dev")
	require.Equal(t, float64(30), second["cache-dim-model"]["model_price"],
		"single-dimension invalidation must rebuild cache even when epoch is unchanged")
}
