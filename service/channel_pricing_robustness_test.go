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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
)

// 本文件覆盖三类渠道价格获取的极端/意外输入健壮性与准确性：
// Uter Route 的定价目录契约、Uter.api 的分组价、百炼的单位归一，
// 以及渠道身份判定（写侧/读侧隔离）的边界。全部为本地 httptest 或纯函数。

func TestNormalizeBailianPriceUnitRobustness(t *testing.T) {
	tests := []struct {
		raw  string
		want string
		ok   bool
	}{
		{" 每百万tokens ", "per_1m_tokens", true},
		{"PER 1M TOKENS", "per_1m_tokens", true},
		{"per million tokens", "per_1m_tokens", true},
		{"每千tokens", "per_1k_tokens", true},
		{"每张", "per_image", true},
		{"每秒", "per_second", true},
		{"每分钟", "per_minute", true},
		{"每次", "per_call", true},
		{"次", "per_call", true},
		{"per request", "per_call", true},
		{"每万字符", "per_10k_chars", true},
		{"per 10k chars", "per_10k_chars", true},
		{"unknown-unit", "", false},
		{"", "", false},
		{"  ", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			got, ok := normalizeBailianPriceUnit(tc.raw)
			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestNormalizeUterRouteModelKeySeparatorEquivalence(t *testing.T) {
	// 常见分隔符必须折叠成同一边界，避免「同一模型两个选项」。
	variants := []string{
		"claude-fable-5.1", "claude_fable_5_1", "claude/fable/5/1",
		"claude|fable|5|1", "claude fable 5 1", "CLAUDE-FABLE-5.1",
	}
	for _, v := range variants {
		require.Equal(t, "claude:fable:5:1", normalizeUterRouteModelKey(v), "variant=%s", v)
	}
	// 连续分隔符折叠为一个，首尾分隔符被裁剪。
	require.Equal(t, "gpt:6", normalizeUterRouteModelKey("---gpt___6..."))
	require.Equal(t, "", normalizeUterRouteModelKey("  /\\|  "))
	// 纯 ASCII 大小写不敏感。
	require.Equal(t, normalizeUterRouteModelKey("o3"), normalizeUterRouteModelKey("O3"))
}

func TestNormalizeCatalogModelNamesEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{name: "nil", in: nil, want: []string{}},
		{name: "blank filtered", in: []string{"", "  ", "gpt-4"}, want: []string{"gpt-4"}},
		{name: "separator dedup keeps first spelling", in: []string{"claude-fable-5.1", "claude-fable-5-1", "o3"}, want: []string{"claude-fable-5.1", "o3"}},
		{name: "case dedup", in: []string{"GPT-4", "gpt-4"}, want: []string{"GPT-4"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, NormalizeCatalogModelNames(tc.in))
		})
	}
}

func TestUterRouteCatalogModelNamesExcludesHiddenAndDedups(t *testing.T) {
	require.Nil(t, UterRouteCatalogModelNames(nil), "nil snapshot yields no fallback names")

	snapshot := &UpstreamSnapshot{
		Models: []UpstreamModelRecord{
			{UpstreamModelID: "kept-a"},
			{UpstreamModelID: " hidden-one "}, // excluded, matched after normalization
			{UpstreamModelID: "kept-a"},       // duplicate
			{UpstreamModelID: "kept.b"},       // same key as kept-b if present
			{UpstreamModelID: "   "},          // blank
			{UpstreamModelID: "kept-b"},
		},
		ExcludedModels: []string{"hidden-one"},
	}
	got := UterRouteCatalogModelNames(snapshot)
	require.Equal(t, []string{"kept-a", "kept.b"}, got,
		"hidden excluded; blank dropped; 'kept.b' and 'kept-b' share one normalized key so only the first spelling survives")
}

func TestFetchUterRouteUpstreamMalformedPayloads(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{name: "http 500", status: http.StatusInternalServerError, body: `oops`, wantErr: "HTTP 500"},
		{name: "non json", status: http.StatusOK, body: `<html>not json</html>`, wantErr: "decode"},
		{name: "success false", status: http.StatusOK, body: `{"success":false,"data":[]}`, wantErr: "success=false"},
		{name: "empty data", status: http.StatusOK, body: `{"success":true,"data":[]}`, wantErr: "no models"},
		{name: "all names blank", status: http.StatusOK, body: `{"success":true,"data":[{"model_name":"  "}]}`, wantErr: "no usable model names"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, "/api/pricing", r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			snapshot, err := FetchUterRouteUpstream(context.Background(), server.URL)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
			assert.Nil(t, snapshot)
		})
	}
}

func TestFetchUterRouteUpstreamVendorSemanticsEdge(t *testing.T) {
	// vendor_id 缺失(nil) 表示「供应商未收录」必须保留；显式 <=0 才隐藏。
	body := `{
		"success":true,"data":[
			{"model_name":"mini-max","quota_type":0,"model_ratio":1},
			{"model_name":"hidden-model","vendor_id":0,"quota_type":0,"model_ratio":1},
			{"model_name":"negative-vendor","vendor_id":-3,"quota_type":0,"model_ratio":1},
			{"model_name":"normal","vendor_id":7,"quota_type":0,"model_ratio":1}
		]
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	snapshot, err := FetchUterRouteUpstream(context.Background(), server.URL)
	require.NoError(t, err)
	require.Len(t, snapshot.Models, 2, "nil-vendor and positive-vendor models are kept")
	names := []string{snapshot.Models[0].ModelName, snapshot.Models[1].ModelName}
	assert.Contains(t, names, "mini-max")
	assert.Contains(t, names, "normal")
	assert.ElementsMatch(t, []string{"hidden-model", "negative-vendor"}, snapshot.ExcludedModels)
}

func TestIsUterOwnedPricingChannelTypePriority(t *testing.T) {
	// 类型优先：专用类型即使指向 lookalike/外部主机也归类为 Uter 自有，
	// 防止改 host 逃逸写侧守卫（表达式占位价劫持回归）。
	for _, typ := range []int{constant.ChannelTypeUter, constant.ChannelTypeUterAPI, constant.ChannelTypeUterRoute} {
		assert.True(t, IsUterOwnedPricingChannel(typ, "https://api.dreamrouter.ai"), "type=%d", typ)
		assert.True(t, IsUterOwnedPricingChannel(typ, ""), "type=%d empty host", typ)
	}
	// 遗留渠道靠 host 兜底：显式配置 Uter Route 主机后必须命中。
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	old, existed := common.OptionMap[UterRouteUpstreamURLOption]
	common.OptionMap[UterRouteUpstreamURLOption] = "https://route.example.com"
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		if existed {
			common.OptionMap[UterRouteUpstreamURLOption] = old
		} else {
			delete(common.OptionMap, UterRouteUpstreamURLOption)
		}
		common.OptionMapRWMutex.Unlock()
	})
	assert.False(t, IsUterOwnedPricingChannel(1, "https://example.com"))
	assert.True(t, IsUterOwnedPricingChannel(1, "https://route.example.com"))
	assert.True(t, IsUterOwnedPricingChannel(1, "https://sub.route.example.com"))
	// 百炼不是 Uter 自有定价渠道。
	assert.False(t, IsUterOwnedPricingChannel(constant.ChannelTypeAli, "https://dashscope.aliyuncs.com"))
}

func TestUpstreamProviderForChannelTypeFirstMapping(t *testing.T) {
	// ChannelTypeUter(60) 即使 BaseURL 是 dreamrouter 也恒返回 uter 描述符
	// （八维全 SUPPORTED），不可被主机匹配降级。
	uter := UpstreamProviderForChannel(constant.ChannelTypeUter, "https://api.dreamrouter.ai")
	require.Equal(t, "uter", uter.ID)
	for typ := range constant.ChannelTypeNames {
		_ = typ
	}
	require.Equal(t, "uter", UpstreamProviderForChannel(constant.ChannelTypeUterRoute, "").ID)
	require.Equal(t, "uter", UpstreamProviderForChannel(constant.ChannelTypeUterAPI, "").ID)
	require.Equal(t, "alibaba-bailian", UpstreamProviderForChannel(constant.ChannelTypeAli, "https://dashscope.aliyuncs.com").ID)

	// 非专用类型 + 未知主机 → 保守的 newapi-compatible 矩阵。
	unknown := UpstreamProviderForChannel(1, "https://unknown.example.com")
	require.Equal(t, "newapi-compatible", unknown.ID)
	assert.Equal(t, CapabilityUnsupported, unknown.Capabilities.PerMinutePricing.Status)
}

func TestIsCustomPricingChannelSeparatesDedicatedChannelsFromGenericNewAPI(t *testing.T) {
	require.True(t, IsCustomPricingChannel(constant.ChannelTypeUterAPI, "https://example.test"))
	require.True(t, IsCustomPricingChannel(constant.ChannelTypeUterRoute, "https://example.test"))
	require.True(t, IsCustomPricingChannel(constant.ChannelTypeAli, "https://example.test"))
	require.True(t, IsCustomPricingChannel(1, "https://dashscope.aliyuncs.com"))
	require.False(t, IsCustomPricingChannel(constant.ChannelTypeUter, "https://example.test"))
	require.False(t, IsCustomPricingChannel(1, "https://api.openai.com"))
}
