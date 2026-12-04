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
	"math"
	"strconv"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// DimensionVerdict 是监测逐维输出的六态（方案 §12.4）。
// 必须逐模型逐维度输出，禁止只显示一个模型级 PASS 掩盖维度失败。
type DimensionVerdict string

const (
	DimensionVerdictPass        DimensionVerdict = "PASS"
	DimensionVerdictMismatch    DimensionVerdict = "MISMATCH"
	DimensionVerdictBlocked     DimensionVerdict = "BLOCKED"
	DimensionVerdictUnverified  DimensionVerdict = "UNVERIFIED"
	DimensionVerdictStale       DimensionVerdict = "STALE"
	DimensionVerdictNeedsReview DimensionVerdict = "NEEDS_REVIEW"
)

// DimensionVerdictInput 是判定一个维度结论的输入。
type DimensionVerdictInput struct {
	Matched      bool                          // 预期与实际一致
	Mismatched   bool                          // 明确不一致
	HasAuthority bool                          // 是否有真实账户凭据
	PriceStatus  model.PriceVerificationStatus // 价格验证状态
	HasEvidence  bool                          // 是否有可复现证据
}

// ResolveDimensionVerdict 把监测输入归一到六态。
// 判定优先级：无凭据 → BLOCKED；明确不一致 → MISMATCH；价格过期/待复核 →
// STALE / NEEDS_REVIEW；一致且有证据 → PASS；其余 fail-closed 为 UNVERIFIED。
//
// 价格状态必须排在 PASS 之前：一个价格已过期（STALE）或跨来源冲突
// （NEEDS_REVIEW）的维度，即使本次观测一致，也不能报 PASS。否则这两条状态
// 在运行路径上永远不可达，六态退化成三态，审计（P1-10）指出的正是这一点。
func ResolveDimensionVerdict(in DimensionVerdictInput) DimensionVerdict {
	if !in.HasAuthority {
		return DimensionVerdictBlocked
	}
	if in.Mismatched {
		return DimensionVerdictMismatch
	}
	switch in.PriceStatus {
	case model.PriceVerificationStale:
		return DimensionVerdictStale
	case model.PriceVerificationNeedsReview:
		return DimensionVerdictNeedsReview
	}
	if in.Matched && in.HasEvidence {
		return DimensionVerdictPass
	}
	// 已验证但本次没有可比对证据，不得报 PASS；其余状态一律 fail-closed。
	return DimensionVerdictUnverified
}

// DimensionVerdictDetail 是单个维度的完整监测结果（方案 §12.4）。
type DimensionVerdictDetail struct {
	Dimension string           `json:"dimension"`
	Verdict   DimensionVerdict `json:"verdict"`
	Expected  string           `json:"expected,omitempty"`
	Actual    string           `json:"actual,omitempty"`
	// ExpectedCharge/ActualCharge 是内部配额（quota），用于与结算流水对账；
	// ExpectedUSD/ActualUSD 是同一笔账的美元口径。两者不可互相替代：
	// quota 不是金额，把 quota 差额当美元展示会给出错误的成本量级。
	ExpectedCharge  string `json:"expected_charge,omitempty"`
	ActualCharge    string `json:"actual_charge,omitempty"`
	ExpectedUSD     string `json:"expected_usd,omitempty"`
	ActualUSD       string `json:"actual_usd,omitempty"`
	DifferenceUSD   string `json:"difference_usd,omitempty"`
	DifferenceRatio string `json:"difference_ratio,omitempty"`
	Source          string `json:"source,omitempty"`
	BillRecord      string `json:"bill_record,omitempty"`
	RequestID       string `json:"request_id,omitempty"`
	PriceVersion    string `json:"price_version,omitempty"`
	// PriceStatus 是本维度判定所依据的价格验证状态。报告必须能回答
	// 「这条结论建立在什么价格证据上」，否则 STALE 无法与 PASS 区分。
	PriceStatus string `json:"price_status,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// IsPass 回答该维度是否真正通过（只有 PASS 算通过，其余一律不算）。
func (d DimensionVerdictDetail) IsPass() bool {
	return d.Verdict == DimensionVerdictPass
}

// ParseDimensionVerdict 解析六态字符串，未知值 fail-closed 到 UNVERIFIED。
func ParseDimensionVerdict(raw string) DimensionVerdict {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case string(DimensionVerdictPass):
		return DimensionVerdictPass
	case string(DimensionVerdictMismatch):
		return DimensionVerdictMismatch
	case string(DimensionVerdictBlocked):
		return DimensionVerdictBlocked
	case string(DimensionVerdictStale):
		return DimensionVerdictStale
	case string(DimensionVerdictNeedsReview):
		return DimensionVerdictNeedsReview
	default:
		return DimensionVerdictUnverified
	}
}

// buildRuntimeDimensionVerdicts 把监测 run 的每个维度映射为六态输出。
// 分数只表达覆盖程度，verdict 表达证据强度：缺证据、缺授权、价格过期都
// 不能被高分伪装成 PASS；计费维度还要求独立重算与全链路凭证。
func buildRuntimeDimensionVerdicts(result *UpstreamMonitorResult) []DimensionVerdictDetail {
	if result == nil {
		return nil
	}
	// 价格状态与版本来自价格行事实（PriceEvidence），不是监测自己编的。
	// 未观测到价格行时保持 UNVERIFIED，绝不按「没读到 = 正常」放行。
	priceStatus := monitorPriceStatus(result.PriceEvidence)
	runPriceVersion := strings.TrimSpace(result.PriceEvidence.PricingVersion)
	out := make([]DimensionVerdictDetail, 0, len(result.Dimensions))
	for _, dimension := range result.Dimensions {
		detail := DimensionVerdictDetail{
			Dimension:    dimension.Key,
			Expected:     dimension.Summary,
			Actual:       strings.Join(dimension.Findings, "; "),
			Source:       "upstream_monitor_run",
			PriceVersion: runPriceVersion,
			PriceStatus:  string(priceStatus),
		}
		if dimension.Key == DimensionBilling {
			detail.RequestID = result.Billing.UterRequestID
			// 计费维度用自己的同请求快照版本；它是比渠道行更强的证据。
			if version := strings.TrimSpace(result.Billing.PricingVersion); version != "" {
				detail.PriceVersion = version
			}
			detail.ExpectedCharge = fmt.Sprintf("%d", result.Billing.TheoreticalQuota)
			detail.ActualCharge = fmt.Sprintf("%d", result.Billing.UterActualQuota)
			// quota 是内部积分，不是美元。金额必须单独换算后再展示，
			// 否则「差额 350」会被读成 350 美元。
			expectedUSD := quotaAmountUSD(result.Billing.TheoreticalQuota)
			actualUSD := quotaAmountUSD(result.Billing.UterActualQuota)
			detail.ExpectedUSD = formatUSDAmount(expectedUSD)
			detail.ActualUSD = formatUSDAmount(actualUSD)
			detail.DifferenceUSD = formatUSDAmount(actualUSD - expectedUSD)
			detail.DifferenceRatio = model.FormatRatio(
				strconv.Itoa(absInt(result.Billing.QuotaDelta)),
				strconv.Itoa(absInt(result.Billing.TheoreticalQuota)),
			)
		}
		if dimension.Skipped {
			detail.Verdict = DimensionVerdictUnverified
			detail.Reason = "dimension skipped: no observation for this depth/model type"
			out = append(out, detail)
			continue
		}

		input := DimensionVerdictInput{
			HasAuthority: len(dimension.Findings) > 0 || dimension.Score > 0 || strings.TrimSpace(dimension.Summary) != "",
			Matched:      dimension.Score >= 80,
			Mismatched:   dimension.Score == 0,
			HasEvidence:  len(dimension.Findings) > 0,
			PriceStatus:  priceStatus,
		}
		if dimension.Key == DimensionBilling {
			input.HasAuthority = result.Billing.Mode == "full_chain" && result.Billing.UterRequestID != ""
			input.Matched = result.Billing.Status == BillingReconMatched &&
				result.Billing.Derivation == BillingDerivationIndependent
			input.Mismatched = result.Billing.Status == BillingReconMismatched
			input.HasEvidence = result.Billing.Derivation == BillingDerivationIndependent &&
				result.Billing.TheoreticalQuota > 0 && result.Billing.UterRequestID != ""
			switch result.Billing.Derivation {
			case BillingDerivationUnverified, BillingDerivationSharedEngine:
				input.PriceStatus = model.PriceVerificationNeedsReview
			case BillingDerivationIndependent:
				input.PriceStatus = model.PriceVerificationVerified
			}
			detail.BillRecord = result.Billing.UterRequestID
			detail.PriceStatus = string(input.PriceStatus)
		}
		detail.Verdict = ResolveDimensionVerdict(input)
		detail.Reason = string(detail.Verdict)
		if !input.HasAuthority {
			detail.Reason = "authorization or same-request evidence is missing"
		} else if input.Mismatched {
			detail.Reason = "observed result differs from the expected billing/measurement contract"
		} else if detail.Verdict == DimensionVerdictStale {
			detail.Reason = "the price contract backing this dimension is stale and must be re-verified"
		} else if detail.Verdict == DimensionVerdictNeedsReview {
			detail.Reason = "the price contract backing this dimension is under review"
		}
		out = append(out, detail)
	}
	return out
}

// quotaAmountUSD 把内部配额换算成美元。QuotaPerUnit 非法时返回 0，
// 调用方据此显示 0 而不是 Inf/NaN；这是展示口径，不参与任何结算判定。
func quotaAmountUSD(quota int) float64 {
	if common.QuotaPerUnit <= 0 {
		return 0
	}
	return float64(quota) / common.QuotaPerUnit
}

// formatUSDAmount 输出可精确回读的美元数值，保留 6 位小数以覆盖
// $0.001 级的小额探测成本。
func formatUSDAmount(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return ""
	}
	return strconv.FormatFloat(value, 'f', 6, 64)
}

// absInt 返回绝对值，供差额比例计算使用（MinInt 时保持非负）。
func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
