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
	"os"
	"strings"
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

// TestUterRouteSyncFailureBackoffIsPersisted 是根因回归锁。失败退避如果只
// 更新局部 state 而不写回 states.Channels，下一分钟 tick 仍会读到旧的
// NextAttemptAt=0，导致坏渠道 forever 每 60 秒重试并刷 "upstream sync failed"
// 日志。这里静态核对每个 advance(..., false, ...) 之后、continue 之前都有写回。
func TestUterRouteSyncFailureBackoffIsPersisted(t *testing.T) {
	src, err := os.ReadFile("uterroute_upstream_task.go")
	if err != nil {
		t.Fatalf("read task source: %v", err)
	}
	lines := strings.Split(string(src), "\n")
	for i, line := range lines {
		if !strings.Contains(line, "advanceUterRouteChannelSyncState(&state, false, now)") {
			continue
		}
		// 向后看到最近的 continue/块结束，期间必须出现 state 写回。
		windowEnd := i + 4
		if windowEnd > len(lines) {
			windowEnd = len(lines)
		}
		window := strings.Join(lines[i+1:windowEnd], "\n")
		require.Contains(t, window, "states.Channels[",
			"line %d: failure backoff must be persisted before continue, otherwise the channel retries every minute", i+1)
	}
}

// TestPriceUpdateRunSnapshotGuardUsesIdSpaceAwareLookup 固定跨 id 空间的根因：
// 价格版本发布门禁在 channel==nil 时按 run.ChannelID 回读渠道，若为
// GetChannelById 只查 relay channels，则 channel_settings 渠道会 record not
// found，整个发布被阻断并反复失败。必须走 id-space-aware helper。
func TestPriceUpdateRunSnapshotGuardUsesIdSpaceAwareLookup(t *testing.T) {
	src, err := os.ReadFile("price_update_run.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	require.Contains(t, string(src), "model.GetChannelByIDForPricing(run.ChannelID, true)",
		"snapshot guard must resolve both relay and settings id spaces")
	require.NotContains(t, string(src), "model.GetChannelById(run.ChannelID, true)",
		"relay-only lookup would break settings channels on every price publish")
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
