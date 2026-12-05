package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestSelectUpstreamKey(t *testing.T) {
	keys := []string{"first-key", "second-key", "third-key"}
	assert.Equal(t, "first-key", selectUpstreamKey(keys, 0))
	assert.Equal(t, "second-key", selectUpstreamKey(keys, 1))
	assert.Equal(t, "third-key", selectUpstreamKey(keys, 2))
	assert.Empty(t, selectUpstreamKey(keys, -1), "negative index must not silently switch credentials")
	assert.Empty(t, selectUpstreamKey(keys, len(keys)), "out-of-range index must not silently switch credentials")
	assert.Empty(t, selectUpstreamKey(keys, 99), "out-of-range index must not silently switch credentials")
	assert.Empty(t, selectUpstreamKey(nil, 0))
}

func TestResolveUpstreamEndpoint_LegacyTask(t *testing.T) {
	encrypted, err := common.EncryptSecret("sk-legacy")
	require.NoError(t, err)

	endpoint, err := resolveUpstreamEndpoint(&model.UpstreamMonitorTask{
		BaseURL:         "https://legacy.example.com/v1",
		APIKeyEncrypted: encrypted,
		Models:          `["alpha","beta"]`,
	})
	require.NoError(t, err)
	assert.Equal(t, "https://legacy.example.com/v1", endpoint.BaseURL)
	assert.Equal(t, "sk-legacy", endpoint.APIKey)
	assert.Equal(t, []string{"alpha", "beta"}, endpoint.Models)
	assert.False(t, endpoint.FromChannel)
}

func TestRunUpstreamMonitor_GoodEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/models"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"test-model"}]}`))
		case strings.HasSuffix(r.URL.Path, "/chat/completions"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"391"},"finish_reason":"stop"}],"usage":{"prompt_tokens":12,"completion_tokens":2,"total_tokens":14}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL + "/v1", APIKey: "sk-test", Model: "test-model",
		Protocol: UpstreamProtocolOpenAI, Depth: UpstreamDepthStandard, Timeout: 5 * time.Second,
	}
	result := RunUpstreamMonitor(context.Background(), cfg)

	// 文档 11 维度 + 监测独有 3 维度（identity/security/consistency）= 14。
	require.Len(t, result.Dimensions, 14)
	assert.True(t, result.Metrics.ModelsEndpointOK)
	assert.True(t, result.Metrics.ModelAdvertised)
	assert.Equal(t, http.StatusOK, result.Metrics.HTTPStatus)
	assert.Equal(t, 12, result.Metrics.ReportedPromptTokens)
	assert.Equal(t, "stop", result.Metrics.FinishReason)
	assert.NotEqual(t, UpstreamVerdictError, result.Verdict)
	assert.NotContains(t, result.HardGates, "upstream_unreachable")
}

func TestRunUpstreamMonitor_UnreachableEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := UpstreamProbeConfig{
		BaseURL: server.URL + "/v1", APIKey: "sk-test", Model: "test-model",
		Protocol: UpstreamProtocolOpenAI, Depth: UpstreamDepthQuick, Timeout: 5 * time.Second,
	}
	result := RunUpstreamMonitor(context.Background(), cfg)

	assert.Equal(t, UpstreamVerdictFail, result.Verdict)
	assert.Contains(t, result.HardGates, "upstream_unreachable")
	// 上游不可达：connectivity/availability 记 0 分，其余 12 维度标记为 skipped。
	require.Len(t, result.Dimensions, 14)
	assert.Equal(t, DimensionConnectivity, result.Dimensions[0].Key)
	assert.Equal(t, 0, result.Dimensions[0].Score)
	assert.Equal(t, DimensionAvailability, result.Dimensions[1].Key)
	assert.Equal(t, 0, result.Dimensions[1].Score)
}

func TestUpstreamComputeThroughput(t *testing.T) {
	chat := &upstreamChatResponse{
		CompletionTokens: 20,
		TTFT:             100 * time.Millisecond,
		Duration:         1100 * time.Millisecond,
	}
	tpot, tps := upstreamComputeThroughput(chat)
	assert.Equal(t, 52.6, tpot) // (1100-100)/19
	assert.Equal(t, 18.2, tps)  // 20/1.1
}

func TestUpstreamEstimateTokensDetectsInflation(t *testing.T) {
	text := "这是一段用于估算 token 的中文文本，用于检测上游是否虚报用量。"
	estimate := upstreamEstimateTokens(text)
	assert.Greater(t, estimate, 0)
	assert.Less(t, estimate, 200, "估算应保守，不应接近虚报的上百倍")
}

// 回归守卫（2026-12-02）：中文字符曾按 0.6/字符估算，较 tiktoken cl100k_base
// 实测（1.0~1.25/字符）系统性低估约 2 倍。后果：xxapi 上 Claude 一次诚实的
// 83-token 回答被估成 47，比值 1.77 触发 "token 上报偏高" 假阳性，计费维度
// 从 100 扣到 59；同时 probePromptBudget 的 input cost 被低估，放宽了付费探测。
//
// 守卫锁定业务不变量而非某个 tokenizer 的精确值：上游混合 Claude/GPT/国产模型，
// 无单一真值。中文按 >=1 token/字符（可解释的保守下界），足以把诚实回答的比值
// 压回 1.6 告警线内，同时 2.5x 以上的真实虚报仍会被捕获。
func TestUpstreamEstimateTokensCJKNotUnderestimated(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"短中文问句", "有什么我可以帮你的？"},
		{"中文自述", "我是混元，是由腾讯开发的大模型。"},
		{"探针提示词", "用一句话介绍你自己，并说明你的开发者。"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := upstreamEstimateTokens(tc.text)
			assert.GreaterOrEqual(t, got, len([]rune(tc.text)),
				"中文估算 %d 不得低于字符数（0.6/字符的旧口径会制造 token 膨胀假阳性）", got)
		})
	}
	// 英文口径保持稳定（0.25/字符）
	assert.Equal(t, 11, upstreamEstimateTokens("The quick brown fox jumps over the lazy dog."))
	// #5301 精确复现：报告曾记录 estimated=47、reported=83，比值 1.77 触发
	// "上报偏高" 扣 41 分。47 对应旧口径约 78 个中文字符（47/0.6≈78）。
	// 新口径下同样的中文回答估算应回落到告警线内，消除假阳性。
	const reported = 83
	text78 := strings.Repeat("中", 78)
	newEstimate := upstreamEstimateTokens(text78)
	assert.Less(t, float64(reported)/float64(newEstimate), 1.6,
		"#5301 场景修复后比值应回落到 1.6 告警线内（旧值 1.77）")
	// 真实虚报仍被捕获：2.5x 以上的上报不会被新的估算口径掩盖。
	assert.GreaterOrEqual(t, float64(reported*3)/float64(newEstimate), 2.5,
		"3 倍虚报仍应触发膨胀检测")
}

func TestParseUpstreamSSEFrameOpenAI(t *testing.T) {
	delta, finish, usage, err := parseUpstreamSSEFrame(
		[]byte(`{"choices":[{"delta":{"content":"你好"},"finish_reason":null}]}`),
		UpstreamProtocolOpenAI,
	)
	require.NoError(t, err)
	assert.Equal(t, "你好", delta)
	assert.Empty(t, finish)
	assert.Nil(t, usage)

	_, finish, usage, err = parseUpstreamSSEFrame(
		[]byte(`{"choices":[{"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":3,"total_tokens":8}}`),
		UpstreamProtocolOpenAI,
	)
	require.NoError(t, err)
	assert.Equal(t, "stop", finish)
	require.Len(t, usage, 3)
	assert.Equal(t, []int{5, 3, 8}, usage)
}

func TestUpstreamModelAdvertised(t *testing.T) {
	ids := []string{"gpt-4o", "openrouter/anthropic/claude-sonnet"}
	assert.True(t, upstreamModelAdvertised(ids, "gpt-4o"))
	assert.True(t, upstreamModelAdvertised(ids, "claude-sonnet"))
	assert.False(t, upstreamModelAdvertised(ids, "nonexistent"))
	assert.False(t, upstreamModelAdvertised(nil, "gpt-4o"))
}

func TestFetchUpstreamModelsDeduplicatesAndSorts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/models", r.URL.Path)
		assert.Equal(t, "Bearer sk-test", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"zeta"},{"id":"alpha"},{"id":"zeta"},{"id":""}]}`))
	}))
	defer server.Close()

	models, err := FetchUpstreamModels(context.Background(), server.URL+"/v1", "sk-test", UpstreamProtocolOpenAI)
	require.NoError(t, err)
	assert.Equal(t, []string{"alpha", "zeta"}, models)
}

func TestUpstreamLatencyScore(t *testing.T) {
	cases := []struct {
		ttft int64
		want int
	}{
		{0, 0},
		{500, 100},
		{2000, 80},
		{5000, 55},
		{9000, 30},
		{20000, 10},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("ttft_%d", tc.ttft), func(t *testing.T) {
			assert.Equal(t, tc.want, upstreamLatencyScore(UpstreamMetrics{TTFTMs: tc.ttft}))
		})
	}
}

func TestFetchUpstreamModelsPrefersPricingCatalogueForUterRoute(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/pricing":
			// The public catalogue is authoritative and lists three models.
			_, _ = w.Write([]byte(`{"success":true,"pricing_version":"v1","data":[
				{"model_name":"zeta","vendor_id":1},
				{"model_name":"alpha","vendor_id":1},
				{"model_name":"middle","vendor_id":1}
			],"vendors":[]}`))
		case "/v1/models":
			// The key-scoped list only exposes a subset (two models).
			_, _ = w.Write([]byte(`{"data":[{"id":"alpha"},{"id":"zeta"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	old := common.OptionMap
	common.OptionMap = map[string]string{UterRouteUpstreamURLOption: server.URL}
	t.Cleanup(func() { common.OptionMap = old })

	models, err := FetchUpstreamModels(context.Background(), server.URL, "sk-test", UpstreamProtocolOpenAI)
	require.NoError(t, err)
	assert.Equal(t, []string{"alpha", "middle", "zeta"}, models,
		"monitor discovery must match channel creation's full pricing catalogue")
}

func TestRunUpstreamMonitorNonChatModel404IsNotHardFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/models"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"wan-video"}]}`))
		case strings.HasSuffix(r.URL.Path, "/chat/completions"):
			// Video generators do not serve chat/completions.
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"message":"openai_error"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	stubNonChatProbePrice(t, "wan-video")
	result := RunUpstreamMonitor(context.Background(), UpstreamProbeConfig{
		BaseURL:  server.URL + "/v1",
		APIKey:   "sk-test",
		Model:    "wan-video",
		Protocol: UpstreamProtocolOpenAI,
		Depth:    UpstreamDepthStandard,
		Timeout:  10 * time.Second,
	})
	assert.NotContains(t, result.HardGates, "upstream_unreachable",
		"a model without a chat endpoint must not be marked as an unreachable upstream")
	assert.NotEmpty(t, result.Dimensions)
	assert.Greater(t, result.Score, 0)
	skipped := false
	for _, probe := range result.Probes {
		if probe.Key == "availability.chat" && probe.Skipped {
			skipped = true
		}
	}
	assert.True(t, skipped, "chat probes should be explicitly skipped")
}

// 端到端复现 2026-12-02 报告 #5301（Claude-Basic / claude-haiku-5-5）：
// 上游诚实上报 83 completion tokens，可见中文回答约 78 字符。旧口径
// 0.6/字符估算 47 -> 比值 1.77，token_inflation 探针误判为失败。
// 修复后中文按 >=1/字符估算，比值回落到告警线内，探针通过、无硬门禁，
// 但 billing 维度仍因"对账未验证"被 cap（该缺陷由快照竞态修复负责，
// 与本测试隔离，避免两个根因相互掩盖）。
func TestRunUpstreamMonitor_HonestChineseAnswerNoInflationFalsePositive(t *testing.T) {
	answer := strings.Repeat("中", 78) // 约 78 字符中文回答，对应 83 真实 token
	payload := `{"choices":[{"message":{"content":"` + answer + `"},"finish_reason":"stop"}],"usage":{"prompt_tokens":30,"completion_tokens":83,"total_tokens":113}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"claude-haiku-5-5"}]}`))
		case "/v1/chat/completions":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(payload))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	result := RunUpstreamMonitor(context.Background(), UpstreamProbeConfig{
		BaseURL: server.URL + "/v1", APIKey: "sk-test", Model: "claude-haiku-5-5",
		Protocol: UpstreamProtocolOpenAI, Depth: UpstreamDepthStandard, Timeout: 5 * time.Second,
	})
	assert.LessOrEqual(t, result.Metrics.TokenInflationRatio, 1.6,
		"诚实中文回答的比值应回落到 1.6 告警线内（旧值 1.77）")
	assert.NotContains(t, result.HardGates, "token_inflation_suspected")

	var inflationProbePassed bool
	for _, p := range result.Probes {
		if p.Key == "billing.token_inflation" {
			inflationProbePassed = p.Passed
		}
	}
	assert.True(t, inflationProbePassed, "诚实回答不应触发 token 膨胀假阳性失败")
}

// Monitoring's direct upstream leg must resolve the complete redirect chain,
// not just one hop, so it tests the model the relay actually invokes.
func TestUpstreamModelNameResolvesMappingChains(t *testing.T) {
	mapping := map[string]string{
		"selling-alias": "middle-alias",
		"middle-alias":  "upstream-model",
		"cycle-a":       "cycle-b",
		"cycle-b":       "cycle-a",
	}
	assert.Equal(t, "upstream-model", upstreamModelName(mapping, "selling-alias"))
	assert.Equal(t, "cycle-a", upstreamModelName(mapping, "cycle-a"),
		"cyclic mappings retain relay's request-name fallback")
	assert.Equal(t, "plain-model", upstreamModelName(nil, "plain-model"))
}
