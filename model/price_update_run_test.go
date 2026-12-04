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
package model

import (
	"errors"
	"sync"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
)

func TestPriceUpdateStateTransition(t *testing.T) {
	tests := []struct {
		from PriceUpdateRunStatus
		to   PriceUpdateRunStatus
		want bool
	}{
		{RunPending, RunRunning, true},
		{RunPending, RunCancelled, true},
		{RunPending, RunFetched, false},
		{RunRunning, RunFetched, true},
		{RunRunning, RunFailed, true},
		{RunRunning, RunBlocked, true},
		{RunRunning, RunValidated, false},
		{RunFetched, RunValidated, true},
		{RunFetched, RunFailed, true},
		{RunFetched, RunPublishing, false},
		{RunValidated, RunChangeDetected, true},
		{RunValidated, RunCompleted, true},
		{RunValidated, RunBlocked, true},
		{RunValidated, RunPublishing, false},
		{RunValidated, RunFailed, false},
		{RunChangeDetected, RunAwaitingApproval, true},
		{RunChangeDetected, RunPublishing, true},
		{RunChangeDetected, RunBlocked, true},
		{RunChangeDetected, RunCompleted, false},
		{RunChangeDetected, RunInvalidated, true},
		{RunChangeDetected, RunFailed, true},
		{RunAwaitingApproval, RunPublishing, true},
		{RunAwaitingApproval, RunCancelled, true},
		{RunAwaitingApproval, RunInvalidated, true},
		{RunAwaitingApproval, RunChangeDetected, false},
		{RunPublishing, RunPublished, true},
		{RunPublishing, RunFailed, true},
		{RunPublishing, RunBlocked, true},
		{RunPublishing, RunRunning, false},
		{RunPublished, RunCompleted, true},
		{RunPublished, RunPartiallyCompleted, true},
		{RunPublished, RunFailed, false},
		{RunCompleted, RunRunning, false},
		{RunPartiallyCompleted, RunRunning, false},
		{RunFailed, RunPublishing, false},
		{RunFailed, RunRunning, false},
		{RunBlocked, RunRunning, false},
		{RunCancelled, RunPending, false},
		{RunInvalidated, RunPublishing, false},
	}
	for _, tt := range tests {
		if got := CanTransition(tt.from, tt.to); got != tt.want {
			t.Errorf("CanTransition(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.want)
		}
	}
}

// TestPriceUpdateStateTransitionMatrixIsComplete 锁定迁移表本身：
// 每个状态的所有出边必须恰好等于白名单，任何放宽都会被发现。
func TestPriceUpdateStateTransitionMatrixIsComplete(t *testing.T) {
	all := []PriceUpdateRunStatus{
		RunPending, RunRunning, RunFetched, RunValidated, RunChangeDetected,
		RunAwaitingApproval, RunPublishing, RunPublished, RunCompleted,
		RunPartiallyCompleted, RunFailed, RunBlocked, RunCancelled, RunInvalidated,
	}
	for _, from := range all {
		actual := make([]string, 0)
		for _, to := range all {
			if CanTransition(from, to) {
				actual = append(actual, string(to))
			}
		}
		if IsTerminalPriceUpdateRun(from) {
			require.Empty(t, actual, "terminal state %s must have no outgoing transition", from)
		}
		for _, to := range actual {
			require.Contains(t, priceUpdateRunTransitions[from], PriceUpdateRunStatus(to))
		}
		require.Len(t, actual, len(priceUpdateRunTransitions[from]),
			"transition table for %s changed unexpectedly: %v", from, actual)
	}
}

func TestParsePriceUpdateRunStatusFailClosed(t *testing.T) {
	require.Equal(t, RunRunning, ParsePriceUpdateRunStatus(" running "))
	require.Equal(t, RunInvalidated, ParsePriceUpdateRunStatus("INVALIDATED"))
	require.Equal(t, RunBlocked, ParsePriceUpdateRunStatus(""))
	require.Equal(t, RunBlocked, ParsePriceUpdateRunStatus("bogus"))
	require.False(t, IsKnownPriceUpdateRunStatus(PriceUpdateRunStatus("bogus")))
	require.False(t, IsKnownPriceUpdateRunStatus(PriceUpdateRunStatus(" running ")))
}

func freshPriceUpdateRunDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&PriceUpdateRun{}))
	return db
}

func testPriceUpdateSnapshot() PriceUpdateSnapshot {
	return PriceUpdateSnapshot{
		RunID:                      "run-1",
		ChannelID:                  7,
		ModelScopeVersion:          "scope-v1",
		ChannelAccountVersion:      "account-v1",
		OfficialPricePolicyVersion: "official-v1",
		ChannelPricePolicyVersion:  "channel-v1",
		PricingRuleVersion:         "rule-v1",
		ExchangeRateVersion:        "fx-v1",
		ModelSelectionMode:         "manual",
		BillingDimensionsVersion:   "dims-v1",
		StartedAt:                  1000,
	}.FrozenWithHash()
}

func TestPriceUpdateSnapshotConfigHashDeterministic(t *testing.T) {
	snapshot := testPriceUpdateSnapshot()
	require.NotEmpty(t, snapshot.ConfigHash)
	require.Equal(t, snapshot.ConfigHash, ComputePriceUpdateConfigHash(snapshot))
	// 身份字段不参与摘要
	other := snapshot
	other.RunID = "run-2"
	other.StartedAt = 9999
	require.Equal(t, snapshot.ConfigHash, ComputePriceUpdateConfigHash(other))
	// 任一配置字段变化都会改变摘要
	changed := snapshot
	changed.PricingRuleVersion = "rule-v2"
	require.NotEqual(t, snapshot.ConfigHash, ComputePriceUpdateConfigHash(changed))
}

func TestPriceUpdateSnapshotDriftDetection(t *testing.T) {
	base := testPriceUpdateSnapshot()
	cases := []struct {
		name     string
		mutate   func(*PriceUpdateSnapshot)
		wantKeys []string
	}{
		{"no drift", func(*PriceUpdateSnapshot) {}, nil},
		{"model identity", func(s *PriceUpdateSnapshot) { s.ModelScopeVersion = "scope-v2" }, []string{"model_scope"}},
		{"channel account", func(s *PriceUpdateSnapshot) { s.ChannelAccountVersion = "account-v2" }, []string{"channel_account"}},
		{"official policy", func(s *PriceUpdateSnapshot) { s.OfficialPricePolicyVersion = "official-v2" }, []string{"official_price_policy"}},
		{"channel policy", func(s *PriceUpdateSnapshot) { s.ChannelPricePolicyVersion = "channel-v2" }, []string{"channel_price_policy"}},
		{"pricing rule", func(s *PriceUpdateSnapshot) { s.PricingRuleVersion = "rule-v2" }, []string{"pricing_rule"}},
		{"exchange rate", func(s *PriceUpdateSnapshot) { s.ExchangeRateVersion = "fx-v2" }, []string{"exchange_rate"}},
		{"selection mode", func(s *PriceUpdateSnapshot) { s.ModelSelectionMode = "upstream" }, []string{"model_selection_mode"}},
		{"billing dimensions", func(s *PriceUpdateSnapshot) { s.BillingDimensionsVersion = "dims-v2" }, []string{"billing_dimensions"}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			current := base
			tt.mutate(&current)
			require.Equal(t, tt.wantKeys, SnapshotDrift(base, current))
		})
	}
}

func TestPriceUpdateRunTransitionPersistsActorAndCAS(t *testing.T) {
	db := freshPriceUpdateRunDB(t)
	snapshot := testPriceUpdateSnapshot()
	raw, err := common.Marshal(snapshot)
	require.NoError(t, err)
	run := PriceUpdateRun{
		RunID:         snapshot.RunID,
		ChannelID:     snapshot.ChannelID,
		TaskID:        "task-1",
		Status:        RunPending,
		TriggeredBy:   "scheduler",
		TriggerReason: "interval",
		SnapshotJSON:  string(raw),
		ConfigHash:    snapshot.ConfigHash,
	}
	require.NoError(t, CreatePriceUpdateRun(db, run))
	require.NoError(t, TransitionPriceUpdateRun(db, run.RunID, RunPending, RunRunning, "worker-a", nil))

	got, err := GetPriceUpdateRun(db, run.RunID)
	require.NoError(t, err)
	require.Equal(t, RunRunning, got.Status)
	require.Equal(t, "worker-a", got.Actor)

	// 过期 from 状态 CAS 失败；非法跳转不落库；空 actor 被拒绝。
	require.ErrorIs(t, TransitionPriceUpdateRun(db, run.RunID, RunPending, RunRunning, "worker-b", nil), ErrPriceUpdateRunConflict)
	require.ErrorIs(t, TransitionPriceUpdateRun(db, run.RunID, RunRunning, RunPublished, "worker-b", nil), ErrPriceUpdateRunInvalidState)
	require.ErrorIs(t, TransitionPriceUpdateRun(db, run.RunID, RunRunning, RunFetched, " ", nil), ErrPriceUpdateRunNotFound)

	decoded, err := got.DecodeSnapshot()
	require.NoError(t, err)
	require.Equal(t, snapshot.ConfigHash, decoded.ConfigHash)
}

func TestPriceUpdateRunTerminalCannotResume(t *testing.T) {
	db := freshPriceUpdateRunDB(t)
	run := PriceUpdateRun{RunID: "run-terminal", ChannelID: 1, Status: RunFailed}
	require.NoError(t, CreatePriceUpdateRun(db, run))
	err := TransitionPriceUpdateRun(db, run.RunID, RunFailed, RunPublishing, "worker", nil)
	require.ErrorIs(t, err, ErrPriceUpdateRunInvalidState)
}

func TestPriceUpdateRunConcurrentCASOnlyOneWins(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:price_run_cas?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&PriceUpdateRun{}))
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	require.NoError(t, CreatePriceUpdateRun(db, PriceUpdateRun{RunID: "run-cas", ChannelID: 1, Status: RunPending}))

	const workers = 8
	var wg sync.WaitGroup
	results := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results <- TransitionPriceUpdateRun(db, "run-cas", RunPending, RunRunning, "worker-"+string(rune('a'+idx)), nil)
		}(i)
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else {
			require.True(t, errors.Is(err, ErrPriceUpdateRunConflict))
		}
	}
	require.Equal(t, 1, success, "exactly one worker may claim a PENDING run")

	got, err := GetPriceUpdateRun(db, "run-cas")
	require.NoError(t, err)
	require.Equal(t, RunRunning, got.Status)
}

func TestPriceUpdateRunSnapshotTamperFailClosed(t *testing.T) {
	db := freshPriceUpdateRunDB(t)
	snapshot := testPriceUpdateSnapshot()
	tampered := snapshot
	tampered.PricingRuleVersion = "rule-tampered"
	raw, err := common.Marshal(tampered)
	require.NoError(t, err)
	run := PriceUpdateRun{RunID: "run-tampered", ChannelID: 1, Status: RunPending, SnapshotJSON: string(raw), ConfigHash: snapshot.ConfigHash}
	require.NoError(t, CreatePriceUpdateRun(db, run))
	got, err := GetPriceUpdateRun(db, run.RunID)
	require.NoError(t, err)
	_, err = got.DecodeSnapshot()
	require.ErrorIs(t, err, ErrPriceUpdateRunSnapshot)
}
