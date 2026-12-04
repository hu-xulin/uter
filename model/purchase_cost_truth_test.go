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
	"encoding/json"
	"errors"
	"testing"
)

func MarshalJSONForTest(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

func moneyPtrForTest(v float64) *Money {
	return MoneyFromFloatPtr(&v)
}

func validUpstreamCost(now int64) PurchaseCostRecord {
	return PurchaseCostRecord{
		ModelKey:        "provider/model-a",
		Amount:          "1.25",
		Currency:        "USD",
		BillingUnit:     "1M tokens",
		Status:          PurchaseCostUpstreamConfirmed,
		SourceReference: "upstream://account/model-a",
		AccountID:       "account-1",
		EvidenceID:      "evidence-001",
		EvidenceHash:    "sha256:valid",
		VerifiedAt:      now - 60,
		EffectiveFrom:   now - 3600,
		EffectiveUntil:  now + 3600,
	}
}

// TestPurchaseCostEligibility 覆盖施工单 §11.1.4 / §11.9.1 的最低资格门槛。
func TestPurchaseCostEligibility(t *testing.T) {
	now := int64(1800000000)
	tests := []struct {
		name string
		cost PurchaseCostRecord
		want bool
	}{
		{name: "valid upstream confirmed cost", cost: validUpstreamCost(now), want: true},
		{name: "valid manual confirmed cost", cost: PurchaseCostRecord{
			ModelKey: "provider/model-a", Amount: "2.00", Currency: "USD", BillingUnit: "1M tokens",
			Status: PurchaseCostManualConfirmed, EvidenceID: "evidence-m", EvidenceHash: "sha256:valid",
			Authorization: "auth-001", VerifiedAt: now - 60, EffectiveFrom: now - 3600, EffectiveUntil: now + 3600,
		}, want: true},
		{name: "calculated estimate cannot enter profit", cost: PurchaseCostRecord{
			ModelKey: "provider/model-a", Amount: "1.25", Currency: "USD", Status: PurchaseCostCalculatedEstimate,
		}, want: false},
		{name: "inferred estimate cannot enter profit", cost: PurchaseCostRecord{
			ModelKey: "provider/model-a", Amount: "1.25", Currency: "USD", Status: PurchaseCostInferredEstimate,
		}, want: false},
		{name: "unknown status rejected", cost: PurchaseCostRecord{
			ModelKey: "provider/model-a", Amount: "1.25", Currency: "USD", BillingUnit: "1M tokens",
			Status: PurchaseCostUnknown, EvidenceID: "e", EvidenceHash: "h",
			VerifiedAt: now - 60, EffectiveFrom: now - 3600, EffectiveUntil: now + 3600,
		}, want: false},
		{name: "expired confirmed cost is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.EffectiveUntil = now - 1
			return c
		}(), want: false},
		{name: "not yet effective cost is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.EffectiveFrom = now + 1
			return c
		}(), want: false},
		{name: "future verified at is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.VerifiedAt = now + 1
			return c
		}(), want: false},
		{name: "missing evidence id is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.EvidenceID = ""
			return c
		}(), want: false},
		{name: "missing evidence hash is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.EvidenceHash = ""
			return c
		}(), want: false},
		{name: "missing verified at is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.VerifiedAt = 0
			return c
		}(), want: false},
		{name: "missing currency is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.Currency = ""
			return c
		}(), want: false},
		{name: "missing billing unit is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.BillingUnit = ""
			return c
		}(), want: false},
		{name: "missing model key is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.ModelKey = ""
			return c
		}(), want: false},
		{name: "invalid amount is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.Amount = "not-a-number"
			return c
		}(), want: false},
		{name: "negative amount is rejected", cost: func() PurchaseCostRecord {
			c := validUpstreamCost(now)
			c.Amount = "-1.25"
			return c
		}(), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsPurchaseCostEligibleForProfit(tt.cost, now); got != tt.want {
				t.Fatalf("IsPurchaseCostEligibleForProfit() = %v, want %v (reason=%s)", got, tt.want,
					PurchaseCostEligibilityReason(tt.cost, now))
			}
		})
	}
}

// TestEvaluatePurchaseCostResultNeverZero 验证不可用成本不等于零成本，且给出明确原因。
func TestEvaluatePurchaseCostResultNeverZero(t *testing.T) {
	now := int64(1800000000)
	estimate := validUpstreamCost(now)
	estimate.Status = PurchaseCostCalculatedEstimate
	result := EvaluatePurchaseCostResult(estimate, now)
	if result.Available || result.Status != CostEstimatedOnly {
		t.Fatalf("estimate must be COST_ESTIMATED_ONLY, got %+v", result)
	}
	if result.Reason == "" {
		t.Fatal("unavailable cost must carry an explicit reason")
	}
	valid := EvaluatePurchaseCostResult(validUpstreamCost(now), now)
	if !valid.Available || valid.Status != CostAvailable || valid.Amount != "1.25" {
		t.Fatalf("valid cost must be available with amount, got %+v", valid)
	}
}

// TestPurchaseCostAuthorization 覆盖 §11.3 的来源授权校验独立于最低资格。
func TestPurchaseCostAuthorization(t *testing.T) {
	now := int64(1800000000)
	manual := PurchaseCostRecord{
		ModelKey: "provider/model-a", Amount: "2.00", Currency: "USD", BillingUnit: "1M tokens",
		Status: PurchaseCostManualConfirmed, EvidenceID: "e", EvidenceHash: "h",
		VerifiedAt: now - 60, EffectiveFrom: now - 3600, EffectiveUntil: now + 3600,
	}
	// 最低资格按契约不强制授权（授权由写入路径强制执行）。
	// 缺授权的成本即使通过最低资格，也必须在 ValidatePurchaseCostAuthorization 被拒。
	if !IsPurchaseCostEligibleForProfit(manual, now) {
		t.Fatal("manual cost with complete evidence must pass minimum eligibility")
	}
	if err := ValidatePurchaseCostAuthorization(manual); !errors.Is(err, errCostAuthorizationMissing) {
		t.Fatalf("manual cost without authorization must be rejected, got %v", err)
	}
	manual.Authorization = "auth-001"
	if err := ValidatePurchaseCostAuthorization(manual); err != nil {
		t.Fatalf("manual authorization should pass: %v", err)
	}
	manual.Authorization = ""
	if err := ValidatePurchaseCostAuthorization(manual); !errors.Is(err, errCostAuthorizationMissing) {
		t.Fatalf("manual cost without authorization must be rejected, got %v", err)
	}
	upstream := validUpstreamCost(now)
	upstream.AccountID = ""
	if err := ValidatePurchaseCostAuthorization(upstream); !errors.Is(err, errCostAccountMissing) {
		t.Fatalf("upstream cost without account must be rejected, got %v", err)
	}
}

// TestPurchaseCostIdentityIsolation 覆盖 §11.4：渠道/账号/模型/维度/地区等不得串用。
func TestPurchaseCostIdentityIsolation(t *testing.T) {
	base := PurchaseCostIdentity{
		Provider: "provider-a", ChannelID: 10, AccountID: "account-1",
		ModelKey: "model-x", Dimension: "INPUT", BillingUnit: "1M_TOKENS", Region: "us-east",
	}
	variants := map[string]PurchaseCostIdentity{
		"channel":      func() PurchaseCostIdentity { v := base; v.ChannelID = 20; return v }(),
		"account":      func() PurchaseCostIdentity { v := base; v.AccountID = "account-2"; return v }(),
		"model":        func() PurchaseCostIdentity { v := base; v.ModelKey = "model-y"; return v }(),
		"dimension":    func() PurchaseCostIdentity { v := base; v.Dimension = "OUTPUT"; return v }(),
		"region":       func() PurchaseCostIdentity { v := base; v.Region = "eu-west"; return v }(),
		"billing_unit": func() PurchaseCostIdentity { v := base; v.BillingUnit = "1K_TOKENS"; return v }(),
		"tier":         func() PurchaseCostIdentity { v := base; v.TierKey = "1k"; return v }(),
		"deployment":   func() PurchaseCostIdentity { v := base; v.Deployment = "dep-2"; return v }(),
		"service_tier": func() PurchaseCostIdentity { v := base; v.ServiceTier = "priority"; return v }(),
		"condition":    func() PurchaseCostIdentity { v := base; v.ConditionKey = "batch=true"; return v }(),
	}
	baseKey := PurchaseCostIdentityKey(base)
	for name, variant := range variants {
		t.Run(name, func(t *testing.T) {
			if PurchaseCostIdentityKey(variant) == baseKey {
				t.Fatalf("%s must not share purchase cost identity with base", name)
			}
		})
	}
	// 空值与未知值必须区分：空 Region 不等于 "unknown" 字符串，也不等于其他地区。
	emptyRegion := base
	emptyRegion.Region = ""
	unknownRegion := base
	unknownRegion.Region = "unknown"
	if PurchaseCostIdentityKey(emptyRegion) == PurchaseCostIdentityKey(unknownRegion) {
		t.Fatal("empty region must differ from explicit unknown region")
	}
	if PurchaseCostIdentityKey(emptyRegion) == baseKey {
		t.Fatal("empty region must differ from declared region")
	}
	// 稳定键：金额与更新时间不入键，重复计算必须一致。
	if PurchaseCostIdentityKey(base) != baseKey {
		t.Fatal("identity key must be deterministic")
	}
}

// TestEstimateCannotOverwriteConfirmedCost 覆盖 §11.2：估算只能写独立记录。
func TestEstimateCannotOverwriteConfirmedCost(t *testing.T) {
	now := int64(1800000000)
	current := validUpstreamCost(now)
	current.Status = PurchaseCostManualConfirmed
	current.Authorization = "auth-001"
	current.Amount = "2.00"

	estimate := current
	estimate.Status = PurchaseCostCalculatedEstimate
	estimate.Amount = "1.50"

	action, err := DecideIncomingPurchaseCost(&current, estimate)
	if err != nil {
		t.Fatalf("estimate should be stored separately: %v", err)
	}
	if action != PurchaseCostActionSaveEstimate {
		t.Fatalf("estimate must map to SAVE_ESTIMATE, got %s", action)
	}
	if current.Amount != "2.00" || current.Status != PurchaseCostManualConfirmed {
		t.Fatalf("manual confirmed cost was mutated: %+v", current)
	}
}

// TestConfirmedCostConflictReview 覆盖 §11.2.1：人工成本遇新上游确认成本必须冲突审核。
func TestConfirmedCostConflictReview(t *testing.T) {
	now := int64(1800000000)
	current := validUpstreamCost(now)
	current.Status = PurchaseCostManualConfirmed
	current.Authorization = "auth-001"
	incoming := validUpstreamCost(now)
	incoming.Amount = "1.10"
	incoming.EvidenceID = "evidence-002"

	action, err := DecideIncomingPurchaseCost(&current, incoming)
	if err != nil {
		t.Fatalf("conflict should not error: %v", err)
	}
	if action != PurchaseCostActionConflictReview {
		t.Fatalf("manual vs upstream must map to CONFLICT_REVIEW, got %s", action)
	}
}

// TestEvidenceLifecycle 覆盖 §11.6 证据状态机。
func TestEvidenceLifecycle(t *testing.T) {
	legal := []struct{ from, to PurchaseCostEvidenceStatus }{
		{PurchaseCostEvidencePending, PurchaseCostEvidenceValidating},
		{PurchaseCostEvidenceValidating, PurchaseCostEvidenceVerified},
		{PurchaseCostEvidenceVerified, PurchaseCostEvidenceExpired},
		{PurchaseCostEvidenceExpired, PurchaseCostEvidencePending},
		{PurchaseCostEvidenceVerified, PurchaseCostEvidenceRevoked},
	}
	for _, tc := range legal {
		if !CanTransitionPurchaseCostEvidence(tc.from, tc.to) {
			t.Fatalf("legal transition %s -> %s rejected", tc.from, tc.to)
		}
	}
	illegal := []struct{ from, to PurchaseCostEvidenceStatus }{
		{PurchaseCostEvidenceRejected, PurchaseCostEvidenceVerified},
		{PurchaseCostEvidenceRevoked, PurchaseCostEvidenceVerified},
		{PurchaseCostEvidenceVerified, PurchaseCostEvidenceVerified},
		{PurchaseCostEvidencePending, PurchaseCostEvidenceVerified},
		{PurchaseCostEvidenceExpired, PurchaseCostEvidenceVerified},
	}
	for _, tc := range illegal {
		if CanTransitionPurchaseCostEvidence(tc.from, tc.to) {
			t.Fatalf("illegal transition %s -> %s allowed", tc.from, tc.to)
		}
	}
}

// TestValidatePurchaseCostBeforePublish 覆盖 §11.5.3 发布前二次校验。
func TestValidatePurchaseCostBeforePublish(t *testing.T) {
	now := int64(1800000000)

	if legacy, err := ValidatePurchaseCostBeforePublish("", "model-a", now); err != nil || legacy {
		t.Fatalf("absent cost must not block publish, got legacy=%v err=%v", legacy, err)
	}

	legacyJSON, _ := MarshalJSONForTest(ChannelPurchaseCost{
		Pricing:  ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: moneyPtrForTest(1)},
		Verified: true,
	})
	if legacy, err := ValidatePurchaseCostBeforePublish(legacyJSON, "model-a", now); err != nil || !legacy {
		t.Fatalf("legacy verified cost must be flagged unverified but not block, got legacy=%v err=%v", legacy, err)
	}

	// legacy 未验证的历史估算（无状态契约）也必须保持既有发布行为，不阻断。
	legacyEstimateJSON, _ := MarshalJSONForTest(ChannelPurchaseCost{
		Pricing: ChannelInternalPricing{
			Mode: ChannelPricingModeTieredExpr, BillingExpr: `tier("base", p * 2)`,
		},
		Source: "newapi-compatible:/api/pricing#group=test",
	})
	if legacy, err := ValidatePurchaseCostBeforePublish(legacyEstimateJSON, "model-a", now); err != nil || legacy {
		t.Fatalf("legacy unverified estimate must not block publish, got legacy=%v err=%v", legacy, err)
	}

	estimate := validUpstreamCost(now)
	estimate.Status = PurchaseCostCalculatedEstimate
	estimateJSON, _ := MarshalJSONForTest(ChannelPurchaseCost{
		Pricing:    ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: moneyPtrForTest(1.25)},
		Status:     estimate.Status,
		Verified:   false,
		EvidenceID: estimate.EvidenceID,
	})
	if legacy, err := ValidatePurchaseCostBeforePublish(estimateJSON, "provider/model-a", now); err == nil || legacy {
		t.Fatalf("explicit estimate must block publish, got legacy=%v err=%v", legacy, err)
	}

	confirmed, _ := MarshalJSONForTest(ChannelPurchaseCost{
		Pricing:         ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: moneyPtrForTest(1.25)},
		Status:          PurchaseCostUpstreamConfirmed,
		EvidenceID:      "e-1",
		EvidenceHash:    "sha256:x",
		SourceReference: "upstream://a",
		AccountID:       "account-1",
		VerifiedAt:      now - 10,
		EffectiveFrom:   now - 100,
		EffectiveUntil:  now + 100,
	})
	if legacy, err := ValidatePurchaseCostBeforePublish(confirmed, "provider/model-a", now); err != nil || legacy {
		t.Fatalf("eligible confirmed cost must pass publish, got legacy=%v err=%v", legacy, err)
	}
}

func TestEvidenceUsableForProfit(t *testing.T) {
	now := int64(1800000000)
	ev := PurchaseCostEvidence{
		Status: PurchaseCostEvidenceVerified, RawEvidenceRef: "ref", RawHash: "sha256:x",
		EffectiveFrom: now - 100, EffectiveUntil: now + 100,
	}
	if !ev.IsUsableForProfit(now) {
		t.Fatal("verified in-window evidence must be usable")
	}
	ev.Status = PurchaseCostEvidenceExpired
	if ev.IsUsableForProfit(now) {
		t.Fatal("expired evidence must not be usable")
	}
	ev.Status = PurchaseCostEvidenceVerified
	ev.RawHash = ""
	if ev.IsUsableForProfit(now) {
		t.Fatal("evidence without hash must not be usable")
	}
}
