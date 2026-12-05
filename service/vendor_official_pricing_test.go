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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

func TestParseDeepSeekOfficialPricing(t *testing.T) {
	doc := `| MODEL | MODEL | MODEL | deepseek-flash(1) | deepseek-v4-pro |
| --- | --- | --- | --- | --- |
| PRICING(2) | 1M INPUT TOKENS / (CACHE MISS) | OFF-PEAK | $0.15 | $0.66 |
| PRICING(2) | 1M INPUT TOKENS / (CACHE MISS) | PEAK | $0.3 | $1.32 |
| PRICING(2) | 1M OUTPUT TOKENS | PEAK | $1.2 | $3.96 |`

	prices := parseDeepSeekOfficialPricing(doc)
	require.InDelta(t, 0.15, prices["deepseek-flash"]["model_ratio"], 1e-9)
	require.InDelta(t, 4.0, prices["deepseek-flash"]["completion_ratio"], 1e-9)
	require.InDelta(t, 0.66, prices["deepseek-v4-pro"]["model_ratio"], 1e-9)
	require.InDelta(t, 3.0, prices["deepseek-v4-pro"]["completion_ratio"], 1e-9)
	// The official page documents the dated aliases as billed at these prices.
	require.Equal(t, prices["deepseek-flash"], prices["deepseek-v4-flash-0731"])
	require.Equal(t, prices["deepseek-flash"], prices["deepseek-v4.1-flash"])
	require.Equal(t, prices["deepseek-v4-pro"], prices["deepseek-v4-pro-0813"])
}

// TestParseDeepSeekOfficialPricingCarriesCacheRatio guards the mixed-source
// defect where the DeepSeek row's input/output came from the vendor page but
// its cache_ratio was spliced in from Models.dev. The cache price must be
// parsed from the same official table and row family (peak hit / peak miss).
func TestParseDeepSeekOfficialPricingCarriesCacheRatio(t *testing.T) {
	doc := `| MODEL | MODEL | MODEL | deepseek-flash(1) | deepseek-v4-pro |
| --- | --- | --- | --- | --- |
| PRICING(2) | 1M INPUT TOKENS / (CACHE HIT) | OFF-PEAK | $0.003 | $0.022 |
| PRICING(2) | 1M INPUT TOKENS / (CACHE HIT) | PEAK | $0.006 | $0.044 |
| PRICING(2) | 1M INPUT TOKENS / (CACHE MISS) | OFF-PEAK | $0.15 | $0.66 |
| PRICING(2) | 1M INPUT TOKENS / (CACHE MISS) | PEAK | $0.3 | $1.32 |
| PRICING(2) | 1M OUTPUT TOKENS | OFF-PEAK | $0.6 | $1.98 |
| PRICING(2) | 1M OUTPUT TOKENS | PEAK | $1.2 | $3.96 |`

	prices := parseDeepSeekOfficialPricing(doc)
	// 0.044 / 1.32 = 0.0333... — same source, same currency as input/output.
	require.InDelta(t, 0.044/1.32, prices["deepseek-v4-pro"]["cache_ratio"], 1e-9)
	require.InDelta(t, 0.66, prices["deepseek-v4-pro"]["model_ratio"], 1e-9)
	require.InDelta(t, 3.0, prices["deepseek-v4-pro"]["completion_ratio"], 1e-9)
	require.Equal(t, prices["deepseek-v4-pro"], prices["deepseek-v4-pro-0813"])
	require.InDelta(t, 0.006/0.3, prices["deepseek-flash"]["cache_ratio"], 1e-9)
}

// TestOfficialSourceOrderPrefersVendorOverReseller guards the authority
// ordering that keeps a model's official row single-sourced. DeepSeek and
// Zhipu own their prices; Alibaba Cloud merely resells both and publishes no
// cache dimension. If the reseller wins, a lower-priority source's cache ratio
// gets spliced onto the reseller's input/output (mixed-source price).
func TestOfficialSourceOrderPrefersVendorOverReseller(t *testing.T) {
	index := map[string]int{}
	for i, source := range vendorOfficialSources {
		index[source.id] = i
	}
	require.Contains(t, index, "deepseek")
	require.Contains(t, index, "zai")
	require.Contains(t, index, "alibaba-cn")
	require.Less(t, index["deepseek"], index["alibaba-cn"], "DeepSeek's own page outranks the Alibaba reseller")
	require.Less(t, index["zai"], index["alibaba-cn"], "bigmodel.cn outranks the Alibaba reseller for GLM")

	// bigmodel.cn (mainland, CNY, carries cache-hit) must be the first z.ai URL.
	for _, source := range vendorOfficialSources {
		if source.id != "zai" {
			continue
		}
		require.NotEmpty(t, source.urls)
		require.Equal(t, bigmodelCnPricingURL, source.urls[0],
			"the mainland price page with cache-hit dimension must be preferred")
	}
}

// TestZaiSourcePrefersMainlandCacheDimension verifies the bigmodel.cn page
// parses GLM cache-hit prices in CNY; the z.ai international page quotes USD
// and a different (lower) cache ratio, which produced the 0.1857 vs 0.25
// mismatch the user reported.
func TestZaiSourcePrefersMainlandCacheDimension(t *testing.T) {
	doc := `| 模型名称 | 上下文 | 输入单价（元/百万 Tokens） | 输出单价（元/百万 Tokens） | 缓存存储（元/百万 Tokens/小时） | 缓存命中（元/百万 Tokens） |
| --- | :- | --- | --- | --- | --- |
| GLM-5.3 | 1M | 8 | 28 | 限时免费 | 2 |
| GLM-5.2 | 1M | 8 | 28 | 限时免费 | 2 |`
	prices := parseOfficialTokenTables(doc, officialTokenTableSpec{
		modelPattern: zaiModelPattern, defaultCurrency: "CNY",
	})
	require.InDelta(t, 0.25, prices["glm-5.3"]["cache_ratio"], 1e-9)
	require.InDelta(t, 0.25, prices["glm-5.2"]["cache_ratio"], 1e-9)
}

func TestParseZaiOfficialPricing(t *testing.T) {
	doc := `Prices per 1M tokens.
| Model | Input | Cached Input | Cached Input Storage | Output |
| --- | --- | --- | --- | --- |
| GLM-5.3 | \$1.4 | \$0.26 | Limited-time Free | \$4.4 |
| GLM-5.3-Flash | \$0.15 | \$0.03 | Limited-time Free | \$0.50 |`

	prices := parseOfficialTokenTables(doc, officialTokenTableSpec{
		modelPattern:    zaiModelPattern,
		defaultCurrency: "USD",
	})
	require.InDelta(t, 0.7, prices["glm-5.3"]["model_ratio"], 1e-9)
	require.InDelta(t, 4.4/1.4, prices["glm-5.3"]["completion_ratio"], 1e-9)
	require.InDelta(t, 0.26/1.4, prices["glm-5.3"]["cache_ratio"], 1e-9)
	require.Contains(t, prices, "glm-5.3-flash")
}

func TestKimiOfficialPricingUsesCurrentCNYRate(t *testing.T) {
	previous := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 10
	t.Cleanup(func() { operation_setting.USDExchangeRate = previous })

	doc := "children:`kimi-k3`}),`¥20.00 / MTok`,`¥100.00 / MTok`,`¥2.00 / MTok`"
	out := map[string]map[string]float64{}
	for _, match := range kimiPriceRowPattern.FindAllStringSubmatch(doc, -1) {
		out["kimi-"+match[1]] = tokenReference(toUSDAmount(20, "CNY"), toUSDAmount(100, "CNY"))
	}
	require.InDelta(t, 1, out["kimi-k3"]["model_ratio"], 1e-9)
	require.InDelta(t, 5, out["kimi-k3"]["completion_ratio"], 1e-9)
}

func TestMinimaxOfficialPricingTakesDiscountedPrice(t *testing.T) {
	cell := "~~\\$0.60~~ \\$0.30"
	require.InDelta(t, 0.30, lastMinimaxMoney(cell), 1e-9)

	doc := `| **MiniMax-M3.1-Flash** | \$0.15 | \$0.60 | \$0.015 |`
	matches := minimaxTableRowPattern.FindAllStringSubmatch(doc, -1)
	require.Len(t, matches, 1)
	entry := tokenReference(lastMinimaxMoney(matches[0][2]), lastMinimaxMoney(matches[0][3]))
	require.InDelta(t, 0.075, entry["model_ratio"], 1e-9)
	require.InDelta(t, 4, entry["completion_ratio"], 1e-9)
}

func TestParseLiteLLMPrefersDirectVendorOverReseller(t *testing.T) {
	doc := `{
  "azure_ai/FW-DeepSeek-V4-Pro": {"input_cost_per_token": 4e-7, "output_cost_per_token": 1.32e-6, "litellm_provider": "azure_ai"},
  "deepseek/deepseek-v4-pro": {"input_cost_per_token": 1.32e-6, "output_cost_per_token": 3.96e-6, "litellm_provider": "deepseek", "source": "https://api-docs.deepseek.com"},
  "dashscope/wan3.0-video": {"output_cost_per_second": 0.165025, "litellm_provider": "dashscope", "source": "https://help.aliyun.com/zh/model-studio/model-pricing"}
}`
	prices, err := parseLiteLLMOfficialReference(doc)
	require.NoError(t, err)
	require.InDelta(t, 0.66, prices["deepseek-v4-pro"]["model_ratio"], 1e-9)
	require.InDelta(t, 3, prices["deepseek-v4-pro"]["completion_ratio"], 1e-9)
	require.InDelta(t, 0.165025, prices["wan3.0-video"]["official_price_per_second"], 1e-9)
}

func TestParseModelsDevAllAndAliases(t *testing.T) {
	pricingDoc := `{"deepseek":{"models":{"deepseek-v4-pro":{"cost":{"input":1.32,"output":3.96,"cache_read":0.044}}}}}`
	var raw map[string]struct {
		Models map[string]modelsDevAllModel `json:"models"`
	}
	require.NoError(t, json.Unmarshal([]byte(pricingDoc), &raw))
	out := map[string]map[string]float64{}
	for _, provider := range raw {
		for name, model := range provider.Models {
			require.NotNil(t, model.Cost.Input)
			entry := tokenReference(*model.Cost.Input, *model.Cost.Output)
			if model.Cost.CacheRead != nil {
				entry["cache_ratio"] = *model.Cost.CacheRead / *model.Cost.Input
			}
			out[normalizeOfficialModelName(name)] = entry
		}
	}
	aliasDoc := `{"deepseek/deepseek-v4-pro":{"id":"deepseek/deepseek-v4-pro","name":"DeepSeek V4 Pro Official"}}`
	parseModelsDevModelAliases(aliasDoc, out)
	require.InDelta(t, 0.66, out["deepseek-v4-pro"]["model_ratio"], 1e-9)
	require.InDelta(t, 3, out["deepseek-v4-pro-official"]["completion_ratio"], 1e-9)
}

// TestAggregatedPricingSourcesPriority locks the acquisition/accuracy order:
// models.dev must be merged before LiteLLM so a model covered by both keeps
// the models.dev price. Both rules 1 and 2 of the official-price priority
// contract depend on this slice order (mergeOfficialReferences is first-wins).
func TestAggregatedPricingSourcesPriority(t *testing.T) {
	require.NotEmpty(t, aggregatedPricingSources)
	require.Equal(t, "models.dev-all", aggregatedPricingSources[0].id,
		"models.dev must be the primary aggregated reference")
	require.Equal(t, "litellm", aggregatedPricingSources[1].id,
		"LiteLLM may only fill gaps models.dev does not cover")

	// Simulate both sources returning a price for the same model. The merge
	// used by collectOfficialReferences is first-wins over the slice order.
	modelsDev := map[string]map[string]float64{"shared": {"model_ratio": 0.66}}
	litellm := map[string]map[string]float64{"shared": {"model_ratio": 1.32}}
	out := map[string]map[string]float64{}
	for _, src := range aggregatedPricingSources {
		switch src.id {
		case "models.dev-all":
			mergeOfficialReferences(out, modelsDev)
		case "litellm":
			mergeOfficialReferences(out, litellm)
		}
	}
	require.InDelta(t, 0.66, out["shared"]["model_ratio"], 1e-9,
		"models.dev must win over LiteLLM for the same model")
}

func TestParseOfficialTokenTablesSeparates5mAnd1hCacheWrite(t *testing.T) {
	doc := `| Model | Base input tokens | 5m cache writes | 1h cache writes | Cache hits and refreshes | Output tokens |
| --- | --- | --- | --- | --- | --- |
| claude-opus-5 | $5 | $6.25 | $10 | $0.5 | $25 |`
	spec := officialTokenTableSpec{
		modelPattern:    officialGenericModelPattern,
		defaultCurrency: "USD",
	}
	prices := parseOfficialTokenTables(doc, spec)
	entry := prices["claude-opus-5"]
	require.InDelta(t, 2.5, entry["model_ratio"], 1e-9)
	require.InDelta(t, 0.1, entry["cache_ratio"], 1e-9)
	// 5m cache write = 6.25/5 = 1.25, 1h cache write = 10/5 = 2.
	// 两者必须分列；旧实现把 1h 列覆盖进 create_cache_ratio 得到 2。
	require.InDelta(t, 1.25, entry["create_cache_ratio"], 1e-9)
	require.InDelta(t, 2, entry["create_cache_1h_ratio"], 1e-9)
}

func TestStepFunOfficialSourcesUseCnPricingDomain(t *testing.T) {
	var urls []string
	for _, source := range vendorOfficialSources {
		if source.id == "stepfun" {
			urls = source.urls
			break
		}
	}
	require.NotEmpty(t, urls)
	require.Contains(t, urls, stepfunPricingURL)
	require.Contains(t, urls, stepfunWelcomeURL)
	require.Contains(t, urls, stepfunIntlDocsURL)
	require.Contains(t, stepfunPricingURL, "platform.stepfun.cn")
	require.Contains(t, stepfunWelcomeURL, "platform.stepfun.cn")
	for _, url := range urls {
		require.NotContains(t, url, "platform.stepfun.com")
	}
}

// 官网价格单元格自带币种标注（元/美元），必须优先于按区域的推断。
// 阿里国际站（新加坡/欧洲/美国）表格里仍以 CNY 计价，若按区域猜成 USD，
// 11.743 CNY 会被当成 11.743 USD，qwen-max 官方倍率从 0.18 膨胀到 5.87，
// 定价页因此显示 -97% 的虚假折扣。这里锁定"明确标注优先于推断"。
func TestBailianPriceCurrencyPrefersExplicitCellLabel(t *testing.T) {
	// 单元格明确写了 CNY，即使区域被推断为 USD，也必须按 CNY 处理。
	require.Equal(t, "CNY", bailianPriceCurrency(
		BailianPrice{Type: "input_token", Price: "11.743", PriceUnit: "每百万tokens", Currency: "CNY"},
		"USD",
	))
	// 单元格明确写了 USD，即使区域被推断为 CNY，也必须按 USD 处理。
	require.Equal(t, "USD", bailianPriceCurrency(
		BailianPrice{Type: "input_token", Price: "1.6", PriceUnit: "每百万tokens", Currency: "USD"},
		"CNY",
	))
	// 只有单元格没标注币种时才回退到区域推断。
	require.Equal(t, "USD", bailianPriceCurrency(
		BailianPrice{Type: "input_token", Price: "1.6", PriceUnit: "每百万tokens"},
		"USD",
	))
}

// 同一模型出现在多个区域表时，选择必须确定性：北京站优先，避免 Go map
// 随机遍历让 ap-southeast-1 的价格覆盖 cn-beijing 的权威价。
func TestBailianRegionOrderPutsBeijingFirst(t *testing.T) {
	require.Less(t, bailianRegionOrder(BailianRegionBeijing), bailianRegionOrder(BailianRegionHongKong))
	require.Less(t, bailianRegionOrder(BailianRegionHongKong), bailianRegionOrder(BailianRegionSingapore))
	require.Equal(t, 0, bailianRegionOrder(BailianRegionBeijing))
}

// 端到端锁定：真实官网 markdown 解析出的 qwen-max 官方倍率必须是 CNY→USD
// 换算后的量级（~0.18），而不是把国际站 CNY 数字当 USD 的 5.87。
func TestAlibabaVendorQwenMaxCNYConverted(t *testing.T) {
	out, err := fetchAlibabaOfficialReference(t.Context(), alibabaChinaPricingURL+".md")
	if err != nil {
		t.Skipf("official page unavailable: %v", err)
	}
	entry, ok := out["qwen-max"]
	require.True(t, ok, "qwen-max must be present in the official Alibaba reference")
	// 官网 cn-beijing qwen-max 输入价约 2.4 CNY/M；换算成倍率约 2.4/6.67/2≈0.18。
	// 上界 0.5 远低于错误值 5.87，能稳定识别"CNY 当 USD"的回归。
	require.Greater(t, entry["model_ratio"], 0.0)
	require.Less(t, entry["model_ratio"], 0.5, "qwen-max official ratio must be CNY-converted, not inflated")
}

// A converted CNY/RMB amount is not the raw USD amount published by the vendor.
// Until the parser carries per-dimension raw currency and FX evidence, it must
// remain a reference-only value and cannot acquire the VENDOR_PAGE attestation.
func TestOfficialReferenceProvenanceRejectsConvertedNonUSDAmounts(t *testing.T) {
	doc := OfficialFetchEvidence{
		URL:                         "https://bigmodel.cn/pricing",
		ResponseHash:                "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		FetchedAt:                   1730000000,
		NonUSDPriceCurrencyDetected: true,
	}
	entry := map[string]float64{officialInputPer1MField: 0.35}
	provenance := officialReferenceProvenance(
		model.OfficialReferenceVendorPage, "zai", "glm-5", entry, doc, true,
	)
	require.NotNil(t, provenance)
	require.False(t, provenance.AbsoluteAmounts)
	require.False(t, provenance.IsVendorPage(),
		"normalized USD must not be mislabeled as the vendor's original raw currency amount")
}

func TestContainsNonUSDPriceCurrency(t *testing.T) {
	for _, body := range []string{
		"¥2.4 / 1M tokens",
		"￥2.4 / 1M tokens",
		"2.4 元/百万 tokens",
		"Price: CNY 2.4",
		"Price: RMB 2.4",
		"Price: €2.4",
		"Price: £2.4",
		"Price: INR 2.4",
		"price: &yen;2.4",
	} {
		require.True(t, containsNonUSDPriceCurrency(body), "body=%q", body)
	}
	for _, body := range []string{
		"Input: $2.4 / 1M tokens",
		"Input: USD 2.4 / 1M tokens",
		"Audio input price: $0.2 per second",
	} {
		require.False(t, containsNonUSDPriceCurrency(body), "body=%q", body)
	}
}

// The bounded audit ring must not break source provenance after its first 128
// fetches, and concurrent vendors must never borrow each other's page hash.
func TestOfficialFetchEvidenceUsesMonotonicSequenceAndRequestedURL(t *testing.T) {
	resetOfficialFetchEvidenceForTest()
	t.Cleanup(resetOfficialFetchEvidenceForTest)

	for i := 0; i < officialFetchEvidenceLimit; i++ {
		recordOfficialFetchEvidence(OfficialFetchEvidence{
			URL:          "https://vendor.example/old",
			ResponseHash: "old-hash",
			FetchedAt:    1730000000,
		})
	}
	mark := officialFetchEvidenceMark()

	recordOfficialFetchEvidence(OfficialFetchEvidence{
		URL:          "https://other-vendor.example/pricing",
		ResponseHash: "other-hash",
		FetchedAt:    1730000001,
	})
	_, ok := latestOfficialFetchEvidenceSince(mark, "https://vendor.example/pricing")
	require.False(t, ok, "a concurrent source's document must not be attached to this vendor")

	recordOfficialFetchEvidence(OfficialFetchEvidence{
		URL:          "https://vendor.example/pricing.md",
		ResponseHash: "matching-hash",
		FetchedAt:    1730000002,
	})
	got, ok := latestOfficialFetchEvidenceSince(mark, "https://vendor.example/pricing")
	require.True(t, ok, "a request after ring-buffer rollover must still be discoverable")
	require.Equal(t, "https://vendor.example/pricing.md", got.URL)
	require.Equal(t, "matching-hash", got.ResponseHash)
	require.Greater(t, got.Sequence, mark)
}

// A document larger than the parser limit must be rejected instead of parsing
// a 16 MiB prefix and attesting it as a complete vendor price list.
func TestOfficialPricingDocumentRejectsOversizedResponse(t *testing.T) {
	resetOfficialFetchEvidenceForTest()
	t.Cleanup(resetOfficialFetchEvidenceForTest)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		_, _ = w.Write([]byte(strings.Repeat("x", officialPricingDocumentMaxBytes+1)))
	}))
	defer server.Close()

	mark := officialFetchEvidenceMark()
	_, err := fetchOfficialPricingDocumentOnce(context.Background(), server.URL)
	require.ErrorContains(t, err, "exceeds")
	_, ok := latestOfficialFetchEvidenceSince(mark, server.URL)
	require.False(t, ok, "truncated bytes must never become successful provenance")

	officialFetchEvidenceMu.Lock()
	defer officialFetchEvidenceMu.Unlock()
	require.NotEmpty(t, officialFetchEvidence)
	last := officialFetchEvidence[len(officialFetchEvidence)-1]
	require.Contains(t, last.Reason, "exceeds 16 MiB")
	require.Empty(t, last.ResponseHash)
}

// Explicit currency labels must survive parsing, including Chinese currency
// units. Treating JPY/CNY as the page's default currency creates plausible but
// false official prices even though the document-level evidence gate later marks them stale.
func TestParseOfficialMoneyPreservesExplicitCurrency(t *testing.T) {
	cases := []struct {
		cell            string
		defaultCurrency string
		wantCurrency    string
		wantOK          bool
	}{
		{"¥2.4", "CNY", "CNY", true},
		{"¥2.4", "JPY", "JPY", true},
		{"¥2.4", "USD", "", false},
		{"2.4日元", "CNY", "JPY", true},
		{"2.4 日元", "CNY", "JPY", true},
		{"2.4人民币", "USD", "CNY", true},
		{"2.4 人民币", "USD", "CNY", true},
		{"2.4元", "USD", "CNY", true},
		{"EUR 2.4", "USD", "EUR", true},
		{"2.4 EUR", "USD", "EUR", true},
		{"£2.4", "USD", "GBP", true},
		{"₹2.4", "USD", "INR", true},
		{"$2.4", "USD", "USD", true},
		{"$2.4", "JPY", "USD", true},
		{"2.4", "CNY", "CNY", true},
	}
	for _, tc := range cases {
		t.Run(tc.cell+"/"+tc.defaultCurrency, func(t *testing.T) {
			amount, currency, ok := parseOfficialMoney(tc.cell, tc.defaultCurrency)
			require.Equal(t, tc.wantOK, ok)
			if ok {
				require.Equal(t, tc.wantCurrency, currency)
				require.Equal(t, 2.4, amount)
			}
		})
	}
}
