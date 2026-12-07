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

// Models.dev / LiteLLM 来源身份分类与官方价格准入规则。
//
// 根因（2026-12-01 全量价格治理审计）：
// 旧的解析逻辑把「来源排序优先级」和「官方价格准入资格」混成一个 score。
// 结果任何 provider（含第三方转售商）都可以在没有原厂来源时凭最低价胜出，
// 被写入 official reference，再由定价页当作「官方价」展示。
// 真实数据证据：models.dev 中 claude-haiku-4-5 有 21 个来源，最低价来自
// teapot-router($0.35)，而原厂 anthropic 报价为 $1。
//
// 本模块把两个概念彻底分离：
//  1. ProviderIdentity —— 来源身份分类（原厂 / 第三方 / 云托管 / 未知）；
//  2. OfficialPriceEligible —— 官方价格准入资格，只有在官方注册表中、且
//     被确认为该模型原厂的来源才有资格；身份与资格均不参与价格高低比较。
//
// 排序只在「已具备官方准入资格」的候选集合内部进行；官方候选为空时返回
// unavailable，绝不回退到第三方来源。
package service

import (
	"errors"
	"strings"
)

// Official source resolution states. These are returned to callers and tests so
// an unavailable official price is explicit instead of being silently replaced
// by a reseller quote.
const (
	OfficialSourceVerified          = "VERIFIED"
	OfficialSourceProviderNotFound  = "OFFICIAL_PROVIDER_NOT_FOUND"
	OfficialSourceUnknownProvider   = "UNKNOWN_PROVIDER"
	OfficialSourceModelMismatch     = "MODEL_IDENTITY_MISMATCH"
	OfficialSourceDimensionMismatch = "OFFICIAL_PRICE_DIMENSION_MISMATCH"
	OfficialSourceRejected          = "REJECTED_NON_OFFICIAL_SOURCE"
)

// ErrOfficialProviderNotFound is returned when an aggregate source contains
// only third-party quotes for a model. The caller must keep the last valid
// official price (or show "unavailable") and must not downgrade to a reseller.
var ErrOfficialProviderNotFound = errors.New("official provider not found")

// ProviderIdentity 是聚合价格来源的身份分类。
// 该枚举与「来源优先级」正交：第三方来源永远不能凭排序或价格晋升为官方。
type ProviderIdentity string

const (
	ProviderOfficial             ProviderIdentity = "OFFICIAL_PROVIDER"
	ProviderThirdPartyAggregator ProviderIdentity = "THIRD_PARTY_AGGREGATOR"
	ProviderThirdPartyHosted     ProviderIdentity = "THIRD_PARTY_HOSTED"
	ProviderThirdPartyReseller   ProviderIdentity = "THIRD_PARTY_RESELLER"
	ProviderCloudHosted          ProviderIdentity = "CLOUD_HOSTED"
	ProviderUnknown              ProviderIdentity = "UNKNOWN_PROVIDER"
)

// officialProviderEvidence 是一个被确认的原厂 provider 及其官方域名证据。
// docDomains 必须来自厂商官方文档域名，判定使用精确 host 匹配（见 docHostMatches），
// 禁止仅凭子串/品牌文字匹配认定官方身份。
type officialProviderEvidence struct {
	docDomains []string
}

// officialProviderRegistry 是可维护的官方 Provider 注册表。
// 每一项都有真实依据：models.dev api.json 中该 provider 的官方 doc 域名
// （采集于 2026-12-01，例如 anthropic → docs.anthropic.com）。
// 新增条目必须同时提供可追溯的官方域名证据；没有证据的 provider 一律 UNKNOWN。
var officialProviderRegistry = map[string]officialProviderEvidence{
	"anthropic":  {docDomains: []string{"docs.anthropic.com", "platform.claude.com", "docs.claude.com"}},
	"openai":     {docDomains: []string{"platform.openai.com", "developers.openai.com", "api.openai.com", "openai.com"}},
	"google":     {docDomains: []string{"ai.google.dev", "cloud.google.com"}},
	"deepseek":   {docDomains: []string{"api-docs.deepseek.com", "deepseek.com"}},
	"minimax":    {docDomains: []string{"platform.minimax.io", "platform.minimaxi.com"}},
	"zai":        {docDomains: []string{"docs.z.ai", "bigmodel.cn", "docs.bigmodel.cn"}},
	"zhipu":      {docDomains: []string{"docs.z.ai", "bigmodel.cn", "docs.bigmodel.cn"}},
	"bigmodel":   {docDomains: []string{"docs.z.ai", "bigmodel.cn", "docs.bigmodel.cn"}},
	"meta":       {docDomains: []string{"dev.meta.ai", "llama.developer.meta.com"}},
	"mistral":    {docDomains: []string{"docs.mistral.ai", "api.mistral.ai", "mistral.ai"}},
	"cohere":     {docDomains: []string{"docs.cohere.com", "api.cohere.com"}},
	"xai":        {docDomains: []string{"docs.x.ai", "api.x.ai"}},
	"alibaba":    {docDomains: []string{"www.alibabacloud.com", "help.aliyun.com", "modelstudio.console.alibabacloud.com"}},
	"qwen":       {docDomains: []string{"www.alibabacloud.com", "help.aliyun.com", "modelstudio.console.alibabacloud.com"}},
	"volcengine": {docDomains: []string{"www.volcengine.com", "docs.volcengine.com"}},
	"bytedance":  {docDomains: []string{"www.volcengine.com", "docs.volcengine.com"}},
	"moonshot":   {docDomains: []string{"platform.moonshot.cn", "platform.moonshot.ai"}},
	"moonshotai": {docDomains: []string{"platform.kimi.ai", "platform.kimi.com", "platform.moonshot.cn", "platform.moonshot.ai"}},
	"kimi":       {docDomains: []string{"platform.kimi.com", "platform.moonshot.cn", "platform.kimi.ai"}},
	"stepfun":    {docDomains: []string{"platform.stepfun.cn", "platform.stepfun.ai"}},
}

// knownThirdPartyProviders 是明确不属于模型原厂的来源身份。
// 这里列出的是聚合平台、转发服务和已知转售商；未列出的 provider 也可通过
// 官方注册表缺席 + 模型原厂不匹配被拒绝，此表仅用于给出更精确的分类标签。
var knownThirdPartyProviders = map[string]ProviderIdentity{
	"openrouter":       ProviderThirdPartyAggregator,
	"groq":             ProviderThirdPartyHosted,
	"together_ai":      ProviderThirdPartyHosted,
	"fireworks_ai":     ProviderThirdPartyHosted,
	"replicate":        ProviderThirdPartyHosted,
	"deepinfra":        ProviderThirdPartyHosted,
	"azure":            ProviderCloudHosted,
	"amazon-bedrock":   ProviderCloudHosted,
	"amazon_sagemaker": ProviderCloudHosted,
	"vertex":           ProviderCloudHosted,
	"vertex_ai":        ProviderCloudHosted,
	"cloudflare":       ProviderCloudHosted,
	"teapot-router":    ProviderThirdPartyReseller,
	"jzstoken":         ProviderThirdPartyReseller,
	"xxapi":            ProviderThirdPartyReseller,
	"qihang-ai":        ProviderThirdPartyReseller,
	"korouter":         ProviderThirdPartyReseller,
	"llmgateway":       ProviderThirdPartyReseller,
	"edenai":           ProviderThirdPartyAggregator,
	"abacus":           ProviderThirdPartyAggregator,
	"modelis":          ProviderThirdPartyReseller,
	"auriko":           ProviderThirdPartyReseller,
	"cortecs":          ProviderThirdPartyReseller,
	"commandcode":      ProviderThirdPartyReseller,
	"xpersona":         ProviderThirdPartyReseller,
	"outerlabs":        ProviderThirdPartyReseller,
}

// modelFamilyOfficialProviders 定义模型家族到原厂 provider 的映射。
// 用于校验「来源 provider 是否就是该模型的原厂」，防止 A 厂 provider 下
// 出现的 B 厂同名模型被误判为官方来源（同名模型来自不同厂商）。
type modelFamilyRule struct {
	prefixes  []string
	providers []string
}

var modelFamilyOfficialProviders = []modelFamilyRule{
	{prefixes: []string{"claude"}, providers: []string{"anthropic"}},
	{prefixes: []string{"gpt-", "chatgpt", "o1", "o3", "o4", "gpt-oss"}, providers: []string{"openai"}},
	{prefixes: []string{"gemini"}, providers: []string{"google"}},
	{prefixes: []string{"deepseek"}, providers: []string{"deepseek"}},
	{prefixes: []string{"kimi", "moonshot"}, providers: []string{"moonshot", "moonshotai", "kimi"}},
	{prefixes: []string{"minimax"}, providers: []string{"minimax"}},
	{prefixes: []string{"glm", "zhipu"}, providers: []string{"zai", "zhipu", "bigmodel"}},
	{prefixes: []string{"qwen", "wan", "happyhorse"}, providers: []string{"alibaba", "qwen"}},
	{prefixes: []string{"llama", "meta-"}, providers: []string{"meta"}},
	{prefixes: []string{"mistral", "magistral", "codestral"}, providers: []string{"mistral"}},
	{prefixes: []string{"command", "embed"}, providers: []string{"cohere"}},
	{prefixes: []string{"grok"}, providers: []string{"xai"}},
	{prefixes: []string{"doubao", "seedream", "seed"}, providers: []string{"volcengine", "bytedance"}},
	{prefixes: []string{"step"}, providers: []string{"stepfun"}},
}

// normalizeProviderID 归一化 provider id：小写、去空白。
// 只做无损归一化，不做别名猜测，避免引入身份误判。
func normalizeProviderID(providerID string) string {
	return strings.ToLower(strings.TrimSpace(providerID))
}

// docHostMatches 用精确 host 匹配判断 docURL 是否属于官方域名集合。
// 不接受子串匹配：evil-anthropic.com / anthropic.com.attacker.net 一律不匹配
// docs.anthropic.com。
func docHostMatches(docURL string, domains []string) bool {
	if strings.TrimSpace(docURL) == "" {
		// 没有 doc 证据时不否定注册表判断：models.dev 部分 provider 不填 doc，
		// 但 id 精确命中注册表仍可确认身份。
		return true
	}
	rest := strings.TrimSpace(docURL)
	if idx := strings.Index(rest, "://"); idx >= 0 {
		rest = rest[idx+3:]
	}
	if idx := strings.IndexAny(rest, "/?#"); idx >= 0 {
		rest = rest[:idx]
	}
	if idx := strings.LastIndex(rest, "@"); idx >= 0 {
		rest = rest[idx+1:]
	}
	// 两侧都必须做同一套归一化：注册表里既有 `alibabacloud.com` 也有
	// `www.alibabacloud.com`，只裁剪请求侧会让带 www 的注册项永远匹配不上，
	// 把 alibaba/qwen/volcengine/bytedance 误判成 UNKNOWN_PROVIDER 并丢掉官方价。
	// 归一化只去掉端口、小写化、去 `www.` 前缀，仍是精确 host 相等比较，
	// 不会放宽成子串匹配。
	normalizeHost := func(raw string) string {
		value := strings.ToLower(strings.TrimSpace(raw))
		if idx := strings.LastIndex(value, ":"); idx >= 0 {
			value = value[:idx]
		}
		return strings.TrimPrefix(value, "www.")
	}
	host := normalizeHost(rest)
	for _, domain := range domains {
		if host == normalizeHost(domain) {
			return true
		}
	}
	return false
}

// ClassifyModelsDevProvider 对来源 provider 做身份分类。
// 判定顺序：先排除已知第三方/云托管（防止品牌字样伪装），再精确匹配官方注册表，
// 其余一律 UNKNOWN。
func ClassifyModelsDevProvider(providerID, docURL string) ProviderIdentity {
	id := normalizeProviderID(providerID)
	if id == "" {
		return ProviderUnknown
	}
	if identity, ok := knownThirdPartyProviders[id]; ok {
		return identity
	}
	if evidence, ok := officialProviderRegistry[id]; ok {
		if !docHostMatches(docURL, evidence.docDomains) {
			// doc 域名与注册表证据冲突：拒绝自动进入官方价，标记为未知。
			return ProviderUnknown
		}
		return ProviderOfficial
	}
	return ProviderUnknown
}

// canonicalModelFamily 取模型规范化名。复用模型名归一化入口，空值直接返回空。
func canonicalModelFamily(modelName string) string {
	return normalizeOfficialModelName(modelName)
}

// modelOfficialProviders 返回某模型家族被承认的原厂 provider 集合。
func modelOfficialProviders(canonical string) []string {
	lower := strings.ToLower(canonical)
	for _, rule := range modelFamilyOfficialProviders {
		for _, prefix := range rule.prefixes {
			if strings.HasPrefix(lower, prefix) {
				return rule.providers
			}
		}
	}
	return nil
}

// OfficialPriceEligible 判断一个来源是否有资格为该模型提供官方价格。
// 必须同时满足：来源身份为 OFFICIAL_PROVIDER，且该 provider 是该模型家族的原厂。
// 价格高低、数据完整度、更新时间都不参与本判定。
func OfficialPriceEligible(providerID, docURL, canonicalModel string) bool {
	if ClassifyModelsDevProvider(providerID, docURL) != ProviderOfficial {
		return false
	}
	canonical := canonicalModelFamily(canonicalModel)
	if canonical == "" {
		return false
	}
	id := normalizeProviderID(providerID)
	for _, vendor := range modelOfficialProviders(canonical) {
		if normalizeProviderID(vendor) == id {
			return true
		}
	}
	return false
}
