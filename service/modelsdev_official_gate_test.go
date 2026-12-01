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

	"github.com/stretchr/testify/require"
)

// 官方价格准入 gated 解析器测试：覆盖任务第三章 B 组对抗场景。
// 核心契约：只有「身份=OFFICIAL_PROVIDER 且为该模型家族原厂」的记录才有资格
// 进入官方价候选；第三方/云托管/名称相似/未知来源一律拒绝；无合格官方来源
// 返回 OFFICIAL_PROVIDER_NOT_FOUND，绝不用第三方价格回填。

func TestModelsDevGate_AcceptsOfficialVendorWithFullDimensions(t *testing.T) {
	doc := `{
	  "anthropic": {"doc":"https://docs.anthropic.com","models":{
	    "claude-haiku-4-5":{"cost":{"input":1,"output":5,"cache_read":0.1,"cache_write":1.25}}
	  }},
	  "teapot-router": {"doc":"https://teapot-router.com","models":{
	    "claude-haiku-4-5":{"cost":{"input":0.35,"output":1.75}}
	  }}
	}`
	out, err := parseModelsDevOfficialGated(doc)
	require.NoError(t, err)
	// 原厂 $1 → model_ratio 0.5；转售商 $0.35 不得胜出。
	require.InDelta(t, 0.5, out["claude-haiku-4-5"]["model_ratio"], 1e-9)
	require.InDelta(t, 5.0, out["claude-haiku-4-5"]["completion_ratio"], 1e-9)
	require.InDelta(t, 0.1, out["claude-haiku-4-5"]["cache_ratio"], 1e-9)
	require.InDelta(t, 1.25, out["claude-haiku-4-5"]["create_cache_ratio"], 1e-9)
}

func TestModelsDevGate_ResellerLowerPriceNeverWins(t *testing.T) {
	doc := `{
	  "openai": {"doc":"https://platform.openai.com","models":{"gpt-6":{"cost":{"input":2,"output":10}}}},
	  "korouter": {"doc":"https://korouter.com","models":{"gpt-6":{"cost":{"input":0.5,"output":2.5}}}}
	}`
	out, err := parseModelsDevOfficialGated(doc)
	require.NoError(t, err)
	require.InDelta(t, 1.0, out["gpt-6"]["model_ratio"], 1e-9)
}

func TestModelsDevGate_NameSimilarityIsNotOfficial(t *testing.T) {
	// provider 名称含厂商名但不在官方注册表 → UNKNOWN → 拒绝。
	doc := `{
	  "anthropic-via-x": {"models":{"claude-sonnet-9":{"cost":{"input":9,"output":9}}}}
	}`
	_, err := parseModelsDevOfficialGated(doc)
	require.ErrorIs(t, err, ErrOfficialProviderNotFound)
}

func TestModelsDevGate_CloudHostedRejected(t *testing.T) {
	// 云托管 provider 不得被当作模型原厂 API 价格。
	doc := `{
	  "azure": {"models":{"gpt-6":{"cost":{"input":1,"output":4}}}}
	}`
	_, err := parseModelsDevOfficialGated(doc)
	require.ErrorIs(t, err, ErrOfficialProviderNotFound)
}

func TestModelsDevGate_ResellerNeverBackfillsWhenNoOfficialProvider(t *testing.T) {
	// 无原厂时不允许回退最低价第三方，必须返回明确状态。
	doc := `{
	  "reseller-a":{"models":{"mystery-model":{"cost":{"input":2,"output":8}}}},
	  "reseller-b":{"models":{"mystery-model":{"cost":{"input":1,"output":4}}}}
	}`
	_, err := parseModelsDevOfficialGated(doc)
	require.ErrorIs(t, err, ErrOfficialProviderNotFound)
}

func TestModelsDevGate_ResellerRicherDimensionsNeverEnterOfficial(t *testing.T) {
	// 第三方字段更完整也不得进入官方价；官方缺维度则保留官方的缺维度结果。
	doc := `{
	  "google": {"doc":"https://ai.google.dev","models":{
	    "gemini-3-flash":{"cost":{"input":0.5,"output":3}}
	  }},
	  "kunavo": {"models":{
	    "gemini-3-flash":{"cost":{"input":0.05,"output":0.3,"cache_read":0.01,"cache_write":0.02}}
	  }}
	}`
	out, err := parseModelsDevOfficialGated(doc)
	require.NoError(t, err)
	require.InDelta(t, 0.25, out["gemini-3-flash"]["model_ratio"], 1e-9)
	_, hasCache := out["gemini-3-flash"]["cache_ratio"]
	require.False(t, hasCache, "第三方更完整的缓存维度不得拼接进官方价")
}

func TestModelsDevGate_InvalidOfficialPricesSkipped(t *testing.T) {
	doc := `{
	  "openai":{"models":{
	    "gpt-zero":{"cost":{"input":0,"output":10}},
	    "gpt-neg":{"cost":{"input":-1,"output":10}},
	    "gpt-nocost":{"cost":{}}
	  }}
	}`
	_, err := parseModelsDevOfficialGated(doc)
	require.ErrorIs(t, err, ErrOfficialProviderNotFound)
}

func TestModelsDevGate_MultipleOfficialProvidersDeterministic(t *testing.T) {
	// 同一模型多个官方 provider（zai/zhipu 均为 glm 原厂）时确定性取第一个，
	// 绝不用价格作为 tie-breaker（任务禁止「取最低价」）。
	// 排序后 zai < zhipu，故取 zai 的 $1 → ratio 0.5。
	doc := `{
	  "zhipu":{"models":{"glm-5":{"cost":{"input":0.5,"output":1}}}},
	  "zai":{"models":{"glm-5":{"cost":{"input":1,"output":2}}}}
	}`
	out, err := parseModelsDevOfficialGated(doc)
	require.NoError(t, err)
	require.InDelta(t, 0.5, out["glm-5"]["model_ratio"], 1e-9)
}

func TestOfficialProviderClassification_ExactHostEvidence(t *testing.T) {
	require.Equal(t, ProviderOfficial, ClassifyModelsDevProvider("anthropic", "https://docs.anthropic.com"))
	require.Equal(t, ProviderThirdPartyReseller, ClassifyModelsDevProvider("teapot-router", ""))
	require.Equal(t, ProviderCloudHosted, ClassifyModelsDevProvider("azure", ""))
	require.Equal(t, ProviderUnknown, ClassifyModelsDevProvider("anthropic-via-x", ""))
	// doc 域名与官方证据冲突时拒绝，防止同名伪装。
	require.Equal(t, ProviderUnknown, ClassifyModelsDevProvider("anthropic", "https://evil-anthropic.example.com"))
}

// TestAggregatedModelsDevFetchIsGated 锁定真实生产注册：aggregatedPricingSources
// 的 models.dev fetch 必须走 gated 解析。若并发会话把它改回 legacy（按品牌名
// 子串排序 + 最低价兜底），本测试会以「转售商价混入官方价」失败。
func TestAggregatedModelsDevFetchIsGated(t *testing.T) {
	fixture := `{
	  "anthropic": {"doc":"https://docs.anthropic.com","models":{
	    "claude-haiku-4-5":{"cost":{"input":1,"output":5}}
	  }},
	  "teapot-router": {"models":{
	    "claude-haiku-4-5":{"cost":{"input":0.35,"output":1.75}}
	  }}
	}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fixture))
	}))
	defer srv.Close()

	require.NotEmpty(t, aggregatedPricingSources)
	modelsDevSource := aggregatedPricingSources[0]
	require.Equal(t, "models.dev-all", modelsDevSource.id)

	// 直接调用生产注册里的 fetch，而非新建解析入口。
	out, err := modelsDevSource.fetch(context.Background(), srv.URL+"/api.json")
	require.NoError(t, err)
	require.InDelta(t, 0.5, out["claude-haiku-4-5"]["model_ratio"], 1e-9,
		"生产 fetch 不得让转售商 $0.35 冒充官方价")
}
