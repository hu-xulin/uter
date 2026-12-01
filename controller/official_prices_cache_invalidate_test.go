package controller

import (
	"testing"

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
