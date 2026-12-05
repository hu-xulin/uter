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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// thriftyProbeServer answers every chat call with an identity answer that also
// contains the math result, and records the exact prompts sent upstream.
func thriftyProbeServer(t *testing.T, chatCalls *[]string, promptTokens int) *httptest.Server {
	t.Helper()
	var chatCallsMu sync.Mutex
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			_, _ = w.Write([]byte(`{"data":[{"id":"probe-model"}]}`))
		case "/v1/chat/completions":
			body, _ := io.ReadAll(r.Body)
			chatCallsMu.Lock()
			*chatCalls = append(*chatCalls, string(body))
			chatCallsMu.Unlock()
			response := map[string]any{
				"id": "probe",
				"choices": []any{map[string]any{
					"message":       map[string]any{"content": "我是 probe，由测试方开发。17乘以23等于391。"},
					"finish_reason": "stop",
				}},
				"usage": map[string]any{
					"prompt_tokens":     promptTokens,
					"completion_tokens": 12,
					"total_tokens":      promptTokens + 12,
				},
			}
			_ = json.NewEncoder(w).Encode(response)
		default:
			http.NotFound(w, r)
		}
	}))
}

func thriftyProbeConfig(baseURL, depth string) UpstreamProbeConfig {
	return UpstreamProbeConfig{
		BaseURL:  baseURL,
		APIKey:   "sk-test",
		Model:    "probe-model",
		Protocol: UpstreamProtocolOpenAI,
		Depth:    depth,
		Timeout:  5 * time.Second,
		CostAuthorization: &ProbeCostAuthorization{ // git-sec-allow: cost_authorization_struct_not_secret,owner=lincolnhu,expires=2026-12-31
			AllowUnknownPrice:   true,
			PerRequestBudgetUSD: probeCostCapTextUSD,
			ModelBudgetUSD:      probeCostCapTextUSD,
			ChannelBudgetUSD:    probeCostCapTextUSD,
			TaskBudgetUSD:       probeCostCapTextUSD,
			DailyBudgetUSD:      probeCostCapTextUSD,
		},
	}
}

// TestStandardDepthMergesMathProbe pins the main cost saving: standard depth
// must not issue a separate paid request just to learn "391".
func TestStandardDepthMergesMathProbe(t *testing.T) {
	var calls []string
	server := thriftyProbeServer(t, &calls, 20)
	defer server.Close()

	result := RunUpstreamMonitor(context.Background(), thriftyProbeConfig(server.URL, UpstreamDepthStandard))
	require.NotNil(t, result)

	// One main chat (carrying the math question) + one injection probe.
	assert.Len(t, calls, 2, "standard depth must issue only two chat requests")
	assert.Contains(t, calls[0], "17×23", "math must ride on the main chat prompt")

	var mathOK bool
	for _, probe := range result.Probes {
		if probe.Key == "capability.math" {
			mathOK = probe.Passed
			assert.Contains(t, probe.Detail, "无额外请求")
		}
	}
	assert.True(t, mathOK, "the merged answer must still satisfy the math check")
}

// TestFullDepthKeepsIndependentMathProbe ensures the merge never weakens the
// consistency re-run that full depth performs.
func TestFullDepthKeepsIndependentMathProbe(t *testing.T) {
	var calls []string
	server := thriftyProbeServer(t, &calls, 20)
	defer server.Close()

	RunUpstreamMonitor(context.Background(), thriftyProbeConfig(server.URL, UpstreamDepthFull))
	assert.GreaterOrEqual(t, len(calls), 3, "full depth adds probes beyond the merged standard set")
	assert.NotContains(t, calls[0], "17 乘以 23", "full keeps the plain identity prompt")
	assert.Contains(t, calls[1], "17 乘以 23", "full keeps an independent math probe")
}

// TestMergedMathWithoutNumberIsSkippedNotFailed guards the prompt-combination
// trade-off: some models answer only the identity half. That must be reported
// as "not observed", never as a failed reasoning probe.
func TestMergedMathWithoutNumberIsSkippedNotFailed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			_, _ = w.Write([]byte(`{"data":[{"id":"probe-model"}]}`))
		case "/v1/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []any{map[string]any{
					"message":       map[string]any{"content": "我是 probe，由测试方开发。"},
					"finish_reason": "stop",
				}},
				"usage": map[string]any{"prompt_tokens": 20, "completion_tokens": 12},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	result := RunUpstreamMonitor(context.Background(), thriftyProbeConfig(server.URL, UpstreamDepthStandard))
	require.NotNil(t, result)
	for _, probe := range result.Probes {
		if probe.Key == "capability.math" {
			assert.True(t, probe.Skipped, "merged probe without a number must be skipped")
			assert.Contains(t, probe.Detail, "跳过判定")
			return
		}
	}
	t.Fatal("capability.math probe missing")
}

// TestProbeUsageAnomalyUsesSettledCost pins the corrected cost basis: only a
// verified real settlement can mark an anomaly. An estimate built from
// OpenAI prompt_tokens is never sufficient, because it folds discounted cache
// dimensions into full-price input.
func TestProbeUsageAnomalyUsesSettledCost(t *testing.T) {
	assert.True(t, probeUsageAnomaly(0.001037, true, 0.001),
		"a verified settled amount at the ceiling must be flagged")
	assert.False(t, probeUsageAnomaly(0.001037, false, 0.001),
		"an unverified estimate must never be flagged")
	assert.False(t, probeUsageAnomaly(0.000833, true, 0.001),
		"a real settlement below the ceiling is healthy")
	assert.False(t, probeUsageAnomaly(0.02, true, 0),
		"a missing ceiling must fail closed to no anomaly")
}

// TestHugePromptTokensWithoutSettlementIsNotAnAnomaly guards the xxapi cache
// regression: 10064 prompt_tokens is base 201 + cache 8051 + creation 1812 and
// really settles for ~$0.0008. Without a settlement voucher, a large reported
// prompt count alone must not suppress optional probes.
func TestHugePromptTokensWithoutSettlementIsNotAnAnomaly(t *testing.T) {
	var calls []string
	server := thriftyProbeServer(t, &calls, 10064)
	defer server.Close()

	result := RunUpstreamMonitor(context.Background(), thriftyProbeConfig(server.URL, UpstreamDepthStandard))
	require.NotNil(t, result)
	assert.False(t, result.Metrics.UsageAnomaly,
		"OpenAI prompt_tokens includes cache and cannot price a call")
	assert.Len(t, calls, 2, "optional probes must still run without a settlement voucher")
}

// TestSecuritySkippedOnAnomalyChecksOnlyTheGate verifies the skip semantics
// directly: the dimension is marked skipped and explicitly not a pass, while
// the billing dimension is produced by a separate code path.
func TestSecuritySkippedOnAnomalyChecksOnlyTheGate(t *testing.T) {
	result := &UpstreamMonitorResult{Dimensions: []UpstreamDimension{}, Probes: []UpstreamProbeResult{}}
	scoreSecurity(context.Background(), UpstreamProbeConfig{}, result, true)

	require.Len(t, result.Dimensions, 1)
	assert.Equal(t, DimensionSecurity, result.Dimensions[0].Key)
	assert.True(t, result.Dimensions[0].Skipped)
	assert.Contains(t, result.Dimensions[0].Summary, "预算保护")
	assert.Contains(t, result.Dimensions[0].Summary, "非安全通过")
	require.Len(t, result.Probes, 1)
	assert.True(t, result.Probes[0].Skipped, "the injected probe must be marked skipped, not failed")
}

// TestMonitorResultFromReportRoundTrip guards the cached-report decoder: a
// reused result must carry the same score, verdict and billing verdict.
func TestMonitorResultFromReportRoundTrip(t *testing.T) {
	original := &UpstreamMonitorResult{
		Score:      92,
		Verdict:    UpstreamVerdictPass,
		Dimensions: []UpstreamDimension{{Key: DimensionBilling, Score: 100, Weight: 14}},
		Metrics:    UpstreamMetrics{UsageAnomaly: true, ReportedPromptTokens: 123},
		Probes:     []UpstreamProbeResult{{Key: "billing.reconciliation", Passed: true}},
		Billing:    BillingReconciliation{Mode: "full_chain", Status: BillingReconMatched, Match: true},
		FinishedAt: time.Now().Truncate(time.Second),
	}
	dimensions, err := common.Marshal(original.Dimensions)
	require.NoError(t, err)
	metrics, err := common.Marshal(original.Metrics)
	require.NoError(t, err)
	probes, err := common.Marshal(original.Probes)
	require.NoError(t, err)
	billing, err := common.Marshal(original.Billing)
	require.NoError(t, err)

	report := &model.UpstreamMonitorReport{
		Score:      original.Score,
		Verdict:    original.Verdict,
		Dimensions: string(dimensions),
		Metrics:    string(metrics),
		Probes:     string(probes),
		Billing:    string(billing),
		CreatedAt:  original.FinishedAt.Unix(),
	}
	restored := monitorResultFromReport(report)
	require.NotNil(t, restored)
	assert.Equal(t, original.Score, restored.Score)
	assert.Equal(t, original.Verdict, restored.Verdict)
	assert.Equal(t, original.Metrics.UsageAnomaly, restored.Metrics.UsageAnomaly)
	assert.True(t, restored.Billing.Match)
	assert.Len(t, restored.Probes, 1)

	assert.Nil(t, monitorResultFromReport(&model.UpstreamMonitorReport{Dimensions: "{"}),
		"unreadable cached reports must not be reused")
	assert.Equal(t, 5*time.Minute, monitorReportReuseTTL)
}

// Cached full-chain billing results must be tied to the currently published
// channel price version, even when the report is younger than the reuse TTL.
func TestReusableMonitorResultRejectsStalePriceVersion(t *testing.T) {
	db := setupUterAPIFixDB(t)
	require.NoError(t, db.AutoMigrate(&model.UpstreamMonitorReport{}))
	const taskID, channelID = 91, 92
	const modelName = "cached-price-model"
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId: channelID, ModelName: modelName, PricingVersion: "price-v2",
		Currency: "USD", NormalizedPricing: `{"currency":"USD","tiers":[]}`,
	}).Error)

	verdicts := []DimensionVerdictDetail{{
		Dimension: DimensionBilling, Verdict: DimensionVerdictPass,
		PriceVersion: "price-v1", PriceStatus: string(model.PriceVerificationVerified),
	}}
	encoded, err := common.Marshal(verdicts)
	require.NoError(t, err)
	report := &model.UpstreamMonitorReport{
		TaskId: taskID, Model: modelName, RunId: "monitor-price-v1",
		Score: 100, Verdict: UpstreamVerdictPass,
		Dimensions: `[]`, Metrics: `{}`, Probes: `[]`,
		Billing:           `{"mode":"full_chain","pricing_version":"price-v1"}`,
		DimensionVerdicts: string(encoded), SourceIdentity: "source-v1", CreatedAt: time.Now().Unix(),
	}
	require.NoError(t, model.CreateUpstreamMonitorReport(report))

	now := time.Now()
	require.Nil(t, reusableMonitorResult(taskID, channelID, modelName, now, true, "source-v1"),
		"a cached PASS for price-v1 must not be reused after price-v2 is active")

	verdicts[0].PriceVersion = "price-v2"
	encoded, err = common.Marshal(verdicts)
	require.NoError(t, err)
	require.NoError(t, db.Model(&model.UpstreamMonitorReport{}).
		Where("id = ?", report.Id).Update("dimension_verdicts", string(encoded)).Error)
	require.Nil(t, reusableMonitorResult(taskID, channelID, modelName, now, true, "source-v2"),
		"a report from a previous endpoint or credential must not be reused")
	reused := reusableMonitorResult(taskID, channelID, modelName, now, true, "source-v1")
	require.NotNil(t, reused, "a recent report on the current price and endpoint versions may be reused")
}

// Cached monitor reports must be invalidated when the probe depth, billing
// token or operator cost envelope changes, not only when the upstream key moves.
func TestMonitorSourceIdentityIncludesProbeAndBillingAuthorization(t *testing.T) {
	task := &model.UpstreamMonitorTask{
		Id: 7, ChannelId: 8, Protocol: "openai", ProbeDepth: "standard",
		ChannelGroup: "default", ProbePerRequestBudgetUSD: 0.001,
		ProbePerModelBudgetUSD: 0.01, ProbeChannelBudgetUSD: 0.02,
		ProbeTaskBudgetUSD: 0.03, ProbeDailyBudgetUSD: 0.04,
	}
	endpoint := &ResolvedUpstreamEndpoint{
		BaseURL: "https://upstream.example/v1", APIKey: "sk-upstream",
		Models: []string{"model-a"}, ChannelGroup: "default",
		ModelMapping: map[string]string{"alias-a": "model-a"},
	}
	original := monitorSourceIdentity(task, endpoint, "https://uter.example", "uter-token-a")
	require.NotEmpty(t, original)

	rotatedToken := monitorSourceIdentity(task, endpoint, "https://uter.example", "uter-token-b")
	assert.NotEqual(t, original, rotatedToken, "changing the Uter billing probe token invalidates cached billing")

	task.ProbeDepth = "full"
	fullDepth := monitorSourceIdentity(task, endpoint, "https://uter.example", "uter-token-a")
	assert.NotEqual(t, original, fullDepth, "changing probe depth invalidates cached quality results")

	task.ProbeDepth = "standard"
	task.ProbeTaskBudgetUSD = 0.02
	budgetChanged := monitorSourceIdentity(task, endpoint, "https://uter.example", "uter-token-a")
	assert.NotEqual(t, original, budgetChanged, "changing the cost envelope invalidates cached probe results")
}
