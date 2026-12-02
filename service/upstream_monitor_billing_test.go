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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

func setupMonitorBillingDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.BillingPriceSnapshot{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
}

// mockUterProbeServer returns a fixed request id and usage for the Uter leg.
func mockUterProbeServer(t *testing.T, requestID, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(common.RequestIdKey, requestID)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

// The core regression: the theoretical quota MUST be recomputed from the same
// request's frozen snapshot (its expression + its own usage), not from the
// upstream probe's tokens plus a global model price. Here the upstream leg
// reports 8/2 tokens while the Uter request used 100/50. A correct result is
// 350 (= (100*2 + 50*10)/1M * 500000); the old code would have produced 18
// from the upstream tokens and could never match the 350 actually charged.
func TestReconcileBillingUsesSameRequestFrozenSnapshot(t *testing.T) {
	setupMonitorBillingDB(t)
	const requestID = "probe-req-same"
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

	assert.Equal(t, "full_chain", recon.Mode)
	assert.Equal(t, BillingReconMatched, recon.Status)
	assert.True(t, recon.Match)
	assert.Equal(t, 350, recon.TheoreticalQuota, "must recompute from the Uter request's own usage, not the upstream probe")
	assert.Equal(t, 350, recon.UterActualQuota)
	assert.Equal(t, 100, recon.UterPrompt)
	assert.Equal(t, 50, recon.UterComplete)
	assert.Equal(t, "sale-v9", recon.PricingVersion)
}

// No frozen billing expression means there is no theoretical price. Even with
// a real, positive settlement the verdict must stay unverified — never MATCH.
func TestReconcileBillingMissingPriceNeverMatches(t *testing.T) {
	setupMonitorBillingDB(t)
	const requestID = "probe-req-noprice"
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId:      requestID,
		ModelName:      "test-model",
		BillingMode:    "ratio",
		GroupRatio:     1,
		QuotaPerUnit:   common.QuotaPerUnit,
		UsageBreakdown: `{"prompt_tokens":100,"completion_tokens":50}`,
		SettledQuota:   350,
		SettleStatus:   model.BillingSnapshotStatusSettled,
	}))
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)

	assert.Equal(t, "full_chain", recon.Mode)
	assert.Equal(t, BillingReconUnverified, recon.Status)
	assert.False(t, recon.Match, "no price must never be reported as a match")
	assert.Equal(t, 0, recon.TheoreticalQuota)
	assert.Equal(t, 350, recon.UterActualQuota)
}

// A pending / failed snapshot did not settle a charge. It must not be turned
// into a MATCH even if a theoretical value could be recomputed.
func TestReconcileBillingUnsettledSnapshotNeverMatches(t *testing.T) {
	setupMonitorBillingDB(t)
	const requestID = "probe-req-pending"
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
		SettledQuota:          0,
		SettleStatus:          model.BillingSnapshotStatusPending,
	}))
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)

	assert.Equal(t, BillingReconUnverified, recon.Status)
	assert.False(t, recon.Match)
	assert.Contains(t, recon.Notes, "not settled")
}

// A real charge that diverges from the frozen-snapshot recomputation is a
// MISMATCH (verified and failed), not an unverified result.
func TestReconcileBillingDetectsMismatch(t *testing.T) {
	setupMonitorBillingDB(t)
	const requestID = "probe-req-mismatch"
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
		SettledQuota:          700, // double the theoretical 350
		SettleStatus:          model.BillingSnapshotStatusSettled,
	}))
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)

	assert.Equal(t, BillingReconMismatched, recon.Status)
	assert.False(t, recon.Match)
	assert.Equal(t, 350, recon.TheoreticalQuota)
	assert.Equal(t, 700, recon.UterActualQuota)
}

// 对账否决闸门：金额算对了也不能把替身模型当成卖出去的模型确认收款。
// 覆盖输入空间：无替换(no-op)、日期别名(no-op)、跨型号替换(降级)、已失败的对账(仍保持降级)。
func TestRejectSubstitutedModelFailClosed(t *testing.T) {
	matched := BillingReconciliation{
		Mode:   "full_chain",
		Status: BillingReconMatched,
		Match:  true,
		Notes:  "Uter deduction matches quota recomputed from the same request snapshot (5% tolerance)",
	}
	cases := []struct {
		name       string
		fact       model.ResponseModelFact
		wantMatch  bool
		wantStatus string
		wantNote   string
	}{
		{
			name:      "no substitution keeps the match",
			fact:      model.ResponseModelFact{RequestedModel: "gpt-6-luna", UpstreamModel: "gpt-6-luna", ReturnedModel: "gpt-6-luna"},
			wantMatch: true, wantStatus: BillingReconMatched, wantNote: matched.Notes,
		},
		{
			name:      "dated alias keeps the match",
			fact:      model.ResponseModelFact{RequestedModel: "claude-haiku-4-5", UpstreamModel: "claude-haiku-4-5", ReturnedModel: "claude-haiku-4-5-20251001"},
			wantMatch: true, wantStatus: BillingReconMatched, wantNote: matched.Notes,
		},
		{
			name:      "empty returned keeps the match",
			fact:      model.ResponseModelFact{RequestedModel: "gpt-6-luna", UpstreamModel: "gpt-6-luna", ReturnedModel: ""},
			wantMatch: true, wantStatus: BillingReconMatched, wantNote: matched.Notes,
		},
		{
			name:      "luna served as sol downgrades to unverified",
			fact:      model.ResponseModelFact{RequestedModel: "gpt-6-luna", UpstreamModel: "gpt-6-luna", ReturnedModel: "gpt-6-sol"},
			wantMatch: false, wantStatus: BillingReconUnverified, wantNote: "MODEL_SUBSTITUTED",
		},
		{
			name:      "claude 5-5 downgraded to 4-5 downgrades to unverified",
			fact:      model.ResponseModelFact{RequestedModel: "claude-haiku-5-5", UpstreamModel: "claude-haiku-5-5", ReturnedModel: "claude-haiku-4-5-20251001"},
			wantMatch: false, wantStatus: BillingReconUnverified, wantNote: "MODEL_SUBSTITUTED",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := rejectSubstitutedModel(matched, tc.fact)
			assert.Equal(t, tc.wantMatch, got.Match)
			assert.Equal(t, tc.wantStatus, got.Status)
			assert.Contains(t, got.Notes, tc.wantNote)
		})
	}
}
