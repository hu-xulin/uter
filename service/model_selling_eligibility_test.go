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

func passingSellingInput() SellingEligibilityInput {
	return SellingEligibilityInput{
		ModelID:                "claude-sonnet-5",
		ChannelID:              42,
		PriceVersionID:         "rel-42-1",
		ModelEnabled:           true,
		ModelSelected:          true,
		ChannelEnabled:         true,
		UpstreamAccountValid:   true,
		PriceVersionPublished:  true,
		PriceBillable:          true,
		EvidenceStatus:         model.PriceVerificationVerified,
		HasBlockingPricingRisk: false,
	}
}

func TestEvaluateModelSellingMatrix(t *testing.T) {
	type sellingCase struct {
		name   string
		mutate func(*SellingEligibilityInput)
		want   bool
		reason string
	}
	cases := []sellingCase{
		{"eligible", func(*SellingEligibilityInput) {}, true, SellingReasonEligible},
		{"model_disabled", func(i *SellingEligibilityInput) { i.ModelEnabled = false }, false, SellingReasonModelDisabled},
		{"model_not_selected", func(i *SellingEligibilityInput) { i.ModelSelected = false }, false, SellingReasonModelNotSelected},
		{"channel_disabled", func(i *SellingEligibilityInput) { i.ChannelEnabled = false }, false, SellingReasonChannelDisabled},
		{"account_invalid", func(i *SellingEligibilityInput) { i.UpstreamAccountValid = false }, false, SellingReasonUpstreamAccountInvalid},
		{"version_not_published", func(i *SellingEligibilityInput) { i.PriceVersionPublished = false }, false, SellingReasonPriceVersionNotPublished},
		{"price_not_billable", func(i *SellingEligibilityInput) { i.PriceBillable = false }, false, SellingReasonPriceNotBillable},
		{"evidence_unverified", func(i *SellingEligibilityInput) { i.EvidenceStatus = model.PriceVerificationUnverifiedValue }, false, SellingReasonEvidenceInvalid},
		{"evidence_stale", func(i *SellingEligibilityInput) { i.EvidenceStatus = model.PriceVerificationStale }, false, SellingReasonEvidenceInvalid},
		{"pricing_risk_blocked", func(i *SellingEligibilityInput) { i.HasBlockingPricingRisk = true }, false, SellingReasonPricingRiskBlocked},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := passingSellingInput()
			tc.mutate(&input)
			got := EvaluateModelSelling(input)
			if got.Allowed != tc.want {
				t.Fatalf("allowed=%v want=%v (reason=%s)", got.Allowed, tc.want, got.Reason)
			}
			if got.Reason != tc.reason {
				t.Fatalf("reason=%s want=%s", got.Reason, tc.reason)
			}
			if got.ModelID != input.ModelID || got.ChannelID != input.ChannelID || got.PriceVersionID != input.PriceVersionID {
				t.Fatalf("decision not traceable: %+v", got)
			}
		})
	}
}

func TestEvaluateModelSellingPriority(t *testing.T) {
	// 多项同时失败时，按稳定优先级返回第一个原因，避免随机判定。
	input := passingSellingInput()
	input.ModelEnabled = false
	input.ChannelEnabled = false
	input.HasBlockingPricingRisk = true
	got := EvaluateModelSelling(input)
	if got.Reason != SellingReasonModelDisabled {
		t.Fatalf("priority violated: got %s", got.Reason)
	}
}

func TestSellingInputFromMonitoringAdapter(t *testing.T) {
	elig := MonitoringEligibility{
		Eligible:       true,
		Reason:         MonitoringReasonEligible,
		Model:          "claude-sonnet-5",
		ChannelID:      42,
		PricingVersion: "rel-42-1",
	}
	input := SellingInputFromMonitoring(
		elig, true, true, true, model.PriceVerificationVerified, false,
	)
	if !input.ModelEnabled || !input.ChannelEnabled || !input.PriceBillable || !input.UpstreamAccountValid {
		t.Fatalf("adapter lost eligible flags: %+v", input)
	}
	got := EvaluateModelSelling(input)
	if !got.Allowed {
		t.Fatalf("eligible monitoring must yield allowed selling: %+v", got)
	}

	// 渠道禁用被监测标记后，适配器必须传递为不可售卖。
	elig.Eligible = false
	elig.Reason = MonitoringReasonChannelDisabled
	input = SellingInputFromMonitoring(elig, true, true, true, model.PriceVerificationVerified, false)
	got = EvaluateModelSelling(input)
	if got.Allowed || got.Reason != SellingReasonChannelDisabled {
		t.Fatalf("disabled channel must block selling: %+v", got)
	}
}
