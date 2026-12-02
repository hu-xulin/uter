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
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

// 输入空间矩阵：只有用户配置的真实密钥能通过；空/掩码/占位符一律 fail-closed。
func TestConfiguredMonitorSecretGuard(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		allowed bool
	}{
		{"正常配置密钥", "sk-a1b2c3d4", true},
		{"非 sk 前缀的配置密钥", "a1b2c3d4e5f6", true},
		{"前后空格", "  sk-a1b2c3d4  ", true},
		{"空串", "", false},
		{"纯空格", "   ", false},
		{"掩码串", common.MaskSecretValue("sk-a1b2c3d4e5f6g7h8"), false},
		{"全星号", "****", false},
		{"placeholder", "sk-placeholder-key", false},
		{"changeme", "sk-changeme", false},
		{"dummy", "dummy-key-12345", false},
		{"demo-key", "demo-key-abcdef", false},
		{"your-key", "your-key-here", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := configuredMonitorSecret(tc.value, "test key")
			if tc.allowed {
				require.NoError(t, err)
				assert.Equal(t, strings.TrimSpace(tc.value), got)
			} else {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrMonitorSecretNotConfigured)
				assert.Empty(t, got)
			}
		})
	}
}

// pin 派生必须基于配置密钥；掩码/占位符/空值不得进入派生路径。
func TestPinnedUterProbeTokenRefusesGeneratedValues(t *testing.T) {
	masked := common.MaskSecretValue("sk-a1b2c3d4e5f6g7h8")
	for _, bad := range []string{"", "   ", masked, "sk-placeholder-key", "sk-changeme"} {
		_, err := pinnedUterProbeToken(bad, 23)
		require.Error(t, err, bad)
		assert.ErrorIs(t, err, ErrMonitorSecretNotConfigured, bad)
	}
	token, err := pinnedUterProbeToken("  sk-abcdef  ", 23)
	require.NoError(t, err)
	assert.Equal(t, "sk-abcdef-23", token)
}

// 直连请求头也必须经守卫：掩码密钥不得发出任何请求。
func TestUpstreamRequestRefusesMaskedKey(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer server.Close()

	_, err := upstreamNewRequest(context.Background(), UpstreamProbeConfig{
		BaseURL: server.URL, APIKey: common.MaskSecretValue("sk-a1b2c3d4e5f6g7h8"), Protocol: UpstreamProtocolOpenAI,
	}, server.URL, map[string]any{})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMonitorSecretNotConfigured)
	assert.False(t, called, "守卫失败时不得发出任何请求")
}

// 静态守卫：监测模块源码不得出现密钥生成调用，也不得硬编码 sk- 密钥字面量。
// 唯一允许的 sk- 出现是 "sk-" 前缀本身（pin 派生 / TrimPrefix）。
func TestMonitorModuleHasNoGeneratedSecretPaths(t *testing.T) {
	entries, err := filepath.Glob("upstream_monitor*.go")
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	forbidden := []string{
		"GenerateKey(", "GenerateRandomCharsKey(", "GeneratePasswordEncryptionPrivateKey(",
		"rsa.GenerateKey(", "rand.Reader", "GenerateSecret(", "NewRandomToken(",
	}
	for _, path := range entries {
		if strings.HasSuffix(path, "_test.go") {
			continue // 测试夹具里的假密钥不是生产调用路径
		}
		source, err := os.ReadFile(path)
		require.NoError(t, err)
		text := string(source)
		for _, token := range forbidden {
			assert.NotContains(t, text, token, "%s must not contain secret generation call %s", path, token)
		}
		// 硬编码密钥字面量：sk- 后面必须紧跟引号结尾（仅前缀）或是注释。
		for _, line := range strings.Split(text, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") {
				continue
			}
			quoted := strings.Contains(line, `"sk-`)
			if !quoted {
				continue
			}
			// 允许 "sk-" 单独作为前缀拼接/裁剪，禁止 "sk-xxx" 形式的字面量。
			withoutPrefix := strings.ReplaceAll(line, `"sk-"`, "")
			assert.NotContains(t, withoutPrefix, `"sk-`, "%s must not hardcode a key literal: %s", path, trimmed)
		}
	}
}

// 所有请求头的密钥设置都必须走 setConfiguredAPIKeyHeader 唯一入口。
func TestAllMonitorRequestHeadersUseGuard(t *testing.T) {
	source, err := os.ReadFile("upstream_monitor_transport.go")
	require.NoError(t, err)
	text := string(source)
	// 除守卫函数自身外，不得再出现直接设置密钥头的语句。
	guardBody := text[strings.Index(text, "func setConfiguredAPIKeyHeader"):]
	guardBody = guardBody[:strings.Index(guardBody, "\n}")]
	remainder := strings.Replace(text, guardBody, "", 1)
	assert.NotContains(t, remainder, `req.Header.Set("Authorization", "Bearer "+cfg.APIKey)`)
	assert.NotContains(t, remainder, `req.Header.Set("x-api-key", cfg.APIKey)`)
	assert.Equal(t, 3, strings.Count(text, "setConfiguredAPIKeyHeader(req, cfg)"),
		"三个请求路径（POST/GET/models、GET raw）都必须经过守卫")

	// 闸门入口本身使用校验后的值，不直接使用原始 cfg.APIKey。
	assert.Contains(t, guardBody, "configuredMonitorSecret(cfg.APIKey")
	assert.Contains(t, guardBody, `req.Header.Set("Authorization", "Bearer "+key)`)
}

// 掩码串确实是用户配置键的展示形态，守卫拒绝它不会误拒真实密钥。
func TestGuardRejectsMaskedFormButAcceptsPlaintext(t *testing.T) {
	plain := "sk-a1b2c3d4e5f6g7h8"
	masked := common.MaskSecretValue(plain)
	require.True(t, common.IsMaskedSecret(masked))
	_, err := configuredMonitorSecret(masked, "masked key")
	assert.ErrorIs(t, err, ErrMonitorSecretNotConfigured)
	got, err := configuredMonitorSecret(plain, "plaintext key")
	require.NoError(t, err)
	assert.Equal(t, plain, got)
}
