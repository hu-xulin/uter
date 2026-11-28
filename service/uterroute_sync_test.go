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
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestUterRouteUpstreamSyncProcessLockExcludesConcurrentSync(t *testing.T) {
	release, acquired := AcquireUterRouteUpstreamSyncProcessLock()
	require.True(t, acquired)
	t.Cleanup(release)

	_, acquired = AcquireUterRouteUpstreamSyncProcessLock()
	require.False(t, acquired, "manual sync must not race the scheduled task")
}

func TestAdvanceUterRouteChannelSyncStateTracksBackoff(t *testing.T) {
	now := time.Now().UTC()
	state := uterRouteChannelSyncState{OfficialSyncAt: now.Add(-time.Hour).Unix()}

	advanceUterRouteChannelSyncState(&state, false, now)
	require.Equal(t, 1, state.Failures)
	require.Equal(t, now.Add(time.Minute).Unix(), state.NextAttemptAt)

	advanceUterRouteChannelSyncState(&state, false, now)
	require.Equal(t, 2, state.Failures)
	require.Equal(t, now.Add(2*time.Minute).Unix(), state.NextAttemptAt)

	advanceUterRouteChannelSyncState(&state, true, now)
	require.Zero(t, state.Failures)
	require.Zero(t, state.NextAttemptAt)
	require.Equal(t, now.Add(-time.Hour).Unix(), state.OfficialSyncAt, "success must not rewrite the last sync timestamp")
}

// The ratio login sync engine was retired in favour of the public pricing
// adapter in upstream_uterroute.go. roundRatioValue is still used by that
// path, so its rounding contract stays covered here; the engine-specific
// compute-target tests went away together with the engine.
func TestRoundRatioValue(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{1.75, 1.75},
		{0.027550000000000002, 0.02755},
		{3.000750187547124, 3.0007501875},
		{0, 0},
	}
	for _, c := range cases {
		if got := roundRatioValue(c.in); !nearlyEqualSync(got, c.want) {
			t.Errorf("roundRatioValue(%v) = %v, want %v", c.in, got, c.want)
		}
	}
	if got := roundRatioValue(math.NaN()); !math.IsNaN(got) {
		t.Errorf("roundRatioValue(NaN) = %v, want NaN", got)
	}
}
