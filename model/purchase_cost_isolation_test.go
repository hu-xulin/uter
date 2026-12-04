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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestExplicitEstimateCannotWritePurchaseCost 锁定 §11.2 的写入门禁：
// 带显式估算状态的成本不能进入正式成本字段，也不能覆盖任何已确认成本。
func TestExplicitEstimateCannotWritePurchaseCost(t *testing.T) {
	encode := func(cost ChannelPurchaseCost) string {
		t.Helper()
		encoded, err := MarshalJSONForTest(cost)
		require.NoError(t, err)
		return encoded
	}

	manualConfirmed := encode(ChannelPurchaseCost{
		Pricing:       ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: moneyPtrForTest(2)},
		Status:        PurchaseCostManualConfirmed,
		Verified:      true,
		EvidenceID:    "e-manual",
		EvidenceHash:  "sha256:m",
		Authorization: "auth-1",
	})
	upstreamConfirmed := encode(ChannelPurchaseCost{
		Pricing:         ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: moneyPtrForTest(2)},
		Status:          PurchaseCostUpstreamConfirmed,
		Verified:        true,
		EvidenceID:      "e-up",
		EvidenceHash:    "sha256:u",
		SourceReference: "upstream://a",
		AccountID:       "account-1",
	})
	calculatedEstimate := encode(ChannelPurchaseCost{
		Pricing: ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: moneyPtrForTest(1.5)},
		Status:  PurchaseCostCalculatedEstimate,
	})
	inferredEstimate := encode(ChannelPurchaseCost{
		Pricing: ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: moneyPtrForTest(1.5)},
		Status:  PurchaseCostInferredEstimate,
	})

	cases := []struct {
		name     string
		existing string
		incoming string
		want     bool
	}{
		{name: "估算不得写入空成本字段", existing: "", incoming: calculatedEstimate, want: false},
		{name: "估算不得覆盖人工确认成本", existing: manualConfirmed, incoming: calculatedEstimate, want: false},
		{name: "估算不得覆盖上游确认成本", existing: upstreamConfirmed, incoming: inferredEstimate, want: false},
		{name: "推断估算不得覆盖 AUTO 旧值", existing: "", incoming: inferredEstimate, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, CanReplacePurchaseCost(tc.existing, tc.incoming))
		})
	}
}

// TestTruthStatusLegacyCompatibility 锁定历史数据兼容：legacy Verified 记录
// 保留原值但不冒充新确认态，带显式状态的记录按状态判定。
func TestTruthStatusLegacyCompatibility(t *testing.T) {
	legacy := ChannelPurchaseCost{
		Pricing:  ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: moneyPtrForTest(1)},
		Verified: true,
	}
	assert.Equal(t, PurchaseCostUnknown, legacy.TruthStatus())
	assert.True(t, legacy.IsLegacyUnverified(), "legacy verified cost must be flagged for review")

	withStatus := legacy
	withStatus.Status = PurchaseCostUpstreamConfirmed
	assert.Equal(t, PurchaseCostUpstreamConfirmed, withStatus.TruthStatus())
	assert.False(t, withStatus.IsLegacyUnverified())
}
