package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func baselineEntry(name string, ratio float64) ModelPricingEntry {
	return ModelPricingEntry{
		ModelName: name,
		ModelPricingDescription: ModelPricingDescription{
			Effective: PricingValues{"ModelRatio": ratio},
		},
	}
}

func baselineRatioEntry(name string, effective PricingValues) ModelPricingEntry {
	return ModelPricingEntry{
		ModelName:               name,
		ModelPricingDescription: ModelPricingDescription{Effective: effective},
	}
}

// baselineExprEntry is a built-in billing-expression row: the authoritative
// representation of a built-in price, unlike the legacy ratio tables.
func baselineExprEntry(name, expr string) ModelPricingEntry {
	return baselineRatioEntry(name, PricingValues{
		"billing_setting.billing_mode": "tiered_expr",
		"billing_setting.billing_expr": expr,
	})
}

func TestBuildBaselineAliasConflictsDetectsCacheOnlyDisagreement(t *testing.T) {
	// claude-haiku-5-5 real case: the alias group agrees on input/output but a
	// legacy ratio alias approximates the cache-read price as the input price.
	entries := []ModelPricingEntry{
		baselineRatioEntry("Claude Haiku 5-5", PricingValues{
			"ModelRatio": 0.05, "CompletionRatio": 5.0, "CacheRatio": 1.0, "CreateCacheRatio": 1.25,
		}),
		baselineExprEntry("claude-haiku-5-5",
			"tier(\"0_100k\", p * 0.1 + cr * 0.01 + cc * 0.125 + c * 0.5)"),
	}

	baseline, conflicts, restored := BuildBaselineWithAliasResolution(entries, nil)
	require.Len(t, conflicts, 1, "cache prices are part of the cross-check baseline")
	require.Len(t, conflicts[0].Candidates, 2)
	require.Equal(t, "claude:haiku:5:5", conflicts[0].NormalizedName)

	// The unique built-in expression row is authoritative for the whole group,
	// so the group keeps a baseline instead of being dropped as ambiguous.
	require.Len(t, restored, 1)
	require.Equal(t, "builtin_expression", restored[0].Resolution)
	require.Equal(t, "claude-haiku-5-5", restored[0].ModelName)
	row, ok := baseline["claude:haiku:5:5"]
	require.True(t, ok)
	require.InDelta(t, 0.01, row.Cache, 1e-9)
	require.InDelta(t, 0.125, row.CreateCache, 1e-9)

	// An explicit operator whitelist still outranks the heuristic.
	baseline, _, restored = BuildBaselineWithAliasResolution(entries, map[string]string{
		"claude:haiku:5:5": "Claude Haiku 5-5",
	})
	require.Len(t, restored, 1)
	require.Equal(t, "whitelist", restored[0].Resolution)
	require.InDelta(t, 0.1, baseline["claude:haiku:5:5"].Cache, 1e-9)
}

func TestBuildBaselineAliasConflictsExportsStructuredCandidates(t *testing.T) {
	conflicts := BuildBaselineAliasConflicts([]ModelPricingEntry{
		baselineEntry("DeepSeek-V4-1-Flash-fast", 0.125),
		baselineEntry("DeepSeek-V4-1-Flash-Fast", 0.3),
		baselineEntry("stable-model", 1),
	})
	require.Len(t, conflicts, 1, "only the disagreeing normalized alias group is a conflict")
	require.Equal(t, "deepseek:v4:1:flash:fast", conflicts[0].NormalizedName)
	require.Len(t, conflicts[0].Candidates, 2)
	names := map[string]float64{}
	for _, candidate := range conflicts[0].Candidates {
		names[candidate.ModelName] = candidate.Input
	}
	require.InDelta(t, 0.25, names["DeepSeek-V4-1-Flash-fast"], 1e-9)
	require.InDelta(t, 0.6, names["DeepSeek-V4-1-Flash-Fast"], 1e-9)
}

func TestBuildBaselineWithAliasResolutionPrefersExactThenWhitelist(t *testing.T) {
	entries := []ModelPricingEntry{
		baselineEntry("DeepSeek-V4-1-Flash-fast", 0.125),
		baselineEntry("DeepSeek-V4-1-Flash-Fast", 0.3),
	}

	// Without a resolution the conflicting group stays out of the baseline.
	baseline, conflicts, restored := BuildBaselineWithAliasResolution(entries, nil)
	require.Empty(t, baseline)
	require.Len(t, conflicts, 1)
	require.Len(t, restored, 1, "the skip itself must be auditable")
	require.Equal(t, "skipped", restored[0].Resolution)

	// A whitelist entry naming an exact model ID recovers the group.
	baseline, _, restored = BuildBaselineWithAliasResolution(entries, map[string]string{
		"deepseek:v4:1:flash:fast": "DeepSeek-V4-1-Flash-Fast",
	})
	require.Len(t, restored, 1)
	require.Equal(t, "whitelist", restored[0].Resolution)
	row, ok := baseline["deepseek:v4:1:flash:fast"]
	require.True(t, ok)
	require.InDelta(t, 0.6, row.Input, 1e-9)
}

func TestBuildBaselineWithAliasResolutionSkipsUnknownWhitelist(t *testing.T) {
	entries := []ModelPricingEntry{
		baselineEntry("Model-A", 1),
		baselineEntry("model-a", 2),
	}
	baseline, conflicts, restored := BuildBaselineWithAliasResolution(entries, map[string]string{
		"model:a": "not-a-real-entry",
	})
	require.Empty(t, baseline, "an unresolved whitelist entry must stay fail-closed")
	require.Len(t, conflicts, 1)
	require.Len(t, restored, 1)
	require.Equal(t, "skipped", restored[0].Resolution)
}
