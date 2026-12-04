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
)

// PricingRollbackAudit 是施工单 16.7.4 要求的一次回滚操作记录。
//
// 根因链：现有 RollbackAutomaticPricingVersion 只创建一个 RolledBackFrom
// 指向目标的新版本，虽然满足"不改写历史"，但没有独立的操作事件——
// 无法回答谁、因为什么、基于哪份证据、在哪个前序版本上发起回滚。
// "回滚成功"四个字不是审计记录。
//
// 本结构是纯值对象，写入由调用方（controller 的操作审计链）完成；
// 校验前置条件与前后版本绑定在这里集中，任何调用方都必须先通过它。
type PricingRollbackAudit struct {
	RollbackID        string
	ChannelID         int
	PreviousVersionID string
	TargetVersionID   string
	OperatorID        string
	Reason            string
	ApprovalID        string
	Result            string
	CreatedAt         int64

	// 证据绑定：回滚目标必须具备可复现的内容哈希，且证据仍符合当前策略。
	TargetContentHash string
	TargetFXVersion   string
}

const (
	PricingRollbackResultSuccess = "SUCCESS"
	PricingRollbackResultFailed  = "FAILED"
)

var (
	ErrRollbackTargetMissing      = errors.New("rollback target version is missing")
	ErrRollbackTargetHashMissing  = errors.New("rollback target content hash is missing")
	ErrRollbackOperatorMissing    = errors.New("rollback operator is missing")
	ErrRollbackReasonMissing      = errors.New("rollback reason is required")
	ErrRollbackSelfTarget         = errors.New("rollback target equals the active version")
	ErrRollbackTargetFailed       = errors.New("cannot roll back to a failed release")
	ErrRollbackApprovalMissing    = errors.New("rollback approval id is required")
	ErrRollbackResultUnrecognized = errors.New("unrecognized rollback result")
)

// ValidatePricingRollbackAudit 在回滚执行前集中校验 16.7.2 的前置条件。
// 它只做纯判定，不查询数据库：调用方负责把加载到的目标版本信息填入事件。
func ValidatePricingRollbackAudit(audit PricingRollbackAudit) error {
	if strings.TrimSpace(audit.TargetVersionID) == "" {
		return ErrRollbackTargetMissing
	}
	if strings.TrimSpace(audit.TargetContentHash) == "" {
		return ErrRollbackTargetHashMissing
	}
	if strings.TrimSpace(audit.OperatorID) == "" {
		return ErrRollbackOperatorMissing
	}
	if strings.TrimSpace(audit.Reason) == "" {
		return ErrRollbackReasonMissing
	}
	if audit.PreviousVersionID != "" && audit.PreviousVersionID == audit.TargetVersionID {
		return ErrRollbackSelfTarget
	}
	switch audit.Result {
	case PricingRollbackResultSuccess, PricingRollbackResultFailed:
	default:
		return ErrRollbackResultUnrecognized
	}
	return nil
}

// PricingRollbackAuditParams 把审计事件投影为操作审计的 params，
// 供 controller 层复用 model.RecordOperationAuditLog，避免另造审计体系。
func PricingRollbackAuditParams(audit PricingRollbackAudit) map[string]any {
	return map[string]any{
		"rollback_id":         audit.RollbackID,
		"channel_id":          audit.ChannelID,
		"previous_version_id": audit.PreviousVersionID,
		"target_version_id":   audit.TargetVersionID,
		"operator_id":         audit.OperatorID,
		"reason":              audit.Reason,
		"approval_id":         audit.ApprovalID,
		"result":              audit.Result,
		"target_content_hash": audit.TargetContentHash,
		"target_fx_version":   audit.TargetFXVersion,
		"created_at":          audit.CreatedAt,
	}
}

// RequireRollbackApproval 判断当前渠道是否需要审批号。
// 施工单要求 approval_id 可追溯；对敏感写渠道必须有审批，普通渠道留空
// 但审计事件仍保留该字段，不把它伪装成已审批。
func RequireRollbackApproval(sensitive bool, approvalID string) error {
	if sensitive && strings.TrimSpace(approvalID) == "" {
		return fmt.Errorf("%w: sensitive channel rollback requires an approval id", ErrRollbackApprovalMissing)
	}
	return nil
}
