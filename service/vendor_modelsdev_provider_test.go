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
	"testing"

	"github.com/stretchr/testify/require"
)

// models.dev aggregates the same model under every reseller that lists it.
// The official reference price must come from the model's own vendor, never
// from a reseller's discounted quote. Regression: Claude-Basic showed
// claude-haiku-4-5 at ratio 0.175 (teapot-router $0.35) instead of the
// Anthropic list price 0.5 ($1).
const modelsDevProviderFixture = `{
  "anthropic": {"doc": "https://docs.anthropic.com", "models": {
    "claude-haiku-4-5": {"cost": {"input": 1, "output": 5, "cache_read": 0.1, "cache_write": 1.25}},
    "claude-haiku-4-5-20251001": {"cost": {"input": 1, "output": 5}}
  }},
  "teapot-router": {"models": {
    "claude-haiku-4-5": {"cost": {"input": 0.35, "output": 1.75}}
  }},
  "jzstoken": {"models": {
    "claude-haiku-4-5-20251001": {"cost": {"input": 0.0778, "output": 0.389}}
  }},
  "anthropic-via-x": {"models": {
    "claude-haiku-4-5-20251001": {"cost": {"input": 1, "output": 5}}
  }},
  "google": {"models": {
    "gemini-3-flash": {"cost": {"input": 0.5, "output": 3}}
  }},
  "kunavo": {"models": {
    "gemini-3-flash": {"cost": {"input": 0.05, "output": 0.3}}
  }},
  "openai": {"models": {
    "gpt-6": {"cost": {"input": 2, "output": 10}}
  }},
  "korouter": {"models": {
    "gpt-6": {"cost": {"input": 0.5, "output": 2.5}}
  }}
}`

func TestParseModelsDevAllPrefersVendorOverReseller(t *testing.T) {
	out, err := parseModelsDevAllOfficialReference(modelsDevProviderFixture)
	require.NoError(t, err)

	// Anthropic 第一方 $1/1M → ratio 0.5；转售商 $0.35 不得胜出。
	require.InDelta(t, 0.5, out["claude-haiku-4-5"]["model_ratio"], 1e-9)
	require.InDelta(t, 5.0, out["claude-haiku-4-5"]["completion_ratio"], 1e-9)
	require.InDelta(t, 0.1, out["claude-haiku-4-5"]["cache_ratio"], 1e-9)
	require.InDelta(t, 1.25, out["claude-haiku-4-5"]["create_cache_ratio"], 1e-9)

	// 真正来自 anthropic 的版本化条目胜过 jzstoken 的折扣价；
	// 仅名称相似的 anthropic-via-x 不算原厂，不得参与官方候选。
	require.InDelta(t, 0.5, out["claude-haiku-4-5-20251001"]["model_ratio"], 1e-9)

	// 同样适用于 Google / OpenAI：第一方价优先于转售商折扣。
	require.InDelta(t, 0.25, out["gemini-3-flash"]["model_ratio"], 1e-9)
	require.InDelta(t, 1.0, out["gpt-6"]["model_ratio"], 1e-9)
}

// 旧规则「无原厂时回退最低价」会把经销商折扣价伪装成官方价，已被本任务明确禁止。
// 该用例锁定新契约：没有通过身份准入的记录时必须返回 OFFICIAL_PROVIDER_NOT_FOUND。
func TestParseModelsDevAllRejectsResellerOnlyModels(t *testing.T) {
	doc := `{"reseller-a":{"models":{"mystery-model":{"cost":{"input":2,"output":8}}}},
              "reseller-b":{"models":{"mystery-model":{"cost":{"input":1,"output":4}}}}}`
	out, err := parseModelsDevAllOfficialReference(doc)
	require.ErrorIs(t, err, ErrOfficialProviderNotFound)
	require.Nil(t, out)

	_, status, err := parseModelsDevAllOfficialReferenceDetailed(doc)
	require.ErrorIs(t, err, ErrOfficialProviderNotFound)
	require.Equal(t, OfficialSourceUnknownProvider, status["mystery-model"])
}
