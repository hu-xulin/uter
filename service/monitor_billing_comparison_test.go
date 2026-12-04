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

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"

	"github.com/uter-ai/uter/model"
)

func decimalOf(value string) decimal.Decimal {
	d, err := decimal.NewFromString(value)
	if err != nil {
		panic(err)
	}
	return d
}

func expectedComparisonFixture() BillingComparisonInput {
	return BillingComparisonInput{
		PricingVersion:     "pv-1",
		BillingRuleVersion: "br-1",
		Currency:           "USD",
		Dimensions: []BillingDimensionCharge{
			{
				Dimension: "input", Quantity: decimalOf("100"), Unit: "million_tokens",
				UnitPrice: decimalOf("3"), Amount: decimalOf("0.0003"), Currency: "USD",
				PricingVersion: "pv-1", BillingRuleVersion: "br-1", Supported: true,
			},
			{
				Dimension: "output", Quantity: decimalOf("50"), Unit: "million_tokens",
				UnitPrice: decimalOf("15"), Amount: decimalOf("0.00075"), Currency: "USD",
				PricingVersion: "pv-1", BillingRuleVersion: "br-1", Supported: true,
			},
		},
		TotalAmount: decimalOf("0.00105"),
	}
}

func TestCompareBillingDetailsMatrix(t *testing.T) {
	cases := []struct {
		name     string
		mutate   func(*BillingComparisonInput, *BillingComparisonInput)
		expected BillingCheckStatus
	}{
		{
			name:     "exact match",
			mutate:   func(_, _ *BillingComparisonInput) {},
			expected: BillingMatch,
		},
		{
			name: "total amount mismatch",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.TotalAmount = decimalOf("0.002")
			},
			expected: BillingMismatch,
		},
		{
			name: "pricing version mismatch",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.PricingVersion = "pv-2"
				for i := range actual.Dimensions {
					actual.Dimensions[i].PricingVersion = "pv-2"
				}
			},
			expected: BillingInvalidVersion,
		},
		{
			name: "billing rule version mismatch",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.BillingRuleVersion = "br-2"
				for i := range actual.Dimensions {
					actual.Dimensions[i].BillingRuleVersion = "br-2"
				}
			},
			expected: BillingInvalidVersion,
		},
		{
			name: "missing evidence",
			mutate: func(expected, _ *BillingComparisonInput) {
				expected.PricingVersion = ""
			},
			expected: BillingMissingEvidence,
		},
		{
			name: "missing rule version is missing evidence",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.BillingRuleVersion = ""
			},
			expected: BillingMissingEvidence,
		},
		{
			name: "currency mismatch needs review",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.Currency = "CNY"
			},
			expected: BillingNeedsReview,
		},
		{
			name: "same total but different dimensions still mismatches",
			mutate: func(_, actual *BillingComparisonInput) {
				// Input 多扣、Output 少扣，恰好抵消为相同总额：必须判维度不一致。
				actual.Dimensions[0].Amount = decimalOf("0.0004")
				actual.Dimensions[1].Amount = decimalOf("0.00065")
				actual.TotalAmount = decimalOf("0.00105")
			},
			expected: BillingMismatch,
		},
		{
			name: "unit price mismatch with same amount still mismatches",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.Dimensions[0].UnitPrice = decimalOf("4")
			},
			expected: BillingMismatch,
		},
		{
			name: "quantity mismatch still mismatches",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.Dimensions[0].Quantity = decimalOf("101")
			},
			expected: BillingMismatch,
		},
		{
			name: "unit mismatch still mismatches",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.Dimensions[0].Unit = "tokens"
			},
			expected: BillingMismatch,
		},
		{
			name: "rounding mismatch still mismatches",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.Dimensions[0].Rounding = "decimal6"
			},
			expected: BillingMismatch,
		},
		{
			name: "extra dimension mismatches",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.Dimensions = append(actual.Dimensions, BillingDimensionCharge{
					Dimension: "cache_read", Quantity: decimal.Zero, Unit: "million_tokens",
					UnitPrice: decimal.Zero, Amount: decimal.Zero, Currency: "USD",
					PricingVersion: "pv-1", BillingRuleVersion: "br-1", Supported: true,
				})
			},
			expected: BillingMismatch,
		},
		{
			name: "missing dimension mismatches",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.Dimensions = actual.Dimensions[:1]
			},
			expected: BillingMismatch,
		},
		{
			name: "unsupported dimension blocks pass",
			mutate: func(_, actual *BillingComparisonInput) {
				actual.Dimensions[0].Supported = false
			},
			expected: BillingUnsupported,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expected := expectedComparisonFixture()
			actual := expectedComparisonFixture()
			tc.mutate(&expected, &actual)
			assert.Equal(t, tc.expected, CompareBillingDetails(expected, actual))
		})
	}
}

func TestCompareBillingCoarseEntry(t *testing.T) {
	expected := expectedComparisonFixture()
	actual := expectedComparisonFixture()
	assert.Equal(t, BillingMatch, CompareBilling(expected, actual))

	// 粗粒度入口只比版本/货币/总额，维度抵消在这里仍判 MATCH（这是它存在的
	// 理由：轻量校验）；需要维度级结论时必须调用 CompareBillingDetails。
	actual.Dimensions[0].Amount = decimalOf("0.0004")
	actual.Dimensions[1].Amount = decimalOf("0.00065")
	assert.Equal(t, BillingMatch, CompareBilling(expected, actual))
	assert.Equal(t, BillingMismatch, CompareBillingDetails(expected, actual))

	actual.PricingVersion = ""
	assert.Equal(t, BillingMissingEvidence, CompareBilling(expected, actual))
}

func TestChargesFromCostRowsFeedsComparator(t *testing.T) {
	rows := []model.BillingCostBreakdown{
		{
			Dimension: "output", Quantity: 50, Unit: "million_tokens",
			UnitPriceUSD: model.MoneyFromFloat(15), AmountUSD: model.MoneyFromFloat(0.00075),
			Currency: "USD", Verified: true,
		},
		{
			Dimension: "input", Quantity: 100, Unit: "million_tokens",
			UnitPriceUSD: model.MoneyFromFloat(3), AmountUSD: model.MoneyFromFloat(0.0003),
			Currency: "USD", Verified: true,
		},
	}
	charges := chargesFromCostRows(rows, "pv-1", "br-1")
	assert.Len(t, charges, 2)
	// 稳定排序：input 在 output 前。
	assert.Equal(t, "input", charges[0].Dimension)
	assert.Equal(t, "output", charges[1].Dimension)

	expected := expectedComparisonFixture()
	actual := BillingComparisonInput{
		PricingVersion:     "pv-1",
		BillingRuleVersion: "br-1",
		Currency:           "USD",
		Dimensions:         charges,
		TotalAmount:        decimalOf("0.00105"),
	}
	assert.Equal(t, BillingMatch, CompareBillingDetails(expected, actual))
}
