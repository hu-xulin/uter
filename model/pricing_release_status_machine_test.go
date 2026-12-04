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
	"sync/atomic"
	"testing"
)

func TestCanTransitionPricingRelease(t *testing.T) {
	tests := []struct {
		name string
		from PricingReleaseStatus
		to   PricingReleaseStatus
		want bool
	}{
		{"draft_to_validating", PricingDraft, PricingValidating, true},
		{"draft_to_published_blocked", PricingDraft, PricingPublished, false},
		{"validation_failed_to_published_blocked", PricingValidationFailed, PricingPublished, false},
		{"pending_approval_to_published_blocked", PricingPendingApproval, PricingPublished, false},
		{"validating_to_pending_approval", PricingValidating, PricingPendingApproval, true},
		{"validating_to_validation_failed", PricingValidating, PricingValidationFailed, true},
		{"validating_to_blocked", PricingValidating, PricingBlocked, true},
		{"pending_to_approved", PricingPendingApproval, PricingApproved, true},
		{"pending_to_blocked", PricingPendingApproval, PricingBlocked, true},
		{"approved_to_publishing", PricingApproved, PricingPublishing, true},
		{"approved_to_published_blocked", PricingApproved, PricingPublished, false},
		{"publishing_to_published", PricingPublishing, PricingPublished, true},
		{"publishing_to_blocked", PricingPublishing, PricingBlocked, true},
		{"published_to_superseded", PricingPublished, PricingSuperseded, true},
		{"published_to_rollback_pending", PricingPublished, PricingRollbackPending, true},
		{"published_to_blocked", PricingPublished, PricingBlocked, true},
		{"rollback_pending_to_rolled_back", PricingRollbackPending, PricingRolledBack, true},
		{"rollback_pending_to_blocked", PricingRollbackPending, PricingBlocked, true},
		{"blocked_to_published_blocked", PricingBlocked, PricingPublished, false},
		{"empty_from", "", PricingValidating, false},
		{"empty_to", PricingDraft, "", false},
		{"unknown_from", PricingReleaseStatus("MYSTERY"), PricingValidating, false},
		{"unknown_to", PricingDraft, PricingReleaseStatus("MYSTERY"), false},
		{"self_loop_draft", PricingDraft, PricingDraft, false},
		{"self_loop_published", PricingPublished, PricingPublished, false},
		{"rolled_back_terminal", PricingRolledBack, PricingPublished, false},
		{"superseded_terminal", PricingSuperseded, PricingPublished, false},
		{"skip_validating_to_approved", PricingDraft, PricingApproved, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CanTransitionPricingRelease(tt.from, tt.to); got != tt.want {
				t.Fatalf("%s -> %s: got %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestValidatePricingReleaseTransitionErrorClassification(t *testing.T) {
	tests := []struct {
		name string
		from PricingReleaseStatus
		to   PricingReleaseStatus
		want error
	}{
		{"empty", "", PricingDraft, ErrEmptyPricingReleaseStatus},
		{"unknown", PricingReleaseStatus("X"), PricingDraft, ErrUnknownPricingReleaseStatus},
		{"illegal", PricingDraft, PricingPublished, ErrIllegalPricingReleaseTransition},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePricingReleaseTransition(tt.from, tt.to)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
	if err := ValidatePricingReleaseTransition(PricingDraft, PricingValidating); err != nil {
		t.Fatalf("legal transition must pass, got %v", err)
	}
}

func TestMapLegacyPricingReleaseStatus(t *testing.T) {
	tests := []struct {
		status        string
		publishResult string
		want          PricingReleaseStatus
	}{
		{PricingReleaseStatusStaged, "", PricingApproved},
		{PricingReleaseStatusStaged, "FAILED", PricingValidationFailed},
		{PricingReleaseStatusActive, "", PricingPublished},
		{PricingReleaseStatusSuperseded, "", PricingSuperseded},
		{PricingReleaseStatusRolledBack, "", PricingRolledBack},
		{PricingReleaseStatusFailed, "", PricingValidationFailed},
		{"UNKNOWN_LEGACY", "", ""},
		{"", "", ""},
	}
	for _, tt := range tests {
		got := MapLegacyPricingReleaseStatus(tt.status, tt.publishResult)
		if got != tt.want {
			t.Fatalf("map(%q,%q)=%q want %q", tt.status, tt.publishResult, got, tt.want)
		}
	}
}

func TestPricingReleaseTransitionGuardRejectsIllegalWriteback(t *testing.T) {
	guard := NewPricingReleaseTransitionGuard(map[string]PricingReleaseStatus{
		"rel-1": PricingPublished,
	})
	// 非法状态回写：已发布版本不得回退到草稿或直接再发布。
	for _, to := range []PricingReleaseStatus{PricingDraft, PricingApproved, PricingPublished} {
		if err := guard.Transition("rel-1", to); !errors.Is(err, ErrIllegalPricingReleaseTransition) {
			t.Fatalf("published -> %s: got %v, want illegal transition", to, err)
		}
	}
	status, ok := guard.Current("rel-1")
	if !ok || status != PricingPublished {
		t.Fatalf("illegal writeback changed state: got %q ok=%v", status, ok)
	}
	// 合法转换仍生效。
	if err := guard.Transition("rel-1", PricingRollbackPending); err != nil {
		t.Fatalf("legal transition failed: %v", err)
	}
}

func TestPricingReleaseTransitionGuardConcurrentTransition(t *testing.T) {
	guard := NewPricingReleaseTransitionGuard(map[string]PricingReleaseStatus{
		"rel-1": PricingDraft,
	})
	const workers = 16
	var wg sync.WaitGroup
	var succeeded atomic.Int64
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			if err := guard.Transition("rel-1", PricingValidating); err == nil {
				succeeded.Add(1)
			}
		}()
	}
	wg.Wait()
	// 同一版本从 DRAFT 并发转换到 VALIDATING，只允许一个成功；其余因自环非法被拒。
	if succeeded.Load() != 1 {
		t.Fatalf("concurrent transition succeeded %d times, want exactly 1", succeeded.Load())
	}
	status, _ := guard.Current("rel-1")
	if status != PricingValidating {
		t.Fatalf("final status = %q, want VALIDATING", status)
	}
}

func TestPricingReleaseTransitionGuardMissingVersion(t *testing.T) {
	guard := NewPricingReleaseTransitionGuard(nil)
	if err := guard.Transition("missing", PricingValidating); !errors.Is(err, ErrPricingReleaseVersionNotFound) {
		t.Fatalf("got %v, want version not found", err)
	}
}
