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
	"errors"
	"fmt"

	"github.com/uter-ai/uter/common"

	"gorm.io/gorm"
)

// upstreamMonitorManualDefaultKey is the persistent marker for the one-time
// conversion of historical monitor tasks to manual mode. It is written through
// the Option model (not UpdateOption) because migrations run before the
// in-memory option map is loaded.
const upstreamMonitorManualDefaultKey = "upstream_monitor_manual_default_migrated"

// MigrateUpstreamMonitorTasksToManual disables every monitor task that existed
// before this policy change exactly once. New tasks are already created
// disabled by the API and channel-sync paths; this migration only converts the
// historical rows so upgrading an existing installation cannot resume
// unattended, billable probes.
//
// The marker and the update commit in one transaction. A concurrent second
// instance either sees the marker and skips, or loses the primary-key insert
// and rolls back its update, so an operator's later explicit enable is never
// reverted on a subsequent startup.
func MigrateUpstreamMonitorTasksToManual(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	var disabled int64
	err := db.Transaction(func(tx *gorm.DB) error {
		var marker Option
		err := tx.Where("key = ?", upstreamMonitorManualDefaultKey).First(&marker).Error
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("read upstream monitor manual migration marker: %w", err)
		}

		result := tx.Model(&UpstreamMonitorTask{}).
			Where("enabled = ?", true).
			Update("enabled", false)
		if result.Error != nil {
			return fmt.Errorf("disable existing upstream monitor tasks: %w", result.Error)
		}
		disabled = result.RowsAffected

		if err := tx.Create(&Option{Key: upstreamMonitorManualDefaultKey, Value: "1"}).Error; err != nil {
			return fmt.Errorf("write upstream monitor manual migration marker: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if disabled > 0 {
		common.SysLog(fmt.Sprintf("upstream monitor migration set %d existing task(s) to manual", disabled))
	}
	return nil
}
