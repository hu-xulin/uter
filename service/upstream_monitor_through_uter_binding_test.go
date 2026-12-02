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
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

type capturedUterProbeRequest struct {
	authorization string
	model         string
}

// captureUterProbeServer records the outgoing through-Uter request (auth header
// and model in the body) so tests can assert the probe is pinned to the exact
// channel and model under test. It never persists or logs the token.
func captureUterProbeServer(t *testing.T, captured *capturedUterProbeRequest) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.authorization = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(body, &payload)
		captured.model = payload.Model
		w.Header().Set(common.RequestIdKey, "probe-req")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"391"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	}))
	t.Cleanup(server.Close)
	return server
}

// 核心回归：监测的网关转发腿必须固定使用被测渠道（channel pin）和被测模型。
// 旧实现只带裸 token，网关按 token 默认分组自由路由，导致"测试 Claude-Basic
// 却打到 Claude-Pro/福利分组"的越界消耗。这里先固定契约，修复前必须失败。
func TestThroughUterChatPinsChannelAndModelUnderTest(t *testing.T) {
	cases := []struct {
		name         string
		token        string
		channelID    int
		model        string
		upstreamName string
		wantAuth     string
		wantModel    string
		wantErr      bool
	}{
		{
			name:         "带sk前缀的token追加被测渠道pin，模型用被测别名",
			token:        "sk-abcdefghijklmnopqrstuvwxyz012345",
			channelID:    1391,
			model:        "claude-haiku-5-5",
			upstreamName: "claude-haiku-5-5-20251001",
			wantAuth:     "Bearer sk-abcdefghijklmnopqrstuvwxyz012345-1391",
			wantModel:    "claude-haiku-5-5",
		},
		{
			name:      "无sk前缀的token同样追加被测渠道pin",
			token:     "abcdefghijklmnopqrstuvwxyz012345",
			channelID: 1393,
			model:     "claude-haiku-5-5",
			wantAuth:  "Bearer sk-abcdefghijklmnopqrstuvwxyz012345-1393",
			wantModel: "claude-haiku-5-5",
		},
		{
			name:      "渠道ID缺失必须fail-closed不转发",
			token:     "sk-abcdefghijklmnopqrstuvwxyz012345",
			channelID: 0,
			model:     "claude-haiku-5-5",
			wantErr:   true,
		},
		{
			name:      "渠道ID为负数必须fail-closed不转发",
			token:     "sk-abcdefghijklmnopqrstuvwxyz012345",
			channelID: -1,
			model:     "claude-haiku-5-5",
			wantErr:   true,
		},
		{
			name:      "token为空必须fail-closed不转发",
			token:     "   ",
			channelID: 1391,
			model:     "claude-haiku-5-5",
			wantErr:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			captured := &capturedUterProbeRequest{}
			server := captureUterProbeServer(t, captured)
			cfg := UpstreamProbeConfig{
				UterBaseURL:   server.URL,
				UterToken:     tc.token,
				ChannelID:     tc.channelID,
				Model:         tc.model,
				UpstreamModel: tc.upstreamName,
			}
			status, _, _, err := throughUterChat(context.Background(), cfg, "1+1=")
			if tc.wantErr {
				require.Error(t, err)
				assert.Empty(t, captured.authorization, "fail-closed 时不得发出转发请求")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, status)
			assert.Equal(t, tc.wantAuth, captured.authorization,
				"转发必须 pin 到被测渠道，禁止网关按 token 默认分组另选渠道")
			assert.Equal(t, tc.wantModel, captured.model,
				"转发必须使用被测平台模型别名，禁止使用上游真名或其它模型")
		})
	}
}

// pinnedUterProbeToken 的输入空间矩阵：token 形态 × 渠道 ID 边界。
func TestPinnedUterProbeTokenMatrix(t *testing.T) {
	cases := []struct {
		name      string
		token     string
		channelID int
		want      string
		wantErr   bool
	}{
		{name: "带sk前缀", token: "sk-abc123", channelID: 1391, want: "sk-abc123-1391"},
		{name: "无sk前缀", token: "abc123", channelID: 1391, want: "sk-abc123-1391"},
		{name: "前后空格被清理", token: "  sk-abc123  ", channelID: 1391, want: "sk-abc123-1391"},
		{name: "渠道1", token: "abc123", channelID: 1, want: "sk-abc123-1"},
		{name: "渠道0拒绝", token: "abc123", channelID: 0, wantErr: true},
		{name: "渠道负数拒绝", token: "abc123", channelID: -5, wantErr: true},
		{name: "空token拒绝", token: "", channelID: 1391, wantErr: true},
		{name: "纯空格token拒绝", token: "   ", channelID: 1391, wantErr: true},
		{name: "仅sk前缀拒绝", token: "sk-", channelID: 1391, wantErr: true},
		{name: "token含连字符拒绝", token: "sk-abc-def", channelID: 1391, wantErr: true},
		{name: "已是pin格式拒绝二次pin", token: "sk-abc123-1391", channelID: 1391, wantErr: true},
		{name: "大写SK前缀非空但含连字符拒绝", token: "SK-abc123", channelID: 1391, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := pinnedUterProbeToken(tc.token, tc.channelID)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

// 同一渠道多次转发必须稳定 pin，不受调用顺序影响。
func TestThroughUterChatPinIsStableAcrossCalls(t *testing.T) {
	for _, channelID := range []int{1391, 1393, 1397, 1398, 1399, 1400, 1401} {
		t.Run("channel_"+strconv.Itoa(channelID), func(t *testing.T) {
			captured := &capturedUterProbeRequest{}
			server := captureUterProbeServer(t, captured)
			cfg := UpstreamProbeConfig{
				UterBaseURL: server.URL,
				UterToken:   "sk-abcdefghijklmnopqrstuvwxyz012345",
				ChannelID:   channelID,
				Model:       "claude-haiku-5-5",
			}
			for i := 0; i < 3; i++ {
				_, _, _, err := throughUterChat(context.Background(), cfg, "1+1=")
				require.NoError(t, err)
				assert.True(t, strings.HasSuffix(captured.authorization, "-"+strconv.Itoa(channelID)),
					"第 %d 次转发的渠道 pin 必须与被测渠道一致", i+1)
			}
		})
	}
}
