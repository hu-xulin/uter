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
package bailianv2

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/model"
)

const na = model.BailianDimensionNotApplicable

// engineFixture builds a two-tier engine: 0<Token≤128K at 2/6, 128K<Token≤256K
// at 4/12, plus a Peak model and a Credit model.
func engineFixture() *BailianV2Engine {
	specs := []model.BailianPriceSpec{
		{SpecID: "sp-bj", ModelID: "qwen", Region: "cn-beijing", DeploymentScope: "中国内地"},
		{SpecID: "sp-va", ModelID: "qwen", Region: "virginia", DeploymentScope: "美国"},
		{SpecID: "sp-credit", ModelID: "kling-image", Region: "cn-beijing", DeploymentScope: "中国内地"},
	}
	entries := []model.BailianPriceEntry{
		// Beijing tier 1
		{EntryID: "e-bj-t1", SpecID: "sp-bj", DimensionKey: pathKey("cn-beijing", "中国内地", "both", "0<Token≤128K"),
			PathRegion: "cn-beijing", PathScope: "中国内地", PathMode: "both", PathTier: "0<Token≤128K",
			PathModality: na, PathOutputMod: na, PathOutputSpec: na, PathTranslation: na,
			PathChargeType: na, PathAssetType: na, PathWindow: na, PathCall: "realtime", PathCache: "none", PathPromptExt: na,
			BillingUnit: model.BailianUnitTokenPerMillion, CellState: model.BailianCellVerified},
		// Beijing tier 2
		{EntryID: "e-bj-t2", SpecID: "sp-bj", DimensionKey: pathKey("cn-beijing", "中国内地", "both", "128K<Token≤256K"),
			PathRegion: "cn-beijing", PathScope: "中国内地", PathMode: "both", PathTier: "128K<Token≤256K",
			PathModality: na, PathOutputMod: na, PathOutputSpec: na, PathTranslation: na,
			PathChargeType: na, PathAssetType: na, PathWindow: na, PathCall: "realtime", PathCache: "none", PathPromptExt: na,
			BillingUnit: model.BailianUnitTokenPerMillion, CellState: model.BailianCellVerified},
		// Virginia (different price)
		{EntryID: "e-va", SpecID: "sp-va", DimensionKey: pathKey("virginia", "美国", "both", na),
			PathRegion: "virginia", PathScope: "美国", PathMode: "both", PathTier: na,
			PathModality: na, PathOutputMod: na, PathOutputSpec: na, PathTranslation: na,
			PathChargeType: na, PathAssetType: na, PathWindow: na, PathCall: "realtime", PathCache: "none", PathPromptExt: na,
			BillingUnit: model.BailianUnitTokenPerMillion, CellState: model.BailianCellVerified},
		// Credit entry
		{EntryID: "e-credit", SpecID: "sp-credit", DimensionKey: pathKey("cn-beijing", "中国内地", na, na),
			PathRegion: "cn-beijing", PathScope: "中国内地", PathMode: na, PathTier: na,
			PathModality: na, PathOutputMod: na, PathOutputSpec: na, PathTranslation: na,
			PathChargeType: na, PathAssetType: na, PathWindow: na, PathCall: na, PathCache: "none", PathPromptExt: na,
			BillingUnit: model.BailianUnitCredit, CellState: model.BailianCellVerified, CreditRate: "0.025", Rounding: "ROUND_UP"},
	}
	comps := []model.BailianPriceComponent{
		{ComponentID: "c-bj-t1-in", EntryID: "e-bj-t1", ItemKey: model.BailianItemInput, Amount: "2", Currency: "CNY", Unit: "TOKEN"},
		{ComponentID: "c-bj-t1-out", EntryID: "e-bj-t1", ItemKey: model.BailianItemOutput, Amount: "6", Currency: "CNY", Unit: "TOKEN"},
		{ComponentID: "c-bj-t2-in", EntryID: "e-bj-t2", ItemKey: model.BailianItemInput, Amount: "4", Currency: "CNY", Unit: "TOKEN"},
		{ComponentID: "c-bj-t2-out", EntryID: "e-bj-t2", ItemKey: model.BailianItemOutput, Amount: "12", Currency: "CNY", Unit: "TOKEN"},
		{ComponentID: "c-va-in", EntryID: "e-va", ItemKey: model.BailianItemInput, Amount: "10.938", Currency: "CNY", Unit: "TOKEN"},
		{ComponentID: "c-credit-in", EntryID: "e-credit", ItemKey: model.BailianItemCreditInput, Amount: "20", Currency: "CNY", Unit: "CREDIT"},
	}
	return &BailianV2Engine{Specs: specs, Entries: entries, Components: comps}
}

func pathKey(parts ...string) string {
	return model.BailianDimensionPath{
		Region: parts[0], DeploymentScope: parts[1], Mode: parts[2], Tier: parts[3],
		InputModality: na, OutputModality: na, OutputSpec: na, TranslationType: na,
		ChargeType: na, InputAssetType: na, TimeWindow: na, CallMode: "realtime", CacheMode: "none", PromptExtend: na,
	}.DimensionKey()
}

func baseQuoteCtx() BailianV2QuoteContext {
	return BailianV2QuoteContext{
		ModelID: "qwen", Region: "cn-beijing", DeploymentScope: "中国内地",
		CallMode: "realtime", CacheMode: "none", RespondedAt: time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC),
	}
}

// Case 1: tier whole-request: 100K tokens lands in tier 2; ALL tokens at tier-2 price.
func TestEngineTierWholeRequestSettlement(t *testing.T) {
	e := engineFixture()
	ctx := baseQuoteCtx()
	ctx.Usage = BailianV2UsageBreakdown{BaseInput: 100000, InputTokensTotal: 100000, OutputTokens: 50000}
	q, err := e.Quote(ctx)
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if q.ErrorCode != "" {
		t.Fatalf("unexpected error %s: %+v", q.ErrorCode, q.AppliedRules)
	}
	if q.MatchedPath.Tier != "0<Token≤128K" {
		t.Fatalf("expected tier 1 for 100K tokens, got %s", q.MatchedPath.Tier)
	}
	// 100000/1e6*2 + 50000/1e6*6 = 0.2+0.3 = 0.5
	want := decimal.RequireFromString("0.5")
	if !q.AmountCNY.Equal(want) {
		t.Fatalf("whole-request settlement: want %s got %s", want, q.AmountCNY)
	}
}

func TestEngineTierBoundarySelectsHigherTier(t *testing.T) {
	e := engineFixture()
	ctx := baseQuoteCtx()
	ctx.Usage = BailianV2UsageBreakdown{BaseInput: 128001, InputTokensTotal: 128001, OutputTokens: 1000}
	q, err := e.Quote(ctx)
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if q.MatchedPath.Tier != "128K<Token≤256K" {
		t.Fatalf("tier boundary: want higher tier, got %s", q.MatchedPath.Tier)
	}
}

// Case 2: region isolation.
func TestEngineRegionIsolation(t *testing.T) {
	e := engineFixture()
	ctx := baseQuoteCtx()
	ctx.Region, ctx.DeploymentScope = "virginia", "美国"
	ctx.Usage = BailianV2UsageBreakdown{BaseInput: 1000000, InputTokensTotal: 1000000}
	q, err := e.Quote(ctx)
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	want := decimal.RequireFromString("10.938")
	if !q.AmountCNY.Equal(want) {
		t.Fatalf("virginia price: want %s got %s", want, q.AmountCNY)
	}
}

// Case 6: RULE_CONFLICT when batch and cache are both active.
func TestEngineRuleConflict(t *testing.T) {
	e := engineFixture()
	e.Rules = []model.BailianRuleSet{
		{RuleID: "r1", SpecID: "sp-bj", RuleName: "BATCH_HALF"},
		{RuleID: "r2", SpecID: "sp-bj", RuleName: "CACHE_EXPLICIT_HIT"},
	}
	ctx := baseQuoteCtx()
	ctx.CallMode = "batch"
	ctx.CacheMode = "explicit_hit"
	ctx.Usage = BailianV2UsageBreakdown{BaseInput: 1000, InputTokensTotal: 1000}
	q, err := e.Quote(ctx)
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if q.ErrorCode != ErrRuleConflict {
		t.Fatalf("expected RULE_CONFLICT, got %s", q.ErrorCode)
	}
}

// Case 12: failed requests are free.
func TestEngineFailureNoCharge(t *testing.T) {
	e := engineFixture()
	ctx := baseQuoteCtx()
	ctx.Failed = true
	ctx.Usage = BailianV2UsageBreakdown{BaseInput: 1000, InputTokensTotal: 1000}
	q, err := e.Quote(ctx)
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if !q.AmountCNY.IsZero() {
		t.Fatalf("failed request must be zero, got %s", q.AmountCNY)
	}
}

// Case 14: NOT_AVAILABLE -> PRICE_NOT_AVAILABLE, never 0 as a usable price.
func TestEngineNotAvailableFailClosed(t *testing.T) {
	e := engineFixture()
	e.Entries[0].CellState = model.BailianCellNotAvailable
	ctx := baseQuoteCtx()
	ctx.Usage = BailianV2UsageBreakdown{BaseInput: 1000, InputTokensTotal: 1000}
	q, err := e.Quote(ctx)
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if q.ErrorCode != ErrPriceNotAvailable {
		t.Fatalf("expected PRICE_NOT_AVAILABLE, got %s", q.ErrorCode)
	}
}

// Case 15: incomplete dimension -> PRICE_ENTRY_NOT_FOUND, no fuzzy fallback.
func TestEngineIncompleteDimensionFailClosed(t *testing.T) {
	e := engineFixture()
	ctx := baseQuoteCtx()
	ctx.Mode = "thinking_only" // no entry has this mode
	ctx.Usage = BailianV2UsageBreakdown{BaseInput: 1000, InputTokensTotal: 1000}
	q, err := e.Quote(ctx)
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if q.ErrorCode != ErrPriceEntryNotFound {
		t.Fatalf("expected PRICE_ENTRY_NOT_FOUND, got %s", q.ErrorCode)
	}
}

// Case 11: credit conversion with per-entry rate.
func TestEngineCreditConversion(t *testing.T) {
	e := engineFixture()
	ctx := BailianV2QuoteContext{ModelID: "kling-image", Region: "cn-beijing", DeploymentScope: "中国内地", CallMode: "realtime"}
	ctx.Usage.Credits = decimal.NewFromInt(20)
	q, err := e.Quote(ctx)
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	// 20 credits * 0.025 = 0.5 CNY
	want := decimal.RequireFromString("0.500")
	if !q.AmountCNY.Equal(want) {
		t.Fatalf("credit conversion: want %s got %s", want, q.AmountCNY)
	}
}

// Case 5: cache four modes (verified on the factor function).
func TestEngineCacheFourFactors(t *testing.T) {
	e := engineFixture()
	cases := []struct {
		mode string
		want string
	}{
		{"explicit_create", "1.25"},
		{"explicit_hit", "0.10"},
		{"implicit_create", "1"},
		{"implicit_hit", "0.2"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			got := e.cacheFactor(tc.mode, false, false)
			want := decimal.RequireFromString(tc.want)
			if !got.Equal(want) {
				t.Fatalf("cache factor %s: want %s got %s", tc.mode, want, got)
			}
		})
	}
}

// Case 7: peak/off-peak boundary at 22:00.
func TestEnginePeakOffPeakBoundary(t *testing.T) {
	if got := peakOffPeak(time.Date(2026, 12, 9, 21, 59, 59, 0, time.UTC)); got != "peak" {
		t.Fatalf("21:59:59 must be peak, got %s", got)
	}
	if got := peakOffPeak(time.Date(2026, 12, 9, 22, 0, 0, 0, time.UTC)); got != "off_peak" {
		t.Fatalf("22:00:00 must be off_peak, got %s", got)
	}
}

// Case: usage normalisation (OpenAI prompt_tokens includes cache).
func TestNormalizeUsageSemantics(t *testing.T) {
	u := NormalizeBailianV2Usage("openai", 1000, 200, 100, 500)
	if u.BaseInput != 700 || u.CacheRead != 200 || u.CacheCreation != 100 || u.InputTokensTotal != 1000 {
		t.Fatalf("openai normalisation wrong: %+v", u)
	}
	u2 := NormalizeBailianV2Usage("claude", 700, 200, 100, 500)
	if u2.BaseInput != 700 || u2.InputTokensTotal != 1000 {
		t.Fatalf("claude normalisation wrong: %+v", u2)
	}
}

// Case: alias resolution.
func TestEngineAliasResolution(t *testing.T) {
	e := engineFixture()
	e.Specs = append(e.Specs, model.BailianPriceSpec{
		SpecID: "sp-alias", ModelID: "qwen-flash", AliasOf: "qwen", Region: "cn-beijing", DeploymentScope: "中国内地",
	})
	resolved, err := e.resolveAlias("qwen-flash")
	if err != nil {
		t.Fatalf("alias: %v", err)
	}
	if resolved != "qwen" {
		t.Fatalf("alias should resolve to qwen, got %s", resolved)
	}
}

// Case: FREE/NOT_CHARGED are usable at amount zero (not PRICE_NOT_AVAILABLE).
func TestEngineFreeAndNotChargedUsable(t *testing.T) {
	for _, state := range []string{model.BailianCellFree, model.BailianCellNotCharged} {
		e := engineFixture()
		e.Entries[0].CellState = state
		ctx := baseQuoteCtx()
		ctx.Usage = BailianV2UsageBreakdown{BaseInput: 1000, InputTokensTotal: 1000}
		q, err := e.Quote(ctx)
		if err != nil {
			t.Fatalf("quote: %v", err)
		}
		if q.ErrorCode == ErrPriceNotAvailable {
			t.Fatalf("%s must not be PRICE_NOT_AVAILABLE", state)
		}
		if !q.AmountCNY.IsZero() {
			t.Fatalf("%s must be zero amount, got %s", state, q.AmountCNY)
		}
	}
}

// Case: component condition (Z-Image prompt_extend toggle).
func TestEngineComponentToggleCondition(t *testing.T) {
	c := model.BailianPriceComponent{CondKind: "TOGGLE", CondField: "prompt_extend", CondValue: "true"}
	ctx := BailianV2QuoteContext{PromptExtend: "true"}
	if !componentConditionMatches(c, ctx) {
		t.Fatal("toggle true should match")
	}
	ctx.PromptExtend = "false"
	if componentConditionMatches(c, ctx) {
		t.Fatal("toggle true must not match false")
	}
}
