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
	"os"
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
	assert.Equal(t, BillingDerivationIndependent, recon.Derivation)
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
	assert.Equal(t, BillingDerivationUnverified, recon.Derivation)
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
	assert.Equal(t, BillingDerivationUnverified, recon.Derivation)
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
	assert.Equal(t, BillingDerivationIndependent, recon.Derivation)
	assert.False(t, recon.Match)
	assert.Equal(t, 350, recon.TheoreticalQuota)
	assert.Equal(t, 700, recon.UterActualQuota)
}

// 错误注入：结算侧把倍率翻倍或把单价当成每 token 计费时，独立重算必须报
// MISMATCH。任何“用结算引擎自己重算一遍”的实现都无法发现这类错误。
func TestReconcileBillingDetectsSettlementSideCalculationErrors(t *testing.T) {
	setupMonitorBillingDB(t)
	const expr = `tier("base", p * 2 + c * 10)`
	cases := []struct {
		name     string
		request  string
		settled  int64
		wantNote string
	}{
		{name: "doubled model ratio", request: "probe-req-error-ratio", settled: 700, wantNote: "differs"},
		{name: "unit conversion error", request: "probe-req-error-unit", settled: 350_000_000, wantNote: "differs"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
				RequestId:             tc.request,
				ModelName:             "test-model",
				BillingMode:           "tiered_expr",
				BillingExpression:     expr,
				BillingExpressionHash: billingexpr.ExprHashString(expr),
				GroupRatio:            1,
				QuotaPerUnit:          common.QuotaPerUnit,
				UsageBreakdown:        `{"prompt_tokens":100,"completion_tokens":50}`,
				SettledQuota:          tc.settled,
				SettleStatus:          model.BillingSnapshotStatusSettled,
			}))
			server := mockUterProbeServer(t, tc.request,
				`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)
			recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
				Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
			}, 8, 2, 2)
			assert.Equal(t, BillingReconMismatched, recon.Status)
			assert.Equal(t, BillingDerivationIndependent, recon.Derivation)
			assert.False(t, recon.Match)
			assert.Equal(t, 350, recon.TheoreticalQuota)
			assert.Equal(t, int(tc.settled), recon.UterActualQuota)
			assert.Contains(t, recon.Notes, tc.wantNote)
		})
	}
}

func independentExpressionSnapshot(expr, usage string) *model.BillingPriceSnapshot {
	return &model.BillingPriceSnapshot{
		BillingMode:       "tiered_expr",
		BillingExpression: expr,
		UsageBreakdown:    usage,
		GroupRatio:        1,
		QuotaPerUnit:      common.QuotaPerUnit,
	}
}

// 独立重算矩阵：覆盖普通档位、上下文长度条件、版本前缀、固定计费数量，
// 以及请求头/当前时间等不可独立验证表达式的 fail-closed。
func TestTheoreticalQuotaDetailedIndependentExpressionMatrix(t *testing.T) {
	cases := []struct {
		name       string
		expr       string
		usage      string
		wantQuota  int
		wantOK     bool
		wantOrigin string
	}{
		{
			name: "simple tier", expr: `tier("base", p * 2 + c * 10)`,
			usage: `{"prompt_tokens":100,"completion_tokens":50}`, wantQuota: 350, wantOK: true, wantOrigin: BillingDerivationIndependent,
		},
		{
			name: "short context tier", expr: `len <= 272000 ? tier("standard", p * 2 + c * 10) : tier("long", p * 4 + c * 20)`,
			usage: `{"prompt_tokens":100,"completion_tokens":50,"total_tokens":150}`, wantQuota: 350, wantOK: true, wantOrigin: BillingDerivationIndependent,
		},
		{
			// `len` is the frozen input-token length, not the provider-reported
			// total_tokens. A zero prompt with a huge total is impossible; keep
			// the long-context case honest by putting the 300K tokens in input.
			name: "long context tier", expr: `len <= 272000 ? tier("standard", p * 2 + c * 10) : tier("long", p * 4 + c * 20)`,
			usage: `{"prompt_tokens":300000,"completion_tokens":50,"total_tokens":300050}`, wantQuota: 600500, wantOK: true, wantOrigin: BillingDerivationIndependent,
		},
		{
			name: "explicit version prefix", expr: `v1:tier("base", p * 1 + c * 2)`,
			usage: `{"prompt_tokens":100,"completion_tokens":50}`, wantQuota: 100, wantOK: true, wantOrigin: BillingDerivationIndependent,
		},
		{
			name: "fixed price times frozen image count", expr: `tier("image", fixed(0.05)) * image_count`,
			usage: `{"prompt_tokens":1,"completion_tokens":0,"image_count":3}`, wantQuota: 75000, wantOK: true, wantOrigin: BillingDerivationIndependent,
		},
		{
			name: "request body parameter is not independently frozen", expr: `param("service_tier") == "fast" ? tier("fast", p * 4) : tier("normal", p * 2)`,
			usage: `{"prompt_tokens":100,"completion_tokens":50}`, wantOK: false, wantOrigin: BillingDerivationUnverified,
		},
		{
			name: "current time is not independently frozen", expr: `tier("base", weekday("Asia/Shanghai") == 0 ? p : p * 2)`,
			usage: `{"prompt_tokens":100,"completion_tokens":50}`, wantOK: false, wantOrigin: BillingDerivationUnverified,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := theoreticalQuotaDetailed(independentExpressionSnapshot(tc.expr, tc.usage))
			assert.Equal(t, tc.wantOK, got.ok, got.reason)
			assert.Equal(t, tc.wantOrigin, got.derivation)
			if tc.wantOK {
				assert.Equal(t, tc.wantQuota, got.quota)
			} else {
				assert.Empty(t, got.quota, "unverifiable expression must not produce a usable quota")
				assert.NotEmpty(t, got.reason)
			}
		})
	}
}

// 静态守卫：监测理论计费文件不得出现共享结算引擎调用。哪怕只留一个回退
// 分支，也会让结算侧错误被同一套逻辑自证通过。
func TestMonitorTheoreticalQuotaNeverCallsSharedSettlementEngine(t *testing.T) {
	for _, path := range []string{"upstream_monitor_billing.go", "upstream_monitor_billing_independent.go"} {
		source, err := os.ReadFile(path)
		require.NoError(t, err)
		for _, forbidden := range []string{
			"ComputeTieredQuotaWithRequest", "ComputeTieredQuota(", "RunExprByHash", "RunExprWithRequest",
		} {
			assert.NotContains(t, string(source), forbidden, "%s must not call the shared billing engine", path)
		}
	}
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

// Cache totals already include their TTL-specific splits. Tier selection must
// count unique input tokens, and aggregate prompt conventions must not add
// cache a second time.
func TestTokenParamsFromUsageCountsUniqueCacheTokensForContextLength(t *testing.T) {
	claude := tokenParamsFromUsage(map[string]any{
		"prompt_tokens":            100,
		"cache_read_tokens":        20,
		"cache_creation_tokens":    30,
		"cache_creation_1h_tokens": 10,
		"usage_semantic":           "anthropic",
	})
	assert.Equal(t, float64(150), claude.Len, "Claude prompt excludes cache; aggregate cache creation must be counted once")
	assert.Equal(t, float64(30), claude.CC, "CC remains the aggregate cache-write quantity used by the ratio contract")
	assert.Equal(t, float64(10), claude.CC1h, "TTL split remains available for consistency checks")

	openAI := tokenParamsFromUsage(map[string]any{
		"prompt_tokens":             150,
		"cache_read_tokens":         20,
		"cache_creation_tokens":     30,
		"cache_creation_12h_tokens": 10,
		"usage_semantic":            "openai",
	})
	assert.Equal(t, float64(150), openAI.Len, "aggregate prompt already includes cache dimensions")
	assert.Equal(t, float64(30), openAI.CC)
	assert.Equal(t, float64(10), openAI.CC12h)
}

// A settlement voucher marked inconsistent by the billing path cannot be
// upgraded to MATCH merely because its frozen expression reproduces the charge.
func TestReconcileBillingInconsistentFrozenUsageNeverMatches(t *testing.T) {
	setupMonitorBillingDB(t)
	const requestID = "probe-req-inconsistent-usage"
	const expr = `tier("base", p * 2 + c * 10)`
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId:             requestID,
		ModelName:             "test-model",
		BillingMode:           "tiered_expr",
		BillingExpression:     expr,
		BillingExpressionHash: billingexpr.ExprHashString(expr),
		GroupRatio:            1,
		QuotaPerUnit:          common.QuotaPerUnit,
		UsageBreakdown:        `{"prompt_tokens":100,"completion_tokens":50,"usage_inconsistent":true}`,
		SettledQuota:          350,
		SettleStatus:          model.BillingSnapshotStatusSettled,
		PricingVersion:        "sale-inconsistent",
	}))
	server := mockUterProbeServer(t, requestID,
		`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`)

	recon := reconcileBilling(context.Background(), UpstreamProbeConfig{
		Model: "test-model", UterBaseURL: server.URL, UterToken: "sk-probe", ChannelID: 1391,
	}, 8, 2, 2)

	assert.Equal(t, BillingReconUnverified, recon.Status)
	assert.Equal(t, BillingDerivationUnverified, recon.Derivation)
	assert.False(t, recon.Match)
	assert.Contains(t, recon.Notes, "USAGE_INCONSISTENT")
}

func TestFrozenUsageHasInconsistencyRejectsSemanticAndNegativeDimensions(t *testing.T) {
	anthropicImageCache := &model.BillingPriceSnapshot{
		UsageSemantic:  model.UsageSemanticAnthropic,
		UsageBreakdown: `{"prompt_tokens":100,"cache_read_tokens":10,"image_tokens":5,"image_cache_tokens":2}`,
	}
	assert.True(t, frozenUsageHasInconsistency(anthropicImageCache))

	openAIWithFiveMinuteCache := &model.BillingPriceSnapshot{
		UsageSemantic:  "openai",
		UsageBreakdown: `{"prompt_tokens":100,"cache_creation_tokens":2,"cache_creation_5m_tokens":2}`,
	}
	assert.True(t, frozenUsageHasInconsistency(openAIWithFiveMinuteCache))

	negativeImageUsage := &model.BillingPriceSnapshot{
		UsageSemantic:  "openai",
		UsageBreakdown: `{"prompt_tokens":100,"image_tokens":-1}`,
	}
	assert.True(t, frozenUsageHasInconsistency(negativeImageUsage))
}
