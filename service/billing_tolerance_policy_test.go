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
	"github.com/stretchr/testify/require"
)

// TestComputeBillingDeltaMatrix 覆盖第 17 章 17.6.4 的全部边界：
// 差异为 0、恰好绝对容差、略超绝对容差、恰好相对容差、略超相对容差、
// 期望为 0、实际为 0、负数、极小金额、极大金额、不同币种由调用方 policy 区分。
func TestComputeBillingDeltaMatrix(t *testing.T) {
	abs := decimal.RequireFromString("0.001")
	rel := decimal.RequireFromString("0.05")
	policy := BillingTolerancePolicy{Version: "tol-v1", AbsoluteTolerance: abs, RelativeTolerance: rel}
	tests := []struct {
		name     string
		expected string
		actual   string
		want     bool
	}{
		{"delta zero", "1.000", "1.000", true},
		{"exactly absolute tolerance", "1.000", "1.001", true},
		{"exactly relative tolerance", "1.000", "1.05", true},
		{"just above relative tolerance", "1.000", "1.0501", false},
		{"expected zero within absolute", "0", "0.0005", true},
		{"expected zero above absolute", "0", "0.002", false},
		{"actual zero small expected in tolerance", "0.0005", "0", true},
		{"actual zero large expected out of tolerance", "1", "0", false},
		{"negative amounts symmetric", "-1.000", "-1.0005", true},
		{"negative amounts exactly relative tolerance", "-1.000", "-1.05", true},
		{"negative amounts out of tolerance", "-1.000", "-1.0501", false},
		{"tiny amounts", "0.0000001", "0.00000010001", true},
		{"huge amounts relative", "1000000000", "1000000005", true},
		{"huge amounts out of tolerance", "1000000000", "1100000000", false},
		{"currency policy version echoed", "2", "2", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expected := decimal.RequireFromString(tt.expected)
			actual := decimal.RequireFromString(tt.actual)
			got := ComputeBillingDelta(expected, actual, policy)
			assert.Equal(t, tt.want, got.WithinTolerance)
			assert.Equal(t, "tol-v1", got.PolicyVersion)
			assert.True(t, got.Delta.GreaterThanOrEqual(decimal.Zero))
		})
	}
}

// TestComputeBillingDeltaAbsoluteOnlyBoundary 用「仅绝对容差」策略精确测边界，
// 避免相对容差覆盖绝对容差边界导致用例自相矛盾。
func TestComputeBillingDeltaAbsoluteOnlyBoundary(t *testing.T) {
	policy := BillingTolerancePolicy{
		Version:           "tol-abs-only",
		AbsoluteTolerance: decimal.RequireFromString("0.001"),
		RelativeTolerance: decimal.Zero,
	}
	assert.True(t, ComputeBillingDelta(decimal.RequireFromString("1.000"), decimal.RequireFromString("1.001"), policy).WithinTolerance)
	assert.False(t, ComputeBillingDelta(decimal.RequireFromString("1.000"), decimal.RequireFromString("1.0011"), policy).WithinTolerance)
}

// TestComputeBillingDeltaNegativeToleranceNotLoosening 锁定负容差按 0 处理。
func TestComputeBillingDeltaNegativeToleranceNotLoosening(t *testing.T) {
	policy := BillingTolerancePolicy{
		Version:           "tol-neg",
		AbsoluteTolerance: decimal.RequireFromString("-1"),
		RelativeTolerance: decimal.RequireFromString("-1"),
	}
	got := ComputeBillingDelta(decimal.RequireFromString("1"), decimal.RequireFromString("1.0000001"), policy)
	assert.False(t, got.WithinTolerance)
}

// TestParseBillingDeltaAmountFailClosed 锁定非法金额不得被当作 0。
func TestParseBillingDeltaAmountFailClosed(t *testing.T) {
	valid, err := ParseBillingDeltaAmount("0.000000000001")
	require.NoError(t, err)
	assert.Equal(t, "0.000000000001", valid.String())

	for _, raw := range []string{"", "NaN", "Inf", "abc"} {
		_, err := ParseBillingDeltaAmount(raw)
		assert.Error(t, err, "raw=%s must fail closed", raw)
	}
}

// TestTolerancePolicyVersionIsolation 锁定历史结论不被当前容差重算覆盖：
// 不同版本的策略对同一组金额可得出不同结论，且结果记录策略版本。
func TestTolerancePolicyVersionIsolation(t *testing.T) {
	expected := decimal.RequireFromString("1")
	actual := decimal.RequireFromString("1.03")
	strict := BillingTolerancePolicy{Version: "strict", AbsoluteTolerance: decimal.Zero, RelativeTolerance: decimal.RequireFromString("0.01")}
	loose := BillingTolerancePolicy{Version: "loose", AbsoluteTolerance: decimal.Zero, RelativeTolerance: decimal.RequireFromString("0.10")}
	assert.False(t, ComputeBillingDelta(expected, actual, strict).WithinTolerance)
	assert.True(t, ComputeBillingDelta(expected, actual, loose).WithinTolerance)
}
