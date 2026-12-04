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
package model

import (
	"errors"
	"fmt"
	"strings"
)

// PriceKindClass 是定价治理方案 §2.1 定义的四类价格身份。
//
// 这是**新增的分类层**，不是对现有 PriceKind 字符串的替换：历史数据里
// PriceKind 取 OFFICIAL_LIST / CHANNEL_QUOTE 等值，必须继续按原样读写，
// 否则会破坏已落库的价格记录。本契约只负责把这些历史取值归类，并给出
// 一个 fail-closed 的判定：无法识别的取值绝不默认为官方价。
//
// 四类之间不可互相晋升（硬约束 H1）：
//   - 上游报价、采购成本、销售价都不能被归类为 OFFICIAL_PRICE；
//   - 推导价（DERIVED_FROM_RATIOS 等）归入 UPSTREAM_QUOTE 且带派生标记，
//     不能作为官方价候选。
type PriceKindClass string

const (
	PriceKindClassOfficialPrice PriceKindClass = "OFFICIAL_PRICE"
	PriceKindClassUpstreamQuote PriceKindClass = "UPSTREAM_QUOTE"
	PriceKindClassPurchaseCost  PriceKindClass = "PURCHASE_COST"
	PriceKindClassUterSalePrice PriceKindClass = "UTER_SALE_PRICE"
	// PriceKindClassUnclassified 是 fail-closed 分类：未知/空取值不得冒充任何
	// 已验证价格类别。
	PriceKindClassUnclassified PriceKindClass = "UNCLASSIFIED"
)

// PriceKindInfo 是分类结果。Class 回答"这是哪一类价格"，DerivedFromOfficial
// 回答"金额是否由官方参考价推导而来"，OfficialEligible 回答"能否作为官方价候选"。
// 三个维度相互独立：推导自官方价的渠道报价仍是渠道报价，不是官方价（H1）。
type PriceKindInfo struct {
	Class               PriceKindClass
	DerivedFromOfficial bool
	OfficialEligible    bool
}

// ClassifyPriceKind 把现有 PriceKind 字符串归入四类价格身份。
//
// 取值表来自全仓实际写入点（非方案假设）：
//   - model/bailian_provider / vendor_official_pricing：OFFICIAL_LIST / OFFICIAL_ABSOLUTE
//   - service/generic_upstream_pricing：OFFICIAL_RATIO / CHANNEL_QUOTE / CHANNEL_RATIO /
//     BILLING_EXPRESSION / RATIO_ONLY / UNKNOWN
//   - service/upstream_uterroute：DERIVED_FROM_RATIOS / HISTORICAL_SNAPSHOT
//
// OFFICIAL_LIST / OFFICIAL_ABSOLUTE 是厂商官网直接发布的绝对价，可入官方候选。
//
// 审计 F1 偏差①：OFFICIAL_RATIO 是用官方倍率 × quota 基准换算出的金额，不是
// 厂商发布的绝对标价。既有注释 channel_model_pricing.go:190-192 明确"倍率假设
// 换算值不是官方绝对价"。此前把它判为 OfficialEligible:true 与 H1"官方价唯一"
// 冲突。现归 UPSTREAM_QUOTE + DerivedFromOfficial=true + OfficialEligible=false：
// 它可作为销售价基准来源（channel_batch_pricing.go:1442 的白名单语义保留），
// 但绝不可冒充对外展示的官方标价。
//
// RATIO_ONLY / DERIVED_FROM_RATIOS / HISTORICAL_SNAPSHOT 同为渠道侧推导值，
// 带派生标记且绝不可作为官方价候选。任何未列出的取值（含空串）返回
// UNCLASSIFIED，调用方必须 fail-closed。
func ClassifyPriceKind(raw string) PriceKindInfo {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "OFFICIAL_LIST", "OFFICIAL_ABSOLUTE":
		return PriceKindInfo{Class: PriceKindClassOfficialPrice, OfficialEligible: true}
	case "OFFICIAL_RATIO":
		return PriceKindInfo{Class: PriceKindClassUpstreamQuote, DerivedFromOfficial: true}
	case "CHANNEL_QUOTE", "CHANNEL_RATIO", "BILLING_EXPRESSION":
		return PriceKindInfo{Class: PriceKindClassUpstreamQuote}
	case "RATIO_ONLY", "DERIVED_FROM_RATIOS", "HISTORICAL_SNAPSHOT":
		return PriceKindInfo{Class: PriceKindClassUpstreamQuote, DerivedFromOfficial: true}
	default:
		return PriceKindInfo{Class: PriceKindClassUnclassified}
	}
}

// PriceFieldClass 把一个价格存储字段归入四类价格身份，供写入主权守卫使用。
// 接受 Go 字段名、JSON 字段名以及 normalized_pricing 下的路径形式。
// 未知字段返回 UNCLASSIFIED —— 写入守卫据此 fail-closed，防止新增字段绕过主权约束。
func PriceFieldClass(field string) PriceKindClass {
	key := strings.ToLower(strings.TrimSpace(field))
	key = strings.TrimPrefix(key, "normalized_pricing.")
	key = strings.TrimPrefix(key, "internal_pricing.")
	key = strings.TrimPrefix(key, "purchase_pricing.")
	switch key {
	case "official_pricing", "officialpricing", "tiers", "official":
		return PriceKindClassOfficialPrice
	case "channel_price", "channelprice", "channel_price_tiers", "channelpricetiers",
		"upstream_quote", "channelquote":
		return PriceKindClassUpstreamQuote
	case "purchase_pricing", "purchasepricing", "purchase_cost", "purchasecost":
		return PriceKindClassPurchaseCost
	case "internal_pricing", "internalpricing", "uter_sale_price", "utersaleprice", "sale_price":
		return PriceKindClassUterSalePrice
	default:
		return PriceKindClassUnclassified
	}
}

// PriceWriteIntent 描述一次价格写入意图：往哪个字段写、写的是哪一类价格、
// 由谁写（PricingOwner）、来源标签。
type PriceWriteIntent struct {
	Field  string
	Class  PriceKindClass
	Owner  string
	Source string
}

// PriceWriteGuard 是写入主权的唯一判定器（方案 §2.3 的 PriceWriteGuard）。
// 它不直接写库，只回答"这次写入是否被允许"，由调用方据此 fail-closed。
type PriceWriteGuard struct{}

// autoDerivedPriceSource 判断来源是否为自动派生销售价的来源。
//
// 审计 F18：此前这里是"契约测试白名单 ∪ 生产真源"的裸前缀并集，含 batch/auto
// 等裸前缀，导致 automl-x、batchfile-x 等伪造来源也能通过守卫的跨类例外。
// 现直接委托生产真源 IsAutoDerivedPricingSource——它是带分隔符的精确前缀表，
// 也是 pricingReplaceableByOwner 实际使用的判定，消除双真源并杜绝伪造绕过。
// 注意：守卫例外还要求 Owner==AUTO，而 batch 来源的 owner 是 BATCH，收紧
// 白名单对真实生产行为零影响。
func autoDerivedPriceSource(source string) bool {
	return IsAutoDerivedPricingSource(source)
}

// DetectCrossClassWrite 检测一次写入是否违反价格写入主权。
// 返回 (isCrossClass, reason)；reason 在允许时为空。
//
// 规则：
//  1. 目标字段或价格类型无法归类 → 拒绝（fail-closed）；
//  2. 同类写入 → 允许；
//  3. 唯一兼容例外：AUTO owner + 自动来源，允许官方价同步派生销售价字段。
//     这是既有合法行为（UpsertChannelOfficialPricingInTx 的 AUTO 分支），
//     不得在 Phase 1 粗暴切断，否则会破坏计费。
//  4. 其余跨类（例如官方价引擎写采购成本、监测写销售价）→ 拒绝。
func (PriceWriteGuard) DetectCrossClassWrite(intent PriceWriteIntent) (bool, string) {
	fieldClass := PriceFieldClass(intent.Field)
	if fieldClass == PriceKindClassUnclassified {
		return true, "target field is not a recognized price field: " + intent.Field
	}
	if intent.Class == PriceKindClassUnclassified {
		return true, "price class is unclassified"
	}
	if fieldClass == intent.Class {
		return false, ""
	}
	if fieldClass == PriceKindClassUterSalePrice &&
		intent.Class == PriceKindClassOfficialPrice &&
		intent.Owner == ChannelPricingOwnerAuto &&
		autoDerivedPriceSource(intent.Source) {
		return false, ""
	}
	return true, fmt.Sprintf("price class %s cannot write field class %s", intent.Class, fieldClass)
}

// StrictAllows 是 DetectCrossClassWrite 的布尔封装，供只关心放行与否的调用点使用。
func (g PriceWriteGuard) StrictAllows(intent PriceWriteIntent) bool {
	cross, _ := g.DetectCrossClassWrite(intent)
	return !cross
}

// officialListingSourceTokens 是"厂商官方标价"来源的语义词表。判定必须同时
// 满足：出现 official 词元，且每个词元都属于这个封闭词表。这样既能覆盖
// official_api / official-list / vendor-official / utteroute-official-api 等
// 语义等价写法，又不会把 officialish-source、my-official_api-copy、
// generic-official-upstream 之类伪装来源误判成官方标价。
//
// 这些来源产出的是官网绝对价，不得直接写采购成本（purchase_pricing）或销售价
// （internal_pricing）——前者违反 H1，后者绕过 batch_pricing_config（H2）。
// generic-/newapi-/bailian-channel 等自动同步来源不在词表内，零行为回归。
var officialListingSourceTokens = map[string]bool{
	"official":     true,
	"api":          true,
	"list":         true,
	"listing":      true,
	"absolute":     true,
	"reference":    true,
	"price":        true,
	"pricing":      true,
	"vendor":       true,
	"source":       true,
	"uter":         true,
	"uterroute":    true,
	"bailian":      true,
	"aliyun":       true,
	"alibabacloud": true,
	"anthropic":    true,
	"openai":       true,
	"deepseek":     true,
	"google":       true,
	"gemini":       true,
	"modelsdev":    true,
	"litellm":      true,
}

// IsOfficialListingSource 判断来源是否属于厂商官方标价语义类。
// 分隔符只用于解析来源命名；任何未知词元都会让判定 fail-closed。
func IsOfficialListingSource(source string) bool {
	tokens := strings.FieldsFunc(strings.ToLower(strings.TrimSpace(source)), func(r rune) bool {
		switch r {
		case '-', '_', ':', '/', '.', ' ', '\t':
			return true
		}
		return false
	})
	official := false
	for _, token := range tokens {
		if token == "official" {
			official = true
			continue
		}
		if !officialListingSourceTokens[token] {
			return false
		}
	}
	return official
}

// GuardPriceWriteBySource 在真实价格写入口做跨类写入否决（方案 §2.3 / H1 / H2）。
//
// 这是独立于 owner 判定的否决维度：即便写入方自称 AUTO 或合法来源，只要来源
// 明确是"厂商官方标价源"，却要写采购成本或销售价字段，即 fail-closed 拒绝。
// 审计 P0-1 指出此前守卫与 bySource 同源恒等、从不拒绝——本函数提供真正独立
// 的否决信号。对现有合法来源（manual/contract/generic-/bailian- 等）一律放行，
// 零行为回归。
//
// owner 参数保留供审计语义完整性；当前否决只依赖 field+source，不与调用方
// 自报的 owner 形成同义反复。
// PriceWriteGuardVerdict 返回一个可供审计日志直接落盘的守卫裁决。
// ALLOW/REJECT 与 reason 均来自 GuardPriceWriteBySource 的唯一判定，
// 调用方不得自行改写结论；REJECT 时必须同时输出 reason。
func PriceWriteGuardVerdict(field, source, owner string) (string, string) {
	if err := GuardPriceWriteBySource(field, source, owner); err != nil {
		return "REJECT", err.Error()
	}
	return "ALLOW", ""
}

func GuardPriceWriteBySource(field, source, owner string) error {
	fieldClass := PriceFieldClass(field)
	if fieldClass != PriceKindClassPurchaseCost && fieldClass != PriceKindClassUterSalePrice {
		// 官方价字段/未知字段由既有写入链的真源校验负责，本守卫只守成本/销售
		// 两类跨类写入，避免与 UpsertChannelOfficialPricing 的合法官方价写入冲突。
		return nil
	}
	if !IsOfficialListingSource(source) {
		return nil
	}
	// 官方标价源写成本/销售价是绝对禁止：即使来源同时命中 AUTO 自动派生前缀
	// （如 utteroute-official-api），也不能借 PriceWriteGuard 的 AUTO 例外放行。
	// 该否决只依赖 field+source，与 owner 自报值无关。
	return fmt.Errorf(
		"cross-class price write rejected: official listing source %s cannot write field class %s",
		strings.TrimSpace(source), fieldClass,
	)
}

// alibabaOwnedBailianProviders 是阿里自有模型家族的目录级真源（方案 §5.3）。
// 百炼帮助中心对第三方模型发布的是百炼渠道报价，不能因为页面来自阿里云就
// 晋升为第三方模型的官方价。
var alibabaOwnedBailianProviders = map[string]bool{
	"qwen":              true,
	"qwen-domain-model": true,
	"wan":               true,
	"happyhorse":        true,
	"happyoyster":       true,
}

// IsAlibabaOwnedBailianModel 判定一个百炼模型是否属于阿里自有家族。
// Provider 存在时以目录 Provider 为准；仅历史快照缺少 Provider 时才用模型名
// 前缀兜底。未知来源一律返回 false，避免第三方模型自动晋升官方价。
// IsBailianHelpCenterOfficialSource 判定官方价证据是否来自百炼帮助中心页面。
// 该页面对阿里自有模型是厂商官方价，对第三方模型只是渠道报价（方案 §5.3）。
func IsBailianHelpCenterOfficialSource(source string) bool {
	lower := strings.ToLower(strings.TrimSpace(source))
	return lower == "bailian-channel" ||
		strings.Contains(lower, "help.aliyun.com") ||
		strings.Contains(lower, "alibabacloud.com/help")
}

func IsAlibabaOwnedBailianModel(modelName, provider string) bool {
	owner := strings.ToLower(strings.TrimSpace(provider))
	if owner != "" {
		if owner == "aliyun-bailian" {
			return false
		}
		return alibabaOwnedBailianProviders[owner]
	}
	lower := strings.ToLower(strings.TrimSpace(modelName))
	for _, prefix := range []string{
		"qwen", "qwq", "qvq", "wan", "wanx", "tongyi", "happyhorse", "happyoyster",
	} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// ErrOfficialFieldIdentity 表示一次官方字段写入携带了无法归类的价格身份。
var ErrOfficialFieldIdentity = errors.New("official field write carries an unclassifiable price identity")

// GuardOfficialFieldWrite 是官方字段（Tiers/ComponentPrices）写入的身份守卫。
//
// 方案 §2.3 要求所有写入路径都过守卫。本守卫只回答一个问题：这次写入的金额
// **有没有可审计的价格身份**。它不回答"这个金额够不够格算官方标价"——那是
// §3.3 证据层 officialEvidenceSourceEligible 的 OfficialEligible 判定，两者
// 职责必须分开，否则会互相污染：
//
//   - 无法归类（UNCLASSIFIED）：金额无身份，证据链会把任意数字当成官方标价，
//     必须 fail-closed 拒绝，调用方降为 NEEDS_REVIEW；
//   - 采购成本 / 销售价：写进参考价视图即构成跨类晋升（H1），拒绝；
//   - 官方标价（OFFICIAL_PRICE）：允许；
//   - 上游报价（UPSTREAM_QUOTE，含 OFFICIAL_RATIO / RATIO_ONLY /
//     BILLING_EXPRESSION / CHANNEL_QUOTE）：允许写入参考价视图。Uter Route 等
//     自营上游的目录价本身即上游报价，它是销售价规则 basis=channel 的合法基准，
//     也是历史存储契约；这类价格不会被标成官方 VERIFIED（证据层已按
//     OfficialEligible 判 UNVERIFIED），因此不构成晋升。
//
// 历史记录 PriceKind 为空是合法形态（由 cross-check 决定是否可展示），空值放行。
func GuardOfficialFieldWrite(view ChannelOfficialPricing) error {
	if len(view.Tiers) == 0 && len(view.ComponentPrices) == 0 {
		return nil
	}
	kind := strings.TrimSpace(view.PriceKind)
	if kind == "" {
		return nil
	}
	info := ClassifyPriceKind(kind)
	switch info.Class {
	case PriceKindClassOfficialPrice, PriceKindClassUpstreamQuote:
		return nil
	case PriceKindClassUnclassified:
		return fmt.Errorf("%w: %q", ErrOfficialFieldIdentity, kind)
	default:
		return fmt.Errorf("%w: %q is a %s, not an official price", ErrOfficialFieldIdentity, kind, info.Class)
	}
}
