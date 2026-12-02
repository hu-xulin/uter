package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

// 审计报告 P2：full-chain 的响应 usage 必须与同请求冻结快照逐维一致。
// 当前代码只检查响应 usage > 0， theoretical 用快照算，因此响应与快照不同
// 时仍可判 MATCH —— 这正是要堵住的洞。
func TestAuditP1ResponseUsageMustMatchFrozenSnapshot(t *testing.T) {
	setupMonitorBillingDB(t)
	const requestID = "probe-req-usage-drift"
	const expr = `tier("base", p * 2 + c * 10)`
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId: requestID, ModelName: "test-model",
		BillingMode: "tiered_expr", BillingExpression: expr,
		BillingExpressionHash: billingexpr.ExprHashString(expr),
		GroupRatio:            1, QuotaPerUnit: common.QuotaPerUnit,
		// 冻结快照：100 prompt / 50 completion → 理论额度 350
		UsageBreakdown: `{"prompt_tokens":100,"completion_tokens":50}`,
		SettledQuota:   350, SettleStatus: model.BillingSnapshotStatusSettled,
	}))
	// 但 Uter 响应报的是 1000 / 5，与凭证不一致。
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":1000,"completion_tokens":5}}`)

	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)

	require.False(t, recon.Match, "响应 usage 与快照 usage 不一致时不得 MATCH")
	require.NotEqual(t, BillingReconMatched, recon.Status)
	require.Contains(t, recon.Notes, "USAGE_MISMATCH")
}
