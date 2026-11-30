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
package controller

import (
	"reflect"
	"testing"
)

// Input-space matrix for the Uter.api key cleaner, the single boundary where
// operator-entered keys become stored credentials. Blank keys must not become
// usable credentials and duplicates must collapse without reordering.
func TestNormalizeUterAPIKeysMatrix(t *testing.T) {
	cases := []struct {
		name  string
		input []string
		want  []string
	}{
		{name: "nil keeps empty", input: nil, want: []string{}},
		{name: "empty slice", input: []string{}, want: []string{}},
		{name: "single key", input: []string{"sk-a"}, want: []string{"sk-a"}},
		{
			name:  "trim surrounding whitespace",
			input: []string{"  sk-a  ", "\tsk-b\n"},
			want:  []string{"sk-a", "sk-b"},
		},
		{
			name:  "blank and whitespace-only dropped",
			input: []string{"", "   ", "\t\n", "sk-a"},
			want:  []string{"sk-a"},
		},
		{
			name:  "duplicates collapse after trim",
			input: []string{"sk-a", " sk-a ", "sk-b", "sk-a"},
			want:  []string{"sk-a", "sk-b"},
		},
		{
			name:  "order preserved",
			input: []string{"sk-z", "sk-a", "sk-m"},
			want:  []string{"sk-z", "sk-a", "sk-m"},
		},
		{
			name:  "all blank returns empty",
			input: []string{"", "  ", "\n"},
			want:  []string{},
		},
		{
			name:  "autofill single value",
			input: []string{"sk-autofilled"},
			want:  []string{"sk-autofilled"},
		},
		{
			name:  "internal whitespace preserved",
			input: []string{"sk with space"},
			want:  []string{"sk with space"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeUterAPIKeys(tc.input)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("normalizeUterAPIKeys(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

// The cleaner must not mutate the caller's slice: the wizard reuses the same
// key list across retries and status checks.
func TestNormalizeUterAPIKeysDoesNotMutateInput(t *testing.T) {
	input := []string{"  sk-a  ", "sk-b", ""}
	original := append([]string(nil), input...)
	_ = normalizeUterAPIKeys(input)
	if !reflect.DeepEqual(input, original) {
		t.Fatalf("input mutated: got %q, want %q", input, original)
	}
}
