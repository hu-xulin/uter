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
)

// Input-space matrix for substitution classification. A dated/variant alias of
// the requested model is NOT a substitution; a different model family or
// version is. Operators must not be told "被替换" for a harmless alias.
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
