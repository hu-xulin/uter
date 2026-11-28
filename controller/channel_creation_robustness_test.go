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
package controller

import (
	"errors"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/service"
)

// 本文件覆盖三类渠道（Uter Route 65 / Uter.api 64 / 阿里百炼）创建流程中
// 「上游模型发现」相关的极端/意外输入健壮性。所有用例均为纯函数或本地
// httptest，不访问真实上游、不碰生产库。

func TestNormalizeModelNamesHandlesDegenerateInputs(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{name: "nil slice", in: nil, want: []string{}},
		{name: "empty slice", in: []string{}, want: []string{}},
		{name: "blank only", in: []string{"", "   ", "\t", "\n"}, want: []string{}},
		{name: "trims and dedups", in: []string{" gpt-4 ", "gpt-4", " o3", "o3"}, want: []string{"gpt-4", "o3"}},
		{name: "preserves inner spaces", in: []string{"my model v2"}, want: []string{"my model v2"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeModelNames(tc.in)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestMergeAndSubtractModelNamesAreIdempotent(t *testing.T) {
	base := []string{"claude-sonnet", "gpt-4"}
	merged := mergeModelNames(base, []string{"claude-sonnet", "", "  gpt-4 ", "o3"})
	require.Equal(t, []string{"claude-sonnet", "gpt-4", "o3"}, merged,
		"merge must trim, dedup against base, and append new names once")

	// 二次合并不产生重复，保证自动同步的幂等性。
	mergedTwice := mergeModelNames(merged, []string{"o3", "gpt-4"})
	require.Equal(t, merged, mergedTwice, "re-merging the same names must be a no-op")

	sub := subtractModelNames(merged, []string{"gpt-4", " missing "})
	require.Equal(t, []string{"claude-sonnet", "o3"}, sub,
		"subtract must ignore names not present and remain stable")

	inter := intersectModelNames(merged, []string{"o3", "not-in-base"})
	require.Equal(t, []string{"o3"}, inter)
}

func TestApplySelectedModelChangesAddWinsOverRemove(t *testing.T) {
	// 同一模型同时出现在 add/remove 时 add 优先，这是渠道模型编辑的边界约定。
	got := applySelectedModelChanges(
		[]string{"a", "b"},
		[]string{"b", "c"},
		[]string{"b", "a"},
	)
	require.Equal(t, []string{"b", "c"}, got,
		"add wins when a model is in both lists; a removed; d untouched")
}

func TestCollectPendingModelChangesHandlesIgnoredRegexAndRedirect(t *testing.T) {
	local := []string{"kept", "drop-me-1", "drop-me-2", "alias-source"}
	upstream := []string{"kept", "drop-me-1", "drop-me-2", "new-model", "alias-target", "regex-noise-9"}
	ignored := []string{" regex:^regex-noise-\\d+$ ", "drop-me-2"}
	mapping := map[string]string{"alias-source": "alias-target"}

	add, remove := collectPendingUpstreamModelChangesFromModels(local, upstream, ignored, mapping)
	require.Equal(t, []string{"new-model"}, add,
		"ignored literal/regex and redirect target must not be staged as additions")
	require.Empty(t, remove,
		"redirect source is a virtual alias and must not be removed when absent from upstream")
}

func TestSanitizeFetchModelsErrorRedactsKeyInAllForms(t *testing.T) {
	const secret = "sk-uter-super-secret-123"

	tests := []struct {
		name string
		err  error
		key  string
		want string
	}{
		{
			name: "nil error stays nil",
			err:  nil,
			key:  secret,
		},
		{
			name: "url.Error wrapper is unwrapped and key redacted",
			err:  &url.Error{Op: "Get", URL: "https://api.example/v1/models?key=" + secret, Err: errors.New("dial tcp: " + secret)},
			key:  secret,
			want: "dial tcp: [REDACTED]",
		},
		{
			name: "query escaped key is redacted",
			err:  errors.New("request failed with " + url.QueryEscape(secret)),
			key:  secret,
			want: "request failed with [REDACTED]",
		},
		{
			name: "empty key leaves message intact",
			err:  errors.New("upstream timeout"),
			key:  "",
			want: "upstream timeout",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := sanitizeFetchModelsError(tc.err, tc.key)
			if tc.err == nil {
				require.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.NotContains(t, got.Error(), secret, "secret must never leak into client-visible error")
			if tc.want != "" {
				require.Equal(t, tc.want, got.Error())
			}
		})
	}
}

func TestResolveCatalogModelFallbackEdgeCases(t *testing.T) {
	builtIn := []string{"claude-a", " gpt-b ", "claude-a", "  "}

	t.Run("live result wins when present", func(t *testing.T) {
		got, err := resolveCatalogModelFallback([]string{"live-1"}, nil, builtIn)
		require.NoError(t, err)
		require.Equal(t, []string{"live-1"}, got)
	})

	t.Run("fallback normalized and deduped on live error", func(t *testing.T) {
		got, err := resolveCatalogModelFallback(nil, errors.New("upstream down"), builtIn)
		require.NoError(t, err, "built-in catalogue must swallow the live error")
		require.Equal(t, []string{"claude-a", "gpt-b"}, got)
	})

	t.Run("fallback used on live empty without error", func(t *testing.T) {
		got, err := resolveCatalogModelFallback([]string{}, nil, builtIn)
		require.NoError(t, err)
		require.Equal(t, []string{"claude-a", "gpt-b"}, got)
	})

	t.Run("live error preserved when no built-in", func(t *testing.T) {
		liveErr := errors.New("upstream down")
		got, err := resolveCatalogModelFallback(nil, liveErr, nil)
		require.ErrorIs(t, err, liveErr)
		require.Nil(t, got)
	})

	t.Run("empty both returns empty without error (caller handles empty)", func(t *testing.T) {
		got, err := resolveCatalogModelFallback(nil, nil, []string{"  "})
		require.NoError(t, err, "generic fallback degrades to empty gracefully")
		require.Empty(t, got)
	})
}

func TestResolveUterRouteModelFallbackEdgeCases(t *testing.T) {
	liveErr := errors.New("upstream unreachable")

	t.Run("built-in catalogue used and live error swallowed", func(t *testing.T) {
		snapshot := &service.UpstreamSnapshot{Models: []service.UpstreamModelRecord{
			{UpstreamModelID: "kept"}, {UpstreamModelID: "hidden"},
		}, ExcludedModels: []string{"hidden"}}
		got, err := resolveUterRouteModelFallback(liveErr, snapshot)
		require.NoError(t, err)
		require.Equal(t, []string{"kept"}, got, "hidden models must not enter fallback")
	})

	t.Run("live error preserved when no built-in catalogue", func(t *testing.T) {
		got, err := resolveUterRouteModelFallback(liveErr, nil)
		require.ErrorIs(t, err, liveErr)
		require.Nil(t, got)
	})

	t.Run("clear error when live succeeded but catalogue empty", func(t *testing.T) {
		got, err := resolveUterRouteModelFallback(nil, &service.UpstreamSnapshot{})
		require.Error(t, err)
		require.Nil(t, got)
		require.Contains(t, err.Error(), "empty")
	})
}

func TestNormalizeBailianChannelBaseURLEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "  ", want: ""},
		{name: "bare host scheme added", in: "dashscope.aliyuncs.com", want: "https://dashscope.aliyuncs.com"},
		{name: "bare aliyuncs host mapped", in: "aliyuncs.com", want: "https://dashscope.aliyuncs.com"},
		{name: "www host mapped", in: "https://www.aliyuncs.com", want: "https://dashscope.aliyuncs.com"},
		{name: "compatible-mode v1 stripped", in: "https://dashscope.aliyuncs.com/compatible-mode/v1", want: "https://dashscope.aliyuncs.com"},
		{name: "compatible-mode with trailing slash", in: "https://dashscope.aliyuncs.com/compatible-mode/v1/", want: "https://dashscope.aliyuncs.com"},
		{name: "v1 path only stripped", in: "https://dashscope.aliyuncs.com/v1", want: "https://dashscope.aliyuncs.com"},
		{name: "query and fragment dropped", in: "https://dashscope.aliyuncs.com/compatible-mode/v1?x=1#frag", want: "https://dashscope.aliyuncs.com"},
		{name: "international host unaffected", in: "https://dashscope-intl.aliyuncs.com/compatible-mode/v1", want: "https://dashscope-intl.aliyuncs.com"},
		{name: "uppercase host mapped", in: "https://ALIYUNCS.com/", want: "https://dashscope.aliyuncs.com"},
		{name: "custom domain path preserved", in: "https://gateway.example.com/api/", want: "https://gateway.example.com/api"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, normalizeBailianChannelBaseURL(tc.in))
		})
	}
}

func TestParseOpenAIModelIDsUnexpectedShapes(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		want      []string
		wantError string
	}{
		{name: "data is object not array", body: `{"data":{"id":"gpt-4"}}`, wantError: "invalid OpenAI Models response"},
		{name: "data is string", body: `{"data":"gpt-4"}`, wantError: "invalid OpenAI Models response"},
		{name: "null id filtered", body: `{"data":[{"id":null},{"id":"o3"}]}`, want: []string{"o3"}},
		{name: "trailing garbage", body: `{"data":[{"id":"o3"}]}garbage`, wantError: "invalid OpenAI Models response"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseOpenAIModelIDs([]byte(tc.body))
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
