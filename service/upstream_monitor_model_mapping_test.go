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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 回归（2026-12-02）：内部渠道用「销售别名 -> 上游真实模型名」映射。监控
// 探针只发送别名时，SiliconFlow 返回 400 Model does not exist（整渠道 0 分），
// Groq 返回 404 被误判为「非 chat 模型」（51 分）。修复要求渠道解析保留
// 映射，并把真实名只用于直连上游腿；经 Uter 的计费腿仍用销售别名。
func TestParseChannelModelMappingForMonitor(t *testing.T) {
	mapping := parseChannelModelMapping(`{"sf-qwen3-8b":"Qwen/Qwen3-8B","groq-gpt-oss-120b":"openai/gpt-oss-120b"}`)
	assert.Equal(t, "Qwen/Qwen3-8B", mapping["sf-qwen3-8b"])
	assert.Equal(t, "openai/gpt-oss-120b", mapping["groq-gpt-oss-120b"])
	assert.Empty(t, parseChannelModelMapping(""), "无映射时必须返回空表")
	assert.Empty(t, parseChannelModelMapping("not-json"), "坏映射必须 fail-closed")
}

// 直连上游：请求体必须是上游真实模型名；模型列表广告判定也按真实名。
func TestRunUpstreamMonitor_UsesUpstreamModelNameForDirectProbe(t *testing.T) {
	var seenModels []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"Qwen/Qwen3-8B"}]}`))
		case "/v1/chat/completions":
			var request struct {
				Model string `json:"model"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
			seenModels = append(seenModels, request.Model)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"391"},"finish_reason":"stop"}],"usage":{"prompt_tokens":12,"completion_tokens":2,"total_tokens":14}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	result := RunUpstreamMonitor(context.Background(), UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: "sk-test", Model: "sf-qwen3-8b",
		UpstreamModel: "Qwen/Qwen3-8B",
		Protocol:      UpstreamProtocolOpenAI, Depth: UpstreamDepthQuick,
		Timeout: 5 * time.Second,
	})
	require.NotEmpty(t, seenModels)
	for _, model := range seenModels {
		assert.Equal(t, "Qwen/Qwen3-8B", model, "直连上游必须使用真实模型名，不得使用销售别名")
	}
	assert.True(t, result.Metrics.ModelAdvertised)
	assert.NotContains(t, result.HardGates, "upstream_unreachable")
	assert.NotEqual(t, UpstreamVerdictFail, result.Verdict)
}

// 非 chat 模型（embedding/image/video/audio）被正确识别后，旧的连通性评分
// 把「模型类型不匹配 400」当成鉴权失败、可用性固定给 70，导致健康模型只有
// 51 分并判临界。修复后：鉴权成功的 400 计满分、可用性复用 chat 模型同一
// 评分入口，健康非 chat 模型应达到通过线。
func TestNonChatModelWithoutHardGateReachesPass(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"sf-bge-m3"}]}`))
		case "/v1/chat/completions":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":20012,"message":"Model does not exist."}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	result := RunUpstreamMonitor(context.Background(), UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: "sk-test", Model: "sf-bge-m3",
		Protocol: UpstreamProtocolOpenAI, Depth: UpstreamDepthStandard,
		Timeout: 5 * time.Second,
	})
	assert.Empty(t, result.HardGates)
	assert.True(t, result.Metrics.ModelsEndpointOK)
	assert.GreaterOrEqual(t, result.Score, 80,
		"a reachable, advertised non-chat model must reach the pass band")
	assert.Equal(t, UpstreamVerdictPass, result.Verdict,
		"a healthy non-chat model must not be held back by a chat-only scorer")
	dimensions := map[string]UpstreamDimension{}
	for _, dim := range result.Dimensions {
		dimensions[dim.Key] = dim
	}
	assert.Equal(t, 100, dimensions[DimensionConnectivity].Score,
		"a model-type 400 proves authentication succeeded, not failed")
	assert.Equal(t, 100, dimensions[DimensionAvailability].Score,
		"advertised non-chat models must use the same availability scorer as chat models")
}

// 非 chat 模型名不能替代鉴权证据：模型列表 401、chat 400 时，错误密钥也
// 可能返回 400。此时连通性不得按“鉴权通过”给分，健康 verdict 必须保持失败。
func TestNonChatModelWithoutModelListProofDoesNotPassAuth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			w.WriteHeader(http.StatusUnauthorized)
		case "/v1/chat/completions":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":20012,"message":"Model does not exist."}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	result := RunUpstreamMonitor(context.Background(), UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: "bad-key", Model: "sf-bge-m3",
		Protocol: UpstreamProtocolOpenAI, Depth: UpstreamDepthStandard,
		Timeout: 5 * time.Second,
	})
	assert.False(t, result.Metrics.ModelsEndpointOK)
	dimensions := map[string]UpstreamDimension{}
	for _, dim := range result.Dimensions {
		dimensions[dim.Key] = dim
	}
	assert.Equal(t, 0, dimensions[DimensionConnectivity].Score,
		"400 without model-list proof must not be counted as successful authentication")
	assert.NotEqual(t, UpstreamVerdictPass, result.Verdict)
}

// 「模型不存在」既不是渠道故障，也不等于「模型不支持 chat」。它说明
// 探针发送的模型名错误，必须 fail-closed 报硬失败，而不是跳过全部探针。
func TestNonChatModelRejectionDoesNotSwallowMissingModel(t *testing.T) {
	assert.False(t, isNonChatModelRejection("sf-qwen3-8b", http.StatusBadRequest,
		`upstream returned HTTP 400: {"code":20012,"message":"Model does not exist. Please check it carefully."}`))
	assert.False(t, isNonChatModelRejection("groq-gpt-oss-120b", http.StatusNotFound,
		`upstream returned HTTP 404: {"error":{"message":"The model does not exist"}}`))
	// 别名与真实名任一含非 chat 标记（如 sf-bge-m3 -> BAAI/bge-m3）都要跳过。
	assert.True(t, isNonChatModelRejection("sf-bge-m3", http.StatusBadRequest,
		`upstream returned HTTP 400: {"code":20012,"message":"Model does not exist."}`))
	assert.True(t, isNonChatModelRejection("BAAI/bge-m3", http.StatusBadRequest,
		`upstream returned HTTP 400: {"code":20012,"message":"Model does not exist."}`))
	// 真正的非 chat 模型（明确 endpoint 不存在 / 多模态 400）仍然必须跳过。
	assert.True(t, isNonChatModelRejection("m", http.StatusNotFound,
		`upstream returned HTTP 404: {"error":{"message":"Unknown request URL: POST /v1/chat/completions"}}`))
	assert.True(t, isNonChatModelRejection("wan2.7-image", http.StatusBadRequest,
		`upstream returned HTTP 400: {"code":"InvalidParameter","message":"Input should be a valid list"}`))
}
