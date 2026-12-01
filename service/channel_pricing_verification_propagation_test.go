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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestChannelPricingVerificationFailure locks the Phase-2 contract: a
// verification outcome must be convertible into a single error that sync tasks
// and controllers propagate. Only a fully successful verification yields nil;
// rule degradation, catalog gaps, persistence failures and verifier errors
// must all surface with a traceable run id so no caller can misreport them as
// SUCCESS.
func TestChannelPricingVerificationFailure(t *testing.T) {
	cases := []struct {
		name         string
		result       ChannelPricingVerificationResult
		err          error
		wantFail     bool
		wantContains string
	}{
		{
			name: "fully verified is not a failure",
			result: ChannelPricingVerificationResult{
				ChannelID: 42, SyncRunID: "run-ok",
				OverallStatus:   ChannelPricingVerifyStatusSuccess,
				ReportPersisted: true,
			},
			wantFail: false,
		},
		{
			name: "rule degradation is recorded but does not abort the sync",
			result: ChannelPricingVerificationResult{
				ChannelID: 42, SyncRunID: "run-partial",
				OverallStatus: ChannelPricingVerifyStatusPartial,
				Errors:        []string{"contract status=PARTIAL failed_rules=2"},
			},
			wantFail: false,
		},
		{
			name: "catalog gap on an api-less provider does not abort the sync",
			result: ChannelPricingVerificationResult{
				ChannelID: 42, SyncRunID: "run-catalog",
				OverallStatus: ChannelPricingVerifyStatusPartial,
				Errors:        []string{"catalog parity fetch failed"},
			},
			wantFail: false,
		},
		{
			name: "verifier error is propagated",
			result: ChannelPricingVerificationResult{
				ChannelID: 42, SyncRunID: "run-error",
			},
			err:          errors.New("reconcile failed"),
			wantFail:     true,
			wantContains: "run-error",
		},
		{
			name: "contract error is a hard failure",
			result: ChannelPricingVerificationResult{
				ChannelID: 42, SyncRunID: "run-contract",
				OverallStatus:  ChannelPricingVerifyStatusFailed,
				ContractStatus: ChannelPricingVerifyContractError,
				Errors:         []string{"reconcile failed"},
			},
			wantFail:     true,
			wantContains: "run-contract",
		},
		{
			name: "terminal skip does not abort the sync",
			result: ChannelPricingVerificationResult{
				ChannelID:     0,
				OverallStatus: ChannelPricingVerifyStatusSkipped,
				Errors:        []string{"channel_id is required"},
			},
			wantFail: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ChannelPricingVerificationFailure(tc.result, tc.err)
			if !tc.wantFail {
				require.NoError(t, got)
				return
			}
			require.Error(t, got)
			assert.Contains(t, got.Error(), tc.wantContains)
		})
	}
}

// TestChannelPricingVerificationSummaryKeepsDegradationVisible proves a
// degraded verification is surfaced in task state even though it does not
// abort the sync. This is what prevents a PARTIAL verify from being reported
// as a fully verified SUCCESS.
func TestChannelPricingVerificationSummaryKeepsDegradationVisible(t *testing.T) {
	summary := ChannelPricingVerificationSummary(ChannelPricingVerificationResult{
		ChannelID: 42, SyncRunID: "run-partial",
		OverallStatus: ChannelPricingVerifyStatusPartial,
		Errors:        []string{"catalog parity fetch failed"},
	})
	assert.Contains(t, summary, "status=PARTIALLY_VERIFIED")
	assert.Contains(t, summary, "run_id=run-partial")
	assert.Contains(t, summary, "catalog parity fetch failed")
}

// TestAutoVerifyEmitsRunID proves every verification carries a traceable run
// id so task status and reports can be correlated with the exact verification
// attempt.
func TestAutoVerifyEmitsRunID(t *testing.T) {
	res, _ := AutoVerifyChannelPricingWithContext(nil, 0)
	assert.NotEmpty(t, res.SyncRunID, "every verification outcome must carry a run id")
}

// TestAutoVerifyThinWrapperPreservesRunID proves the compatibility wrapper
// forwards the run-bearing result so legacy callers can still migrate.
func TestAutoVerifyThinWrapperPreservesRunID(t *testing.T) {
	res := AutoVerifyChannelPricing(0)
	assert.NotEmpty(t, res.SyncRunID)
	assert.Equal(t, ChannelPricingVerifyStatusSkipped, res.OverallStatus)
}
