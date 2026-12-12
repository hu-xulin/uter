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
	"math"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// 本文件只实现 Uter-API 自己的交叉核验契约：
//   docs-dev/pricing/UTER-API-PRICING-SYSTEM-ANALYSIS-20261211.md
// 本渠道拥有独立模型/分组范围与命名空间；旧共享文档已删除，禁止重建或引用。
//
// 与 UterRoute 契约层的根本区别（禁止互套）：
//   - ②面值原价 = billing_expr 首档系数原值（额度美元面值）
//   - ③优特原价 = ②，恒等复制
//   - ④渠道售价 = ② × group_ratio ÷ USD汇率（不含充值成本率）
//   - ⑤优特进价 = ④ × 充值成本率（成本率全链路仅此一次）
//   - ⑥优特售价 = 定价规则产物，本层只校验契约存在，不复算规则
//
// 本层不生成金额、不改选价、不碰 pricing_status 门禁；它只做三件事：
//  1. 对单行记录做六价自洽核验（fail-closed）；
//  2. 按渠道范围裁剪校验模型/分组归属；
//  3. 产出带冻结记录的交叉核验报告，浏览器/截图两路缺外部证据即 blocked。

const (
	// UterAPISixPriceSpecVersion 是本契约实现的规范版本（对应文档 2.1 版）。
	UterAPISixPriceSpecVersion = "2.1"
	// UterAPIFrozenPricingVersion 是文档 §1 冻结的 2026-12-11 快照版本。
	UterAPIFrozenPricingVersion = "a42d372ccf0b5dd13ecf71203521f9d2" // gitleaks:allow - 文档冻结快照的版本哈希，非凭据
	// UterAPIFrozenModelCount / UterAPIFrozenGroupCount 是冻结批次的规模断言。
	UterAPIFrozenModelCount = 41
	UterAPIFrozenGroupCount = 13

	UterAPISixPriceCorrect       = "CORRECT"
	UterAPISixPriceIncorrect     = "INCORRECT"
	UterAPISixPriceNotApplicable = "NOT_APPLICABLE"

	// UterAPIExternalEvidenceRequired 表示该路必须由真实用户视图或 golden
	// 截图提供证据，代码层不得伪造通过（与 UterRoute 契约同一红线）。
	UterAPIExternalEvidenceRequired = "EXTERNAL_EVIDENCE_REQUIRED"
)

// UterAPIChannelScope 是单个渠道的实现范围。模型与分组清单来自文档 §3，
// 用于把"渠道越界"判为 fail-closed，而不是静默按上游全量落库。
type UterAPIChannelScope struct {
	Provider    string   `json:"provider"`
	ChannelType int      `json:"channel_type"`
	Models      []string `json:"models"`
	Groups      []string `json:"groups"`
}

// 本渠道范围数据独立声明；禁止承载任何其他渠道的数据。
var uterAPIPricingScope = UterAPIChannelScope{
	Provider: UterAPIProviderID, ChannelType: 1001,
	Models: []string{
		"claude-opus-4-8", "claude-opus-5", "claude-opus-5-5", "claude-opus-4-6",
		"claude-opus-4-7", "claude-sonnet-5", "claude-sonnet-5-5", "claude-haiku-4-5",
		"claude-haiku-4-5-20251001", "claude-haiku-5-5", "claude-fable-5",
		"claude-fable-5-1", "claude-fable-5-2",
		"gpt-6-astra", "gpt-6-sol", "gpt-6-luna", "gpt-6.1-terra", "gpt-6.1-sol",
		"gpt-6.2-astra", "gpt-6.2-sol", "gpt-5.6-sol", "gpt-5.6-luna", "gpt-5.6-terra",
		"gemini-4-carbon", "gemini-4-argon", "gemini-4-neon", "gemini-4-hydrogen",
		"gemini-3.8-flash", "gemini-3-pro-image-preview", "gemini-3.1-flash-image-preview",
		"gemini-nano-banana-2.1", "deepseek-v4-pro", "deepseek-flash",
		"gpt-image-2", "gpt-image-2-2k", "gpt-image-2-4k", "gpt-image-2.5",
		"gpt-image-2.5-flare", "gpt-image-2.5-sunburst", "gpt-image-2.6-flare",
		"gpt-image-2.6-sunburst",
	},
	Groups: []string{
		"Claude-kiro", "Claude-max", "Claude-企业", "Claude-福利", "Claude-稳定",
		"Codex Pro", "Codex-高级", "Codex-企业稳定-专线毫秒响应",
		"Gemini-标准", "DeepSeek 官方", "Banana 图片", "image 图像", "image 4K 图像",
	},
}

func UterAPIPricingChannelScope() (UterAPIChannelScope, bool) {
	return copyUterAPIChannelScope(uterAPIPricingScope), true
}

func copyUterAPIChannelScope(scope UterAPIChannelScope) UterAPIChannelScope {
	out := UterAPIChannelScope{
		Provider: scope.Provider, ChannelType: scope.ChannelType,
		Models: append([]string(nil), scope.Models...), Groups: append([]string(nil), scope.Groups...),
	}
	sort.Strings(out.Models)
	sort.Strings(out.Groups)
	return out
}

// UterAPIChannelScopeFor 只接受 UterAPI 自己的 provider。
func UterAPIChannelScopeFor(provider string) (UterAPIChannelScope, bool) {
	if strings.TrimSpace(provider) != UterAPIProviderID {
		return UterAPIChannelScope{}, false
	}
	return UterAPIPricingChannelScope()
}

// UterAPISixPriceFX 是一次核验使用的实时换算参数。两个值都必须来自真源
// （operation_setting），禁止硬编码；任一非法即整行 fail-closed。
type UterAPISixPriceFX struct {
	USDExchangeRate        float64 `json:"usd_exchange_rate"`
	CreditPurchaseCostRate float64 `json:"credit_purchase_cost_rate"`
}

// UterAPISixPriceCheck 是单行六价核验结论。
type UterAPISixPriceCheck struct {
	Status    string   `json:"status"`
	Checked   bool     `json:"checked"`
	Provider  string   `json:"provider"`
	ModelName string   `json:"model_name"`
	Group     string   `json:"group,omitempty"`
	Ratio     float64  `json:"ratio,omitempty"`
	Reasons   []string `json:"reasons,omitempty"`
	Warnings  []string `json:"warnings,omitempty"`
}

// VerifyUterAPIRecordSixPrice 对单行 uterAPI 六价记录做只读自洽核验。
//
// payload 是上游文档真源，用于在记录缺少 DiscountRatio 时按
// group_ratio[分组] 解析倍率（文档 §10.1「直接查 group_ratio[分组]」）；
// 传 nil 时退化为只信任记录内字段，缺倍率即 fail-closed。
func VerifyUterAPIRecordSixPrice(
	record model.ChannelOfficialPricingRecord,
	payload *GenericPricingPayload,
	fx UterAPISixPriceFX,
) UterAPISixPriceCheck {
	provider := strings.TrimSpace(record.Provider)
	check := UterAPISixPriceCheck{
		Status:    UterAPISixPriceCorrect,
		Checked:   true,
		Provider:  provider,
		ModelName: strings.TrimSpace(record.ModelName),
	}
	scope, ok := UterAPIChannelScopeFor(provider)
	if !ok {
		check.Status = UterAPISixPriceNotApplicable
		check.Checked = false
		check.Reasons = append(check.Reasons, "provider_not_in_uterAPI_scope")
		return check
	}
	if !uterAPIPositiveFinite(fx.USDExchangeRate) {
		check.Status = UterAPISixPriceIncorrect
		check.Reasons = append(check.Reasons, "invalid_usd_exchange_rate")
		return check
	}
	if !uterAPIPositiveFinite(fx.CreditPurchaseCostRate) {
		check.Status = UterAPISixPriceIncorrect
		check.Reasons = append(check.Reasons, "invalid_credit_purchase_cost_rate")
		return check
	}

	var official model.ChannelOfficialPricing
	if strings.TrimSpace(record.NormalizedPricing) == "" {
		check.Status = UterAPISixPriceIncorrect
		check.Reasons = append(check.Reasons, "missing_normalized_pricing")
		return check
	}
	if err := common.UnmarshalJsonStr(record.NormalizedPricing, &official); err != nil {
		check.Status = UterAPISixPriceIncorrect
		check.Reasons = append(check.Reasons, "malformed_normalized_pricing")
		return check
	}

	check.Group = strings.TrimSpace(official.DiscountGroup)
	if check.Group != "" && !uterAPIStringInSlice(scope.Groups, check.Group) {
		check.Reasons = append(check.Reasons, "group_outside_channel_scope")
	}
	if !uterAPIStringInSlice(scope.Models, check.ModelName) {
		check.Reasons = append(check.Reasons, "model_outside_channel_scope")
	}

	// ②③④ 是六价的骨架，缺任一即无法证明镜像成立。无上游表达式的纯倍率
	// 推导行本身不发布首档系数，单独标 NOT_APPLICABLE，不冒充通过。
	expr := strings.TrimSpace(official.BillingExpr)
	if official.CardOriginalPrice == nil || official.ChannelOriginalPrice == nil || official.ChannelPrice == nil {
		if expr == "" {
			check.Status = UterAPISixPriceNotApplicable
			check.Reasons = append(check.Reasons, "no_upstream_expression_basis")
			return check
		}
		check.Status = UterAPISixPriceIncorrect
		if official.CardOriginalPrice == nil {
			check.Reasons = append(check.Reasons, "missing_card_original_price")
		}
		if official.ChannelOriginalPrice == nil {
			check.Reasons = append(check.Reasons, "missing_channel_original_price")
		}
		if official.ChannelPrice == nil {
			check.Reasons = append(check.Reasons, "missing_channel_sale_price")
		}
		return check
	}

	cardOriginal := pricingTierValues(official.CardOriginalPrice)
	channelOriginal := pricingTierValues(official.ChannelOriginalPrice)
	channelSale := pricingChannelSaleValues(&official)
	if len(cardOriginal) == 0 {
		check.Status = UterAPISixPriceIncorrect
		check.Reasons = append(check.Reasons, "empty_card_original_price")
		return check
	}
	if len(channelSale) == 0 {
		check.Status = UterAPISixPriceIncorrect
		check.Reasons = append(check.Reasons, "empty_channel_sale_price")
		return check
	}

	// ③ = ②：逐维恒等，不允许任何成本率/汇率因子。
	if !pricingValueMapsEqual(cardOriginal, channelOriginal) {
		check.Reasons = append(check.Reasons, "channel_original_not_equal_card_original")
	}

	// ② = 上游表达式首档系数。条件表达式（多档/时段/日期门控）的取档规则
	// 因形态而异（文档 §6.1），本层只对单档表达式强制比对，其余降级告警。
	if expr == "" {
		check.Warnings = append(check.Warnings, "no_upstream_expression_basis")
	} else if !strings.Contains(expr, "?") {
		if tier, tierOK := upstreamExpressionTier(expr, 1, "card_original"); tierOK {
			expected := pricingTierValues(&tier)
			if !uterAPIValuesMatchSubset(cardOriginal, expected) {
				check.Reasons = append(check.Reasons, "card_original_not_upstream_coefficient")
			}
		} else {
			check.Warnings = append(check.Warnings, "upstream_expression_tier_unavailable")
		}
	} else {
		check.Warnings = append(check.Warnings, "conditional_expression_tier_verified_by_runtime")
	}

	// 倍率：记录值优先，其次上游 group_ratio 真源；两者都没有且④==②时
	// 按平价处理并显式告警，其余一律 fail-closed。
	ratio, ratioSource, ratioOK := uterAPIResolveDiscountRatio(official, payload, cardOriginal, channelSale)
	if !ratioOK {
		check.Status = UterAPISixPriceIncorrect
		check.Reasons = append(check.Reasons, "discount_ratio_unresolvable")
		return check
	}
	check.Ratio = ratio
	if ratioSource == "parity_inferred" {
		check.Warnings = append(check.Warnings, "discount_ratio_absent_assumed_parity")
	}

	// ④ = ② × r ÷ A。缺席维度按同一倍率反推后比较，避免"只写在④"误判。
	saleBase := pricingEnrichOriginalFromSale(cardOriginal, channelSale, ratio)
	if !uterAPIScaledValuesMatch(channelSale, saleBase, ratio/fx.USDExchangeRate) {
		check.Reasons = append(check.Reasons, "channel_sale_formula_mismatch")
	}

	// ⑤ = ④ × c。成本率只允许出现这一次。
	if strings.TrimSpace(record.PurchasePricing) == "" {
		check.Reasons = append(check.Reasons, "missing_purchase_pricing")
	} else {
		cost := model.ParseChannelPurchaseCost(record.PurchasePricing)
		if cost == nil {
			check.Reasons = append(check.Reasons, "malformed_purchase_pricing")
		} else {
			costValues := uterAPIPurchaseCostValues(cost)
			if len(costValues) == 0 {
				check.Reasons = append(check.Reasons, "missing_purchase_cost_tier")
			} else if !uterAPIScaledValuesMatch(costValues, channelSale, fx.CreditPurchaseCostRate) {
				check.Reasons = append(check.Reasons, "purchase_cost_formula_mismatch")
			}
		}
	}

	// ⑥ 只校验契约存在且可解析；具体金额属于定价规则层，本层不复算，
	// 也不允许因 pricing_status 为 needs_review 就清空。
	if strings.TrimSpace(record.InternalPricing) == "" {
		check.Reasons = append(check.Reasons, "missing_uter_sale_contract")
	} else {
		var internal model.ChannelInternalPricing
		if err := common.UnmarshalJsonStr(record.InternalPricing, &internal); err != nil {
			check.Reasons = append(check.Reasons, "malformed_uter_sale_contract")
		} else if strings.TrimSpace(internal.BillingExpr) == "" &&
			len(internal.Tiers) == 0 && internal.InputUSDPerMillion == nil {
			check.Reasons = append(check.Reasons, "missing_uter_sale_price")
		}
	}

	if len(check.Reasons) > 0 {
		check.Status = UterAPISixPriceIncorrect
	}
	return check
}

func uterAPIResolveDiscountRatio(
	official model.ChannelOfficialPricing,
	payload *GenericPricingPayload,
	base, sale map[string]decimal.Decimal,
) (float64, string, bool) {
	if official.DiscountRatio != nil && uterAPIPositiveFinite(*official.DiscountRatio) {
		return *official.DiscountRatio, "recorded_discount_ratio", true
	}
	group := strings.TrimSpace(official.DiscountGroup)
	if payload != nil && group != "" {
		if ratio, ok := payload.GroupRatio[group]; ok && uterAPIPositiveFinite(ratio) {
			return ratio, "upstream_group_ratio", true
		}
	}
	if pricingValueMapsEqual(base, sale) {
		return 1, "parity_inferred", true
	}
	return 0, "", false
}

// uterAPIPurchaseCostValues 把⑤的展示档位展开为变量名→金额。展示档位缺失时
// 退回计费表达式，由真实引擎逐维求值。
func uterAPIPurchaseCostValues(cost *model.ChannelPurchaseCost) map[string]decimal.Decimal {
	if cost == nil {
		return nil
	}
	if len(cost.Pricing.Tiers) > 0 {
		out := uterAPIInternalTierValues(&cost.Pricing.Tiers[0])
		if len(out) > 0 {
			return out
		}
	}
	raw, err := common.Marshal(cost.Pricing)
	if err != nil {
		return nil
	}
	values, ok := pricingInternalValues(string(raw), time.Now().UTC())
	if !ok {
		return nil
	}
	return values
}

// uterAPIInternalTierValues 把⑤的展示档位展开为与②③④相同的变量名。
// ⑤使用 ChannelInternalPricingTier，字段名与对外档位不同，必须显式映射，
// 不能借用对外的 pricingTierValues（会静默得到空集）。
func uterAPIInternalTierValues(tier *model.ChannelInternalPricingTier) map[string]decimal.Decimal {
	out := map[string]decimal.Decimal{}
	if tier == nil {
		return out
	}
	add := func(name string, value *model.Money) {
		if value == nil {
			return
		}
		out[name] = value.Decimal()
	}
	add("p", tier.InputUSDPerMillion)
	add("c", tier.OutputUSDPerMillion)
	add("cr", tier.CacheUSDPerMillion)
	add("cc", tier.CreateCacheUSDPerMillion)
	add("ai", tier.AudioInputUSDPerMillion)
	add("ao", tier.AudioOutputUSDPerMillion)
	add("img", tier.ImageInputUSDPerMillion)
	add("rt", tier.ThinkingOutputUSDPerMillion)
	switch strings.TrimSpace(tier.Unit) {
	case "per_call":
		add("per_call", tier.PerUnitUSD)
	case "per_second":
		add("duration", tier.PerUnitUSD)
	case "per_minute":
		add("per_minute", tier.PerUnitUSD)
	default:
		add("per_unit", tier.PerUnitUSD)
	}
	return out
}

// uterAPIScaledValuesMatch 只校验 actual 中出现的维度：actual[k] == base[k] × factor。
// 用于④对②、⑤对④的逐维复算；缺失维度不按零参与，避免把"未下发"误判成零价。
func uterAPIScaledValuesMatch(actual, base map[string]decimal.Decimal, factor float64) bool {
	if !uterAPIPositiveFinite(factor) {
		return false
	}
	if len(actual) == 0 {
		return false
	}
	for key, value := range actual {
		expected, ok := base[key]
		if !ok {
			return false
		}
		if !pricingDecimalClose(value, expected.Mul(decimal.NewFromFloat(factor))) {
			return false
		}
	}
	return true
}

// uterAPIValuesMatchSubset 校验 actual 中每个维度都与 expected 相同；expected
// 多出的维度不参与（多档表达式只解析出首档时，②可能只覆盖首档维度）。
func uterAPIValuesMatchSubset(actual, expected map[string]decimal.Decimal) bool {
	if len(actual) == 0 {
		return false
	}
	for key, value := range actual {
		other, ok := expected[key]
		if !ok {
			return false
		}
		if !pricingDecimalClose(value, other) {
			return false
		}
	}
	return true
}

func uterAPIPositiveFinite(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

func uterAPIStringInSlice(items []string, target string) bool {
	target = strings.TrimSpace(target)
	for _, item := range items {
		if strings.TrimSpace(item) == target {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// 冻结记录与五路交叉核验报告（文档 §9 / §10.3）
// ---------------------------------------------------------------------------

// UterAPIFreeze 是核对开始前的冻结记录。pricing_version、模型数、分组数、
// 文档指纹任一变化，整批结果作废重跑，禁止局部修补（文档 §1.1 已实测
// pricing_version 单独不可信，因此指纹与规模一起冻结）。
type UterAPIFreeze struct {
	SpecVersion            string  `json:"spec_version"`
	Provider               string  `json:"provider"`
	ChannelType            int     `json:"channel_type"`
	PricingVersion         string  `json:"pricing_version"`
	DocumentFingerprint    string  `json:"document_fingerprint"`
	ModelCount             int     `json:"model_count"`
	GroupCount             int     `json:"group_count"`
	ScopeModelCount        int     `json:"scope_model_count"`
	ScopeGroupCount        int     `json:"scope_group_count"`
	USDExchangeRate        float64 `json:"usd_exchange_rate"`
	CreditPurchaseCostRate float64 `json:"credit_purchase_cost_rate"`
}

// UterAPIPathVerdict 是单路核验结论。
type UterAPIPathVerdict struct {
	Checked bool   `json:"checked"`
	Passed  bool   `json:"passed"`
	Reason  string `json:"reason,omitempty"`
}

// UterAPIReviewItem 标记一个 fail-closed 的模型/原因码。
type UterAPIReviewItem struct {
	Provider  string `json:"provider"`
	ModelName string `json:"model_name"`
	Code      string `json:"code"`
	Reason    string `json:"reason"`
}

// UterAPIExternalEvidence 是浏览器与截图两路的外部证据。代码层不生成、
// 不推断这两路；缺证据时报告恒 blocked，禁止宣称交叉验证通过。
type UterAPIExternalEvidence struct {
	BrowserChecked           bool   `json:"browser_checked"`
	BrowserPassed            bool   `json:"browser_passed"`
	BrowserReason            string `json:"browser_reason,omitempty"`
	BrowserEvidenceHash      string `json:"browser_evidence_hash,omitempty"`
	ScreenshotChecked        bool   `json:"screenshot_checked"`
	ScreenshotPassed         bool   `json:"screenshot_passed"`
	ScreenshotReason         string `json:"screenshot_reason,omitempty"`
	ScreenshotEvidenceHash   string `json:"screenshot_evidence_hash,omitempty"`
	ScreenshotPricingVersion string `json:"screenshot_pricing_version,omitempty"`
}

// UterAPIFiveWayReport 是文档 §9 的五路交叉核验报告。
type UterAPIFiveWayReport struct {
	Freeze              UterAPIFreeze          `json:"freeze"`
	Verified            bool                   `json:"COHERENT_VERIFIED"`
	SourceDriftDetected bool                   `json:"source_drift_detected"`
	APIPath             UterAPIPathVerdict     `json:"api_path"`
	DatabasePath        UterAPIPathVerdict     `json:"database_path"`
	ArithmeticPath      UterAPIPathVerdict     `json:"arithmetic_path"`
	BrowserPath         UterAPIPathVerdict     `json:"browser_path"`
	ScreenshotPath      UterAPIPathVerdict     `json:"screenshot_path"`
	Checks              []UterAPISixPriceCheck `json:"checks,omitempty"`
	NeedsReview         []UterAPIReviewItem    `json:"needs_review,omitempty"`
	Blocked             []UterAPIReviewItem    `json:"blocked,omitempty"`
}

// BuildUterAPIFreeze 从上游文档与实时换算参数构造冻结记录。
func BuildUterAPIFreeze(provider string, payload *GenericPricingPayload, fx UterAPISixPriceFX) UterAPIFreeze {
	freeze := UterAPIFreeze{
		SpecVersion:            UterAPISixPriceSpecVersion,
		Provider:               strings.TrimSpace(provider),
		USDExchangeRate:        fx.USDExchangeRate,
		CreditPurchaseCostRate: fx.CreditPurchaseCostRate,
	}
	if scope, ok := UterAPIChannelScopeFor(provider); ok {
		freeze.ChannelType = scope.ChannelType
		freeze.ScopeModelCount = len(scope.Models)
		freeze.ScopeGroupCount = len(scope.Groups)
	}
	if payload == nil {
		return freeze
	}
	freeze.PricingVersion = strings.TrimSpace(payload.PricingVersion)
	freeze.DocumentFingerprint = strings.TrimSpace(payload.DocumentFingerprint)
	freeze.ModelCount = len(payload.Data)
	freeze.GroupCount = len(payload.GroupRatio)
	return freeze
}

// BuildUterAPIFiveWayReport 构造不带外部证据的报告。浏览器/截图两路固定
// blocked（EXTERNAL_EVIDENCE_REQUIRED），因此 Verified 恒为 false。
func BuildUterAPIFiveWayReport(
	provider string,
	payload *GenericPricingPayload,
	records []model.ChannelOfficialPricingRecord,
	fx UterAPISixPriceFX,
) UterAPIFiveWayReport {
	return BuildUterAPIFiveWayReportWithEvidence(provider, payload, records, fx, UterAPIExternalEvidence{})
}

// BuildUterAPIFiveWayReportWithEvidence 构造五路核验报告。
//
// fail-closed 语义：
//   - API 路证明上游文档可用且每行表达式可执行；
//   - 数据库路证明记录身份与六价骨架完整；
//   - 算术路逐行复算 ②=③、②=上游首档、④=②×r÷A、⑤=④×c，并校验渠道范围；
//   - 浏览器/截图两路只接受外部证据，代码层不伪造通过；
//   - 任一路未通过、任一 needs_review/blocked、或冻结批次漂移，
//     COHERENT_VERIFIED 恒为 false。
func BuildUterAPIFiveWayReportWithEvidence(
	provider string,
	payload *GenericPricingPayload,
	records []model.ChannelOfficialPricingRecord,
	fx UterAPISixPriceFX,
	evidence UterAPIExternalEvidence,
) UterAPIFiveWayReport {
	var payloads []*GenericPricingPayload
	if payload != nil {
		payloads = []*GenericPricingPayload{payload}
	}
	return BuildUterAPIFiveWayReportMultiKey(provider, payloads, records, fx, evidence)
}

// BuildUterAPIFiveWayReportMultiKey 在单份报告之上追加多密钥一致性核验：
// 每个启用密钥抓到的文档必须给出相同的 group_ratio 与相同指纹，否则
// API 路 fail-closed。任一密钥文档语义变化都必须触发重算（文档 §10.1）。
func BuildUterAPIFiveWayReportMultiKey(
	provider string,
	payloads []*GenericPricingPayload,
	records []model.ChannelOfficialPricingRecord,
	fx UterAPISixPriceFX,
	evidence UterAPIExternalEvidence,
) UterAPIFiveWayReport {
	var primary *GenericPricingPayload
	if len(payloads) > 0 {
		primary = payloads[0]
	}
	report := buildUterAPIFiveWayReportSingle(provider, primary, records, fx, evidence)
	if len(payloads) > 1 {
		report.APIPath, report.NeedsReview = uterAPIApplyMultiKeyConsistency(
			provider, payloads, report.APIPath, report.NeedsReview,
		)
		report.SourceDriftDetected = report.SourceDriftDetected ||
			uterAPIMultiKeyFingerprintsDiverge(payloads)
	}
	uterAPIRecomputeVerified(&report)
	return report
}

func buildUterAPIFiveWayReportSingle(
	provider string,
	payload *GenericPricingPayload,
	records []model.ChannelOfficialPricingRecord,
	fx UterAPISixPriceFX,
	evidence UterAPIExternalEvidence,
) UterAPIFiveWayReport {
	report := UterAPIFiveWayReport{Freeze: BuildUterAPIFreeze(provider, payload, fx)}
	scope, scopeOK := UterAPIChannelScopeFor(provider)
	if !scopeOK {
		report.Blocked = append(report.Blocked, UterAPIReviewItem{
			Provider: strings.TrimSpace(provider),
			Code:     "UNKNOWN_PROVIDER",
			Reason:   "provider 不在优特-API/优特-Claude/优特-GPT 范围内",
		})
		report.SourceDriftDetected = true
		return report
	}

	// 冻结批次漂移：版本、模型数、分组数任一不符即整批作废。
	if report.Freeze.PricingVersion != UterAPIFrozenPricingVersion ||
		report.Freeze.ModelCount != UterAPIFrozenModelCount ||
		report.Freeze.GroupCount != UterAPIFrozenGroupCount {
		report.SourceDriftDetected = true
	}

	report.APIPath = uterAPIAPIpathVerdict(provider, payload, scope)
	report.DatabasePath = uterAPIDatabasePathVerdict(provider, records, scope)

	// 算术路：逐行六价复算。
	arith := UterAPIPathVerdict{Checked: true, Passed: true}
	for _, record := range records {
		check := VerifyUterAPIRecordSixPrice(record, payload, fx)
		report.Checks = append(report.Checks, check)
		switch check.Status {
		case UterAPISixPriceCorrect:
		case UterAPISixPriceNotApplicable:
			arith.Passed = false
			arith.Reason = "SIX_PRICE_NOT_APPLICABLE"
			report.NeedsReview = append(report.NeedsReview, UterAPIReviewItem{
				Provider:  check.Provider,
				ModelName: check.ModelName,
				Code:      "SIX_PRICE_NOT_APPLICABLE",
				Reason:    strings.Join(check.Reasons, ","),
			})
		default:
			arith.Passed = false
			arith.Reason = "SIX_PRICE_MISMATCH"
			code := "SIX_PRICE_MISMATCH"
			if len(check.Reasons) > 0 {
				code = strings.ToUpper(check.Reasons[0])
			}
			report.NeedsReview = append(report.NeedsReview, UterAPIReviewItem{
				Provider:  check.Provider,
				ModelName: check.ModelName,
				Code:      code,
				Reason:    strings.Join(check.Reasons, ","),
			})
		}
	}
	if len(records) == 0 {
		arith.Passed = false
		arith.Reason = "NO_RECORDS"
	}
	report.ArithmeticPath = arith

	// 范围裁剪：渠道范围内模型缺失、或文档夹带范围外模型，均需人工复核。
	report.NeedsReview = append(report.NeedsReview, uterAPIScopeReviewItems(provider, payload, scope)...)
	sort.SliceStable(report.NeedsReview, func(i, j int) bool {
		if report.NeedsReview[i].ModelName != report.NeedsReview[j].ModelName {
			return report.NeedsReview[i].ModelName < report.NeedsReview[j].ModelName
		}
		return report.NeedsReview[i].Code < report.NeedsReview[j].Code
	})

	report.BrowserPath = uterAPIExternalVerdict(
		evidence.BrowserChecked, evidence.BrowserPassed, evidence.BrowserReason,
	)
	report.ScreenshotPath = uterAPIExternalVerdict(
		evidence.ScreenshotChecked, evidence.ScreenshotPassed, evidence.ScreenshotReason,
	)
	// 截图必须与当前冻结版本同批，否则证据失效。
	if report.ScreenshotPath.Passed &&
		strings.TrimSpace(evidence.ScreenshotPricingVersion) != report.Freeze.PricingVersion {
		report.ScreenshotPath = UterAPIPathVerdict{
			Checked: evidence.ScreenshotChecked,
			Passed:  false,
			Reason:  "SCREENSHOT_PRICING_VERSION_MISMATCH",
		}
	}

	uterAPIRecomputeVerified(&report)
	return report
}

// uterAPIRecomputeVerified 是唯一的通过判定式，任何新增证据/复核都必须走这里，
// 防止某条分支漏掉某个条件。
func uterAPIRecomputeVerified(report *UterAPIFiveWayReport) {
	report.Verified = report.APIPath.Passed && report.DatabasePath.Passed &&
		report.ArithmeticPath.Passed && report.BrowserPath.Passed &&
		report.ScreenshotPath.Passed && len(report.NeedsReview) == 0 &&
		len(report.Blocked) == 0 && !report.SourceDriftDetected
}

// uterAPIApplyMultiKeyConsistency 校验多密钥文档的分组倍率一致。倍率不一致
// 说明不同密钥看到的上游报价不同，必须整批停发，禁止取第一份继续算。
func uterAPIApplyMultiKeyConsistency(
	provider string,
	payloads []*GenericPricingPayload,
	verdict UterAPIPathVerdict,
	review []UterAPIReviewItem,
) (UterAPIPathVerdict, []UterAPIReviewItem) {
	scope, ok := UterAPIChannelScopeFor(provider)
	if !ok {
		return verdict, review
	}
	for _, group := range scope.Groups {
		base, hasBase := uterAPIGroupRatio(payloads[0], group)
		if !hasBase {
			continue
		}
		for i := 1; i < len(payloads); i++ {
			other, ok := uterAPIGroupRatio(payloads[i], group)
			if !ok || !uterAPIRatioEqual(base, other) {
				verdict.Passed = false
				verdict.Reason = "MULTI_KEY_GROUP_RATIO_MISMATCH:" + group
				review = append(review, UterAPIReviewItem{
					Provider:  strings.TrimSpace(provider),
					ModelName: group,
					Code:      "MULTI_KEY_GROUP_RATIO_MISMATCH",
					Reason:    "同一分组在不同密钥文档中的 group_ratio 不一致",
				})
				return verdict, review
			}
		}
	}
	return verdict, review
}

func uterAPIGroupRatio(payload *GenericPricingPayload, group string) (float64, bool) {
	if payload == nil {
		return 0, false
	}
	ratio, ok := payload.GroupRatio[group]
	if !ok || !uterAPIPositiveFinite(ratio) {
		return 0, false
	}
	return ratio, true
}

func uterAPIRatioEqual(left, right float64) bool {
	diff := math.Abs(left - right)
	return diff <= 1e-12 || diff <= math.Abs(left)*1e-9
}

// uterAPIMultiKeyFingerprintsDiverge 报告多密钥文档指纹是否不一致。指纹不同
// 说明不同密钥拿到的文档语义不同，属于来源漂移，必须人工复核。
func uterAPIMultiKeyFingerprintsDiverge(payloads []*GenericPricingPayload) bool {
	seen := make(map[string]bool, len(payloads))
	for _, payload := range payloads {
		if payload == nil {
			continue
		}
		fp := strings.TrimSpace(payload.DocumentFingerprint)
		if fp == "" {
			return true
		}
		seen[fp] = true
	}
	return len(seen) > 1
}

func uterAPIExternalVerdict(checked, passed bool, reason string) UterAPIPathVerdict {
	if !checked {
		return UterAPIPathVerdict{Checked: false, Passed: false, Reason: UterAPIExternalEvidenceRequired}
	}
	if !passed {
		if strings.TrimSpace(reason) == "" {
			reason = "EXTERNAL_EVIDENCE_FAILED"
		}
		return UterAPIPathVerdict{Checked: true, Passed: false, Reason: reason}
	}
	return UterAPIPathVerdict{Checked: true, Passed: true, Reason: strings.TrimSpace(reason)}
}

func uterAPIAPIpathVerdict(
	provider string,
	payload *GenericPricingPayload,
	scope UterAPIChannelScope,
) UterAPIPathVerdict {
	if payload == nil {
		return UterAPIPathVerdict{Checked: true, Reason: "NO_UPSTREAM_PAYLOAD"}
	}
	if payload.Success != nil && !*payload.Success {
		return UterAPIPathVerdict{Checked: true, Reason: "UPSTREAM_SUCCESS_FALSE"}
	}
	if len(payload.Data) == 0 {
		return UterAPIPathVerdict{Checked: true, Reason: "NO_MODELS"}
	}
	for _, entry := range payload.Data {
		expr := strings.TrimSpace(entry.BillingExpr)
		if expr == "" || !NormalizeUpstreamExpression(expr).Executable {
			return UterAPIPathVerdict{
				Checked: true,
				Reason:  "UNEXECUTABLE_EXPRESSION:" + strings.TrimSpace(entry.ModelName),
			}
		}
	}
	return UterAPIPathVerdict{Checked: true, Passed: true, Reason: provider}
}

func uterAPIDatabasePathVerdict(
	provider string,
	records []model.ChannelOfficialPricingRecord,
	scope UterAPIChannelScope,
) UterAPIPathVerdict {
	if len(records) == 0 {
		return UterAPIPathVerdict{Checked: true, Reason: "NO_PRICING_RECORDS"}
	}
	for _, record := range records {
		if !strings.EqualFold(strings.TrimSpace(record.Provider), provider) {
			return UterAPIPathVerdict{
				Checked: true,
				Reason:  "PROVIDER_MISMATCH:" + strings.TrimSpace(record.ModelName),
			}
		}
		if strings.TrimSpace(record.NormalizedPricing) == "" {
			return UterAPIPathVerdict{
				Checked: true,
				Reason:  "MISSING_NORMALIZED_PRICING:" + strings.TrimSpace(record.ModelName),
			}
		}
		var official model.ChannelOfficialPricing
		if err := common.UnmarshalJsonStr(record.NormalizedPricing, &official); err != nil {
			return UterAPIPathVerdict{
				Checked: true,
				Reason:  "MALFORMED_NORMALIZED_PRICING:" + strings.TrimSpace(record.ModelName),
			}
		}
		if official.CardOriginalPrice == nil || official.ChannelOriginalPrice == nil ||
			official.ChannelPrice == nil {
			return UterAPIPathVerdict{
				Checked: true,
				Reason:  "INCOMPLETE_SIX_PRICE:" + strings.TrimSpace(record.ModelName),
			}
		}
	}
	return UterAPIPathVerdict{Checked: true, Passed: true, Reason: provider}
}

func uterAPIScopeReviewItems(
	provider string,
	payload *GenericPricingPayload,
	scope UterAPIChannelScope,
) []UterAPIReviewItem {
	if payload == nil {
		return nil
	}
	present := make(map[string]bool, len(payload.Data))
	items := make([]UterAPIReviewItem, 0)
	for _, entry := range payload.Data {
		name := strings.TrimSpace(entry.ModelName)
		if name == "" {
			continue
		}
		present[name] = true
		if !uterAPIStringInSlice(scope.Models, name) {
			items = append(items, UterAPIReviewItem{
				Provider:  strings.TrimSpace(provider),
				ModelName: name,
				Code:      "MODEL_OUTSIDE_CHANNEL_SCOPE",
				Reason:    "上游文档包含该渠道范围外的模型，禁止跨渠道落库",
			})
		}
	}
	for _, name := range scope.Models {
		if !present[strings.TrimSpace(name)] {
			items = append(items, UterAPIReviewItem{
				Provider:  strings.TrimSpace(provider),
				ModelName: strings.TrimSpace(name),
				Code:      "MODEL_MISSING_FROM_UPSTREAM",
				Reason:    "渠道范围内模型未出现在上游文档，禁止用历史行回填",
			})
		}
	}
	return items
}
