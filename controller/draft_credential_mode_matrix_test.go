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
	"strings"
	"testing"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// Input-space matrix for every create-wizard draft (Alibaba Bailian and Uter
// Route both go through here). The key textarea can carry blank lines,
// duplicates, whitespace and autofilled values; the mode decides how many keys
// are retained and whether the channel is marked multi-key.
func TestNormalizeDraftCredentialModeMatrix(t *testing.T) {
	cases := []struct {
		name      string
		key       string
		mode      string
		wantKey   string
		wantMulti bool
		wantSize  int
		wantErr   bool
	}{
		{
			name: "single keeps first key", key: "sk-a\nsk-b", mode: "single",
			wantKey: "sk-a", wantMulti: false, wantSize: 0,
		},
		{
			name: "empty mode behaves as single", key: "sk-a\nsk-b", mode: "",
			wantKey: "sk-a", wantMulti: false, wantSize: 0,
		},
		{
			name: "single trims and drops blanks", key: "  \n  sk-a  \n", mode: "single",
			wantKey: "sk-a", wantMulti: false, wantSize: 0,
		},
		{
			name: "single with all blank keeps empty key", key: "  \n\n", mode: "single",
			wantKey: "  \n\n", wantMulti: false, wantSize: 0,
		},
		{
			name: "multi keeps all unique keys", key: "sk-a\nsk-b\nsk-c", mode: "multi_to_single",
			wantKey: "sk-a\nsk-b\nsk-c", wantMulti: true, wantSize: 3,
		},
		{
			name: "multi trims whitespace", key: "  sk-a  \n\tsk-b\n", mode: "multi_to_single",
			wantKey: "sk-a\nsk-b", wantMulti: true, wantSize: 2,
		},
		{
			name: "multi deduplicates", key: "sk-a\nsk-a\nsk-b", mode: "multi_to_single",
			wantKey: "sk-a\nsk-b", wantMulti: true, wantSize: 2,
		},
		{
			name: "multi drops blank lines", key: "sk-a\n\n  \nsk-b", mode: "multi_to_single",
			wantKey: "sk-a\nsk-b", wantMulti: true, wantSize: 2,
		},
		{
			name: "multi with no key is rejected", key: "  \n", mode: "multi_to_single",
			wantErr: true,
		},
		{
			name: "unknown mode is rejected", key: "sk-a", mode: "garbage",
			wantErr: true,
		},
		{
			name: "batch mode keeps keys for rotation", key: "sk-a\nsk-b", mode: "batch",
			wantKey: "sk-a\nsk-b", wantMulti: true, wantSize: 2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info := &model.ChannelInfo{}
			key := tc.key
			err := normalizeDraftCredentialMode(info, &key, tc.mode, constant.MultiKeyModePolling)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (key=%q)", key)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if key != tc.wantKey {
				t.Fatalf("key = %q, want %q", key, tc.wantKey)
			}
			if info.IsMultiKey != tc.wantMulti {
				t.Fatalf("IsMultiKey = %v, want %v", info.IsMultiKey, tc.wantMulti)
			}
			if tc.wantMulti && info.MultiKeySize != tc.wantSize {
				t.Fatalf("MultiKeySize = %d, want %d", info.MultiKeySize, tc.wantSize)
			}
		})
	}
}

func TestNormalizeDraftCredentialModeOversizedKeyRejected(t *testing.T) {
	info := &model.ChannelInfo{}
	key := strings.Repeat("x", maxDraftKeyBytes+1)
	if err := normalizeDraftCredentialMode(info, &key, "multi_to_single", constant.MultiKeyModePolling); err == nil {
		t.Fatal("oversized key must be rejected")
	}
}
