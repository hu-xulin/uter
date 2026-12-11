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
	"regexp"
	"strings"

	"github.com/uter-ai/uter/pkg/billingexpr"
)

// ---------------------------------------------------------------------------
// 卡片计费种类（Card Billing Kind）
//
// 背景：卡片原先只展示「计量单位」维度（按量/按次/按张/按秒/分时），而上游
// 计费表达式还有「计费形态」维度（单档 token、上下文多档、日期门控、视频
// 按秒、图像 token、按次绝对价、纯倍率推导）。两个维度正交，导致「图像
// token 维度」这一形态被压成「按量收费」，与文本 token 模型混同。
//
// 本文件定义统一的卡片计费种类：每个种类同时表达「按什么单位计量」与
// 「以什么形态计费」，使规格 §6.1 的七类形态在卡片上可无损区分，同时完整
// 覆盖定价页既有的全部卡片类型（按量/分时/按次/按张/按秒/视频生成单价/
// 图片生成单价/按次任务/输入任务/优特）。
//
// 本层只产出**分类元数据**，绝不参与金额计算：计费种类的任何变化都不得影响
// 渠道售价、优特进价、优特售价的数值。
//
// 判据一律来自真实字段与 AST 派生的结构事实（billingexpr.InspectExpression），
// 绝不靠正则猜测价格系数——这是 pricing 页既有的既定原则。
// ---------------------------------------------------------------------------

// CardBillingKind 是卡片计费种类的稳定标识。
type CardBillingKind string

const (
	// —— token 计量族（单位：1M Tokens）——

	// CardKindTokenSingle 单档 token 表达式：tier 内无任何条件分支。
	CardKindTokenSingle CardBillingKind = "token_single"
	// CardKindTokenContext 上下文/提示多档：按 len / p 阈值分档。
	CardKindTokenContext CardBillingKind = "token_context"
	// CardKindTokenTimeGated 时段门控多档：按日期/周/小时峰谷分档。
	CardKindTokenTimeGated CardBillingKind = "token_time_gated"
	// CardKindTokenRatio 纯倍率推导：无表达式，按倍率直接推导。
	CardKindTokenRatio CardBillingKind = "token_ratio"

	// —— 图像计量族 ——

	// CardKindImageToken 图像 token 维度：表达式含 img / img_o 维度，
	// 按 token 计量但语义是图像生成，必须与文本 token 模型区分。
	CardKindImageToken CardBillingKind = "image_token"
	// CardKindImageCall 图像按次绝对价：model_price 固定价，按张计费。
	CardKindImageCall CardBillingKind = "image_call"
	// CardKindImageSecond 图像按秒（分辨率多档）。
	CardKindImageSecond CardBillingKind = "image_second"

	// —— 视频计量族 ——

	// CardKindVideoSecond 视频按秒（分辨率多档）。
	CardKindVideoSecond CardBillingKind = "video_second"
	// CardKindVideoCall 视频按次绝对价。
	CardKindVideoCall CardBillingKind = "video_call"

	// —— 音频计量族 ——

	// CardKindAudioSecond 音频按秒（ASR / 实时类）。
	CardKindAudioSecond CardBillingKind = "audio_second"
	// CardKindAudioCall 音频按次绝对价。
	CardKindAudioCall CardBillingKind = "audio_call"

	// —— 通用计量族 ——

	// CardKindTokenCall 文本/全模态按次绝对价。
	CardKindTokenCall CardBillingKind = "token_call"
)

// CardMetering 是计量单位族，与形态维度正交，供侧栏筛选聚合使用。
type CardMetering string

const (
	// CardMeteringToken 按 token 计量。
	CardMeteringToken CardMetering = "token"
	// CardMeteringRequest 按次计量。
	CardMeteringRequest CardMetering = "request"
	// CardMeteringImage 按张计量。
	CardMeteringImage CardMetering = "image"
	// CardMeteringSecond 按秒计量。
	CardMeteringSecond CardMetering = "second"
)

// CardBillingKindInfo 描述一个计费种类的展示契约。
type CardBillingKindInfo struct {
	// Kind 稳定标识。
	Kind CardBillingKind `json:"kind"`
	// LabelKey 是前端 i18n 键（不含语言后缀），由前端本地化。
	LabelKey string `json:"label_key"`
	// Metering 是该种类所属的计量单位族，用于侧栏聚合筛选。
	Metering CardMetering `json:"metering"`
}

// cardBillingKindCatalog 是全部卡片计费种类的真源表。
//
// 每种计费种类都必须在此登记：前端筛选、徽标渲染与后端判定共用该表，
// 保证「后端判定结果」与「前端展示选项」不会漂移。
//
// LabelKey 采用「key 即英文原文」约定：key 本身就是英文展示名，翻译由
// 前端 i18n 语言包提供（en 语言的译文与 key 相同）。
// 展示名在 2026-12-11 按用户决策重新命名；同名的计费种类共享同一 LabelKey，
// 由前端按 LabelKey 合并为 9 个筛选项（「按秒收费」= image/video/audio second，
// 「按次收费」= video/audio call）。Kind 标识与 Metering 不变，判定与金额不受影响。
var cardBillingKindCatalog = []CardBillingKindInfo{
	{Kind: CardKindTokenSingle, LabelKey: "Token metering", Metering: CardMeteringToken},
	{Kind: CardKindTokenContext, LabelKey: "Tiered metering", Metering: CardMeteringToken},
	{Kind: CardKindTokenTimeGated, LabelKey: "Time-tiered", Metering: CardMeteringToken},
	{Kind: CardKindTokenRatio, LabelKey: "Group metering", Metering: CardMeteringToken},
	{Kind: CardKindImageToken, LabelKey: "Image billing", Metering: CardMeteringToken},
	{Kind: CardKindImageCall, LabelKey: "Image metering", Metering: CardMeteringImage},
	{Kind: CardKindImageSecond, LabelKey: "Second metering", Metering: CardMeteringSecond},
	{Kind: CardKindVideoSecond, LabelKey: "Second metering", Metering: CardMeteringSecond},
	{Kind: CardKindVideoCall, LabelKey: "Request metering", Metering: CardMeteringRequest},
	{Kind: CardKindAudioSecond, LabelKey: "Second metering", Metering: CardMeteringSecond},
	{Kind: CardKindAudioCall, LabelKey: "Request metering", Metering: CardMeteringRequest},
	{Kind: CardKindTokenCall, LabelKey: "Task metering", Metering: CardMeteringRequest},
}

// CardBillingKindCatalog 返回全部已登记计费种类的只读副本。
func CardBillingKindCatalog() []CardBillingKindInfo {
	out := make([]CardBillingKindInfo, len(cardBillingKindCatalog))
	copy(out, cardBillingKindCatalog)
	return out
}

// CardBillingKindInfoOf 按标识查询计费种类信息。
func CardBillingKindInfoOf(kind CardBillingKind) (CardBillingKindInfo, bool) {
	for _, info := range cardBillingKindCatalog {
		if info.Kind == kind {
			return info, true
		}
	}
	return CardBillingKindInfo{}, false
}

// ---------------------------------------------------------------------------
// 判定
// ---------------------------------------------------------------------------

// CardBillingInput 是判定计费种类所需的**最小真实输入**。
//
// 只包含卡片上真实存在的字段，不引入任何推断性字段。
type CardBillingInput struct {
	// ModelName 模型名。
	ModelName string
	// Category 是后端下发的能力类别（image/video/audio/chat/embedding/…）。
	Category string
	// QuotaType 后端计费类型：0=倍率/token，1=固定价/按次，2=按分钟，
	// 3=按秒，4=表达式。
	QuotaType int
	// ModelPrice 是固定价（按次绝对价），单位 USD/call。
	ModelPrice float64
	// PerSecondUSD 是渠道配置的按秒售价（>0 表示按秒计费）。
	PerSecondUSD float64
	// BillingExpr 是上游计费表达式原文；空表示纯倍率推导。
	BillingExpr string
	// MeteredUnits 是参与计费的 schema 计量单位集合（count/image/credit/
	// second），来自 billing_usage_schema 中 type=number 的非 token 字段。
	// 它是「按张计费」的真实判据：上游「图片生成单价」正是 count 单位。
	MeteredUnits map[string]bool
	// VariantExprs 是插件变体（billing_plugin_variants）中的计费表达式。
	//
	// 任务模型的真实计价表达式常常只存在于变体里（顶层 billing_expr 为空），
	// 例如 qwen-image-3.0 的 `tier("qwen-image-3", u("image_count") * …)`。
	// 不读变体表达式，这些模型会被误判成纯倍率推导。
	VariantExprs []string
}

// cardExprVariables 返回表达式实际引用的变量集合。
//
// 依据 AST 派生的 UsedVars，不做正则猜测；表达式无法编译时返回空集合，
// 调用方据此 fail-closed（按不可编译处理，不臆测形态）。
func cardExprVariables(expr string) map[string]bool {
	if strings.TrimSpace(expr) == "" {
		return nil
	}
	validation := billingexpr.ValidatePricingExpression(expr)
	if validation.Status != billingexpr.ExpressionExecutable {
		return nil
	}
	return validation.UsedVars
}

// cardExprHasImageDimension 报告表达式是否含图像维度变量 img / img_o。
//
// 该判据是「图像 token 维度」形态的唯一可靠标志：这类模型虽按 token 计量，
// 但维度是图像输入/输出，与文本 token 模型必须区分。
func cardExprHasImageDimension(expr string) bool {
	vars := cardExprVariables(expr)
	if len(vars) == 0 {
		return false
	}
	return vars["img"] || vars["img_o"]
}

// cardAnyExprHasImageDimension 报告任一表达式是否含图像维度变量。
func cardAnyExprHasImageDimension(exprs ...string) bool {
	for _, expr := range exprs {
		if cardExprHasImageDimension(expr) {
			return true
		}
	}
	return false
}

// cardExprHasContextBranch 报告表达式是否含上下文/提示长度分档分支。
//
// 判据不是「引用了 len/p 变量」——单档 token 表达式同样引用 p（输入 token），
// 变量存在不足以证明分档。真正的结构事实是：**存在多个档位**（TierLabels > 1）
// 且条件中含长度比较。只有这样才能区分单档表达式与上下文多档。
func cardExprHasContextBranch(expr string) bool {
	metadata := billingexpr.InspectExpression(expr)
	if len(metadata.TierLabels) < 2 {
		return false
	}
	vars := cardExprVariables(expr)
	if len(vars) == 0 {
		return false
	}
	if !vars["len"] && !vars["p"] {
		return false
	}
	// 必须是真正的条件分支（含比较运算），而非并列多个 tier。
	return strings.Contains(expr, "<=") || strings.Contains(expr, ">=") ||
		strings.Contains(expr, "<") || strings.Contains(expr, ">")
}

// cardExprHasTimeFunction 报告表达式是否引用时间函数。
//
// 时间函数集与 billingexpr 编译期支持集一致：hour/minute/weekday/month/day。
// 用于区分「时段门控多档」。
func cardExprHasTimeFunction(expr string) bool {
	vars := cardExprVariables(expr)
	if len(vars) == 0 {
		return false
	}
	for _, fn := range []string{"hour", "minute", "weekday", "month", "day"} {
		if vars[fn] {
			return true
		}
	}
	return false
}

// cardExprHasTaskBranch 报告表达式是否含任务参数分支（分辨率等）。
//
// 判据：表达式引用 param/header/u 等请求侧变量，或使用 has()/lower()，
// 形成按请求参数选档的任务档位。
func cardExprHasTaskBranch(expr string) bool {
	vars := cardExprVariables(expr)
	if len(vars) == 0 {
		return false
	}
	for _, fn := range []string{"param", "header", "u"} {
		if vars[fn] {
			return true
		}
	}
	return false
}

// cardCategoryFamily 归一化能力类别，供媒体族判定使用。
func cardCategoryFamily(category string) string {
	return strings.ToLower(strings.TrimSpace(category))
}

// cardIsImageFamily 报告能力类别是否属于图像族。
func cardIsImageFamily(category string) bool {
	switch cardCategoryFamily(category) {
	case "image", "image-generation", "image_generation":
		return true
	default:
		return false
	}
}

// cardIsVideoFamily 报告能力类别是否属于视频族。
func cardIsVideoFamily(category string) bool {
	switch cardCategoryFamily(category) {
	case "video", "video-generation", "video_generation":
		return true
	default:
		return false
	}
}

// cardIsAudioFamily 报告能力类别是否属于音频族。
func cardIsAudioFamily(category string) bool {
	switch cardCategoryFamily(category) {
	case "audio", "realtime", "speech", "asr":
		return true
	default:
		return false
	}
}

// cardAudioModelPattern 是语音/音频模型的命名特征。
//
// 部分语音识别模型挂在 chat 类别下（fun-asr、paraformer-v2、qwen3-asr-flash），
// 只看 category 无法识别它们属于音频族；这类模型按**音频秒**计费，
// 判成视频按秒会在卡片上显示错误单位。
var cardAudioModelPattern = regexp.MustCompile(`(?i)asr|audio|speech|voice|transcribe|paraformer`)

// cardIsAudioModel 报告模型是否属于音频族（按名称特征识别）。
//
// 仅在按秒计费这类「同一计量单位、不同媒体」的场景使用：此时
// category 不足以区分语音与视频，必须看模型本身是不是语音模型。
func cardIsAudioModel(category string, modelName string) bool {
	if cardIsAudioFamily(category) {
		return true
	}
	return cardAudioModelPattern.MatchString(modelName)
}

// cardHasCountUnit 报告 schema 计量单位里是否有「按件计费」的单位。
//
// count / image / credit 都是按件（按张）计量：上游「图片生成单价」的
// 单位正是 count（张）。这是「图像按张收费」的真实判据。
func cardHasCountUnit(units map[string]bool) bool {
	if len(units) == 0 {
		return false
	}
	for _, unit := range []string{"count", "image", "credit"} {
		if units[unit] {
			return true
		}
	}
	return false
}

// cardImageUsageKeyPattern 是「图片张数」用量的键名特征。
//
// 任务表达式用 u("image_count") 引用产出张数，这是按张计费最直接的信号。
// 依据是 billingexpr 从 AST 派生的 UsedUsageKeys，不做正则猜测价格系数。
var cardImageUsageKeyPattern = regexp.MustCompile(`(?i)image.*count|count.*image|image_num|image_size`)

// cardExprHasImageCountUsage 报告表达式是否引用了「图片张数」用量键。
//
// 判据来自 AST 派生的 u("...") 字面量键名，例如
// `tier("official-image", u("image_count") * 0.00048)`。
func cardExprHasImageCountUsage(expr string) bool {
	if strings.TrimSpace(expr) == "" {
		return false
	}
	keys := billingexpr.UsedUsageKeys(expr)
	if len(keys) == 0 {
		return false
	}
	for key := range keys {
		if cardImageUsageKeyPattern.MatchString(key) {
			return true
		}
	}
	return false
}

// cardAnyExprHasImageCountUsage 报告任一表达式是否引用「图片张数」用量键。
func cardAnyExprHasImageCountUsage(exprs ...string) bool {
	for _, expr := range exprs {
		if cardExprHasImageCountUsage(expr) {
			return true
		}
	}
	return false
}

// cardExprHasTokenUsage 报告表达式是否按 token 维度计价。
//
// 判据来自 AST 派生的 u("...") 用量键：键名含 token 时，表达式计量的是
// token 数（如 `tier("base", u("tokens") * 9.8 / 1000000)`），这类模型
// 属单档 token 计价，不能因为「引用了 u()」就被当成按秒的任务模型。
func cardExprHasTokenUsage(expr string) bool {
	if strings.TrimSpace(expr) == "" {
		return false
	}
	keys := billingexpr.UsedUsageKeys(expr)
	if len(keys) == 0 {
		return false
	}
	for key := range keys {
		if strings.Contains(strings.ToLower(key), "token") {
			return true
		}
	}
	return false
}

// ClassifyCardBillingKind 判定一个模型的卡片计费种类。
//
// 判定优先级（命中即返回，判据只来自真实字段与 AST 结构事实）：
//  1. 表达式含图像维度 img/img_o → 图像 token 维度
//     （必须先于固定价判定：gpt-image-2 的 quota_type=1 是上游把固定价
//     挂在同一行上，但其真实计费是图像 token 维度，不能判成按次）
//  2. 固定价（QuotaType=1 或 ModelPrice>0）→ 按次绝对价，按媒体族分 image/video/audio/token
//  3. 按秒价（PerSecondUSD>0）→ 按秒，按媒体族分 image/video/audio
//  4. schema 按件计量（count/image/credit）+ 图像族 → 图像按张收费
//  5. 表达式含时间函数 → 时段门控多档
//  6. 表达式含上下文分档（多档 + 长度比较）→ 上下文多档
//  7. 表达式含任务参数分支 → 按媒体族分 video/image 的按秒档
//  8. 其余可执行表达式 → 单档 token 表达式
//  9. 无表达式 / 表达式不可执行 → 纯倍率推导（fail-closed，不臆测形态）
//
// 返回值恒为已登记的计费种类。
func ClassifyCardBillingKind(in CardBillingInput) CardBillingKind {
	// 1. 图像维度优先于固定价：图像 token 维度必须与按次绝对价区分。
	//    插件变体里的表达式同样纳入判定：任务模型的真实计价常只存在于变体。
	if cardAnyExprHasImageDimension(append([]string{in.BillingExpr}, in.VariantExprs...)...) {
		return CardKindImageToken
	}

	// 2. 固定价 → 按次绝对价。
	if in.QuotaType == 1 || in.ModelPrice > 0 {
		switch {
		case cardIsImageFamily(in.Category):
			return CardKindImageCall
		case cardIsVideoFamily(in.Category):
			return CardKindVideoCall
		case cardIsAudioFamily(in.Category):
			return CardKindAudioCall
		default:
			return CardKindTokenCall
		}
	}

	// 3. 按秒价 → 按秒。
	if in.PerSecondUSD > 0 {
		switch {
		case cardIsImageFamily(in.Category):
			return CardKindImageSecond
		case cardIsAudioModel(in.Category, in.ModelName):
			return CardKindAudioSecond
		default:
			return CardKindVideoSecond
		}
	}

	// 4. 按张计费：schema 按件计量，或表达式按图片张数计价。
	//
	// 上游「图片生成单价」的单位就是 count（张）：qwen-image-3.0、
	// wanx2.1-t2i-plus、z-image-turbo 等模型的真实计价是
	// `u("image_count") * 单价`，即按张计费。这类模型的顶层
	// billing_expr 常为空（真实表达式在插件变体里），若不读 schema
	// 计量单位，只能退回纯倍率推导，与上游显示的「/ 张」矛盾。
	//
	// wan2.2-s2v-detect 挂在 chat 类别下且无 schema，只有表达式里的
	// u("image_count") 能证明它按张计费——判据同样来自 AST 派生的用量键。
	if cardIsImageFamily(in.Category) && cardHasCountUnit(in.MeteredUnits) {
		return CardKindImageCall
	}
	if cardAnyExprHasImageCountUsage(append([]string{in.BillingExpr}, in.VariantExprs...)...) {
		return CardKindImageCall
	}

	// 表达式为空 → 纯倍率推导。
	if strings.TrimSpace(in.BillingExpr) == "" {
		return CardKindTokenRatio
	}

	// 表达式不可执行 → fail-closed 按纯倍率推导处理，不臆测形态。
	if len(cardExprVariables(in.BillingExpr)) == 0 {
		return CardKindTokenRatio
	}

	// 4. 时段门控。
	if cardExprHasTimeFunction(in.BillingExpr) {
		return CardKindTokenTimeGated
	}

	// 5. 上下文分档。
	if cardExprHasContextBranch(in.BillingExpr) {
		return CardKindTokenContext
	}

	// 6. 任务参数分支（分辨率等）。
	if cardExprHasTaskBranch(in.BillingExpr) {
		// 任务分支按**用量键**分流：token 维度仍是单档 token 计价，
		// 只有按秒（seconds/duration）或按张（image_count）才是任务形态。
		// 旧实现一律落 video_second，会把 `u("tokens")` 这类 token 计价的
		// 模型误标成按秒。
		if cardExprHasTokenUsage(in.BillingExpr) {
			return CardKindTokenSingle
		}
		if cardIsImageFamily(in.Category) {
			return CardKindImageSecond
		}
		return CardKindVideoSecond
	}

	// 7. 有可执行表达式但无任何分支 → 单档 token。
	return CardKindTokenSingle
}

// ClassifyCardBillingKindOfPricing 判定一条定价行的卡片计费种类。
//
// 这是定价接口的接线点：model.Pricing 在填充时调用它，把 card_billing_kind
// 随定价数据一起下发，前端据此渲染卡片徽标。判定只读真实字段，不写回、
// 不修改任何金额。
func ClassifyCardBillingKindOfPricing(pricing Pricing) CardBillingKind {
	units := make(map[string]bool)
	for _, field := range pricing.BillingUsageSchema {
		if field.Type != "number" || field.Unit == "" {
			continue
		}
		units[field.Unit] = true
	}
	// 插件变体的 schema 同样承载计量单位：任务模型的顶层 schema 可能为空。
	for _, variant := range pricing.BillingPluginVariants {
		for _, field := range variant.BillingUsageSchema {
			if field.Type != "number" || field.Unit == "" {
				continue
			}
			units[field.Unit] = true
		}
	}
	variants := make([]string, 0, len(pricing.BillingPluginVariants))
	for _, variant := range pricing.BillingPluginVariants {
		if strings.TrimSpace(variant.BillingExpr) != "" {
			variants = append(variants, variant.BillingExpr)
		}
	}
	return ClassifyCardBillingKind(CardBillingInput{
		ModelName:    pricing.ModelName,
		Category:     pricing.Category,
		QuotaType:    pricing.QuotaType,
		ModelPrice:   pricing.ModelPrice,
		PerSecondUSD: pricing.ChannelInternalPerSecondUSD,
		BillingExpr:  pricing.BillingExpr,
		MeteredUnits: units,
		VariantExprs: variants,
	})
}
