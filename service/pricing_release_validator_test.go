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

	"github.com/uter-ai/uter/model"
)

// passingEvidence 返回全部真源通过的基准输入，测试用例在此基础上做单点破坏。
func passingEvidence() ReleaseEvidence {
	return ReleaseEvidence{
		ModelID:                "claude-sonnet-5",
		ChannelID:              42,
		PriceVersionID:         "rel-42-1",
		ContentHash:            "sha256-abc",
		EvidenceID:             "ev-1",
		EvidenceHash:           "sha256-evidence",
		VersionChecks:          []PricingVersionCheck{{Name: "official_price", Passed: true}},
		OfficialEvidenceStatus: model.PriceVerificationVerified,
		MonitoringRisk:         MonitoringRiskNone,
		ChannelEnabled:         true,
		UpstreamAccountValid:   true,
		ModelSelected:          true,
		ModelEnabled:           true,
		VersionHashMatches:     true,
		CacheCanSwitch:         true,
		ApprovalAuthorized:     true,
		ExchangeRateValid:      true,
		DimensionsComplete:     true,
	}
}

// checkByCode 返回指定检查码的结果，找不到时 fail。
func checkByCode(t *testing.T, checks []PricingReleaseCheck, code string) PricingReleaseCheck {
	t.Helper()
	for _, c := range checks {
		if c.CheckCode == code {
			return c
		}
	}
	t.Fatalf("check %s not found in %+v", code, checks)
	return PricingReleaseCheck{}
}

type releaseEvidenceCase struct {
	name     string
	code     string
	mutate   func(*ReleaseEvidence)
	wantFail bool
}

func TestReleaseEvidenceBlockingMatrix(t *testing.T) {
	cases := []releaseEvidenceCase{
		{"official_evidence_expired", CheckEffectiveUntil, func(e *ReleaseEvidence) {
			e.OfficialEvidenceStatus = model.PriceVerificationStale
		}, true},
		{"official_evidence_unverified", CheckOfficialEvidence, func(e *ReleaseEvidence) {
			e.OfficialEvidenceStatus = model.PriceVerificationUnverifiedValue
		}, true},
		{"upstream_account_invalid", CheckChannelAccount, func(e *ReleaseEvidence) {
			e.UpstreamAccountValid = false
		}, true},
		{"upstream_price_missing", CheckUpstreamPrice, func(e *ReleaseEvidence) {
			e.VersionChecks = []PricingVersionCheck{{Name: "channel_price", Passed: false, Reason: "no purchase price"}}
		}, true},
		{"billing_dimension_incomplete", CheckBillingDimensions, func(e *ReleaseEvidence) {
			e.DimensionsComplete = false
		}, true},
		{"pricing_rule_conflict", CheckPricingRule, func(e *ReleaseEvidence) {
			e.VersionChecks = []PricingVersionCheck{{Name: "billing_expr", Passed: false, Reason: "conflict"}}
		}, true},
		{"exchange_rate_invalid", CheckExchangeRate, func(e *ReleaseEvidence) {
			e.ExchangeRateValid = false
		}, true},
		{"version_hash_mismatch", CheckPriceVersion, func(e *ReleaseEvidence) {
			e.VersionHashMatches = false
		}, true},
		{"monitoring_p0", CheckBillingMonitoring, func(e *ReleaseEvidence) {
			e.MonitoringRisk = MonitoringRiskP0
		}, true},
		{"monitoring_pending", CheckBillingMonitoring, func(e *ReleaseEvidence) {
			e.MonitoringRisk = MonitoringRiskPending
		}, true},
		{"model_delisted", CheckModelAvailability, func(e *ReleaseEvidence) {
			e.ModelEnabled = false
		}, true},
		{"model_not_selected", CheckModelAvailability, func(e *ReleaseEvidence) {
			e.ModelSelected = false
		}, true},
		{"channel_disabled", CheckChannelStatus, func(e *ReleaseEvidence) {
			e.ChannelEnabled = false
		}, true},
		{"cache_cannot_switch", CheckCacheConsistency, func(e *ReleaseEvidence) {
			e.CacheCanSwitch = false
		}, true},
		{"approval_insufficient", CheckApprovalAuthorization, func(e *ReleaseEvidence) {
			e.ApprovalAuthorized = false
		}, true},
		{"model_identity_empty", CheckModelIdentity, func(e *ReleaseEvidence) {
			e.ModelID = "   "
		}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := passingEvidence()
			tc.mutate(&ev)
			checks := ValidateReleaseEvidence(ev)
			c := checkByCode(t, checks, tc.code)
			if c.Passed == tc.wantFail {
				t.Fatalf("%s: passed=%v wantFail=%v (blocking=%v msg=%s)",
					tc.code, c.Passed, tc.wantFail, c.Blocking, c.Message)
			}
			if !c.Blocking {
				t.Fatalf("%s must be blocking", tc.code)
			}
			if !HasBlockingReleaseCheck(checks) {
				t.Fatalf("any failing blocking check must block the whole release")
			}
			// 可追溯性：结果必须绑定版本、模型、渠道、证据。
			if c.PriceVersionID != ev.PriceVersionID || c.ModelID != ev.ModelID ||
				c.ChannelID != ev.ChannelID || c.EvidenceHash != ev.EvidenceHash {
				t.Fatalf("check not traceable: %+v", c)
			}
		})
	}
}

func TestReleaseEvidenceAllPass(t *testing.T) {
	ev := passingEvidence()
	checks := ValidateReleaseEvidence(ev)
	if HasBlockingReleaseCheck(checks) {
		for _, c := range checks {
			if c.Blocking && !c.Passed {
				t.Logf("unexpected failing check: %+v", c)
			}
		}
		t.Fatalf("all-passing evidence must not be blocked")
	}
	if len(checks) != 14 {
		t.Fatalf("got %d checks, want 14", len(checks))
	}
}

func TestHasBlockingReleaseCheck(t *testing.T) {
	tests := []struct {
		name   string
		checks []PricingReleaseCheck
		want   bool
	}{
		{"nil", nil, false},
		{"all_pass", []PricingReleaseCheck{{CheckCode: "a", Blocking: true, Passed: true}}, false},
		{"blocking_fail", []PricingReleaseCheck{{CheckCode: "a", Blocking: true, Passed: false}}, true},
		{"non_blocking_fail", []PricingReleaseCheck{{CheckCode: "a", Blocking: false, Passed: false}}, false},
		{"mixed", []PricingReleaseCheck{
			{CheckCode: "a", Blocking: true, Passed: true},
			{CheckCode: "b", Blocking: false, Passed: false},
			{CheckCode: "c", Blocking: true, Passed: false},
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasBlockingReleaseCheck(tt.checks); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanAutoPublishMatrix(t *testing.T) {
	passChecks := ValidateReleaseEvidence(passingEvidence())
	failEvidence := passingEvidence()
	failEvidence.ExchangeRateValid = false
	failChecks := ValidateReleaseEvidence(failEvidence)

	tests := []struct {
		name            string
		checks          []PricingReleaseCheck
		hasUnresolvedP0 bool
		policyAllows    bool
		want            bool
	}{
		{"all_conditions", passChecks, false, true, true},
		{"policy_disabled", passChecks, false, false, false},
		{"unresolved_p0", passChecks, true, true, false},
		{"blocking_check_failed", failChecks, false, true, false},
		{"policy_off_and_p0", passChecks, true, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanAutoPublish(tt.checks, tt.hasUnresolvedP0, tt.policyAllows)
			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReleaseEvidenceMultipleFailures(t *testing.T) {
	ev := passingEvidence()
	ev.ExchangeRateValid = false
	ev.ChannelEnabled = false
	ev.MonitoringRisk = MonitoringRiskP0
	ev.VersionHashMatches = false
	checks := ValidateReleaseEvidence(ev)
	failed := make([]string, 0)
	for _, c := range checks {
		if c.Blocking && !c.Passed {
			failed = append(failed, c.CheckCode)
		}
	}
	if len(failed) != 4 {
		t.Fatalf("got failed checks %v, want 4", failed)
	}
	if !HasBlockingReleaseCheck(checks) {
		t.Fatal("multiple failures must block release")
	}
}
