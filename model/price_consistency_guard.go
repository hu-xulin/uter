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
	"strings"

	"github.com/shopspring/decimal"
)

// ConsistencyOutcome 是跨来源一致性校验的结论。
type ConsistencyOutcome string

const (
	ConsistencyMatch           ConsistencyOutcome = "MATCH"            // 完全匹配
	ConsistencyNormalizedMatch ConsistencyOutcome = "NORMALIZED_MATCH" // 币种换算后匹配（单位必须一致）
	ConsistencyDifference      ConsistencyOutcome = "DIFFERENCE"       // 价格差异，需复核
	ConsistencyNeedsReview     ConsistencyOutcome = "NEEDS_REVIEW"     // 身份/来源/时间不明
	ConsistencyRejectIdentity  ConsistencyOutcome = "REJECT_IDENTITY"  // 模型身份不匹配，拒绝合并
	ConsistencyRejectDimension ConsistencyOutcome = "REJECT_DIMENSION" // 维度不匹配，拒绝比较
	ConsistencyRejectTier      ConsistencyOutcome = "REJECT_TIER"      // 档位键或边界不匹配
	ConsistencyRejectUnit      ConsistencyOutcome = "REJECT_UNIT"      // 计费单位不匹配，禁止直接比较
	ConsistencyRejectCondition ConsistencyOutcome = "REJECT_CONDITION" // 条件键不匹配，禁止互相背书
)

// ConsistencyResult 是校验结果，携带可审计的原因。
type ConsistencyResult struct {
	Outcome ConsistencyOutcome
	Reason  string
}

// PriceConsistencyGuard 校验两条官方价证据能否合并/比较（方案 §3.4）。
// 校验顺序即失败优先级：身份 → 维度 → 来源 → 单位/币种 → 价格。
type PriceConsistencyGuard struct{}

// Compare 比较两条证据。身份校验严格按 §10.3 顺序执行：任何一项身份不一致
// 都直接拒绝比较，绝不进入金额阶段；禁止"差异小就都算对"或"取平均"。
func (PriceConsistencyGuard) Compare(a, b OfficialPriceEvidence) ConsistencyResult {
	// 1. 模型身份：必须完全一致，否则拒绝合并。
	if strings.TrimSpace(a.ModelKey) == "" || strings.TrimSpace(b.ModelKey) == "" {
		return ConsistencyResult{ConsistencyNeedsReview, "model identity is empty"}
	}
	if !strings.EqualFold(strings.TrimSpace(a.ModelKey), strings.TrimSpace(b.ModelKey)) {
		return ConsistencyResult{ConsistencyRejectIdentity, "model identity mismatch: " + a.ModelKey + " vs " + b.ModelKey}
	}
	// 2. 计费维度：不同维度不可比较（如 input 与 per_second）。
	if a.Dimension != b.Dimension || a.Dimension == DimensionUnknown {
		return ConsistencyResult{ConsistencyRejectDimension, "billing dimension mismatch or unknown: " + string(a.Dimension) + " vs " + string(b.Dimension)}
	}
	// 3. 档位键与边界：同一维度的不同档位不能互相覆盖或互相证明。
	if !strings.EqualFold(strings.TrimSpace(a.TierKey), strings.TrimSpace(b.TierKey)) ||
		!strings.EqualFold(strings.TrimSpace(a.TierMin), strings.TrimSpace(b.TierMin)) ||
		!strings.EqualFold(strings.TrimSpace(a.TierMax), strings.TrimSpace(b.TierMax)) {
		return ConsistencyResult{ConsistencyRejectTier,
			"tier identity mismatch: " + a.TierKey + "[" + a.TierMin + "," + a.TierMax + "] vs " +
				b.TierKey + "[" + b.TierMin + "," + b.TierMax + "]"}
	}
	// 4. 计费单位：不同单位禁止直接比较，必须先换算到同一单位并重新取证。
	if strings.TrimSpace(a.BillingUnit) == "" || strings.TrimSpace(b.BillingUnit) == "" {
		return ConsistencyResult{ConsistencyNeedsReview, "billing unit is missing"}
	}
	if !strings.EqualFold(strings.TrimSpace(a.BillingUnit), strings.TrimSpace(b.BillingUnit)) {
		return ConsistencyResult{ConsistencyRejectUnit,
			"billing unit mismatch: " + a.BillingUnit + " vs " + b.BillingUnit}
	}
	// 5. 地区、部署与服务等级：必须一致，否则不可比。
	if !strings.EqualFold(strings.TrimSpace(a.Region), strings.TrimSpace(b.Region)) ||
		!strings.EqualFold(strings.TrimSpace(a.Deployment), strings.TrimSpace(b.Deployment)) ||
		!strings.EqualFold(strings.TrimSpace(a.ServiceTier), strings.TrimSpace(b.ServiceTier)) {
		return ConsistencyResult{ConsistencyNeedsReview, "region, deployment or service tier mismatch"}
	}
	// 6. 条件键：缓存 TTL / 上下文 / 批处理 / 优先级 / 时间段不同不可互证。
	// 带 unknown 的条件不能降级为普通价格。
	aCondition := strings.TrimSpace(a.ConditionKey)
	bCondition := strings.TrimSpace(b.ConditionKey)
	if strings.Contains(strings.ToLower(aCondition), "unknown") || strings.Contains(strings.ToLower(bCondition), "unknown") {
		return ConsistencyResult{ConsistencyNeedsReview, "price condition is unknown"}
	}
	if !strings.EqualFold(aCondition, bCondition) {
		return ConsistencyResult{ConsistencyRejectCondition,
			"price condition mismatch: " + aCondition + " vs " + bCondition}
	}
	// 7. 来源身份：至少一个来源不明 → NEEDS_REVIEW。
	if strings.TrimSpace(a.SourceType) == "" || strings.TrimSpace(b.SourceType) == "" {
		return ConsistencyResult{ConsistencyNeedsReview, "source identity is missing"}
	}
	// 8. 生效时间：两个证据的生效区间必须有交集，否则它们描述的是不同
	// 时期的价格，不能互相印证（方案 §3.4 生效时间一致性）。
	if !evidenceEffectiveRangesOverlap(a, b) {
		return ConsistencyResult{ConsistencyNeedsReview, "effective time ranges do not overlap"}
	}
	// 9. 身份全部一致后才比较金额。两者都必须可解析为十进制数。
	av, aerr := decimal.NewFromString(strings.TrimSpace(a.NormalizedUSD))
	bv, berr := decimal.NewFromString(strings.TrimSpace(b.NormalizedUSD))
	if aerr != nil || berr != nil {
		return ConsistencyResult{ConsistencyNeedsReview, "normalized price is not a valid decimal"}
	}
	// 币种不同但单位与标准化值相同 → 换算后匹配；单位已在第 4 步锁定。
	if !strings.EqualFold(strings.TrimSpace(a.RawCurrency), strings.TrimSpace(b.RawCurrency)) {
		if av.Equal(bv) {
			return ConsistencyResult{ConsistencyNormalizedMatch, "normalized value matches after currency conversion"}
		}
		return ConsistencyResult{ConsistencyDifference, "raw currency differ and normalized values differ"}
	}
	// 同条件、同单位、同生效区间的异金额必须复核，禁止自动选取一个发布。
	if av.Equal(bv) {
		return ConsistencyResult{ConsistencyMatch, ""}
	}
	diff := av.Sub(bv).Abs()
	ratio := diff.Div(decimal.Max(av.Abs(), decimal.NewFromInt(1)))
	return ConsistencyResult{ConsistencyDifference, "normalized price differs by ratio " + ratio.StringFixed(4) + " (" + av.String() + " vs " + bv.String() + ")"}
}

// IsBlocking 回答该结论是否阻止价格合并为已验证官方价。
// 只有 MATCH 和 NORMALIZED_MATCH 允许合并；差异、复核、拒绝都阻止。
func IsBlocking(r ConsistencyResult) bool {
	return r.Outcome != ConsistencyMatch && r.Outcome != ConsistencyNormalizedMatch
}

// evidenceEffectiveRangesOverlap 判断两条证据的生效区间是否有交集。
//
// 区间语义：EffectiveUntil=0 表示无限期；EffectiveFrom=0 表示未声明起点，
// 视为从最早开始。历史证据可能完全没有时间信息——双方都未声明时按「不可
// 判定但不冲突」放行，保留既有比较行为；只有一方声明时间时无法确认同期，
// 降为 NEEDS_REVIEW，而不是默认两者同期。
func evidenceEffectiveRangesOverlap(a, b OfficialPriceEvidence) bool {
	aEmpty := a.EffectiveFrom == 0 && a.EffectiveUntil == 0
	bEmpty := b.EffectiveFrom == 0 && b.EffectiveUntil == 0
	if aEmpty && bEmpty {
		return true
	}
	if aEmpty || bEmpty {
		return false
	}
	aStart, aEnd := a.EffectiveFrom, a.EffectiveUntil
	bStart, bEnd := b.EffectiveFrom, b.EffectiveUntil
	if aStart == 0 {
		aStart = bStart
	}
	if bStart == 0 {
		bStart = aStart
	}
	// 交集条件：aStart <= bEnd(或 b 无限) 且 bStart <= aEnd(或 a 无限)。
	if aEnd != 0 && bStart > aEnd {
		return false
	}
	if bEnd != 0 && aStart > bEnd {
		return false
	}
	return true
}

// FormatRatio 把两个标准化价格格式化为比例字符串，供角标/详情展示使用。
// 分母为 0 时返回空串（不得产生 Inf/NaN）。
func FormatRatio(numerator, denominator string) string {
	n, nerr := decimal.NewFromString(strings.TrimSpace(numerator))
	d, derr := decimal.NewFromString(strings.TrimSpace(denominator))
	if nerr != nil || derr != nil || d.IsZero() {
		return ""
	}
	// §8.1 Decimal 纪律：全程用 decimal 除法并按 4 位四舍五入输出十进制
	// 字符串，绝不经过 float64（旧实现 InexactFloat64 + FormatFloat 会引入
	// 二进制浮点近似，例如 0.1/0.3 这类比例在大数下失真）。
	return n.Div(d).Round(4).StringFixed(4)
}
