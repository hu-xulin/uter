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
	Uter       string `json:"uter"`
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

// CardOriginalOfficialPrices 把②卡片原价适配为比较引擎已有的 official 价格字典。
// 这是显示层适配，不是第二套价格计算：②本身就是 billing_expr 首档系数原值，
// 这里只把同一档的各维度金额换算成引擎消费的 ratio/绝对价键。
func CardOriginalOfficialPrices(tier *model.ChannelPricingTier) map[string]float64 {
	if tier == nil {
		return nil
	}
	positive := func(value *model.Money) float64 {
		if value == nil {
			return 0
		}
		v := value.Float64()
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return 0
		}
		return v
	}
	unit := strings.ToLower(strings.TrimSpace(tier.Unit))
	perUnit := positive(tier.PerUnitUSD)
	if unit == "per_second" && perUnit > 0 {
		return map[string]float64{"official_price_per_second": perUnit}
	}
	if unit == "per_image" && perUnit > 0 {
		return map[string]float64{"official_price_per_image": perUnit}
	}
	if (unit == "per_call" || unit == "request") && perUnit > 0 {
		return map[string]float64{"model_price": perUnit}
	}
	input := positive(tier.InputPerMillionUSD)
	if input <= 0 {
		return nil
	}
	prices := map[string]float64{
		"model_ratio":        input / 2,
		"official_usd_input": input,
	}
	addDimension := func(ratioKey, absoluteKey string, value *model.Money) {
		if v := positive(value); v > 0 {
			prices[ratioKey] = v / input
			prices[absoluteKey] = v
		}
	}
	addDimension("completion_ratio", "official_usd_output", tier.OutputPerMillionUSD)
	addDimension("cache_ratio", "official_usd_cache", tier.CachePerMillionUSD)
	addDimension("create_cache_ratio", "official_usd_create_cache", tier.CreateCachePerMillionUSD)
	addDimension("create_cache_1h_ratio", "official_usd_create_cache_1h", tier.CreateCache1hPerMillionUSD)
	addDimension("create_cache_12h_ratio", "official_usd_create_cache_12h", tier.CreateCache12hPerMillionUSD)
	addDimension("image_ratio", "official_usd_image", tier.ImageInputPerMillionUSD)
	addDimension("image_output_ratio", "official_usd_image_output", tier.ImageOutputPerMillionUSD)
	addDimension("image_cache_ratio", "official_usd_image_cache", tier.ImageCachePerMillionUSD)
	addDimension("audio_ratio", "official_usd_audio_input", tier.AudioInputPerMillionUSD)
	addDimension("audio_completion_ratio", "official_usd_audio_output", tier.AudioOutputPerMillionUSD)
	return prices
}

// ComparisonStatusNotApplicable 表示该模型没有这个计费维度；它既不是
// UNVERIFIED（证据不足），也不是 VERIFIED（可发布），不得参与角标比较。
const ComparisonStatusNotApplicable = "NOT_APPLICABLE"

// ComparisonEvidence 是角标生成前必须通过的唯一证据门禁输入。
//
// 审计 P0-1：角标此前走 comparisonBadgeRatio 独立路径，绕过了
// VerificationStatus/FreshnessState，而逐维 Ratio 却检查了
// ChannelOfficialVerified。同源价格因此可能出现「逐维不可比、模型名旁却
// 显示看似已确认的折扣角标」。门禁只在这里执行一次，所有 badge 路径共用。
type ComparisonEvidence struct {
	// OfficialBasisVerified 表示本次比较所用的官方分母来自有效证据：
	// 全局已验证官方价，或全局缺失时由当前有效渠道第一手官方快照建基。
	// 它由控制器基于单一显示契约判定，比较引擎不自行猜来源。
	OfficialBasisVerified bool
	// OfficialBasisFromCatalog 标记官方分母来自全局 official catalog。
	// 此时当前渠道行只是售价载体，不能再用它的行级证据状态否决角标；
	// 行级状态只在分母由该渠道行建基时参与门禁。
	OfficialBasisFromCatalog bool
	// CardOriginalBasis 表示本次比价的分母是②卡片原价（billing_expr 首档
	// 系数原值），而不是厂商官网价。②只对新品牌渠道写入，属于上游报价事实，
	// 不经过官方证据链；门禁通过后角标 basis 会显式标注来源。
	CardOriginalBasis bool
	// OfficialTiers 是全局已验证的官方档位。渠道行可能只带售价表达式、不带
	// 官方档位；此时仍须允许同条件官方档位参与分档比较（审计 P0-2）。
	OfficialTiers []model.PricingOfficialTier
	// HideReason 在门禁拒绝时作为 badge.basis 返回，供前端诊断隐藏原因。
	HideReason string
}

// resolvedComparisonState 是角标可见性与结果状态元数据的唯一权威来源。
// 它把验证状态 / 新鲜度 / 证据门控收敛为一次判定，杜绝 badge.visible 与
// verification_status / freshness_status 各自独立生成后出现互相矛盾。
//
// 规则（fail-closed）：
//   - 缺失 / 未知状态字段按未验证处理，绝不补成 VERIFIED/CURRENT_VERIFIED；
//   - 只有 VERIFIED + CURRENT_VERIFIED 且官方基准有效、无隐藏原因时可发布；
//   - 归一化后的状态同时驱动角标门禁与结果元数据，二者不可能分叉。
func resolvedComparisonState(
	view *model.Pricing,
	evidence ComparisonEvidence,
) (verification string, freshness string, publishable bool) {
	verification = string(model.PriceVerificationUnverifiedValue)
	freshness = string(model.PriceFreshnessStale)
	// 全局 official catalog 已经是官方价的唯一成品层：它的来源优先级、
	// 新鲜度与版本稳定性在 catalog/cache 层判定。渠道行此时只提供售价，
	// 行级证据状态不能否决由 catalog 提供的分母，否则同一模型会在全局视图
	// 显示有效官方价、却因某个渠道行 STALE 而永久隐藏角标。
	// ②卡片原价比价使用当前渠道行同步下来的上游报价事实；它不是官网官方价，
	// 不复用行级官方证据状态，但必须真的有②才能发布。
	if evidence.CardOriginalBasis && view != nil && view.CardOriginalPrice != nil {
		return string(model.PriceVerificationVerified),
			string(model.PriceFreshnessCurrentVerified), true
	}
	if evidence.OfficialBasisFromCatalog && evidence.OfficialBasisVerified {
		return string(model.PriceVerificationVerified),
			string(model.PriceFreshnessCurrentVerified), true
	}
	if view == nil {
		return verification, freshness, false
	}
	if status := strings.TrimSpace(view.ChannelOfficialVerificationStatus); status != "" {
		verification = string(model.ParsePriceVerificationStatus(status))
	}
	if state := strings.TrimSpace(view.ChannelOfficialFreshnessState); state != "" {
		freshness = string(model.ParsePriceFreshnessState(state))
	}
	// HideReason 只用于 basis 诊断文本，不参与可见性判定：它不是第二个
	// 权威状态源。可见性完全由「官方基准有效 + 已验证 + 当前有效」决定，
	// 缺失状态字段按 UNVERIFIED/STALE 处理，天然 fail-closed。
	publishable = evidence.OfficialBasisVerified &&
		verification == string(model.PriceVerificationVerified) &&
		freshness == string(model.PriceFreshnessCurrentVerified)
	return verification, freshness, publishable
}

// canGenerateComparisonBadge 是角标生成的唯一门禁，判定完全委托给
// resolvedComparisonState，与结果状态元数据同源。
func canGenerateComparisonBadge(
	view *model.Pricing,
	evidence ComparisonEvidence,
) bool {
	_, _, publishable := resolvedComparisonState(view, evidence)
	return publishable
}

func comparisonBadgeHideReason(evidence ComparisonEvidence) string {
	if reason := strings.TrimSpace(evidence.HideReason); reason != "" {
		return reason
	}
	return "OFFICIAL_NOT_VERIFIED"
}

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
// official/uter 都是十进制字符串；无官方价时角标不可见（H3）。
func (PricingComparisonEngine) CompareFromDisplayContract(modelName string, official, uter map[string]string, officialVerified bool) PricingComparisonResult {
	result := PricingComparisonResult{
		Model:              modelName,
		Dimensions:         make(map[string]ComparisonDimension),
		VerificationStatus: string(model.PriceVerificationUnverifiedValue),
		FreshnessStatus:    string(model.PriceFreshnessStale),
	}
	for dim, uterVal := range uter {
		officialVal, hasOfficial := official[dim]
		cd := ComparisonDimension{Uter: uterVal}
		if !hasOfficial || strings.TrimSpace(officialVal) == "" {
			cd.Status = string(model.PriceVerificationUnverifiedValue)
			cd.Official = ""
			result.Dimensions[dim] = cd
			continue
		}
		cd.Official = officialVal
		ratio := model.FormatRatio(uterVal, officialVal)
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
	// 直接调用方（含既有测试）没有控制器证据上下文：只有出现可比较的官方
	// 数值时才视为有效基准。生产链路必须走 CompareFromPricingViewWithEvidence。
	evidence := ComparisonEvidence{
		OfficialBasisVerified: len(official) > 0 ||
			(view != nil && len(view.ChannelOfficialTiers) > 0),
		OfficialTiers: nil,
		HideReason:    "NOT_COMPARABLE",
	}
	if view != nil {
		evidence.OfficialTiers = view.ChannelOfficialTiers
	}
	return (PricingComparisonEngine{}).CompareFromPricingViewWithEvidence(
		view, official, displayRatio, dimension, at, evidence,
	)
}

// CompareFromPricingViewWithEvidence 是生产链路入口。控制器基于单一显示
// 契约给出证据判定与全局已验证档位；角标生成前统一过门禁。
func (PricingComparisonEngine) CompareFromPricingViewWithEvidence(
	view *model.Pricing,
	official map[string]float64,
	displayRatio float64,
	dimension string,
	at time.Time,
	evidence ComparisonEvidence,
) PricingComparisonResult {
	comparisonBasis := "official"
	if evidence.CardOriginalBasis {
		// ③优特原价存在时它唯一决定分母；角标公式固定为⑥优特售价 ÷ ③优特
		// 原价，不能把官网价或②渠道原价混进来形成第二套口径。
		cardPrices := CardOriginalOfficialPrices(view.CardOriginalPrice)
		if len(cardPrices) > 0 {
			official = cardPrices
			comparisonBasis = "card_original"
		} else {
			evidence.CardOriginalBasis = false
			evidence.HideReason = "CARD_ORIGINAL_PRICE_MISSING"
		}
	}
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
				"pricing_version":  view.PricingVersion,
				"expression":       billingexpr.ExprHashString(view.BillingExpr),
				"official_source":  view.ChannelOfficialSource,
				"comparison_basis": comparisonBasis,
			},
			TierSemantics: PricingTierSemantics{
				TierSelectionStrategy: TierSelectionFirstMatching,
				Timezone:              "UTC",
				EffectiveFrom:         at.UTC().Format(time.RFC3339),
			},
		},
	}

	// ③优特原价比价只允许消费首档静态基准：角标分子取 billing_expr 首档系数
	// 作为⑥优特售价，不得再按当前时刻给外部 weekday/hour 乘子二次折价。普通官方价渠道
	// 保留既有时间档语义，避免影响已授权的按当前档比较规则。
	preferStaticFirstTier := evidence.CardOriginalBasis
	officialSource := strings.TrimSpace(view.ChannelOfficialSource)
	sourceType := officialSource
	if comparisonBasis == "card_original" {
		officialSource = "card_original"
		sourceType = "card_original"
	}
	// 唯一权威状态：角标门禁、逐维比值与结果状态元数据全部来自这一次判定，
	// 三者不可能出现「角标可见但状态未验证/已过期」的分叉。
	resolvedVerification, resolvedFreshness, publishable := resolvedComparisonState(view, evidence)
	result.VerificationStatus = resolvedVerification
	result.FreshnessStatus = resolvedFreshness
	// 逐维比较必须在同一证据门禁下产出：未验证/过期/待复核的官方价不得
	// 给任何维度（含 cache/audio/image）发 VERIFIED ratio。
	dimensionsVerified := publishable
	put := func(key, officialUSD, uterUSD string) {
		if result.Dimension != "" && result.Dimension != key {
			return
		}
		cd := ComparisonDimension{
			Official:   officialUSD,
			Uter:       uterUSD,
			Status:     string(model.PriceVerificationUnverifiedValue),
			SourceType: sourceType,
		}
		if officialUSD == "" && uterUSD == "" {
			cd.Status = ComparisonStatusNotApplicable
			result.Dimensions[key] = cd
			return
		}
		if officialUSD != "" && uterUSD != "" && dimensionsVerified {
			ratio := model.FormatRatio(uterUSD, officialUSD)
			if ratio != "" {
				cd.Status = string(model.PriceVerificationVerified)
				cd.Ratio = ratio
			} else {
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
	uterInputUSD := view.ModelRatio * 2
	// 输入维度的展示价必须与卡片首档同口径：先用最小 token 向量求值，
	// 防止 Len=1_000_000 误命中长上下文档。仅在无法独立归因时才回退到
	// 原动态求值，后者仍只接受纯 token 表达式。
	if dynamic := displayFirstTierTokenInputUSD(view, at, preferStaticFirstTier); dynamic > 0 {
		uterInputUSD = dynamic
	} else if !preferStaticFirstTier {
		if dynamic := dynamicInputUSD(view, at); dynamic > 0 {
			uterInputUSD = dynamic
		}
	}
	put("input", decimalString(officialInputUSD), decimalString(uterInputUSD))
	// output 与 cache 维度在 tiered_expr 行上必须回到表达式求值：这些行的
	// completion_ratio / cache_ratio 恒为 0 或 nil，按平面倍率相乘会让整维
	// 变成空值，卡片只剩输入一列、角标也只剩一个维度。
	uterOutputUSD := uterInputUSD * view.CompletionRatio
	if dynamic := displayFirstTierTokenDimensionUSD(view, at, "output", preferStaticFirstTier); dynamic > 0 {
		uterOutputUSD = dynamic
	}
	put("output",
		decimalString(officialInputUSD*positiveOr(official["completion_ratio"], view.ChannelOfficialCompletionRatio)),
		decimalString(uterOutputUSD))
	officialCacheReadUSD := officialInputUSD * positiveOr(official["cache_ratio"], view.ChannelOfficialCacheRatio)
	uterCacheReadUSD := 0.0
	if dynamic := displayFirstTierTokenDimensionUSD(view, at, "cache_read", preferStaticFirstTier); dynamic > 0 {
		uterCacheReadUSD = dynamic
	} else if view.CacheRatio != nil {
		// 无 billing_expr 的平面倍率行（Uter-Router 的 per_1m_token 行）在
		// ③优特原价比价下 preferStaticFirstTier=true，但 cache_ratio 本身就是
		// 该行已落库的静态首档系数，不依赖表达式解析。旧代码用
		// !preferStaticFirstTier 把这条分支挡掉，导致 input/output 有 -15%，
		// 缓存读列却因优特价为空而 fail-closed 不显示折扣。
		uterCacheReadUSD = uterInputUSD * *view.CacheRatio
	}
	if officialCacheReadUSD > 0 || uterCacheReadUSD > 0 {
		put("cache_read", decimalString(officialCacheReadUSD), decimalString(uterCacheReadUSD))
	}
	// 审计 P0-4：cache_write / image / image_output / audio_input / audio_output
	// 在官方价与显示契约里都有独立倍率，必须逐维独立比较；缺维度的官方价
	// 不参与，绝不拿 input 折扣代替其他维度。
	officialCacheWriteUSD := officialInputUSD * positiveOr(official["create_cache_ratio"], view.ChannelOfficialCreateCacheRatio)
	uterCacheWriteUSD := 0.0
	if dynamic := displayFirstTierTokenDimensionUSD(view, at, "cache_write", preferStaticFirstTier); dynamic > 0 {
		uterCacheWriteUSD = dynamic
	} else if view.CreateCacheRatio != nil {
		// 同 cache_read：平面倍率行的 create_cache_ratio 是静态首档系数，
		// ③优特原价比价也必须读取，否则缓存写列折扣空白。
		uterCacheWriteUSD = uterInputUSD * *view.CreateCacheRatio
	}
	if officialCacheWriteUSD > 0 || uterCacheWriteUSD > 0 {
		put("cache_write", decimalString(officialCacheWriteUSD), decimalString(uterCacheWriteUSD))
	}
	// 1h / 12h 缓存写是独立计费维度（cc1h / cc12h），与 5m 缓存写不同价：
	// 只比较 cache_write 会让定价卡片的「缓存写 (1h)」一列永远没有角标，
	// 即使优特价与官方价都齐全。官方侧取②卡片原价的同档系数，优特侧必须
	// 回到表达式按 CC1h / CC12h 单独求值，禁止拿 5m 的比值冒充 1h。
	officialCacheWrite1hUSD := officialInputUSD * positiveOr(official["create_cache_1h_ratio"], derefFloat(view.ChannelOfficialCreateCache1hRatio))
	uterCacheWrite1hUSD := displayFirstTierTokenDimensionUSD(view, at, "cache_write_1h", preferStaticFirstTier)
	if officialCacheWrite1hUSD > 0 || uterCacheWrite1hUSD > 0 {
		put("cache_write_1h", decimalString(officialCacheWrite1hUSD), decimalString(uterCacheWrite1hUSD))
	}
	officialCacheWrite12hUSD := officialInputUSD * positiveOr(official["create_cache_12h_ratio"], derefFloat(view.ChannelOfficialCreateCache12hRatio))
	uterCacheWrite12hUSD := displayFirstTierTokenDimensionUSD(view, at, "cache_write_12h", preferStaticFirstTier)
	if officialCacheWrite12hUSD > 0 || uterCacheWrite12hUSD > 0 {
		put("cache_write_12h", decimalString(officialCacheWrite12hUSD), decimalString(uterCacheWrite12hUSD))
	}
	if view.ImageRatio != nil {
		put("image",
			decimalString(officialInputUSD*positiveOr(official["image_ratio"], derefFloat(view.ChannelOfficialImageRatio))),
			decimalString(uterInputUSD**view.ImageRatio))
	}
	if officialImageOutput := positiveOr(official["image_output_ratio"], derefFloat(view.ChannelOfficialImageOutputRatio)); officialImageOutput > 0 {
		// 图像输出价必须从同一条 billing_expr 首档独立求值。显示契约没有
		// 独立的平面售价倍率字段，过去把售价侧硬编码为空，导致卡片显示
		// ③优特原价 $120 / ⑥优特售价 $60，但比较结果里 image_output 没有
		// VERIFIED ratio，前端按唯一真源规则静默不渲染 -50%。
		uterImageOutputUSD := displayFirstTierTokenDimensionUSD(view, at, "image_output", preferStaticFirstTier)
		put("image_output", decimalString(officialInputUSD*officialImageOutput), decimalString(uterImageOutputUSD))
	}
	if officialImageCache := positiveOr(official["image_cache_ratio"], derefFloat(view.ChannelOfficialImageCacheRatio)); officialImageCache > 0 {
		// 图像缓存与图像输入/输出是独立计费维度；售价只能从同一条
		// billing_expr 首档独立求值，缺值时保持 UNVERIFIED，绝不能借用
		// 图像输入或普通缓存的倍率凑出一个折扣。
		uterImageCacheUSD := displayFirstTierTokenDimensionUSD(view, at, "image_cache", preferStaticFirstTier)
		put("image_cache", decimalString(officialInputUSD*officialImageCache), decimalString(uterImageCacheUSD))
	}
	if view.AudioRatio != nil {
		put("audio_input",
			decimalString(officialInputUSD*positiveOr(official["audio_ratio"], derefFloat(view.ChannelOfficialAudioRatio))),
			decimalString(uterInputUSD**view.AudioRatio))
	}
	if view.AudioCompletionRatio != nil {
		put("audio_output",
			decimalString(officialInputUSD*positiveOr(official["audio_completion_ratio"], derefFloat(view.ChannelOfficialAudioCompletionRatio))),
			decimalString(uterInputUSD**view.AudioCompletionRatio))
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
	// 多档折扣行和角标必须同源：卡片逐档展示 billing_expr 的各档售价，
	// 这里同步下发后端计算的同档 ratio。过去后端完全没有 tier:* 维度，
	// 前端唯一真源里没有逐档倍率，MiniMax-H3 这类按秒多档卡片的原价行
	// 只能静默不显示 -40%，形成「角标有折扣、逐档没有折扣」的分叉。
	addComparisonTierDimensions(view, put, preferStaticFirstTier)

	// ②卡片原价存在完整多档时，首档角标只在②自己的档位集合内匹配；
	// 不借用同模型的官网档位或上一渠道残留档位。单档行仍由首档静态解析兜底。
	badgeTiers := evidence.OfficialTiers
	if preferStaticFirstTier && len(view.CardOriginalTiers) > 0 {
		badgeTiers = view.CardOriginalTiers
	}
	// 唯一门禁：未通过证据校验时绝不生成角标，且给出可诊断的 basis。
	if !canGenerateComparisonBadge(view, evidence) {
		result.Badge = ComparisonBadge{
			Visible: false,
			Basis:   comparisonBadgeHideReason(evidence),
		}
		result.Basis.TierSemantics.ConditionScope = "official_evidence_gate_failed"
	} else if ratio, basis, comparable := comparisonBadgeRatio(
		view, official, displayRatio, at, badgeTiers, preferStaticFirstTier,
	); comparable {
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
	// 状态元数据已在函数入口由 resolvedComparisonState 一次性写入，
	// 与角标门禁、逐维比值同源。此处不再二次赋值，避免任何后门把
	// 未验证/过期状态覆盖为 VERIFIED/CURRENT_VERIFIED。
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

func derefFloat(value *float64) float64 {
	if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) || *value <= 0 {
		return 0
	}
	return *value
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
	globalTiers []model.PricingOfficialTier,
	preferStaticFirstTier bool,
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

	if ratio, basis, ok := taskFirstTierRatio(view, globalTiers); ok {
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

	// 多档 token 表达式的角标必须与卡片展示同一档位：用最小 token 向量
	// (P=1, Len=1) 求值，长度条件命中短档；普通官方价渠道的时间条件按 at
	// 命中当前档。⑥优特售价必须取首档静态系数，禁止再乘外部时段因子。
	// 结构化首档路径已在上方处理；这里兜底覆盖 p+c+cr 等无法由 ParseFirstTier
	// 独立归因、但输入单价仍可唯一确定的真实表达式。
	if display := displayFirstTierTokenInputUSD(view, at, preferStaticFirstTier); display > 0 && official["model_ratio"] > 0 {
		return display * displayRatio / (official["model_ratio"] * 2), "TOKEN_TIER", true
	}
	if !preferStaticFirstTier {
		if dynamic := dynamicInputUSD(view, at); dynamic > 0 && official["model_ratio"] > 0 {
			return dynamic * displayRatio / (official["model_ratio"] * 2), "TOKEN_TIER", true
		}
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
// 做法：用最小计量单位（1 token / 1 秒 / 1 张）跑一次表达式，命中第一档。
// token 表达式以 P=1 求值时，输出系数本身已经是 USD-per-1M-token（结算链路
// 会再除以 1e6），不得继续乘 1e6；按秒/按张表达式的输出本身就是真实单价。
// 最小输入同时保证不会因为输入过大误命中长上下文档。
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
	// P=1 时 token 表达式输出的就是 USD-per-1M-token，与 ratio×2 同口径；
	// 再乘 1e6 会与 dynamicInputUSD 修复前一样把角标放大 100 万倍。
	return cost, trace.MatchedTier, true
}

// taskFirstTierRatio 复刻已授权的 getTaskFirstTierRatio：按价格表第一个档位
// 比价，且官方档位按条件值同档匹配，绝不按下标对齐。表达式超出可独立归因
// 的范围时返回 NOT_COMPARABLE，由影子比对明确跳过，而不是制造差异噪音。
//
// 第一档的结构化提取统一由 billingexpr.ParseFirstTier 完成；比较引擎不再
// 持有表达式正则，避免第三套解析路径（方案 §7.3）。
func taskFirstTierRatio(
	view *model.Pricing,
	globalTiers []model.PricingOfficialTier,
) (float64, string, bool) {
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

	// 全局已验证官方档位优先；渠道行未携带档位时仍可比较（审计 P0-2）。
	// 两者都存在时只用渠道行自己的快照，避免把另一来源的档位价格混入同一
	//  badge；控制器已保证注入的全局档位与同一官方基准一致。
	tiers := view.ChannelOfficialTiers
	if len(tiers) == 0 {
		tiers = globalTiers
	}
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

var comparisonTierKeyPattern = regexp.MustCompile(`[^a-z0-9]`)

// comparisonTierDimensionKey 与前端 backend-comparison.ts 的 tier 归一化保持
// 完全一致：只保留小写字母和数字，避免 480P / 480p / qima_output_1k 这类
// 标签差异让同一档位拿到两个不同的比较维度。
func comparisonTierDimensionKey(label string) string {
	return "tier:" + comparisonTierKeyPattern.ReplaceAllString(
		strings.ToLower(strings.TrimSpace(label)), "")
}

// comparisonTierOfficialCandidates 只保留可作为「按输出档位售价」分母的官方档。
// 多模态档位里 input_image 是提示词图片价，不能给输出档背书；存在显式
// output_image 档时只使用它，避免跨维度串档。
func comparisonTierOfficialCandidates(tiers []model.PricingOfficialTier) []model.PricingOfficialTier {
	outputImage := make([]model.PricingOfficialTier, 0, len(tiers))
	for _, tier := range tiers {
		if tier.Dimension == "output_image" {
			outputImage = append(outputImage, tier)
		}
	}
	if len(outputImage) > 0 {
		return outputImage
	}
	generic := make([]model.PricingOfficialTier, 0, len(tiers))
	for _, tier := range tiers {
		if tier.Dimension == "input_image" || tier.USD <= 0 ||
			math.IsNaN(tier.USD) || math.IsInf(tier.USD, 0) {
			continue
		}
		generic = append(generic, tier)
	}
	return generic
}

// addComparisonTierDimensions 为卡片逐档折扣行下发后端权威 ratio。售价一律
// 来自 billing_expr 原文中的 tier 系数，原价来自当前渠道行的③优特原价档位
// （②卡片原价比价）或同基准官方档位；档位严格按 label 匹配，绝不按下标对齐。
func addComparisonTierDimensions(
	view *model.Pricing,
	put func(key, officialUSD, uterUSD string),
	preferStaticFirstTier bool,
) {
	if view == nil || strings.TrimSpace(view.BillingExpr) == "" {
		return
	}
	saleTiers := billingexpr.ParseAllTiers(view.BillingExpr)
	if len(saleTiers) < 2 {
		return
	}
	officialTiers := view.ChannelOfficialTiers
	if preferStaticFirstTier && len(view.CardOriginalTiers) > 0 {
		officialTiers = view.CardOriginalTiers
	}
	officialTiers = comparisonTierOfficialCandidates(officialTiers)
	if len(officialTiers) == 0 {
		return
	}
	for _, saleTier := range saleTiers {
		if !saleTier.OK || saleTier.UnitAmount <= 0 ||
			math.IsNaN(saleTier.UnitAmount) || math.IsInf(saleTier.UnitAmount, 0) {
			continue
		}
		matched, ok := matchComparisonOfficialTier([]string{saleTier.Label}, officialTiers)
		if !ok || matched.USD <= 0 || math.IsNaN(matched.USD) || math.IsInf(matched.USD, 0) {
			continue
		}
		put(
			comparisonTierDimensionKey(saleTier.Label),
			decimal.NewFromFloat(matched.USD).StringFixed(6),
			decimal.NewFromFloat(saleTier.UnitAmount).StringFixed(6),
		)
	}
}

// comparisonNonTokenInputVars 会让 token 输入的单位价格无法独立归因：
// u()/param()/header() 依赖请求上下文，duration/image_count 是任务计费变量，
// fixed() 把表达式切到按请求单位。这些表达式不得用 token 向量推导角标。
var comparisonNonTokenInputVars = []string{
	"u", "duration", "image_count", "param", "header", "fixed",
}

// comparisonTokenDimensionVars 把比较维度映射到 billing_expr 的计价变量。
// ②卡片原价比价用它读取首档静态系数，避免把当前时段乘子当成首档价格。
var comparisonTokenDimensionVars = map[string]string{
	"input":           "p",
	"output":          "c",
	"cache_read":      "cr",
	"cache_write":     "cc",
	"cache_write_1h":  "cc1h",
	"cache_write_12h": "cc12h",
	"image":           "img",
	"image_output":    "img_o",
	"image_cache":     "img_cr",
	"audio_input":     "ai",
	"audio_output":    "ao",
}

// hasExternalTimeMultiplier 判定表达式是否为「单一首档 + 外层时间乘子」。
// 这是提价/降价日程的常见写法：tier 分支体本身已经是完整首档单价，外层
// weekday/hour 只影响实际结算时段，不能改变首档角标的分母口径。
// 多档条件选择（hour(...) ? tier(A) : tier(B)）有多个 tier 调用，必须保留
// 原有按 at 选档语义，不能走静态首档路径。
func hasExternalTimeMultiplier(expression string) bool {
	first := billingexpr.ParseFirstTier(expression)
	if !first.OK || len(billingexpr.ParseAllTiers(expression)) != 1 {
		return false
	}
	stripped := strings.Replace(expression, first.Body, "", 1)
	for _, name := range []string{"hour(", "minute(", "weekday(", "month(", "day("} {
		if strings.Contains(stripped, name) {
			return true
		}
	}
	return false
}

// isTimeGatedMultiTier 判定表达式是否为「按时间条件在多个 tier 间切换」的门控结构，
// 例如 gemini-4-carbon/argon 的
//
//	month("UTC") == 11 ? tier("discount", ...) : tier("peak", ...)
//
// 这类表达式的文本首档（正则匹配到的第一个 tier）是某个历史时段（10-11 月促销）
// 的静态系数，并非当前生效档；②卡片原价比价的静态首档解析必须绕开它，改由 at
// 注入当前时刻求值选档，否则角标/折扣会拿过期促销首档与②默认档错配比价。
//
// 判定严格限定三个条件同时成立，避免误伤其它多档结构：
//  1. tier 数 >= 2（单档不是门控切换）；
//  2. 表达式含时间函数（month/hour/minute/weekday/day）；
//  3. 含三元条件运算符 ?（时间函数位于选择条件中，而非仅作单档外层乘子）。
//
// 时间函数若只是单档外层乘子（tier("base",...) * weekday(...)），tier 数=1，
// 不满足条件 1，仍由 hasExternalTimeMultiplier 走静态首档防二次折价。
// 分辨率/长度分档的多 tier 不含时间函数，也不满足条件 2，首档静态展示不变。
func isTimeGatedMultiTier(expression string) bool {
	if len(billingexpr.ParseAllTiers(expression)) < 2 || !strings.Contains(expression, "?") {
		return false
	}
	for _, name := range []string{"hour(", "minute(", "weekday(", "month(", "day("} {
		if strings.Contains(expression, name) {
			return true
		}
	}
	return false
}

func staticFirstTierTokenUSD(view *model.Pricing, key string) float64 {
	if view == nil || strings.TrimSpace(view.BillingExpr) == "" {
		return 0
	}
	prices := billingexpr.FirstTierDimensionPrices(view.BillingExpr)
	if len(prices) == 0 {
		return 0
	}
	variable := key
	if mapped, ok := comparisonTokenDimensionVars[key]; ok {
		variable = mapped
	}
	value, ok := prices[variable]
	if !ok || value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}

// displayFirstTierTokenInputUSD 是「卡片展示首档 token 输入价」的唯一解析入口。
//
// 角标此前用 P=1_000_000, Len=1_000_000 求值，虽然单位已除回 USD/1M，
// 但巨大 Len 会命中长上下文档；卡片按首档/短档显示价格，角标却拿长档比价。
// 这里改为最小 token 向量：P=1, Len=1，其余 token 变量保持 0。
// 时间档仍由 at 注入，因此 time 条件命中当前档，length 条件命中首档。
// preferStaticFirstTier 用于②卡片原价比价：只读首档静态系数，禁止外部
// weekday/hour 乘子二次折价；解析不到静态系数时返回 0，由调用方 fail-closed。
// token 表达式的系数本身就是 USD/1M，P=1 的求值结果无需再乘/除 1e6。
func displayFirstTierTokenInputUSD(view *model.Pricing, at time.Time, preferStaticFirstTier bool) float64 {
	if view == nil {
		return 0
	}
	expression := strings.TrimSpace(view.BillingExpr)
	if expression == "" {
		return 0
	}
	// 时间门控多档（month ? tier(discount) : tier(peak)）的文本首档是过期促销
	// 静态系数，不能用它当当前展示/比价档；必须走下方 at 求值选当前生效档。
	// 单档外层时段乘子与其它多档结构的静态首档语义保持不变。
	if !isTimeGatedMultiTier(expression) && (preferStaticFirstTier || hasExternalTimeMultiplier(expression)) {
		if price := staticFirstTierTokenUSD(view, "input"); price > 0 {
			return price
		}
	}
	usedVars := billingexpr.UsedVars(expression)
	if usedVars == nil || !usedVars["p"] {
		return 0
	}
	for _, name := range comparisonNonTokenInputVars {
		if usedVars[name] {
			return 0
		}
	}
	cost, trace, err := billingexpr.RunExprWithRequestAt(
		expression,
		billingexpr.TokenParams{P: 1, Len: 1},
		billingexpr.RequestInput{},
		at,
	)
	if err != nil || trace.BillingUnit != billingexpr.BillingUnitToken || cost <= 0 ||
		math.IsNaN(cost) || math.IsInf(cost, 0) {
		return 0
	}
	return cost
}

// comparisonTokenDimensionParams 把每个 token 价格维度映射成「该维度 1 个
// token、其余为 0」的求值向量。
//
// tiered_expr 的价格全部由 billing_expr 承载，平面字段 model_ratio /
// completion_ratio / cache_ratio / create_cache_ratio 在这种行上恒为 0 或
// nil。逐维比较如果仍按平面倍率相乘，output 与 cache 维度会直接算成 0 而
// 整维缺失（卡片只剩 input 一列，角标也只有一个维度）。因此逐维必须回到
// 表达式本身求值：系数即 USD/1M，P=1 的求值结果不需要再乘除 1e6。
func comparisonTokenDimensionParams(key string) (billingexpr.TokenParams, bool) {
	switch key {
	case "input":
		return billingexpr.TokenParams{P: 1, Len: 1}, true
	case "output":
		return billingexpr.TokenParams{C: 1, Len: 1}, true
	case "cache_read":
		return billingexpr.TokenParams{CR: 1, Len: 1}, true
	case "cache_write":
		return billingexpr.TokenParams{CC: 1, Len: 1}, true
	case "cache_write_1h":
		return billingexpr.TokenParams{CC1h: 1, Len: 1}, true
	case "cache_write_12h":
		return billingexpr.TokenParams{CC12h: 1, Len: 1}, true
	case "image":
		return billingexpr.TokenParams{Img: 1, Len: 1}, true
	case "image_output":
		return billingexpr.TokenParams{ImgO: 1, Len: 1}, true
	case "image_cache":
		return billingexpr.TokenParams{ImgCR: 1, Len: 1}, true
	case "audio_input":
		return billingexpr.TokenParams{AI: 1, Len: 1}, true
	case "audio_output":
		return billingexpr.TokenParams{AO: 1, Len: 1}, true
	}
	return billingexpr.TokenParams{}, false
}

// displayFirstTierTokenDimensionUSD 求某个 token 维度在首档下的 USD/1M 价格。
// 表达式不可执行、单位不是 token、或命中请求级变量时返回 0，由调用方回退到
// 平面倍率公式（非表达式模型的行为完全不变）。②卡片原价比价时只读首档
// 静态系数，禁止当前时段乘子再次进入角标和逐维结果。
func displayFirstTierTokenDimensionUSD(view *model.Pricing, at time.Time, key string, preferStaticFirstTier bool) float64 {
	if view == nil {
		return 0
	}
	expression := strings.TrimSpace(view.BillingExpr)
	if expression == "" {
		return 0
	}
	// 时间门控多档的文本首档是过期促销静态系数，必须走下方 at 求值选当前档；
	// 单档外层时段乘子与其它多档结构的静态首档语义保持不变。
	if !isTimeGatedMultiTier(expression) && (preferStaticFirstTier || hasExternalTimeMultiplier(expression)) {
		if price := staticFirstTierTokenUSD(view, key); price > 0 {
			return price
		}
	}
	params, ok := comparisonTokenDimensionParams(key)
	if !ok {
		return 0
	}
	usedVars := billingexpr.UsedVars(expression)
	if usedVars == nil {
		return 0
	}
	for _, name := range comparisonNonTokenInputVars {
		if usedVars[name] {
			return 0
		}
	}
	cost, trace, err := billingexpr.RunExprWithRequestAt(
		expression,
		params,
		billingexpr.RequestInput{},
		at,
	)
	if err != nil || trace.BillingUnit != billingexpr.BillingUnitToken || cost <= 0 ||
		math.IsNaN(cost) || math.IsInf(cost, 0) {
		return 0
	}
	return cost
}

func dynamicInputUSD(view *model.Pricing, at time.Time) float64 {
	if view == nil {
		return 0
	}
	expression := strings.TrimSpace(view.BillingExpr)
	if expression == "" {
		return 0
	}
	usedVars := billingexpr.UsedVars(expression)
	if usedVars == nil {
		return 0
	}
	for _, name := range comparisonNonTokenInputVars {
		if usedVars[name] {
			return 0
		}
	}
	// 时间函数现在读取调用方给定的时刻（RunExprWithRequestAt），因此任意 at
	// 都能精确求值，不再需要"仅当 at 接近当前时间才复用"的 fail-closed 分支。
	cost, trace, err := billingexpr.RunExprWithRequestAt(
		expression,
		billingexpr.TokenParams{P: 1_000_000, Len: 1_000_000},
		billingexpr.RequestInput{},
		at,
	)
	if err != nil || trace.BillingUnit != billingexpr.BillingUnitToken || cost <= 0 ||
		math.IsNaN(cost) || math.IsInf(cost, 0) {
		return 0
	}
	// token 表达式的系数是 USD/1M token，表达式在 P=1_000_000 时的输出是
	// 「系数 × 100 万」，结算链路随后还会除以 1e6。角标展示必须以 USD/1M
	// 为唯一口径，这里必须除回 1e6；否则 gemini-4-carbon 的 p*2.8 会被
	// 当成 $2_800_000/1M，算出 ×700000 的假溢价。
	return cost / 1_000_000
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
