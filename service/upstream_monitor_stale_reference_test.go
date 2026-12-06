package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

func installOfficialReferenceCacheForTest(
	t *testing.T,
	target **officialReferenceCache,
	source officialPricingSource,
	prices map[string]map[string]float64,
	fetchedAt time.Time,
	origin model.OfficialReferenceOrigin,
) {
	t.Helper()
	require.NotEmpty(t, source.id)
	previous := *target
	replacement := &officialReferenceCache{
		entries:    map[string]officialReferenceCacheEntry{},
		refreshing: map[string]bool{},
		origin:     origin,
	}
	if prices != nil {
		replacement.entries[officialSourceKey(source)] = officialReferenceCacheEntry{
			fetchedAt: fetchedAt,
			prices:    prices,
			refs:      map[string]model.OfficialReferenceProvenance{},
		}
	}
	*target = replacement
	t.Cleanup(func() { *target = previous })
}

func installProbeReferenceForTest(
	t *testing.T,
	prices map[string]map[string]float64,
	fetchedAt time.Time,
) {
	t.Helper()
	require.NotEmpty(t, vendorOfficialSources)
	require.NotEmpty(t, aggregatedPricingSources)
	installOfficialReferenceCacheForTest(t, &vendorOfficialCache, vendorOfficialSources[0], prices, fetchedAt, model.OfficialReferenceVendorPage)
	installOfficialReferenceCacheForTest(t, &aggregatedOfficialCache, aggregatedPricingSources[0], nil, fetchedAt, model.OfficialReferenceAggregate)
}

func probeBudgetForKnownModelTest(modelName string) UpstreamProbeConfig {
	base := probeAuthorizationForTask(&model.UpstreamMonitorTask{})
	auth := modelAuthorizationForProbe(base, modelName, 1)
	return UpstreamProbeConfig{
		Model:             modelName,
		UpstreamModel:     modelName,
		ChannelID:         0,
		Depth:             UpstreamDepthStandard,
		CostAuthorization: auth,
	}
}

func TestMonitorReferenceAcceptsStaleLastKnownGoodAndKeepsFreshOnlyPathStrict(t *testing.T) {
	modelName := "claude-haiku-4-5-20251001"
	prices := map[string]map[string]float64{
		modelName: {"model_ratio": 0.5, "completion_ratio": 5},
	}
	installProbeReferenceForTest(t, prices, time.Now().Add(-time.Hour))

	entry := snapshotMonitorProbeReference(modelName)
	require.NotNil(t, entry)
	assert.Equal(t, 0.5, entry["model_ratio"])

	price, known, incomplete := monitorProbePriceForModel(modelName)
	assert.True(t, known)
	assert.False(t, incomplete)
	assert.InDelta(t, 0.000001, price.inputUSDPerToken, 0.0000000001)

	// 自动定价/理论配额仍走 FRESH-only，不得因本修复放宽。
	assert.Empty(t, snapshotOfficialReferences(vendorOfficialSources, vendorOfficialCache))

	_, allowed := probePromptBudget(probeBudgetForKnownModelTest(modelName), upstreamProbePromptChatCombined, probeBudgetChatStandard)
	assert.True(t, allowed)
}

func TestMonitorReferenceRejectsExpiredCache(t *testing.T) {
	modelName := "claude-haiku-4-5-20251001"
	prices := map[string]map[string]float64{
		modelName: {"model_ratio": 0.5, "completion_ratio": 5},
	}
	installProbeReferenceForTest(t, prices, time.Now().Add(-officialPricingHardExpiry-time.Hour))

	assert.Empty(t, snapshotMonitorProbeReference(modelName))
	_, known, incomplete := monitorProbePriceForModel(modelName)
	assert.False(t, known)
	assert.False(t, incomplete)
	budget, allowed := probePromptBudget(probeBudgetForKnownModelTest(modelName), upstreamProbePromptChatCombined, probeBudgetChatStandard)
	assert.True(t, allowed, "方案 B：硬过期价格未知但累计预算有效时仍可轻量探测")
	assert.Equal(t, probeBudgetChatStandard, budget)
}

func TestMonitorReferenceRejectsDimensionIncompleteStalePrice(t *testing.T) {
	modelName := "claude-haiku-4-5-20251001"
	cases := []struct {
		name   string
		entry  map[string]float64
		known  bool
		partly bool
	}{
		{
			name:   "missing completion ratio",
			entry:  map[string]float64{"model_ratio": 0.5},
			known:  false,
			partly: true,
		},
		{
			name:   "non-positive input ratio",
			entry:  map[string]float64{"model_ratio": 0, "completion_ratio": 5},
			known:  false,
			partly: true,
		},
		{
			name:   "non-positive completion ratio",
			entry:  map[string]float64{"model_ratio": 0.5, "completion_ratio": 0},
			known:  false,
			partly: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			installProbeReferenceForTest(t, map[string]map[string]float64{modelName: tc.entry}, time.Now().Add(-time.Hour))
			_, known, incomplete := monitorProbePriceForModel(modelName)
			assert.Equal(t, tc.known, known)
			assert.Equal(t, tc.partly, incomplete)
			_, allowed := probePromptBudget(probeBudgetForKnownModelTest(modelName), upstreamProbePromptChatCombined, probeBudgetChatStandard)
			assert.False(t, allowed)
		})
	}
}
