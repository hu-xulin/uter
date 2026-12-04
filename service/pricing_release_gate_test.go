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
	"context"
	"testing"

	"github.com/uter-ai/uter/model"
)

func gateApproval() (PricingApproval, ApprovalBindingTarget) {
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
	return approval, target
}

func passingGateInput(mode ReleaseMode) PricingReleaseGateInput {
	approval, target := gateApproval()
	evidence := passingEvidence()
	evidence.PriceVersionID = "rel-42-1"
	evidence.ContentHash = "sha256-abc"
	return PricingReleaseGateInput{
		Mode:                  mode,
		FromStatus:            model.PricingApproved,
		ToStatus:              model.PricingPublishing,
		Evidence:              evidence,
		Approval:              &approval,
		ApprovalTarget:        target,
		ApproverID:            "user-200",
		RequireDifferentActor: true,
		PolicyAllowsAuto:      true,
		HasUnresolvedP0:       false,
	}
}

func TestEvaluatePricingReleaseGateAllowed(t *testing.T) {
	for _, mode := range []ReleaseMode{ReleaseManual, ReleaseAuto, ReleaseEmergency} {
		t.Run(string(mode), func(t *testing.T) {
			got := EvaluatePricingReleaseGate(context.Background(), passingGateInput(mode))
			if !got.Allowed {
				t.Fatalf("mode %s denied: reason=%s status=%s", mode, got.Reason, got.ReleaseStatus)
			}
			if got.ReleaseStatus != model.PricingPublishing {
				t.Fatalf("target status = %s, want PUBLISHING", got.ReleaseStatus)
			}
		})
	}
}

type gateDenyCase struct {
	name   string
	mutate func(*PricingReleaseGateInput)
	want   model.PricingReleaseStatus
}

func TestEvaluatePricingReleaseGateDenyMatrix(t *testing.T) {
	cases := []gateDenyCase{
		{"illegal_status_skip", func(i *PricingReleaseGateInput) {
			i.FromStatus = model.PricingDraft
			i.ToStatus = model.PricingPublished
		}, model.PricingBlocked},
		{"validation_failed_cannot_publish", func(i *PricingReleaseGateInput) {
			i.FromStatus = model.PricingValidationFailed
			i.ToStatus = model.PricingPublished
		}, model.PricingBlocked},
		{"blocking_check_exchange_rate", func(i *PricingReleaseGateInput) {
			i.Evidence.ExchangeRateValid = false
		}, model.PricingBlocked},
		{"blocking_check_monitoring_p0", func(i *PricingReleaseGateInput) {
			i.Evidence.MonitoringRisk = MonitoringRiskP0
		}, model.PricingBlocked},
		{"manual_missing_approval", func(i *PricingReleaseGateInput) {
			i.Approval = nil
		}, model.PricingPendingApproval},
		{"manual_approval_hash_changed", func(i *PricingReleaseGateInput) {
			i.Approval.PriceContentHash = "sha256-tampered"
		}, model.PricingBlocked},
		{"manual_approval_not_approved", func(i *PricingReleaseGateInput) {
			i.Approval.ApprovalStatus = PricingApprovalPending
		}, model.PricingBlocked},
		{"manual_self_approval", func(i *PricingReleaseGateInput) {
			i.ApproverID = i.Approval.ApplicantID
		}, model.PricingBlocked},
		{"auto_policy_disabled_goes_pending", func(i *PricingReleaseGateInput) {
			i.Mode = ReleaseAuto
			i.PolicyAllowsAuto = false
		}, model.PricingPendingApproval},
		{"auto_unresolved_p0_goes_pending", func(i *PricingReleaseGateInput) {
			i.Mode = ReleaseAuto
			i.HasUnresolvedP0 = true
		}, model.PricingPendingApproval},
		{"emergency_cannot_bypass_hash", func(i *PricingReleaseGateInput) {
			i.Mode = ReleaseEmergency
			i.Evidence.VersionHashMatches = false
		}, model.PricingBlocked},
		{"unknown_mode", func(i *PricingReleaseGateInput) {
			i.Mode = ReleaseMode("MYSTERY")
		}, model.PricingBlocked},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := passingGateInput(ReleaseManual)
			tc.mutate(&input)
			got := EvaluatePricingReleaseGate(context.Background(), input)
			if got.Allowed {
				t.Fatalf("must be denied, got allowed (status=%s)", got.ReleaseStatus)
			}
			if got.ReleaseStatus != tc.want {
				t.Fatalf("status=%s want=%s (reason=%s)", got.ReleaseStatus, tc.want, got.Reason)
			}
		})
	}
}

func TestEvaluatePricingReleaseGateEmergencyNeedsReason(t *testing.T) {
	// 紧急发布即使放行，也不得绕过阻断项；版本哈希错误必须阻断。
	input := passingGateInput(ReleaseEmergency)
	input.Evidence.VersionHashMatches = false
	input.Evidence.MonitoringRisk = MonitoringRiskP0
	got := EvaluatePricingReleaseGate(context.Background(), input)
	if got.Allowed {
		t.Fatal("emergency release must not bypass blocking checks")
	}
	if got.Reason == "" {
		t.Fatal("denied emergency release must carry a reason for audit")
	}
}
