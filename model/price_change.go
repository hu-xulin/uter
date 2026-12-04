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
	"sort"
	"strings"

	"github.com/shopspring/decimal"
)

// PriceChangeType 是第 15 章 §15.6.1 定义的全部变化类型。
// 任何新增类型必须同时进入 priceChangeTypeKnown，禁止静默未分类。
type PriceChangeType string

const (
	ChangeModelAdded           PriceChangeType = "MODEL_ADDED"
	ChangeModelRemoved         PriceChangeType = "MODEL_REMOVED"
	ChangeModelRenamed         PriceChangeType = "MODEL_RENAMED"
	ChangeModelIdentityChanged PriceChangeType = "MODEL_IDENTITY_CHANGED"
	ChangeDimensionAdded       PriceChangeType = "DIMENSION_ADDED"
	ChangeDimensionRemoved     PriceChangeType = "DIMENSION_REMOVED"
	ChangeUnitChanged          PriceChangeType = "UNIT_CHANGED"
	ChangePriceIncreased       PriceChangeType = "PRICE_INCREASED"
	ChangePriceDecreased       PriceChangeType = "PRICE_DECREASED"
	ChangeCurrencyChanged      PriceChangeType = "CURRENCY_CHANGED"
	ChangeBillingRuleChanged   PriceChangeType = "BILLING_RULE_CHANGED"
	ChangeTierChanged          PriceChangeType = "TIER_CHANGED"
	ChangeRegionChanged        PriceChangeType = "REGION_CHANGED"
	ChangeServiceTierChanged   PriceChangeType = "SERVICE_TIER_CHANGED"
	ChangeEffectiveDateChanged PriceChangeType = "EFFECTIVE_DATE_CHANGED"
	ChangeSourceChanged        PriceChangeType = "SOURCE_CHANGED"
	ChangeEvidenceExpired      PriceChangeType = "EVIDENCE_EXPIRED"
	ChangeExchangeRateChanged  PriceChangeType = "EXCHANGE_RATE_CHANGED"
	ChangePricingRuleChanged   PriceChangeType = "PRICING_RULE_CHANGED"
)

var priceChangeTypeKnown = map[PriceChangeType]bool{
	ChangeModelAdded: true, ChangeModelRemoved: true, ChangeModelRenamed: true,
	ChangeModelIdentityChanged: true, ChangeDimensionAdded: true, ChangeDimensionRemoved: true,
	ChangeUnitChanged: true, ChangePriceIncreased: true, ChangePriceDecreased: true,
	ChangeCurrencyChanged: true, ChangeBillingRuleChanged: true, ChangeTierChanged: true,
	ChangeRegionChanged: true, ChangeServiceTierChanged: true, ChangeEffectiveDateChanged: true,
	ChangeSourceChanged: true, ChangeEvidenceExpired: true, ChangeExchangeRateChanged: true,
	ChangePricingRuleChanged: true,
}

func (t PriceChangeType) IsKnown() bool { return priceChangeTypeKnown[t] }

// PriceDimensionPoint 是一个价格维度上的完整取值，身份由 DimensionsKey 唯一决定。
// 金额使用精确 Money；变化率用 Decimal 字符串表达，禁止浮点数直接用于发布决策。
type PriceDimensionPoint struct {
	Dimensions   ChannelPricingDimensions
	Price        Money
	Currency     string
	Unit         string
	EffectiveAt  int64
	EvidenceID   string
	EvidenceAt   int64
	SourceID     string
	RuleVersion  string
	ExchangeRate string
	TierKey      string
}

// DimensionKey 复用唯一维度身份契约，禁止第二套条件键定义。
func (p PriceDimensionPoint) DimensionKey() string {
	return ChannelPricingDimensionsKey(p.Dimensions)
}

// PriceChange 是一条逐维差异记录。金额/变化率都是十进制字符串，
// RequiresApproval 由上层 SAFE 策略决定，检测层不做策略判断。
type PriceChange struct {
	RunID            string          `json:"run_id,omitempty"`
	ModelID          string          `json:"model_id"`
	Dimension        string          `json:"dimension"`
	ConditionKey     string          `json:"condition_key"`
	OldValue         string          `json:"old_value,omitempty"`
	NewValue         string          `json:"new_value,omitempty"`
	OldCurrency      string          `json:"old_currency,omitempty"`
	NewCurrency      string          `json:"new_currency,omitempty"`
	OldUnit          string          `json:"old_unit,omitempty"`
	NewUnit          string          `json:"new_unit,omitempty"`
	ChangeType       PriceChangeType `json:"change_type"`
	ChangeRatio      string          `json:"change_ratio,omitempty"`
	OldEvidenceID    string          `json:"old_evidence_id,omitempty"`
	NewEvidenceID    string          `json:"new_evidence_id,omitempty"`
	RequiresApproval bool            `json:"requires_approval"`
}

// DetectPriceChanges 逐维度比较新旧价格集合。
// 维度身份用 ChannelPricingDimensionsKey；同一模型的 Input 未变但新增 Output
// 必须产生 DIMENSION_ADDED，绝不能因为"总价没变"吞掉差异。
func DetectPriceChanges(modelID, runID string, oldPoints, newPoints []PriceDimensionPoint) []PriceChange {
	changes := make([]PriceChange, 0)
	// 第一遍：身份键完全相同的点直接逐维比较；matchedOld/matchedNew 记录已消费的原始下标。
	matchedOld, matchedNew := make(map[int]bool), make(map[int]bool)
	for oi, before := range oldPoints {
		for ni, after := range newPoints {
			if matchedNew[ni] || before.DimensionKey() != after.DimensionKey() {
				continue
			}
			matchedOld[oi], matchedNew[ni] = true, true
			base := PriceChange{
				RunID: runID, ModelID: modelID, ConditionKey: after.DimensionKey(),
				Dimension: dimensionsLabel(after, before),
			}
			changes = append(changes, comparePoint(base, before, after)...)
			break
		}
	}

	// 第二遍：身份键变化（Region/单位/币种/条件键等变化会改变身份键）。
	// 按维度名做确定性一对一配对，让语义变化被识别为 REGION_CHANGED 等，
	// 而不是被误报成"删一个维度又加一个维度"。配对失败的才判新增/消失。
	for ni, after := range newPoints {
		if matchedNew[ni] {
			continue
		}
		for oi, before := range oldPoints {
			if matchedOld[oi] || !strings.EqualFold(before.Dimensions.PriceDimension, after.Dimensions.PriceDimension) {
				continue
			}
			matchedOld[oi], matchedNew[ni] = true, true
			base := PriceChange{
				RunID: runID, ModelID: modelID, ConditionKey: after.DimensionKey(),
				Dimension: dimensionsLabel(after, before),
			}
			changes = append(changes, comparePoint(base, before, after)...)
			break
		}
	}
	for oi, before := range oldPoints {
		if matchedOld[oi] {
			continue
		}
		changes = append(changes, PriceChange{
			RunID: runID, ModelID: modelID, ConditionKey: before.DimensionKey(),
			Dimension: before.Dimensions.PriceDimension, ChangeType: ChangeDimensionRemoved,
		}.withOld(before))
	}
	for ni, after := range newPoints {
		if matchedNew[ni] {
			continue
		}
		changes = append(changes, PriceChange{
			RunID: runID, ModelID: modelID, ConditionKey: after.DimensionKey(),
			Dimension: after.Dimensions.PriceDimension, ChangeType: ChangeDimensionAdded,
		}.withNew(after))
	}
	sort.SliceStable(changes, func(i, j int) bool {
		if changes[i].Dimension != changes[j].Dimension {
			return changes[i].Dimension < changes[j].Dimension
		}
		return changes[i].ChangeType < changes[j].ChangeType
	})
	return changes
}

func dimensionsLabel(preferNew, fallback PriceDimensionPoint) string {
	point := preferNew
	if strings.TrimSpace(point.Dimensions.PriceDimension) == "" {
		point = fallback
	}
	return point.Dimensions.PriceDimension
}

func (c PriceChange) withType(changeType PriceChangeType) PriceChange {
	c.ChangeType = changeType
	return c
}

func (c PriceChange) withOld(point PriceDimensionPoint) PriceChange {
	c.OldValue = point.Price.String()
	c.OldCurrency = point.Currency
	c.OldUnit = point.Unit
	c.OldEvidenceID = point.EvidenceID
	return c
}

func (c PriceChange) withNew(point PriceDimensionPoint) PriceChange {
	c.NewValue = point.Price.String()
	c.NewCurrency = point.Currency
	c.NewUnit = point.Unit
	c.NewEvidenceID = point.EvidenceID
	return c
}

func comparePoint(base PriceChange, before, after PriceDimensionPoint) []PriceChange {
	out := make([]PriceChange, 0)
	base = base.withOld(before).withNew(after)

	// 身份键相同但原始维度字段不同（例如 Region 大小写归一后相同），
	// 仍按字段给出可读变化类型；身份键变化由 DIMENSION_ADDED/REMOVED 表达。
	if !strings.EqualFold(before.Dimensions.ConditionKey, after.Dimensions.ConditionKey) {
		// 条件键变化降级为明确的语义变化，ConditionKey 字段保留两侧身份键。
		out = append(out, base.withType(ChangeBillingRuleChanged))
	}
	if !strings.EqualFold(before.Dimensions.Region, after.Dimensions.Region) {
		out = append(out, base.withType(ChangeRegionChanged))
	}
	if !strings.EqualFold(before.Dimensions.ServiceTier, after.Dimensions.ServiceTier) {
		out = append(out, base.withType(ChangeServiceTierChanged))
	}
	if !strings.EqualFold(before.Unit, after.Unit) || !strings.EqualFold(before.Dimensions.Unit, after.Dimensions.Unit) {
		out = append(out, base.withType(ChangeUnitChanged))
	}
	if !strings.EqualFold(before.Currency, after.Currency) {
		out = append(out, base.withType(ChangeCurrencyChanged))
	}
	if before.TierKey != after.TierKey {
		out = append(out, base.withType(ChangeTierChanged))
	}
	if before.RuleVersion != after.RuleVersion {
		out = append(out, base.withType(ChangePricingRuleChanged))
	}
	if before.ExchangeRate != after.ExchangeRate {
		out = append(out, base.withType(ChangeExchangeRateChanged))
	}
	if before.SourceID != after.SourceID {
		out = append(out, base.withType(ChangeSourceChanged))
	}
	if before.EffectiveAt != after.EffectiveAt {
		out = append(out, base.withType(ChangeEffectiveDateChanged))
	}
	if before.EvidenceID != after.EvidenceID && (after.EvidenceAt == 0 || before.EvidenceAt > after.EvidenceAt) {
		out = append(out, base.withType(ChangeEvidenceExpired))
	}

	if !before.Price.Equal(after.Price) {
		changeType := ChangePriceIncreased
		if after.Price.Decimal().LessThan(before.Price.Decimal()) {
			changeType = ChangePriceDecreased
		}
		item := base.withType(changeType)
		// 变化率用 Decimal 精确计算；旧价为 0 时不臆造比例。
		if !before.Price.IsZero() {
			ratio := after.Price.Decimal().Sub(before.Price.Decimal()).Div(before.Price.Decimal())
			item.ChangeRatio = ratio.StringFixed(8)
		}
		out = append(out, item)
	}
	return out
}

// DetectModelIdentityChanges 比较模型身份集合：新增/消失/改名/ID 变化。
// nameForID 允许调用方用稳定 ID 追踪改名；ID 相同但名字不同判 MODEL_RENAMED，
// 名字相似但 ID 不同只判新增+消失，绝不按名字强行配对。
func DetectModelIdentityChanges(
	runID string,
	oldByID map[string]string,
	newByID map[string]string,
) []PriceChange {
	changes := make([]PriceChange, 0)
	ids := make([]string, 0, len(oldByID)+len(newByID))
	seen := make(map[string]bool)
	for id := range oldByID {
		ids, seen[id] = append(ids, id), true
	}
	for id := range newByID {
		if !seen[id] {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		oldName, hadOld := oldByID[id]
		newName, hasNew := newByID[id]
		change := PriceChange{RunID: runID, ModelID: id}
		switch {
		case !hadOld:
			changes = append(changes, change.withType(ChangeModelAdded).withNew(PriceDimensionPoint{Dimensions: ChannelPricingDimensions{PriceDimension: newName}}))
		case !hasNew:
			changes = append(changes, change.withType(ChangeModelRemoved).withOld(PriceDimensionPoint{Dimensions: ChannelPricingDimensions{PriceDimension: oldName}}))
		case oldName != newName:
			changes = append(changes, change.withType(ChangeModelRenamed))
		}
	}
	return changes
}

// HasChangeType 判断差异集合中是否包含指定类型，供门禁与测试复用。
func HasChangeType(changes []PriceChange, changeType PriceChangeType) bool {
	for _, change := range changes {
		if change.ChangeType == changeType {
			return true
		}
	}
	return false
}

// decimalRatio 暴露给策略层的安全比例比较，避免重复实现十进制解析。
func DecimalRatio(numerator, denominator Money) (decimal.Decimal, bool) {
	if denominator.IsZero() {
		return decimal.Zero, false
	}
	return numerator.Decimal().Div(denominator.Decimal()), true
}
