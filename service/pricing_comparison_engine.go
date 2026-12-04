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
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

// PricingComparisonEngine 是后端唯一比较结果生产者（方案 §8.1）。
// 它只消费单一显示契约 channelPriceDisplayView 产出的字段，
// 不引入第二套价格转换逻辑，避免前后端口径分叉。
type PricingComparisonEngine struct{}

// ComparisonDimension 是单个维度的比较结果。
type ComparisonDimension struct {
	Official   string `json:"official"`
	Utter      string `json:"utter"`
	Ratio      string `json:"ratio,omitempty"`
	Status     string `json:"status"`
	SourceType string `json:"source_type,omitempty"`
}

// ComparisonBadge 是角标结果。算法保持已授权规则：优特价/官方价、
// 无官方价不显示、多档取第一档与同档官方价比较。
type ComparisonBadge struct {
	Visible bool   `json:"visible"`
	Ratio   string `json:"ratio,omitempty"`
	Basis   string `json:"basis,omitempty"`
}

// ComparisonStatusNotApplicable 表示该模型没有这个计费维度；它既不是
// UNVERIFIED（证据不足），也不是 VERIFIED（可发布），不得参与角标比较。
const ComparisonStatusNotApplicable = "NOT_APPLICABLE"

// PricingTierSemantics 显式声明档位业务语义（方案 §3.6 / §7.2）。
// 数组顺序只用于兼容历史数据，不能再充当基准档或生效档的隐含依据。
type PricingTierSemantics struct {
	BaselineTier string `json:"baseline_tier,omitempty"`
	ActiveTier   string `json:"active_tier,omitempty"`
	// TierSelectionStrategy 明确档位选择策略（方案 §7 维度矩阵声明项）：
	// "first_matching_condition" 表示按注入时刻与条件匹配的首个档位，绝不猜
	// 测最低价或按数组下标对齐。
	TierSelectionStrategy string `json:"tier_selection_strategy,omitempty"`
	ConditionScope        string `json:"condition_scope,omitempty"`
	Unit                  string `json:"unit,omitempty"`
	Timezone              string `json:"timezone,omitempty"`
	EffectiveFrom         string `json:"effective_from,omitempty"`
	EffectiveUntil        string `json:"effective_until,omitempty"`
}

// TierSelectionFirstMatching 是唯一允许的档位选择策略值。
const TierSelectionFirstMatching = "first_matching_condition"

// PricingComparisonBasis 记录本次比较所采用的档位、时区、取值时刻与源版本，
// 让影子比对能区分「价格不同」和「比较基准不同」。
type PricingComparisonBasis struct {
	TierLabel      string               `json:"tier_label,omitempty"`
	Timezone       string               `json:"timezone,omitempty"`
	EffectiveAt    string               `json:"effective_at,omitempty"`
	SourceVersions map[string]string    `json:"source_versions,omitempty"`
	TierSemantics  PricingTierSemantics `json:"tier_semantics,omitempty"`
}

// ComparisonIdentity 是后端返回的规范化比较身份。前端缓存键必须使用
// IdentityKey，禁止自行用模型名+渠道 ID 拼装（那样会合并不同条件）。
type ComparisonIdentity struct {
	ModelName         string `json:"model_name"`
	ChannelID         int    `json:"channel_id"`
	Provider          string `json:"provider,omitempty"`
	Region            string `json:"region,omitempty"`
	DeploymentID      string `json:"deployment_id,omitempty"`
	ServiceTier       string `json:"service_tier,omitempty"`
	ConditionKey      string `json:"condition_key,omitempty"`
	Batch             *bool  `json:"batch,omitempty"`
	LongContext       *bool  `json:"long_context,omitempty"`
	Unit              string `json:"unit,omitempty"`
	Currency          string `json:"currency,omitempty"`
	PriceDimension    string `json:"price_dimension,omitempty"`
	MinInputTokens    int64  `json:"min_input_tokens,omitempty"`
	MaxInputTokens    int64  `json:"max_input_tokens,omitempty"`
	TimeBand          string `json:"time_band,omitempty"`
	IdentityKey       string `json:"identity_key"`
	DimensionStatus   string `json:"dimension_status,omitempty"`
	DimensionMismatch string `json:"dimension_mismatch,omitempty"`
}

// PricingComparisonResult 是统一比较结果。
type PricingComparisonResult struct {
	Model              string                         `json:"model"`
	ChannelID          int                            `json:"channel_id,omitempty"`
	Group              string                         `json:"group,omitempty"`
	Dimension          string                         `json:"dimension,omitempty"`
	At                 string                         `json:"at,omitempty"`
	Dimensions         map[string]ComparisonDimension `json:"dimensions"`
	Badge              ComparisonBadge                `json:"badge"`
	Basis              PricingComparisonBasis         `json:"basis"`
	VerificationStatus string                         `json:"verification_status"`
	FreshnessStatus    string                         `json:"freshness_status"`
	PricingVersion     string                         `json:"pricing_version,omitempty"`
	// Identity 是本次比较适用的完整价格条件。前端缓存键与展示范围都据此生成。
	Identity *ComparisonIdentity `json:"identity,omitempty"`
}

// BuildComparisonIdentity 把后端价格条件维度转换成前端唯一可用的比较身份。
// IdentityKey 是 model.ChannelPricingDimensionsKey 的摘要，保证缓存键与
// 数据库/比较层使用同一套维度定义。
func BuildComparisonIdentity(
	modelName string, channelID int, provider string,
	dims model.ChannelPricingDimensions,
) ComparisonIdentity {
	return ComparisonIdentity{
		ModelName:      modelName,
		ChannelID:      channelID,
		Provider:       provider,
		Region:         dims.Region,
		DeploymentID:   dims.DeploymentID,
		ServiceTier:    dims.ServiceTier,
		ConditionKey:   dims.ConditionKey,
		Batch:          dims.Batch,
		LongContext:    dims.LongContext,
		Unit:           dims.Unit,
		Currency:       dims.Currency,
		PriceDimension: dims.PriceDimension,
		MinInputTokens: dims.MinInputTokens,
		MaxInputTokens: dims.MaxInputTokens,
		TimeBand:       dims.TimeBand,
		IdentityKey:    model.ChannelPricingDimensionsKey(dims),
	}
}

// CompareFromDisplayContract 基于单一显示契约计算比较结果。
// official/utter 都是十进制字符串；无官方价时角标不可见（H3）。
func (PricingComparisonEngine) CompareFromDisplayContract(modelName string, official, utter map[string]string, officialVerified bool) PricingComparisonResult {
	result := PricingComparisonResult{
		Model:              modelName,
		Dimensions:         make(map[string]ComparisonDimension),
		VerificationStatus: string(model.PriceVerificationUnverifiedValue),
		FreshnessStatus:    string(model.PriceFreshnessStale),
	}
	for dim, utterVal := range utter {
		officialVal, hasOfficial := official[dim]
		cd := ComparisonDimension{Utter: utterVal}
		if !hasOfficial || strings.TrimSpace(officialVal) == "" {
			cd.Status = string(model.PriceVerificationUnverifiedValue)
			cd.Official = ""
			result.Dimensions[dim] = cd
			continue
		}
		cd.Official = officialVal
		ratio := model.FormatRatio(utterVal, officialVal)
		if ratio == "" {
			cd.Status = string(model.PriceVerificationNeedsReview)
			cd.Ratio = ""
		} else if officialVerified {
			cd.Status = string(model.PriceVerificationVerified)
			cd.Ratio = ratio
		} else {
			// 官方价未验证时不产出 Ratio：角标依赖 Ratio 非空才显示，
			// 防止未验证价格被当成已验证折扣展示（方案 §9.1）。
			cd.Status = string(model.PriceVerificationUnverifiedValue)
			cd.Ratio = ""
		}
		result.Dimensions[dim] = cd
	}
	// 角标只用 input 维度（H3：单一角标，第一档），无官方价或不可比则不显示。
	if input, ok := result.Dimensions["input"]; ok && input.Official != "" && input.Ratio != "" {
		result.Badge = ComparisonBadge{Visible: true, Ratio: input.Ratio, Basis: "FIRST_TIER_INPUT"}
	}
	if officialVerified {
		result.VerificationStatus = string(model.PriceVerificationVerified)
		result.FreshnessStatus = string(model.PriceFreshnessCurrentVerified)
	}
	return result
}

// CompareDecimal 比较两个十进制字符串是否相等，供影子比对使用。
// 任一不可解析时返回 false（fail-closed，不把解析失败当作"一致"）。
func CompareDecimal(a, b string) bool {
	av, aerr := decimal.NewFromString(strings.TrimSpace(a))
	bv, berr := decimal.NewFromString(strings.TrimSpace(b))
	if aerr != nil || berr != nil {
		return false
	}
	return av.Equal(bv)
}

// CompareFromPricingView 基于单一显示契约 model.Pricing 与同源
// official_prices 产出完整比较结果。它只读取 channelPriceDisplayView 已写入
// 的字段，不引入第二套价格转换（方案 §8.1）。
//
// dimension 为空时返回全部维度；at 用于冻结分时档位的取值时刻。无法从
// 显示契约独立归因的比价路径返回 NOT_COMPARABLE，绝不猜测档位。
func (PricingComparisonEngine) CompareFromPricingView(
	view *model.Pricing,
	official map[string]float64,
	displayRatio float64,
	dimension string,
	at time.Time,
) PricingComparisonResult {
	result := PricingComparisonResult{
		Model:              view.ModelName,
		Dimensions:         make(map[string]ComparisonDimension),
		Dimension:          strings.TrimSpace(dimension),
		At:                 at.UTC().Format(time.RFC3339),
		VerificationStatus: string(model.PriceVerificationUnverifiedValue),
		FreshnessStatus:    string(model.PriceFreshnessStale),
		PricingVersion:     view.PricingVersion,
		Basis: PricingComparisonBasis{
			EffectiveAt: at.UTC().Format(time.RFC3339),
			Timezone:    "UTC",
			SourceVersions: map[string]string{
				"pricing_version": view.PricingVersion,
				"expression":      billingexpr.ExprHashString(view.BillingExpr),
				"official_source": view.ChannelOfficialSource,
			},
			TierSemantics: PricingTierSemantics{
				TierSelectionStrategy: TierSelectionFirstMatching,
				Timezone:              "UTC",
				EffectiveFrom:         at.UTC().Format(time.RFC3339),
			},
		},
	}

	officialSource := strings.TrimSpace(view.ChannelOfficialSource)
	put := func(key, officialUSD, utterUSD string) {
		if result.Dimension != "" && result.Dimension != key {
			return
		}
		cd := ComparisonDimension{
			Official:   officialUSD,
			Utter:      utterUSD,
			Status:     string(model.PriceVerificationUnverifiedValue),
			SourceType: officialSource,
		}
		if officialUSD == "" && utterUSD == "" {
			cd.Status = ComparisonStatusNotApplicable
			result.Dimensions[key] = cd
			return
		}
		if officialUSD != "" && utterUSD != "" {
			ratio := model.FormatRatio(utterUSD, officialUSD)
			if ratio != "" && view.ChannelOfficialVerified {
				cd.Status = string(model.PriceVerificationVerified)
				cd.Ratio = ratio
			} else if ratio == "" {
				cd.Status = string(model.PriceVerificationNeedsReview)
			}
		}
		result.Dimensions[key] = cd
	}
	decimalString := func(v float64) string {
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return ""
		}
		return decimal.NewFromFloat(v).StringFixed(6)
	}

	officialInputUSD := positiveOr(official["model_ratio"], view.ChannelOfficialModelRatio) * 2
	utterInputUSD := view.ModelRatio * 2
	if dynamic := dynamicInputUSD(view, at); dynamic > 0 {
		utterInputUSD = dynamic
	}
	put("input", decimalString(officialInputUSD), decimalString(utterInputUSD))
	put("output",
		decimalString(officialInputUSD*positiveOr(official["completion_ratio"], view.ChannelOfficialCompletionRatio)),
		decimalString(utterInputUSD*view.CompletionRatio))
	if view.CacheRatio != nil {
		put("cache_read",
			decimalString(officialInputUSD*positiveOr(official["cache_ratio"], view.ChannelOfficialCacheRatio)),
			decimalString(utterInputUSD**view.CacheRatio))
	}
	if perSecond := positiveOr(official["official_price_per_second"], view.ChannelOfficialPerSecondUSD); perSecond > 0 {
		put("per_second", decimalString(perSecond), decimalString(salePerSecondUSD(view)))
	}
	if perImage := official["official_price_per_image"]; perImage > 0 {
		put("per_image", decimalString(perImage), decimalString(lastImageCountPrice(view.BillingExpr)))
	}
	if requestPrice := official["model_price"]; requestPrice > 0 {
		put("request", decimalString(requestPrice), decimalString(view.ModelPrice))
	}

	ratio, basis, comparable := comparisonBadgeRatio(view, official, displayRatio, at)
	if comparable {
		result.Badge = ComparisonBadge{
			Visible: true,
			Ratio:   model.FormatRatio(decimal.NewFromFloat(ratio).StringFixed(8), "1"),
			Basis:   basis,
		}
		result.Basis.TierLabel = basis
		result.Basis.TierSemantics.ActiveTier = basis
		result.Basis.TierSemantics.ConditionScope = "tier_condition"
		result.Basis.TierSemantics.Unit = comparisonBasisUnit(basis)
		if strings.HasPrefix(basis, "FIRST_TIER:") {
			label := strings.TrimPrefix(basis, "FIRST_TIER:")
			result.Basis.TierSemantics.BaselineTier = label
			result.Basis.TierSemantics.ActiveTier = label
		}
	} else {
		result.Badge = ComparisonBadge{Visible: false, Basis: "NOT_COMPARABLE"}
		result.Basis.TierSemantics.ConditionScope = "not_comparable"
	}
	// 请求了不存在的维度时显式声明 NOT_APPLICABLE，禁止用空对象让调用方
	// 误以为该维度已验证或证据不足。
	if result.Dimension != "" {
		if _, ok := result.Dimensions[result.Dimension]; !ok {
			result.Dimensions[result.Dimension] = ComparisonDimension{Status: ComparisonStatusNotApplicable}
		}
	}
	// 状态元数据来自同一条官方价证据链，禁止在比较引擎里硬编码
	// VERIFIED/CURRENT_VERIFIED：过期证据必须如实回报真实状态。
	// 字段为空时保持默认 UNVERIFIED/STALE，绝不把缺失状态补成已验证。
	if status := strings.TrimSpace(view.ChannelOfficialVerificationStatus); status != "" {
		result.VerificationStatus = status
	}
	if state := strings.TrimSpace(view.ChannelOfficialFreshnessState); state != "" {
		result.FreshnessStatus = state
	}
	return result
}

// comparisonBasisUnit 把已授权比较口径映射为显式计费单位，避免调用方从
// BASIS 字符串猜测。首档任务价的具体单位由上游档位声明，不在此臆造。
func comparisonBasisUnit(basis string) string {
	switch strings.ToUpper(strings.TrimSpace(basis)) {
	case "PER_SECOND":
		return "per_second"
	case "PER_IMAGE":
		return "per_image"
	case "REQUEST":
		return "per_request"
	case "TOKEN_RATIO", "TOKEN_TIER":
		return "per_1m_token"
	default:
		return ""
	}
}

func positiveOr(primary, fallback float64) float64 {
	if primary > 0 && !math.IsNaN(primary) && !math.IsInf(primary, 0) {
		return primary
	}
	if fallback > 0 && !math.IsNaN(fallback) && !math.IsInf(fallback, 0) {
		return fallback
	}
	return 0
}

func comparisonBadgeRatio(
	view *model.Pricing,
	official map[string]float64,
	displayRatio float64,
	at time.Time,
) (float64, string, bool) {
	if displayRatio <= 0 || math.IsNaN(displayRatio) || math.IsInf(displayRatio, 0) {
		displayRatio = 1
	}
	if hasOnlyNonBillableChannelPrices(view) {
		return 0, "NOT_COMPARABLE", false
	}

	// 按秒计费必须先于 token 路径，避免名义 model_ratio 与秒价错比。
	officialPerSecond := positiveOr(official["official_price_per_second"], view.ChannelOfficialPerSecondUSD)
	salePerSecond := salePerSecondUSD(view)
	if salePerSecond > 0 {
		if officialPerSecond > 0 {
			return salePerSecond * displayRatio / officialPerSecond, "PER_SECOND", true
		}
		return 0, "NOT_COMPARABLE", false
	}

	if ratio, basis, ok := taskFirstTierRatio(view); ok {
		return ratio * displayRatio, basis, true
	}

	if salePerImage := lastImageCountPrice(view.BillingExpr); salePerImage > 0 {
		officialPerImage := official["official_price_per_image"]
		if officialPerImage > 0 {
			return salePerImage * displayRatio / officialPerImage, "PER_IMAGE", true
		}
		return 0, "NOT_COMPARABLE", false
	}

	if view.QuotaType == 1 && view.ModelPrice > 0 && official["model_price"] > 0 {
		return view.ModelPrice * displayRatio / official["model_price"], "REQUEST", true
	}

	if dynamic := dynamicInputUSD(view, at); dynamic > 0 && official["model_ratio"] > 0 {
		return dynamic * displayRatio / (official["model_ratio"] * 2), "TOKEN_TIER", true
	}
	if view.ModelRatio > 0 && official["model_ratio"] > 0 {
		return view.ModelRatio * displayRatio / official["model_ratio"], "TOKEN_RATIO", true
	}
	return 0, "NOT_COMPARABLE", false
}

func salePerSecondUSD(view *model.Pricing) float64 {
	if view == nil {
		return 0
	}
	if sale := lastDurationPrice(view.BillingExpr); sale > 0 {
		return sale
	}
	if view.ChannelInternalPerSecondUSD > 0 {
		return view.ChannelInternalPerSecondUSD
	}
	return 0
}

func lastDurationPrice(expression string) float64 {
	matches := uterRouteExprDurationTerm.FindAllStringSubmatch(expression, -1)
	last := 0.0
	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		value, err := decimal.NewFromString(match[2])
		if err != nil || !value.IsPositive() {
			continue
		}
		parsed, _ := value.Float64()
		last = parsed
	}
	return last
}

var comparisonImageCountTerm = regexp.MustCompile(`u\(\s*["']image_count["']\s*\)\s*\*\s*([0-9]+(?:\.[0-9]+)?)`)

func lastImageCountPrice(expression string) float64 {
	matches := comparisonImageCountTerm.FindAllStringSubmatch(expression, -1)
	last := 0.0
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		value, err := decimal.NewFromString(match[1])
		if err != nil || !value.IsPositive() {
			continue
		}
		parsed, _ := value.Float64()
		last = parsed
	}
	return last
}

// comparisonPricedVars 是表达式里真正参与计价的 token 变量。出现两个及以上
// 时，单个"首档单位售价"无法唯一归因，必须判 NOT_COMPARABLE。
var comparisonPricedVars = []string{
	"p", "c", "cr", "cc", "cc1h", "cc12h",
	"img", "img_cr", "img_o", "ai", "ao", "rt",
}

// taskFirstTierSalePrice 用统一表达式引擎求首档单位售价，替代此前比较引擎
// 自建的正则解析路径（方案 §7.3 第一阶段：统一解析结果结构）。
//
// 做法：用最小计量单位（1 token / 1 秒 / 1 张）跑一次表达式，命中第一档，
// 再按计费单位换算成 USD-per-1M-token 或单价。最小输入同时保证不会因为
// 输入过大误命中长上下文档。
func taskFirstTierSalePrice(expression string) (sale float64, tier string, ok bool) {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return 0, "", false
	}
	usedVars := billingexpr.UsedVars(expression)
	if usedVars == nil {
		return 0, "", false
	}
	priced := make([]string, 0, 2)
	for _, name := range comparisonPricedVars {
		if usedVars[name] {
			priced = append(priced, name)
		}
	}
	if len(priced) > 1 {
		// 一个档位同时按两种 token 维度计价，无法独立归因到唯一售价。
		return 0, "", false
	}
	params := billingexpr.TokenParams{}
	switch {
	case len(priced) == 1:
		switch priced[0] {
		case "p":
			params.P = 1
			params.Len = 1
		case "c":
			params.C = 1
		case "cr":
			params.CR = 1
		case "cc":
			params.CC = 1
		case "cc1h":
			params.CC1h = 1
		case "cc12h":
			params.CC12h = 1
		case "img":
			params.Img = 1
		case "img_cr":
			params.ImgCR = 1
		case "img_o":
			params.ImgO = 1
		case "ai":
			params.AI = 1
		case "ao":
			params.AO = 1
		case "rt":
			params.RT = 1
		}
	}
	one := 1.0
	request := billingexpr.RequestInput{Duration: &one}
	if usedVars["u"] {
		count := 1
		request.ImageCount = &count
	}
	cost, trace, err := billingexpr.RunExprWithRequest(expression, params, request)
	if err != nil || cost <= 0 || math.IsNaN(cost) || math.IsInf(cost, 0) {
		return 0, "", false
	}
	if trace.BillingUnit == billingexpr.BillingUnitToken {
		// 1 token 的价格 × 1e6 = USD-per-1M-token，与 ratio×2 同口径。
		cost *= 1_000_000
	}
	return cost, trace.MatchedTier, true
}

// taskFirstTierRatio 复刻已授权的 getTaskFirstTierRatio：按价格表第一个档位
// 比价，且官方档位按条件值同档匹配，绝不按下标对齐。表达式超出可独立归因
// 的范围时返回 NOT_COMPARABLE，由影子比对明确跳过，而不是制造差异噪音。
//
// 第一档的结构化提取统一由 billingexpr.ParseFirstTier 完成；比较引擎不再
// 持有表达式正则，避免第三套解析路径（方案 §7.3）。
func taskFirstTierRatio(view *model.Pricing) (float64, string, bool) {
	if view == nil || strings.TrimSpace(view.BillingExpr) == "" {
		return 0, "", false
	}
	first := billingexpr.ParseFirstTier(view.BillingExpr)
	if !first.OK {
		return 0, "", false
	}
	sale := first.UnitAmount
	if sale <= 0 {
		// 分支体不是 `u(...) * N` / `duration * N` 形态（例如 `p * 0.000002`）时，
		// 用统一表达式引擎按最小计量单位求首档单价。
		engineSale, engineTier, ok := taskFirstTierSalePrice(view.BillingExpr)
		if !ok || engineSale <= 0 {
			return 0, "", false
		}
		sale = engineSale
		if strings.TrimSpace(first.Label) == "" {
			first.Label = engineTier
		}
	}
	label := first.Label

	tiers := view.ChannelOfficialTiers
	if len(tiers) == 0 {
		return 0, "", false
	}
	outputImage := make([]model.PricingOfficialTier, 0, len(tiers))
	for _, tier := range tiers {
		if tier.Dimension == "output_image" {
			outputImage = append(outputImage, tier)
		}
	}
	if len(outputImage) > 0 {
		tiers = outputImage
	} else {
		generic := make([]model.PricingOfficialTier, 0, len(tiers))
		for _, tier := range tiers {
			if tier.Dimension != "input_image" && tier.USD > 0 {
				generic = append(generic, tier)
			}
		}
		tiers = generic
	}
	if len(tiers) == 0 {
		return 0, "", false
	}

	keys := []string{label}
	keys = append(keys, billingexpr.FirstTierConditions(view.BillingExpr)...)
	matched, ok := matchComparisonOfficialTier(keys, tiers)
	if !ok && len(tiers) == 1 {
		matched, ok = tiers[0], true
	}
	if !ok {
		return 0, "", false
	}
	return sale / matched.USD, "FIRST_TIER:" + matched.Label, true
}

func matchComparisonOfficialTier(keys []string, tiers []model.PricingOfficialTier) (model.PricingOfficialTier, bool) {
	normalize := func(value string) string {
		value = strings.ToLower(value)
		var builder strings.Builder
		for _, r := range value {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				builder.WriteRune(r)
			}
		}
		return builder.String()
	}
	for _, key := range keys {
		needle := normalize(key)
		if needle == "" {
			continue
		}
		for _, tier := range tiers {
			if normalize(tier.Label) == needle {
				return tier, true
			}
		}
	}
	bestIndex := -1
	bestLength := 0
	for _, key := range keys {
		needle := normalize(key)
		if needle == "" {
			continue
		}
		for i, tier := range tiers {
			label := normalize(tier.Label)
			if label == "" || !strings.HasSuffix(needle, label) {
				continue
			}
			if len(label) > bestLength {
				bestIndex, bestLength = i, len(label)
			}
		}
	}
	if bestIndex < 0 {
		return model.PricingOfficialTier{}, false
	}
	return tiers[bestIndex], true
}

func dynamicInputUSD(view *model.Pricing, at time.Time) float64 {
	expression := strings.TrimSpace(view.BillingExpr)
	if expression == "" || strings.Contains(expression, "u(") || strings.Contains(expression, "duration") {
		return 0
	}
	// 时间函数现在读取调用方给定的时刻（RunExprWithRequestAt），因此任意 at
	// 都能精确求值，不再需要"仅当 at 接近当前时间才复用"的 fail-closed 分支。
	cost, trace, err := billingexpr.RunExprWithRequestAt(
		expression,
		billingexpr.TokenParams{P: 1_000_000, Len: 1_000_000},
		billingexpr.RequestInput{},
		at,
	)
	if err != nil || trace.BillingUnit != billingexpr.BillingUnitToken || cost <= 0 {
		return 0
	}
	return cost
}

func hasOnlyNonBillableChannelPrices(view *model.Pricing) bool {
	if view == nil {
		return false
	}
	if view.ChannelPricingStatus != "" && view.ChannelPricingStatus != "configured" {
		return true
	}
	rows := 0
	check := func(row model.PricingChannelPrice) bool {
		rows++
		return row.Status != "configured" && !(row.ModelRatio > 0) && !(row.ModelPrice > 0)
	}
	for _, row := range view.ChannelPricesByID {
		if !check(row) {
			return false
		}
	}
	for _, row := range view.ChannelPricesByIdentity {
		if !check(row) {
			return false
		}
	}
	for _, row := range view.ChannelPrices {
		if !check(row) {
			return false
		}
	}
	return rows > 0
}
