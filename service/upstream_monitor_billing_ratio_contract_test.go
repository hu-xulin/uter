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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// ratioSnapshot builds a snapshot for a per-1M-token multiplier channel (the
// shape Uter.api / Uter Route write: BillingExpression empty, executable price
// frozen in PriceContract).
func ratioSnapshot(contract, usage string, groupRatio, quotaPerUnit float64) *model.BillingPriceSnapshot {
	return &model.BillingPriceSnapshot{
		BillingMode:       "per_1m_token",
		BillingExpression: "",
		PriceContract:     contract,
		UsageSemantic:     model.UsageSemanticAnthropic,
		UsageBreakdown:    usage,
		GroupRatio:        groupRatio,
		QuotaPerUnit:      quotaPerUnit,
	}
}

// The 8 Claude-Basic models measured on 2026-12-03 (run 11:28). Each row is the
// exact frozen contract + usage + settled quota from billing_price_snapshots, so
// this test pins the ratio-contract recompute against real settlement. Before
// the fix every one of these failed "theoretical quota unavailable" and the
// billing dimension was capped at 59.
func TestTheoreticalQuotaFromRatioContractMatchesRealSettlements(t *testing.T) {
	const opusContract = `{"Mode":"per_1m_token","ModelRatio":0.75,"CompletionRatio":5,"CacheRatio":0.1,"CreateCacheRatio":1.25,"UsePrice":false}`
	const opus55Contract = `{"Mode":"per_1m_token","ModelRatio":0.6,"CompletionRatio":5,"CacheRatio":0.05,"CreateCacheRatio":1.25,"UsePrice":false}`
	const sonnet46Contract = `{"Mode":"per_1m_token","ModelRatio":0.45,"CompletionRatio":5,"CacheRatio":0.1,"CreateCacheRatio":1.25,"UsePrice":false}`
	const sonnet5Contract = `{"Mode":"per_1m_token","ModelRatio":0.3,"CompletionRatio":5,"CacheRatio":0.1,"CreateCacheRatio":1.25,"UsePrice":false}`
	const sonnet55Contract = `{"Mode":"per_1m_token","ModelRatio":0.3,"CompletionRatio":5,"CacheRatio":0.05,"CreateCacheRatio":1.25,"UsePrice":false}`

	cases := []struct {
		name     string
		contract string
		usage    string
		settled  int
	}{
		{"claude-opus-4-6", opusContract, `{"prompt_tokens":36,"completion_tokens":5,"cache_read_tokens":0,"cache_creation_tokens":0,"total_tokens":41}`, 46},
		{"claude-opus-4-7", opusContract, `{"prompt_tokens":41,"completion_tokens":6,"cache_read_tokens":0,"cache_creation_tokens":0,"total_tokens":47}`, 53},
		{"claude-opus-4-8", opusContract, `{"prompt_tokens":35,"completion_tokens":3,"cache_read_tokens":0,"cache_creation_tokens":0,"total_tokens":38}`, 38},
		{"claude-opus-5", opusContract, `{"prompt_tokens":2,"completion_tokens":3,"cache_read_tokens":35,"cache_creation_tokens":0,"total_tokens":5}`, 15},
		{"claude-opus-5-5", opus55Contract, `{"prompt_tokens":5,"completion_tokens":3,"cache_read_tokens":35,"cache_creation_tokens":0,"total_tokens":8}`, 13},
		{"claude-sonnet-4-6", sonnet46Contract, `{"prompt_tokens":36,"completion_tokens":5,"cache_read_tokens":0,"cache_creation_tokens":0,"total_tokens":41}`, 27},
		{"claude-sonnet-5", sonnet5Contract, `{"prompt_tokens":2,"completion_tokens":3,"cache_read_tokens":35,"cache_creation_tokens":0,"total_tokens":5}`, 6},
		{"claude-sonnet-5-5", sonnet55Contract, `{"prompt_tokens":5,"completion_tokens":3,"cache_read_tokens":35,"cache_creation_tokens":0,"total_tokens":8}`, 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snap := ratioSnapshot(tc.contract, tc.usage, 1, common.QuotaPerUnit)
			got, ok := theoreticalQuotaFromSnapshot(snap)
			require.True(t, ok, "ratio contract must be recomputable")
			assert.Equal(t, tc.settled, got, "recomputed quota must equal settled quota")
			detailed := theoreticalQuotaDetailed(snap)
			require.True(t, detailed.ok)
			assert.Equal(t, BillingDerivationIndependent, detailed.derivation)
		})
	}
}

// Group ratio must scale the recomputed quota exactly like the gateway.
func TestTheoreticalQuotaFromRatioContractAppliesGroupRatio(t *testing.T) {
	contract := `{"Mode":"per_1m_token","ModelRatio":0.75,"CompletionRatio":5,"CacheRatio":0.1,"CreateCacheRatio":1.25,"UsePrice":false}`
	usage := `{"prompt_tokens":36,"completion_tokens":5,"cache_read_tokens":0,"cache_creation_tokens":0,"total_tokens":41}`
	// base = (36 + 5*5) * 0.75 = 45.75 -> round 46 at ratio 1; x2 = 91.5 -> 92.
	got, ok := theoreticalQuotaFromSnapshot(ratioSnapshot(contract, usage, 2, common.QuotaPerUnit))
	require.True(t, ok)
	assert.Equal(t, 92, got)
}

// Cache read and cache write must be weighted by their own ratios.
func TestTheoreticalQuotaFromRatioContractWeightsCacheDimensions(t *testing.T) {
	contract := `{"Mode":"per_1m_token","ModelRatio":0.75,"CompletionRatio":5,"CacheRatio":0.1,"CreateCacheRatio":1.25,"UsePrice":false}`
	usage := `{"prompt_tokens":2,"completion_tokens":3,"cache_read_tokens":100,"cache_creation_tokens":40,"total_tokens":5}`
	// (2 + 100*0.1 + 40*1.25 + 3*5) * 0.75 = (2+10+50+15)*0.75 = 57.75 -> 58.
	got, ok := theoreticalQuotaFromSnapshot(ratioSnapshot(contract, usage, 1, common.QuotaPerUnit))
	require.True(t, ok)
	assert.Equal(t, 58, got)
}

// Aggregate token conventions fold cache into prompt_tokens. The frozen
// semantic decides whether cache is already separated; guessing from the
// channel would bill the same voucher differently after a channel edit.
func TestTheoreticalQuotaFromRatioContractUsesFrozenUsageSemantic(t *testing.T) {
	contract := `{"Mode":"per_1m_token","ModelRatio":1,"CompletionRatio":2,"CacheRatio":0.5,"CreateCacheRatio":3,"UsePrice":false}`
	usage := `{"prompt_tokens":45,"completion_tokens":5,"cache_read_tokens":30,"cache_creation_tokens":10,"total_tokens":50}`

	claude := ratioSnapshot(contract, usage, 1, common.QuotaPerUnit)
	claude.UsageSemantic = model.UsageSemanticAnthropic
	got, ok := theoreticalQuotaFromSnapshot(claude)
	require.True(t, ok)
	assert.Equal(t, 100, got, "Claude prompt already excludes cache: (45 + 30*0.5 + 10*3 + 5*2)")

	aggregate := ratioSnapshot(contract, usage, 1, common.QuotaPerUnit)
	aggregate.UsageSemantic = "openai"
	got, ok = theoreticalQuotaFromSnapshot(aggregate)
	require.True(t, ok)
	assert.Equal(t, 60, got, "aggregate prompt includes cache: ((45-30-10) + 30*0.5 + 10*3 + 5*2)")
}

// A voucher written before UsageSemantic existed must not be recomputed by a
// channel heuristic. Fail-closed is the only safe answer for independent
// evidence.
func TestTheoreticalQuotaFromRatioContractRequiresUsageSemantic(t *testing.T) {
	snap := ratioSnapshot(
		`{"Mode":"per_1m_token","ModelRatio":1,"CompletionRatio":2,"UsePrice":false}`,
		`{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}`,
		1, common.QuotaPerUnit)
	snap.UsageSemantic = ""
	_, ok := theoreticalQuotaFromSnapshot(snap)
	assert.False(t, ok, "missing frozen usage semantic must fail closed")
}

// A non-zero ratio never settles at 0 quota: the gateway floors it to 1.
func TestTheoreticalQuotaFromRatioContractFloorsToOne(t *testing.T) {
	contract := `{"Mode":"per_1m_token","ModelRatio":0.01,"CompletionRatio":5,"CacheRatio":0.1,"CreateCacheRatio":1.25,"UsePrice":false}`
	usage := `{"prompt_tokens":1,"completion_tokens":0,"cache_read_tokens":0,"cache_creation_tokens":0,"total_tokens":1}`
	// 1*0.01 = 0.01 -> rounds to 0 -> floored to 1.
	got, ok := theoreticalQuotaFromSnapshot(ratioSnapshot(contract, usage, 1, common.QuotaPerUnit))
	require.True(t, ok)
	assert.Equal(t, 1, got)
}

// Fixed per-call pricing (UsePrice) recomputes as modelPrice * quotaPerUnit * group.
func TestTheoreticalQuotaFromRatioContractHandlesFixedPrice(t *testing.T) {
	contract := `{"Mode":"per_call","ModelPrice":0.002,"UsePrice":true}`
	usage := `{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}`
	// 0.002 * 500000 * 1 = 1000.
	got, ok := theoreticalQuotaFromSnapshot(ratioSnapshot(contract, usage, 1, common.QuotaPerUnit))
	require.True(t, ok)
	assert.Equal(t, 1000, got)
}

// Missing or unreadable contract, or missing usage, must fail closed (never a
// zero-charge "match").
func TestTheoreticalQuotaFromSnapshotFailsClosed(t *testing.T) {
	usage := `{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}`

	_, ok := theoreticalQuotaFromSnapshot(ratioSnapshot("", usage, 1, common.QuotaPerUnit))
	assert.False(t, ok, "empty contract must fail closed")

	_, ok = theoreticalQuotaFromSnapshot(ratioSnapshot(`{not json`, usage, 1, common.QuotaPerUnit))
	assert.False(t, ok, "unreadable contract must fail closed")

	valid := `{"Mode":"per_1m_token","ModelRatio":0.75,"CompletionRatio":5,"CacheRatio":0.1,"CreateCacheRatio":1.25}`
	_, ok = theoreticalQuotaFromSnapshot(ratioSnapshot(valid, "", 1, common.QuotaPerUnit))
	assert.False(t, ok, "empty usage must fail closed")

	// Zero-ratio multiplier contract cannot produce a billable recompute.
	zeroRatio := `{"Mode":"per_1m_token","ModelRatio":0,"CompletionRatio":5,"CacheRatio":0.1,"CreateCacheRatio":1.25}`
	_, ok = theoreticalQuotaFromSnapshot(ratioSnapshot(zeroRatio, usage, 1, common.QuotaPerUnit))
	assert.False(t, ok, "zero model ratio must fail closed")

	// Nil snapshot must fail closed.
	_, ok = theoreticalQuotaFromSnapshot(nil)
	assert.False(t, ok, "nil snapshot must fail closed")
}

// An expression-bearing snapshot still goes through the tiered engine path and
// is unaffected by the ratio fallback.
func TestTheoreticalQuotaFromExpressionPathUnaffected(t *testing.T) {
	// v1 expression: coefficients are $/1M prices. p=36, c=5 at $0.5/1M in and
	// $2.5/1M out -> (36*0.5 + 5*2.5)/1e6*500000 = 0.02425 -> rounds to 0? use
	// larger numbers to stay deterministic: p=1_000_000, c=1_000_000.
	snap := &model.BillingPriceSnapshot{
		BillingExpression: "p*0.5 + c*2.5",
		UsageBreakdown:    `{"prompt_tokens":1000000,"completion_tokens":1000000,"total_tokens":2000000}`,
		GroupRatio:        1,
		QuotaPerUnit:      common.QuotaPerUnit,
	}
	// (1e6*0.5 + 1e6*2.5)/1e6*500000 = 3e6/1e6*500000 = 1_500_000.
	got, ok := theoreticalQuotaFromSnapshot(snap)
	require.True(t, ok)
	assert.Equal(t, 1_500_000, got)
}

// Production snapshots are serialized with snake_case JSON tags. The monitor
// must decode those keys rather than silently reading zero values from
// model.ChannelBillingPricing (whose runtime struct has no matching JSON tags).
func TestTheoreticalQuotaFromRatioContractDecodesProductionSnakeCase(t *testing.T) {
	contract := `{"mode":"per_1m_token","model_ratio":1,"completion_ratio":2,"cache_ratio":0.5,"cache_creation_ratio":3,"use_price":false}`
	usage := `{"prompt_tokens":45,"completion_tokens":5,"cache_read_tokens":30,"cache_creation_tokens":10,"total_tokens":50}`
	got, ok := theoreticalQuotaFromSnapshot(ratioSnapshot(contract, usage, 1, common.QuotaPerUnit))
	require.True(t, ok)
	assert.Equal(t, 100, got)
}

// Claude's 5m/1h cache creation tiers have distinct ratios in the settlement
// path. The monitor must freeze and replay each split exactly once.
func TestTheoreticalQuotaFromRatioContractAppliesClaudeCacheTTLRatios(t *testing.T) {
	contract := `{"mode":"per_1m_token","model_ratio":1,"completion_ratio":1,"cache_ratio":1,"cache_creation_ratio":1,"cache_creation_ratio_5m":2,"cache_creation_ratio_1h":3,"use_price":false}`
	usage := `{"prompt_tokens":100,"completion_tokens":0,"cache_creation_tokens":100,"cache_creation_5m_tokens":40,"cache_creation_1h_tokens":20,"usage_semantic":"anthropic"}`
	got, ok := theoreticalQuotaFromSnapshot(ratioSnapshot(contract, usage, 1, common.QuotaPerUnit))
	require.True(t, ok)
	assert.Equal(t, 280, got, "100 base + 40*2 + 20*3 + 40*1")
}

// OpenAI's 12h writes are a subset of the aggregate and have their own rate.
func TestTheoreticalQuotaFromRatioContractAppliesAggregate12hCacheRatio(t *testing.T) {
	contract := `{"mode":"per_1m_token","model_ratio":1,"completion_ratio":1,"cache_ratio":1,"cache_creation_ratio":2,"cache_creation_ratio_12h":5,"use_price":false}`
	usage := `{"prompt_tokens":100,"completion_tokens":0,"cache_creation_tokens":30,"cache_creation_12h_tokens":10,"usage_semantic":"openai"}`
	snapshot := ratioSnapshot(contract, usage, 1, common.QuotaPerUnit)
	snapshot.UsageSemantic = "openai"
	got, ok := theoreticalQuotaFromSnapshot(snapshot)
	require.True(t, ok)
	assert.Equal(t, 160, got, "70 base + 20*2 + 10*5")
}

// Fixed-price snapshots use the same snake_case production contract.
func TestTheoreticalQuotaFromRatioContractDecodesSnakeCaseFixedPrice(t *testing.T) {
	contract := `{"mode":"per_call","model_price":0.002,"use_price":true}`
	usage := `{"prompt_tokens":0,"completion_tokens":0,"total_tokens":0}`
	got, ok := theoreticalQuotaFromSnapshot(ratioSnapshot(contract, usage, 1, common.QuotaPerUnit))
	require.True(t, ok)
	assert.Equal(t, 1000, got)
}

func TestTheoreticalQuotaFromRatioContractRejectsCacheTTLWithWrongSemantic(t *testing.T) {
	contract := `{"mode":"per_1m_token","model_ratio":1,"completion_ratio":1,"cache_creation_ratio":1,"cache_creation_ratio_1h":2,"cache_creation_ratio_12h":3,"use_price":false}`

	claudeWith12h := ratioSnapshot(contract,
		`{"prompt_tokens":10,"completion_tokens":0,"cache_creation_tokens":5,"cache_creation_12h_tokens":2}`,
		1, common.QuotaPerUnit)
	claudeWith12h.UsageSemantic = model.UsageSemanticAnthropic
	_, ok := theoreticalQuotaFromSnapshot(claudeWith12h)
	assert.False(t, ok, "Anthropic snapshot must not contain OpenAI 12h cache writes")

	openAIWith1h := ratioSnapshot(contract,
		`{"prompt_tokens":10,"completion_tokens":0,"cache_creation_tokens":5,"cache_creation_1h_tokens":2}`,
		1, common.QuotaPerUnit)
	openAIWith1h.UsageSemantic = "openai"
	_, ok = theoreticalQuotaFromSnapshot(openAIWith1h)
	assert.False(t, ok, "aggregate snapshot must not contain Anthropic 1h cache writes")
}

func TestTheoreticalQuotaFromRatioContractAppliesInputImageRatio(t *testing.T) {
	contract := `{"mode":"per_1m_token","model_ratio":1,"completion_ratio":1,"cache_creation_ratio":1,"image_ratio":0.2,"use_price":false}`
	usage := `{"prompt_tokens":100,"completion_tokens":0,"image_tokens":20,"usage_semantic":"anthropic"}`
	snapshot := ratioSnapshot(contract, usage, 1, common.QuotaPerUnit)
	got, ok := theoreticalQuotaFromSnapshot(snapshot)
	require.True(t, ok)
	assert.Equal(t, 84, got, "80 base text + 20*0.2 input image")
}

func TestTheoreticalQuotaFromRatioContractFailsClosedOnUnfrozenAudioAndOutputImage(t *testing.T) {
	contract := `{"mode":"per_1m_token","model_ratio":1,"completion_ratio":1,"audio_ratio":0.5,"audio_completion_ratio":0.7,"image_ratio":0.2,"use_price":false}`

	audio := ratioSnapshot(contract,
		`{"prompt_tokens":10,"completion_tokens":0,"audio_input_tokens":5}`,
		1, common.QuotaPerUnit)
	_, ok := theoreticalQuotaFromSnapshot(audio)
	assert.False(t, ok, "audio input uses a separately configured price that is not frozen in this contract")

	outputImage := ratioSnapshot(contract,
		`{"prompt_tokens":10,"completion_tokens":0,"image_output_tokens":3}`,
		1, common.QuotaPerUnit)
	_, ok = theoreticalQuotaFromSnapshot(outputImage)
	assert.False(t, ok, "ratio contract has no independent output-image price")
}
