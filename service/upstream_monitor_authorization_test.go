/*
Copyright (C) 2023-2026 Uter.ai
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
		// Simulate a shared task template that already carries an accumulated
		// reference estimate; per-model copies must not reset the template.
		EstimatedReferenceUSD: 0.006,
	}

	got := modelAuthorizationForProbe(base, "model-a", 1)
	require.NotNil(t, got)
	assert.InDelta(t, 0.02, got.ModelBudgetUSD, 1e-12)
	assert.True(t, authorizationBudgetsRemaining(got))
	assert.Zero(t, got.EstimatedReferenceUSD)
	assert.Zero(t, got.ActualPurchaseUSD)

	multi := modelAuthorizationForProbe(base, "model-b", 2)
	require.NotNil(t, multi)
	assert.InDelta(t, 0.02, multi.ModelBudgetUSD, 1e-12)
	assert.InDelta(t, 0.015, multi.ChannelBudgetUSD, 1e-12)
	assert.InDelta(t, 0.02, multi.TaskBudgetUSD, 1e-12)
	assert.InDelta(t, 0.025, multi.DailyBudgetUSD, 1e-12)
	assert.InDelta(t, 0.03, base.ChannelBudgetUSD, 1e-12)
	assert.InDelta(t, 0.006, base.EstimatedReferenceUSD, 1e-12,
		"per-model accumulators must not reset the shared task template")
}
