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

	"github.com/stretchr/testify/require"
)

func pricePoint(dimension, amount, currency, unit string) PriceDimensionPoint {
	return PriceDimensionPoint{
		Dimensions: ChannelPricingDimensions{
			Region: "cn", DeploymentID: "dep", ServiceTier: "standard",
			ConditionKey: "1m", Unit: unit, NormalizedCurrency: currency,
			PriceDimension: dimension,
		},
		Price:        MustMoney(amount),
		Currency:     currency,
		Unit:         unit,
		EvidenceID:   "evidence-v1",
		EvidenceAt:   1000,
		SourceID:     "official",
		RuleVersion:  "rule-v1",
		ExchangeRate: "1",
	}
}

func TestDetectPriceChangesByDimension(t *testing.T) {
	oldPrice := []PriceDimensionPoint{pricePoint("INPUT", "2", "USD", "1m_tokens")}
	newPrice := []PriceDimensionPoint{
		pricePoint("INPUT", "2", "USD", "1m_tokens"),
		pricePoint("OUTPUT", "8", "USD", "1m_tokens"),
	}
	changes := DetectPriceChanges("model-a", "run-1", oldPrice, newPrice)
	require.True(t, HasChangeType(changes, ChangeDimensionAdded), "new output dimension was not detected")
	for _, change := range changes {
		if change.ChangeType == ChangeDimensionAdded {
			require.Equal(t, "OUTPUT", change.Dimension)
			require.Equal(t, "8", change.NewValue)
		}
	}
}

func TestDetectPriceChangesRemovedDimension(t *testing.T) {
	oldPrice := []PriceDimensionPoint{
		pricePoint("INPUT", "2", "USD", "1m_tokens"),
		pricePoint("OUTPUT", "8", "USD", "1m_tokens"),
	}
	changes := DetectPriceChanges("model-a", "", oldPrice, oldPrice[:1])
	require.True(t, HasChangeType(changes, ChangeDimensionRemoved))
}

func TestDetectPriceChangesPriceDirectionAndRatio(t *testing.T) {
	base := pricePoint("INPUT", "2", "USD", "1m_tokens")
	up := pricePoint("INPUT", "3", "USD", "1m_tokens")
	down := pricePoint("INPUT", "1", "USD", "1m_tokens")

	upChanges := DetectPriceChanges("m", "", []PriceDimensionPoint{base}, []PriceDimensionPoint{up})
	require.True(t, HasChangeType(upChanges, ChangePriceIncreased))
	require.Equal(t, "0.50000000", upChanges[0].ChangeRatio)

	downChanges := DetectPriceChanges("m", "", []PriceDimensionPoint{base}, []PriceDimensionPoint{down})
	require.True(t, HasChangeType(downChanges, ChangePriceDecreased))
	require.Equal(t, "-0.50000000", downChanges[0].ChangeRatio)

	// 同价不产生价格变化
	same := DetectPriceChanges("m", "", []PriceDimensionPoint{base}, []PriceDimensionPoint{pricePoint("INPUT", "2", "USD", "1m_tokens")})
	require.False(t, HasChangeType(same, ChangePriceIncreased))
	require.False(t, HasChangeType(same, ChangePriceDecreased))
}

func TestDetectPriceChangesSamePriceDifferentCurrencyAndUnit(t *testing.T) {
	base := pricePoint("INPUT", "2", "USD", "1m_tokens")
	currency := pricePoint("INPUT", "2", "CNY", "1m_tokens")
	unit := pricePoint("INPUT", "2", "USD", "1k_tokens")

	require.True(t, HasChangeType(DetectPriceChanges("m", "", []PriceDimensionPoint{base}, []PriceDimensionPoint{currency}), ChangeCurrencyChanged))
	require.True(t, HasChangeType(DetectPriceChanges("m", "", []PriceDimensionPoint{base}, []PriceDimensionPoint{unit}), ChangeUnitChanged))
}

func TestDetectPriceChangesConditionKeyAndEvidence(t *testing.T) {
	base := pricePoint("INPUT", "2", "USD", "1m_tokens")
	condition := pricePoint("INPUT", "2", "USD", "1m_tokens")
	condition.Dimensions.ConditionKey = "1k"
	// ConditionKey 改变身份键，但维度名相同 → 语义配对命中同一维度，
	// ConditionKey 本身通过 ConditionKey 字段差异保留，不误报成纯新增/消失。
	conditionChanges := DetectPriceChanges("m", "", []PriceDimensionPoint{base}, []PriceDimensionPoint{condition})
	require.False(t, HasChangeType(conditionChanges, ChangeDimensionAdded))
	require.False(t, HasChangeType(conditionChanges, ChangeDimensionRemoved))
	require.Len(t, conditionChanges, 1)
	require.Equal(t, condition.DimensionKey(), conditionChanges[0].ConditionKey)

	expired := pricePoint("INPUT", "2", "USD", "1m_tokens")
	expired.EvidenceID = "evidence-v0"
	expired.EvidenceAt = 100 // 更旧的证据
	require.True(t, HasChangeType(DetectPriceChanges("m", "", []PriceDimensionPoint{base}, []PriceDimensionPoint{expired}), ChangeEvidenceExpired))
}

func TestDetectPriceChangesEffectiveDateSourceRuleFXAndTier(t *testing.T) {
	base := pricePoint("INPUT", "2", "USD", "1m_tokens")
	cases := []struct {
		name       string
		mutate     func(*PriceDimensionPoint)
		changeType PriceChangeType
	}{
		{"effective date", func(p *PriceDimensionPoint) { p.EffectiveAt = 2000 }, ChangeEffectiveDateChanged},
		{"source", func(p *PriceDimensionPoint) { p.SourceID = "modelsdev" }, ChangeSourceChanged},
		{"rule version", func(p *PriceDimensionPoint) { p.RuleVersion = "rule-v2" }, ChangePricingRuleChanged},
		{"exchange rate", func(p *PriceDimensionPoint) { p.ExchangeRate = "7.2" }, ChangeExchangeRateChanged},
		{"tier", func(p *PriceDimensionPoint) { p.TierKey = "tier-2" }, ChangeTierChanged},
		{"region", func(p *PriceDimensionPoint) { p.Dimensions.Region = "us" }, ChangeRegionChanged},
		{"service tier", func(p *PriceDimensionPoint) { p.Dimensions.ServiceTier = "priority" }, ChangeServiceTierChanged},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			updated := pricePoint("INPUT", "2", "USD", "1m_tokens")
			tt.mutate(&updated)
			changes := DetectPriceChanges("m", "", []PriceDimensionPoint{base}, []PriceDimensionPoint{updated})
			require.True(t, HasChangeType(changes, tt.changeType), "missing %s", tt.changeType)
		})
	}
}

func TestDetectPriceChangesCacheReadAndInputAreDistinct(t *testing.T) {
	input := pricePoint("INPUT", "2", "USD", "1m_tokens")
	cacheRead := pricePoint("CACHE_READ", "2", "USD", "1m_tokens")
	// 相同数值也不能合并为同一维度：旧的只有 INPUT，新的只有 CACHE_READ
	changes := DetectPriceChanges("m", "", []PriceDimensionPoint{input}, []PriceDimensionPoint{cacheRead})
	require.True(t, HasChangeType(changes, ChangeDimensionRemoved))
	require.True(t, HasChangeType(changes, ChangeDimensionAdded))
	require.False(t, HasChangeType(changes, ChangePriceIncreased))
}

func TestDetectModelIdentityChanges(t *testing.T) {
	oldByID := map[string]string{"id-a": "model-a", "id-b": "model-b"}
	newByID := map[string]string{"id-a": "model-a-renamed", "id-c": "model-c"}
	changes := DetectModelIdentityChanges("run-1", oldByID, newByID)
	require.True(t, HasChangeType(changes, ChangeModelRenamed))
	require.True(t, HasChangeType(changes, ChangeModelRemoved))
	require.True(t, HasChangeType(changes, ChangeModelAdded))
	// 名字相似但 ID 不同不能判为改名
	ambiguous := DetectModelIdentityChanges("", map[string]string{"id-1": "model-a"}, map[string]string{"id-2": "model-a"})
	require.False(t, HasChangeType(ambiguous, ChangeModelRenamed))
	require.True(t, HasChangeType(ambiguous, ChangeModelAdded))
	require.True(t, HasChangeType(ambiguous, ChangeModelRemoved))
}

func TestPriceChangeTypeInventory(t *testing.T) {
	all := []PriceChangeType{
		ChangeModelAdded, ChangeModelRemoved, ChangeModelRenamed, ChangeModelIdentityChanged,
		ChangeDimensionAdded, ChangeDimensionRemoved, ChangeUnitChanged, ChangePriceIncreased,
		ChangePriceDecreased, ChangeCurrencyChanged, ChangeBillingRuleChanged, ChangeTierChanged,
		ChangeRegionChanged, ChangeServiceTierChanged, ChangeEffectiveDateChanged, ChangeSourceChanged,
		ChangeEvidenceExpired, ChangeExchangeRateChanged, ChangePricingRuleChanged,
	}
	require.Len(t, all, 19)
	for _, changeType := range all {
		require.True(t, changeType.IsKnown(), "%s must be registered", changeType)
	}
	require.False(t, PriceChangeType("UNKNOWN").IsKnown())
}

func TestDecimalRatioZeroDenominatorFailClosed(t *testing.T) {
	_, ok := DecimalRatio(MustMoney("1"), MustMoney("0"))
	require.False(t, ok)
	ratio, ok := DecimalRatio(MustMoney("3"), MustMoney("2"))
	require.True(t, ok)
	require.Equal(t, "1.5", ratio.String())
}
