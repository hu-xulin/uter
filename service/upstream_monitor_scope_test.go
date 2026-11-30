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
)

// Round-two defect #5 / case M10/M11: at execution time the saved task models
// must be re-checked against the channel's CURRENT selling models. A model that
// was removed or taken offline after the task was created must not be probed or
// reported as a valid sale; only the intersection is monitored.
func TestReconcileMonitorModelsWithChannelDropsOfflineModels(t *testing.T) {
	taskModels := []string{"sold-a", "sold-b", "now-offline"}
	channelModels := []string{"sold-a", "sold-b", "newly-added"}

	got := reconcileMonitorModelsWithChannel(taskModels, channelModels)
	assert.Equal(t, []string{"sold-a", "sold-b"}, got,
		"offline model removed, newly-added model not silently added to an explicit selection")
}

// If the task saved no explicit selection, the channel's full current set is
// the scope (select-all semantics).
func TestReconcileMonitorModelsWithChannelFallsBackToAll(t *testing.T) {
	got := reconcileMonitorModelsWithChannel(nil, []string{"a", "b"})
	assert.Equal(t, []string{"a", "b"}, got)
}

// An empty channel set is a fail-closed signal, not "probe everything".
func TestReconcileMonitorModelsWithChannelEmptyChannel(t *testing.T) {
	got := reconcileMonitorModelsWithChannel([]string{"a"}, nil)
	assert.Empty(t, got, "offline/empty channel must not fall back to task models")
}

// Trim and dedupe are applied consistently.
func TestReconcileMonitorModelsWithChannelTrims(t *testing.T) {
	got := reconcileMonitorModelsWithChannel([]string{" a ", "a", "b"}, []string{"a", "b"})
	require.Equal(t, []string{"a", "b"}, got)
}
