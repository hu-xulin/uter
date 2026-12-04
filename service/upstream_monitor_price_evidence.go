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
	"encoding/json"
	"strings"

	"github.com/uter-ai/uter/model"
)

// loadUpstreamMonitorPriceEvidence 读取监测模型的价格契约状态。
//
// 只搬运渠道价格行上的既有事实（VerificationStatus / FreshnessState /
// PricingVersion / PricingStatus / Source）。读不到行、JSON 解析失败或字段
// 为空都返回 Observed=false，让下游判定保持 UNVERIFIED —— 监测绝不能用
// 「没读到价格」冒充「价格正常」。
func loadUpstreamMonitorPriceEvidence(channelID int, modelName string) UpstreamMonitorPriceEvidence {
	modelName = strings.TrimSpace(modelName)
	if channelID <= 0 || modelName == "" {
		return UpstreamMonitorPriceEvidence{}
	}
	row, err := model.GetChannelModelPricing(channelID, modelName)
	if err != nil || row == nil {
		return UpstreamMonitorPriceEvidence{}
	}
	evidence := UpstreamMonitorPriceEvidence{
		Observed:       true,
		ModelKey:       modelName,
		PricingVersion: strings.TrimSpace(row.PricingVersion),
		PricingStatus:  strings.TrimSpace(row.PricingStatus),
		Source:         strings.TrimSpace(row.PricingSource),
	}
	if raw := strings.TrimSpace(row.NormalizedPricing); raw != "" {
		var view model.ChannelOfficialPricing
		if err := json.Unmarshal([]byte(raw), &view); err == nil {
			evidence.VerificationStatus = strings.TrimSpace(view.VerificationStatus)
			evidence.FreshnessState = strings.TrimSpace(view.FreshnessState)
			if evidence.Source == "" {
				evidence.Source = strings.TrimSpace(view.Source)
			}
		}
	}
	return evidence
}

// monitorPriceStatus 把价格行事实映射为维度判定使用的价格状态。
//
// 顺序很重要：新鲜度（§9.2 三分状态）先于验证状态。一个 CURRENT_VERIFIED
// 的旧快照如果已经过期，FreshnessState 会先被改成 STALE/LAST_KNOWN_GOOD，
// 此时不能再按 VERIFIED 放行。未声明新鲜度的历史行按 VerificationStatus
// 判定，避免把所有历史价格一次性误判为 STALE。
func monitorPriceStatus(evidence UpstreamMonitorPriceEvidence) model.PriceVerificationStatus {
	if !evidence.Observed {
		return model.PriceVerificationUnverifiedValue
	}
	switch strings.ToUpper(strings.TrimSpace(evidence.FreshnessState)) {
	case string(model.PriceFreshnessStale), string(model.PriceFreshnessLastKnownGood):
		// LAST_KNOWN_GOOD 表示价格已过期但仍可用于结算；对监测结论而言
		// 它同样是「不是当前价」，必须报 STALE 而不是 PASS。
		return model.PriceVerificationStale
	}
	return model.ParsePriceVerificationStatus(evidence.VerificationStatus)
}
