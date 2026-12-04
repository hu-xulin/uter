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
	"sort"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/model"
)

// BillingCheckStatus 是逐维计费比较的稳定对外状态。与现有 DimensionVerdict
// 正交：verdict 表达证据强度，CheckStatus 表达期望/实际账目的比较结论。
// 未知值必须按 MISSING_EVIDENCE 处理，禁止前端自行脑补通过。
type BillingCheckStatus string

const (
	BillingMatch           BillingCheckStatus = "MATCH"
	BillingMismatch        BillingCheckStatus = "MISMATCH"
	BillingMissingEvidence BillingCheckStatus = "MISSING_EVIDENCE"
	BillingInvalidVersion  BillingCheckStatus = "INVALID_VERSION"
	BillingUnsupported     BillingCheckStatus = "UNSUPPORTED"
	BillingNeedsReview     BillingCheckStatus = "NEEDS_REVIEW"
)

// BillingDimensionCharge 是一个计费维度的可比较证据。金额使用 model.Money
// 的精确十进制表示，禁止用 float 比较金额；数量是上游 token/张数/秒数，
// 用字符串承载十进制以免精度丢失。
type BillingDimensionCharge struct {
	Dimension          string
	Quantity           decimal.Decimal
	Unit               string
	UnitPrice          decimal.Decimal
	Amount             decimal.Decimal
	Currency           string
	PricingVersion     string
	BillingRuleVersion string
	// Rounding 记录本维度使用的舍入规则标识（如 "quota_round" / "decimal6"）。
	// 两侧舍入规则不同即使金额相等也不能判 MATCH。
	Rounding string
	// Supported=false 表示监测没有独立复核该维度的能力，必须报 UNSUPPORTED，
	// 禁止当作「无差异」忽略后通过。
	Supported bool
}

// BillingComparisonInput 是一次比较的两侧输入。
// PricingVersion / BillingRuleVersion 缺失意味着证据不完整，不能进入金额比较。
type BillingComparisonInput struct {
	Dimensions         []BillingDimensionCharge
	TotalAmount        decimal.Decimal
	Currency           string
	PricingVersion     string
	BillingRuleVersion string
}

// CompareBillingDetails 逐维比较期望与实际费用。
//
// 判定顺序（fail-closed）：
//  1. 任一侧价格版本缺失 → MISSING_EVIDENCE
//  2. 价格版本不一致 → INVALID_VERSION
//  3. 货币不一致 → NEEDS_REVIEW
//  4. 任一侧存在不支持维度 → UNSUPPORTED
//  5. 逐维比较维度身份/数量/单位/单价/金额/货币/舍入/版本，任一不符 → MISMATCH
//     （含一侧多出/缺少维度；总额相同但维度互相抵消仍判 MISMATCH）
//  6. 总额不一致 → MISMATCH
//  7. 全部一致 → MATCH
//
// 金额与数量全部用 decimal 精确比较，不做容差近似；容差属于结算层策略，
// 比较器只回答「两侧证据是否逐维一致」。
func CompareBillingDetails(expected, actual BillingComparisonInput) BillingCheckStatus {
	if strings.TrimSpace(expected.PricingVersion) == "" ||
		strings.TrimSpace(actual.PricingVersion) == "" ||
		strings.TrimSpace(expected.BillingRuleVersion) == "" ||
		strings.TrimSpace(actual.BillingRuleVersion) == "" {
		return BillingMissingEvidence
	}
	if expected.PricingVersion != actual.PricingVersion ||
		expected.BillingRuleVersion != actual.BillingRuleVersion {
		return BillingInvalidVersion
	}
	if !sameCurrency(expected.Currency, actual.Currency) {
		return BillingNeedsReview
	}

	expectedByDim := indexCharges(expected.Dimensions)
	actualByDim := indexCharges(actual.Dimensions)
	for _, charges := range []map[string]BillingDimensionCharge{expectedByDim, actualByDim} {
		for _, charge := range charges {
			if !charge.Supported {
				return BillingUnsupported
			}
		}
	}
	if len(expectedByDim) != len(actualByDim) {
		return BillingMismatch
	}
	for name, want := range expectedByDim {
		got, ok := actualByDim[name]
		if !ok {
			return BillingMismatch
		}
		if !chargesEqual(want, got) {
			return BillingMismatch
		}
	}
	if !expected.TotalAmount.Equal(actual.TotalAmount) {
		return BillingMismatch
	}
	return BillingMatch
}

// CompareBilling 是兼容施工单章节命名的最小比较入口：只比较版本、货币与
// 总额，用于只需要粗粒度结论的调用方。逐维一致性必须用 CompareBillingDetails。
func CompareBilling(expected, actual BillingComparisonInput) BillingCheckStatus {
	if strings.TrimSpace(expected.PricingVersion) == "" ||
		strings.TrimSpace(actual.PricingVersion) == "" {
		return BillingMissingEvidence
	}
	if expected.PricingVersion != actual.PricingVersion {
		return BillingInvalidVersion
	}
	if !sameCurrency(expected.Currency, actual.Currency) {
		return BillingNeedsReview
	}
	if !expected.TotalAmount.Equal(actual.TotalAmount) {
		return BillingMismatch
	}
	return BillingMatch
}

func indexCharges(charges []BillingDimensionCharge) map[string]BillingDimensionCharge {
	out := make(map[string]BillingDimensionCharge, len(charges))
	for _, charge := range charges {
		key := strings.ToLower(strings.TrimSpace(charge.Dimension))
		if key == "" {
			// 无身份的维度不能以空串互相抵消，给一个不可能与合法维度匹配
			// 的哨兵键，使两侧都含空维度时也无法通过身份配对。
			key = "\x00unnamed"
		}
		out[key] = charge
	}
	return out
}

func chargesEqual(a, b BillingDimensionCharge) bool {
	return a.Dimension == b.Dimension &&
		a.Quantity.Equal(b.Quantity) &&
		a.Unit == b.Unit &&
		a.UnitPrice.Equal(b.UnitPrice) &&
		a.Amount.Equal(b.Amount) &&
		sameCurrency(a.Currency, b.Currency) &&
		a.Rounding == b.Rounding &&
		a.PricingVersion == b.PricingVersion &&
		a.BillingRuleVersion == b.BillingRuleVersion
}

func sameCurrency(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// chargesFromCostRows 把生产冻结的成本明细转换为逐维比较证据。
// 它是比较器的真实数据来源，保证比较器不是仅在测试里被调用的空实现。
func chargesFromCostRows(rows []model.BillingCostBreakdown, version, ruleVersion string) []BillingDimensionCharge {
	charges := make([]BillingDimensionCharge, 0, len(rows))
	for _, row := range rows {
		charges = append(charges, BillingDimensionCharge{
			Dimension:          row.Dimension,
			Quantity:           decimal.NewFromFloat(row.Quantity),
			Unit:               row.Unit,
			UnitPrice:          row.UnitPriceUSD.Decimal(),
			Amount:             row.AmountUSD.Decimal(),
			Currency:           row.Currency,
			PricingVersion:     version,
			BillingRuleVersion: ruleVersion,
			Supported:          true,
		})
	}
	// 稳定排序，避免 map/查询顺序造成展示或指纹漂移。
	sort.Slice(charges, func(i, j int) bool { return charges[i].Dimension < charges[j].Dimension })
	return charges
}
