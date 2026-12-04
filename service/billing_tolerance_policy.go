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
	"github.com/shopspring/decimal"
)

// BillingTolerancePolicy 是版本化容差策略（第 17 章 17.6.3）。
// 历史核验必须使用当时的版本，禁止用当前容差重算覆盖历史结论。
type BillingTolerancePolicy struct {
	Version           string          `json:"version"`
	Provider          string          `json:"provider,omitempty"`
	Model             string          `json:"model,omitempty"`
	BillingDimension  string          `json:"billing_dimension,omitempty"`
	Currency          string          `json:"currency,omitempty"`
	AbsoluteTolerance decimal.Decimal `json:"absolute_tolerance"`
	RelativeTolerance decimal.Decimal `json:"relative_tolerance"`
	EffectiveFrom     int64           `json:"effective_from,omitempty"`
	EffectiveUntil    int64           `json:"effective_until,omitempty"`
}

// BillingDelta 是高精度金额差异（第 17 章 17.6.2）。
type BillingDelta struct {
	Expected        decimal.Decimal `json:"expected"`
	Actual          decimal.Decimal `json:"actual"`
	Delta           decimal.Decimal `json:"delta"`
	WithinTolerance bool            `json:"within_tolerance"`
	PolicyVersion   string          `json:"policy_version,omitempty"`
	Reason          string          `json:"reason,omitempty"`
}

// ComputeBillingDelta 计算金额差异并按版本化容差判定。
//
// 规则：
//   - 金额必须是有限十进制数；解析失败、NaN、无穷大一律 fail-closed（超容差）；
//   - 绝对容差优先：|expected-actual| <= absoluteTolerance 即通过；
//   - 相对容差：expected 为 0 时不适用（避免除零与"零变非负即通过"），
//     否则 |delta| <= |expected| × relativeTolerance；
//   - 容差本身为负数时按 0 处理，不放宽。
func ComputeBillingDelta(expected, actual decimal.Decimal, policy BillingTolerancePolicy) BillingDelta {
	delta := expected.Sub(actual).Abs()
	result := BillingDelta{
		Expected:      expected,
		Actual:        actual,
		Delta:         delta,
		PolicyVersion: policy.Version,
	}

	absTol := policy.AbsoluteTolerance
	if absTol.LessThan(decimal.Zero) {
		absTol = decimal.Zero
	}
	relTol := policy.RelativeTolerance
	if relTol.LessThan(decimal.Zero) {
		relTol = decimal.Zero
	}

	if delta.LessThanOrEqual(absTol) {
		result.WithinTolerance = true
		return result
	}
	if expected.IsZero() {
		result.Reason = "expected is zero and delta exceeds absolute tolerance"
		return result
	}
	allowed := expected.Abs().Mul(relTol)
	if delta.LessThanOrEqual(allowed) {
		result.WithinTolerance = true
		return result
	}
	result.Reason = "delta exceeds absolute and relative tolerance"
	return result
}

// ParseBillingDeltaAmount 把字符串解析为高精度金额，失败返回 error。
// 调用方必须对 error fail-closed，不得用零值替代。
func ParseBillingDeltaAmount(raw string) (decimal.Decimal, error) {
	return decimal.NewFromString(raw)
}
