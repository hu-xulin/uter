package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// TestOfficialCatalogVersionDotDashAlias locks the root cause of
// `deepseek-v4-1-flash-260910` having no vendor official price: the vendor page
// publishes `deepseek-v4.1-flash` (dot) while the upstream gateway publishes
// `deepseek-v4-1-flash-260910` (dash + date). The single name-candidate rule
// must bridge both spellings so every consumer (write path, provenance, display
// and batch pricing) resolves the same authoritative entry.
func TestOfficialCatalogVersionDotDashAlias(t *testing.T) {
	for _, name := range []string{
		"deepseek-v4-1-flash-260910",
		"deepseek-v4-1-flash-261017",
		"deepseek-v4-1-flash",
	} {
		candidates := OfficialCatalogReferenceCandidates(name)
		assert.Contains(t, candidates, "deepseek-v4.1-flash",
			"dash version must resolve the dot-spelled vendor alias for %s", name)
	}
	// Reverse direction also resolves: a dot-spelled upstream name must find a
	// dash-spelled reference entry. Kept symmetric so the rule is source-agnostic.
	assert.Contains(t, OfficialCatalogReferenceCandidates("deepseek-v4.1-flash"),
		"deepseek-v4-1-flash")
}

// TestAuthoritativeOfficialReferenceUsesSharedCandidates guards that the write
// path (official price identity) and provenance use the SAME candidate rule as
// the display catalog. Before the fix they used a two-key loop that skipped
// date suffixes and dot/dash variants, so v4-1-flash never resolved.
func TestAuthoritativeOfficialReferenceUsesSharedCandidates(t *testing.T) {
	refs := map[string]map[string]float64{
		"deepseek-v4.1-flash": {
			"official_price_input_per_1m":  0.3,
			"official_price_output_per_1m": 1.2,
			"model_ratio":                  0.15,
			"completion_ratio":             4.0,
		},
	}
	entry, ok := authoritativeOfficialReference("deepseek-v4-1-flash-260910", refs)
	require.True(t, ok, "write-path lookup must resolve the dot-spelled vendor alias")
	require.InDelta(t, 0.3, entry["official_price_input_per_1m"], 1e-9)
}

// TestApplyAuthoritativeOfficialReferenceResolvesDeepSeekV41Flash is the exact
// write-path regression: a `deepseek-v4-1-flash-260910` upstream row must get a
// real vendor official tier (not "expression only") from the vendor's
// `deepseek-v4.1-flash` row, with vendor-page identity preserved.
func TestApplyAuthoritativeOfficialReferenceResolvesDeepSeekV41Flash(t *testing.T) {
	entry := map[string]float64{
		"official_price_input_per_1m":      0.3,
		"official_price_output_per_1m":     1.2,
		"official_price_cache_read_per_1m": 0.006,
		"model_ratio":                      0.15,
		"completion_ratio":                 4.0,
		"cache_ratio":                      0.02,
	}
	refs := map[string]map[string]float64{"deepseek-v4.1-flash": entry}
	prov := model.OfficialReferenceProvenance{
		Origin:          model.OfficialReferenceVendorPage,
		SourceURL:       "https://api-docs.deepseek.com/quick_start/pricing",
		AbsoluteAmounts: true,
		ContentHash:     "deepseek-pricing-sha256",
		FetchedAt:       time.Now().Unix(),
	}
	refsSnap := officialReferenceSnapshot{
		prices: refs,
		refs:   map[string]model.OfficialReferenceProvenance{"deepseek-v4.1-flash": prov},
	}
	view := &model.ChannelOfficialPricing{}
	resolvedProv := refsSnap.provenance("deepseek-v4-1-flash-260910")
	applied := applyAuthoritativeOfficialReference(view, "deepseek-v4-1-flash-260910", refs, resolvedProv)
	require.True(t, applied, "upstream v4-1-flash must receive the vendor official tier")
	require.Len(t, view.Tiers, 1, "official tier must be written, not left expression-only")
	require.Equal(t, "OFFICIAL_LIST", view.PriceKind, "vendor page absolute amounts keep official-list identity")
	require.InDelta(t, 0.3, view.Tiers[0].InputPerMillionUSD.Float64(), 1e-9)
}

func TestOfficialProvenanceUsesSharedCandidates(t *testing.T) {
	prov := model.OfficialReferenceProvenance{
		Origin:          model.OfficialReferenceVendorPage,
		SourceURL:       "https://api-docs.deepseek.com/quick_start/pricing",
		AbsoluteAmounts: true,
		ContentHash:     "deepseek-pricing-sha256",
		FetchedAt:       time.Now().Unix(),
	}
	snap := officialReferenceSnapshot{
		prices: map[string]map[string]float64{"deepseek-v4.1-flash": {"model_ratio": 0.15}},
		refs:   map[string]model.OfficialReferenceProvenance{"deepseek-v4.1-flash": prov},
	}
	got := snap.provenance("deepseek-v4-1-flash-260910")
	require.NotNil(t, got, "provenance must follow the same alias rule as the price lookup")
	assert.True(t, got.IsVendorPage())
	assert.Equal(t, prov.SourceURL, got.SourceURL)
}

// TestOfficialCatalogLookupResolvesDeepSeekV41Flash verifies the end-to-end
// catalog path used by display/comparison resolves the same authoritative row.
func TestOfficialCatalogLookupResolvesDeepSeekV41Flash(t *testing.T) {
	prices := map[string]map[string]float64{
		"deepseek-v4.1-flash": {
			"official_price_input_per_1m":  0.3,
			"official_price_output_per_1m": 1.2,
			"model_ratio":                  0.15,
			"completion_ratio":             4.0,
		},
	}
	installOfficialReferenceCacheForTest(t, &vendorOfficialCache,
		vendorOfficialSources[0], prices, time.Now(), model.OfficialReferenceVendorPage)
	catalog := ResolveOfficialCatalog("", OfficialAuthoritative)
	entry, ok := catalog.Lookup("deepseek-v4-1-flash-260910")
	require.True(t, ok, "catalog lookup must resolve v4-1-flash to the vendor v4.1-flash row")
	require.InDelta(t, 0.3, entry["official_price_input_per_1m"], 1e-9)
}
