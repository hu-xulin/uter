package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// 审计报告 P0-4：时间邻近只能作为候选，禁止把 invoice line 精确绑定到
// 60 秒内另一笔并发请求。
func TestAuditP0AmbiguousRequestCandidatesAreNotAutoLinked(t *testing.T) {
	setupBatchPricingDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Log{}))
	require.NoError(t, model.DB.Where("1 = 1").Delete(&model.Log{}).Error)
	t.Cleanup(func() { _ = model.DB.Where("1 = 1").Delete(&model.Log{}).Error })

	base := "https://api.example.com"
	channel := &model.Channel{Id: 991, Type: 60, BaseURL: &base}
	for _, req := range []string{"req-a", "req-b"} {
		require.NoError(t, model.DB.Create(&model.Log{
			Type: model.LogTypeConsume, ChannelId: 991, ModelName: "m",
			CreatedAt: 1000, RequestId: req, PromptTokens: 100, CompletionTokens: 50,
		}).Error)
	}

	report, err := ReconcileUpstreamBillingSamples(channel, []UpstreamBillingSample{{
		ModelName: "m", OccurredAt: 1005, InputTokens: 100, OutputTokens: 50, UpstreamCostUSD: 3,
	}})
	require.NoError(t, err)
	require.Len(t, report.Results, 1)
	require.Equal(t, UpstreamSampleAmbiguous, report.Results[0].Status,
		"多个候选必须返回 AMBIGUOUS_REQUEST，不得取最近一条")
	require.Empty(t, report.Results[0].RequestId)
}

// 审计报告 P0-4：唯一候选也必须 usage 各维度一致才能关联。
func TestAuditP0CandidateUsageMismatchIsUnverified(t *testing.T) {
	setupBatchPricingDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Log{}))
	require.NoError(t, model.DB.Where("1 = 1").Delete(&model.Log{}).Error)
	t.Cleanup(func() { _ = model.DB.Where("1 = 1").Delete(&model.Log{}).Error })

	base := "https://api.example.com"
	channel := &model.Channel{Id: 992, Type: 60, BaseURL: &base}
	require.NoError(t, model.DB.Create(&model.Log{
		Type: model.LogTypeConsume, ChannelId: 992, ModelName: "m",
		CreatedAt: 1000, RequestId: "req-one", PromptTokens: 100, CompletionTokens: 50,
	}).Error)

	report, err := ReconcileUpstreamBillingSamples(channel, []UpstreamBillingSample{{
		ModelName: "m", OccurredAt: 1005, InputTokens: 999, OutputTokens: 50, UpstreamCostUSD: 3,
	}})
	require.NoError(t, err)
	require.Len(t, report.Results, 1)
	require.Equal(t, UpstreamSampleUnverified, report.Results[0].Status,
		"候选 usage 与账单不一致时不得自动关联")
	require.Empty(t, report.Results[0].RequestId)
}
