package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Regression: Bailian qwen3.8-27b publishes three cache columns alongside
// input/output — implicit cache read (`隐式缓存输入`), explicit cache creation
// (`显式缓存创建`) and explicit cache read (`显式缓存读取`). The page parser
// only recognised `缓存命中输入单价` and had no kind for explicit creation,
// so all three were dropped. The stored normalized_pricing carried only
// input/output, and the plaza showed a default cache_ratio=1 with no
// create_cache_ratio — making it impossible to verify cache billing.
func TestBailianPageRecognizesExplicitCacheColumns(t *testing.T) {
	header := []string{
		"模型 ID", "输入单价（每百万Token）", "输出单价（每百万Token）",
		"隐式缓存输入（每百万Token）", "显式缓存创建（每百万Token）", "显式缓存读取（每百万Token）",
	}
	columns := bailianPagePriceColumns(header)
	kinds := map[string]string{}
	for _, col := range columns {
		kinds[header[col.index]] = col.kind
	}
	require.Equal(t, "input", kinds["输入单价（每百万Token）"])
	require.Equal(t, "output", kinds["输出单价（每百万Token）"])
	require.Equal(t, "cache_input", kinds["隐式缓存输入（每百万Token）"],
		"implicit cache read must map to the existing cache_input kind")
	require.Equal(t, "cache_creation", kinds["显式缓存创建（每百万Token）"],
		"explicit cache creation needs its own kind")
	require.Equal(t, "cache_read", kinds["显式缓存读取（每百万Token）"],
		"explicit cache read needs its own kind")
}

// The recognised kinds must map to the canonical price types consumed by the
// normalizer; otherwise the columns would be parsed but silently discarded.
func TestBailianPagePriceTypeForExplicitCache(t *testing.T) {
	require.Equal(t, "input_token_cache", bailianPagePriceType(
		bailianPagePriceColumn{index: 3, kind: "cache_input", unit: "每百万tokens"}, "", "", nil))
	require.Equal(t, "cache_creation", bailianPagePriceType(
		bailianPagePriceColumn{index: 4, kind: "cache_creation", unit: "每百万tokens"}, "", "", nil))
	require.Equal(t, "input_token_cache_read", bailianPagePriceType(
		bailianPagePriceColumn{index: 5, kind: "cache_read", unit: "每百万tokens"}, "", "", nil))
}

// End-to-end: a qwen3.8-style model with all three cache columns must carry
// the implicit cache-read price into CachePerMillionUSD and the explicit
// creation price into CreateCachePerMillionUSD. Without this the plaza shows
// cache_ratio=1 and no create_cache_ratio, and cache billing cannot be audited.
func TestQwen38CacheDimensionsReachNormalizedPricing(t *testing.T) {
	model := BailianModel{
		// Provider is the supplier identity; the model name alone cannot prove
		// Alibaba ownership under the current Bailian price-kind contract.
		Model: "qwen3.8-27b", Provider: "qwen",
		Prices: []BailianPriceRange{{
			RangeName: "0<Token≤1M",
			Prices: []BailianPrice{
				{Type: "input_token", Price: "3", PriceUnit: "每百万tokens"},
				{Type: "output_token", Price: "12", PriceUnit: "每百万tokens"},
				{Type: "input_token_cache", Price: "0.6", PriceUnit: "每百万tokens"},
				{Type: "cache_creation", Price: "3.75", PriceUnit: "每百万tokens"},
				{Type: "input_token_cache_read", Price: "0.3", PriceUnit: "每百万tokens"},
			},
		}},
	}
	view := bailianOfficialPricing(model, BailianRegionBeijing, 6.68, 1796186749)
	require.Empty(t, view.ReviewReasons, view.ReviewReasons)
	require.Equal(t, "OFFICIAL_LIST", view.PriceKind)
	require.Len(t, view.Tiers, 1)
	tier := view.Tiers[0]
	require.NotNil(t, tier.InputPerMillionUSD)
	require.NotNil(t, tier.CachePerMillionUSD, "implicit cache read must be published")
	require.NotNil(t, tier.CreateCachePerMillionUSD, "explicit cache creation must be published")
	require.InDelta(t, 0.6/6.68, tier.CachePerMillionUSD.Float64(), 1e-9,
		"implicit 0.6 must win over explicit 0.3 as the executable cache price")
	require.InDelta(t, 3.75/6.68, tier.CreateCachePerMillionUSD.Float64(), 1e-9)
}
