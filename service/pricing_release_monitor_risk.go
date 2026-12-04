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
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// MonitoringRiskForRelease 是发布门禁消费的监测风险真源（第 17/18 章接线）。
//
// 它读取渠道最近一次监测报告的 verdict 与六态维度判定，映射为发布门禁可判定
// 的风险等级：
//   - 无监测任务/无报告：NONE（存量渠道不因"从未监测"被阻断，历史策略）；
//   - 报告 verdict=fail/error 或存在 BLOCKED/MISMATCH 计费维度：P0（阻断发布）；
//   - 存在 NEEDS_REVIEW/STALE/UNVERIFIED 维度：PENDING（按策略阻断）；
//   - 全部 PASS：NONE。
//
// 本函数只读监测真源，不重算任何计费；解析失败时按 PENDING fail-closed，
// 禁止把无法解析的监测结果当作通过。
func MonitoringRiskForRelease(channelID int, modelName string) (MonitoringRiskLevel, error) {
	if channelID <= 0 || model.DB == nil {
		return MonitoringRiskP0, nil // 无有效渠道身份：阻断，不猜通过
	}
	task, err := model.GetUpstreamMonitorTaskByChannelID(channelID)
	if err != nil {
		return MonitoringRiskP0, err
	}
	if task == nil {
		return MonitoringRiskNone, nil
	}
	// 取该任务下匹配模型的最新报告；modelName 为空时取最新任意报告。
	query := model.DB.Where("task_id = ?", task.Id)
	if strings.TrimSpace(modelName) != "" {
		query = query.Where("model = ?", strings.TrimSpace(modelName))
	}
	var report model.UpstreamMonitorReport
	if err := query.Order("created_at desc, id desc").First(&report).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return MonitoringRiskNone, nil
		}
		return MonitoringRiskP0, err
	}

	// 报告整体结论：fail/error 直接是 P0。
	switch strings.ToLower(strings.TrimSpace(report.Verdict)) {
	case UpstreamVerdictFail, UpstreamVerdictError:
		return MonitoringRiskP0, nil
	}

	// 逐维判定：BLOCKED/MISMATCH -> P0；NEEDS_REVIEW/STALE/UNVERIFIED -> PENDING。
	if strings.TrimSpace(report.DimensionVerdicts) != "" {
		var details []DimensionVerdictDetail
		if err := common.UnmarshalJsonStr(report.DimensionVerdicts, &details); err != nil {
			// 解析失败 fail-closed：无法证明监测通过即按待复核处理。
			return MonitoringRiskPending, nil
		}
		pending := false
		for _, d := range details {
			switch ParseDimensionVerdict(string(d.Verdict)) {
			case DimensionVerdictBlocked, DimensionVerdictMismatch:
				return MonitoringRiskP0, nil
			case DimensionVerdictNeedsReview, DimensionVerdictStale, DimensionVerdictUnverified:
				pending = true
			}
		}
		if pending {
			return MonitoringRiskPending, nil
		}
	}
	return MonitoringRiskNone, nil
}
