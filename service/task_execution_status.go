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

// TaskExecutionStatus 是方案 §9.1 定义的任务执行状态，与价格验证状态
// （VERIFIED / STALE / NEEDS_REVIEW / UNVERIFIED）正交。
//
// 过去把缺失授权、部分完成都塞进 PARTIALLY_VERIFIED，既混淆了「任务跑完」
// 与「价格可信」，也让外部无法区分「缺凭据」和「部分维度失败」。本枚举
// 只描述任务本身，任何取值都不能作为已验证价格发布的依据。
type TaskExecutionStatus string

const (
	TaskStatusSuccess            TaskExecutionStatus = "SUCCESS"
	TaskStatusFailed             TaskExecutionStatus = "FAILED"
	TaskStatusBlocked            TaskExecutionStatus = "BLOCKED"
	TaskStatusPartiallyCompleted TaskExecutionStatus = "PARTIALLY_COMPLETED"
)

// TaskBlockedReason 是 BLOCKED 的机器可读原因码，避免把原因埋在自由文本里。
const (
	TaskBlockedAuthorizationRequired  = "AUTHORIZATION_REQUIRED"
	TaskBlockedEnvironmentUnavailable = "ENVIRONMENT_UNAVAILABLE"
)

// CanPublishPrice 恒为 false：任务执行成功不等于价格已验证。
func (TaskExecutionStatus) CanPublishPrice() bool { return false }

// ParseTaskExecutionStatus 对未知值 fail-closed 为 BLOCKED，绝不当成成功。
func ParseTaskExecutionStatus(raw string) TaskExecutionStatus {
	switch TaskExecutionStatus(raw) {
	case TaskStatusSuccess, TaskStatusFailed, TaskStatusBlocked, TaskStatusPartiallyCompleted:
		return TaskExecutionStatus(raw)
	default:
		return TaskStatusBlocked
	}
}

// DeriveTaskExecutionStatus 由任务事实推导执行状态。
//
// 顺序：硬失败 > 外部阻断 > 部分完成 > 全部成功。报告未落库属于部分完成，
// 不是失败：规则可能已经执行成功，只是持久化不可用；但它绝不能算 SUCCESS。
func DeriveTaskExecutionStatus(contractOK, catalogOK, reportPersisted, blocked bool) TaskExecutionStatus {
	if !contractOK {
		return TaskStatusFailed
	}
	if blocked {
		return TaskStatusBlocked
	}
	if !reportPersisted || !catalogOK {
		return TaskStatusPartiallyCompleted
	}
	return TaskStatusSuccess
}

// DeriveTaskExecutionStatusFromVerification 把定价自动验证的执行事实映射为
// 任务态。OverallStatus 仍保留原有取值给历史消费者，本函数提供独立口径。
func DeriveTaskExecutionStatusFromVerification(
	overallStatus string,
	contractStatus string,
	blocked bool,
	reportPersisted bool,
) TaskExecutionStatus {
	contractOK := overallStatus != ChannelPricingVerifyStatusFailed && contractStatus != ChannelPricingVerifyContractError
	catalogOK := overallStatus == ChannelPricingVerifyStatusSuccess
	// 复用通用推导真源，保证 "硬失败 > 外部阻断 > 部分完成 > 成功" 的优先级
	// 在自动验证路径与通用任务路径完全一致，不出现两套口径。
	return DeriveTaskExecutionStatus(contractOK, catalogOK, reportPersisted, blocked)
}

// TaskExecutionStatusForCostVerification 把真实采购成本验证的结论映射为
// 任务执行态。BLOCKED（缺授权）与 PARTIALLY_COMPLETED（有数据但不一致/缺证据）
// 必须分开，不能都叫 PARTIALLY_VERIFIED。
func TaskExecutionStatusForCostVerification(outcome CostVerificationOutcome) TaskExecutionStatus {
	switch outcome {
	case CostVerificationBlocked:
		return TaskStatusBlocked
	case CostVerificationVerified:
		return TaskStatusSuccess
	case CostVerificationMismatch, CostVerificationUnverified:
		return TaskStatusPartiallyCompleted
	default:
		return TaskStatusBlocked
	}
}
