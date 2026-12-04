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
	"errors"
	"testing"
)

func approvedApproval() (PricingApproval, ApprovalBindingTarget, error) {
	approval := PricingApproval{
		ID:                   "appr-1",
		PriceVersionID:       "rel-42-1",
		PriceContentHash:     "sha256-abc",
		ModelID:              "claude-sonnet-5",
		ChannelID:            42,
		BillingRuleVersion:   "rule-v2",
		ExchangeRateVersion:  "fx-v3",
		ReleasePolicyVersion: "policy-v1",
		ApplicantID:          "user-100",
		ApproverID:           "user-200",
		ApprovalStatus:       PricingApprovalApproved,
	}
	target := ApprovalBindingTarget{
		PriceVersionID:       "rel-42-1",
		PriceContentHash:     "sha256-abc",
		ModelID:              "claude-sonnet-5",
		ChannelID:            42,
		BillingRuleVersion:   "rule-v2",
		ExchangeRateVersion:  "fx-v3",
		ReleasePolicyVersion: "policy-v1",
	}
	if err := ValidateApprovalBinding(approval, target); err != nil {
		return approval, target, err
	}
	return approval, target, nil
}

func TestValidateApprovalBindingHappyPath(t *testing.T) {
	if _, _, err := approvedApproval(); err != nil {
		t.Fatalf("valid binding must pass, got %v", err)
	}
}

type approvalBindingCase struct {
	name   string
	mutate func(*PricingApproval, *ApprovalBindingTarget)
	want   error
}

func TestValidateApprovalBindingMatrix(t *testing.T) {
	cases := []approvalBindingCase{
		{"draft_changed_content_hash", func(a *PricingApproval, _ *ApprovalBindingTarget) {
			a.PriceContentHash = "sha256-after-draft-edit"
		}, ErrApprovalHashMismatch},
		{"recomputed_price_changed_hash", func(a *PricingApproval, _ *ApprovalBindingTarget) {
			a.PriceContentHash = "sha256-recomputed"
		}, ErrApprovalHashMismatch},
		{"empty_hash_rejected", func(a *PricingApproval, _ *ApprovalBindingTarget) {
			a.PriceContentHash = ""
		}, ErrApprovalHashMismatch},
		{"exchange_rate_changed_after_approval", func(a *PricingApproval, _ *ApprovalBindingTarget) {
			a.ExchangeRateVersion = "fx-v4"
		}, ErrApprovalFXVersionMismatch},
		{"billing_rule_changed_after_approval", func(a *PricingApproval, _ *ApprovalBindingTarget) {
			a.BillingRuleVersion = "rule-v3"
		}, ErrApprovalRuleVersionMismatch},
		{"release_policy_changed", func(a *PricingApproval, _ *ApprovalBindingTarget) {
			a.ReleasePolicyVersion = "policy-v2"
		}, ErrApprovalPolicyVersionMismatch},
		{"approval_record_reused_other_version", func(a *PricingApproval, tg *ApprovalBindingTarget) {
			tg.PriceVersionID = "rel-42-2"
		}, ErrApprovalVersionMismatch},
		{"approval_object_mismatch_model", func(a *PricingApproval, tg *ApprovalBindingTarget) {
			tg.ModelID = "gpt-5"
		}, ErrApprovalModelMismatch},
		{"approval_object_mismatch_channel", func(a *PricingApproval, tg *ApprovalBindingTarget) {
			tg.ChannelID = 99
		}, ErrApprovalChannelMismatch},
		{"not_approved_status", func(a *PricingApproval, _ *ApprovalBindingTarget) {
			a.ApprovalStatus = PricingApprovalPending
		}, ErrApprovalNotApproved},
		{"rejected_approval", func(a *PricingApproval, _ *ApprovalBindingTarget) {
			a.ApprovalStatus = PricingApprovalRejected
		}, ErrApprovalNotApproved},
		{"stale_approval_after_evidence_invalid", func(a *PricingApproval, _ *ApprovalBindingTarget) {
			a.ApprovalStatus = PricingApprovalStale
		}, ErrApprovalNotApproved},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			approval, target, err := approvedApproval()
			if err != nil {
				t.Fatalf("setup failed: %v", err)
			}
			tc.mutate(&approval, &target)
			if err := ValidateApprovalBinding(approval, target); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateApprovalActorMatrix(t *testing.T) {
	tests := []struct {
		name                  string
		applicant             string
		approver              string
		requireDifferentActor bool
		want                  error
	}{
		{"distinct_actors", "user-100", "user-200", true, nil},
		{"self_approval_blocked", "user-100", "user-100", true, ErrApprovalSelfApproval},
		{"self_approval_single_mode_allowed", "user-100", "user-100", false, nil},
		{"missing_approver", "user-100", "", true, ErrApprovalApproverMissing},
		{"missing_applicant", "", "user-200", true, ErrApprovalApplicantMissing},
		{"whitespace_approver", "user-100", "  ", true, ErrApprovalApproverMissing},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			approval := PricingApproval{ApplicantID: tt.applicant}
			err := ValidateApprovalActor(approval, tt.approver, tt.requireDifferentActor)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestApprovalTargetFromVersion(t *testing.T) {
	candidate := PricingVersionCandidate{
		ChannelID:    42,
		Version:      "rel-42-1",
		FXVersion:    "fx-v3",
		RuleVersions: map[string]string{"rule": "v2"},
	}
	target := ApprovalTargetFromVersion(candidate)
	if target.PriceVersionID != "rel-42-1" || target.ChannelID != 42 || target.ExchangeRateVersion != "fx-v3" {
		t.Fatalf("target not derived from candidate: %+v", target)
	}
	if target.BillingRuleVersion == "" {
		t.Fatal("rule version must be captured from frozen input")
	}
}

func TestCanApprovePricingReleaseRoleMatrix(t *testing.T) {
	tests := []struct {
		name          string
		userID        int
		role          int
		wantAdminGate bool
	}{
		{"guest", 0, 0, false},
		{"common_user", 1, 1, false},
		{"admin_role", 2, 10, true}, // 角色门槛通过，最终授权由 authz.Can 决定
		{"root_role", 3, 100, true},
		{"invalid_role", 4, 999, false},
		{"negative_role", 5, -1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 对非管理员角色，函数必须在不进入 authz.Can 的情况下直接拒绝。
			got := CanApprovePricingRelease(tt.userID, tt.role)
			if !tt.wantAdminGate && got {
				t.Fatalf("role %d must be rejected at the role gate", tt.role)
			}
		})
	}
}

func TestCanExecuteEmergencyReleaseRoleMatrix(t *testing.T) {
	tests := []struct {
		role int
		want bool
	}{
		{0, false},
		{1, false},
		{10, false},
		{100, true},
		{999, false},
	}
	for _, tt := range tests {
		if got := CanExecuteEmergencyRelease(tt.role); got != tt.want {
			t.Fatalf("role %d: got %v, want %v", tt.role, got, tt.want)
		}
	}
}
