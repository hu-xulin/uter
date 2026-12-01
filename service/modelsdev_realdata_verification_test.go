package service

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// 一次性独立验证：用真实 models.dev api.json 校验 gated 解析器输出。
// 该文件从公开地址下载，不属于仓库交付物；缺少文件时跳过。
func TestRealModelsDevDataOfficialGate(t *testing.T) {
	raw, err := os.ReadFile("/tmp/modelsdev-api.json")
	if err != nil {
		t.Skip("真实数据快照不可用，跳过独立验证")
	}
	out, err := parseModelsDevOfficialGated(string(raw))
	require.NoError(t, err)
	require.NotEmpty(t, out)

	// claude-haiku-4-5 真实有 21 个来源，最低价是 teapot-router $0.35，
	// 原厂 anthropic 为 $1 → model_ratio 必须是 0.5，而不是 0.175。
	require.InDelta(t, 0.5, out["claude-haiku-4-5"]["model_ratio"], 1e-9)
	require.InDelta(t, 0.1, out["claude-haiku-4-5"]["cache_ratio"], 1e-9)

	// gemini-3-flash 只有第三方来源（neon / opencode），必须没有官方价条目。
	_, hasGemini := out["gemini-3-flash"]
	require.False(t, hasGemini, "无原厂来源的第三方价格不得进入官方价")
}
