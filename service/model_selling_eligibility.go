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
	"github.com/uter-ai/uter/model"
)

// ModelSellingDecision 是模型是否允许售卖的唯一判定结果（第 18 章 §18.8）。
// Reason 是稳定原因码，前端与告警只能按码分类，不得解析自然语言。
type ModelSellingDecision struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`

	ModelID   string `json:"model_id,omitempty"`
	ChannelID int    `json:"channel_id,omitempty"`
	// PriceVersionID 是判定时刻生效的价格版本，供结算与账单绑定。
	PriceVersionID string `json:"price_version_id,omitempty"`
}

// 稳定售卖原因码。
const (
	SellingReasonEligible                 = "ELIGIBLE"
	SellingReasonModelDisabled            = "MODEL_DISABLED"
	SellingReasonModelNotSelected         = "MODEL_NOT_SELECTED"
	SellingReasonChannelDisabled          = "CHANNEL_DISABLED"
	SellingReasonUpstreamAccountInvalid   = "UPSTREAM_ACCOUNT_INVALID"
	SellingReasonPriceVersionNotPublished = "PRICE_VERSION_NOT_PUBLISHED"
	SellingReasonPriceNotBillable         = "PRICE_NOT_BILLABLE"
	SellingReasonEvidenceInvalid          = "PRICE_EVIDENCE_INVALID"
	SellingReasonPricingRiskBlocked       = "PRICING_RISK_BLOCKED"
)

// SellingEligibilityInput 是售卖资格判定所需的真源结果。
// 所有字段必须由现有真源（渠道状态、ResolveEffectiveChannelPricing、
// 监测结果、证据状态）填充，禁止在判定函数内重算价格或读数据库。
type SellingEligibilityInput struct {
	ModelID        string
	ChannelID      int
	PriceVersionID string

	ModelEnabled          bool
	ModelSelected         bool
	ChannelEnabled        bool
	UpstreamAccountValid  bool
	PriceVersionPublished bool
	PriceBillable         bool
	// EvidenceStatus 来自 officialEvidenceStatus 真源；空视为未验证。
	EvidenceStatus model.PriceVerificationStatus
	// HasBlockingPricingRisk 来自第 17 章监测门禁的 P0/PENDING 未解决风险。
	HasBlockingPricingRisk bool
}

// EvaluateModelSelling 是统一售卖资格判定真源（§18.8.1）。
// 判定顺序稳定：模型状态 -> 渠道状态 -> 账号 -> 价格版本 -> 证据 -> 监测风险。
// 任一项不满足即阻断，且返回明确原因码，便于模型列表、路由与结算共用。
func EvaluateModelSelling(input SellingEligibilityInput) ModelSellingDecision {
	decision := ModelSellingDecision{
		ModelID:        input.ModelID,
		ChannelID:      input.ChannelID,
		PriceVersionID: input.PriceVersionID,
	}
	deny := func(reason string) ModelSellingDecision {
		decision.Reason = reason
		return decision
	}
	if !input.ModelEnabled {
		return deny(SellingReasonModelDisabled)
	}
	if !input.ModelSelected {
		return deny(SellingReasonModelNotSelected)
	}
	if !input.ChannelEnabled {
		return deny(SellingReasonChannelDisabled)
	}
	if !input.UpstreamAccountValid {
		return deny(SellingReasonUpstreamAccountInvalid)
	}
	if !input.PriceVersionPublished {
		return deny(SellingReasonPriceVersionNotPublished)
	}
	if !input.PriceBillable {
		return deny(SellingReasonPriceNotBillable)
	}
	if input.EvidenceStatus != model.PriceVerificationVerified {
		return deny(SellingReasonEvidenceInvalid)
	}
	if input.HasBlockingPricingRisk {
		return deny(SellingReasonPricingRiskBlocked)
	}
	decision.Allowed = true
	decision.Reason = SellingReasonEligible
	return decision
}

// SellingInputFromMonitoring 把监测资格真源结果转成售卖判定输入（复用，不重算）。
// 这是让既有监测入口与统一售卖判定共用同一逻辑的适配层：
// 渠道状态、模型已选、价格 billable、价格版本均来自 ValidateMonitoringEligibility
// 已计算的结果，避免第二套判定产生分歧。
func SellingInputFromMonitoring(
	elig MonitoringEligibility,
	modelEnabled bool,
	upstreamAccountValid bool,
	priceVersionPublished bool,
	evidenceStatus model.PriceVerificationStatus,
	hasBlockingPricingRisk bool,
) SellingEligibilityInput {
	return SellingEligibilityInput{
		ModelID:        elig.Model,
		ChannelID:      elig.ChannelID,
		PriceVersionID: elig.PricingVersion,
		// 各维度必须独立映射，禁止把综合 elig.Eligible 混入某一维度：
		// 否则渠道禁用会被误报成模型禁用，掩盖真实原因码（测试实证）。
		ModelEnabled:           modelEnabled,
		ModelSelected:          elig.Reason != MonitoringReasonModelNotSelected,
		ChannelEnabled:         elig.Reason != MonitoringReasonChannelDisabled,
		UpstreamAccountValid:   upstreamAccountValid && elig.Reason != MonitoringReasonPricingIdentity,
		PriceVersionPublished:  priceVersionPublished,
		PriceBillable:          elig.Reason != MonitoringReasonPricingNotBillable && elig.Reason != MonitoringReasonPricingNotConfigured,
		EvidenceStatus:         evidenceStatus,
		HasBlockingPricingRisk: hasBlockingPricingRisk,
	}
}
