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

// SalePriceBaseKind 是销售价规则必须显式声明的基准价格类型（方案 §6.2）。
type SalePriceBaseKind string

const (
	// SalePriceBaseOfficial is ①官网官方价 (authoritative vendor reference).
	SalePriceBaseOfficial SalePriceBaseKind = "OFFICIAL_PRICE"
	// SalePriceBaseUterOfficial is ②优特官方价: the raw first-tier coefficient
	// of billing_expr. It is an official-price nature, not a channel quote.
	SalePriceBaseUterOfficial  SalePriceBaseKind = "UTER_OFFICIAL_PRICE"
	SalePriceBaseUpstreamQuote SalePriceBaseKind = "UPSTREAM_QUOTE"
	// SalePriceBaseChannelOriginal 是③渠道原价：②卡片原价按充值成本率与
	// 汇率换算后的上游价格，不含 group_ratio，也不是采购成本。
	SalePriceBaseChannelOriginal SalePriceBaseKind = "CHANNEL_ORIGINAL_PRICE"
	SalePriceBasePurchaseCost    SalePriceBaseKind = "PURCHASE_COST"
	SalePriceBaseManual          SalePriceBaseKind = "MANUAL_BASE_PRICE"
	SalePriceBaseUnspecified     SalePriceBaseKind = "UNSPECIFIED"
)

// SalePriceRuleDeclaration 是一条销售价规则的基准声明。
type SalePriceRuleDeclaration struct {
	BaseKind    SalePriceBaseKind
	ChannelID   int
	ModelScope  string
	GroupScope  string
	Dimension   string
	RuleVersion string
	AutoLocked  bool
}

// BaseDeclarationResult 是基准声明校验结果。
type BaseDeclarationResult struct {
	Valid  bool
	Reason string
}

// ResolveSalePriceBaseKind 把配置里的基准字符串解析为明确类型。
// 未知/空值 → UNSPECIFIED（fail-closed，不得默认用官方价）。
func ResolveSalePriceBaseKind(raw string) SalePriceBaseKind {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case string(SalePriceBaseOfficial):
		return SalePriceBaseOfficial
	case string(SalePriceBaseUterOfficial):
		return SalePriceBaseUterOfficial
	case string(SalePriceBaseUpstreamQuote):
		return SalePriceBaseUpstreamQuote
	case string(SalePriceBaseChannelOriginal):
		return SalePriceBaseChannelOriginal
	case string(SalePriceBasePurchaseCost):
		return SalePriceBasePurchaseCost
	case string(SalePriceBaseManual):
		return SalePriceBaseManual
	default:
		return SalePriceBaseUnspecified
	}
}

// ValidateBaseDeclaration 校验规则基准声明与基准价格是否匹配。
//
// 核心 fail-closed：规则指定了基准，但提供的基准价格缺失或不可用时，
// 不得自动切换到其他价格类型（方案 §6.2）。
func ValidateBaseDeclaration(decl SalePriceRuleDeclaration, basePriceAvailable bool, basePriceStatus model.PriceVerificationStatus) BaseDeclarationResult {
	if decl.BaseKind == SalePriceBaseUnspecified {
		return BaseDeclarationResult{false, "base_price_kind is unspecified; fail-closed"}
	}
	// 采购成本必须已验证才能作为基准（不能拿推导价冒充真实成本）。
	if decl.BaseKind == SalePriceBasePurchaseCost && !basePriceStatus.CanPublish() {
		return BaseDeclarationResult{false, "purchase cost base is not verified"}
	}
	if !basePriceAvailable {
		return BaseDeclarationResult{false, "declared base price is missing: " + string(decl.BaseKind)}
	}
	return BaseDeclarationResult{true, ""}
}

// LegacyBasisToBaseKind 把现有 basis（official/channel/current）映射到四类基准。
// 这是兼容映射：历史规则没有显式 base_price_kind，用 basis 推断，
// 但推断结果仍需在校验时检查基准价格可用性。
func LegacyBasisToBaseKind(basis string) SalePriceBaseKind {
	switch strings.ToLower(strings.TrimSpace(basis)) {
	case "official":
		return SalePriceBaseOfficial
	case "uter_official":
		return SalePriceBaseUterOfficial
	case "channel":
		return SalePriceBaseUpstreamQuote
	case "channel_original":
		return SalePriceBaseChannelOriginal
	case "current", "manual":
		return SalePriceBaseManual
	default:
		return SalePriceBaseUnspecified
	}
}
