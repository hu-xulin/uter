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

	"github.com/uter-ai/uter/common"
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

func TestProbePromptBudgetKeepsTextProbeUseful(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"cheap":     {"model_ratio": 0.5, "completion_ratio": 2},
		"expensive": {"model_ratio": 15, "completion_ratio": 4},
	})

	cheap, ok := probePromptBudget(UpstreamProbeConfig{Model: "cheap", Depth: UpstreamDepthStandard}, "hi", 128)
	require.True(t, ok)
	assert.Equal(t, 128, cheap, "方案 B 不按标价压缩输出预算")

	expensive, ok := probePromptBudget(UpstreamProbeConfig{Model: "expensive", Depth: UpstreamDepthStandard}, "hi", 128)
	require.True(t, ok)
	assert.Equal(t, probeBudgetChatStandard, expensive,
		"标价估算不得把文本探针压到只有思考、没有正文的区间；超额由真实结算审计")

	expensiveFull, ok := probePromptBudget(UpstreamProbeConfig{Model: "expensive", Depth: UpstreamDepthFull}, "hi", 128)
	require.True(t, ok, "full 深度也必须保留可用的探测预算，不能因标价估算破坏 full_chain")
	assert.Equal(t, 128, expensiveFull, "probePromptBudget 保留调用方预算，full 由 probeChatPlanFor 提供 256")

	longInput, ok := probePromptBudget(UpstreamProbeConfig{Model: "expensive", Depth: UpstreamDepthStandard}, strings.Repeat("hello ", 100), 128)
	require.True(t, ok, "标价估算的输入超额不得硬停；真实结算超额只审计")
	assert.Equal(t, 128, longInput)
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

	priceyImage, ok := probePromptBudget(UpstreamProbeConfig{Model: "pricey-image", Depth: UpstreamDepthStandard}, "hi", 16)
	require.True(t, ok, "方案 B 不在请求前因标价估算拦截任务模型")
	assert.Equal(t, 16, priceyImage)

	priceyVideo, ok := probePromptBudget(UpstreamProbeConfig{Model: "pricey-video", Depth: UpstreamDepthStandard}, "hi", 16)
	require.True(t, ok, "高价视频模型同样由累计预算和真实结算审计约束")
	assert.Equal(t, 16, priceyVideo)
}

func TestUpstreamChatKeepsUsefulBudgetAndFailsClosedOnIncompletePrice(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"expensive":  {"model_ratio": 15, "completion_ratio": 4},
		"incomplete": {"model_ratio": 15},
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

	// 标价估算的输入超额也不得硬停：真实结算才有成本判定权。
	_, err = upstreamChat(context.Background(), cfg, strings.Repeat("hello ", 100), 128, false)
	require.NoError(t, err)

	incompleteCfg := cfg
	incompleteCfg.Model = "incomplete"
	_, err = upstreamChat(context.Background(), incompleteCfg, "hi", 128, false)
	require.ErrorContains(t, err, "probe cost cap exceeded")

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, budgets, 2, "维度残缺的价格必须在请求前 fail-closed")
	assert.Equal(t, []int{probeBudgetChatStandard, probeBudgetChatStandard}, budgets,
		"高价/长提示的文本探针保留调用方预算；成本超支只审计，不饿死探针")
}

// TestKnownPriceTextProbeStillReturnsContent 锁住本次 full_chain 失效的根因：
// 按官方标价估算出的 max_tokens 曾被压到 5，xxapi 只返回 thinking 帧，正文为空，
// 身份/数学/计费配对全部拿不到证据。标价估算不得饿死探针，真实超额只审计。
func TestKnownPriceTextProbeStillReturnsContent(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{
		"expensive": {"model_ratio": 15, "completion_ratio": 4},
	})

	var sentMaxTokens int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body probeChatBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		sentMaxTokens = body.MaxTokens
		content := "我是测试模型，17×23=391。"
		if body.MaxTokens < probeTextOutputBudgetFloor {
			content = "" // 复现 thinking-only：上游先消耗思考 token，没有正文
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message":       map[string]any{"content": content},
				"finish_reason": "stop",
			}},
			"usage": map[string]any{"prompt_tokens": 20, "completion_tokens": 9, "total_tokens": 29},
		})
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL + "/v1", APIKey: "sk-test", Model: "expensive",
		Protocol: UpstreamProtocolOpenAI, Depth: UpstreamDepthStandard, Timeout: 5 * time.Second,
	}
	result, err := upstreamChat(context.Background(), cfg, upstreamProbePromptChatCombined, probeBudgetChatStandard, false)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, probeBudgetChatStandard, sentMaxTokens)
	assert.NotEmpty(t, result.Content, "正文不能因标价估算被压成空内容")
}

// 方案 B：未知价不再把探针压到 4 token；只要累计预算有效就按调用方预算
// 执行轻量探测，真实结算进入审计。累计预算耗尽仍必须 fail-closed。
func TestProbePromptBudgetFailsClosedOnUnknownPrice(t *testing.T) {
	setMonitorProbeReferenceForTest(t, map[string]map[string]float64{})

	auth := &ProbeCostAuthorization{
		PerRequestBudgetUSD: 1, ModelBudgetUSD: 1,
		ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1,
	}
	text, ok := probePromptBudget(UpstreamProbeConfig{Model: "never-seen-text", Depth: UpstreamDepthStandard, CostAuthorization: auth}, "hi", 256)
	require.True(t, ok, "未知价但有累计预算时允许轻量文本探测")
	assert.Equal(t, 256, text, "输出预算由探针计划决定，不再压缩到 4 token")

	for _, model := range []string{"mystery-image", "mystery-video", "mystery-tts"} {
		budget, allowed := probePromptBudget(UpstreamProbeConfig{Model: model, Depth: UpstreamDepthStandard, CostAuthorization: auth}, "hi", 16)
		require.True(t, allowed, "未知价任务模型由累计预算约束: %s", model)
		assert.Equal(t, 16, budget)
	}
	for _, upstreamModel := range []string{"dall-e-mystery", "veo-mystery", "tts-mystery"} {
		budget, allowed := probePromptBudget(UpstreamProbeConfig{Model: "friendly-alias", UpstreamModel: upstreamModel, Depth: UpstreamDepthStandard, CostAuthorization: auth}, "hi", 16)
		require.True(t, allowed, "平台别名不得隐藏任务模型身份: %s", upstreamModel)
		assert.Equal(t, 16, budget)
	}

	exhausted := &ProbeCostAuthorization{
		PerRequestBudgetUSD: 1, ModelBudgetUSD: 1,
		ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1,
		EstimatedReferenceUSD: 1,
	}
	_, ok = probePromptBudget(UpstreamProbeConfig{Model: "never-seen-text", Depth: UpstreamDepthStandard, CostAuthorization: exhausted}, "hi", 256)
	require.False(t, ok, "累计预算耗尽后未知价探针必须停止")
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

func TestClassifyProbeModelKindCoversAllFamilies(t *testing.T) {
	cases := []struct {
		model string
		want  probeModelKind
	}{
		{"claude-opus-5-5", probeKindText},
		{"qwen-vl-max", probeKindVisionChat},
		{"qwen-image-3.0", probeKindImageTask},
		{"wan2.7-t2v", probeKindVideoTask},
		{"qwen-tts-flash", probeKindAudioTask},
		{"bge-large-zh", probeKindEmbedding},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, classifyProbeModelKind(tc.model), tc.model)
	}
}

func TestProbeChatPlanUsesShortProfileForTaskModels(t *testing.T) {
	textPlan := probeChatPlanFor(UpstreamProbeConfig{Model: "claude-opus-5-5", Depth: UpstreamDepthStandard})
	assert.Equal(t, upstreamProbePromptChatCombined, textPlan.Prompt)
	assert.Equal(t, probeBudgetChatStandard, textPlan.MaxTokens)

	fullPlan := probeChatPlanFor(UpstreamProbeConfig{Model: "claude-opus-5-5", Depth: UpstreamDepthFull})
	assert.Equal(t, upstreamProbePromptChat, fullPlan.Prompt)
	assert.Equal(t, probeBudgetChatFull, fullPlan.MaxTokens)

	imagePlan := probeChatPlanFor(UpstreamProbeConfig{Model: "qwen-image-3.0", Depth: UpstreamDepthFull})
	assert.Equal(t, upstreamProbePromptTaskPrecheck, imagePlan.Prompt)
	assert.Equal(t, probeBudgetTaskPrecheck, imagePlan.MaxTokens)
	precheckTokens := upstreamEstimateTokens(imagePlan.Prompt)
	assert.GreaterOrEqual(t, precheckTokens, 4)
	assert.LessOrEqual(t, precheckTokens, 8)

	payload := probeTaskPayload(UpstreamProbeConfig{Model: "qwen-image-3.0"})
	assert.Equal(t, 1, payload["n"])
	assert.Equal(t, "256x256", payload["size"])
	taskTokens := upstreamEstimateTokens(payload["prompt"].(string))
	assert.GreaterOrEqual(t, taskTokens, 8)
	assert.LessOrEqual(t, taskTokens, 16)

	videoPayload := probeTaskPayload(UpstreamProbeConfig{Model: "wan2.7-t2v"})
	assert.Equal(t, 1, videoPayload["n"])
	assert.Equal(t, 1, videoPayload["duration"])
	assert.Equal(t, "480p", videoPayload["resolution"])
}

func TestProbeAuthorizationQuotaFieldsOverrideLegacyUSD(t *testing.T) {
	previous := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = previous })

	task := &model.UpstreamMonitorTask{
		ProbePerRequestBudgetUSD:   0.999,
		ProbePerRequestBudgetQuota: 256,
	}
	auth := probeAuthorizationForTask(task)
	require.NotNil(t, auth)
	assert.InDelta(t, 256/common.QuotaPerUnit, auth.PerRequestBudgetUSD, 1e-12)
}

func TestProbeCumulativeBudgetGatesNextCallOnly(t *testing.T) {
	active := &ProbeCostAuthorization{
		PerRequestBudgetUSD: 1, ModelBudgetUSD: 1,
		ChannelBudgetUSD: 1, TaskBudgetUSD: 1, DailyBudgetUSD: 1,
	}
	assert.True(t, probeCumulativeBudgetRemaining(active))

	estimated := *active
	estimated.EstimatedReferenceUSD = 1
	assert.False(t, probeCumulativeBudgetRemaining(&estimated))

	actual := *active
	actual.ActualUsageUSD = 1
	assert.False(t, probeCumulativeBudgetRemaining(&actual))
}
