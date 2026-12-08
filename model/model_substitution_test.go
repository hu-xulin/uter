/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

For commercial licensing, please contact support@uter.ai
*/
package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Input-space matrix for substitution classification. A dated/variant alias of
// the requested model is NOT a substitution; a different model family or
// version is. Operators must not be told "被替换" for a harmless alias.
// TestParseDeclaredServingModelMatrix covers the upstream-document alias
// source separately from consume-log substitutions. A model is hidden only
// when the description explicitly declares another model as both the serving
// and billing identity; a mere mention must never remove a card.
func TestParseDeclaredServingModelMatrix(t *testing.T) {
	cases := []struct {
		name        string
		description string
		want        string
	}{
		{
			name:        "luna declaration names sol as serving and billing model",
			description: "gpt-6-luna 目前由 gpt-6-sol 提供：请求会转给 gpt-6-sol，返回的模型名也是 gpt-6-sol，按 gpt-6-sol 的价格计费。",
			want:        "gpt-6-sol",
		},
		{
			name:        "forward plus billing is enough",
			description: "请求会转给 gpt-5.6-sol，按 gpt-5.6-sol 价格计费。",
			want:        "gpt-5.6-sol",
		},
		{
			name:        "current wording and returned-model phrase",
			description: "当前由 GPT-6-SOL 提供，返回的模型名也是 gpt-6-sol，按 gpt-6-sol 的价格计费。",
			want:        "gpt-6-sol",
		},
		{
			name:        "conflicting billing target is rejected",
			description: "目前由 gpt-6-sol 提供，请求会转给 gpt-6-terra，按 gpt-6-sol 的价格计费。",
			want:        "",
		},
		{
			name:        "billing phrase alone is not a declaration",
			description: "价格页面说明按 gpt-6-sol 的价格计费。",
			want:        "",
		},
		{
			name:        "serving phrases without billing are not a declaration",
			description: "目前由 gpt-6-sol 提供，请求会转给 gpt-6-sol。",
			want:        "",
		},
		{name: "empty description", description: "  ", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ParseDeclaredServingModel(tc.description))
		})
	}
}

func TestResponseModelSubstitutedMatrix(t *testing.T) {
	cases := []struct {
		name string
		fact ResponseModelFact
		want bool
	}{
		{
			name: "empty returned is not evidence",
			fact: ResponseModelFact{RequestedModel: "gpt-6-luna", UpstreamModel: "gpt-6-luna", ReturnedModel: ""},
			want: false,
		},
		{
			name: "exact match",
			fact: ResponseModelFact{RequestedModel: "claude-haiku-5-5", UpstreamModel: "claude-haiku-5-5", ReturnedModel: "claude-haiku-5-5"},
			want: false,
		},
		{
			name: "dated variant of requested is not substitution",
			fact: ResponseModelFact{RequestedModel: "claude-haiku-4-5", UpstreamModel: "claude-haiku-4-5", ReturnedModel: "claude-haiku-4-5-20251001"},
			want: false,
		},
		{
			name: "dated variant of upstream model is not substitution",
			fact: ResponseModelFact{RequestedModel: "alias-a", UpstreamModel: "claude-haiku-4-5", ReturnedModel: "claude-haiku-4-5-20251001"},
			want: false,
		},
		{
			name: "provider path prefix is not substitution",
			fact: ResponseModelFact{RequestedModel: "gpt-6-luna", UpstreamModel: "gpt-6-luna", ReturnedModel: "openai/gpt-6-luna"},
			want: false,
		},
		{
			name: "case difference is not substitution",
			fact: ResponseModelFact{RequestedModel: "GPT-6-Luna", UpstreamModel: "gpt-6-luna", ReturnedModel: "gpt-6-luna"},
			want: false,
		},
		{
			name: "claude 5-5 downgraded to 4-5 is substitution",
			fact: ResponseModelFact{RequestedModel: "claude-haiku-5-5", UpstreamModel: "claude-haiku-5-5", ReturnedModel: "claude-haiku-4-5-20251001"},
			want: true,
		},
		{
			name: "gpt luna served as sol is substitution",
			fact: ResponseModelFact{RequestedModel: "gpt-6-luna", UpstreamModel: "gpt-6-luna", ReturnedModel: "gpt-6-sol"},
			want: true,
		},
		{
			name: "terra served as sol is substitution",
			fact: ResponseModelFact{RequestedModel: "gpt-6.1-terra", UpstreamModel: "gpt-6.1-terra", ReturnedModel: "gpt-6.1-sol"},
			want: true,
		},
		{
			name: "unrelated model is substitution",
			fact: ResponseModelFact{RequestedModel: "model-a", UpstreamModel: "model-a", ReturnedModel: "other-model"},
			want: true,
		},
		{
			name: "whitespace returned is not evidence",
			fact: ResponseModelFact{RequestedModel: "model-a", UpstreamModel: "model-a", ReturnedModel: "   "},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ResponseModelSubstituted(tc.fact))
		})
	}
}

// TestSubstitutionAnnotationSubjectContract locks the three-part annotation
// contract: the annotated subject is always the model the caller ASKED for,
// never the model the upstream actually served. Facts A->B and C->B therefore
// annotate A and C respectively; a direct B->B call annotates nothing even
// though B is the target of the other two observations.
func TestSubstitutionAnnotationSubjectContract(t *testing.T) {
	const (
		A = "gpt-6-luna"
		B = "gpt-6-sol"
		C = "gpt-6.1-terra"
	)
	// A->B, C->B and B->B observed together on one channel. Only A and C are
	// annotation subjects; B must stay clean because calling B served B.
	facts := []struct {
		name    string
		fact    ResponseModelFact
		subject bool
	}{
		{"A called served B -> annotate A", ResponseModelFact{RequestedModel: A, UpstreamModel: A, ReturnedModel: B}, true},
		{"C called served B -> annotate C", ResponseModelFact{RequestedModel: C, UpstreamModel: C, ReturnedModel: B}, true},
		{"B called served B -> annotate nobody", ResponseModelFact{RequestedModel: B, UpstreamModel: B, ReturnedModel: B}, false},
	}
	for _, tc := range facts {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.subject, ResponseModelSubstituted(tc.fact),
				"annotation subject must be the requested model, not the returned target")
		})
	}

	// A->B via a channel mapping (requested alias A, upstream target B) still
	// annotates A: the caller asked for A but B was served. B itself remains
	// clean when it is called directly.
	mapped := ResponseModelFact{RequestedModel: "alias-a", UpstreamModel: B, ReturnedModel: B}
	assert.False(t, ResponseModelSubstituted(mapped),
		"a configured mapping A->B that served B is expected behaviour, not a substitution")
}

func TestResponseModelFromLogOther(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		ok   bool
		want ResponseModelFact
	}{
		{
			name: "valid observation",
			raw:  `{"response_model":{"requested_model":"gpt-6-luna","upstream_model":"gpt-6-luna","returned_model":"gpt-6-sol"}}`,
			ok:   true,
			want: ResponseModelFact{RequestedModel: "gpt-6-luna", UpstreamModel: "gpt-6-luna", ReturnedModel: "gpt-6-sol"},
		},
		{name: "no response model", raw: `{"model_ratio":1}`},
		{name: "malformed json", raw: `{bad json`},
		{name: "null response model", raw: `{"response_model":null}`},
		{name: "empty", raw: ``},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := responseModelFromLogOther(tc.raw)
			assert.Equal(t, tc.ok, ok)
			if tc.ok {
				assert.Equal(t, tc.want, got)
			}
		})
	}
}

func TestListChannelModelSubstitutionsCheckedFailsClosedWithoutLogDB(t *testing.T) {
	previous := LOG_DB
	LOG_DB = nil
	t.Cleanup(func() { LOG_DB = previous })

	items, err := ListChannelModelSubstitutionsChecked(42, 100)
	require.ErrorContains(t, err, "log database is not initialized")
	require.Nil(t, items)
}
