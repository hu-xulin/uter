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

func TestModelAuthorizationForProbeMaterializesConfiguredPerModelBudget(t *testing.T) {
	base := &ProbeCostAuthorization{
		AllowUnknownPrice:   true,
		PerRequestBudgetUSD: 0.01,
		PerModelBudgetUSD:   0.02,
		ChannelBudgetUSD:    0.03,
		TaskBudgetUSD:       0.04,
		DailyBudgetUSD:      0.05,
	}

	got := modelAuthorizationForProbe(base, "model-a", 1)
	require.NotNil(t, got)
	assert.InDelta(t, 0.02, got.ModelBudgetUSD, 1e-12,
		"the configured per-model budget must reach the field used by the paid-probe gate")
	assert.True(t, authorizationBudgetsRemaining(got),
		"a complete configured budget envelope must not be rejected as exhausted")
	assert.InDelta(t, 0.03, got.ChannelBudgetUSD, 1e-12)
	assert.InDelta(t, 0.04, got.TaskBudgetUSD, 1e-12)
	assert.InDelta(t, 0.05, got.DailyBudgetUSD, 1e-12)

	multi := modelAuthorizationForProbe(base, "model-b", 2)
	require.NotNil(t, multi)
	assert.InDelta(t, 0.02, multi.ModelBudgetUSD, 1e-12,
		"per-model ceiling is not divided by the number of selected models")
	assert.InDelta(t, 0.015, multi.ChannelBudgetUSD, 1e-12)
	assert.InDelta(t, 0.02, multi.TaskBudgetUSD, 1e-12)
	assert.InDelta(t, 0.025, multi.DailyBudgetUSD, 1e-12)
	assert.InDelta(t, 0.03, base.ChannelBudgetUSD, 1e-12,
		"allocating one model must not mutate the task-level template")
}
