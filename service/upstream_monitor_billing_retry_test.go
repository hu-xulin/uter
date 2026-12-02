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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

// 让重试等待在测试中瞬间完成，避免真实退避拖慢测试。
func fastSnapshotRetry(t *testing.T) {
	t.Helper()
	previous := billingSnapshotLookupWait
	billingSnapshotLookupWait = func(time.Duration) {}
	t.Cleanup(func() { billingSnapshotLookupWait = previous })
}

const retryExpr = `tier("base", p * 2 + c * 10)`

func settledRetrySnapshot(requestID string) model.BillingPriceSnapshot {
	return model.BillingPriceSnapshot{
		RequestId:             requestID,
		ModelName:             "test-model",
		BillingMode:           "tiered_expr",
		BillingExpression:     retryExpr,
		BillingExpressionHash: billingexpr.ExprHashString(retryExpr),
		GroupRatio:            1,
		QuotaPerUnit:          common.QuotaPerUnit,
		UsageBreakdown:        `{"prompt_tokens":100,"completion_tokens":50}`,
		SettledQuota:          350,
		SettleStatus:          model.BillingSnapshotStatusSettled,
		PricingVersion:        "sale-retry",
	}
}

// 核心回归：网关在响应返回给客户端之后才落结算快照。监测立刻查会落空，
// 必须有界退避重试到快照 settled，否则出现"快照存在却报 record not found"
// 的假阴性（真实事故：报告 5301）。
func TestReconcileBillingRetriesSnapshotSavedAfterResponse(t *testing.T) {
	setupMonitorBillingDB(t)
	fastSnapshotRetry(t)
	const requestID = "probe-req-late-snapshot"
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	// 模拟网关：HTTP 响应已经发出，但快照还没落库；第三轮查询时才写入。
	writes := 0
	originalLookup := billingSnapshotLookup
	billingSnapshotLookup = func(reqID, modelName string) (*model.BillingPriceSnapshot, error) {
		writes++
		if writes >= 3 {
			snap := settledRetrySnapshot(reqID)
			require.NoError(t, model.SaveBillingPriceSnapshot(snap))
		}
		return originalLookup(reqID, modelName)
	}
	t.Cleanup(func() { billingSnapshotLookup = originalLookup })

	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)

	assert.Equal(t, "full_chain", recon.Mode)
	assert.Equal(t, BillingReconMatched, recon.Status,
		"延迟落库的结算快照必须被重试查到并判定 MATCH，而非假阴性")
	assert.True(t, recon.Match)
	assert.Equal(t, 350, recon.UterActualQuota)
	assert.GreaterOrEqual(t, writes, 3, "必须真的重试过查询")
}

// 凭证一旦存在，pending 就是明确的未结算事实：必须立即判 unverified 并停止，
// 不能为了等待它翻转而重试，否则会把真实的未扣费伪装成成功。
func TestReconcileBillingPendingSnapshotDoesNotRetry(t *testing.T) {
	setupMonitorBillingDB(t)
	fastSnapshotRetry(t)
	const requestID = "probe-req-pending-no-retry"
	pending := settledRetrySnapshot(requestID)
	pending.SettleStatus = model.BillingSnapshotStatusPending
	pending.SettledQuota = 0
	require.NoError(t, model.SaveBillingPriceSnapshot(pending))
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	rounds := 0
	originalLookup := billingSnapshotLookup
	billingSnapshotLookup = func(reqID, modelName string) (*model.BillingPriceSnapshot, error) {
		rounds++
		return originalLookup(reqID, modelName)
	}
	t.Cleanup(func() { billingSnapshotLookup = originalLookup })

	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)

	assert.Equal(t, BillingReconUnverified, recon.Status)
	assert.False(t, recon.Match)
	assert.Contains(t, recon.Notes, "not settled")
	assert.Equal(t, 1, rounds, "pending 是终态判定，不得重试")
}

// 快照永远不落库时必须有界失败，不能无限等待；且最终 notes 明确说明原因。
func TestReconcileBillingMissingSnapshotFailsBounded(t *testing.T) {
	setupMonitorBillingDB(t)
	fastSnapshotRetry(t)
	const requestID = "probe-req-never-snapshot"
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	calls := 0
	originalLookup := billingSnapshotLookup
	billingSnapshotLookup = func(reqID, modelName string) (*model.BillingPriceSnapshot, error) {
		calls++
		return originalLookup(reqID, modelName)
	}
	t.Cleanup(func() { billingSnapshotLookup = originalLookup })

	start := time.Now()
	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)
	elapsed := time.Since(start)

	assert.Equal(t, BillingReconUnverified, recon.Status)
	assert.False(t, recon.Match)
	assert.Contains(t, recon.Notes, "no billing snapshot")
	assert.Greater(t, calls, 1, "必须重试过而不是只查一次就放弃")
	assert.LessOrEqual(t, calls, 12, "重试必须有上限")
	assert.Less(t, elapsed, 2*time.Second, "快退避下总耗时应很短，真实退避也要有界")
}

// 已取消的 context 必须立刻停止重试，不继续打数据库。
func TestReconcileBillingSnapshotRetryRespectsCanceledContext(t *testing.T) {
	setupMonitorBillingDB(t)
	fastSnapshotRetry(t)
	const requestID = "probe-req-canceled"
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	calls := 0
	originalLookup := billingSnapshotLookup
	billingSnapshotLookup = func(reqID, modelName string) (*model.BillingPriceSnapshot, error) {
		calls++
		return originalLookup(reqID, modelName)
	}
	t.Cleanup(func() { billingSnapshotLookup = originalLookup })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	recon := reconcileBilling(ctx, UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)
	assert.Equal(t, BillingReconUnverified, recon.Status)
	assert.LessOrEqual(t, calls, 1, "context 已取消时不得重试")
}
