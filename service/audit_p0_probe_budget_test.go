package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// P0-B：生产监测任务始终带授权信封。未知价探针只有在授权明确允许
// AllowUnknownPrice 且预算未耗尽时才放行；治理模式下不允许即 fail-closed。
func TestAuditP0UnknownPricePaidProbeNeedsAuthorization(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{})

	// 治理模式但有授权信封、未允许未知价：文本/图片/视频探针全部 fail-closed。
	noUnknown := &ProbeCostAuthorization{
		AllowUnknownPrice: false, PerRequestBudgetUSD: 1, ModelBudgetUSD: 1,
		ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1,
	}
	for _, model := range []string{"never-seen-text", "mystery-image", "wan2.7-unknown"} {
		budget, ok := probePromptBudget(UpstreamProbeConfig{
			Model: model, Depth: UpstreamDepthStandard, CostAuthorization: noUnknown,
		}, "hi", 256)
		require.False(t, ok, "治理模式下未允许未知价不得发起付费探针: %s", model)
		require.Zero(t, budget)
	}

	// 显式允许未知价：只允许在授权的硬预算内执行。
	cfg := UpstreamProbeConfig{
		Model: "never-seen-text", Depth: UpstreamDepthStandard,
		CostAuthorization: &ProbeCostAuthorization{
			AllowUnknownPrice:   true,
			PerRequestBudgetUSD: 0.01,
			ModelBudgetUSD:      0.1,
			ChannelBudgetUSD:    1,
			TaskBudgetUSD:       1,
			DailyBudgetUSD:      10,
		},
	}
	budget, ok := probePromptBudget(cfg, "hi", 256)
	require.True(t, ok, "显式授权的未知价探针可在硬预算内执行")
	require.LessOrEqual(t, budget, probeUnknownPriceOutputBudget)
}

// P0-B：按次计费（图片/视频/音频）不能用 max_tokens 控成本，必须按每次
// 调用的授权预算独立计算，超出即拒绝。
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
	require.False(t, ok, "每次调用费用超过授权预算必须拒绝")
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
