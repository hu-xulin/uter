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

import "strings"

// BillingVerificationStatus 是第 17 章计费核验的**整体状态**。
//
// 这是收敛层，不替换也不复制既有状态机：
//   - CostVerificationOutcome（VERIFIED/MISMATCH/BLOCKED/UNVERIFIED）
//   - BillingVerify* 四级证据链
//   - DimensionVerdict 六态
//   - PriceVerificationStatus 四态
//
// 各自仍在其原有边界内工作；本类型只把四个核验子项（成本/账单/用量/证据）
// 的结论收敛为一个对外状态，供管理端与风险门禁使用。任何未知值一律 fail-closed。
type BillingVerificationStatus string

const (
	VerifyPending BillingVerificationStatus = "PENDING"
	VerifyRunning BillingVerificationStatus = "RUNNING"

	VerifyPass           BillingVerificationStatus = "PASS"
	VerifyPassNormalized BillingVerificationStatus = "PASS_NORMALIZED"

	VerifyCostMismatch  BillingVerificationStatus = "COST_MISMATCH"
	VerifyBillMismatch  BillingVerificationStatus = "BILL_MISMATCH"
	VerifyUsageMismatch BillingVerificationStatus = "USAGE_MISMATCH"
	VerifyPriceMismatch BillingVerificationStatus = "PRICE_MISMATCH"

	VerifyEvidenceMissing    BillingVerificationStatus = "EVIDENCE_MISSING"
	VerifyUpstreamUnverified BillingVerificationStatus = "UPSTREAM_UNVERIFIED"

	VerifyBlocked BillingVerificationStatus = "BLOCKED"
	VerifyError   BillingVerificationStatus = "ERROR"
)

// SubStatusRole 标识一个子项状态所处的核验位置。同一个既有状态值
// （例如 "MISMATCH"）在成本位与账单位必须收敛为不同的整体状态。
type SubStatusRole string

const (
	SubStatusCost     SubStatusRole = "cost"
	SubStatusBill     SubStatusRole = "bill"
	SubStatusUsage    SubStatusRole = "usage"
	SubStatusEvidence SubStatusRole = "evidence"
)

// IsPass 回答整体状态是否真正通过。只有 PASS 与 PASS_NORMALIZED 算通过，
// 其余（含 PENDING/RUNNING/BLOCKED/ERROR）一律不算。
func (s BillingVerificationStatus) IsPass() bool {
	return s == VerifyPass || s == VerifyPassNormalized
}

// IsTerminal 回答整体状态是否为终态。PENDING/RUNNING 不是终态。
func (s BillingVerificationStatus) IsTerminal() bool {
	switch s {
	case VerifyPending, VerifyRunning:
		return false
	default:
		return true
	}
}

// normalizeVerificationSubStatus 把任意既有状态字符串映射到统一子项状态。
//
// 优先级：
//  1. 已经是明确的 BillingVerificationStatus 常量 → 原样保留（不因角色改写）；
//  2. 既有状态机的别名 → 按角色映射（VERIFIED→PASS、MISMATCH→角色化 mismatch、
//     UNVERIFIED→UPSTREAM_UNVERIFIED、BLOCKED→BLOCKED、STALE/NEEDS_REVIEW→BLOCKED）；
//  3. 未知值（含 UNKNOWN/SKIPPED/NOT_SUPPORTED/空串）→ BLOCKED，绝不落到 PASS。
func normalizeVerificationSubStatus(raw string, role SubStatusRole) BillingVerificationStatus {
	key := strings.ToUpper(strings.TrimSpace(raw))

	// 1. 已经是统一状态：直接采信，避免二次角色化把 COST_MISMATCH 改错。
	switch BillingVerificationStatus(key) {
	case VerifyPending, VerifyRunning, VerifyPass, VerifyPassNormalized,
		VerifyCostMismatch, VerifyBillMismatch, VerifyUsageMismatch, VerifyPriceMismatch,
		VerifyEvidenceMissing, VerifyUpstreamUnverified, VerifyBlocked, VerifyError:
		return BillingVerificationStatus(key)
	}

	// 2. 既有状态机别名 → 按角色映射。
	switch key {
	case "VERIFIED", "MATCHED", "MATCH", "PASS":
		return VerifyPass
	case "MISMATCH", "FAILED", "FAIL":
		return mismatchForRole(role)
	case "BLOCKED", "AUTHORIZATION_REQUIRED", "STALE", "NEEDS_REVIEW", "EXPIRED":
		// 价格过期/待复核/缺授权都是硬阻断，不能降级为"未验证"继续售卖。
		return VerifyBlocked
	case "UNVERIFIED", "EVIDENCE_UNVERIFIED", "NOT_APPLICABLE":
		return VerifyUpstreamUnverified
	case "EVIDENCE_MISSING", "MISSING", "PRICE_VERSION_MISSING", "NO_PRICE_VERSION",
		"BILLING_RULE_VERSION_MISSING", "FX_VERSION_MISSING":
		return VerifyEvidenceMissing
	case "PENDING", "RUNNING", "IN_PROGRESS":
		return VerifyPending
	case "ERROR", "EXCEPTION":
		return VerifyError
	default:
		// 3. 未知值 fail-closed。
		return VerifyBlocked
	}
}

func mismatchForRole(role SubStatusRole) BillingVerificationStatus {
	switch role {
	case SubStatusCost:
		return VerifyCostMismatch
	case SubStatusBill:
		return VerifyBillMismatch
	case SubStatusUsage:
		return VerifyUsageMismatch
	case SubStatusEvidence:
		return VerifyPriceMismatch
	default:
		// 角色未知时 fail-closed 到阻断，而不是任意一种 mismatch。
		return VerifyBlocked
	}
}

// ResolveBillingVerificationStatus 把四个核验子项收敛为整体状态。
//
// 失败优先级（越靠前越硬）：
//
//	ERROR > BLOCKED > 四类 mismatch > EVIDENCE_MISSING/UPSTREAM_UNVERIFIED
//	> PENDING/RUNNING > 非 PASS 未知态(BLOCKED) > PASS_NORMALIZED > PASS
//
// 关键约束（第 17 章 17.2.3/17.2.4）：
//   - 上游实际扣费无法取得、Usage 缺维度、价格版本/计费规则版本/汇率版本缺失、
//     身份无法确认、证据缺失、金额超容差，一律不能 PASS；
//   - UNKNOWN/SKIPPED/NOT_SUPPORTED 等未知态经归一化后落到 BLOCKED，绝不转 PASS；
//   - 只有在所有子项均完成且符合容差时才返回 PASS。
func ResolveBillingVerificationStatus(
	costStatus string,
	billStatus string,
	usageStatus string,
	evidenceStatus string,
) BillingVerificationStatus {
	cost := normalizeVerificationSubStatus(costStatus, SubStatusCost)
	bill := normalizeVerificationSubStatus(billStatus, SubStatusBill)
	usage := normalizeVerificationSubStatus(usageStatus, SubStatusUsage)
	evidence := normalizeVerificationSubStatus(evidenceStatus, SubStatusEvidence)
	statuses := []BillingVerificationStatus{cost, bill, usage, evidence}

	// 硬错误与阻断优先于金额差异：没有凭据或解析失败时，"差异为 0"没有意义。
	for _, status := range statuses {
		if status == VerifyError {
			return VerifyError
		}
	}
	for _, status := range statuses {
		if status == VerifyBlocked {
			return VerifyBlocked
		}
	}
	// 金额/用量差异：按 cost → bill → usage → evidence 的固定顺序返回首个。
	for _, status := range statuses {
		switch status {
		case VerifyCostMismatch, VerifyBillMismatch, VerifyUsageMismatch, VerifyPriceMismatch:
			return status
		}
	}
	for _, status := range statuses {
		switch status {
		case VerifyEvidenceMissing, VerifyUpstreamUnverified:
			return status
		}
	}
	for _, status := range statuses {
		if status == VerifyPending || status == VerifyRunning {
			return VerifyPending
		}
	}
	// 走到这里只剩 PASS / PASS_NORMALIZED：任一归一化通过即整体归一化通过。
	for _, status := range statuses {
		if status == VerifyPassNormalized {
			return VerifyPassNormalized
		}
	}
	return VerifyPass
}
