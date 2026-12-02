package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// 审计报告官方价 P1：解析出非空结果不等于来源完整有效。模型数骤降、
// 关键维度大量丢失的候选不得直接激活，只能留作 candidate 供审查。
func TestAuditP1OfficialCoverageDropIsNotPublished(t *testing.T) {
	previous := map[string]map[string]float64{
		"m1": {"model_ratio": 1}, "m2": {"model_ratio": 2},
		"m3": {"model_ratio": 3}, "m4": {"model_ratio": 4},
	}
	candidate := map[string]map[string]float64{
		"m1": {"model_ratio": 1},
	}
	verdict := checkOfficialCoverage(previous, candidate)
	require.False(t, verdict.Publishable, "解析模型数从 4 骤降到 1 不得发布")
	require.Contains(t, verdict.Reason, "COVERAGE_DROP")
}

func TestAuditP1OfficialCoverageStableAndDimensionComplete(t *testing.T) {
	previous := map[string]map[string]float64{
		"m1": {"model_ratio": 1, "completion_ratio": 2},
		"m2": {"model_ratio": 2, "completion_ratio": 3},
	}
	candidate := map[string]map[string]float64{
		"m1": {"model_ratio": 1, "completion_ratio": 2},
		"m2": {"model_ratio": 2},
	}
	verdict := checkOfficialCoverage(previous, candidate)
	require.False(t, verdict.Publishable, "关键维度大量丢失不得发布")
	require.Contains(t, verdict.Reason, "DIMENSION_INCOMPLETE")

	candidate["m2"]["completion_ratio"] = 3
	verdict = checkOfficialCoverage(previous, candidate)
	require.True(t, verdict.Publishable)
}
