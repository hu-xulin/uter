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
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAutoVerifyReturnsStructuredResult locks the Phase-6 contract: the
// verifier must hand callers a structured outcome and a real error instead of
// swallowing reconciliation/persistence failures as log-only side effects.
// Previously this function returned void, so a failed verify could never be
// propagated into the sync task status.
func TestAutoVerifyReturnsStructuredResult(t *testing.T) {
	// Invalid channel id: the operation is a no-op but must still report a
	// terminal status and a reason, not silently return.
	res, err := AutoVerifyChannelPricingWithContext(context.Background(), 0)
	require.NoError(t, err, "invalid channel is a rejected no-op, not a system error")
	assert.Equal(t, 0, res.ChannelID)
	assert.Equal(t, ChannelPricingVerifyStatusSkipped, res.OverallStatus)
	assert.Contains(t, res.Errors, "channel_id is required")
}

// TestAutoVerifyThinWrapperStillReturnsResult proves the void callers can be
// migrated to the result-bearing form without a signature fork.
func TestAutoVerifyThinWrapperStillReturnsResult(t *testing.T) {
	res := AutoVerifyChannelPricing(0)
	assert.Equal(t, ChannelPricingVerifyStatusSkipped, res.OverallStatus)
}

// TestVerificationResultDerivesOverallStatus proves the status derivation is
// deterministic and distinguishes partial success from hard failure and from
// a blocked/never-verified state. This is the spine of Phase-6.2 status
// propagation: sync success must not be reported when verification only
// partially passed.
func TestVerificationResultDerivesOverallStatus(t *testing.T) {
	cases := []struct {
		name string
		res  ChannelPricingVerificationResult
		want string
	}{
		{
			name: "reconcile error is a hard failure",
			res: ChannelPricingVerificationResult{
				ContractStatus: ChannelPricingVerifyContractError,
				Errors:         []string{"reconcile failed"},
			},
			want: ChannelPricingVerifyStatusFailed,
		},
		{
			name: "rule failure degrades to partial",
			res: ChannelPricingVerificationResult{
				ContractStatus: UpstreamReconcilePartial,
			},
			want: ChannelPricingVerifyStatusPartial,
		},
		{
			name: "catalog failure degrades to partial",
			res: ChannelPricingVerificationResult{
				ContractStatus: UpstreamReconcileRulesPassed,
				CatalogStatus:  ChannelPricingVerifyCatalogFailed,
			},
			want: ChannelPricingVerifyStatusPartial,
		},
		{
			name: "report not persisted cannot be fully verified",
			res: ChannelPricingVerificationResult{
				ContractStatus:  UpstreamReconcileRulesPassed,
				CatalogStatus:   ChannelPricingVerifyCatalogSkipped,
				ReportPersisted: false,
			},
			want: ChannelPricingVerifyStatusPartial,
		},
		{
			name: "all passed with persisted report",
			res: ChannelPricingVerificationResult{
				ContractStatus:  UpstreamReconcileRulesPassed,
				CatalogStatus:   ChannelPricingVerifyCatalogPassed,
				ReportPersisted: true,
			},
			want: ChannelPricingVerifyStatusSuccess,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.res.DeriveOverallStatus()
			assert.Equal(t, tc.want, got)
		})
	}
}
