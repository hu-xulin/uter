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
	"errors"
	"strings"

	"github.com/uter-ai/uter/model"
)

// CostDependency 是售价规则对采购成本的显式依赖声明（第 3 章兼容补充）。
//
// 规则不允许在执行时隐式回退：依赖采购成本的规则必须先声明 REQUIRED，
// 并在计算前通过第 2/11 章的正式成本资格门禁；不依赖成本的规则必须声明 NONE。
// 未声明（空/未知）一律 fail-closed，禁止默认成任何一种。
type CostDependency string

const (
	CostDependencyNone     CostDependency = "NONE"
	CostDependencyRequired CostDependency = "REQUIRED"
	CostDependencyUnset    CostDependency = ""
)

// 成本型售价规则的门禁结果码。字符串是对外契约，前端与审计日志据此展示，
// 禁止用布尔值替代，也禁止把 BLOCKED 当成"成本为 0 继续计算"。
const (
	SalePriceCostGateOK                  = ""
	SalePriceCostBlockedUnavailable      = "BLOCKED_COST_UNAVAILABLE"
	SalePriceCostBlockedUndeclared       = "BLOCKED_COST_DEPENDENCY_UNDECLARED"
	SalePriceCostBlockedContradiction    = "BLOCKED_COST_DEPENDENCY_CONTRADICTION"
	SalePriceCostBlockedEstimateOnly     = "BLOCKED_COST_ESTIMATE_ONLY"
	SalePriceCostBlockedVersionUnchanged = "BLOCKED_COST_DEPENDENCY_VERSION_UNCHANGED"
)

// SalePriceCostGateResult 是成本依赖门禁的结论。
// EstimateOnly=true 表示只允许管理端预览，不得进入正式售价、利润或发布。
type SalePriceCostGateResult struct {
	Allowed      bool   `json:"allowed"`
	Code         string `json:"code,omitempty"`
	Reason       string `json:"reason,omitempty"`
	EstimateOnly bool   `json:"estimate_only,omitempty"`
}

func costGateBlocked(code, reason string) SalePriceCostGateResult {
	return SalePriceCostGateResult{Allowed: false, Code: code, Reason: reason}
}

// ParseCostDependency 解析显式声明。未知/空值返回 Unset，由校验环节拒绝。
func ParseCostDependency(raw string) CostDependency {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case string(CostDependencyNone):
		return CostDependencyNone
	case string(CostDependencyRequired):
		return CostDependencyRequired
	default:
		return CostDependencyUnset
	}
}

// DefaultCostDependencyForBase 给出基准类型对应的默认依赖，仅用于兼容历史规则。
//
//	PURCHASE_COST / UPSTREAM_QUOTE -> REQUIRED（两者都是真实采购成本口径）
//	OFFICIAL_PRICE / MANUAL_BASE_PRICE -> NONE
//
// 注意：这是"推断"而不是"声明"。显式声明缺失时仍应走 Undeclared 阻断，
// 本函数只供迁移期给历史规则打初始值，不得用于绕过声明校验。
func DefaultCostDependencyForBase(base SalePriceBaseKind) CostDependency {
	switch base {
	case SalePriceBasePurchaseCost, SalePriceBaseUpstreamQuote:
		return CostDependencyRequired
	case SalePriceBaseOfficial, SalePriceBaseUterOfficial, SalePriceBaseChannelOriginal, SalePriceBaseManual:
		return CostDependencyNone
	default:
		return CostDependencyUnset
	}
}

// ValidateCostDependencyDeclaration 校验声明自身是否合法（不涉及成本值）。
//
// 两类矛盾必须阻断：
//   - 基准是采购成本/上游报价，却声明 NONE（既用成本又不承认依赖）；
//   - 基准是官方价/人工价，却声明 REQUIRED（凭空引入成本依赖）。
func ValidateCostDependencyDeclaration(base SalePriceBaseKind, dep CostDependency) error {
	if dep == CostDependencyUnset {
		return errors.New(SalePriceCostBlockedUndeclared)
	}
	expected := DefaultCostDependencyForBase(base)
	if expected == CostDependencyUnset {
		// 基准本身未声明：先解决基准，不允许只声明依赖就放行。
		return errors.New(SalePriceCostBlockedUndeclared)
	}
	if expected != dep {
		return errors.New(SalePriceCostBlockedContradiction)
	}
	return nil
}

// EvaluateSalePriceCostGate 是成本型售价规则执行前的唯一门禁。
//
// 语义（第 3 章兼容补充）：
//   - 声明 NONE：不读取成本，直接允许（规则必须自身有可用基准）；
//   - 声明 REQUIRED：成本必须通过第 2/11 章资格校验，否则 BLOCKED_COST_UNAVAILABLE，
//     绝不允许把成本当 0、借用官方价或历史成本；
//   - 声明缺失：BLOCKED_COST_DEPENDENCY_UNDECLARED；
//   - 成本可用但为估算态：ESTIMATE_ONLY，仅预览，不得发布。
func EvaluateSalePriceCostGate(dep CostDependency, cost model.PurchaseCostResult) SalePriceCostGateResult {
	switch dep {
	case CostDependencyNone:
		return SalePriceCostGateResult{Allowed: true}
	case CostDependencyRequired:
		if !cost.Available {
			detail := cost.Reason
			if strings.TrimSpace(detail) == "" {
				detail = "no confirmed purchase cost"
			}
			// 原因里必须带稳定状态码，便于审计与前端定位，而不是只给一句自然语言。
			return costGateBlocked(SalePriceCostBlockedUnavailable,
				string(cost.Status)+": cost-dependent rule requires a confirmed purchase cost ("+detail+")")
		}
		return SalePriceCostGateResult{Allowed: true}
	default:
		return costGateBlocked(SalePriceCostBlockedUndeclared,
			"cost_dependency must be explicitly declared as NONE or REQUIRED")
	}
}

// EvaluateEstimatePreviewGate 判定估算成本能否用于管理端预览。
//
// 估算值允许预览（标记 ESTIMATE_ONLY），但不得参与正式售价、利润、自动调整或发布。
func EvaluateEstimatePreviewGate(dep CostDependency, estimate model.PurchaseCostResult) SalePriceCostGateResult {
	if dep != CostDependencyRequired {
		return costGateBlocked(SalePriceCostBlockedContradiction,
			"estimate preview only applies to cost-dependent rules")
	}
	if estimate.Available {
		// 估算若被当成可用成本传入，说明上游把估算升级成了确认成本，必须阻断。
		return costGateBlocked(SalePriceCostBlockedUnavailable,
			"estimate must not be presented as an available confirmed cost")
	}
	if estimate.Status != model.CostEstimatedOnly {
		return costGateBlocked(SalePriceCostBlockedUnavailable,
			"estimate preview requires COST_ESTIMATED_ONLY, got "+string(estimate.Status))
	}
	return SalePriceCostGateResult{Allowed: true, EstimateOnly: true, Code: "ESTIMATE_ONLY"}
}

// CostDependencyChangeRequiresNewVersion 回答依赖声明变化是否必须产生新规则版本。
// NONE 与 REQUIRED 之间任何方向的变化都会改变计算语义，必须版本化并重新审批。
func CostDependencyChangeRequiresNewVersion(oldDep, newDep CostDependency) bool {
	if oldDep == newDep {
		return false
	}
	return oldDep != CostDependencyUnset || newDep != CostDependencyUnset
}

// ValidateCostDependencyVersionChange 在发布前校验依赖变化已伴随新版本。
// 未变化返回 nil；变化但版本号相同则阻断，禁止原地改写规则语义。
func ValidateCostDependencyVersionChange(oldDep, newDep CostDependency, oldVersion, newVersion string) error {
	if !CostDependencyChangeRequiresNewVersion(oldDep, newDep) {
		return nil
	}
	if strings.TrimSpace(newVersion) == "" || strings.TrimSpace(oldVersion) == strings.TrimSpace(newVersion) {
		return errors.New(SalePriceCostBlockedVersionUnchanged)
	}
	return nil
}
