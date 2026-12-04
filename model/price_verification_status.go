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

// PriceVerificationStatus 是方案 §9.1 的统一价格验证状态。
//
// 这是**新增的状态机**，与既有的 PricingStatus（official_only/configured/
// needs_review）和任务执行状态（SUCCESS/FAILED/BLOCKED）刻意分开：
//   - PricingStatus 描述"这条记录是否已配置可计费"；
//   - PriceVerificationStatus 描述"这个价格来源是否已验证可信"；
//   - 任务成功 ≠ 价格 VERIFIED。
//
// 只有 VERIFIED 能作为已验证价格发布；其余三态一律不可发布。
type PriceVerificationStatus string

const (
	PriceVerificationVerified        PriceVerificationStatus = "VERIFIED"
	PriceVerificationStale           PriceVerificationStatus = "STALE"
	PriceVerificationNeedsReview     PriceVerificationStatus = "NEEDS_REVIEW"
	PriceVerificationUnverifiedValue PriceVerificationStatus = "UNVERIFIED"
)

// CanPublish 回答"该状态能否作为已验证价格发布"。
// 只有 VERIFIED 返回 true，其余 fail-closed。
func (s PriceVerificationStatus) CanPublish() bool { return s == PriceVerificationVerified }

// ParsePriceVerificationStatus 把字符串解析为统一状态。
// 未知/空值 fail-closed 到 UNVERIFIED，绝不默认 VERIFIED。
func ParsePriceVerificationStatus(raw string) PriceVerificationStatus {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case string(PriceVerificationVerified):
		return PriceVerificationVerified
	case string(PriceVerificationStale), "EXPIRED", "OUTDATED":
		return PriceVerificationStale
	case string(PriceVerificationNeedsReview), "REVIEW":
		return PriceVerificationNeedsReview
	default:
		return PriceVerificationUnverifiedValue
	}
}
