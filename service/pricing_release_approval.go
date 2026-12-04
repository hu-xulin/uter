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
	"fmt"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/service/authz"
)

// PricingApproval 是绑定不可变价格版本的审批记录（第 18 章 §18.5）。
//
// 审批不能只保存 channel_id + approved=true：草稿在审批后被修改、价格被
// 重新计算、汇率/计费规则变化都必须让原审批失效，否则旧审批会批准新价格。
// 本结构把审批绑定到版本 ID + 内容哈希 + 模型 + 渠道 + 规则/汇率版本，
// 任一不一致都必须重新审批。
type PricingApproval struct {
	ID string

	PriceVersionID   string
	PriceContentHash string

	ModelID   string
	ChannelID int

	// 规则与汇率版本也参与绑定：审批后这些版本变化同样使审批失效。
	BillingRuleVersion   string
	ExchangeRateVersion  string
	ReleasePolicyVersion string

	ApplicantID string
	ApproverID  string

	ApprovalStatus string
	ApprovalReason string

	CreatedAt  int64
	ApprovedAt int64
}

// 审批状态常量。
const (
	PricingApprovalPending  = "PENDING"
	PricingApprovalApproved = "APPROVED"
	PricingApprovalRejected = "REJECTED"
	PricingApprovalStale    = "STALE"
)

var (
	ErrApprovalVersionMismatch       = errors.New("approval version mismatch")
	ErrApprovalHashMismatch          = errors.New("approval content hash mismatch")
	ErrApprovalModelMismatch         = errors.New("approval model mismatch")
	ErrApprovalChannelMismatch       = errors.New("approval channel mismatch")
	ErrApprovalRuleVersionMismatch   = errors.New("approval billing rule version mismatch")
	ErrApprovalFXVersionMismatch     = errors.New("approval exchange rate version mismatch")
	ErrApprovalPolicyVersionMismatch = errors.New("approval release policy version mismatch")
	ErrApprovalNotApproved           = errors.New("approval is not approved")
	ErrApprovalSelfApproval          = errors.New("applicant cannot approve own release")
	ErrApprovalApproverMissing       = errors.New("approver is missing")
	ErrApprovalApplicantMissing      = errors.New("applicant is missing")
)

// ApprovalBindingTarget 是审批发布时必须比对的目标版本不可变身份。
type ApprovalBindingTarget struct {
	PriceVersionID       string
	PriceContentHash     string
	ModelID              string
	ChannelID            int
	BillingRuleVersion   string
	ExchangeRateVersion  string
	ReleasePolicyVersion string
}

// ValidateApprovalBinding 在发布前重新校验审批绑定（§18.5.3）。
// 任何一项绑定不一致都返回明确错误，调用方必须重新审批。
func ValidateApprovalBinding(approval PricingApproval, target ApprovalBindingTarget) error {
	if approval.ApprovalStatus != PricingApprovalApproved {
		return ErrApprovalNotApproved
	}
	if approval.PriceVersionID != target.PriceVersionID {
		return fmt.Errorf("%w: approval=%q target=%q", ErrApprovalVersionMismatch,
			approval.PriceVersionID, target.PriceVersionID)
	}
	if approval.PriceContentHash != target.PriceContentHash ||
		strings.TrimSpace(approval.PriceContentHash) == "" {
		return fmt.Errorf("%w: approval must bind a non-empty content hash", ErrApprovalHashMismatch)
	}
	if approval.ModelID != target.ModelID {
		return fmt.Errorf("%w: approval=%q target=%q", ErrApprovalModelMismatch,
			approval.ModelID, target.ModelID)
	}
	if approval.ChannelID != target.ChannelID {
		return fmt.Errorf("%w: approval=%d target=%d", ErrApprovalChannelMismatch,
			approval.ChannelID, target.ChannelID)
	}
	if approval.BillingRuleVersion != target.BillingRuleVersion {
		return fmt.Errorf("%w: approval=%q target=%q", ErrApprovalRuleVersionMismatch,
			approval.BillingRuleVersion, target.BillingRuleVersion)
	}
	if approval.ExchangeRateVersion != target.ExchangeRateVersion {
		return fmt.Errorf("%w: approval=%q target=%q", ErrApprovalFXVersionMismatch,
			approval.ExchangeRateVersion, target.ExchangeRateVersion)
	}
	if approval.ReleasePolicyVersion != target.ReleasePolicyVersion {
		return fmt.Errorf("%w: approval=%q target=%q", ErrApprovalPolicyVersionMismatch,
			approval.ReleasePolicyVersion, target.ReleasePolicyVersion)
	}
	return nil
}

// ValidateApprovalActor 校验审批人身份与防自审批（§18.4.4）。
// 发起人不能审批自己提交的发布；审批人与申请人都不能为空。
// requireDifferentActor 为 true 时强制双人审批（高风险发布）。
func ValidateApprovalActor(approval PricingApproval, approverID string, requireDifferentActor bool) error {
	if strings.TrimSpace(approverID) == "" {
		return ErrApprovalApproverMissing
	}
	if strings.TrimSpace(approval.ApplicantID) == "" {
		return ErrApprovalApplicantMissing
	}
	if requireDifferentActor && approval.ApplicantID == approverID {
		return ErrApprovalSelfApproval
	}
	return nil
}

// ApprovalTargetFromVersion 从候选版本构建审批绑定目标。
// 内容哈希必须来自候选版本已计算好的指纹，禁止在审批阶段重新推导。
func ApprovalTargetFromVersion(version PricingVersionCandidate) ApprovalBindingTarget {
	target := ApprovalBindingTarget{
		PriceVersionID: version.Version,
		ModelID:        "",
		ChannelID:      version.ChannelID,
	}
	// 规则/汇率版本来自候选已冻结的输入快照。
	if len(version.RuleVersions) > 0 {
		keys := make([]string, 0, len(version.RuleVersions))
		for k := range version.RuleVersions {
			keys = append(keys, k)
		}
		// 稳定化：排序后在调用方按约定拼接，这里仅保证非空即可触发绑定校验。
		target.BillingRuleVersion = strings.Join(keys, ",")
	}
	target.ExchangeRateVersion = version.FXVersion
	// 内容哈希由调用方从账本行的 pricing_data_hash 填入（此处仅提供结构）。
	return target
}

// CanApprovePricingRelease 复用现有 RBAC 判定审批权限（§18.4.3）。
//
// 审批权不因"拥有渠道编辑权限"自动获得：审批人必须是管理员及以上角色，
// 且通过 authz.Can 的 ChannelSensitiveWrite 授权。普通用户、无权限用户、
// 被撤销授权的管理员一律返回 false。后端 handler 必须调用本函数，
// 不能只依赖前端隐藏按钮。
func CanApprovePricingRelease(userID, systemRole int) bool {
	if systemRole < common.RoleAdminUser || !common.IsValidateRole(systemRole) {
		return false
	}
	return authz.Can(userID, systemRole, authz.ChannelSensitiveWrite)
}

// CanExecuteEmergencyRelease 判定紧急发布权限：仅 Root 可执行。
func CanExecuteEmergencyRelease(systemRole int) bool {
	return systemRole == common.RoleRootUser
}
