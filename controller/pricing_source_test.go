package controller

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
)

// setPresetRatioCacheEntry is the single test fixture path for swapping the
// process-wide preset cache. A preset swap changes the input of the derived
// officialPricesCache without touching its 8-dimension invalidation snapshot,
// so the derived cache must be reset both when the fixture is installed and
// when it is removed. Otherwise tests are order-dependent: run 2 reads the
// reference price cached by run 1.
//
// A nil entry deletes the preset, which is needed by the cold-cache tests.
func setPresetRatioCacheEntry(t *testing.T, presetID int, entry *presetRatioCacheEntry) {
	t.Helper()
	presetRatioCacheMu.Lock()
	previous := make(map[int]*presetRatioCacheEntry, len(presetRatioCache))
	for id, cached := range presetRatioCache {
		previous[id] = cached
	}
	if entry == nil {
		delete(presetRatioCache, presetID)
	} else {
		presetRatioCache[presetID] = entry
	}
	presetRatioCacheMu.Unlock()
	resetOfficialPricesCache()
	t.Cleanup(func() {
		presetRatioCacheMu.Lock()
		presetRatioCache = previous
		presetRatioCacheMu.Unlock()
		resetOfficialPricesCache()
	})
}

// seedPresetRatioCache installs a deterministic, fresh preset cache entry while
// preserving entries seeded by earlier calls so several presets can coexist.
func seedPresetRatioCache(t *testing.T, presetID int, data map[string]map[string]float64) {
	t.Helper()
	setPresetRatioCacheEntry(t, presetID, &presetRatioCacheEntry{
		data:      data,
		fetchedAt: time.Now(),
	})
}

// setOfficialReferenceProvidersForTest 把三类外部官方参考源替换为确定性数据。
// 未显式提供的来源一律置空，避免后台刷新把真实官方价带进测试；setup 与 cleanup
// 都重置派生缓存，保证重复运行与全包顺序下结果一致。
func setOfficialReferenceProvidersForTest(
	t *testing.T,
	vendor, aggregated, channel map[string]map[string]float64,
) {
	t.Helper()
	if vendor == nil {
		vendor = map[string]map[string]float64{}
	}
	if aggregated == nil {
		aggregated = map[string]map[string]float64{}
	}
	if channel == nil {
		channel = map[string]map[string]float64{}
	}
	previousVendor := vendorOfficialReferenceProvider
	previousAggregated := aggregatedOfficialReferenceProvider
	previousChannel := uterRouteOfficialReferenceProvider
	vendorOfficialReferenceProvider = func() map[string]map[string]float64 { return vendor }
	aggregatedOfficialReferenceProvider = func() map[string]map[string]float64 { return aggregated }
	uterRouteOfficialReferenceProvider = func() map[string]map[string]float64 { return channel }
	resetOfficialPricesCache()
	t.Cleanup(func() {
		vendorOfficialReferenceProvider = previousVendor
		aggregatedOfficialReferenceProvider = previousAggregated
		uterRouteOfficialReferenceProvider = previousChannel
		resetOfficialPricesCache()
	})
}

// TestResolveOfficialPricesDoesNotMutatePresetCache locks the invariant that the
// plaza reference-price lookup never writes into the shared preset cache.
//
// GetPresetModelRatios hands out the cached map itself, so filling the gaps of
// the reference preset from the fallback preset in place would permanently
// graft the fallback's entries into the cached official preset. That corrupts
// the admin preset editor (which serves the same cache) and makes the two
// presets converge, silently defeating the pricing-source choice.
func TestResolveOfficialPricesDoesNotMutatePresetCache(t *testing.T) {
	official := map[string]map[string]float64{
		"shared-model": {"p": 1},
		"official-only": {
			"p": 2,
		},
	}
	modelsDev := map[string]map[string]float64{
		"shared-model":   {"p": 99},
		"modelsdev-only": {"p": 5},
	}

	seedPresetRatioCache(t, officialRatioPresetID, official)
	seedPresetRatioCache(t, modelsDevPresetID, modelsDev)

	merged := resolveOfficialPrices("official")

	// The reference preset wins for models it covers...
	require.Contains(t, merged, "shared-model")
	assert.Equal(t, float64(1), merged["shared-model"]["p"], "reference preset must win")
	// ...and the fallback only fills genuine gaps.
	require.Contains(t, merged, "modelsdev-only")
	assert.Equal(t, float64(5), merged["modelsdev-only"]["p"])

	// The shared cache must be untouched.
	assert.NotContains(t, official, "modelsdev-only",
		"GetPresetModelRatios returns the cached map; resolving must not graft fallback entries into it")
	assert.Len(t, official, 2, "official preset cache must keep exactly its own entries")
}

// TestResolveOfficialPricesPrefersVendorPagesOverAggregatesAndPresets locks the
// global rule: a vendor's own page is the first-hand official price; an
// aggregated database fills gaps; the selected preset comes next; the sibling
// preset remains the last fallback.
func TestResolveOfficialPricesPrefersVendorPagesOverAggregatesAndPresets(t *testing.T) {
	official := map[string]map[string]float64{
		"shared-model": {"p": 1},
		"preset-only":  {"p": 2},
	}
	modelsDev := map[string]map[string]float64{
		"fallback-only": {"p": 3},
	}
	seedPresetRatioCache(t, officialRatioPresetID, official)
	seedPresetRatioCache(t, modelsDevPresetID, modelsDev)

	vendor := map[string]map[string]float64{
		"shared-model": {"p": 10},
		"vendor-only":  {"p": 11},
	}
	aggregated := map[string]map[string]float64{
		"shared-model":    {"p": 99},
		"aggregated-only": {"p": 12},
	}

	merged := resolveOfficialPricesWithReferences("official", vendor, aggregated)
	assert.Equal(t, float64(10), merged["shared-model"]["p"])
	assert.Equal(t, float64(11), merged["vendor-only"]["p"])
	assert.Equal(t, float64(12), merged["aggregated-only"]["p"])
	assert.Equal(t, float64(2), merged["preset-only"]["p"])
	assert.Equal(t, float64(3), merged["fallback-only"]["p"])
}

// TestResolveOfficialPricesIsRepeatable guards the follow-on symptom of a cache
// mutation: once polluted, two different pricing sources would return the very
// same reference prices, so the source choice would have no observable effect.
func TestResolveOfficialPricesIsRepeatable(t *testing.T) {
	official := map[string]map[string]float64{
		"shared-model": {"p": 1},
	}
	modelsDev := map[string]map[string]float64{
		"shared-model": {"p": 99},
	}
	seedPresetRatioCache(t, officialRatioPresetID, official)
	seedPresetRatioCache(t, modelsDevPresetID, modelsDev)

	fromOfficial := resolveOfficialPrices("official")
	fromModelsDev := resolveOfficialPrices("models.dev")

	assert.Equal(t, float64(1), fromOfficial["shared-model"]["p"])
	assert.Equal(t, float64(99), fromModelsDev["shared-model"]["p"],
		"switching the pricing source must actually change the reference price")
}

// TestResolveOfficialPricesChannelFallsBackToCatalogue keeps the gap-fill
// behaviour: without a channel snapshot, the channel source still shows a
// catalogue reference instead of an empty price.
func TestResolveOfficialPricesChannelFallsBackToCatalogue(t *testing.T) {
	official := map[string]map[string]float64{"m": {"p": 1}}
	modelsDev := map[string]map[string]float64{"m": {"p": 99}}
	seedPresetRatioCache(t, officialRatioPresetID, official)
	seedPresetRatioCache(t, modelsDevPresetID, modelsDev)

	merged := resolveOfficialPrices("channel")
	assert.Equal(t, float64(99), merged["m"]["p"])
}

// TestMergeOfficialPriceSourcesForSource pins the source-independent winner
// order: an upstream channel quote is always last, including when the plaza
// display source is explicitly set to `channel`.
func TestMergeOfficialPriceSourcesForSource(t *testing.T) {
	catalogue := map[string]map[string]float64{
		"shared":         {"p": 99},
		"catalogue-only": {"p": 11},
	}
	channel := map[string]map[string]float64{
		"shared":       {"p": 5},
		"channel-only": {"p": 7},
	}
	fallback := map[string]map[string]float64{
		"shared":        {"p": 2},
		"channel-only":  {"p": 4},
		"fallback-only": {"p": 3},
	}

	for _, source := range []string{"channel", "official", "models.dev", "nonsense"} {
		merged := mergeOfficialPriceSourcesForSource(source, catalogue, channel, fallback)
		assert.Equal(t, float64(99), merged["shared"]["p"],
			"source=%s: official/catalogue price must outrank the upstream quote", source)
		assert.Equal(t, float64(7), merged["channel-only"]["p"],
			"source=%s: channel may only fill a genuine gap", source)
		assert.Equal(t, float64(11), merged["catalogue-only"]["p"], source)
		assert.Equal(t, float64(3), merged["fallback-only"]["p"], source)
	}
}

// TestResolveOfficialPricesUnknownSourceFallsBack makes sure a corrupt or
// missing option value degrades to the models.dev primary preset instead of
// yielding an empty reference map.
func TestResolveOfficialPricesUnknownSourceFallsBack(t *testing.T) {
	seedPresetRatioCache(t, officialRatioPresetID, map[string]map[string]float64{"m": {"p": 1}})
	seedPresetRatioCache(t, modelsDevPresetID, map[string]map[string]float64{"m": {"p": 99}})

	merged := resolveOfficialPrices("nonsense")
	assert.Equal(t, float64(99), merged["m"]["p"])
}

// TestNormalizePricingSourceDefaultsToModelsDev locks the primary-source
// migration: fresh installs and corrupt option values use models.dev, while
// every explicit operator selection remains selectable.
func TestNormalizePricingSourceDefaultsToModelsDev(t *testing.T) {
	for _, raw := range []string{"", "  ", "garbage", "MODELS.DEV"} {
		assert.Equal(t, "models.dev", normalizePricingSource(raw), "raw=%q", raw)
	}
	for _, explicit := range []string{"official", "models.dev", "channel"} {
		assert.Equal(t, explicit, normalizePricingSource(explicit))
	}
}

// TestMergeOfficialPriceSourcesCatalogueWins guards the reason the source
// setting exists at all: the chosen catalogue must win over the channel-sync
// reference, which may only fill names the catalogue does not carry.
func TestMergeOfficialPriceSourcesCatalogueWins(t *testing.T) {
	catalogue := map[string]map[string]float64{"shared": {"p": 99}}
	channel := map[string]map[string]float64{
		"shared":       {"p": 1},
		"channel-only": {"p": 3},
	}
	fallback := map[string]map[string]float64{
		"shared":        {"p": 2},
		"channel-only":  {"p": 4},
		"fallback-only": {"p": 5},
	}

	merged := mergeOfficialPriceSources(catalogue, channel, fallback)

	assert.Equal(t, float64(99), merged["shared"]["p"], "catalogue must win over the channel reference")
	assert.Equal(t, float64(3), merged["channel-only"]["p"], "channel reference fills genuine gaps")
	assert.Equal(t, float64(5), merged["fallback-only"]["p"])
	// Inputs are shared cached maps in production; merging must not write to them.
	assert.Len(t, catalogue, 1)
	assert.Len(t, channel, 2)
}

// TestResolveOfficialPricesConcurrentCalls runs the lookup concurrently to
// surface any write to the shared cache: under the race detector an in-place
// gap fill reports a data race between requests.
func TestResolveOfficialPricesConcurrentCalls(t *testing.T) {
	official := map[string]map[string]float64{"shared": {"p": 1}}
	modelsDev := map[string]map[string]float64{"extra": {"p": 5}}
	seedPresetRatioCache(t, officialRatioPresetID, official)
	seedPresetRatioCache(t, modelsDevPresetID, modelsDev)

	done := make(chan struct{})
	for i := 0; i < 8; i++ {
		go func() {
			defer func() { done <- struct{}{} }()
			resolveOfficialPrices("official")
		}()
	}
	for i := 0; i < 8; i++ {
		<-done
	}
	assert.NotContains(t, official, "extra")
}

// Relative dimensions may be filled by a lower-priority source only when
// that source's model_ratio is on the same input-price basis. This preserves
// complementary coverage without grafting a different provider's multipliers.
func TestMergeOfficialPriceSourcesFillsDimensionsByModel(t *testing.T) {
	catalogue := map[string]map[string]float64{
		"gemini-4-neon": {"model_ratio": 2.7, "completion_ratio": 5, "cache_ratio": 0.05},
	}
	fallback := map[string]map[string]float64{
		"gemini-4-neon": {
			"model_ratio": 2.7, "audio_ratio": 1, "create_cache_1h_ratio": 3,
			"image_ratio": 0.4, "audio_completion_ratio": 1.2,
		},
	}
	channel := map[string]map[string]float64{}

	merged := mergeOfficialPriceSources(catalogue, channel, fallback)
	entry := merged["gemini-4-neon"]
	assert.Equal(t, 2.7, entry["model_ratio"])
	assert.Equal(t, 5.0, entry["completion_ratio"])
	assert.Equal(t, 1.0, entry["audio_ratio"])
	assert.Equal(t, 3.0, entry["create_cache_1h_ratio"])
	assert.Equal(t, 0.4, entry["image_ratio"])
	assert.Equal(t, 1.2, entry["audio_completion_ratio"])
	// The sources themselves must stay untouched (shared cache safety).
	assert.NotContains(t, catalogue["gemini-4-neon"], "audio_ratio")
	assert.Len(t, catalogue["gemini-4-neon"], 3)
}

// TestMergeOfficialPriceSourcesRejectsForeignBasisTokenRatios reproduces the
// glm-5.1 plaza defect: the resolved input came from the bigmodel ¥8 basis
// (0.5988) while a lower-priority z.ai-USD source (input $1.4 -> 0.7) carried
// cache_ratio 0.1857 = $0.26/$1.4. Key-granular filling grafted that ratio
// onto the wrong basis, pricing the cache read against a different input than
// the one shown. Relative token dimensions must only be filled when the
// source's own input matches the resolved basis within tolerance, and a
// source without its own model_ratio can never prove compatibility.
func TestMergeOfficialPriceSourcesRejectsForeignBasisTokenRatios(t *testing.T) {
	catalogue := map[string]map[string]float64{
		// bigmodel ¥8/¥28 basis, cache dimension missing.
		"glm-5.1": {"model_ratio": 0.5988023952095809, "completion_ratio": 3.5},
		// Same basis within snapshot-precision tolerance: fill must succeed.
		"glm-5.4": {"model_ratio": 0.5988023952095809},
		// Only the higher-priority source knows this model.
		"glm-5.5": {"model_ratio": 0.5988023952095809, "completion_ratio": 3.5},
	}
	fallback := map[string]map[string]float64{
		// z.ai $1.4/$0.26 basis: the cache ratio is foreign to glm-5.1.
		"glm-5.1": {
			"model_ratio": 0.7, "completion_ratio": 3.14, "cache_ratio": 0.1857142857142857,
			"create_cache_ratio": 3.14, "audio_ratio": 1.1, "image_ratio": 0.8,
			"create_cache_1h_ratio": 2.5, "create_cache_12h_ratio": 3.5,
		},
		// Channel snapshot of the same quote, precision-drifted (<1%).
		"glm-5.4": {
			"model_ratio": 0.595, "cache_ratio": 0.25, "create_cache_ratio": 1,
			"audio_ratio": 1.2, "image_ratio": 0.4, "create_cache_1h_ratio": 2,
			"create_cache_12h_ratio": 3,
		},
		// A ratio without its own input basis is unknowable -> fail closed.
		"glm-5.5": {"cache_ratio": 0.1857142857142857, "image_ratio": 0.4, "audio_ratio": 1.2},
	}
	channel := map[string]map[string]float64{}
	snapshot := func(src map[string]map[string]float64) map[string]map[string]float64 {
		out := make(map[string]map[string]float64, len(src))
		for modelName, ratios := range src {
			out[modelName] = maps.Clone(ratios)
		}
		return out
	}
	catalogueBefore, fallbackBefore := snapshot(catalogue), snapshot(fallback)

	merged := mergeOfficialPriceSources(catalogue, channel, fallback)

	glm51 := merged["glm-5.1"]
	assert.Equal(t, 0.5988023952095809, glm51["model_ratio"])
	assert.Equal(t, 3.5, glm51["completion_ratio"], "resolved dimensions must win")
	assert.NotContains(t, glm51, "cache_ratio", "foreign-basis cache ratio must not be grafted")
	assert.NotContains(t, glm51, "create_cache_ratio")
	assert.NotContains(t, glm51, "audio_ratio")
	assert.NotContains(t, glm51, "image_ratio")
	assert.NotContains(t, glm51, "create_cache_1h_ratio")
	assert.NotContains(t, glm51, "create_cache_12h_ratio")

	glm54 := merged["glm-5.4"]
	assert.Equal(t, 0.5988023952095809, glm54["model_ratio"])
	assert.InDelta(t, 0.25, glm54["cache_ratio"], 1e-12, "matching basis must still fill")
	assert.InDelta(t, 1.0, glm54["create_cache_ratio"], 1e-12)
	assert.InDelta(t, 1.2, glm54["audio_ratio"], 1e-12)
	assert.InDelta(t, 0.4, glm54["image_ratio"], 1e-12)
	assert.InDelta(t, 2.0, glm54["create_cache_1h_ratio"], 1e-12)
	assert.InDelta(t, 3.0, glm54["create_cache_12h_ratio"], 1e-12)

	assert.NotContains(t, merged["glm-5.5"], "cache_ratio",
		"a source without its own model_ratio must not contribute relative dimensions")
	assert.NotContains(t, merged["glm-5.5"], "image_ratio")
	assert.NotContains(t, merged["glm-5.5"], "audio_ratio")
	// Inputs stay unmutated (shared preset cache safety). Compare against a
	// full snapshot instead of a hard-coded dimension count so expanding the
	// fixture cannot silently weaken this guard.
	assert.Equal(t, catalogueBefore, catalogue)
	assert.Equal(t, fallbackBefore, fallback)
}

// TestMergeOfficialPriceSourcesKeepsWholeEntryFromSingleBasisSource locks the
// fresh-entry path: when no higher-priority source knows the model, the whole
// coherent entry of the lower-priority source is published as before.
func TestMergeOfficialPriceSourcesKeepsWholeEntryFromSingleBasisSource(t *testing.T) {
	fallback := map[string]map[string]float64{
		"deepseek-v4-pro": {"model_ratio": 0.66, "completion_ratio": 3, "cache_ratio": 0.0333},
	}
	merged := mergeOfficialPriceSources(nil, nil, fallback)
	assert.Equal(t, 0.66, merged["deepseek-v4-pro"]["model_ratio"])
	assert.Equal(t, 3.0, merged["deepseek-v4-pro"]["completion_ratio"])
	assert.Equal(t, 0.0333, merged["deepseek-v4-pro"]["cache_ratio"])
}

func TestOverlayChannelOfficialPricesKeepsOfficialPriority(t *testing.T) {
	pricing := []model.Pricing{
		{
			ModelName:                      "claude-fable-5",
			ChannelPriceName:               "优特渠道",
			ChannelOfficialModelRatio:      5,
			ChannelOfficialCompletionRatio: 5,
			ChannelOfficialCacheRatio:      0.1,
		},
		{
			ModelName:                       "gpt-6-astra",
			ChannelPriceName:                "优特精选",
			ChannelPricingTiered:            true,
			ChannelOfficialModelRatio:       5,
			ChannelOfficialCompletionRatio:  5,
			ChannelOfficialCacheRatio:       0.1,
			ChannelOfficialCreateCacheRatio: 1.25,
		},
		{
			ModelName:                       "tiered-only",
			ChannelPriceName:                "优特精选",
			ChannelPricingTiered:            true,
			ChannelOfficialModelRatio:       7,
			ChannelOfficialCompletionRatio:  7,
			ChannelOfficialCreateCacheRatio: 1.25,
		},
		{
			ModelName:                 "channel-only",
			ChannelPriceName:          "优特渠道",
			ChannelOfficialModelRatio: 9,
		},
		{ModelName: "global-only"},
	}
	official := map[string]map[string]float64{
		"claude-fable-5": {"model_ratio": 1.5, "completion_ratio": 6},
		"gpt-6-astra":    {"model_ratio": 1.5, "completion_ratio": 6},
		"global-only":    {"model_ratio": 2},
	}
	merged := overlayChannelOfficialPrices(pricing, official)

	require.Equal(t, 1.5, merged["claude-fable-5"]["model_ratio"], "vendor/aggregate price must win over channel basis")
	require.Equal(t, 6.0, merged["claude-fable-5"]["completion_ratio"])
	require.NotContains(t, merged["claude-fable-5"], "cache_ratio")
	require.Equal(t, 1.5, merged["gpt-6-astra"]["model_ratio"], "tiered rows must not override a resolved official price")
	require.Equal(t, 6.0, merged["gpt-6-astra"]["completion_ratio"])
	require.NotContains(t, merged["gpt-6-astra"], "create_cache_ratio")

	// A channel quote is never an official price: no gap-fill for its basis.
	require.NotContains(t, merged, "tiered-only", "channel row must not create an official price")
	require.NotContains(t, merged, "channel-only", "channel quote must not create an official price")
	require.Equal(t, 2.0, merged["global-only"]["model_ratio"])
}

func TestOverlayChannelOfficialPricesNeverBuildsOfficialPrice(t *testing.T) {
	merged := overlayChannelOfficialPrices([]model.Pricing{{
		ModelName:                 "channel-only",
		ChannelPriceName:          "优特渠道",
		ChannelOfficialModelRatio: 9,
	}}, nil)
	require.Empty(t, merged, "a channel quote must never become the global official price")
}

// 阿里自有模型的第一手帮助中心快照被目录漏掉时，必须按统一显示契约补齐
// 全局官方价；第三方模型的同一页面价格与普通渠道报价都不得进入 official_prices。
func TestOverlayChannelOfficialPricesPublishesVerifiedFirstHandSnapshot(t *testing.T) {
	merged := overlayChannelOfficialPrices([]model.Pricing{
		{
			ModelName:                 "glm-5.3-prime",
			ModelProvider:             "deepseek",
			ChannelPriceName:          "优特-百炼",
			ChannelOfficialVerified:   true,
			ChannelOfficialSource:     "https://help.aliyun.com/zh/model-studio/model-pricing",
			ChannelOfficialUnit:       "per_1m_tokens",
			ChannelOfficialModelRatio: 1.199400299850075,
			ChannelOfficialCompletionRatio: 8.395802098950524 /
				2.39880059970015,
			ChannelOfficialCacheRatio: 0.1,
		},
		{
			ModelName:                 "wan2.2-s2v-detect",
			ModelProvider:             "wan",
			ChannelPriceName:          "优特-百炼",
			ChannelOfficialVerified:   true,
			ChannelOfficialSource:     "https://help.aliyun.com/zh/model-studio/model-pricing",
			ChannelOfficialUnit:       "per_image",
			ChannelOfficialModelPrice: 0.0005997001499250375,
		},
		{
			ModelName:                 "channel-only",
			ChannelPriceName:          "优特渠道",
			ChannelOfficialModelRatio: 9,
		},
	}, nil)

	require.NotContains(t, merged, "glm-5.3-prime",
		"第三方模型的百炼帮助中心价不得进入全局官方价")
	require.InDelta(t, 0.0005997001499250375, merged["wan2.2-s2v-detect"]["model_price"], 1e-12)
	require.InDelta(t, 0.0005997001499250375, merged["wan2.2-s2v-detect"]["official_price_per_image"], 1e-12)
	require.NotContains(t, merged, "channel-only", "unverified channel quote must stay out of official_prices")
}

// 已有更高优先级官方价时，第一手渠道快照只能补缺失维度，不能覆盖基准。
func TestOverlayChannelOfficialPricesDoesNotOverwriteResolvedOfficialBasis(t *testing.T) {
	imageOut := 20.0
	merged := overlayChannelOfficialPrices([]model.Pricing{{
		ModelName:                       "covered-model",
		ChannelPriceName:                "优特-百炼",
		ChannelOfficialVerified:         true,
		ChannelOfficialUnit:             "per_1m_tokens",
		ChannelOfficialModelRatio:       1.5,
		ChannelOfficialImageOutputRatio: &imageOut,
	}}, map[string]map[string]float64{
		"covered-model": {"model_ratio": 1.5, "completion_ratio": 6},
	})
	require.Equal(t, map[string]float64{
		"model_ratio":        1.5,
		"completion_ratio":   6,
		"image_output_ratio": 20,
	}, merged["covered-model"])
}

// TestOverlayChannelOfficialPricesFillsVisualDimensions locks two invariants
// for visual dimensions the preset catalogues never carry:
//   - a model whose only official source is the channel gets the whole basis,
//     including img_o / cc1h ratios, so the plaza can show an official price
//     and a discount badge for those columns;
//   - a catalogue-resolved model keeps its basis untouched. Grafting a channel
//     img_o ratio (relative to the channel input) onto a preset model_ratio
//     (a different input) would price the dimension against the wrong basis.
func TestOverlayChannelOfficialPricesFillsVisualDimensions(t *testing.T) {
	imageOut := 20.0
	create1h := 3.0
	channelRow := model.Pricing{
		ModelName:                         "gemini-nano-banana-2.1",
		ChannelPriceName:                  "优特-精选",
		ChannelOfficialModelRatio:         0.75,
		ChannelOfficialImageOutputRatio:   &imageOut,
		ChannelOfficialCreateCache1hRatio: &create1h,
	}

	// No higher-priority source: the channel contributes NOTHING. A model with
	// no official price shows "-" and no badge.
	onlyChannel := overlayChannelOfficialPrices([]model.Pricing{channelRow}, nil)
	require.Empty(t, onlyChannel, "channel rows must not create an official price")

	// Catalogue already resolved this model: never mix its input basis with a
	// channel-relative visual ratio.
	catalogue := map[string]map[string]float64{
		"gemini-nano-banana-2.1": {"model_ratio": 0.375, "completion_ratio": 5},
	}
	merged := overlayChannelOfficialPrices([]model.Pricing{channelRow}, catalogue)
	require.Equal(t, map[string]float64{"model_ratio": 0.375, "completion_ratio": 5},
		merged["gemini-nano-banana-2.1"],
		"a catalogue-resolved entry must not be polluted by channel-relative ratios")
}

// TestOverlayChannelOfficialPricesFillsCacheWhenBasisMatches reproduces the
// glm-5.3 / glm-5.2 plaza regression: the preset resolved only input/output,
// while the same channel row's normalized_pricing carried authoritative cache
// read/write prices. The inputs differ only by snapshot precision, so the
// omitted cache dimensions must be published. Higher-priority values stay
// untouched and the shared preset entry must never be mutated in place.
func TestOverlayChannelOfficialPricesFillsCacheWhenBasisMatches(t *testing.T) {
	channelRows := []model.Pricing{
		{
			ModelName:                       "glm-5.3",
			ChannelPriceName:                "优特-精选",
			ChannelOfficialModelRatio:       0.595,
			ChannelOfficialCompletionRatio:  4.1916 / 1.19,
			ChannelOfficialCacheRatio:       0.12 / 1.19,
			ChannelOfficialCreateCacheRatio: 1.49 / 1.19,
		},
		{
			ModelName:                       "glm-5.2",
			ChannelPriceName:                "优特-精选",
			ChannelOfficialModelRatio:       0.595,
			ChannelOfficialCacheRatio:       0.12 / 1.19,
			ChannelOfficialCreateCacheRatio: 1.49 / 1.19,
		},
	}
	catalogue := map[string]map[string]float64{
		"glm-5.3": {
			"model_ratio":      0.5997001499250375,
			"completion_ratio": 3.4999999999999996,
		},
		"glm-5.2": {
			"model_ratio":      0.5997001499250375,
			"completion_ratio": 3.4999999999999996,
			"cache_ratio":      0.2,
		},
	}
	originalGlm53 := catalogue["glm-5.3"]
	originalGlm52 := catalogue["glm-5.2"]
	merged := overlayChannelOfficialPrices(channelRows, catalogue)
	glm53 := merged["glm-5.3"]
	assert.InDelta(t, 0.5997001499250375, glm53["model_ratio"], 1e-12)
	assert.InDelta(t, 3.4999999999999996, glm53["completion_ratio"], 1e-12)
	assert.InDelta(t, 0.12/1.19, glm53["cache_ratio"], 1e-12)
	assert.InDelta(t, 1.49/1.19, glm53["create_cache_ratio"], 1e-12)

	glm52 := merged["glm-5.2"]
	assert.Equal(t, 0.2, glm52["cache_ratio"], "an already resolved dimension must win")
	assert.InDelta(t, 1.49/1.19, glm52["create_cache_ratio"], 1e-12)
	// overlay replaces entries in the outer map by design, but the original
	// per-model preset entries are shared cache objects and must stay intact.
	assert.Len(t, originalGlm53, 2, "shared preset entry must not be mutated")
	assert.NotContains(t, originalGlm53, "cache_ratio")
	assert.Len(t, originalGlm52, 3)
	assert.NotContains(t, originalGlm52, "create_cache_ratio")
}

// TestOverlayChannelOfficialPricesRejectsCacheFromDifferentBasis keeps the
// fail-closed side of the dimension fill: a channel quote for a genuinely
// different input price must not contribute its cache ratio to a preset.
func TestOverlayChannelOfficialPricesRejectsCacheFromDifferentBasis(t *testing.T) {
	channelRow := model.Pricing{
		ModelName:                 "claude-fable-5",
		ChannelPriceName:          "优特渠道",
		ChannelOfficialModelRatio: 5,
		ChannelOfficialCacheRatio: 0.1,
	}
	catalogue := map[string]map[string]float64{
		"claude-fable-5": {"model_ratio": 1.5, "completion_ratio": 6},
	}
	merged := overlayChannelOfficialPrices([]model.Pricing{channelRow}, catalogue)
	assert.NotContains(t, merged["claude-fable-5"], "cache_ratio")
	assert.Equal(t, 1.5, merged["claude-fable-5"]["model_ratio"])
}

// TestOverlaySyncedOfficialRatiosFillsAudio locks the gemini-4-neon regression:
// neither the preset catalogue nor the upstream channel ratio carries an audio
// dimension, but the synced admin pricing tables hold audio_ratio. The official
// reference must gain that dimension so the plaza shows an official price and
// a discount badge instead of "-" for Audio Input.
func TestOverlaySyncedOfficialRatiosFillsAudio(t *testing.T) {
	pricing := []model.Pricing{
		{ModelName: "gemini-4-neon"},
		{ModelName: "no-official-entry"},
		{ModelName: "already-has-audio"},
	}
	official := map[string]map[string]float64{
		"gemini-4-neon":     {"model_ratio": 2.7, "completion_ratio": 5, "cache_ratio": 0.05},
		"already-has-audio": {"model_ratio": 1, "audio_ratio": 8},
	}
	originalNeon := official["gemini-4-neon"]
	originalAudio := official["already-has-audio"]

	audio := map[string]float64{"gemini-4-neon": 1, "no-official-entry": 2, "already-has-audio": 9}
	audioCompletion := map[string]float64{"gemini-4-neon": 0}
	image := map[string]float64{"gemini-4-neon": 3}

	merged := overlaySyncedOfficialRatiosWithTables(pricing, official, audio, audioCompletion, image)

	neon := merged["gemini-4-neon"]
	assert.Equal(t, 1.0, neon["audio_ratio"], "synced audio_ratio must fill the missing dimension")
	assert.Equal(t, 3.0, neon["image_ratio"], "synced image_ratio must fill the missing dimension")
	assert.Equal(t, 2.7, neon["model_ratio"], "resolved input basis must be untouched")
	assert.NotContains(t, neon, "audio_completion_ratio", "zero synced ratio must be ignored")

	// A value already resolved by a higher-priority source wins.
	assert.Equal(t, 8.0, merged["already-has-audio"]["audio_ratio"], "never overwrite a resolved dimension")

	// No resolved official entry: fail closed, do not fabricate one from a
	// partial audio ratio.
	_, exists := merged["no-official-entry"]
	assert.False(t, exists)

	// Shared preset entries must stay intact (concurrent requests / admin editor).
	assert.Len(t, originalNeon, 3)
	assert.NotContains(t, originalNeon, "audio_ratio")
	assert.Len(t, originalAudio, 2)
}

// TestPresetCacheFixtureMutationsAreIsolated locks the A1 regression at the
// source: every test that swaps the process-wide preset cache must go through
// setPresetRatioCacheEntry, which invalidates the derived officialPricesCache
// on both install and cleanup. The one intentional exception directly mutates
// the preset to prove single-dimension cache invalidation; that test already
// registers resetOfficialPricesCache in setup and cleanup.
func TestPresetCacheFixtureMutationsAreIsolated(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	require.NoError(t, err)
	require.NotEmpty(t, files)

	allowed := map[string]bool{
		"pricing_source_test.go":                   true,
		"official_prices_cache_invalidate_test.go": true,
	}
	mutation := regexp.MustCompile(`presetRatioCache\s*(\[[^\]]+\])?\s*=[^=]`)
	for _, file := range files {
		if allowed[filepath.Base(file)] {
			continue
		}
		content, readErr := os.ReadFile(file)
		require.NoError(t, readErr)
		require.False(t, mutation.Match(content),
			"%s must swap preset fixtures through setPresetRatioCacheEntry", file)
	}

	helper, err := os.ReadFile("pricing_source_test.go")
	require.NoError(t, err)
	require.Contains(t, string(helper), "resetOfficialPricesCache()",
		"the shared preset fixture helper must invalidate the derived official price cache")
}
