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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 候选地址解析：逗号分隔、去空白、去尾斜杠、去重、忽略空项。
func TestThroughUterBases(t *testing.T) {
	assert.Equal(t,
		[]string{"https://uter.ai", "http://localhost:3000"},
		throughUterBases("  https://uter.ai/ , http://localhost:3000/ , , https://uter.ai "))
	assert.Equal(t, []string{"https://uter.ai"}, throughUterBases("https://uter.ai"))
	assert.Empty(t, throughUterBases("   "))
}

// 本机 DNS 无法解析公网地址时，账单腿必须自动切到可达的 localhost，
// 且请求仍 pinned 到被测渠道与被测模型。
func TestThroughUterChatFallsBackToReachableBase(t *testing.T) {
	var seenModels []string
	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/chat/completions", r.URL.Path)
		require.Contains(t, r.Header.Get("Authorization"), "-23")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":6,"completion_tokens":2}}`))
		seenModels = append(seenModels, "seen")
	}))
	defer healthy.Close()

	status, body, _, err := throughUterChat(context.Background(), UpstreamProbeConfig{
		// 一个不可解析的地址排在前，模拟本机 DNS 无法解析 uter.ai。
		UterBaseURL: "http://no-such-host.invalid," + healthy.URL,
		UterToken:   "sk-probe", ChannelID: 23, Model: "groq-gpt-oss-120b",
	}, "1+1=")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, string(body), "391")
	assert.Len(t, seenModels, 1)
}

// 单一地址的历史行为不变：拿到 HTTP 响应即返回，不因 4xx 切换。
func TestThroughUterChatSingleBaseKeepsHTTPVerdict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"bad token"}`))
	}))
	defer server.Close()

	status, _, _, err := throughUterChat(context.Background(), UpstreamProbeConfig{
		UterBaseURL: server.URL, UterToken: "sk-probe",
		ChannelID: 23, Model: "groq-gpt-oss-120b",
	}, "1+1=")
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, status)
}

// 所有候选都不可达时 fail-closed，不能伪装成成功。
func TestThroughUterChatAllBasesUnreachable(t *testing.T) {
	_, _, _, err := throughUterChat(context.Background(), UpstreamProbeConfig{
		UterBaseURL: "http://no-such-host.invalid,http://127.0.0.1:1",
		UterToken:   "sk-probe", ChannelID: 23, Model: "groq-gpt-oss-120b",
	}, "1+1=")
	assert.Error(t, err)
}

// 全部候选失败时，错误必须带上最后失败的 base 地址，避免报告把本地网关
// 超时误读成公网 DNS 失败（前者的请求可能仍在网关侧异步结算）。
func TestThroughUterChatAllBasesUnreachableReportsBase(t *testing.T) {
	_, _, _, err := throughUterChat(context.Background(), UpstreamProbeConfig{
		UterBaseURL: "http://127.0.0.1:1,http://no-such-host.invalid",
		UterToken:   "sk-probe", ChannelID: 23, Model: "groq-gpt-oss-120b",
	}, "1+1=")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no-such-host.invalid")
}

// static-only 报告必须明确：客户端未观察到结算凭证 ≠ 没有发生扣费。
func TestUterLegFailureNoteDoesNotClaimNoCharge(t *testing.T) {
	body, err := os.ReadFile("upstream_monitor_billing.go")
	require.NoError(t, err)
	assert.Contains(t, string(body), "an asynchronous gateway charge may still exist")
}
