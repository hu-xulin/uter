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
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

func TestClassifyProbeModality(t *testing.T) {
	cases := []struct {
		model string
		want  probeModality
	}{
		{"gpt-5.6-luna", probeModalityText},
		{"claude-opus-4-8", probeModalityText},
		{"qwen-image-2.0-pro", probeModalityImage},
		{"gpt-image-2", probeModalityImage},
		{"flux-pro", probeModalityImage},
		{"wan2.7-image", probeModalityVideo}, // wan2 video family wins over image
		{"seedance-1.0", probeModalityVideo},
		{"kling-v2", probeModalityVideo},
		{"sora-2", probeModalityVideo},
		{"qwen-tts-flash", probeModalityImage},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, classifyProbeModality(tc.model), tc.model)
	}
}

func TestProbeCostCapsOrderedByModality(t *testing.T) {
	assert.Equal(t, 0.001, probeCostCapUSD(probeModalityText))
	assert.Equal(t, 0.01, probeCostCapUSD(probeModalityImage))
	assert.Equal(t, 0.1, probeCostCapUSD(probeModalityVideo))
	assert.Less(t, probeCostCapUSD(probeModalityText), probeCostCapUSD(probeModalityImage))
	assert.Less(t, probeCostCapUSD(probeModalityImage), probeCostCapUSD(probeModalityVideo))
}

// TestBillingCostTestPreconditions 固化「测试前提条件」契约：文本/图像/视频
// 单次调用成本必须严格低于 0.001 / 0.01 / 0.1 美元。严格低于是关键：等于上限
// 不满足前提，未知/非法成本一律 fail-closed。
func TestBillingCostTestPreconditions(t *testing.T) {
	caps := []struct {
		modality probeModality
		cap      float64
	}{
		{probeModalityText, 0.001},
		{probeModalityImage, 0.01},
		{probeModalityVideo, 0.1},
	}
	for _, tc := range caps {
		assert.Equal(t, tc.cap, probeCostCapUSD(tc.modality))
		assert.True(t, probeCostPreconditionMet(tc.modality, tc.cap/2),
			"低于上限必须满足前提: modality=%d", tc.modality)
		assert.False(t, probeCostPreconditionMet(tc.modality, tc.cap),
			"等于上限必须拒绝（严格低于）: modality=%d", tc.modality)
		assert.False(t, probeCostPreconditionMet(tc.modality, tc.cap*2),
			"超过上限必须拒绝: modality=%d", tc.modality)
		assert.False(t, probeCostPreconditionMet(tc.modality, -1),
			"非法成本必须 fail-closed: modality=%d", tc.modality)
	}
}

// TestClaudeBasicCheapestModelMeetsTextPrecondition 验证用户指定的验证目标：
// Claude-Basic 渠道最便宜的文本模型 claude-haiku-5-5 的真实单次探针成本
// 必须满足文本类 < 0.001 美元的测试前提。
func TestClaudeBasicCheapestModelMeetsTextPrecondition(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		// Claude-Basic 的 claude-haiku-5-5: 输入 $0.03/M(ratio 0.015*2),
		// 输出 $0.15/M(completion_ratio 5)，均为官方价缓存口径。
		"claude-haiku-5-5": {"model_ratio": 0.015, "completion_ratio": 5},
	})
	cfg := UpstreamProbeConfig{Model: "claude-haiku-5-5", Depth: UpstreamDepthStandard}
	budget, allowed := probePromptBudget(cfg, "hi", 128)
	require.True(t, allowed, "最便宜模型必须允许探测")
	require.Greater(t, budget, 0)

	price, known, _ := monitorProbePriceForModel("claude-haiku-5-5")
	require.True(t, known)
	singleCallCost := float64(upstreamEstimateTokens("hi"))*price.inputUSDPerToken +
		float64(budget)*price.outputUSDPerToken
	assert.True(t, probeCostPreconditionMet(probeModalityText, singleCallCost),
		"单次调用成本 %f 必须严格低于文本上限 0.001", singleCallCost)
}

func TestSelectProbeModelsKeepsAllText(t *testing.T) {
	models := []string{"gpt-5.6-luna", "claude-opus-4-8", "qwen-max", "gpt-5.6-sol"}
	require.Equal(t, models, selectProbeModels(models))
}

func TestSelectProbeModelsKeepsImageVideoFamilyVariants(t *testing.T) {
	// Round-two correction: every model the operator selected must get an
	// independent probe/report. The old vendor/version collapse silently
	// dropped wan2.7-image and seedance-1.0-pro, violating M13/M02.
	models := []string{
		"qwen-max", // text
		"wan2.7-image-pro",
		"wan2.7-image",
		"wan2.7-image-pro-2026-03-03",
		"seedance-1.0",
		"seedance-1.0-pro",
	}
	require.Equal(t, models, selectProbeModels(models),
		"distinct image/video variants of one family must all be probed")
}

func TestSelectProbeModelsPreservesOrderAndSkipsEmpty(t *testing.T) {
	models := []string{"", "  ", "gpt-5.6-luna", "qwen-image-2.0", "qwen-image-2.0-pro"}
	require.Equal(t, []string{"gpt-5.6-luna", "qwen-image-2.0", "qwen-image-2.0-pro"}, selectProbeModels(models))
}

func setMonitorProbeReferenceForTest(t *testing.T, refs map[string]map[string]float64) {
	t.Helper()
	previous := monitorProbeReference
	monitorProbeReference = func(model string) map[string]float64 {
		return refs[strings.ToLower(strings.TrimSpace(model))]
	}
	t.Cleanup(func() { monitorProbeReference = previous })
}

func TestProbePromptBudgetScalesWithOfficialUnitPrice(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"cheap":     {"model_ratio": 0.5, "completion_ratio": 2},
		"expensive": {"model_ratio": 15, "completion_ratio": 4},
	})

	cheap, ok := probePromptBudget(UpstreamProbeConfig{Model: "cheap", Depth: UpstreamDepthStandard}, "hi", 128)
	require.True(t, ok)
	// standard 实际发出 4 次付费请求；单次上限按 4 分摊，因此低价模型从
	// 128 收到 124，仍能完成探测，但整轮不会越过文本类 $0.001 上限。
	assert.Equal(t, 124, cheap, "低价模型不应被无谓压低到失去探测能力")

	expensive, ok := probePromptBudget(UpstreamProbeConfig{Model: "expensive", Depth: UpstreamDepthStandard}, "hi", 128)
	require.True(t, ok)
	assert.Greater(t, expensive, 0)
	assert.LessOrEqual(t, expensive, 2, "高价模型的输出预算必须按单价压到美元上限内")

	_, ok = probePromptBudget(UpstreamProbeConfig{Model: "expensive", Depth: UpstreamDepthFull}, "hi", 128)
	assert.False(t, ok, "full 深度调用次数更多，同一模型必须进一步收紧")

	_, ok = probePromptBudget(UpstreamProbeConfig{Model: "expensive", Depth: UpstreamDepthStandard}, strings.Repeat("hello ", 100), 128)
	assert.False(t, ok, "连输入成本都超限时必须拒绝发起请求")
}

func TestProbePromptBudgetHonorsSharedRunBudgetsAcrossModels(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"priced-model": {"model_ratio": 0.5, "completion_ratio": 2},
	})
	base := &ProbeCostAuthorization{
		PerRequestBudgetUSD: 0.001,
		ModelBudgetUSD:      0.001,
		ChannelBudgetUSD:    0.0004,
		TaskBudgetUSD:       0.0004,
		DailyBudgetUSD:      0.0004,
	}
	first := modelAuthorizationForProbe(base, "priced-model", 2)
	second := modelAuthorizationForProbe(base, "other-model", 2)
	require.Equal(t, 0.0002, first.ChannelBudgetUSD)
	require.Equal(t, 0.0002, second.ChannelBudgetUSD)
	require.Equal(t, 0.0002, probeModelRunBudgetCeiling(first))

	budget, ok := probePromptBudget(UpstreamProbeConfig{
		Model: "priced-model", Depth: UpstreamDepthStandard,
		CostAuthorization: first,
	}, "hi", 128)
	require.True(t, ok)
	require.Greater(t, budget, 0)
	perCallCostCeiling := probeModelRunBudgetCeiling(first) / float64(probeExpectedCalls(UpstreamDepthStandard))
	require.LessOrEqual(t, perCallCostCeiling*float64(probeExpectedCalls(UpstreamDepthStandard)),
		first.ChannelBudgetUSD+1e-12,
		"the maximum planned spend for one model must stay inside its allocated channel share")
}

func TestProbePromptBudgetHonorsModalityCapsAndPerCallPrice(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"qwen-image-2.0": {"model_ratio": 0.5, "completion_ratio": 2},
		"wan2.7-t2v":     {"model_ratio": 2, "completion_ratio": 1},
		"pricey-image":   {"model_ratio": 0.5, "completion_ratio": 2, "model_price": 0.02},
		"pricey-video":   {"model_ratio": 2, "completion_ratio": 1, "model_price": 0.05},
	})

	image, ok := probePromptBudget(UpstreamProbeConfig{Model: "qwen-image-2.0", Depth: UpstreamDepthFull}, "hi", 16)
	require.True(t, ok)
	assert.Equal(t, 16, image)

	video, ok := probePromptBudget(UpstreamProbeConfig{Model: "wan2.7-t2v", Depth: UpstreamDepthFull}, "hi", 16)
	require.True(t, ok)
	assert.Equal(t, 16, video)

	_, ok = probePromptBudget(UpstreamProbeConfig{Model: "pricey-image", Depth: UpstreamDepthStandard}, "hi", 16)
	assert.False(t, ok, "图片单次调用价超过 0.01 美元上限时必须拒绝")

	_, ok = probePromptBudget(UpstreamProbeConfig{Model: "pricey-video", Depth: UpstreamDepthStandard}, "hi", 16)
	assert.True(t, ok, "视频单次调用价在 0.1 美元上限内应放行")
}

func TestUpstreamChatEnforcesDynamicBudgetBeforeSending(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"expensive": {"model_ratio": 15, "completion_ratio": 4},
	})

	var mu sync.Mutex
	budgets := make([]int, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body probeChatBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode probe request: %v", err)
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		mu.Lock()
		budgets = append(budgets, body.MaxTokens)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"391"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3}}`))
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL + "/v1", APIKey: "sk-test", Model: "expensive",
		Protocol: UpstreamProtocolOpenAI, Depth: UpstreamDepthStandard, Timeout: 5 * time.Second,
	}
	_, err := upstreamChat(context.Background(), cfg, "hi", 128, false)
	require.NoError(t, err)

	_, err = upstreamChat(context.Background(), cfg, strings.Repeat("hello ", 100), 128, false)
	require.ErrorContains(t, err, "probe cost cap exceeded")

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, budgets, 1, "超限探针不得产生任何上游请求")
	assert.LessOrEqual(t, budgets[0], 2)
}

// Unknown price must never be treated as cheap, and paid probes must be
// fail-closed without an explicit cost authorization. With an authorization,
// the budget collapses to the strict minimum.
func TestProbePromptBudgetFailsClosedOnUnknownPrice(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{})

	// Governance mode: an authorization envelope that does not allow unknown
	// prices refuses every paid probe regardless of modality.
	noUnknown := &ProbeCostAuthorization{
		AllowUnknownPrice: false, PerRequestBudgetUSD: 1, ModelBudgetUSD: 1,
		ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1,
	}
	for _, model := range []string{"never-seen-text", "mystery-image", "mystery-video", "mystery-tts"} {
		budget, ok := probePromptBudget(UpstreamProbeConfig{Model: model, Depth: UpstreamDepthStandard, CostAuthorization: noUnknown}, "hi", 256)
		require.False(t, ok, "governed probe without unknown-price grant must be refused: %s", model)
		require.Zero(t, budget)
	}

	// Explicit authorization permits only the strict minimal budget.
	auth := &ProbeCostAuthorization{
		AllowUnknownPrice: true, PerRequestBudgetUSD: 1, ModelBudgetUSD: 1,
		ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1,
	}
	text, ok := probePromptBudget(UpstreamProbeConfig{Model: "never-seen-text", Depth: UpstreamDepthStandard, CostAuthorization: auth}, "hi", 256)
	require.True(t, ok, "authorized text probe stays possible")
	assert.Equal(t, probeUnknownPriceOutputBudget, text, "unknown price must collapse to the strict budget")
	assert.Less(t, text, 256, "the caller's large budget must not survive an unknown price")

	// Unknown per-call task prices cannot be bounded by max_tokens, even
	// when the operator explicitly authorizes unknown-price text probes.
	for _, model := range []string{"mystery-image", "mystery-video", "mystery-tts"} {
		budget, allowed := probePromptBudget(UpstreamProbeConfig{Model: model, Depth: UpstreamDepthStandard, CostAuthorization: auth}, "hi", 16)
		require.False(t, allowed, "unknown task price must fail closed: %s", model)
		require.Zero(t, budget)
	}
	for _, upstreamModel := range []string{"dall-e-mystery", "veo-mystery", "tts-mystery"} {
		budget, allowed := probePromptBudget(UpstreamProbeConfig{Model: "friendly-alias", UpstreamModel: upstreamModel, Depth: UpstreamDepthStandard, CostAuthorization: auth}, "hi", 16)
		require.False(t, allowed, "unknown upstream task price must fail closed behind alias: %s", upstreamModel)
		require.Zero(t, budget)
	}
}


func TestPartialProbeBudgetDoesNotExpandToLegacyDefault(t *testing.T) {
	task := &model.UpstreamMonitorTask{
		ProbePerModelBudgetUSD: 0.001,
		ProbeChannelBudgetUSD:  0.002,
		ProbeTaskBudgetUSD:     0.003,
		ProbeDailyBudgetUSD:    0.004,
	}
	auth := probeAuthorizationForTask(task)
	require.NotNil(t, auth)
	assert.Zero(t, auth.PerRequestBudgetUSD,
		"an explicitly partial budget must not be replaced with the legacy default")
	assert.InDelta(t, 0.001, auth.PerModelBudgetUSD, 1e-12)
	assert.InDelta(t, 0.002, auth.ChannelBudgetUSD, 1e-12)
	assert.InDelta(t, 0.003, auth.TaskBudgetUSD, 1e-12)
	assert.InDelta(t, 0.004, auth.DailyBudgetUSD, 1e-12)
	assert.False(t, authorizationBudgetsRemaining(auth),
		"missing per-request authorization must remain exhausted/fail-closed")
}

func TestModelAuthorizationForProbeMaterializesConfiguredPerModelBudget(t *testing.T) {
	base := &ProbeCostAuthorization{
		AllowUnknownPrice: true, PerRequestBudgetUSD: 0.01,
		PerModelBudgetUSD: 0.02, ChannelBudgetUSD: 0.03,
		TaskBudgetUSD: 0.04, DailyBudgetUSD: 0.05,
		EstimatedReferenceUSD: 0.006, ActualPurchaseUSD: 0.007,
	}
	got := modelAuthorizationForProbe(base, "model-a", 1)
	require.NotNil(t, got)
	assert.InDelta(t, 0.02, got.ModelBudgetUSD, 1e-12,
		"the persisted per-model budget must reach the effective paid-probe gate")
	assert.True(t, authorizationBudgetsRemaining(got))
	assert.Zero(t, got.EstimatedReferenceUSD)
	assert.Zero(t, got.ActualPurchaseUSD)

	multi := modelAuthorizationForProbe(base, "model-b", 2)
	require.NotNil(t, multi)
	assert.InDelta(t, 0.02, multi.ModelBudgetUSD, 1e-12,
		"the per-model ceiling is not divided by model count")
	assert.InDelta(t, 0.015, multi.ChannelBudgetUSD, 1e-12)
	assert.InDelta(t, 0.02, multi.TaskBudgetUSD, 1e-12)
	assert.InDelta(t, 0.025, multi.DailyBudgetUSD, 1e-12)
	assert.InDelta(t, 0.03, base.ChannelBudgetUSD, 1e-12,
		"allocating a model must not mutate the shared task template")
	assert.InDelta(t, 0.006, base.EstimatedReferenceUSD, 1e-12,
		"per-model accumulators must not reset the task template")
}

func TestLegacyMonitorTaskDoesNotImplicitlyAuthorizeUnknownPrice(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{})
	task := &model.UpstreamMonitorTask{}
	auth := probeAuthorizationForTask(task)
	require.NotNil(t, auth)
	assert.False(t, auth.AllowUnknownPrice,
		"legacy zero-budget tasks must not gain unknown-price permission implicitly")
	require.Positive(t, auth.PerRequestBudgetUSD,
		"the legacy compatibility envelope remains bounded for known-price probes")
	budget, allowed := probePromptBudget(UpstreamProbeConfig{
		Model: "never-seen-text", Depth: UpstreamDepthStandard, CostAuthorization: auth,
	}, "hi", 64)
	assert.False(t, allowed, "unknown-price paid probes require explicit task authorization")
	assert.Zero(t, budget)
	task.AllowUnknownPricePaidProbe = true
	authorized := probeAuthorizationForTask(task)
	require.True(t, authorized.AllowUnknownPrice,
		"the explicit task setting must remain the only way to grant unknown-price probes")
}

func TestNegativeMonitorProbeBudgetFailsClosed(t *testing.T) {
	task := &model.UpstreamMonitorTask{ProbePerRequestBudgetUSD: -0.001}
	auth := probeAuthorizationForTask(task)
	require.NotNil(t, auth)
	assert.False(t, auth.AllowUnknownPrice)
	assert.False(t, authorizationBudgetsRemaining(auth),
		"negative persisted budgets must never trigger legacy default authorization")
}

func TestMonitorProbeReferenceCandidatesNormalizeAliases(t *testing.T) {
	candidates := monitorProbeReferenceCandidates("cmaas-qwen3.8-flash-2026-04-25")
	assert.Contains(t, candidates, "cmaas-qwen3.8-flash-2026-04-25")
	assert.Contains(t, candidates, "qwen3.8-flash")
}
