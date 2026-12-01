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
	"github.com/stretchr/testify/require"
)

func TestBatchRuleDecimalKernelKeepsTinyRepeatedMarkupExact(t *testing.T) {
	base := decimal.RequireFromString("0.00000001")
	markup := decimal.RequireFromString("0.1")
	current := base

	for range 10 {
		next, ok := applyBatchRuleDecimal(current, BatchPricingModeMarkup, markup)
		require.True(t, ok)
		current = next
	}

	require.Equal(t, "0.000000025937424601", current.String(),
		"decimal kernel must not drift on repeated 10% markups of a tiny price")
}

func TestBatchRuleFloatWrapperUsesDecimalKernel(t *testing.T) {
	for _, test := range []struct {
		mode  string
		value float64
		want  string
	}{
		{mode: BatchPricingModeDiscount, value: 0.1, want: "0.000000001"},
		{mode: BatchPricingModeMarkup, value: 0.1, want: "0.000000011"},
		{mode: BatchPricingModeAdd, value: 0.01, want: "0.01000001"},
		{mode: BatchPricingModeFixed, value: 2.5, want: "2.5"},
	} {
		got, ok := applyBatchRule(0.00000001, test.mode, test.value)
		require.True(t, ok)
		require.Equal(t, test.want, decimal.NewFromFloat(got).String(), "mode=%s", test.mode)
	}
}

func TestRoundPriceDecimalUsesFixedScale(t *testing.T) {
	require.Equal(t, "0.123456789", roundPriceDecimal(decimal.RequireFromString("0.1234567890123")).String())
	require.Equal(t, "0.0000000014", roundPriceDecimal(decimal.RequireFromString("0.00000000144")).String())
	require.Equal(t, "1.0000000006", roundPriceDecimal(decimal.RequireFromString("1.00000000055")).String())
}
