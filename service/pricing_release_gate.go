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
	"context"
	"errors"
	"fmt"

	"github.com/uter-ai/uter/model"
)

// PricingReleaseGateDecision 是发布门禁的最终裁决（第 18 章 §18.3/§18.4）。
// 它把统一状态机、资格检查器、审批绑定三项结果聚合为一个可审计结论。
type PricingReleaseGateDecision struct {
	Allowed bool                  `json:"allowed"`
	Mode    ReleaseMode           `json:"mode"`
	Checks  []PricingReleaseCheck `json:"checks"`
	// ReleaseStatus 是门禁判定后的目标流程状态；不允许发布时为拒绝原因态。
	ReleaseStatus model.PricingReleaseStatus `json:"release_status"`
	Reason        string                     `json:"reason,omitempty"`
}

// PricingReleaseGateInput 是发布门禁的输入，聚合发布模式、状态转换、
// 资格证据与审批绑定。所有字段由调用方从真源填充，门禁本身不重算价格。
type PricingReleaseGateInput struct {
	Mode ReleaseMode
	// 当前流程状态与目标状态（状态机判定）。
	FromStatus model.PricingReleaseStatus
	ToStatus   model.PricingReleaseStatus
	// 资格检查证据（真源结果）。
	Evidence ReleaseEvidence
	// 审批绑定目标与审批记录（MANUAL 模式必需）。
	Approval       *PricingApproval
	ApprovalTarget ApprovalBindingTarget
	// 审批人身份与是否要求双人审批。
	ApproverID            string
	RequireDifferentActor bool
	// 自动发布策略（AUTO 模式）。
	PolicyAllowsAuto bool
	HasUnresolvedP0  bool
}

var (
	ErrReleaseGateStatusTransition  = errors.New("release gate: illegal status transition")
	ErrReleaseGateApprovalBinding   = errors.New("release gate: approval binding invalid")
	ErrReleaseGateApprovalActor     = errors.New("release gate: approval actor invalid")
	ErrReleaseGateBlockingCheck     = errors.New("release gate: blocking check failed")
	ErrReleaseGateAutoPublishDenied = errors.New("release gate: auto publish denied")
)

// EvaluatePricingReleaseGate 是发布前不可绕过的门禁判定（纯函数，可测试）。
// 判定顺序：
//  1. 状态机合法转换（非法越级直接拒绝）；
//  2. 统一资格检查（任一阻断项失败则保持不可发布）；
//  3. 按模式执行授权：
//     - MANUAL：审批绑定哈希一致 + 审批人合法 + 防自审批；
//     - AUTO：策略允许 + 无未解决 P0 + 无阻断项；
//     - EMERGENCY：不允许绕过版本完整性与金额安全（阻断项仍必须全过），
//     但允许在审批记录缺失时带原因放行——调用方必须生成后续核验任务与审计。
func EvaluatePricingReleaseGate(ctx context.Context, input PricingReleaseGateInput) PricingReleaseGateDecision {
	_ = ctx
	decision := PricingReleaseGateDecision{
		Mode:          input.Mode,
		Checks:        ValidateReleaseEvidence(input.Evidence),
		ReleaseStatus: input.FromStatus,
	}
	deny := func(status model.PricingReleaseStatus, reason string) PricingReleaseGateDecision {
		decision.Allowed = false
		decision.ReleaseStatus = status
		decision.Reason = reason
		return decision
	}

	// 1. 状态机：PUBLISHING -> PUBLISHED 等转换必须合法。
	if err := model.ValidatePricingReleaseTransition(input.FromStatus, input.ToStatus); err != nil {
		return deny(model.PricingBlocked, ErrReleaseGateStatusTransition.Error()+": "+err.Error())
	}

	// 2. 资格检查：阻断项失败即拒绝，且不修改当前生效价格。
	if HasBlockingReleaseCheck(decision.Checks) {
		return deny(model.PricingBlocked, ErrReleaseGateBlockingCheck.Error())
	}

	// 3. 按模式授权。
	switch input.Mode {
	case ReleaseManual:
		if input.Approval == nil {
			return deny(model.PricingPendingApproval, ErrReleaseGateApprovalBinding.Error()+": approval missing")
		}
		if err := ValidateApprovalBinding(*input.Approval, input.ApprovalTarget); err != nil {
			return deny(model.PricingBlocked, fmt.Sprintf("%s: %v", ErrReleaseGateApprovalBinding, err))
		}
		if err := ValidateApprovalActor(*input.Approval, input.ApproverID, input.RequireDifferentActor); err != nil {
			return deny(model.PricingBlocked, fmt.Sprintf("%s: %v", ErrReleaseGateApprovalActor, err))
		}
	case ReleaseAuto:
		if !CanAutoPublish(decision.Checks, input.HasUnresolvedP0, input.PolicyAllowsAuto) {
			// 需要人工处理的情况进入待审批，而非直接发布。
			return deny(model.PricingPendingApproval, ErrReleaseGateAutoPublishDenied.Error())
		}
	case ReleaseEmergency:
		// 紧急发布不允许绕过版本完整性与金额安全校验：
		// 阻断项已在第 2 步全部通过，这里仅校验版本哈希绑定。
		if !input.Evidence.VersionHashMatches {
			return deny(model.PricingBlocked, ErrReleaseGateApprovalBinding.Error()+": emergency cannot bypass version hash")
		}
	default:
		return deny(model.PricingBlocked, "unknown release mode: "+string(input.Mode))
	}

	decision.Allowed = true
	decision.ReleaseStatus = input.ToStatus
	return decision
}
