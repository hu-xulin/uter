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
	"math"
	"strings"
)

// RatioScope 是分组倍率的作用层级（方案 §4.3 / 决策 D2）。
//
// 现网只有一个裸 group_ratio，被上游账户折扣和用户展示倍率复用。本契约是
// **新增的语义标注层**：给每个使用场景打上明确 scope，禁止跨层复用，
// 但不修改现有 group_ratio 的数值计算（那会改变计费，需单独授权）。
type RatioScope string

const (
	// RatioScopeUpstreamGroup 是上游账户/分组倍率，作用于上游报价或真实成本。
	RatioScopeUpstreamGroup RatioScope = "upstream_group_ratio"
	// RatioScopeUserGroup 是 Uter 面向用户的分组倍率，作用于销售价。
	RatioScopeUserGroup RatioScope = "user_group_ratio"
	// RatioScopeAccountDiscount 是上游账户实际折扣，作用于采购成本。
	RatioScopeAccountDiscount RatioScope = "account_discount_ratio"
	// RatioScopeUterSale 是 Uter 销售倍率，作用于销售价规则。
	RatioScopeUterSale RatioScope = "uter_sale_multiplier"
	// RatioScopeUnknown 是 fail-closed 分类。
	RatioScopeUnknown RatioScope = "UNKNOWN"
)

// RatioScopeInfo 描述一个倍率作用域的完整语义。
type RatioScopeInfo struct {
	Scope       RatioScope
	Layer       string // upstream / sale
	Direction   string // multiply / divide
	Repeatable  bool   // 是否允许重复应用（恒 false 防止重复乘倍率）
	Description string
}

// ratioScopeTable 是倍率语义映射表。所有倍率默认不可重复应用——重复应用
// 同一倍率是方案 14 章明令禁止的异常场景。
var ratioScopeTable = map[RatioScope]RatioScopeInfo{
	RatioScopeUpstreamGroup: {
		Scope: RatioScopeUpstreamGroup, Layer: "upstream", Direction: "multiply", Repeatable: false,
		Description: "上游账户/分组倍率，只作用于上游报价或采购成本计算，不得进入销售层",
	},
	RatioScopeUserGroup: {
		Scope: RatioScopeUserGroup, Layer: "sale", Direction: "multiply", Repeatable: false,
		Description: "Uter 面向用户的分组倍率，只作用于销售价，不得进入采购成本",
	},
	RatioScopeAccountDiscount: {
		Scope: RatioScopeAccountDiscount, Layer: "upstream", Direction: "multiply", Repeatable: false,
		Description: "上游账户实际折扣，只作用于真实采购成本",
	},
	RatioScopeUterSale: {
		Scope: RatioScopeUterSale, Layer: "sale", Direction: "multiply", Repeatable: false,
		Description: "Uter 销售倍率，只作用于销售价规则",
	},
}

// ResolveRatioScope 把倍率使用场景名解析为明确 scope。
// 已知场景：upstream_group / user_group / account_discount / utter_sale。
// 未知场景 fail-closed 返回 RatioScopeUnknown，调用方不得继续计算。
func ResolveRatioScope(useCase string) RatioScopeInfo {
	switch strings.ToLower(strings.TrimSpace(useCase)) {
	case "upstream_group", "upstream", "provider_group", "discount_group":
		return ratioScopeTable[RatioScopeUpstreamGroup]
	case "user_group", "user", "token_group":
		return ratioScopeTable[RatioScopeUserGroup]
	case "account_discount", "recharge_discount":
		return ratioScopeTable[RatioScopeAccountDiscount]
	case "utter_sale", "sale", "markup":
		return ratioScopeTable[RatioScopeUterSale]
	default:
		return RatioScopeInfo{Scope: RatioScopeUnknown, Layer: "unknown", Direction: "unknown", Repeatable: false}
	}
}

// RatioScopesCompatible 判断两个倍率作用域是否属于同一层，
// 用于检测"上游倍率误用于销售层"或反向误用。
func RatioScopesCompatible(a, b RatioScope) bool {
	ai, okA := ratioScopeTable[a]
	bi, okB := ratioScopeTable[b]
	if !okA || !okB {
		return false // 未知 scope fail-closed
	}
	return ai.Layer == bi.Layer
}

// ErrRatioScopeInvalid 表示倍率组合违反分层约束或数值非法。
var ErrRatioScopeInvalid = errors.New("invalid ratio composition")

// ComposeSaleQuotaRatio 把「用户分组倍率」与「渠道/账户折扣倍率」合成为
// 结算用的有效倍率，是计费路径唯一允许的组合入口（方案 §4.3 / 决策 D2）。
//
// 语义约束：
//   - userGroupRatio 只代表 user_group_ratio（销售层）；
//   - accountDiscountRatio 只代表 account_discount_ratio（上游层）；
//   - 两层不同，相乘是合法组合；同层倍率相乘属于「重复应用同一倍率」，
//     是方案 §14 明令禁止的异常场景，必须拒绝而不是静默相乘；
//   - 任一数值非有限正数一律拒绝，调用方不得拿 0 继续计费。
//
// 数值结果与旧的 `groupRatio * discount` 完全一致，本函数只增加作用域
// 与数值合法性校验，不改变任何既有计费金额。
func ComposeSaleQuotaRatio(userGroupRatio, accountDiscountRatio float64) (float64, error) {
	userScope := ratioScopeTable[RatioScopeUserGroup]
	discountScope := ratioScopeTable[RatioScopeAccountDiscount]
	if RatioScopesCompatible(userScope.Scope, discountScope.Scope) {
		return 1, fmt.Errorf(
			"%w: %s and %s must live in different layers",
			ErrRatioScopeInvalid, userScope.Scope, discountScope.Scope,
		)
	}
	if !isFinitePositiveRatio(userGroupRatio) {
		return 1, fmt.Errorf("%w: user group ratio %v is not a finite positive number", ErrRatioScopeInvalid, userGroupRatio)
	}
	if !isFinitePositiveRatio(accountDiscountRatio) {
		return 1, fmt.Errorf("%w: account discount ratio %v is not a finite positive number", ErrRatioScopeInvalid, accountDiscountRatio)
	}
	product := userGroupRatio * accountDiscountRatio
	if !isFinitePositiveRatio(product) {
		return 1, fmt.Errorf("%w: composed ratio %v overflowed", ErrRatioScopeInvalid, product)
	}
	return product, nil
}

// ComposeChannelPriceQuotaRatio 是渠道售价路径（per_second / per_call /
// 渠道 BillingExpr）的唯一倍率入口。这与任务表达式路径不同：渠道售价字段
// （PerSecondUSD / PerCallUSD / channel BillingExpr）本身已经是渠道实际售价，
// 折扣已内含；再乘一次 ResolveChannelUsageDiscountFor 会重复应用同一上游折
// 扣（方案 §14 明令禁止的异常场景）。
//
// 因此第二个参数固定为 1.0（"本路径无额外折扣"），仅借唯一入口做作用域合法
// 性与数值有限性校验，数值结果与旧 `groupRatio * 1` 完全一致，不改变任何
// 既有计费金额。返回的声明明确标注用户分组倍率作用域，供冻结快照与审计使用。
func ComposeChannelPriceQuotaRatio(userGroupRatio float64) (float64, RatioScopeInfo, error) {
	effective, err := ComposeSaleQuotaRatio(userGroupRatio, 1.0)
	if err != nil {
		return 1, RatioScopeInfo{Scope: RatioScopeUnknown, Layer: "unknown", Direction: "unknown"}, err
	}
	return effective, ratioScopeTable[RatioScopeUserGroup], nil
}

func isFinitePositiveRatio(value float64) bool {
	if value <= 0 {
		return false
	}
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
