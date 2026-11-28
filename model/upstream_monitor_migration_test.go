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
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupUpstreamMonitorMigrationTest(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Option{}, &UpstreamMonitorTask{}))

	require.NoError(t, db.Create(&UpstreamMonitorTask{
		Name: "channel-backed", ChannelId: 41, ChannelName: "Claude",
		BaseURL: "https://claude.example.com", Model: "sonnet",
		Protocol: "openai", Enabled: true,
	}).Error)
	require.NoError(t, db.Create(&UpstreamMonitorTask{
		Name: "manual", ChannelId: 0,
		BaseURL: "https://manual.example.com", Model: "custom",
		Protocol: "openai", Enabled: true,
	}).Error)
	require.NoError(t, db.Create(&UpstreamMonitorTask{
		Name: "already-manual", ChannelId: 0,
		BaseURL: "https://manual.example.com", Model: "other",
		Protocol: "openai", Enabled: false,
	}).Error)

	return db
}

func TestMigrateUpstreamMonitorTasksToManualDisablesHistoricalTasksOnce(t *testing.T) {
	db := setupUpstreamMonitorMigrationTest(t)

	require.NoError(t, MigrateUpstreamMonitorTasksToManual(db))

	var enabledCount int64
	require.NoError(t, db.Model(&UpstreamMonitorTask{}).Where("enabled = ?", true).Count(&enabledCount).Error)
	assert.Zero(t, enabledCount)

	var marker Option
	require.NoError(t, db.Where("key = ?", upstreamMonitorManualDefaultKey).First(&marker).Error)
	assert.Equal(t, "1", marker.Value)

	// An operator can explicitly opt back in. The migration must not revert
	// that decision on the next startup because its marker is already set.
	var task UpstreamMonitorTask
	require.NoError(t, db.Where("name = ?", "manual").First(&task).Error)
	require.NoError(t, db.Model(&task).Update("enabled", true).Error)

	require.NoError(t, MigrateUpstreamMonitorTasksToManual(db))
	require.NoError(t, db.Where("name = ?", "manual").First(&task).Error)
	assert.True(t, task.Enabled)
}
