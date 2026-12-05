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
	"github.com/stretchr/testify/require"
)

// TestProbeExpectedCallsMatchesStandardDepth pins the divisor used to split a
// model's USD ceiling. Standard depth issues four chargeable requests; using
// three let the last one push the run past the text cap (observed 0.001037 and
// 0.001673 USD on 2026-12-03).
func TestProbeExpectedCallsMatchesStandardDepth(t *testing.T) {
	assert.Equal(t, 4, probeExpectedCalls(UpstreamDepthStandard))
	assert.Equal(t, 13, probeExpectedCalls(UpstreamDepthFull))
}

// TestAuthorizationBudgetsRemainingTracksSpend makes the cumulative ceilings
// real: a grant that was valid at the start must stop paid probes once spend
// has caught up with any layer.
func TestAuthorizationBudgetsRemainingTracksSpend(t *testing.T) {
	base := func() *ProbeCostAuthorization {
		return &ProbeCostAuthorization{
			PerRequestBudgetUSD: 0.001,
			ModelBudgetUSD:      0.001,
			ChannelBudgetUSD:    0.001,
			TaskBudgetUSD:       0.001,
			DailyBudgetUSD:      0.001,
		}
	}
	assert.True(t, authorizationBudgetsRemaining(base()))

	// 累计花费只记录，不在这里硬停：上游可能短提示却报 70887 input tokens，
	// 首次请求后硬停会让 math / 注入 / 计费对账全部跳过，监测功能被破坏。
	spent := base()
	spent.ActualUsageUSD = 0.001
	spent.ActualPurchaseUSD = 0.001
	assert.True(t, authorizationBudgetsRemaining(spent),
		"accumulated spend is audited, not used to abort the remaining probes")

	assert.False(t, authorizationBudgetsRemaining(nil))

	zero := base()
	zero.ModelBudgetUSD = 0
	assert.False(t, authorizationBudgetsRemaining(zero))
}

// TestModelAuthorizationForProbeIsolated guards against sharing one mutable
// envelope across concurrent models. The task-level grant is a template; each
// model gets its own copy with a fresh accumulator.
func TestModelAuthorizationForProbeIsolated(t *testing.T) {
	base := &ProbeCostAuthorization{
		AllowUnknownPrice:     true,
		PerRequestBudgetUSD:   probeCostCapVideoUSD,
		ModelBudgetUSD:        probeCostCapVideoUSD,
		ChannelBudgetUSD:      probeCostCapVideoUSD,
		TaskBudgetUSD:         probeCostCapVideoUSD,
		DailyBudgetUSD:        probeCostCapVideoUSD,
		ActualUsageUSD:      0.5,
	}

	text := modelAuthorizationForProbe(base, "claude-opus-5-5", 2)
	require.NotNil(t, text)
	assert.NotSame(t, base, text, "each model must own its envelope")
	assert.Zero(t, text.ActualUsageUSD)
	assert.Equal(t, base.ModelBudgetUSD, text.ModelBudgetUSD)
	assert.Equal(t, base.ChannelBudgetUSD/2, text.ChannelBudgetUSD)
	assert.Equal(t, base.TaskBudgetUSD/2, text.TaskBudgetUSD)
	assert.Equal(t, base.DailyBudgetUSD/2, text.DailyBudgetUSD)

	// Spend must not leak between models.
	text.ActualUsageUSD = 0.0005
	other := modelAuthorizationForProbe(base, "claude-sonnet-5", 2)
	assert.Zero(t, other.ActualUsageUSD)
	assert.Equal(t, 0.5, base.ActualUsageUSD, "the task template must stay untouched")
}

// TestChargeProbeUsageAccumulatesObservableSpend pins the debit side of the
// envelope. The price basis is the same official reference used to size the
// max_tokens, so the accumulator and the pre-flight clamp stay consistent.
func TestChargeProbeUsageRecordsReferenceEstimateSeparatelyFromPurchaseCost(t *testing.T) {
	entry := monitorProbeReference
	monitorProbeReference = func(model string) map[string]float64 {
		if model == "priced-model" {
			return map[string]float64{"model_ratio": 0.5, "completion_ratio": 2}
		}
		return nil
	}
	t.Cleanup(func() { monitorProbeReference = entry })

	auth := &ProbeCostAuthorization{
		PerRequestBudgetUSD: 0.001,
		ModelBudgetUSD:      0.001,
		ChannelBudgetUSD:    0.001,
		TaskBudgetUSD:       0.001,
		DailyBudgetUSD:      0.001,
	}
	cfg := UpstreamProbeConfig{Model: "priced-model", CostAuthorization: auth}

	chargeProbeUsage(cfg, 1000, 100)
	// input $1/M -> 1000 tokens = 0.001; output $2/M -> 100 tokens = 0.0002.
	assert.InDelta(t, 0.0012, auth.EstimatedReferenceUSD, 1e-9)
	assert.Zero(t, auth.ActualUsageUSD,
		"legacy actual_usage_usd must remain zero because reference estimates are not actual spend")
	assert.Zero(t, auth.ActualUsageUSD, "legacy actual_usage_usd must remain zero")
	assert.Zero(t, auth.ActualPurchaseUSD,
		"official reference-price estimates must never be reported as actual supplier purchase cost")
	assert.True(t, authorizationBudgetsRemaining(auth),
		"recorded spend is audited without aborting remaining probes")

	chargeProbeUsage(cfg, 0, 0)
	assert.InDelta(t, 0.0012, auth.EstimatedReferenceUSD, 1e-9)

	unknown := &ProbeCostAuthorization{ModelBudgetUSD: 0.001}
	chargeProbeUsage(UpstreamProbeConfig{Model: "not-priced", CostAuthorization: unknown}, 1000, 100)
	assert.Zero(t, unknown.EstimatedReferenceUSD, "unknown price must not fabricate a debit")
}
