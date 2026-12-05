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
package service

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// loadFullBailianCatalog loads the real channel-1302 catalog snapshot captured
// from the live upstream (280 models, 221 with prices, 63 multi-tier). It is
// the authority for "test every Bailian model" — never a hand-picked subset.
func loadFullBailianCatalog(t *testing.T) *BailianCatalog {
	t.Helper()
	raw, err := os.ReadFile("testdata/bailian-catalog-full-1302.json")
	require.NoError(t, err, "full Bailian catalog fixture must exist")
	var catalog BailianCatalog
	require.NoError(t, json.Unmarshal(raw, &catalog))
	require.GreaterOrEqual(t, len(catalog.Models), 200,
		"fixture must contain the full 200+ Bailian catalog, not a sample")
	return &catalog
}

func fullBailianModelNames(catalog *BailianCatalog) []string {
	names := make([]string, 0, len(catalog.Models))
	for _, item := range catalog.Models {
		names = append(names, item.Model)
	}
	return names
}

// TestBailianFullCatalogGeneratesPricingForEveryModel proves all 280 catalog
// models are processed through the real pricing pipeline, not just the 8 that
// happened to be selected in a UI test. Every record must carry valid
// normalized official pricing.
func TestBailianFullCatalogGeneratesPricingForEveryModel(t *testing.T) {
	catalog := loadFullBailianCatalog(t)
	catalog.Region = BailianRegionBeijing

	names := fullBailianModelNames(catalog)
	require.Len(t, names, len(catalog.Models))

	records := BailianPricingRecords(catalog, names)
	require.NotEmpty(t, records)

	priced := 0
	for _, item := range catalog.Models {
		for _, r := range item.Prices {
			if len(r.Prices) > 0 {
				priced++
				break
			}
		}
	}
	require.GreaterOrEqual(t, priced, 200)

	withNormalized := 0
	for _, rec := range records {
		var view model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(rec.NormalizedPricing, &view),
			"model %s normalized pricing must be valid JSON", rec.ModelName)
		require.NotEmpty(t, view.PriceKind, "model %s must have a price kind", rec.ModelName)
		withNormalized++
	}
	require.Equal(t, len(records), withNormalized)
	require.GreaterOrEqual(t, len(records), 200,
		"pricing pipeline must cover 200+ models, got %d", len(records))

	t.Logf("full catalog: models=%d priced=%d records=%d", len(catalog.Models), priced, len(records))
}

// TestBailianFullCatalogBatchHalfPriceScalesEveryTier is the end-to-end
// regression for the operator rule "official price x0.5". For EVERY model in
// the full catalog with a derived sale price, applying the batch multiply rule
// must scale every price coefficient to exactly 0.5x. Multi-tier video/image
// rows are the key cases: no tier may be left at the original price.
func TestBailianFullCatalogBatchHalfPriceScalesEveryTier(t *testing.T) {
	catalog := loadFullBailianCatalog(t)
	catalog.Region = BailianRegionBeijing
	names := fullBailianModelNames(catalog)
	records := BailianPricingRecords(catalog, names)
	require.GreaterOrEqual(t, len(records), 200)

	const factor = 0.5
	factorOK, ok := batchExpressionFactor(BatchPricingModeMultiply, factor)
	require.True(t, ok)

	var withSale, exprScaled, flatScaled, multiTier int
	noSale := 0
	for _, rec := range records {
		var view model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(rec.NormalizedPricing, &view))

		// The derived sale JSON equals the official price now that the default
		// markup has been removed globally.
		saleRaw := bailianInternalPricing(view)
		if saleRaw == "" {
			noSale++ // review-only rows fail closed by design
			continue
		}
		var internal model.ChannelInternalPricing
		require.NoError(t, common.UnmarshalJsonStr(saleRaw, &internal),
			"model %s derived sale JSON must be valid", rec.ModelName)
		withSale++

		if internal.Mode == model.ChannelPricingModeTieredExpr && strings.TrimSpace(internal.BillingExpr) != "" {
			// Multi-tier / time-of-use rows: scale every coefficient in place.
			require.True(t, NormalizeUpstreamExpression(internal.BillingExpr).Executable,
				"model %s derived expression must be executable", rec.ModelName)
			scaledExpr, scaledOK := scaleBatchExpression(internal.BillingExpr, factorOK)
			require.True(t, scaledOK, "model %s expression must be scalable", rec.ModelName)
			require.True(t, NormalizeUpstreamExpression(scaledExpr).Executable,
				"model %s scaled expression must stay executable", rec.ModelName)
			assertAllCoefficientsHalved(t, rec.ModelName, internal.BillingExpr, scaledExpr)
			exprScaled++
			if strings.Count(internal.BillingExpr, "?") > 0 || strings.Count(internal.BillingExpr, "tier(") > 1 {
				multiTier++
			}
			continue
		}

		// Flat-price rows (per_1m_token / per_call / per_second): scale each
		// Money dimension through the same applyBatchRule the batch feature uses.
		assertFlatPriceHalved(t, rec.ModelName, &internal, factorOK)
		flatScaled++
	}

	require.GreaterOrEqual(t, withSale, 150,
		"at least 150 models should produce a derived sale price")
	require.GreaterOrEqual(t, exprScaled+flatScaled, 150,
		"batch x0.5 must scale the vast majority of priced models")
	require.GreaterOrEqual(t, multiTier, 40,
		"the full catalog must exercise 40+ multi-tier expression models")

	t.Logf("batch x0.5: withSale=%d exprScaled=%d flatScaled=%d multiTier=%d noSale=%d",
		withSale, exprScaled, flatScaled, multiTier, noSale)
}

// assertFlatPriceHalved checks that applying the x0.5 multiply rule to every
// non-nil Money dimension yields exactly half the original value.
func assertFlatPriceHalved(t *testing.T, modelName string, internal *model.ChannelInternalPricing, factor float64) {
	t.Helper()
	dims := map[string]**model.Money{
		"input": &internal.InputUSDPerMillion, "output": &internal.OutputUSDPerMillion,
		"cache": &internal.CacheUSDPerMillion, "create_cache": &internal.CreateCacheUSDPerMillion,
		"per_call": &internal.PerCallUSD, "per_second": &internal.PerSecondUSD,
		"per_minute": &internal.PerMinuteUSD,
	}
	for i := range internal.Tiers {
		tier := &internal.Tiers[i]
		dims["tier"+strconv.Itoa(i)+"_input"] = &tier.InputUSDPerMillion
		dims["tier"+strconv.Itoa(i)+"_output"] = &tier.OutputUSDPerMillion
	}
	checked := 0
	for name, ptr := range dims {
		if *ptr == nil {
			continue
		}
		base := (*ptr).Float64()
		if base <= 0 {
			continue
		}
		got, ok := applyBatchRule(base, BatchPricingModeMultiply, factor)
		require.True(t, ok, "model %s dim %s must scale", modelName, name)
		require.InDelta(t, base*factor, got, math.Max(1e-9, base*1e-6),
			"model %s dim %s: x0.5 must halve the price", modelName, name)
		checked++
	}
	require.Positive(t, checked, "model %s flat-price row must have a positive dimension", modelName)
}

// assertAllCoefficientsHalved verifies that for every decimal literal in the
// original expression there is a matching literal at exactly half its value in
// the scaled expression. Multi-tier tiered_expr rows put one literal per tier
// branch, so this proves every tier received the multiplier.
func assertAllCoefficientsHalved(t *testing.T, modelName, original, scaled string) {
	t.Helper()
	origNums := priceLiterals(original)
	scaledNums := priceLiterals(scaled)
	require.NotEmpty(t, origNums, "model %s original expression has no price literals", modelName)
	require.Len(t, scaledNums, len(origNums),
		"model %s scaled expression must keep the same number of tiers/coefficients", modelName)
	scaledSet := make(map[float64]int, len(scaledNums))
	for _, v := range scaledNums {
		scaledSet[v]++
	}
	for _, o := range origNums {
		want := o * 0.5
		if math.Abs(want) < 1e-12 {
			continue
		}
		matched := false
		for got := range scaledSet {
			if scaledSet[got] > 0 && math.Abs(got-want) <= math.Max(1e-9, math.Abs(want)*1e-6) {
				scaledSet[got]--
				matched = true
				break
			}
		}
		require.True(t, matched,
			"model %s: no coefficient at 0.5x of %g in scaled expression\noriginal=%s\nscaled=%s",
			modelName, o, original, scaled)
	}
}

// priceLiterals extracts price coefficients from a billing expression. Only
// numbers that are billing amounts are collected — the numeric literal after a
// `*`/`?`/`:` operator — so comparison thresholds such as `hour(...) >= 22` or
// `len <= 128` are excluded. This covers token multipliers (p * 0.20, c * 0.61),
// duration prices, and ternary task prices (`... ? 0.09 : 0.05`).
func priceLiterals(expr string) []float64 {
	var out []float64
	// A price coefficient is a decimal literal immediately preceded by one of
	// these operator markers (allowing whitespace).
	markers := []string{"*", "?", ":"}
	for i := 0; i < len(expr); i++ {
		marker := false
		for _, m := range markers {
			if expr[i] == m[0] {
				marker = true
				break
			}
		}
		if !marker {
			continue
		}
		j := i + 1
		for j < len(expr) && (expr[j] == ' ') {
			j++
		}
		// Skip an optional opening parenthesis wrapping a single price.
		if j < len(expr) && expr[j] == '(' {
			j++
			for j < len(expr) && expr[j] == ' ' {
				j++
			}
		}
		start := j
		for j < len(expr) && ((expr[j] >= '0' && expr[j] <= '9') || expr[j] == '.') {
			j++
		}
		if j > start {
			if v, err := strconv.ParseFloat(expr[start:j], 64); err == nil && v > 0 {
				out = append(out, v)
			}
		}
	}
	return out
}

// TestBailianFullCatalogNoDefaultMarkup proves the 1.10 default markup is gone:
// the derived sale price JSON carries the official coefficients verbatim, not
// 1.10x, before any operator rule is applied.
func TestBailianFullCatalogNoDefaultMarkup(t *testing.T) {
	catalog := loadFullBailianCatalog(t)
	catalog.Region = BailianRegionBeijing
	names := fullBailianModelNames(catalog)
	records := BailianPricingRecords(catalog, names)

	checked := 0
	for _, rec := range records {
		var view model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(rec.NormalizedPricing, &view))
		// Alibaba-owned rows publish vendor list tiers; third-party rows keep
		// the same parsed amounts as channel-price tiers. The no-markup rule
		// applies to both, so inspect the unified tier view instead of only
		// the official-reference container.
		tiers := append(append([]model.ChannelPricingTier{}, view.Tiers...), view.ChannelPriceTiers...)
		if len(tiers) == 0 || tiers[0].InputPerMillionUSD == nil {
			continue
		}
		official := tiers[0].InputPerMillionUSD.Float64()
		if official <= 0 {
			continue
		}
		saleRaw := bailianInternalPricing(view)
		if saleRaw == "" {
			continue
		}
		var internal model.ChannelInternalPricing
		require.NoError(t, common.UnmarshalJsonStr(saleRaw, &internal))
		// The derived input coefficient must equal the official price (no 1.10x).
		if internal.InputUSDPerMillion == nil {
			continue
		}
		got := internal.InputUSDPerMillion.Float64()
		require.InDelta(t, official, got, math.Max(1e-9, official*1e-6),
			"model %s: derived sale must equal official price (no 1.10 markup), got %g want %g",
			rec.ModelName, got, official)
		checked++
	}
	require.GreaterOrEqual(t, checked, 30,
		"must verify no-markup on 30+ flat-token models")
	t.Logf("no-default-markup: checked=%d models", checked)
}
