// Package model — startup migration that applies the product-automatic-update
// defaults to channels created before those defaults existed.
//
// Three requirements (operator-approved, 2026-12-01):
//   - Uter.api (64) and Uter Route (65) channels mirror the upstream model list
//     by default; every other channel (including Alibaba Bailian / 17) keeps the
//     operator's manual selection as the boundary.
//   - Official-price and channel-price sync cadences default to 10 minutes for
//     every channel.
//   - Every channel's accessible user group defaults to "default".
//
// The operator explicitly authorized applying all three to pre-existing
// channels, including overwriting a previously explicit manual model-list mode
// and an existing non-default group. Original group values are logged before
// replacement so the change is auditable and reversible by an operator.
package model

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"gorm.io/gorm"
)

const channelPricingScheduleOptionKey = "ChannelPricingSchedule"

const (
	// All three cadences are 10 minutes: channel create/edit automatic updates
	// only refresh catalogues and price tables (no metered upstream key calls).
	// 管理-监测's 30-day default is a separate feature and stays untouched.
	autoupdateDefaultModelIntervalMinutes    = 10
	autoupdateDefaultOfficialIntervalMinutes = 10
	autoupdateDefaultChannelIntervalMinutes  = 10
	autoupdateDefaultGroup                   = "default"
)

// The migration edits the shared "ChannelPricingSchedule" option through a raw
// field map so an operator's saved cadence/review settings survive untouched;
// only the three approved fields are forced to the new defaults. Defining the
// structure here (instead of importing service) avoids an import cycle.

type channelScheduleSettingForMigration struct {
	Channels map[string]json.RawMessage `json:"channels"`
}

func autoupdateDefaultModelListMode(channelType int) string {
	if channelType == constant.ChannelTypeUterAPI ||
		channelType == constant.ChannelTypeUterRoute {
		return "upstream"
	}
	return "manual"
}

// MigrateChannelAutoupdateDefaults normalizes automatic-update defaults and
// the user group for every existing channel. It is idempotent: re-running it
// produces the same values. It is a hard startup gate because leaving a stale
// manual boundary on a Uter-owned channel would keep its model list frozen.
func MigrateChannelAutoupdateDefaults(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&Channel{}) {
		return nil
	}

	// --- 1. User group: force every channel to "default". --------------------
	// Log the original value first so the overwrite is auditable/reversible.
	var groupRows []struct {
		ID    int
		Group string
	}
	if err := db.Model(&Channel{}).Select("id, `group`").Find(&groupRows).Error; err != nil {
		return fmt.Errorf("read channel groups for autoupdate migration: %w", err)
	}
	changedGroups := 0
	for _, row := range groupRows {
		if row.Group == autoupdateDefaultGroup {
			continue
		}
		common.SysLog(fmt.Sprintf(
			"autoupdate migration: channel %d group %q -> %q",
			row.ID, row.Group, autoupdateDefaultGroup,
		))
		if err := db.Model(&Channel{}).Where("id = ?", row.ID).
			UpdateColumn("group", autoupdateDefaultGroup).Error; err != nil {
			return fmt.Errorf("backfill channel %d group: %w", row.ID, err)
		}
		changedGroups++
	}

	// --- 2. Schedule: force per-type model mode and 10-minute cadences. -----
	var channels []struct {
		ID   int
		Type int
	}
	if err := db.Model(&Channel{}).Select("id, type").Find(&channels).Error; err != nil {
		return fmt.Errorf("read channels for schedule migration: %w", err)
	}
	if len(channels) == 0 {
		return nil
	}

	raw := strings.TrimSpace(common.GetOption(channelPricingScheduleOptionKey))
	setting := channelScheduleSettingForMigration{
		Channels: map[string]json.RawMessage{},
	}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &setting); err != nil {
			return fmt.Errorf("unmarshal channel schedule option for migration: %w", err)
		}
		if setting.Channels == nil {
			setting.Channels = map[string]json.RawMessage{}
		}
	}

	changedSchedules := 0
	for _, ch := range channels {
		key := strconv.Itoa(ch.ID)
		entry := map[string]json.RawMessage{}
		if existing := setting.Channels[key]; len(existing) > 0 {
			if err := json.Unmarshal(existing, &entry); err != nil {
				return fmt.Errorf("unmarshal schedule for channel %d: %w", ch.ID, err)
			}
		}
		// Preserve operator fields, then force the approved defaults.
		if _, ok := entry["enabled"]; !ok {
			enabled, _ := json.Marshal(true)
			entry["enabled"] = enabled
		}
		mode, _ := json.Marshal(autoupdateDefaultModelListMode(ch.Type))
		modelInterval, _ := json.Marshal(autoupdateDefaultModelIntervalMinutes)
		official, _ := json.Marshal(autoupdateDefaultOfficialIntervalMinutes)
		channelInterval, _ := json.Marshal(autoupdateDefaultChannelIntervalMinutes)
		entry["model_list_mode"] = mode
		entry["model_sync_interval_minutes"] = modelInterval
		entry["official_sync_interval_minutes"] = official
		entry["channel_sync_interval_minutes"] = channelInterval

		encoded, err := json.Marshal(entry)
		if err != nil {
			return fmt.Errorf("marshal schedule for channel %d: %w", ch.ID, err)
		}
		setting.Channels[key] = encoded
		changedSchedules++
	}

	merged, err := json.Marshal(setting)
	if err != nil {
		return fmt.Errorf("marshal merged schedule setting: %w", err)
	}
	if err := UpdateOption(channelPricingScheduleOptionKey, string(merged)); err != nil {
		return fmt.Errorf("persist migrated channel schedules: %w", err)
	}

	if changedGroups > 0 || changedSchedules > 0 {
		common.SysLog(fmt.Sprintf(
			"autoupdate migration: updated %d channel groups and %d schedules",
			changedGroups, changedSchedules,
		))
	}
	return nil
}
