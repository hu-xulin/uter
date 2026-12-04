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
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestDeriveTaskExecutionStatusMatrix 覆盖方案 §9.1 的四态任务执行状态。
// BLOCKED（外部授权/环境缺失）与 PARTIALLY_COMPLETED（部分维度完成）必须
// 分开，不能继续共用 PARTIALLY_VERIFIED。
func TestDeriveTaskExecutionStatusMatrix(t *testing.T) {
	cases := []struct {
		name                             string
		contractOK, catalogOK, persisted bool
		blocked                          bool
		want                             TaskExecutionStatus
	}{
		{"全部成功", true, true, true, false, TaskStatusSuccess},
		{"契约硬失败", false, true, true, false, TaskStatusFailed},
		{"缺授权阻断", true, true, true, true, TaskStatusBlocked},
		{"报告未落库", true, true, false, false, TaskStatusPartiallyCompleted},
		{"目录部分完成", true, false, true, false, TaskStatusPartiallyCompleted},
		{"失败优先于阻断", false, true, true, true, TaskStatusFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want,
				DeriveTaskExecutionStatus(tc.contractOK, tc.catalogOK, tc.persisted, tc.blocked))
		})
	}
}

// TestTaskExecutionStatusNeverPublishesPrice 锁定正交性：任何任务态都不得
// 被当作「价格已验证」，包括 SUCCESS。
func TestTaskExecutionStatusNeverPublishesPrice(t *testing.T) {
	for _, status := range []TaskExecutionStatus{
		TaskStatusSuccess, TaskStatusFailed, TaskStatusBlocked, TaskStatusPartiallyCompleted,
	} {
		assert.False(t, status.CanPublishPrice(), "%s must not license a verified price", status)
	}
}

// TestParseTaskExecutionStatusFailsClosed 覆盖未知输入与空值。
func TestParseTaskExecutionStatusFailsClosed(t *testing.T) {
	for _, raw := range []string{"SUCCESS", "FAILED", "BLOCKED", "PARTIALLY_COMPLETED"} {
		assert.Equal(t, TaskExecutionStatus(raw), ParseTaskExecutionStatus(raw))
	}
	for _, raw := range []string{"", "PARTIALLY_VERIFIED", "UNKNOWN", "passed"} {
		assert.Equal(t, TaskStatusBlocked, ParseTaskExecutionStatus(raw))
	}
}

// TestTaskExecutionStatusForCostVerification 覆盖成本验证结论到任务态的映射：
// 缺授权是 BLOCKED，数字不一致是有证据的部分完成，不得混为一谈。
func TestTaskExecutionStatusForCostVerification(t *testing.T) {
	cases := map[CostVerificationOutcome]TaskExecutionStatus{
		CostVerificationVerified:   TaskStatusSuccess,
		CostVerificationMismatch:   TaskStatusPartiallyCompleted,
		CostVerificationUnverified: TaskStatusPartiallyCompleted,
		CostVerificationBlocked:    TaskStatusBlocked,
		"":                         TaskStatusBlocked,
	}
	for outcome, want := range cases {
		assert.Equal(t, want, TaskExecutionStatusForCostVerification(outcome), string(outcome))
	}
}

// TestVerificationSummarySeparatesTaskAndPriceStatus 保证任务摘要同时输出
// 价格验证态与任务执行态，历史消费者仍能读到 status 字段。
func TestVerificationSummarySeparatesTaskAndPriceStatus(t *testing.T) {
	summary := ChannelPricingVerificationSummary(ChannelPricingVerificationResult{
		OverallStatus:   ChannelPricingVerifyStatusSuccess,
		ContractStatus:  UpstreamReconcileRulesPassed,
		SyncRunID:       "run-1",
		ReportPersisted: true,
	})
	assert.Contains(t, summary, "status=SUCCESS")
	assert.Contains(t, summary, "task_status=SUCCESS")
	assert.Contains(t, summary, "run_id=run-1")

	blocked := ChannelPricingVerificationSummary(ChannelPricingVerificationResult{
		OverallStatus:  ChannelPricingVerifyStatusPartial,
		ContractStatus: UpstreamReconcilePartial,
		SyncRunID:      "run-2",
	})
	assert.Contains(t, blocked, "status=PARTIALLY_VERIFIED")
	assert.Contains(t, blocked, "task_status=PARTIALLY_COMPLETED")
}

// TestCostVerificationEngineFillsTaskStatus 锁定成本验证生产引擎在所有
// return 路径都填充执行态（审计 §2 表第 6 行：该函数曾 0 生产调用）。
func TestCostVerificationEngineFillsTaskStatus(t *testing.T) {
	engine := ChannelCostVerificationEngine{}
	blocked := engine.Verify(CostVerificationInput{HasAuthority: false})
	assert.Equal(t, CostVerificationBlocked, blocked.Outcome)
	assert.Equal(t, TaskStatusBlocked, blocked.TaskStatus,
		"缺授权必须产出 BLOCKED 任务态，不得与有数据但不一致混为一谈")

	unverified := engine.Verify(CostVerificationInput{
		HasAuthority:       true,
		TheoreticalCostUSD: "not-a-number",
		BillAmountUSD:      "1",
		BalanceDeltaUSD:    "1",
		SystemUsage:        "1",
		BillUsage:          "1",
	})
	assert.Equal(t, TaskStatusPartiallyCompleted, unverified.TaskStatus)

	matched := engine.Verify(CostVerificationInput{
		HasAuthority:       true,
		TheoreticalCostUSD: "1",
		BillAmountUSD:      "1",
		BalanceDeltaUSD:    "1",
		SystemUsage:        "100",
		BillUsage:          "100",
	})
	assert.Equal(t, CostVerificationVerified, matched.Outcome)
	assert.Equal(t, TaskStatusSuccess, matched.TaskStatus)
}

// TestVerificationTaskStatusUsesCommonDerivation 锁定自动验证路径复用通用
// 推导真源，避免两套优先级口径（审计 §2 表第 6 行）。
func TestVerificationTaskStatusUsesCommonDerivation(t *testing.T) {
	cases := []struct {
		overall, contract  string
		blocked, persisted bool
		want               TaskExecutionStatus
	}{
		{"SUCCESS", UpstreamReconcileRulesPassed, false, true, TaskStatusSuccess},
		{"SUCCESS", UpstreamReconcileRulesPassed, false, false, TaskStatusPartiallyCompleted},
		{"PARTIAL", UpstreamReconcilePartial, false, true, TaskStatusPartiallyCompleted},
		{ChannelPricingVerifyStatusFailed, UpstreamReconcileRuleFailed, false, true, TaskStatusFailed},
		{"PARTIAL", UpstreamReconcilePartial, true, true, TaskStatusBlocked},
	}
	for _, tc := range cases {
		got := DeriveTaskExecutionStatusFromVerification(tc.overall, tc.contract, tc.blocked, tc.persisted)
		assert.Equal(t, tc.want, got, "%s/%s blocked=%v persisted=%v", tc.overall, tc.contract, tc.blocked, tc.persisted)
	}
}
