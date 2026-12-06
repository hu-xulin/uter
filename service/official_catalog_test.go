package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

func TestOfficialCatalogDisplayUsesSingleMergeContract(t *testing.T) {
	inputs := OfficialCatalogInputs{
		VendorOfficial: map[string]map[string]float64{
			"m": {"model_ratio": 1, "completion_ratio": 2},
		},
		AggregatedOfficial: map[string]map[string]float64{
			"m": {"model_ratio": 9, "cache_ratio": 0.1},
			"n": {"model_ratio": 2},
		},
		PresetReference: map[string]map[string]float64{
			"m": {"model_ratio": 1, "audio_ratio": 3},
		},
		ChannelOfficial: map[string]map[string]float64{
			"q": {"model_ratio": 5},
		},
		PresetFallback: map[string]map[string]float64{
			"n": {"model_ratio": 2, "image_ratio": 6},
		},
	}

	catalog := ResolveOfficialCatalogWithInputs("models.dev", OfficialDisplay, inputs)
	require.Equal(t, 1.0, catalog.Prices["m"]["model_ratio"])
	require.Equal(t, 2.0, catalog.Prices["m"]["completion_ratio"])
	require.Equal(t, 3.0, catalog.Prices["m"]["audio_ratio"])
	assert.NotContains(t, catalog.Prices["m"], "cache_ratio", "不同基准的来源不得跨来源拼维度")
	require.Equal(t, 6.0, catalog.Prices["n"]["image_ratio"])
	require.Equal(t, 5.0, catalog.Prices["q"]["model_ratio"])
}

func TestOfficialCatalogAuthoritativeIsFreshOnlyWholeRowFirstWins(t *testing.T) {
	vendorPrices := map[string]map[string]float64{
		"m": {"model_ratio": 1, "completion_ratio": 2},
	}
	aggregatePrices := map[string]map[string]float64{
		"m": {"model_ratio": 1, "completion_ratio": 9, "cache_ratio": 0.1},
	}
	installOfficialReferenceCacheForTest(t, &vendorOfficialCache, vendorOfficialSources[0], vendorPrices, time.Now(), model.OfficialReferenceVendorPage)
	installOfficialReferenceCacheForTest(t, &aggregatedOfficialCache, aggregatedPricingSources[0], aggregatePrices, time.Now(), model.OfficialReferenceAggregate)

	catalog := ResolveOfficialCatalog("models.dev", OfficialAuthoritative)
	require.Equal(t, 1.0, catalog.Prices["m"]["model_ratio"])
	require.Equal(t, 2.0, catalog.Prices["m"]["completion_ratio"])
	assert.NotContains(t, catalog.Prices["m"], "cache_ratio", "权威档不得从低优先级来源补维度")
}

func TestOfficialCatalogAuthoritativeRejectsStaleCache(t *testing.T) {
	prices := map[string]map[string]float64{
		"m": {"model_ratio": 1, "completion_ratio": 2},
	}
	installOfficialReferenceCacheForTest(t, &vendorOfficialCache, vendorOfficialSources[0], prices, time.Now().Add(-time.Hour), model.OfficialReferenceVendorPage)
	installOfficialReferenceCacheForTest(t, &aggregatedOfficialCache, aggregatedPricingSources[0], nil, time.Now().Add(-time.Hour), model.OfficialReferenceAggregate)

	catalog := ResolveOfficialCatalog("models.dev", OfficialAuthoritative)
	assert.Empty(t, catalog.Prices)
	assert.Empty(t, catalog.Provenance)
}

func TestOfficialCatalogLookupUsesSharedNameCandidates(t *testing.T) {
	catalog := ResolveOfficialCatalogWithInputs("models.dev", OfficialDisplay, OfficialCatalogInputs{
		VendorOfficial: map[string]map[string]float64{
			"claude-haiku-4-5": {"model_ratio": 1, "completion_ratio": 2},
		},
	})

	entry, ok := catalog.Lookup("cmaas-claude-haiku-4-5-20251001")
	require.True(t, ok)
	assert.Equal(t, 1.0, entry["model_ratio"])
}

func TestOfficialCatalogVersionTracksOfficialInputsOnly(t *testing.T) {
	inputs := OfficialCatalogInputs{
		VendorOfficial: map[string]map[string]float64{
			"m": {"model_ratio": 1, "completion_ratio": 2},
		},
	}
	first := ResolveOfficialCatalogWithInputs("models.dev", OfficialDisplay, inputs)
	again := ResolveOfficialCatalogWithInputs("models.dev", OfficialDisplay, inputs)
	assert.Equal(t, first.Version, again.Version)

	inputs.VendorOfficial = map[string]map[string]float64{
		"m": {"model_ratio": 1.5, "completion_ratio": 2},
	}
	changed := ResolveOfficialCatalogWithInputs("models.dev", OfficialDisplay, inputs)
	assert.NotEqual(t, first.Version, changed.Version)
}
