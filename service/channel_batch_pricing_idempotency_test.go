/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT WARRANTY OF ANY KIND, either expressed or implied, including
but not limited to the warranties of merchantability, fitness for a
particular purpose and noninfringement. In no event shall the authors or
copyright holders be liable for any claim, damages or other liability,
whether in an action of contract, tort or otherwise, arising from, out of
or in connection with the software or the use or other dealings in the
software.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// TestBatchPricingRepeatApplyDoesNotCompound confirms the idempotency contract
// required by the upgrade plan: applying the same official-basis rule twice
// must rebase on the same authoritative official price, never compound the
// sale price produced by the first run. Without this, repeated scheduled syncs
// would silently inflate prices every cycle.
func TestBatchPricingRepeatApplyDoesNotCompound(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchOfficialRecord(1, "gpt-repeat"),
	})
	require.NoError(t, err)

	opts := BatchPricingOptions{
		Basis:  BatchPricingBasisOfficial,
		Mode:   BatchPricingModeMultiply,
		Value:  1.2,
		DryRun: false,
	}
	first, err := ApplyChannelBatchPricingWithOptions(1, opts)
	require.NoError(t, err)
	require.Equal(t, 1, first.Updated)

	firstPricing, ok := model.ResolveChannelBillingPricing(1, "gpt-repeat")
	require.True(t, ok)

	_, err = ApplyChannelBatchPricingWithOptions(1, opts)
	require.NoError(t, err)
	secondPricing, ok := model.ResolveChannelBillingPricing(1, "gpt-repeat")
	require.True(t, ok)

	assert.InDelta(t, firstPricing.ModelRatio, secondPricing.ModelRatio, 1e-9,
		"a second apply must not compound the markup")
	if firstPricing.CompletionRatio != nil && secondPricing.CompletionRatio != nil {
		assert.InDelta(t, *firstPricing.CompletionRatio, *secondPricing.CompletionRatio, 1e-9)
	}
	// The price must equal the official base times the factor ($3 * 1.2),
	// never the compounded ($3 * 1.2 * 1.2). ModelRatio divides input USD by 2.
	assert.InDelta(t, 1.8, secondPricing.ModelRatio, 1e-9,
		"price must be official base x factor, not a compounded markup")
}

// TestBatchPricingDryRunAndApplyShareCalculation confirms preview and apply
// consume the same calculation: a DryRun and a following Apply of identical
// options must produce the same per-model price items.
func TestBatchPricingDryRunAndApplyShareCalculation(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchOfficialRecord(2, "gpt-shared"),
	})
	require.NoError(t, err)

	previewOpts := BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5, DryRun: true,
	}
	preview, err := ApplyChannelBatchPricingWithOptions(2, previewOpts)
	require.NoError(t, err)
	require.Len(t, preview.Items, 1)

	applyOpts := previewOpts
	applyOpts.DryRun = false
	applied, err := ApplyChannelBatchPricingWithOptions(2, applyOpts)
	require.NoError(t, err)
	require.Len(t, applied.Items, len(preview.Items))

	assert.InDelta(t, *preview.Items[0].InputUSD, *applied.Items[0].InputUSD, 1e-9,
		"preview and apply must compute the same input price")
	assert.InDelta(t, *preview.Items[0].OutputUSD, *applied.Items[0].OutputUSD, 1e-9,
		"preview and apply must compute the same output price")
}
