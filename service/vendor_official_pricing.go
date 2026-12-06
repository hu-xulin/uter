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

// Official-price reference collectors.
//
// Every model has a first-hand price on its vendor or vendor-authorized
// pricing page. These collectors read the operator-supplied URLs and convert
// them into the same model -> field -> amount shape used by the plaza's
// official-price reference map. They are display/reference only: they never
// change a channel's billable price and never clear a needs_review gate.
//
// Two collections are kept apart:
//   - vendor pages, which outrank presets;
//   - aggregated databases (Models.dev / LiteLLM), which sit with the preset
//     layer and fill gaps the vendor pages do not publish.
package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// OfficialFetchEvidence is the auditable record of one official-price fetch.
// It is intentionally independent of the price payload: a rejected page must
// still leave evidence so the operator can see WHY a source went stale.
type OfficialFetchEvidence struct {
	URL                         string `json:"url"`
	HTTPStatus                  int    `json:"http_status"`
	ContentType                 string `json:"content_type"`
	ResponseHash                string `json:"response_hash"` // SHA256 of the raw body
	FetchedAt                   int64  `json:"fetched_at"`
	ParsedModelCount            int    `json:"parsed_model_count"`
	NonUSDPriceCurrencyDetected bool   `json:"non_usd_price_currency_detected,omitempty"`
	Reason                      string `json:"reason,omitempty"` // non-empty means rejected
	Sequence                    uint64 `json:"sequence,omitempty"`
}

const (
	officialFetchEvidenceLimit      = 128
	officialPricingDocumentMaxBytes = 16 << 20
)

var (
	officialFetchEvidenceMu       sync.Mutex
	officialFetchEvidence         []OfficialFetchEvidence
	officialFetchEvidenceSequence uint64
)

// recordOfficialFetchEvidence appends one immutable fetch record, keeping only
// the most recent entries so the registry cannot grow without bound.
func recordOfficialFetchEvidence(e OfficialFetchEvidence) {
	officialFetchEvidenceMu.Lock()
	defer officialFetchEvidenceMu.Unlock()
	officialFetchEvidenceSequence++
	e.Sequence = officialFetchEvidenceSequence
	officialFetchEvidence = append(officialFetchEvidence, e)
	if len(officialFetchEvidence) > officialFetchEvidenceLimit {
		officialFetchEvidence = append([]OfficialFetchEvidence(nil), officialFetchEvidence[len(officialFetchEvidence)-officialFetchEvidenceLimit:]...)
	}
}

// RecentOfficialFetchEvidence returns a snapshot of the most recent fetch
// evidence for the management/audit API. It never exposes credentials.
func RecentOfficialFetchEvidence() []OfficialFetchEvidence {
	officialFetchEvidenceMu.Lock()
	defer officialFetchEvidenceMu.Unlock()
	return append([]OfficialFetchEvidence(nil), officialFetchEvidence...)
}

func resetOfficialFetchEvidenceForTest() {
	officialFetchEvidenceMu.Lock()
	defer officialFetchEvidenceMu.Unlock()
	officialFetchEvidence = nil
	officialFetchEvidenceSequence = 0
}

// officialFetchEvidenceMark 返回单调递增的抓取序号，而不是有界切片长度。
// 环形证据列表达到上限后仍保持正确的 since 语义。
func officialFetchEvidenceMark() uint64 {
	officialFetchEvidenceMu.Lock()
	defer officialFetchEvidenceMu.Unlock()
	return officialFetchEvidenceSequence
}

// latestOfficialFetchEvidenceSince 返回 since 之后、与本次请求 URL 对应的最近
// 一次成功抓取。URL 过滤可避免并发采集不同厂商时，把另一厂商的文档哈希/URL
// 错配给当前模型；同时接受 fetchOfficialPricingDocument 的 .md 优先 URL。
func latestOfficialFetchEvidenceSince(since uint64, requestedURL string) (OfficialFetchEvidence, bool) {
	officialFetchEvidenceMu.Lock()
	defer officialFetchEvidenceMu.Unlock()
	requestedURL = strings.TrimSpace(requestedURL)
	markdownURL := requestedURL
	if requestedURL != "" && !strings.HasSuffix(strings.ToLower(requestedURL), ".md") {
		markdownURL += ".md"
	}
	for i := len(officialFetchEvidence) - 1; i >= 0; i-- {
		ev := officialFetchEvidence[i]
		if ev.Sequence <= since {
			continue
		}
		if ev.URL != requestedURL && ev.URL != markdownURL {
			continue
		}
		if strings.TrimSpace(ev.Reason) == "" && strings.TrimSpace(ev.ResponseHash) != "" &&
			strings.TrimSpace(ev.URL) != "" && ev.FetchedAt > 0 {
			return ev, true
		}
	}
	return OfficialFetchEvidence{}, false
}

// officialVendorPageID 标记厂商站点层里对第三方模型只是经销商的来源。
// 百炼帮助中心对 qwen/wan 等阿里自有模型是厂商官网，对 GLM、DeepSeek 只是
// 转售报价（§5.3）：同一页面不能因为「是官方站点」就晋升第三方模型的官方价。
var officialResellerSourceIDs = map[string]bool{"alibaba-cn": true, "alibaba-intl": true}

// officialReferenceProvenance 把一次文档抓取变成某个模型的出处断言。
// 只有站点层来源、且该来源确实是这个模型的厂商时才是 VENDOR_PAGE；金额必须
// 是页面发布的绝对标价（倍率换算价一律 AbsoluteAmounts=false）。
func officialReferenceProvenance(
	origin model.OfficialReferenceOrigin,
	sourceID string,
	modelName string,
	entry map[string]float64,
	doc OfficialFetchEvidence,
	haveDoc bool,
) *model.OfficialReferenceProvenance {
	if !haveDoc || len(entry) == 0 || origin == "" {
		return nil
	}
	// 百炼帮助中心对 qwen/wan 等阿里自有模型是厂商官网，对 GLM、DeepSeek 只是
	// 转售报价（§5.3）：同一页面不能因为「是官方站点」就晋升第三方模型的官方价。
	if origin == model.OfficialReferenceVendorPage && officialResellerSourceIDs[sourceID] &&
		!model.IsAlibabaOwnedBailianModel(modelName, "") {
		origin = model.OfficialReferenceAggregate
	}
	// Parser outputs currently keep normalized USD amounts, not the original
	// source-currency amount plus its FX snapshot. A page containing CNY/RMB
	// prices therefore cannot be attested as preserving raw absolute amounts:
	// marking those normalized USD values as RawCurrency=USD would fabricate
	// provenance. Keep the reference usable as an unverified derived value
	// until per-dimension raw currency/FX metadata is carried end-to-end.
	absolute := !doc.NonUSDPriceCurrencyDetected && (hasOfficialAbsoluteTokenPrice(entry) ||
		entry["official_price_per_second"] > 0 ||
		entry["official_price_per_image"] > 0 ||
		entry["model_price"] > 0)
	return &model.OfficialReferenceProvenance{
		Origin:          origin,
		SourceID:        sourceID,
		SourceURL:       doc.URL,
		ContentHash:     doc.ResponseHash,
		FetchedAt:       doc.FetchedAt,
		AbsoluteAmounts: absolute,
	}
}

// cloneOfficialReferenceProvenance 复制出处断言，快照之间不共享同一条记录。
func cloneOfficialReferenceProvenance(
	refs map[string]model.OfficialReferenceProvenance,
) map[string]model.OfficialReferenceProvenance {
	if len(refs) == 0 {
		return nil
	}
	out := make(map[string]model.OfficialReferenceProvenance, len(refs))
	for name, ref := range refs {
		out[name] = ref
	}
	return out
}

const (
	// OFFICIAL PROVIDERS — operator-authorized pricing/model pages.
	alibabaChinaPricingURL = "https://help.aliyun.com/zh/model-studio/model-pricing"
	alibabaChinaModelsURL  = "https://help.aliyun.com/zh/model-studio/getting-started/models"
	alibabaChinaQwenURL    = "https://help.aliyun.com/zh/model-studio/developer-reference/use-qwen-by-calling-api"
	alibabaIntlPricingURL  = "https://www.alibabacloud.com/help/en/model-studio/model-pricing"
	alibabaIntlQwenURL     = "https://www.alibabacloud.com/help/en/model-studio/use-qwen-by-calling-api"

	deepseekDocsURL     = "https://api-docs.deepseek.com/"
	deepseekModelsURL   = "https://api-docs.deepseek.com/api/list-models"
	deepseekPricingURL  = "https://api-docs.deepseek.com/quick_start/pricing.md"
	anthropicDocsURL    = "https://docs.anthropic.com/en/docs/get-started"
	anthropicModelsURL  = "https://docs.anthropic.com/en/docs/about-claude/models/overview"
	anthropicPricingURL = "https://docs.anthropic.com/en/docs/about-claude/pricing.md"
	geminiDocsURL       = "https://ai.google.dev/gemini-api/docs/quickstart"
	geminiModelsURL     = "https://ai.google.dev/gemini-api/docs/models"
	geminiPricingURL    = "https://ai.google.dev/gemini-api/docs/pricing.md"
	openAIDocsURL       = "https://developers.openai.com/api/docs/quickstart"
	openAIModelsURL     = "https://developers.openai.com/api/docs/models"
	openAIPricingURL    = "https://developers.openai.com/api/docs/pricing"
	moonshotDocsURL     = "https://platform.moonshot.cn/docs"
	kimiDocsURL         = "https://platform.kimi.com/docs"
	kimiPricingURL      = "https://platform.kimi.com/docs/pricing/chat"
	kimiPricingHTMLURL  = kimiPricingURL
	minimaxCnURL        = "https://platform.minimaxi.com/"
	minimaxDocsURL      = "https://platform.minimax.io/docs"
	minimaxPricingURL   = "https://platform.minimax.io/docs/pricing/overview.md"
	zaiDocsURL          = "https://docs.bigmodel.cn/"
	zaiCnPricingURL     = "https://bigmodel.cn/pricing"
	// bigmodelCnPricingURL is Zhipu's authoritative mainland price page. It is
	// the only GLM reference that publishes the cache-hit price (¥2 per million
	// for GLM-5.2/5.3 = 0.25 of the ¥8 input), so it must be fetched before the
	// z.ai international table. Otherwise a GLM row resolved from the Alibaba
	// reseller (input/output only) gets its cache_ratio spliced from z.ai's
	// USD prices by the downstream dimension fill — a mixed-currency price no
	// single source publishes. See TestZaiSourcePrefersMainlandCacheDimension.
	bigmodelCnPricingURL = "https://docs.bigmodel.cn/cn/guide/start/pricing.md"
	zaiDocsRootURL       = "https://docs.z.ai/"
	zaiPricingURL        = "https://docs.z.ai/guides/overview/pricing.md"
	volcenginePricingURL = "https://www.volcengine.com/docs/82379/1263482"
	volcengineModelsURL  = "https://www.volcengine.com/docs/82379/1330310"
	volcengineIntroURL   = "https://www.volcengine.com/docs/82379/1099320"
	byteplusDocsURL      = "https://docs.byteplus.com/en/docs/ModelArk/Introduction"
	byteplusPricingURL   = "https://www.byteplus.com/en/product/modelark/pricing"
	metaDocsURL          = "https://dev.meta.ai/docs/overview"
	metaPricingURL       = "https://dev.meta.ai/docs/pricing-rate-limits"
	metaLlamaURL         = "https://llama.developer.meta.com/"
	stepfunWelcomeURL    = "https://platform.stepfun.cn/docs/zh/welcome.md"
	stepfunPricingURL    = "https://platform.stepfun.cn/docs/zh/guides/pricing/details.md"
	stepfunIntlDocsURL   = "https://platform.stepfun.ai/docs"
	antLingDocsURL       = "https://developer.ant-ling.com/"
	antLingPricingURL    = "https://developer.ant-ling.com/en/docs/models/price/"
	tencentPricingURL    = "https://cloud.tencent.com/document/product/1729/101832"
	tencentModelsURL     = "https://cloud.tencent.com/document/product/1729/101848"
	tencentIntroURL      = "https://cloud.tencent.com/document/product/1729/97731"

	// AGGREGATED PRICE DATABASES.
	modelsDevAPIPricingURL = "https://models.dev/api.json?type=all"
	modelsDevModelsURL     = "https://models.dev/models.json?type=all"
	modelsDevGitHubURL     = "https://github.com/anomalyco/models.dev"
	litellmPriceMapURL     = "https://raw.githubusercontent.com/BerriAI/litellm/main/model_prices_and_context_window.json"
	litellmCostMapDocsURL  = "https://docs.litellm.ai/docs/proxy/model_cost_map"
)

const vendorOfficialPricingCacheTTL = 15 * time.Minute

// 官方价缓存新鲜度。STALE 是刷新失败后保留的 last-known-good，可展示但
// 不得作为最新价；超过硬过期后一律拒绝自动定价。
type officialPriceFreshness string

const (
	officialPriceFresh   officialPriceFreshness = "FRESH"
	officialPriceStale   officialPriceFreshness = "STALE"
	officialPriceExpired officialPriceFreshness = "EXPIRED"
)

// officialPricingHardExpiry 是 STALE 宽限上限：超过此时长即使刷新失败也
// 不再提供官方价，避免旧快照无限期冒充最新价。
const officialPricingHardExpiry = 24 * time.Hour

// officialPricingSource is one independently cached source. `urls` is ordered:
// the first page that yields prices wins, later pages only fill gaps. Docs pages
// without price tables are kept in the list for traceability and as fallbacks.
type officialPricingSource struct {
	id    string
	urls  []string
	fetch func(context.Context, string) (map[string]map[string]float64, error)
	post  func(context.Context, map[string]map[string]float64) error
	// detailVendor, when set, enables per-model detail-page harvesting for the
	// vendor. Detail pages belong to the SAME official source as the aggregate
	// table; they replace same-named entries in place because a model's own page
	// publishes the full dimension matrix the compact table omits. They never
	// leak into cross-source dimension splicing.
	detailVendor string
}

// vendorOfficialSources is ordered by authority: a model's own vendor page
// outranks a marketplace that merely resells it. DeepSeek's own pricing page
// and Zhipu's own bigmodel.cn page therefore precede Alibaba Cloud's model
// studio, which resells both GLM and DeepSeek models but publishes no cache
// price for them. Keeping the reseller first produced mixed-source rows: the
// reseller's input/output (no cache) spliced with the international vendor's
// cache ratio in a different currency (glm-5 cache_ratio 0.1857 instead of
// bigmodel.cn's 0.25, deepseek-v4-pro cache ratio grafted from Models.dev).
var vendorOfficialSources = []officialPricingSource{
	{id: "deepseek", urls: []string{deepseekPricingURL, deepseekModelsURL + ".md", deepseekDocsURL}, fetch: fetchDeepSeekOfficialReference},
	{id: "zai", urls: []string{bigmodelCnPricingURL, zaiPricingURL, zaiCnPricingURL, zaiDocsRootURL, zaiDocsURL}, fetch: fetchZaiOfficialReference},
	{id: "alibaba-cn", urls: []string{alibabaChinaPricingURL + ".md", alibabaChinaModelsURL + ".md", alibabaChinaQwenURL + ".md"}, fetch: fetchAlibabaOfficialReference},
	{id: "alibaba-intl", urls: []string{alibabaIntlPricingURL + ".md", alibabaIntlQwenURL + ".md"}, fetch: fetchAlibabaOfficialReference},
	{id: "anthropic", urls: []string{anthropicPricingURL, anthropicModelsURL + ".md", anthropicDocsURL}, fetch: fetchMarkdownTableOfficialReference, detailVendor: vendorDetailAnthropic},
	{id: "google-gemini", urls: []string{geminiPricingURL, geminiModelsURL + ".md", geminiDocsURL}, fetch: fetchGeminiOfficialReference, detailVendor: vendorDetailGemini},
	{id: "openai", urls: []string{openAIPricingURL + ".md", openAIPricingURL, openAIModelsURL, openAIDocsURL}, fetch: fetchMarkdownTableOfficialReference, detailVendor: vendorDetailOpenAI},
	{id: "moonshot-kimi", urls: []string{kimiPricingHTMLURL, kimiDocsURL + ".md", moonshotDocsURL}, fetch: fetchKimiOfficialReference},
	{id: "minimax", urls: []string{minimaxPricingURL, minimaxDocsURL + ".md", minimaxCnURL}, fetch: fetchMinimaxOfficialReference},
	{id: "bytedance", urls: []string{byteplusPricingURL, volcenginePricingURL, volcengineModelsURL, volcengineIntroURL, byteplusDocsURL}, fetch: fetchMarkdownTableOfficialReference},
	{id: "meta", urls: []string{metaPricingURL, metaDocsURL, metaLlamaURL}, fetch: fetchMarkdownTableOfficialReference},
	{id: "stepfun", urls: []string{stepfunPricingURL, stepfunWelcomeURL, stepfunIntlDocsURL}, fetch: fetchStepFunOfficialReference},
	{id: "ant-ling", urls: []string{antLingPricingURL, antLingPricingURL + ".md", antLingDocsURL}, fetch: fetchMarkdownTableOfficialReference},
	{id: "tencent", urls: []string{tencentPricingURL, tencentModelsURL, tencentIntroURL}, fetch: fetchMarkdownTableOfficialReference},
}

// aggregatedPricingSources is ordered by acquisition priority: models.dev is
// the primary reference, LiteLLM fills the names it does not carry. Both the
// acquisition order (mergeOfficialReferences is first-wins over this slice)
// and the accuracy order must put models.dev ahead of LiteLLM; a model covered
// by both must resolve to models.dev's price. The vendor-site sources are a
// separate, higher-priority layer (see vendorOfficialSources) and are merged
// before this aggregate in controller.resolveOfficialPrices.
var aggregatedPricingSources = []officialPricingSource{
	{
		id:   "models.dev-all",
		urls: []string{modelsDevAPIPricingURL, modelsDevModelsURL, modelsDevGitHubURL},
		// Gated fetch enforces source identity (OFFICIAL_PROVIDER + model-family
		// first-party) before a models.dev quote can enter the official reference.
		// Resellers / cloud-hosted / unknown providers are rejected and a missing
		// official provider no longer falls back to the cheapest third-party quote.
		fetch: fetchModelsDevAllOfficialReferenceGated,
		post:  applyModelsDevAliases,
	},
	{id: "litellm", urls: []string{litellmPriceMapURL, litellmCostMapDocsURL}, fetch: fetchLiteLLMOfficialReference},
}

type officialReferenceCacheEntry struct {
	fetchedAt time.Time
	prices    map[string]map[string]float64
	// refs 是采集层在解析成功那一刻给出的逐模型出处断言（厂商页面 URL、
	// 文档哈希、抓取时间、金额是否为页面绝对标价）。它只在内存中存在，
	// 落库时随写入记录传递，客户端与历史 JSON 都无法自我申报（§10 H1）。
	refs map[string]model.OfficialReferenceProvenance
	// freshness 在读取时按 fetchedAt 计算；此字段保留最近一次刷新结果的
	// 可审计状态，供管理端展示 STALE 回退与最近一次刷新错误。
	freshness   officialPriceFreshness
	lastError   string
	parsedCount int
}

type officialReferenceCache struct {
	mu         sync.Mutex
	entries    map[string]officialReferenceCacheEntry
	refreshing map[string]bool
	// origin 声明该缓存层是否有资格构成厂商一手出处：站点层是 VENDOR_PAGE，
	// 聚合层（models.dev / LiteLLM）只是第三方汇编，永远是 AGGREGATE。
	// 未显式声明的缓存（含测试构造）一律按非厂商层处理，fail-closed。
	origin model.OfficialReferenceOrigin
}

var (
	vendorOfficialCache = &officialReferenceCache{
		entries: map[string]officialReferenceCacheEntry{}, refreshing: map[string]bool{},
		origin: model.OfficialReferenceVendorPage,
	}
	aggregatedOfficialCache = &officialReferenceCache{
		entries: map[string]officialReferenceCacheEntry{}, refreshing: map[string]bool{},
		origin: model.OfficialReferenceAggregate,
	}
	vendorOfficialURLMu        sync.RWMutex
	vendorOfficialURLOverrides = map[string][]string{}
)

// VendorOfficialReference refreshes and merges every vendor page. Exported for
// startup warming and for callers that can afford a synchronous fetch.
func VendorOfficialReference(ctx context.Context) map[string]map[string]float64 {
	return collectOfficialReferences(ctx, vendorOfficialSources, vendorOfficialCache)
}

// AggregatedOfficialReference refreshes and merges Models.dev / LiteLLM.
func AggregatedOfficialReference(ctx context.Context) map[string]map[string]float64 {
	return collectOfficialReferences(ctx, aggregatedPricingSources, aggregatedOfficialCache)
}

// CachedVendorOfficialReference is the non-blocking request-path entry point.
// A cold cache returns an empty map and schedules a background refresh so the
// pricing page never waits on a multi-megabyte vendor document.
func CachedVendorOfficialReference() map[string]map[string]float64 {
	return cachedOfficialReferences(vendorOfficialSources, vendorOfficialCache)
}

// CachedAggregatedOfficialReference mirrors CachedVendorOfficialReference for
// the aggregated preset layer.
func CachedAggregatedOfficialReference() map[string]map[string]float64 {
	return cachedOfficialReferences(aggregatedPricingSources, aggregatedOfficialCache)
}

// WarmOfficialPricingReferences starts both collectors at boot. It is
// fire-and-forget; failures are cached as misses and retried on the next TTL.
func WarmOfficialPricingReferences() {
	go VendorOfficialReference(context.Background())
	go AggregatedOfficialReference(context.Background())
}

func collectOfficialReferences(
	ctx context.Context,
	sources []officialPricingSource,
	cache *officialReferenceCache,
) map[string]map[string]float64 {
	var wg sync.WaitGroup
	results := make([]map[string]map[string]float64, len(sources))
	for i := range sources {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			results[index] = refreshOfficialSource(ctx, sources[index], cache)
		}(i)
	}
	wg.Wait()
	out := map[string]map[string]float64{}
	for _, prices := range results {
		mergeOfficialReferences(out, prices)
	}
	return out
}

func cachedOfficialReferences(
	sources []officialPricingSource,
	cache *officialReferenceCache,
) map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	for _, source := range sources {
		key := officialSourceKey(source)
		// 展示路径允许 STALE 的 last-known-good：刷新失败时官方价不能
		// 凭空消失。STALE 记录在缓存条目上可见；真正自动定价走更严格的
		// FRESH-only 路径（theoreticalQuota/采样校验），不受此回退影响。
		prices, freshness := cache.snapshotWithFreshness(key)
		if freshness != officialPriceExpired {
			mergeOfficialReferences(out, prices)
			if freshness == officialPriceStale {
				go refreshOfficialSource(context.Background(), source, cache)
				continue
			}
			continue
		}
		go refreshOfficialSource(context.Background(), source, cache)
	}
	return out
}

// snapshotOfficialReferences reads only already-warmed FRESH cache entries and
// never schedules a refresh. Theoretical-quota and automatic-pricing callers
// use this strict path so a stale quote cannot authorize a new charge.
func snapshotOfficialReferences(
	sources []officialPricingSource,
	cache *officialReferenceCache,
) map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	for _, source := range sources {
		if prices, ok := cache.snapshot(officialSourceKey(source)); ok {
			mergeOfficialReferences(out, prices)
		}
	}
	return out
}

// snapshotOfficialReferencesAllowStale reads already-warmed cache entries and
// accepts STALE last-known-good quotes inside the hard-expiry window. It never
// schedules a network refresh: request-path budget clamping must stay offline.
// A failed background refresh must not turn a known price into "unknown" and
// hard-block every paid probe, but EXPIRED/cold entries still fail closed.
func snapshotOfficialReferencesAllowStale(
	sources []officialPricingSource,
	cache *officialReferenceCache,
) map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	for _, source := range sources {
		prices, freshness := cache.snapshotWithFreshness(officialSourceKey(source))
		if freshness == officialPriceExpired {
			continue
		}
		mergeOfficialReferences(out, prices)
	}
	return out
}

func refreshOfficialSource(
	ctx context.Context,
	source officialPricingSource,
	cache *officialReferenceCache,
) map[string]map[string]float64 {
	key := officialSourceKey(source)
	if !cache.beginRefresh(key) {
		if prices, ok := cache.snapshot(key); ok {
			return prices
		}
		return nil
	}
	var prices map[string]map[string]float64
	var refs map[string]model.OfficialReferenceProvenance
	var err error
	defer func() { cache.finishRefresh(key, prices, refs, err) }()

	urls := officialSourceURLs(source)
	merged := map[string]map[string]float64{}
	mergedRefs := map[string]*model.OfficialReferenceProvenance{}
	var lastDoc OfficialFetchEvidence
	haveDoc := false
	for _, u := range urls {
		select {
		case <-ctx.Done():
			err = ctx.Err()
			return nil
		default:
		}
		mark := officialFetchEvidenceMark()
		found, fetchErr := source.fetch(ctx, u)
		if fetchErr != nil || len(found) == 0 {
			continue
		}
		doc, docOK := latestOfficialFetchEvidenceSince(mark, u)
		if docOK {
			lastDoc, haveDoc = doc, true
		}
		// Earlier URLs are the operator's preferred representation. Later URLs
		// may only add models the preferred page does not publish.
		// 出处断言与价格同批定型：先到先得，后续来源不得给已有模型换身份。
		// 本次抓取没有留下文档记录（桩化解析器）时不给出断言，宁可少验证。
		for name, entry := range found {
			if _, exists := merged[name]; exists {
				continue
			}
			mergedRefs[name] = officialReferenceProvenance(cache.origin, source.id, name, entry, doc, docOK)
		}
		mergeOfficialReferences(merged, found)
	}
	if source.post != nil {
		if postErr := source.post(ctx, merged); postErr != nil {
			// Alias enrichment is best-effort; the prices already parsed from
			// the authoritative price document remain usable.
			_ = postErr
		}
		// 别名条目复制自本来源的条目，出处即本文档；缺断言时按来源级文档补齐。
		for name, entry := range merged {
			if _, exists := mergedRefs[name]; exists {
				continue
			}
			mergedRefs[name] = officialReferenceProvenance(cache.origin, source.id, name, entry, lastDoc, haveDoc)
		}
	}
	if source.detailVendor != "" {
		// Per-model detail pages are the same official source in a richer form.
		// They REPLACE the compact table's entry for that model (never splice a
		// dimension from another source) because the model's own page is the
		// authoritative full price matrix. A fetch failure keeps the table value.
		if details, detailRefs, detailErr := collectVendorModelDetailReferences(ctx, source.detailVendor); detailErr == nil {
			for name, entry := range details {
				merged[name] = entry
				ref := detailRefs[name]
				if ref == nil {
					ref = officialReferenceProvenance(cache.origin, source.id, name, entry, lastDoc, haveDoc)
				}
				mergedRefs[name] = ref
			}
		}
		// Best-effort: a failed harvest keeps the aggregate table's prices,
		// matching the post-enrichment error policy above.
	}
	if len(merged) == 0 {
		err = fmt.Errorf("no official prices parsed from %s", source.id)
		return nil
	}
	prices = merged
	refs = make(map[string]model.OfficialReferenceProvenance, len(mergedRefs))
	for name, ref := range mergedRefs {
		if ref != nil {
			refs[name] = *ref
		}
	}
	return cloneOfficialReferences(prices)
}

// snapshotWithFreshness returns a cached price together with its freshness.
// TTL 以内的条目是 FRESH；TTL 之外、硬过期以内仍返回 last-known-good 并标
// STALE（刷新失败时官方价不得凭空消失）；超过硬过期返回 EXPIRED 且不可用。
func (c *officialReferenceCache) snapshotWithFreshness(key string) (map[string]map[string]float64, officialPriceFreshness) {
	prices, _, freshness := c.snapshotEntry(key)
	return prices, freshness
}

// snapshotEntry 克隆缓存条目并给出按 fetchedAt 计算的新鲜度。
// TTL 以内是 FRESH；TTL 之外、硬过期以内仍返回 last-known-good 并标 STALE
// （刷新失败时官方价不得凭空消失）；超过硬过期返回 EXPIRED 且不可用。
func (c *officialReferenceCache) snapshotEntry(key string) (
	map[string]map[string]float64,
	map[string]model.OfficialReferenceProvenance,
	officialPriceFreshness,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, nil, officialPriceExpired
	}
	age := time.Since(entry.fetchedAt)
	if age < 0 {
		age = 0
	}
	switch {
	case age < vendorOfficialPricingCacheTTL:
		return cloneOfficialReferences(entry.prices), cloneOfficialReferenceProvenance(entry.refs), officialPriceFresh
	case age < officialPricingHardExpiry:
		return cloneOfficialReferences(entry.prices), cloneOfficialReferenceProvenance(entry.refs), officialPriceStale
	default:
		return nil, nil, officialPriceExpired
	}
}

// snapshotProvenance 返回 FRESH 条目的价格与逐模型出处断言。
// STALE/EXPIRED 不给出处：出处断言是「本次抓取读到了哪份厂商文档」的写入期证明，
// 旧快照的抓取证据不能给新写入的价格授予官方标价身份（§10 H1）。
func (c *officialReferenceCache) snapshotProvenance(key string) (
	map[string]map[string]float64,
	map[string]model.OfficialReferenceProvenance,
) {
	prices, refs, freshness := c.snapshotEntry(key)
	if freshness != officialPriceFresh {
		return nil, nil
	}
	return prices, refs
}

func (c *officialReferenceCache) snapshot(key string) (map[string]map[string]float64, bool) {
	prices, freshness := c.snapshotWithFreshness(key)
	return prices, freshness == officialPriceFresh
}

func (c *officialReferenceCache) beginRefresh(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.refreshing[key] {
		return false
	}
	if c.refreshing == nil {
		c.refreshing = map[string]bool{}
	}
	c.refreshing[key] = true
	return true
}

// officialCoverageVerdict 是官方来源覆盖率门禁的判定结果。异常候选不激活，
// 只保留 last-known-good 并把原因写进缓存条目供管理端审查。
type officialCoverageVerdict struct {
	Publishable bool
	Reason      string
}

// checkOfficialCoverage 对照上次已发布快照检查本次解析结果。相对上次模型数
// 跌破 60%、或关键 price 维度缺失超过一半时，判定为不完整候选，禁止发布。
// 来源在解析非空后被当成新快照是页面结构变化最常见的中毒路径。
func checkOfficialCoverage(previous, candidate map[string]map[string]float64) officialCoverageVerdict {
	if len(candidate) == 0 {
		return officialCoverageVerdict{Reason: "COVERAGE_DROP: no models parsed"}
	}
	if len(previous) > 0 && len(candidate)*10 < len(previous)*6 {
		return officialCoverageVerdict{Reason: "COVERAGE_DROP: parsed model count collapsed"}
	}
	// 关键维度以「上次快照中多数模型都发布的维度」为准：不同来源发布的
	// 维度不同，硬编码一份白名单会误杀合法来源，也会漏掉新增维度骤降。
	frequency := map[string]int{}
	for _, entry := range previous {
		for key, value := range entry {
			if value > 0 {
				frequency[key]++
			}
		}
	}
	critical := make([]string, 0, len(frequency))
	for key, count := range frequency {
		if count*2 >= len(previous) {
			critical = append(critical, key)
		}
	}
	if len(critical) == 0 {
		critical = []string{"model_ratio"}
	}
	missing := 0
	for _, entry := range candidate {
		lost := false
		for _, key := range critical {
			if value, ok := entry[key]; !ok || value <= 0 {
				lost = true
				break
			}
		}
		if lost {
			missing++
		}
	}
	if len(candidate) > 0 && missing*2 >= len(candidate) {
		return officialCoverageVerdict{Reason: "DIMENSION_INCOMPLETE: key price dimension missing in most models"}
	}
	return officialCoverageVerdict{Publishable: true}
}

func (c *officialReferenceCache) finishRefresh(
	key string,
	prices map[string]map[string]float64,
	refs map[string]model.OfficialReferenceProvenance,
	err error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.refreshing, key)
	// A stale, timestamped price is preferable to dropping a known official
	// price during a transient fetch failure. A first failure stays a miss.
	// 刷新失败时保留原条目（含其 fetchedAt 与价格），并记录失败原因供管理端
	// 展示；读取侧据 fetchedAt 自动计算 FRESH/STALE/EXPIRED。
	if err != nil || len(prices) == 0 {
		if existing, ok := c.entries[key]; ok {
			if err != nil {
				existing.lastError = err.Error()
			} else {
				existing.lastError = "no prices parsed"
			}
			existing.freshness = officialPriceStale
			c.entries[key] = existing
		}
		return
	}
	if c.entries == nil {
		c.entries = map[string]officialReferenceCacheEntry{}
	}
	// 覆盖率门禁：解析非空仍需与上次快照比较。异常只保留候选与拒绝原因，
	// 不覆盖 ACTIVE 快照，避免页面结构变化后把残缺数据当新官方价发布。
	var previous map[string]map[string]float64
	if existing, ok := c.entries[key]; ok {
		previous = existing.prices
	}
	verdict := checkOfficialCoverage(previous, prices)
	if !verdict.Publishable {
		if existing, ok := c.entries[key]; ok {
			existing.lastError = verdict.Reason
			existing.freshness = officialPriceStale
			c.entries[key] = existing
		}
		return
	}
	c.entries[key] = officialReferenceCacheEntry{
		fetchedAt: time.Now(), prices: cloneOfficialReferences(prices),
		refs:      cloneOfficialReferenceProvenance(refs),
		freshness: officialPriceFresh, lastError: "", parsedCount: len(prices),
	}
}

func officialSourceKey(source officialPricingSource) string {
	return source.id + "|" + strings.Join(officialSourceURLs(source), ",")
}

func officialSourceURLs(source officialPricingSource) []string {
	vendorOfficialURLMu.RLock()
	defer vendorOfficialURLMu.RUnlock()
	if urls, ok := vendorOfficialURLOverrides[source.id]; ok && len(urls) > 0 {
		return append([]string(nil), urls...)
	}
	return append([]string(nil), source.urls...)
}

func setOfficialPricingURLForTest(id string, urls ...string) {
	vendorOfficialURLMu.Lock()
	defer vendorOfficialURLMu.Unlock()
	vendorOfficialURLOverrides[id] = append([]string(nil), urls...)
}

func resetOfficialPricingCachesForTest() {
	vendorOfficialURLMu.Lock()
	vendorOfficialURLOverrides = map[string][]string{}
	vendorOfficialURLMu.Unlock()
	for _, cache := range []*officialReferenceCache{vendorOfficialCache, aggregatedOfficialCache} {
		cache.mu.Lock()
		cache.entries = map[string]officialReferenceCacheEntry{}
		cache.refreshing = map[string]bool{}
		cache.mu.Unlock()
	}
}

func cloneOfficialReferences(in map[string]map[string]float64) map[string]map[string]float64 {
	out := make(map[string]map[string]float64, len(in))
	for model, entry := range in {
		fields := make(map[string]float64, len(entry))
		for key, value := range entry {
			fields[key] = value
		}
		out[model] = fields
	}
	return out
}

// mergeOfficialReferences keeps exactly one source per model. A model already
// present in dst belongs entirely to the higher-priority source: later sources
// may only add models that source does not carry. In particular a missing
// dimension is NOT filled from a lower-priority source — mixing dimensions from
// two price references would produce a price that no single source publishes
// and would break the single-source-of-truth rule.
func mergeOfficialReferences(dst, src map[string]map[string]float64) {
	for model, entry := range src {
		if existing, ok := dst[model]; ok && len(existing) > 0 {
			continue
		}
		dst[model] = entry
	}
}

func fetchOfficialPricingDocument(ctx context.Context, url string) (string, error) {
	// Prefer the Markdown sibling when this is an HTML page URL. Markdown pages
	// are structured tables the parsers can read reliably, unlike JS-rendered
	// HTML. A .md suffix is only accepted when the response is genuinely
	// Markdown: several sites serve HTML for any path (or 404), so those must
	// fall back to the original page rather than poison the parser.
	if !strings.HasSuffix(strings.ToLower(url), ".md") {
		if doc, mdErr := fetchOfficialPricingDocumentOnce(ctx, url+".md"); mdErr == nil && looksLikeMarkdown(doc) {
			return doc, nil
		}
	}
	return fetchOfficialPricingDocumentOnce(ctx, url)
}

// looksLikeMarkdown distinguishes a real Markdown document from an HTML page
// a site returned for a .md URL. JSON APIs are not Markdown and intentionally
// return false so they are fetched at their original URL.
func looksLikeMarkdown(doc string) bool {
	trimmed := strings.TrimSpace(doc)
	if trimmed == "" {
		return false
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "<!doctype") || strings.HasPrefix(lower, "<html") {
		return false
	}
	for _, line := range strings.Split(trimmed, "\n") {
		l := strings.TrimSpace(line)
		if l == "" {
			continue
		}
		return strings.HasPrefix(l, "#") || strings.HasPrefix(l, ">") ||
			strings.HasPrefix(l, "|") || l == "---"
	}
	return false
}

func fetchOfficialPricingDocumentOnce(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("build pricing request: %w", err)
	}
	req.Header.Set("Accept", "text/html, text/markdown, application/json, text/plain;q=0.9, */*;q=0.8")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		recordOfficialFetchEvidence(OfficialFetchEvidence{
			URL: url, FetchedAt: time.Now().Unix(), Reason: "fetch error: " + err.Error(),
		})
		return "", fmt.Errorf("fetch pricing page: %w", err)
	}
	defer resp.Body.Close()
	contentType := resp.Header.Get("Content-Type")
	body, err := io.ReadAll(io.LimitReader(resp.Body, officialPricingDocumentMaxBytes+1))
	if err != nil {
		recordOfficialFetchEvidence(OfficialFetchEvidence{
			URL: url, HTTPStatus: resp.StatusCode, ContentType: contentType,
			FetchedAt: time.Now().Unix(), Reason: "read error: " + err.Error(),
		})
		return "", fmt.Errorf("read pricing page: %w", err)
	}
	if len(body) > officialPricingDocumentMaxBytes {
		// Never parse a truncated document: a valid-looking prefix can omit
		// later model rows and then be falsely attested as the complete price list.
		recordOfficialFetchEvidence(OfficialFetchEvidence{
			URL: url, HTTPStatus: resp.StatusCode, ContentType: contentType,
			FetchedAt: time.Now().Unix(), Reason: "pricing document exceeds 16 MiB limit",
		})
		return "", fmt.Errorf("pricing page exceeds %d-byte limit", officialPricingDocumentMaxBytes)
	}
	sum := sha256.Sum256(body)
	bodyText := string(body)
	evidence := OfficialFetchEvidence{
		URL: url, HTTPStatus: resp.StatusCode, ContentType: contentType,
		ResponseHash: hex.EncodeToString(sum[:]), FetchedAt: time.Now().Unix(),
		NonUSDPriceCurrencyDetected: containsNonUSDPriceCurrency(bodyText),
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		evidence.Reason = fmt.Sprintf("HTTP %d", resp.StatusCode)
		recordOfficialFetchEvidence(evidence)
		return "", fmt.Errorf("pricing page returned HTTP %d", resp.StatusCode)
	}
	// HTTP 200 也可能是登录页/错误页。HTML 响应若带明显登录/错误特征且
	// 不含价格表结构，必须拒绝，不能把错误页喂给解析器产出残缺价格。
	if reason := looksLikeNonPricingErrorPage(contentType, string(body)); reason != "" {
		evidence.Reason = reason
		recordOfficialFetchEvidence(evidence)
		return "", fmt.Errorf("pricing page rejected: %s", reason)
	}
	recordOfficialFetchEvidence(evidence)
	return string(body), nil
}

// containsNonUSDPriceCurrency detects source-currency markers that mean the
// parsed amount may have been converted before it reaches the ratio cache.
// Until parsers retain each dimension's original amount and FX snapshot, these
// documents must not be promoted to raw-absolute official evidence.
func containsNonUSDPriceCurrency(body string) bool {
	lower := strings.ToLower(body)
	for _, marker := range []string{
		"¥", "￥", "&yen;", "&#165;", "&#x00a5;", "&#20803;",
		"元", "\\u5143", "元/百万", "元／百万", "元 / 百万",
		"€", "£", "₹", "₩", "₽", "hk$", "s$", "a$", "c$",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	// Match currency codes as whole alphabetic tokens. A substring check for
	// "AUD", for example, would incorrectly classify ordinary "audio" pricing
	// documentation as non-USD.
	for _, token := range strings.FieldsFunc(lower, func(r rune) bool {
		return r < 'a' || r > 'z'
	}) {
		switch token {
		case "cny", "rmb", "yuan", "eur", "gbp", "jpy", "krw", "inr",
			"aud", "cad", "sgd", "hkd", "chf", "brl", "mxn", "nzd",
			"twd", "thb", "idr", "myr", "php":
			return true
		}
	}
	return false
}

// looksLikeNonPricingErrorPage detects a 200-OK page that is actually a login,
// challenge or error page rather than a price document. It is deliberately
// conservative: only explicit auth/error markers in an HTML body trigger it,
// and any table marker keeps the page eligible for parsing.
func looksLikeNonPricingErrorPage(contentType, body string) string {
	lower := strings.ToLower(body)
	if !strings.Contains(strings.ToLower(contentType), "html") && !strings.HasPrefix(strings.TrimSpace(lower), "<!doctype") && !strings.Contains(lower, "<html") {
		return "" // JSON / Markdown are parsed by their own rules
	}
	// A real price table is present; do not reject it on incidental wording.
	if strings.Contains(lower, "<table") || strings.Contains(lower, "| input") || strings.Contains(lower, "price") {
		return ""
	}
	for _, marker := range []string{"sign in", "log in", "password", "captcha", "access denied", "404", "not found", "verify you are human"} {
		if strings.Contains(lower, marker) {
			return "error/login page: contains " + marker
		}
	}
	return ""
}

// OfficialPriceFXStatus is the explicit outcome of converting a non-USD
// official page amount into USD. A formal price may only be published when the
// status is FX_OK; any other status keeps the raw evidence but suppresses the
// normalized USD price so a missing/expired/unverified rate never becomes a
// zero or guessed official price.
type OfficialPriceFXStatus string

const (
	FXOK                  OfficialPriceFXStatus = "FX_OK"
	FXMissing             OfficialPriceFXStatus = "FX_MISSING"
	FXExpired             OfficialPriceFXStatus = "FX_EXPIRED"
	FXSourceUnverified    OfficialPriceFXStatus = "FX_SOURCE_UNVERIFIED"
	FXDirectionMismatch   OfficialPriceFXStatus = "FX_DIRECTION_MISMATCH"
	FXAmountParseFailed   OfficialPriceFXStatus = "AMOUNT_PARSE_FAILED"
	FXCurrencyUnknown     OfficialPriceFXStatus = "CURRENCY_UNKNOWN"
	FXUnsupportedCurrency OfficialPriceFXStatus = "FX_UNSUPPORTED_CURRENCY"
)

// toUSDAmountDecimal converts supported source currencies into USD with exact
// decimal arithmetic. operation_setting.USDExchangeRate is specifically USD→CNY,
// not a universal FX rate. Unsupported currencies must never be divided by the
// CNY rate; they return a status until a currency-specific FX source is wired.
func toUSDAmountDecimal(
	value decimal.Decimal,
	currency string,
	rate decimal.Decimal,
) (decimal.Decimal, OfficialPriceFXStatus) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		return decimal.Zero, FXCurrencyUnknown
	}
	if value.IsNegative() {
		return decimal.Zero, FXAmountParseFailed
	}
	if currency == "USD" {
		return value, FXOK
	}
	if currency != "CNY" && currency != "RMB" {
		return decimal.Zero, FXUnsupportedCurrency
	}
	if !rate.IsPositive() {
		return decimal.Zero, FXMissing
	}
	// 方向：rate 是 USD→CNY（1 USD = rate 元），故人民币金额除以该汇率。
	return value.Div(rate), FXOK
}

// toUSDAmount is the display/reference facade used by the existing ratio
// parsers. Its output feeds only float64 ratios (model_ratio/completion_ratio),
// never a billable Money amount. The division is now done in Decimal to avoid
// float64 rate error; a missing rate still fails closed to 0, but formal
// evidence paths must use toUSDAmountDecimal and check the status.
func toUSDAmount(value float64, currency string) float64 {
	if value <= 0 || strings.EqualFold(strings.TrimSpace(currency), "USD") {
		return value
	}
	rate := decimal.NewFromFloat(operation_setting.USDExchangeRate)
	result, status := toUSDAmountDecimal(decimal.NewFromFloat(value), currency, rate)
	if status != FXOK {
		return 0
	}
	out, _ := result.Float64()
	return out
}

// 官方参考价的绝对金额键（缺陷 A）。
//
// 参考链过去只保存倍率：Anthropic 发布的 $3/$15 每百万 token 在采集阶段就被压成
// model_ratio=1.5、completion_ratio=5，行身份随即降级为 OFFICIAL_RATIO，之后无论
// 来源多可靠都回不到 OFFICIAL_LIST。厂商页面发布的是绝对美元标价，因此写倍率的
// 同时必须保留同一次解析、同一份文档、同一币种的绝对金额；官方价身份仍然只在
// 采集层给出「厂商自有页面 + 文档哈希」出处断言时才成立（§10 硬约束 H1）。
const (
	officialInputPer1MField        = "official_price_input_per_1m"
	officialOutputPer1MField       = "official_price_output_per_1m"
	officialCacheReadPer1MField    = "official_price_cache_read_per_1m"
	officialCacheWritePer1MField   = "official_price_cache_write_per_1m"
	officialCacheWrite1hPer1MField = "official_price_cache_write_1h_per_1m"
)

// hasOfficialAbsoluteTokenPrice 判断一个参考项是否带有页面发布的绝对标价。
// 只有带绝对标价的一手条目才可能被认定为厂商官方标价（OFFICIAL_LIST）。
func hasOfficialAbsoluteTokenPrice(entry map[string]float64) bool {
	return entry[officialInputPer1MField] > 0
}

// tokenReference converts USD per 1M tokens into the plaza's ratio shape.
// completion_ratio is output/input, as used by every official-price source.
//
// 倍率保留是为了不改动既有展示/定价消费方；绝对金额键记录页面原始标价，
// 供官方价证据链引用。
func tokenReference(inputUSD, outputUSD float64) map[string]float64 {
	if inputUSD <= 0 {
		return nil
	}
	entry := map[string]float64{
		"model_ratio":           inputUSD / 2,
		officialInputPer1MField: inputUSD,
	}
	if outputUSD > 0 {
		entry["completion_ratio"] = outputUSD / inputUSD
		entry[officialOutputPer1MField] = outputUSD
	}
	return entry
}

// setOfficialTokenRatio 写入一个「绝对金额 / 同档输入价」的倍率维度，并保留
// 该维度的绝对美元金额。两者必须来自同一文档的同一次解析，缺绝对金额时退化为
// 纯倍率（即原有行为），不伪造金额。
func setOfficialTokenRatio(entry map[string]float64, ratioKey, absoluteKey string, inputUSD, amountUSD float64) bool {
	if entry == nil || inputUSD <= 0 || amountUSD <= 0 {
		return false
	}
	entry[ratioKey] = amountUSD / inputUSD
	entry[absoluteKey] = amountUSD
	return true
}
