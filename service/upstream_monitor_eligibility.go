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
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// MonitoringEligibility 是「这个模型能否进入正式售卖计费监测」的唯一判定结果。
// Reason 是稳定对外的原因码，禁止由展示名称或前端状态推断。
type MonitoringEligibility struct {
	Eligible       bool   `json:"eligible"`
	Reason         string `json:"reason,omitempty"`
	ChannelID      int    `json:"channel_id"`
	Model          string `json:"model"`
	UpstreamModel  string `json:"upstream_model,omitempty"`
	MappingStatus  string `json:"mapping_status,omitempty"`
	PricingVersion string `json:"pricing_version,omitempty"`
}

// 稳定的资格原因码。前端与告警只能按这些码分类，不得解析自然语言。
const (
	MonitoringReasonEligible             = ""
	MonitoringReasonChannelNotFound      = "CHANNEL_NOT_FOUND"
	MonitoringReasonChannelDisabled      = "CHANNEL_DISABLED"
	MonitoringReasonModelEmpty           = "MODEL_EMPTY"
	MonitoringReasonModelNotSelected     = "MODEL_NOT_IN_CHANNEL"
	MonitoringReasonPricingIdentity      = "PRICING_IDENTITY_INVALID"
	MonitoringReasonPricingNotConfigured = "PRICING_NOT_CONFIGURED"
	MonitoringReasonPricingNotBillable   = "PRICING_NOT_BILLABLE"

	MonitoringMappingDeclared      = "MAPPING_DECLARED"
	MonitoringMappingAliasFallback = "MAPPING_ALIAS_FALLBACK"
)

// ValidateMonitoringEligibility 判断一个渠道模型是否具备正式售卖监测资格。
//
// 价格资格直接复用 Relay 结算使用的同一真源 ResolveEffectiveChannelPricing，
// 不在监测模块里复制第二套倍率/售价判定。渠道是否为草稿、是否停用、模型是否
// 仍在渠道已选列表，也全部以服务端持久化的渠道状态为准。
//
// 历史渠道没有 model_mapping 时 alias 本身就是上游模型名（既有语义），因此
// 映射缺失只标记 MAPPING_ALIAS_FALLBACK 而不阻断执行，避免破坏存量监测；
// 该标记会随监测结果落库，供运营复核。
func ValidateMonitoringEligibility(channel *model.Channel, modelName string, now time.Time) MonitoringEligibility {
	return validateMonitoringEligibility(channel, modelName, now, model.ResolveEffectiveChannelPricing)
}

// validateMonitoringEligibility 是注入计费真源后的纯判定体，供矩阵测试覆盖
// 所有原因码；生产调用只允许走 ValidateMonitoringEligibility。
func validateMonitoringEligibility(
	channel *model.Channel,
	modelName string,
	now time.Time,
	resolvePricing func(int, string) model.EffectiveChannelPricing,
) MonitoringEligibility {
	result := MonitoringEligibility{Model: strings.TrimSpace(modelName)}
	if channel == nil {
		result.Reason = MonitoringReasonChannelNotFound
		return result
	}
	result.ChannelID = channel.Id
	if channel.Status != common.ChannelStatusEnabled {
		result.Reason = MonitoringReasonChannelDisabled
		return result
	}
	if result.Model == "" {
		result.Reason = MonitoringReasonModelEmpty
		return result
	}

	// 手动选择的渠道模型列表是绝对边界：只校验已选模型，绝不自动扩充。
	selected := false
	for _, sold := range channel.GetModels() {
		if strings.TrimSpace(sold) == result.Model {
			selected = true
			break
		}
	}
	if !selected {
		result.Reason = MonitoringReasonModelNotSelected
		return result
	}

	effective := resolvePricing(channel.Id, result.Model)
	if effective.Reason != "" {
		result.Reason = MonitoringReasonPricingIdentity
		return result
	}
	if !effective.Exists {
		result.Reason = MonitoringReasonPricingNotConfigured
		return result
	}
	if !effective.Billable {
		result.Reason = MonitoringReasonPricingNotBillable
		return result
	}
	if effective.Pricing != nil {
		result.PricingVersion = effective.Pricing.Version
	}

	mapping := parseChannelModelMapping(channel.GetModelMapping())
	if real, ok := mapping[result.Model]; ok && real != "" {
		result.UpstreamModel = real
		result.MappingStatus = MonitoringMappingDeclared
	} else {
		// 无显式映射时沿用既有 alias==upstream 语义，但要留下可追溯标记。
		result.UpstreamModel = result.Model
		result.MappingStatus = MonitoringMappingAliasFallback
	}
	result.Eligible = true
	result.Reason = MonitoringReasonEligible
	_ = now // 新鲜度由计费真源内部的同一时间窗决定，不在此处另开一套时钟。
	return result
}

// filterEligibleMonitorModels 按原顺序保留合格模型，并逐项返回被剔除原因。
// 被剔除的模型既不发付费探针，也不生成报告，杜绝「监测不存在的模型」。
func filterEligibleMonitorModels(channel *model.Channel, models []string, now time.Time) ([]string, []MonitoringEligibility) {
	eligible := make([]string, 0, len(models))
	skipped := make([]MonitoringEligibility, 0)
	for _, name := range models {
		verdict := ValidateMonitoringEligibility(channel, name, now)
		if verdict.Eligible {
			eligible = append(eligible, name)
			continue
		}
		skipped = append(skipped, verdict)
	}
	return eligible, skipped
}

func firstMonitoringSkipReason(skipped []MonitoringEligibility) string {
	if len(skipped) == 0 {
		return "no models submitted"
	}
	return skipped[0].Model + ":" + skipped[0].Reason
}
