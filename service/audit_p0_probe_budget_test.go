package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// P0-B：方案 B 不再以官方标价未知为由拦住轻量探测；生产监测任务仍必须
// 带累计预算信封，预算耗尽后才停止下一次付费调用。
func TestAuditP0UnknownPricePaidProbeNeedsAuthorization(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{})

	active := &ProbeCostAuthorization{
		PerRequestBudgetUSD: 1, ModelBudgetUSD: 1,
		ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1,
	}
	for _, model := range []string{"never-seen-text", "mystery-image", "wan2.7-unknown"} {
		budget, ok := probePromptBudget(UpstreamProbeConfig{
			Model: model, Depth: UpstreamDepthStandard, CostAuthorization: active,
		}, "hi", 256)
		require.True(t, ok, "未知价但累计预算有效时允许轻量探测: %s", model)
		require.Equal(t, 256, budget, "输出预算由探针类型决定，不再因未知价压缩到 4 token")
	}

	exhausted := &ProbeCostAuthorization{
		PerRequestBudgetUSD: 1, ModelBudgetUSD: 1,
		ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1,
		EstimatedReferenceUSD: 1,
	}
	_, ok := probePromptBudget(UpstreamProbeConfig{
		Model: "never-seen-text", Depth: UpstreamDepthStandard, CostAuthorization: exhausted,
	}, "hi", 256)
	require.False(t, ok, "累计预算耗尽后必须停止下一次付费探针")
}

// P0-B：方案 B 不在请求前用标价估算拦截高价任务模型；真实结算只审计，
// 累计预算耗尽才停止后续调用。
func TestAuditP0PerCallBudgetEnforced(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"pricey-image": {"model_price": 0.5, "model_ratio": 1, "completion_ratio": 1},
	})

	cfg := UpstreamProbeConfig{
		Model: "pricey-image", Depth: UpstreamDepthStandard,
		CostAuthorization: &ProbeCostAuthorization{
			PerRequestBudgetUSD: 0.01, ModelBudgetUSD: 1, ChannelBudgetUSD: 1,
			TaskBudgetUSD: 1, DailyBudgetUSD: 10,
		},
	}
	_, ok := probePromptBudget(cfg, "a red dot", 16)
	require.True(t, ok, "标价估算不得在请求前拦截正常任务模型")

	cfg.CostAuthorization.ActualUsageUSD = 1
	_, ok = probePromptBudget(cfg, "a red dot", 16)
	require.False(t, ok, "累计预算耗尽后必须停止")
}

// P0-B：每日/渠道/任务预算耗尽后，后续付费探针必须停止。
func TestAuditP0ExhaustedBudgetsBlockProbes(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"samples": {"model_ratio": 1, "completion_ratio": 1},
	})
	// 完整预算时探针应放行，确认阻断确实来自被置零的那一层。
	full := ProbeCostAuthorization{PerRequestBudgetUSD: 1, ModelBudgetUSD: 1, ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1}
	_, ok := probePromptBudget(UpstreamProbeConfig{Model: "samples", Depth: UpstreamDepthStandard, CostAuthorization: &full}, "hi", 16)
	require.True(t, ok, "预算充足时探针应放行")

	exhaust := func(mutate func(*ProbeCostAuthorization)) ProbeCostAuthorization {
		a := full
		mutate(&a)
		return a
	}
	exhausted := []ProbeCostAuthorization{
		exhaust(func(a *ProbeCostAuthorization) { a.PerRequestBudgetUSD = 0 }),
		exhaust(func(a *ProbeCostAuthorization) { a.ModelBudgetUSD = 0 }),
		exhaust(func(a *ProbeCostAuthorization) { a.ChannelBudgetUSD = 0 }),
		exhaust(func(a *ProbeCostAuthorization) { a.TaskBudgetUSD = 0 }),
		exhaust(func(a *ProbeCostAuthorization) { a.DailyBudgetUSD = 0 }),
	}
	for _, auth := range exhausted {
		cfg := UpstreamProbeConfig{Model: "samples", Depth: UpstreamDepthStandard, CostAuthorization: &auth}
		_, ok := probePromptBudget(cfg, "hi", 16)
		require.False(t, ok, "单层预算耗尽必须阻断付费探针: %+v", auth)
	}
}
