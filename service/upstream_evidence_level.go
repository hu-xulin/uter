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

// UpstreamEvidenceLevel 是上游实际扣费证据等级（第 17 章 17.5.1）。
// 字符串直接作为对外契约，禁止把 L3 理论推算展示为实际扣费已验证。
type UpstreamEvidenceLevel string

const (
	// EvidenceLevelL1 上游官方账单明细，可关联到测试请求 —— 唯一能证明实际扣费的等级。
	EvidenceLevelL1 UpstreamEvidenceLevel = "L1"
	// EvidenceLevelL2 上游账号级消费记录/用量接口 —— 只能证明账号维度费用。
	EvidenceLevelL2 UpstreamEvidenceLevel = "L2"
	// EvidenceLevelL3 仅按上游价格与 Usage 推算 —— 只能证明理论采购成本。
	EvidenceLevelL3 UpstreamEvidenceLevel = "L3"
)

// EvidenceLevelInput 是判定证据等级的输入。字段语义全部来自既有结构：
//   - InvoiceLineLinked：存在可用请求 ID 关联到本次探针的上游账单行；
//   - AccountLevelOnly：只取到账号级消费记录；
//   - AccountAuthorized：上游账号身份与账单访问已授权；
//   - InvoiceStatus：供应商发票对账状态（BillingVerify* 之一）。
type EvidenceLevelInput struct {
	InvoiceLineLinked bool
	AccountLevelOnly  bool
	AccountAuthorized bool
	InvoiceStatus     string
}

// ResolveUpstreamEvidenceLevel 判定证据等级，fail-closed。
//
// 判定顺序（从强到弱）：
//  1. L1：有请求级关联账单行、账号已授权，且发票对账状态精确为 RECONCILED；
//  2. L2：账号已授权且有账号级消费记录（即便发票未对账也只能到账号维度）；
//  3. L3：其余情况只有理论推算，绝不升级为已验证实际扣费。
//
// 关键：InvoicedLineLinked 单独为真但账号未授权、或发票状态不是 RECONCILED时，
// 一律降级 L3。空输入恒为 L3。
func ResolveUpstreamEvidenceLevel(in EvidenceLevelInput) UpstreamEvidenceLevel {
	if in.AccountAuthorized && in.InvoiceLineLinked && in.InvoiceStatus == BillingVerifySupplierInvoiceReconciled {
		return EvidenceLevelL1
	}
	if in.AccountAuthorized && in.AccountLevelOnly {
		return EvidenceLevelL2
	}
	return EvidenceLevelL3
}

// ProvesActualCharge 回答该等级是否能证明"上游实际扣费"。只有 L1 为真。
// 管理端与风险门禁必须用它来阻止 L2/L3 被展示为实际扣费验证通过。
func (l UpstreamEvidenceLevel) ProvesActualCharge() bool { return l == EvidenceLevelL1 }

// DisplayLabel 返回对外展示标签，明确标注验证边界。
// 禁止在 UI 上出现"L3 已验证实际扣费"这类组合。
func (l UpstreamEvidenceLevel) DisplayLabel() string {
	switch l {
	case EvidenceLevelL1:
		return "L1 · 上游实际扣费已验证（请求级账单）"
	case EvidenceLevelL2:
		return "L2 · 账号级验证（未精确到请求）"
	case EvidenceLevelL3:
		return "L3 · 理论成本推算（非实际扣费）"
	default:
		return "L3 · 理论成本推算（非实际扣费）"
	}
}
