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
package controller

import (
	"testing"
	"time"

	"github.com/uter-ai/uter/model"
)

func TestBuildPurchaseCostTruthView(t *testing.T) {
	now := time.Now().Unix()
	base := model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:               model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: func() *model.Money { m := model.MoneyFromFloat(1.25); return &m }(),
		},
	}
	if view := buildPurchaseCostTruthView(nil, "model-a", now); view != nil {
		t.Fatalf("absent cost must have no truth view, got %+v", view)
	}

	legacy := base
	legacy.Verified = true
	view := buildPurchaseCostTruthView(&legacy, "model-a", now)
	if !view.LegacyUnverified || view.Status != string(model.PurchaseCostUnknown) {
		t.Fatalf("legacy cost must be flagged unverified, got %+v", view)
	}
	if view.StatusLabel == "" || view.Reason == "" {
		t.Fatal("legacy cost must carry a text label and an explicit reason")
	}
	if view.EligibleForProfit {
		t.Fatal("legacy cost without evidence must not be marked eligible for profit")
	}

	estimate := base
	estimate.Status = model.PurchaseCostCalculatedEstimate
	view = buildPurchaseCostTruthView(&estimate, "model-a", now)
	if view.Status != string(model.PurchaseCostCalculatedEstimate) || view.EligibleForProfit {
		t.Fatalf("estimate must be flagged not eligible, got %+v", view)
	}
	if view.StatusLabel == "" {
		t.Fatal("estimate must have a visible text label, not just a color")
	}

	confirmed := base
	confirmed.Status = model.PurchaseCostUpstreamConfirmed
	confirmed.EvidenceID = "e-1"
	confirmed.EvidenceHash = "sha256:x"
	confirmed.SourceReference = "upstream://a"
	confirmed.AccountID = "account-1"
	confirmed.VerifiedAt = now - 10
	confirmed.EffectiveFrom = now - 100
	confirmed.EffectiveUntil = now + 100
	view = buildPurchaseCostTruthView(&confirmed, "provider/model-a", now)
	if !view.EligibleForProfit || !view.CanAutoUpdate || view.LegacyUnverified {
		t.Fatalf("eligible confirmed cost must be usable, got %+v", view)
	}
}
