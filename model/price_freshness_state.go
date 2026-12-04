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

import "strings"

// PriceFreshnessState 是方案 §9.2 要求的三分新鲜度状态。
//
// 它与 §9.1 的 PriceVerificationStatus 正交：
//   - PriceVerificationStatus 回答「这份数据是否被验证过」；
//   - PriceFreshnessState 回答「这份数据现在还能不能当当前价用」。
//
// 只有 CURRENT_VERIFIED 可以作为当前有效价发布；LAST_KNOWN_GOOD 允许业务
// 按既有安全策略继续结算，但必须保留过期标记与告警；STALE 既不可发布，
// 也不得被自动升回 CURRENT_VERIFIED。
type PriceFreshnessState string

const (
	// PriceFreshnessCurrentVerified：当前有效且已验证。
	PriceFreshnessCurrentVerified PriceFreshnessState = "CURRENT_VERIFIED"
	// PriceFreshnessLastKnownGood：历史上验证正确、当前已过期但仍是最后一个
	// 可信版本，可作为计费契约兜底。
	PriceFreshnessLastKnownGood PriceFreshnessState = "LAST_KNOWN_GOOD"
	// PriceFreshnessStale：当前价格已过期或从未验证，不得作为当前价使用。
	PriceFreshnessStale PriceFreshnessState = "STALE"
)

// CanPublish 回答「该状态能否作为当前有效价发布」。
// 只有 CURRENT_VERIFIED 允许；LAST_KNOWN_GOOD 是兜底值，不是当前价。
func (s PriceFreshnessState) CanPublish() bool {
	return s == PriceFreshnessCurrentVerified
}

// CanSettle 回答「该状态能否用于真实结算兜底」。
// 方案 §9.2 允许按既有安全策略继续使用最后已知正确版本，但必须保留过期状态。
func (s PriceFreshnessState) CanSettle() bool {
	return s == PriceFreshnessCurrentVerified || s == PriceFreshnessLastKnownGood
}

// ResolvePriceFreshness 是三分状态的唯一判定入口。
//
// knownGood 表示系统里存在该模型/维度的历史已验证版本（last-known-good）。
// 没有历史版本时，任何非 VERIFIED 状态都只能是 STALE，绝不能凭空产生
// LAST_KNOWN_GOOD——那等于把未验证数据包装成历史可信价。
func ResolvePriceFreshness(status PriceVerificationStatus, knownGood bool) PriceFreshnessState {
	switch status {
	case PriceVerificationVerified:
		return PriceFreshnessCurrentVerified
	case PriceVerificationStale:
		if knownGood {
			return PriceFreshnessLastKnownGood
		}
		return PriceFreshnessStale
	default:
		// NEEDS_REVIEW / UNVERIFIED 都不具备兜底资格。
		return PriceFreshnessStale
	}
}

// ParsePriceFreshnessState 解析持久化字符串，未知值 fail-closed 到 STALE。
func ParsePriceFreshnessState(raw string) PriceFreshnessState {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case string(PriceFreshnessCurrentVerified):
		return PriceFreshnessCurrentVerified
	case string(PriceFreshnessLastKnownGood):
		return PriceFreshnessLastKnownGood
	default:
		return PriceFreshnessStale
	}
}
