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
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func setupReleaseMonitorRiskDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(&model.UpstreamMonitorTask{}, &model.UpstreamMonitorReport{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
	return db
}

func seedReleaseMonitorTask(t *testing.T, db *gorm.DB, channelID int) int {
	t.Helper()
	task := model.UpstreamMonitorTask{
		ChannelId: channelID,
		Name:      "release-gate-monitor",
		Model:     "claude-sonnet-5",
		Protocol:  "openai",
		Enabled:   true,
	}
	require.NoError(t, db.Create(&task).Error)
	return task.Id
}

func seedReleaseMonitorReport(t *testing.T, db *gorm.DB, taskID int, verdict, dims string) {
	t.Helper()
	report := model.UpstreamMonitorReport{
		TaskId:            taskID,
		Model:             "claude-sonnet-5",
		RunId:             common.GetUUID(),
		Verdict:           verdict,
		Dimensions:        "{}",
		Metrics:           "{}",
		Probes:            "[]",
		DimensionVerdicts: dims,
		CreatedAt:         1000,
	}
	require.NoError(t, db.Create(&report).Error)
}

func TestMonitoringRiskForRelease(t *testing.T) {
	t.Run("no_monitor_task_is_none", func(t *testing.T) {
		db := setupReleaseMonitorRiskDB(t)
		_ = db
		risk, err := MonitoringRiskForRelease(42, "claude-sonnet-5")
		require.NoError(t, err)
		require.Equal(t, MonitoringRiskNone, risk)
	})

	t.Run("no_report_is_none", func(t *testing.T) {
		db := setupReleaseMonitorRiskDB(t)
		seedReleaseMonitorTask(t, db, 42)
		risk, err := MonitoringRiskForRelease(42, "claude-sonnet-5")
		require.NoError(t, err)
		require.Equal(t, MonitoringRiskNone, risk)
	})

	t.Run("fail_verdict_is_p0", func(t *testing.T) {
		db := setupReleaseMonitorRiskDB(t)
		taskID := seedReleaseMonitorTask(t, db, 42)
		seedReleaseMonitorReport(t, db, taskID, UpstreamVerdictFail, "[]")
		risk, err := MonitoringRiskForRelease(42, "claude-sonnet-5")
		require.NoError(t, err)
		require.Equal(t, MonitoringRiskP0, risk)
	})

	t.Run("blocked_dimension_is_p0", func(t *testing.T) {
		db := setupReleaseMonitorRiskDB(t)
		taskID := seedReleaseMonitorTask(t, db, 42)
		dims := `[{"dimension":"billing","verdict":"BLOCKED"}]`
		seedReleaseMonitorReport(t, db, taskID, UpstreamVerdictPass, dims)
		risk, err := MonitoringRiskForRelease(42, "claude-sonnet-5")
		require.NoError(t, err)
		require.Equal(t, MonitoringRiskP0, risk)
	})

	t.Run("needs_review_dimension_is_pending", func(t *testing.T) {
		db := setupReleaseMonitorRiskDB(t)
		taskID := seedReleaseMonitorTask(t, db, 42)
		dims := `[{"dimension":"billing","verdict":"NEEDS_REVIEW"}]`
		seedReleaseMonitorReport(t, db, taskID, UpstreamVerdictPass, dims)
		risk, err := MonitoringRiskForRelease(42, "claude-sonnet-5")
		require.NoError(t, err)
		require.Equal(t, MonitoringRiskPending, risk)
	})

	t.Run("all_pass_is_none", func(t *testing.T) {
		db := setupReleaseMonitorRiskDB(t)
		taskID := seedReleaseMonitorTask(t, db, 42)
		dims := `[{"dimension":"billing","verdict":"PASS"}]`
		seedReleaseMonitorReport(t, db, taskID, UpstreamVerdictPass, dims)
		risk, err := MonitoringRiskForRelease(42, "claude-sonnet-5")
		require.NoError(t, err)
		require.Equal(t, MonitoringRiskNone, risk)
	})

	t.Run("malformed_dims_fail_closed_pending", func(t *testing.T) {
		db := setupReleaseMonitorRiskDB(t)
		taskID := seedReleaseMonitorTask(t, db, 42)
		seedReleaseMonitorReport(t, db, taskID, UpstreamVerdictPass, `not-json`)
		risk, err := MonitoringRiskForRelease(42, "claude-sonnet-5")
		require.NoError(t, err)
		require.Equal(t, MonitoringRiskPending, risk)
	})

	t.Run("invalid_channel_is_p0", func(t *testing.T) {
		setupReleaseMonitorRiskDB(t)
		risk, err := MonitoringRiskForRelease(0, "claude-sonnet-5")
		require.NoError(t, err)
		require.Equal(t, MonitoringRiskP0, risk)
	})
}
