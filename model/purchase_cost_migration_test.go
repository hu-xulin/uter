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

func TestPurchaseCostMigrationReport(t *testing.T) {
	now := int64(1800000000)
	encode := func(cost ChannelPurchaseCost) string {
		encoded, err := MarshalJSONForTest(cost)
		require.NoError(t, err)
		return encoded
	}

	rows := []ChannelModelPricing{
		{ModelName: "no-cost"},
		{ModelName: "legacy", PurchasePricing: encode(ChannelPurchaseCost{
			Pricing: ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens}, Verified: true,
		}), PricingDimensionKey: "key", PricingUnit: "per_1m_token"},
		{ModelName: "estimate", PurchasePricing: encode(ChannelPurchaseCost{
			Pricing: ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens}, Status: PurchaseCostCalculatedEstimate,
		}), PricingDimensionKey: "key", PricingUnit: "per_1m_token"},
		{ModelName: "confirmed-no-evidence", PurchasePricing: encode(ChannelPurchaseCost{
			Pricing: ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens}, Status: PurchaseCostUpstreamConfirmed,
		}), PricingDimensionKey: "key", PricingUnit: "per_1m_token"},
		{ModelName: "expired", PurchasePricing: encode(ChannelPurchaseCost{
			Pricing: ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens}, Status: PurchaseCostManualConfirmed,
			EvidenceID: "e", EvidenceHash: "h", EffectiveUntil: now - 1,
		}), PricingDimensionKey: "key", PricingUnit: "per_1m_token"},
		{ModelName: "confirmed", PurchasePricing: encode(ChannelPurchaseCost{
			Pricing: ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens}, Status: PurchaseCostUpstreamConfirmed,
			EvidenceID: "e", EvidenceHash: "h", EffectiveFrom: now - 100, EffectiveUntil: now + 100,
		}), PricingDimensionKey: "key", PricingUnit: "per_1m_token"},
		{ModelName: "incomplete-dim", PurchasePricing: encode(ChannelPurchaseCost{
			Pricing: ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens}, Verified: true,
		})},
	}

	report := BuildPurchaseCostMigrationReport(rows, now)
	assert.Equal(t, 7, report.TotalRecords)
	assert.Equal(t, 6, report.WithPurchaseCost)
	// legacy 行与 incomplete-dim 行都是 Verified=true 但无状态契约的历史记录。
	assert.Equal(t, 2, report.LegacyUnverified)
	assert.Equal(t, 1, report.CalculatedEstimate)
	assert.Equal(t, 1, report.EvidenceAssociationFail)
	assert.Equal(t, 1, report.Expired)
	assert.Equal(t, 1, report.UpstreamConfirmed)
	assert.Equal(t, 1, report.DimensionIncomplete)
}

func TestValidatePurchaseCostMigrationIntegrity(t *testing.T) {
	require.NoError(t, ValidatePurchaseCostMigrationIntegrity([]ChannelModelPricing{
		{PurchasePricing: ""},
		{PurchasePricing: `{"pricing":{"mode":"per_1m_token"},"verified":true}`},
	}))
	err := ValidatePurchaseCostMigrationIntegrity([]ChannelModelPricing{{PurchasePricing: "{"}})
	require.Error(t, err, "unparseable cost must fail closed")
}
