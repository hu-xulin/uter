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

	"github.com/stretchr/testify/require"
)

func TestManualSelectionDoesNotExpand(t *testing.T) {
	selected := map[string]string{"id-a": "model-a", "id-b": "model-b"}
	upstream := map[string]string{"id-a": "model-a", "id-b": "model-b", "id-c": "model-c"}
	result := ApplyModelSelection(ChannelModelListModeManual, selected, upstream, nil)
	require.ElementsMatch(t, []string{"id-a", "id-b"}, result.Selected)
	require.NotContains(t, result.Selected, "id-c")
	require.Empty(t, result.Added)
}

func TestModelSelectionMatrix(t *testing.T) {
	cases := []struct {
		name          string
		mode          string
		selected      map[string]string
		upstream      map[string]string
		previous      map[string]string
		wantSelected  []string
		wantMissing   []string
		wantAdded     []string
		wantRecovered []string
	}{
		{
			name: "manual all present", mode: ChannelModelListModeManual,
			selected: map[string]string{"a": "model-a"}, upstream: map[string]string{"a": "model-a"},
			wantSelected: []string{"a"},
		},
		{
			name: "manual upstream missing", mode: ChannelModelListModeManual,
			selected:     map[string]string{"a": "model-a", "b": "model-b"},
			upstream:     map[string]string{"a": "model-a"},
			wantSelected: []string{"a", "b"}, wantMissing: []string{"b"},
		},
		{
			name: "manual recovered", mode: ChannelModelListModeManual,
			selected: map[string]string{"a": "model-a"}, upstream: map[string]string{"a": "model-a"},
			previous:     map[string]string{},
			wantSelected: []string{"a"}, wantRecovered: []string{"a"},
		},
		{
			name: "manual upstream added", mode: ChannelModelListModeManual,
			selected:     map[string]string{"a": "model-a"},
			upstream:     map[string]string{"a": "model-a", "c": "model-c"},
			wantSelected: []string{"a"},
		},
		{
			name: "manual similar name different id", mode: ChannelModelListModeManual,
			selected:     map[string]string{"id-1": "model-a"},
			upstream:     map[string]string{"id-2": "model-a"},
			wantSelected: []string{"id-1"}, wantMissing: []string{"id-1"},
		},
		{
			name: "manual id changed", mode: ChannelModelListModeManual,
			selected:     map[string]string{"id-old": "model-a"},
			upstream:     map[string]string{"id-new": "model-a"},
			wantSelected: []string{"id-old"}, wantMissing: []string{"id-old"},
		},
		{
			name: "manual renamed same id", mode: ChannelModelListModeManual,
			selected:     map[string]string{"id-1": "model-a"},
			upstream:     map[string]string{"id-1": "model-a-v2"},
			wantSelected: []string{"id-1"},
		},
		{
			name: "follow all", mode: ChannelModelListModeUpstream,
			selected:     map[string]string{"a": "model-a"},
			upstream:     map[string]string{"a": "model-a", "b": "model-b"},
			wantSelected: []string{"a", "b"}, wantAdded: []string{"b"},
		},
		{
			name: "follow all removed", mode: ChannelModelListModeUpstream,
			selected:     map[string]string{"a": "model-a", "b": "model-b"},
			upstream:     map[string]string{"a": "model-a"},
			wantSelected: []string{"a"}, wantMissing: []string{"b"},
		},
		{
			name: "unknown mode fails closed to manual", mode: "bogus",
			selected:     map[string]string{"a": "model-a"},
			upstream:     map[string]string{"a": "model-a", "b": "model-b"},
			wantSelected: []string{"a"},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyModelSelection(tt.mode, tt.selected, tt.upstream, tt.previous)
			require.ElementsMatch(t, tt.wantSelected, result.Selected)
			require.ElementsMatch(t, tt.wantMissing, result.Missing)
			require.ElementsMatch(t, tt.wantAdded, result.Added)
			require.ElementsMatch(t, tt.wantRecovered, result.Recovered)
		})
	}
}
