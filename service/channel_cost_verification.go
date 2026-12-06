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
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// CostVerificationOutcome 是真实采购成本验证的结论（方案 §4.6）。
type CostVerificationOutcome string

const (
	CostVerificationVerified   CostVerificationOutcome = "VERIFIED"
	CostVerificationMismatch   CostVerificationOutcome = "MISMATCH"
	CostVerificationBlocked    CostVerificationOutcome = "BLOCKED"
	CostVerificationUnverified CostVerificationOutcome = "UNVERIFIED"
)

// CostVerificationResult 携带三条对账关系的逐项结果与失败原因。
type CostVerificationResult struct {
	Outcome CostVerificationOutcome `json:"outcome"`
	Reason  string                  `json:"reason,omitempty"`
	// TaskStatus 是本次成本验证的执行态，与价格验证态正交（方案 §9.1）。
	// BLOCKED（缺授权）与 PARTIALLY_COMPLETED（有数据但不一致）分开。
	TaskStatus TaskExecutionStatus `json:"task_status"`
	// TheoreticalVsBill 理论成本 ↔ 上游账单金额
	TheoreticalVsBill bool `json:"theoretical_vs_bill"`
	// BillVsBalance 上游账单金额 ↔ 账户余额变化
	BillVsBalance bool `json:"bill_vs_balance"`
	// UsageVsBill 系统记录用量 ↔ 上游账单用量
	UsageVsBill bool `json:"usage_vs_bill"`
	// AuthorityEvidence 是服务端真实账户凭据/账单访问校验的非机密证据标签。
	// 为空表示没有通过服务端授权。
	AuthorityEvidence string `json:"authority_evidence,omitempty"`
	// BalanceDeltaUSD 是服务端从真实上游用量账本独立推导出的余额变化。
	BalanceDeltaUSD string `json:"balance_delta_usd,omitempty"`
	// VerifiedAt 是服务端完成真实账户校验的 Unix 秒。
	VerifiedAt int64 `json:"verified_at,omitempty"`
}

// IsVerified 只有当三条对账关系全部成立时才返回 true，且必须是真实数据。
func (r CostVerificationResult) IsVerified() bool {
	return r.Outcome == CostVerificationVerified && r.TheoreticalVsBill && r.BillVsBalance && r.UsageVsBill
}

// CostVerificationInput 是成本验证的输入。所有金额用 Decimal 字符串，
// 禁止浮点近似；账单/余额/用量缺失时对应指针为 nil。
type CostVerificationInput struct {
	HasAuthority       bool            // 是否有真实账户凭据与账单授权
	TheoreticalCostUSD string          // 按独立用量语义计算的理论成本
	BillAmountUSD      string          // 上游账单金额
	BalanceDeltaUSD    string          // 账户余额变化（扣费额）
	SystemUsage        string          // 系统记录用量
	BillUsage          string          // 上游账单用量
	Tolerance          decimal.Decimal // 容差比例，如 0.05 = 5%
}

// ChannelCostVerificationEngine 是真实采购成本独立验证引擎（方案 §4.6）。
type ChannelCostVerificationEngine struct{}

// decimalWithinTolerance 比较两个十进制数是否在容差内。
// 与监测模块已有的 int 版 withinTolerance 刻意分开：本函数用 Decimal 处理金额，避免浮点近似。
func decimalWithinTolerance(a, b decimal.Decimal, tolerance decimal.Decimal) bool {
	diff := a.Sub(b).Abs()
	// 采购成本常见在毫美元级；若分母保底 1 美元，0.004 与 0.009 也会被
	// 判成一致，验证将失去意义。这里按两侧实际金额取相对基准，只有两边
	// 都为 0 时才要求严格相等。
	base := decimal.Max(a.Abs(), b.Abs())
	if base.IsZero() {
		return a.Equal(b)
	}
	return diff.Div(base).LessThanOrEqual(tolerance)
}

// Verify 执行三条独立对账。
//
// 关键 fail-closed：没有真实账户凭据时，无论数字多么"吻合"，一律返回
// BLOCKED: AUTHORIZATION_REQUIRED，绝不返回 VERIFIED（方案 §4.6 / H7）。
func (ChannelCostVerificationEngine) Verify(in CostVerificationInput) (result CostVerificationResult) {
	// 所有 return 路径统一填充执行态，避免 BLOCKED/MISMATCH 路径漏标（方案 §9.1）。
	defer func() { result.TaskStatus = TaskExecutionStatusForCostVerification(result.Outcome) }()
	if !in.HasAuthority {
		return CostVerificationResult{
			Outcome: CostVerificationBlocked,
			Reason:  "BLOCKED: AUTHORIZATION_REQUIRED — real upstream account credentials and bill access are required",
		}
	}
	theoretical, errT := decimal.NewFromString(strings.TrimSpace(in.TheoreticalCostUSD))
	bill, errB := decimal.NewFromString(strings.TrimSpace(in.BillAmountUSD))
	balance, errBal := decimal.NewFromString(strings.TrimSpace(in.BalanceDeltaUSD))
	sysUsage, errSU := decimal.NewFromString(strings.TrimSpace(in.SystemUsage))
	billUsage, errBU := decimal.NewFromString(strings.TrimSpace(in.BillUsage))
	if errT != nil || errB != nil || errBal != nil || errSU != nil || errBU != nil {
		return CostVerificationResult{
			Outcome: CostVerificationUnverified,
			Reason:  "one or more reconciliation inputs are missing or not a valid decimal",
		}
	}
	tolerance := in.Tolerance
	if tolerance.LessThan(decimal.Zero) {
		tolerance = decimal.Zero
	}

	result = CostVerificationResult{
		TheoreticalVsBill: decimalWithinTolerance(theoretical, bill, tolerance),
		BillVsBalance:     decimalWithinTolerance(bill, balance, tolerance),
		UsageVsBill:       decimalWithinTolerance(sysUsage, billUsage, tolerance),
	}
	if result.TheoreticalVsBill && result.BillVsBalance && result.UsageVsBill {
		result.Outcome = CostVerificationVerified
		return result
	}
	result.Outcome = CostVerificationMismatch
	var failed []string
	if !result.TheoreticalVsBill {
		failed = append(failed, "theoretical_vs_bill")
	}
	if !result.BillVsBalance {
		failed = append(failed, "bill_vs_balance")
	}
	if !result.UsageVsBill {
		failed = append(failed, "usage_vs_bill")
	}
	result.Reason = fmt.Sprintf("reconciliation mismatch: %s", strings.Join(failed, ", "))
	return result
}
