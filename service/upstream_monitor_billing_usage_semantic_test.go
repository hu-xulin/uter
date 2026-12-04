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
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// frozenUsageCase is one frozen voucher usage breakdown plus the aggregate
// usage the probe response reported for the very same request. The cases below
// are copied from real settlements on the Claude-Basic channel so the guard
// cannot drift away from production data.
type frozenUsageCase struct {
	name           string
	usage          map[string]any
	responsePrompt int
	responseComp   int
}

func claudeBasicFrozenUsageCases() []frozenUsageCase {
	return []frozenUsageCase{
		{
			// opus-5: cache_creation dominates the aggregate input.
			name:           "claude-opus-5",
			usage:          map[string]any{"prompt_tokens": 2, "completion_tokens": 3, "total_tokens": 5, "cache_read_tokens": 2, "cache_creation_tokens": 32},
			responsePrompt: 36,
			responseComp:   3,
		},
		{
			name:           "claude-opus-5-5",
			usage:          map[string]any{"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8, "cache_read_tokens": 2, "cache_creation_tokens": 32},
			responsePrompt: 39,
			responseComp:   3,
		},
		{
			name:           "claude-sonnet-5",
			usage:          map[string]any{"prompt_tokens": 2, "completion_tokens": 3, "total_tokens": 5, "cache_read_tokens": 3, "cache_creation_tokens": 31},
			responsePrompt: 36,
			responseComp:   3,
		},
		{
			// sonnet-5-5 is the cache-read-only shape (no cache creation).
			name:           "claude-sonnet-5-5",
			usage:          map[string]any{"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8, "cache_read_tokens": 35, "cache_creation_tokens": 0},
			responsePrompt: 40,
			responseComp:   3,
		},
		{
			// opus-4-6 has no cache at all: both conventions coincide.
			name:           "claude-opus-4-6",
			usage:          map[string]any{"prompt_tokens": 36, "completion_tokens": 5, "total_tokens": 41, "cache_read_tokens": 0, "cache_creation_tokens": 0},
			responsePrompt: 36,
			responseComp:   5,
		},
	}
}

// TestResponseUsageMismatchAcceptsAggregateResponseForClaudeSemantic replays
// every real Claude-Basic settlement. The response reports aggregate input
// (base + cache read + cache creation) while the frozen voucher records the
// Claude convention, so the raw comparison used to flag all four cache-bearing
// models as USAGE_MISMATCH even though the settled quota matched exactly.
func TestResponseUsageMismatchAcceptsAggregateResponseForClaudeSemantic(t *testing.T) {
	for _, tc := range claudeBasicFrozenUsageCases() {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			encoded, err := common.Marshal(tc.usage)
			require.NoError(t, err)

			assert.Empty(t, responseUsageMismatch(string(encoded), tc.responsePrompt, tc.responseComp, model.UsageSemanticAnthropic),
				"real settlement of %s must reconcile under the recorded anthropic semantic", tc.name)
		})
	}
}

// TestResponseUsageMismatchRejectsWrongAggregate keeps the comparison strict:
// normalising the convention must not turn into "any prompt count passes".
func TestResponseUsageMismatchRejectsWrongAggregate(t *testing.T) {
	usage := map[string]any{"prompt_tokens": 2, "completion_tokens": 3, "cache_read_tokens": 2, "cache_creation_tokens": 32}
	encoded, err := common.Marshal(usage)
	require.NoError(t, err)

	cases := []struct {
		name   string
		prompt int
		detail string
	}{
		{name: "base only, cache dropped", prompt: 2, detail: "prompt tokens: response 2, frozen 36 (semantic \"anthropic\")"},
		{name: "off by more than tolerance", prompt: 40, detail: "prompt tokens: response 40, frozen 36 (semantic \"anthropic\")"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.detail, responseUsageMismatch(string(encoded), tc.prompt, 3, model.UsageSemanticAnthropic))
		})
	}
}

// TestResponseUsageMismatchAggregateSemanticKeepsRawPrompt covers the other
// convention: when the settlement log recorded a non-Claude semantic the frozen
// prompt_tokens already includes cache, so adding the cache dimensions again
// must NOT be accepted.
func TestResponseUsageMismatchAggregateSemanticKeepsRawPrompt(t *testing.T) {
	usage := map[string]any{"prompt_tokens": 36, "completion_tokens": 3, "cache_read_tokens": 2, "cache_creation_tokens": 32}
	encoded, err := common.Marshal(usage)
	require.NoError(t, err)

	assert.Empty(t, responseUsageMismatch(string(encoded), 36, 3, "openai"),
		"aggregate semantic must compare the raw prompt count")
	assert.Equal(t, "prompt tokens: response 70, frozen 36 (semantic \"openai\")",
		responseUsageMismatch(string(encoded), 70, 3, "openai"))
}

// TestResponseUsageMismatchUnrecordedSemanticAcceptsBothReadings pins the
// fallback: an unrecorded marker is missing observation, not proof of a wrong
// charge, so both legitimate readings are accepted while anything else is not.
func TestResponseUsageMismatchUnrecordedSemanticAcceptsBothReadings(t *testing.T) {
	usage := map[string]any{"prompt_tokens": 5, "completion_tokens": 3, "cache_read_tokens": 35, "cache_creation_tokens": 0}
	encoded, err := common.Marshal(usage)
	require.NoError(t, err)

	assert.Empty(t, responseUsageMismatch(string(encoded), 40, 3, ""), "aggregate reading must pass")
	assert.Empty(t, responseUsageMismatch(string(encoded), 5, 3, ""), "base reading must pass")
	assert.Equal(t, "prompt tokens: response 12, frozen 5 or 40 (semantic \"\")",
		responseUsageMismatch(string(encoded), 12, 3, ""))
}

// TestResponseUsageMismatchRejectsBrokenVoucher keeps the fail-closed contract:
// an unreadable or dimension-less voucher is never treated as agreement.
func TestResponseUsageMismatchRejectsBrokenVoucher(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		detail  string
	}{
		{name: "empty", payload: "", detail: "frozen usage is missing or unreadable"},
		{name: "not json", payload: "{", detail: "frozen usage is missing or unreadable"},
		{name: "empty object", payload: "{}", detail: "frozen usage is missing or unreadable"},
		{name: "no prompt", payload: `{"completion_tokens":3}`, detail: "frozen usage lacks prompt/completion dimensions"},
		{name: "no completion", payload: `{"prompt_tokens":5}`, detail: "frozen usage lacks prompt/completion dimensions"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.detail, responseUsageMismatch(tc.payload, 40, 3, model.UsageSemanticAnthropic))
		})
	}
}

// TestResponseUsageMismatchComparesCompletionIndependently guards the second
// dimension: a correct prompt count must not mask a wrong completion count.
func TestResponseUsageMismatchComparesCompletionIndependently(t *testing.T) {
	usage := map[string]any{"prompt_tokens": 5, "completion_tokens": 3, "cache_read_tokens": 35, "cache_creation_tokens": 0}
	encoded, err := common.Marshal(usage)
	require.NoError(t, err)

	assert.Equal(t, "completion tokens: response 9, frozen 3",
		responseUsageMismatch(string(encoded), 40, 9, model.UsageSemanticAnthropic))
}

// TestUsageSemanticFromLogOtherParsesMarker pins the log marker reader so a
// renamed field cannot silently disable the normalisation above.
func TestUsageSemanticFromLogOtherParsesMarker(t *testing.T) {
	cases := []struct {
		name   string
		other  string
		expect string
	}{
		{name: "anthropic", other: `{"usage_semantic":"anthropic"}`, expect: "anthropic"},
		{name: "case folded", other: `{"usage_semantic":" Anthropic "}`, expect: "anthropic"},
		{name: "openai", other: `{"usage_semantic":"openai"}`, expect: "openai"},
		{name: "absent", other: `{"model_ratio":1}`, expect: ""},
		{name: "empty payload", other: "", expect: ""},
		{name: "broken json", other: "{", expect: ""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expect, model.UsageSemanticFromLogOther(tc.other))
		})
	}
}

// TestPromptUsageMismatchToleranceBoundary pins the ±1 slack that absorbs the
// single-token rounding difference between the two accounting paths.
func TestPromptUsageMismatchToleranceBoundary(t *testing.T) {
	usage := map[string]any{"prompt_tokens": 5, "cache_read_tokens": 35, "cache_creation_tokens": 0}
	for _, tc := range []struct {
		response int
		accept   bool
	}{
		{response: 39, accept: true},
		{response: 40, accept: true},
		{response: 41, accept: true},
		{response: 38, accept: false},
		{response: 42, accept: false},
	} {
		tc := tc
		t.Run(fmt.Sprintf("response_%d", tc.response), func(t *testing.T) {
			detail := promptUsageMismatch(usage, 5, tc.response, model.UsageSemanticAnthropic)
			if tc.accept {
				assert.Empty(t, detail)
				return
			}
			assert.NotEmpty(t, detail)
		})
	}
}

// TestFrozenUsageSemanticWinsOverLegacyLogMarker locks the C-006 fix: once a
// voucher carries its own semantic, a later log edit or channel change cannot
// change how its usage is normalised.
func TestFrozenUsageSemanticWinsOverLegacyLogMarker(t *testing.T) {
	snapshot := &model.BillingPriceSnapshot{UsageSemantic: " Anthropic "}
	assert.Equal(t, model.UsageSemanticAnthropic, frozenUsageSemantic(snapshot, "openai"))

	legacy := &model.BillingPriceSnapshot{}
	assert.Equal(t, "openai", frozenUsageSemantic(legacy, " OpenAI "))
	assert.Empty(t, frozenUsageSemantic(nil, ""))
}
