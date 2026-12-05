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
	"time"

	"github.com/stretchr/testify/require"
)

const anthropicOverviewFixture = `---
title: Models overview
url: https://platform.claude.com/docs/en/models/overview
---

# Models overview

| Model page | [Claude Fable 5.2](https://platform.claude.com/docs/en/models/fable-5-2/overview) | [Claude Opus 5.5](https://platform.claude.com/docs/en/models/opus-5-5/overview) |

| [Claude Sonnet 4.5](https://platform.claude.com/docs/en/models/sonnet-4-5/overview) | 200K tokens | $3 / MTok |
| [Claude Haiku 4.5](https://platform.claude.com/docs/en/models/haiku-4-5/overview) | 200K tokens | $1 / MTok |
`

const anthropicDetailFixture = `---
title: Claude Fable 5.2
url: https://platform.claude.com/docs/en/models/fable-5-2/overview
---

Model ID: ` + "`claude-fable-5-2`" + `

Context window: 1M tokens · Max output: 128K tokens · Input pricing: $8 / MTok · Output pricing: $40 / MTok

### Specifications

### Model IDs

| Platform | Model ID |
| :---- | :---- |
| Claude API | ` + "`claude-fable-5-2`" + ` |

### Pricing

| Feature | Value |
| :---- | :---- |
| Input | $8 / MTok |
| Output | $40 / MTok |
| [5m cache write](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) | $10 / MTok |
| [1h cache write](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) | $16 / MTok |
| [Cache read](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) | $0.20 / MTok |
| [Batch API](https://platform.claude.com/docs/en/build-with-claude/batch-processing) | 50% discount on input and output |

### Capabilities
`

const openAIDetailFixture = `# GPT-6.2 Sol

Model ID: ` + "`gpt-6.2-sol`" + `

## Pricing

Prices are per 1M tokens.

### Text tokens

| Input | $2 | 1M tokens |
| Cached input | $0.1 | 1M tokens |
| Cache writes | $2.5 | 1M tokens |
| Output | $10 | 1M tokens |

### Audio tokens
`

const geminiDetailFixture = `# Gemini 3.6 Flash

## Pricing  {% id="pricing" %}

  * Paid Tier, per 1M tokens in USD
  * Input price
  * $0.75 through December 31, 2026.
  $1.50 starting January 1, 2027.
  * Output price (including thinking tokens)
  * $3.75 through December 31, 2026.
  $7.50 starting January 1, 2027.
  * Context caching price
  * $0.075 through December 31, 2026.
  $0.15 starting January 1, 2027.
`

func TestDiscoverVendorModelDetailPages(t *testing.T) {
	pages := discoverVendorModelDetailPages(anthropicOverviewFixture, vendorDetailAnthropic)
	require.Len(t, pages, 4)
	require.Contains(t, pages, "fable-5-2")
	require.Contains(t, pages, "opus-5-5")
	require.Contains(t, pages, "sonnet-4-5")
	require.Contains(t, pages, "haiku-4-5")
	// overview / migration-guide 等非模型页不得被当作详情页。
	require.NotContains(t, pages, "overview")

	oai := discoverVendorModelDetailPages(`<a href="/api/docs/models/gpt-6.2-sol">x</a>`, vendorDetailOpenAI)
	require.Contains(t, oai, "gpt-6.2-sol")
	gem := discoverVendorModelDetailPages(`<a href="/docs/models/gemini-3.6-flash">x</a>`, vendorDetailGemini)
	require.Contains(t, gem, "gemini-3.6-flash")
}

func TestParseOpenAIModelDetailPricing(t *testing.T) {
	entry := parseOpenAIModelDetailPricing(openAIDetailFixture)
	require.NotNil(t, entry)
	require.InDelta(t, 1.0, entry["model_ratio"], 1e-9)         // $2 / 2
	require.InDelta(t, 5.0, entry["completion_ratio"], 1e-9)    // $10 / $2
	require.InDelta(t, 0.05, entry["cache_ratio"], 1e-9)        // $0.1 / $2
	require.InDelta(t, 1.25, entry["create_cache_ratio"], 1e-9) // $2.5 / $2
}

func TestParseGeminiModelDetailPricing(t *testing.T) {
	// 固定“现在”，避免夹具里的 through 2026-12-31 到期后测试随真实日期漂移。
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	entry := parseGeminiModelDetailPricingAt(geminiDetailFixture, now)
	require.NotNil(t, entry)
	require.InDelta(t, 0.375, entry["model_ratio"], 1e-9)    // $0.75 / 2
	require.InDelta(t, 5.0, entry["completion_ratio"], 1e-9) // $3.75 / $0.75
	require.InDelta(t, 0.1, entry["cache_ratio"], 1e-9)      // $0.075 / $0.75
}

// 官网会同时发布“截至旧价”和“自某日起新价”。按输入空间矩阵覆盖生效日前后、
// 边界当天、无日期与全部过期四种形态，禁止只测单一 happy path。
func TestParseGeminiModelDetailPricingEffectiveDateMatrix(t *testing.T) {
	const dated = `# Gemini 4 Argon

## Pricing

* Paid Tier, per 1M tokens in USD
* Input price
* $2.00 through November 30, 2026.
  $4.00 starting December 1, 2026.
* Output price (including thinking tokens)
* $10.00 through November 30, 2026.
  $20.00 starting December 1, 2026.
* Context caching price
* $0.10 through November 30, 2026.
  $0.20 starting December 1, 2026.
`
	const plain = `# Legacy model

## Pricing

* Input price
* $0.75
* Output price
* $3.75
`
	cases := []struct {
		name      string
		doc       string
		now       time.Time
		wantRatio float64
		wantCache float64
	}{
		{
			name:      "生效日前一天仍用旧价",
			doc:       dated,
			now:       time.Date(2026, 11, 30, 23, 0, 0, 0, time.UTC),
			wantRatio: 1.0, // $2 / 2
			wantCache: 0.05,
		},
		{
			name:      "生效日当天切换新价",
			doc:       dated,
			now:       time.Date(2026, 12, 1, 0, 30, 0, 0, time.UTC),
			wantRatio: 2.0, // $4 / 2
			wantCache: 0.05,
		},
		{
			name:      "生效日之后保持新价",
			doc:       dated,
			now:       time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC),
			wantRatio: 2.0,
			wantCache: 0.05,
		},
		{
			name:      "无日期标注保持第一个金额",
			doc:       plain,
			now:       time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
			wantRatio: 0.375,
			wantCache: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := parseGeminiModelDetailPricingAt(tc.doc, tc.now)
			require.NotNil(t, entry)
			require.InDelta(t, tc.wantRatio, entry["model_ratio"], 1e-9)
			require.InDelta(t, tc.wantCache, entry["cache_ratio"], 1e-9)
		})
	}
}

// 官网详情页把 Standard / Batch / Flex / Priority / Contributor 放在同一个
// Pricing 段里。官方价只能取 Standard 付费档；早期实现收集全部 tab，导致
// Priority $7.20（model_ratio 3.6）或 Contributor $2（model_ratio 1）覆盖
// Standard $4。这里用矩阵锁定 carbon/argon 同类页面。
func TestParseGeminiModelDetailPricingPrefersStandardTab(t *testing.T) {
	const multiTab = `# Gemini 4 Carbon

## Pricing

{% tab title="Standard" %}
* Feature
* Free Tier
* Paid Tier, per 1M tokens in USD
* Input price
* Not available
* $4.00
* Output price (including thinking tokens)
* Not available
* $20.00
* Context caching price
* Not available
* $0.20
{% /tab %}

{% tab title="Batch" %}
* Input price
* $2.00
* Output price
* $10.00
* Context caching price
* $0.10
{% /tab %}

{% tab title="Priority" %}
* Input price
* $7.20
* Output price
* $36.00
* Context caching price
* $0.36
{% /tab %}
`
	const contributorTab = `# Gemini 4 Argon

## Pricing

{% tab title="Standard" %}
* Input price
* $4.00
* Output price
* $20.00
* Context caching price
* $0.20
{% /tab %}

{% tab title="Contributor" %}
* Input price
* $2.00
* Output price
* $10.00
* Context caching price
* $0.10
{% /tab %}
`
	cases := []struct {
		name string
		doc  string
	}{
		{name: "Priority 档不得覆盖 Standard", doc: multiTab},
		{name: "Contributor 档不得覆盖 Standard", doc: contributorTab},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := parseGeminiModelDetailPricingAt(tc.doc, time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC))
			require.NotNil(t, entry)
			require.InDelta(t, 2.0, entry["model_ratio"], 1e-9)
			require.InDelta(t, 5.0, entry["completion_ratio"], 1e-9)
			require.InDelta(t, 0.05, entry["cache_ratio"], 1e-9)
		})
	}
}

func TestParseAnthropicModelDetailPricing(t *testing.T) {
	entry := parseAnthropicModelDetailPricing(anthropicDetailFixture)
	require.NotNil(t, entry)
	// Input $8 → model_ratio = 8/2 = 4；Output $40 → completion = 40/8 = 5。
	require.InDelta(t, 4.0, entry["model_ratio"], 1e-9)
	require.InDelta(t, 5.0, entry["completion_ratio"], 1e-9)
	// 5m cache write $10 → 1.25；1h cache write $16 → 2；cache read $0.20 → 0.025。
	require.InDelta(t, 1.25, entry["create_cache_ratio"], 1e-9)
	require.InDelta(t, 2.0, entry["create_cache_1h_ratio"], 1e-9)
	require.InDelta(t, 0.025, entry["cache_ratio"], 1e-9)
	// Batch API 是折扣说明，不是价格维度，不得进入条目。
	require.NotContains(t, entry, "batch")
}

// Anthropic 对分档模型在同一单元格写多个 token 区间价，官网概览的
// "From $X" 与定价卡片的基础档必须是第一档；取最后一档会把
// claude-haiku-5-5 的 $0.10/$0.50 错写成 $0.50/$2.50。
func TestParseAnthropicModelDetailUsesBaseTierForPromptRanges(t *testing.T) {
	doc := `Model ID: ` + "`claude-haiku-5-5`" + `

### Pricing

| Feature | Value |
| :---- | :---- |
| Input | $0.10 / MTok for prompts up to 100,000 tokens; $0.50 / MTok for prompts over 100,000 tokens |
| Output | $0.50 / MTok for prompts up to 100,000 tokens; $2.50 / MTok for prompts over 100,000 tokens |
| [5m cache write](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) | $0.125 / MTok for prompts up to 100,000 tokens; $0.625 / MTok for prompts over 100,000 tokens |
| [1h cache write](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) | $0.20 / MTok for prompts up to 100,000 tokens; $1 / MTok for prompts over 100,000 tokens |
| [Cache read](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) | $0.01 / MTok for prompts up to 100,000 tokens; $0.05 / MTok for prompts over 100,000 tokens |
`
	entry := parseAnthropicModelDetailPricing(doc)
	require.NotNil(t, entry)
	require.InDelta(t, 0.05, entry["model_ratio"], 1e-9)
	require.InDelta(t, 5.0, entry["completion_ratio"], 1e-9)
	require.InDelta(t, 0.1, entry["cache_ratio"], 1e-9)
	require.InDelta(t, 1.25, entry["create_cache_ratio"], 1e-9)
	require.InDelta(t, 2.0, entry["create_cache_1h_ratio"], 1e-9)
}

// 详情页发现 + 抓取必须整体走同一官网来源，绝不与聚合来源拼接维度。
// 该测试用本地 httptest 复刻 overview + 详情页，验证抓取结果与来源唯一语义。
func TestAnthropicModelDetailsStayOneSource(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		switch {
		case strings.HasSuffix(r.URL.Path, "/models/overview.md"):
			_, _ = w.Write([]byte(anthropicOverviewFixture))
		case strings.HasSuffix(r.URL.Path, "/models/fable-5-2.md"),
			strings.HasSuffix(r.URL.Path, "/models/fable-5-2/overview.md"):
			_, _ = w.Write([]byte(anthropicDetailFixture))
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
	require.Contains(t, details, "claude-fable-5-2")
	require.InDelta(t, 4.0, details["claude-fable-5-2"]["model_ratio"], 1e-9)
	require.InDelta(t, 1.25, details["claude-fable-5-2"]["create_cache_ratio"], 1e-9)

	// 官网详情条目胜出后，聚合来源不得补入其缺失维度。
	aggregated := map[string]map[string]float64{
		"claude-fable-5-2": {"model_ratio": 99, "audio_ratio": 0.5},
	}
	out := map[string]map[string]float64{}
	mergeOfficialReferences(out, details)
	mergeOfficialReferences(out, aggregated)
	require.InDelta(t, 4.0, out["claude-fable-5-2"]["model_ratio"], 1e-9)
	require.NotContains(t, out["claude-fable-5-2"], "audio_ratio")
}

// 百炼帮助页把最新模型价格写成管道表格（|...|），而非旧版的 <table>。
// 解析器必须同时识别两种形态，否则带缓存命中价的整张表被跳过。
func TestParseBailianPricingMarkdownAcceptsPipeTables(t *testing.T) {
	doc := `<Tabs>
  <Tab title="华北2（北京）">
| **模型 ID（Model ID）** | **服务部署范围** | **输入单价（每百万Token）** | **缓存命中输入单价（每百万Token）** | **输出单价（每百万Token）** |
| -------------------- | ---------- | ------------------ | ---------------------- | ------------------ |
| ` + "`qwen3.8-omni-flash`" + ` | 中国内地 | 0.8元 | 0.1元 | 2.7元 |
  </Tab>
</Tabs>`
	page, err := parseBailianPricingMarkdown(doc)
	require.NoError(t, err)
	found := false
	for _, byModel := range page {
		if ranges, ok := byModel["qwen3.8-omni-flash"]; ok && len(ranges) > 0 {
			found = true
			for _, r := range ranges {
				types := map[string]bool{}
				for _, p := range r.Prices {
					types[p.Type] = true
				}
				require.True(t, types["input_token"], "input price must be parsed")
				require.True(t, types["input_token_cache"], "cache-hit price must be parsed")
				require.True(t, types["output_token"], "output price must be parsed")
			}
		}
	}
	require.True(t, found, "pipe-format price table must be parsed")
}

// 有 Markdown 版本时优先用 Markdown；站点对任意 .md 路径返回 HTML 或 404 时
// 必须回退原 URL，否则会把 HTML 当作 Markdown 解析或抓不到任何内容。
func TestFetchOfficialPricingDocumentPrefersMarkdown(t *testing.T) {
	var mdHits, htmlHits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/doc.md"):
			mdHits++
			w.Header().Set("Content-Type", "text/markdown")
			_, _ = w.Write([]byte("# Pricing\n\n| Model | Input |\n| --- | --- |\n"))
		case strings.HasSuffix(r.URL.Path, "/fake.md"):
			// Some sites return HTML for any path with a .md suffix.
			mdHits++
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<!DOCTYPE html><html><body>pricing</body></html>"))
		default:
			htmlHits++
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html><body>pricing</body></html>"))
		}
	}))
	t.Cleanup(server.Close)

	// Real markdown wins.
	doc, err := fetchOfficialPricingDocument(context.Background(), server.URL+"/doc")
	require.NoError(t, err)
	require.Contains(t, doc, "# Pricing")
	require.Greater(t, mdHits, 0)
	require.Equal(t, 0, htmlHits, "original HTML URL must not be fetched when markdown is available")

	// HTML masquerading as .md must fall back to the original URL.
	mdHits = 0
	doc, err = fetchOfficialPricingDocument(context.Background(), server.URL+"/fake")
	require.NoError(t, err)
	require.Contains(t, doc, "<html>")
	require.Greater(t, htmlHits, 0, "original URL must be fetched as fallback")
}

// 并非所有模型都有缓存写价（5m/1h）或缓存读价。解析器必须"有则记录、无则
// 跳过"，不能因为缺某个维度就返回 nil 或编造 0 值。
func TestModelDetailPricingToleratesMissingCacheDimensions(t *testing.T) {
	// Anthropic 详情页：只有 Input / Output，没有任何 cache 维度。
	minimal := "# Fable\n\nModel ID: `claude-fable-lite`\n\n### Pricing\n\n| Feature | Value |\n| --- | --- |\n| Input | $1 / MTok |\n| Output | $5 / MTok |\n"
	entry := parseAnthropicModelDetailPricing(minimal)
	require.NotNil(t, entry, "a model without any cache price must still be priced")
	require.InDelta(t, 0.5, entry["model_ratio"], 1e-9)
	require.InDelta(t, 5.0, entry["completion_ratio"], 1e-9)
	require.NotContains(t, entry, "cache_ratio")
	require.NotContains(t, entry, "create_cache_ratio")
	require.NotContains(t, entry, "create_cache_1h_ratio")

	// OpenAI 详情页：有 5m cache write，但没有 1h，也没有 cache read。
	oai := "# GPT\n\nModel ID: `gpt-mini`\n\n## Pricing\n\n### Text tokens\n\n| Input | $1 | 1M tokens |\n| Output | $4 | 1M tokens |\n| Cache writes | $1.25 | 1M tokens |\n"
	oaiEntry := parseOpenAIModelDetailPricing(oai)
	require.NotNil(t, oaiEntry)
	require.InDelta(t, 1.25, oaiEntry["create_cache_ratio"], 1e-9)
	require.NotContains(t, oaiEntry, "cache_ratio")

	// Gemini 详情页：只有输入输出，无 context caching。
	gem := "# Gemini Flash Lite\n\n## Pricing\n\n  * Input price\n  * $0.10\n  * Output price\n  * $0.40\n"
	gemEntry := parseGeminiModelDetailPricing(gem)
	require.NotNil(t, gemEntry)
	require.InDelta(t, 0.05, gemEntry["model_ratio"], 1e-9)
	require.InDelta(t, 4.0, gemEntry["completion_ratio"], 1e-9)
	require.NotContains(t, gemEntry, "cache_ratio")
}

func TestAnthropicModelDetailUsesOverviewMarkdownFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		switch {
		case strings.HasSuffix(r.URL.Path, "/models/overview.md"):
			_, _ = w.Write([]byte(anthropicOverviewFixture))
		case strings.HasSuffix(r.URL.Path, "/models/fable-5-2/overview.md"):
			_, _ = w.Write([]byte(anthropicDetailFixture))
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
	require.Contains(t, details, "claude-fable-5-2")
	require.InDelta(t, 4.0, details["claude-fable-5-2"]["model_ratio"], 1e-9)
}

func TestOpenAIModelDetailUsesOverviewMarkdownFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		switch {
		case strings.HasSuffix(r.URL.Path, "/api/docs/models"):
			_, _ = w.Write([]byte(`<a href="/api/docs/models/gpt-mini">GPT mini</a>`))
		case strings.HasSuffix(r.URL.Path, "/api/docs/models/gpt-mini/overview.md"):
			_, _ = w.Write([]byte("# GPT mini\n\nModel ID: `gpt-mini`\n\n## Pricing\n\n### Text tokens\n\n| Input | $1 | 1M tokens |\n| Output | $4 | 1M tokens |\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	profile := vendorDetailProfiles[vendorDetailOpenAI]
	profile.indexURL = server.URL + "/api/docs/models"
	profile.detailBase = server.URL + "/api/docs/models/"
	details, _, err := collectVendorModelDetailsWithProfile(context.Background(), profile)
	require.NoError(t, err)
	require.Contains(t, details, "gpt-mini")
	require.InDelta(t, 0.5, details["gpt-mini"]["model_ratio"], 1e-9)
	require.InDelta(t, 4.0, details["gpt-mini"]["completion_ratio"], 1e-9)
}

func TestGeminiModelDetailUsesOverviewMarkdownFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		switch {
		case strings.HasSuffix(r.URL.Path, "/docs/models"):
			_, _ = w.Write([]byte(`<a href="/docs/models/gemini-flash-lite">Gemini Flash Lite</a>`))
		case strings.HasSuffix(r.URL.Path, "/docs/models/gemini-flash-lite/overview.md"):
			_, _ = w.Write([]byte("# Gemini Flash Lite\n\n## Pricing\n\n  * Input price\n  * $0.10\n  * Output price\n  * $0.40\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	profile := vendorDetailProfiles[vendorDetailGemini]
	profile.indexURL = server.URL + "/docs/models"
	profile.detailBase = server.URL + "/docs/models/"
	details, _, err := collectVendorModelDetailsWithProfile(context.Background(), profile)
	require.NoError(t, err)
	require.Contains(t, details, "gemini-flash-lite")
	require.InDelta(t, 0.05, details["gemini-flash-lite"]["model_ratio"], 1e-9)
	require.InDelta(t, 4.0, details["gemini-flash-lite"]["completion_ratio"], 1e-9)
}
