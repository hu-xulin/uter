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
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	relaydto "github.com/uter-ai/uter/relaykit/dto"
)

func TestUsageQualityFromFrozenSnapshotMatrix(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want relaydto.UsageQuality
	}{
		{
			name: "nil breakdown",
			raw:  "",
			want: relaydto.UsageQualityMissing,
		},
		{
			name: "invalid json",
			raw:  "not-json",
			want: relaydto.UsageQualityMissing,
		},
		{
			name: "standard verified",
			raw:  `{"prompt_tokens":100,"completion_tokens":50}`,
			want: relaydto.UsageQualityVerified,
		},
		{
			name: "cache and reasoning verified",
			raw:  `{"prompt_tokens":100,"completion_tokens":50,"cache_read_tokens":30,"cache_creation_tokens":10,"reasoning_tokens":20}`,
			want: relaydto.UsageQualityVerified,
		},
		{
			name: "estimated flagged",
			raw:  `{"prompt_tokens":100,"completion_tokens":0,"estimated":true}`,
			want: relaydto.UsageQualityEstimated,
		},
		{
			name: "negative prompt invalid",
			raw:  `{"prompt_tokens":-1,"completion_tokens":50}`,
			want: relaydto.UsageQualityInvalid,
		},
		{
			name: "negative cache invalid",
			raw:  `{"prompt_tokens":100,"cache_read_tokens":-5}`,
			want: relaydto.UsageQualityInvalid,
		},
		{
			name: "no token dimensions partial",
			raw:  `{"finish_reason":"stop"}`,
			want: relaydto.UsageQualityPartial,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := usageQualityFromFrozenSnapshot(&model.BillingPriceSnapshot{UsageBreakdown: tc.raw})
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestReconcileBillingExposesUsageQuality(t *testing.T) {
	setupMonitorBillingDB(t)
	const requestID = "probe-req-usage-quality"
	const expr = `tier("base", p * 2 + c * 10)`
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId:             requestID,
		ModelName:             "test-model",
		BillingMode:           "tiered_expr",
		BillingExpression:     expr,
		BillingExpressionHash: billingexpr.ExprHashString(expr),
		GroupRatio:            1,
		QuotaPerUnit:          common.QuotaPerUnit,
		UsageBreakdown:        `{"prompt_tokens":100,"completion_tokens":50}`,
		SettledQuota:          350,
		SettleStatus:          model.BillingSnapshotStatusSettled,
		PricingVersion:        "sale-v9",
	}))
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)
	assert.Equal(t, string(relaydto.UsageQualityVerified), recon.UsageQuality)
	assert.Equal(t, BillingReconMatched, recon.Status)
}

// A matching total quota must not promote estimated/partial/missing/invalid
// usage into a full billing PASS.
func TestBillingMatchBlockedByNonVerifiedUsageQuality(t *testing.T) {
	cases := []struct {
		name    string
		quality relaydto.UsageQuality
		blocked bool
	}{
		{name: "verified", quality: relaydto.UsageQualityVerified, blocked: false},
		{name: "partial", quality: relaydto.UsageQualityPartial, blocked: true},
		{name: "estimated", quality: relaydto.UsageQualityEstimated, blocked: true},
		{name: "missing", quality: relaydto.UsageQualityMissing, blocked: true},
		{name: "invalid", quality: relaydto.UsageQualityInvalid, blocked: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recon := BillingReconciliation{
				Status: BillingReconMatched, Match: true,
				Derivation:   BillingDerivationIndependent,
				UsageQuality: string(tc.quality),
			}
			blocked := blockBillingMatchOnUsageQuality(&recon)
			assert.Equal(t, tc.blocked, blocked)
			if tc.blocked {
				assert.Equal(t, BillingReconUnverified, recon.Status)
				assert.False(t, recon.Match)
				assert.Equal(t, BillingDerivationUnverified, recon.Derivation)
				assert.Contains(t, recon.Notes, "USAGE_QUALITY_BLOCKED")
			} else {
				assert.Equal(t, BillingReconMatched, recon.Status)
				assert.True(t, recon.Match)
			}
		})
	}
}

func TestReconcileBillingDoesNotPassWithEstimatedFrozenUsage(t *testing.T) {
	setupMonitorBillingDB(t)
	const requestID = "probe-req-estimated-usage"
	const expr = `tier("base", p * 2 + c * 10)`
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId:             requestID,
		ModelName:             "test-model",
		BillingMode:           "tiered_expr",
		BillingExpression:     expr,
		BillingExpressionHash: billingexpr.ExprHashString(expr),
		GroupRatio:            1,
		QuotaPerUnit:          common.QuotaPerUnit,
		UsageBreakdown:        `{"prompt_tokens":100,"completion_tokens":50,"estimated":true}`,
		SettledQuota:          350,
		SettleStatus:          model.BillingSnapshotStatusSettled,
		PricingVersion:        "sale-v9",
	}))
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1392,
	}, 8, 2, 2)
	assert.Equal(t, string(relaydto.UsageQualityEstimated), recon.UsageQuality)
	assert.Equal(t, BillingReconUnverified, recon.Status)
	assert.False(t, recon.Match)
	assert.Contains(t, recon.Notes, "USAGE_QUALITY_BLOCKED")
}
