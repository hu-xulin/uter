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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// 复刻 Anthropic 真实详情页结构：顶部 Model ID 是带日期快照，
// Model IDs 表格同时发布不带日期的 Claude API 短名（渠道实际使用的名字）。
const anthropicAliasDetailFixture = `---
title: Claude Haiku 4.5
url: https://platform.claude.com/docs/en/models/haiku-4-5/overview
---

Model ID: ` + "`claude-haiku-4-5-20251001`" + `

### Specifications

### Model IDs

| Platform | Model ID |
| :---- | :---- |
| Claude API | ` + "`claude-haiku-4-5-20251001`" + ` |
| Claude API alias | ` + "`claude-haiku-4-5`" + ` |
| [Amazon Bedrock](https://platform.claude.com/docs/en/build-with-claude/claude-in-amazon-bedrock) | ` + "`anthropic.claude-haiku-4-5`" + ` |

### Pricing

| Feature | Value |
| :---- | :---- |
| Input | $1 / MTok |
| Output | $5 / MTok |
| [5m cache write](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) | $1.25 / MTok |
| [1h cache write](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) | $2 / MTok |
| [Cache read](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) | $0.10 / MTok |
`

func TestAnthropicModelIDAliasesFromModelIDsTable(t *testing.T) {
	ids := anthropicModelIDAliases(anthropicAliasDetailFixture)
	require.Contains(t, ids, "claude-haiku-4-5-20251001")
	// 渠道定价页用的短名必须从同一详情页登记，否则回退到 models.dev 的错误价。
	require.Contains(t, ids, "claude-haiku-4-5")
	// 第三方平台 ID 不是 Claude API 权威名，不得作为别名登记。
	require.NotContains(t, ids, "anthropic.claude-haiku-4-5")
}

func TestCollectAnthropicDetailsRegistersClaudeAPIShortName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		switch {
		case strings.HasSuffix(r.URL.Path, "/models/overview.md"):
			_, _ = w.Write([]byte("[Claude Haiku 4.5](https://platform.claude.com/docs/en/models/haiku-4-5/overview)"))
		case strings.HasSuffix(r.URL.Path, "/haiku-4-5.md"), strings.HasSuffix(r.URL.Path, "/haiku-4-5/overview.md"):
			_, _ = w.Write([]byte(anthropicAliasDetailFixture))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	profile := vendorDetailProfiles[vendorDetailAnthropic]
	profile.indexURL = server.URL + "/docs/en/models/overview.md"
	profile.detailBase = server.URL + "/docs/en/models/"
	details, _, err := collectVendorModelDetailsWithProfile(context.Background(), profile)
	require.NoError(t, err)
	// 短名与带日期快照都拿到官网详情价（$1/1M → model_ratio 0.5）。
	require.InDelta(t, 0.5, details["claude-haiku-4-5"]["model_ratio"], 1e-9)
	require.InDelta(t, 0.5, details["claude-haiku-4-5-20251001"]["model_ratio"], 1e-9)
}
