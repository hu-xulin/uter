package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// P0-D：官方价只有 input 没有 output 时，不得把 output 伪造为与 input
// 相同（completion_ratio=1）。维度不完整必须视为价格未知，fail-closed。
func TestAuditP0MissingOutputDimensionIsNotFabricated(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"input-only": {"model_ratio": 1.0}, // 缺 completion_ratio
		"complete":   {"model_ratio": 1.0, "completion_ratio": 2.0},
	})

	_, known, incomplete := monitorProbePriceForModel("input-only")
	require.False(t, known, "缺少 output 维度的官方价不得被当作完整价格使用")
	require.True(t, incomplete, "有价格条目但维度残缺必须显式区分于完全无价")

	price, known, incomplete := monitorProbePriceForModel("complete")
	require.True(t, known)
	require.False(t, incomplete)
	require.InDelta(t, 2.0, price.outputUSDPerToken/price.inputUSDPerToken, 1e-9,
		"output 价必须来自同一来源的 completion_ratio")
}

// P0-D：即使有授权，缺失 output 维度的模型也不得用于付费探针预算。
func TestAuditP0IncompleteOfficialPriceBlocksPaidProbe(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"input-only": {"model_ratio": 1.0},
	})
	auth := &ProbeCostAuthorization{
		AllowUnknownPrice: true, PerRequestBudgetUSD: 1, ModelBudgetUSD: 1,
		ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1,
	}
	_, ok := probePromptBudget(UpstreamProbeConfig{
		Model: "input-only", Depth: UpstreamDepthStandard, CostAuthorization: auth,
	}, "hi", 128)
	require.False(t, ok, "维度不完整的官方价不得作为付费探针预算依据")
}
