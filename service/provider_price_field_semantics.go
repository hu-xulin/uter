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
	"strings"

	"github.com/uter-ai/uter/model"
)

// ProviderFieldSemantic 是上游字段语义分类（方案 §4.5）。
// 不能仅凭字段名判断价格含义——同一字段在不同上游可能有不同语义，
// 因此分类结果必须同时给出允许写入的价格类型与验证状态。
type ProviderFieldSemantic string

const (
	FieldSemanticAccountCost   ProviderFieldSemantic = "account_cost"   // 采购成本候选
	FieldSemanticAccountQuote  ProviderFieldSemantic = "account_quote"  // 上游渠道报价
	FieldSemanticRetailPrice   ProviderFieldSemantic = "retail_price"   // 上游零售报价
	FieldSemanticOfficialPrice ProviderFieldSemantic = "official_price" // 仅官方身份+证据时入官方候选
	FieldSemanticGroupRatio    ProviderFieldSemantic = "group_ratio"    // 按 scope 参与计算
	FieldSemanticBillingExpr   ProviderFieldSemantic = "billing_expr"   // 上游计费表达式
	FieldSemanticUnknown       ProviderFieldSemantic = "unknown"        // 不得自动进入任何已验证价格
)

// ProviderFieldSemanticInfo 描述一个字段语义允许写入的价格类型与验证状态。
type ProviderFieldSemanticInfo struct {
	Semantic       ProviderFieldSemantic
	AllowedKind    model.PriceKindClass
	NeedOfficialID bool // 是否需要官方身份门控
	Status         model.PriceVerificationStatus
	RatioScope     model.RatioScope
}

// providerFieldSemanticTable 是字段语义映射表。unknown 一律 fail-closed，
// 不得自动进入任何已验证价格字段（方案 §4.5）。
var providerFieldSemanticTable = map[ProviderFieldSemantic]ProviderFieldSemanticInfo{
	FieldSemanticAccountCost: {
		Semantic: FieldSemanticAccountCost, AllowedKind: model.PriceKindClassPurchaseCost,
		NeedOfficialID: false, Status: model.PriceVerificationUnverifiedValue,
	},
	FieldSemanticAccountQuote: {
		Semantic: FieldSemanticAccountQuote, AllowedKind: model.PriceKindClassUpstreamQuote,
		NeedOfficialID: false, Status: model.PriceVerificationUnverifiedValue,
	},
	FieldSemanticRetailPrice: {
		Semantic: FieldSemanticRetailPrice, AllowedKind: model.PriceKindClassUpstreamQuote,
		NeedOfficialID: false, Status: model.PriceVerificationUnverifiedValue,
	},
	FieldSemanticOfficialPrice: {
		Semantic: FieldSemanticOfficialPrice, AllowedKind: model.PriceKindClassOfficialPrice,
		NeedOfficialID: true, Status: model.PriceVerificationUnverifiedValue,
	},
	FieldSemanticGroupRatio: {
		Semantic: FieldSemanticGroupRatio, AllowedKind: model.PriceKindClassUnclassified,
		NeedOfficialID: false, Status: model.PriceVerificationUnverifiedValue,
		RatioScope: model.RatioScopeUpstreamGroup,
	},
	FieldSemanticBillingExpr: {
		Semantic: FieldSemanticBillingExpr, AllowedKind: model.PriceKindClassUpstreamQuote,
		NeedOfficialID: false, Status: model.PriceVerificationUnverifiedValue,
	},
	FieldSemanticUnknown: {
		Semantic: FieldSemanticUnknown, AllowedKind: model.PriceKindClassUnclassified,
		NeedOfficialID: true, Status: model.PriceVerificationUnverifiedValue,
	},
}

// ClassifyProviderField 把上游字段名解析为语义分类。
// 未知字段名 fail-closed 到 unknown，不得进入任何已验证价格字段。
func ClassifyProviderField(field string) ProviderFieldSemanticInfo {
	key := strings.ToLower(strings.TrimSpace(field))
	switch key {
	case "account_cost", "purchase_cost", "cost_usd", "cost":
		return providerFieldSemanticTable[FieldSemanticAccountCost]
	case "account_quote", "channel_price", "channel_quote", "group_price",
		"model_price", "model_ratio", "official_ratio", "completion_ratio", "cache_ratio", "create_cache_ratio":
		return providerFieldSemanticTable[FieldSemanticAccountQuote]
	case "retail_price", "list_price", "published_price":
		return providerFieldSemanticTable[FieldSemanticRetailPrice]
	case "official_price", "official_list_price":
		return providerFieldSemanticTable[FieldSemanticOfficialPrice]
	case "group_ratio", "discount_ratio":
		return providerFieldSemanticTable[FieldSemanticGroupRatio]
	case "billing_expr", "billing_expression":
		return providerFieldSemanticTable[FieldSemanticBillingExpr]
	default:
		return providerFieldSemanticTable[FieldSemanticUnknown]
	}
}

// CanWriteVerifiedPrice 回答该字段语义能否直接写入"已验证"价格。
// 所有字段默认 UNVERIFIED——只有成本验证引擎在拿到真实账单后才能提升状态，
// 字段语义本身不赋予 VERIFIED 资格（防止同源自证）。
func (i ProviderFieldSemanticInfo) CanWriteVerifiedPrice() bool {
	return i.Status.CanPublish() && i.AllowedKind != model.PriceKindClassUnclassified && i.Semantic != FieldSemanticUnknown
}

// genericPricingFieldSemantics 为通用解析器实际读取的字段生成可审计语义表。
// 字段没出现在表里就说明解析器没有使用它；未知字段会被归类为 unknown 并
// 触发 needs_review，绝不自动进入任何已验证价格。
func genericPricingFieldSemantics(entry GenericPricingEntry) map[string]string {
	fields := []string{"model_price"}
	if entry.OfficialPrice != nil {
		fields = append(fields, "official_price")
	}
	if entry.OfficialRatio != nil {
		fields = append(fields, "official_ratio")
	}
	if entry.ModelRatio != 0 {
		fields = append(fields, "model_ratio")
	}
	if entry.CompletionRatio != 0 {
		fields = append(fields, "completion_ratio")
	}
	if entry.CacheRatio != 0 {
		fields = append(fields, "cache_ratio")
	}
	if entry.CreateCacheRatio != 0 {
		fields = append(fields, "create_cache_ratio")
	}
	if strings.TrimSpace(entry.BillingExpr) != "" {
		fields = append(fields, "billing_expr")
	}
	out := make(map[string]string, len(fields))
	for _, field := range fields {
		out[field] = string(ClassifyProviderField(field).Semantic)
	}
	return out
}

// genericPricingFieldAllows 校验字段语义是否允许进入目标价格类别。
// official_price 仍保留 NeedOfficialID=true：证据层会继续用来源身份与逐维
// 证据决定能否发布，字段语义本身永远不赋予 VERIFIED 资格。
func genericPricingFieldAllows(field string, kind model.PriceKindClass) bool {
	info := ClassifyProviderField(field)
	return info.Semantic != FieldSemanticUnknown &&
		!info.NeedOfficialID && info.AllowedKind == kind
}
