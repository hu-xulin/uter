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
	"time"

	"github.com/uter-ai/uter/model"
)

// PriceUpdateOverview 是 §15.13.A 自动更新总览的服务层数据。
// 所有计数由数据库真实行统计，前端不得自行推算或复用缓存数字。
type PriceUpdateOverview struct {
	LastRunAt                int64                  `json:"last_run_at"`
	PendingRuns              int                    `json:"pending_runs"`
	RunningRuns              int                    `json:"running_runs"`
	AwaitingApproval         int                    `json:"awaiting_approval"`
	FailedRuns               int                    `json:"failed_runs"`
	BlockedRuns              int                    `json:"blocked_runs"`
	InvalidatedRuns          int                    `json:"invalidated_runs"`
	CompletedRuns            int                    `json:"completed_runs"`
	StatusCounts             map[string]int         `json:"status_counts"`
	RecentRuns               []model.PriceUpdateRun `json:"recent_runs"`
	CacheInvalidationPending int                    `json:"cache_invalidation_pending"`
	GeneratedAt              int64                  `json:"generated_at"`
}

// GetPriceUpdateOverview 统计最近运行、等待审批、失败/阻断与缓存待重试数。
func GetPriceUpdateOverview(limit int) (PriceUpdateOverview, error) {
	overview := PriceUpdateOverview{
		StatusCounts: make(map[string]int),
		GeneratedAt:  time.Now().Unix(),
	}
	if model.DB == nil || !model.DB.Migrator().HasTable(&model.PriceUpdateRun{}) {
		return overview, nil
	}
	var runs []model.PriceUpdateRun
	if err := model.DB.Order("id desc").Limit(limit).Find(&runs).Error; err != nil {
		return overview, err
	}
	for _, run := range runs {
		overview.StatusCounts[string(run.Status)]++
		if overview.LastRunAt == 0 || run.CreatedAt > overview.LastRunAt {
			overview.LastRunAt = run.CreatedAt
		}
		switch run.Status {
		case model.RunPending:
			overview.PendingRuns++
		case model.RunRunning:
			overview.RunningRuns++
		case model.RunAwaitingApproval:
			overview.AwaitingApproval++
		case model.RunFailed:
			overview.FailedRuns++
		case model.RunBlocked:
			overview.BlockedRuns++
		case model.RunInvalidated:
			overview.InvalidatedRuns++
		case model.RunCompleted:
			overview.CompletedRuns++
		}
	}
	overview.RecentRuns = runs
	if model.DB.Migrator().HasTable(&model.PricingRelease{}) {
		var pending int64
		if err := model.DB.Model(&model.PricingRelease{}).
			Where("cache_status = ?", "INVALIDATION_PENDING").Count(&pending).Error; err == nil {
			overview.CacheInvalidationPending = int(pending)
		}
	}
	return overview, nil
}

// ListPriceUpdateRuns returns one channel's run history, newest first.
func ListPriceUpdateRuns(channelID int) ([]model.PriceUpdateRun, error) {
	runs := make([]model.PriceUpdateRun, 0)
	if channelID <= 0 || model.DB == nil || !model.DB.Migrator().HasTable(&model.PriceUpdateRun{}) {
		return runs, nil
	}
	if err := model.DB.Where("channel_id = ?", channelID).Order("id desc").Limit(100).Find(&runs).Error; err != nil {
		return nil, err
	}
	return runs, nil
}
