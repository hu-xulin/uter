// Package model — startup migration that applies the product-automatic-update
// defaults to channels created before those defaults existed.
//
// Two requirements (operator-approved, 2026-12-01):
//   - Uter-API (64) and Uter Route (65) channels mirror the upstream model list
//     by default; every other channel (including Alibaba Bailian / 17) keeps the
//     operator's manual selection as the boundary.
//   - Official-price and channel-price sync cadences default to 10 minutes for
//     every channel.
//
// Channel groups are operator-owned configuration and are never rewritten
// here. "default" is only the initial value for newly created channels; an
// explicitly selected group on an existing channel must survive every restart.
package model

import (
	"encoding/json"
	"errors"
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
)

// The migration edits the shared "ChannelPricingSchedule" option through a raw
// field map so an operator's saved cadence/review settings survive untouched;
// only the three approved fields are forced to the new defaults. Defining the
// structure here (instead of importing service) avoids an import cycle.

type channelScheduleSettingForMigration struct {
	Channels map[string]json.RawMessage `json:"channels"`
}

// persistedChannelScheduleRaw reads the schedule option from the database
// instead of the in-memory OptionMap.
//
// 迁移在启动早期运行，此时 OptionMap 可能还没加载完（GetOption 返回空）。
// 按空值继续会让 setting.Channels 从空 map 开始，写回时把只存在于
// channel_settings 表（id ≥ 2000，如优特-Router/Claude/GPT/Bailian）的渠道
// 条目整体删掉——这些渠道不在 relay channels 表里，本次迁移不会为它们重建
// 条目，结果是每次重启都丢掉它们的自动更新节奏（实测渠道 2002 反复丢失，
// 且值退化成只剩 relay 渠道的最小形态）。
//
// found=false 表示数据库里确实没有这一行（首次安装），调用方才可以回退到
// 内存值；读取本身失败时返回 err，让调用方 fail-closed 放弃本次迁移，
// 绝不用一份来路不明的空配置覆盖运营已保存的设置。
func persistedChannelScheduleRaw(db *gorm.DB) (raw string, found bool, err error) {
	var row Option
	queryErr := db.Where("key = ?", channelPricingScheduleOptionKey).First(&row).Error
	if errors.Is(queryErr, gorm.ErrRecordNotFound) {
		return "", false, nil
	}
	if queryErr != nil {
		return "", false, queryErr
	}
	return strings.TrimSpace(row.Value), true, nil
}

// sameScheduleEntry reports whether two serialized schedule entries carry the
// same JSON document. Both sides come from json.Marshal of a map, so key order
// is stable and a byte comparison is meaningful.
func sameScheduleEntry(previous, next json.RawMessage) bool {
	if len(previous) == 0 {
		return false
	}
	var a, b any
	if err := json.Unmarshal(previous, &a); err != nil {
		return false
	}
	if err := json.Unmarshal(next, &b); err != nil {
		return false
	}
	encodedA, errA := json.Marshal(a)
	encodedB, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return false
	}
	return string(encodedA) == string(encodedB)
}

// autoupdateDefaultModelListMode mirrors service.DefaultModelListModeForChannelType.
// ISOLATION CONTRACT: each channel owns one explicit case; never collapse these
// into a shared family predicate so a change to one channel cannot alter another.
func autoupdateDefaultModelListMode(channelType int) string {
	switch channelType {
	case constant.ChannelTypeUterRoute:
		return "upstream"
	case constant.ChannelTypeUterAPI:
		return "upstream"
	case constant.ChannelTypeUterClaude:
		return "upstream"
	case constant.ChannelTypeUterGPT:
		return "upstream"
	default:
		return "manual"
	}
}

// MigrateChannelAutoupdateDefaults normalizes automatic-update defaults for
// every existing channel. It is idempotent: re-running it produces the same
// values. It is a hard startup gate because leaving a stale manual boundary on
// a Uter-owned channel would keep its model list frozen. Channel groups are
// deliberately out of scope: they belong to the operator, not to a migration.
func MigrateChannelAutoupdateDefaults(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&Channel{}) {
		return nil
	}

	// --- 1. Schedule: force per-type model mode and 10-minute cadences. -----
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

	raw, found, err := persistedChannelScheduleRaw(db)
	if err != nil {
		return fmt.Errorf("read channel schedule option for migration: %w", err)
	}
	if !found {
		// 首次安装没有该配置项时才回退到内存值；两者都空就是空配置。
		raw = strings.TrimSpace(common.GetOption(channelPricingScheduleOptionKey))
	}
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
	changedChannels := 0
	for _, ch := range channels {
		key := strconv.Itoa(ch.ID)
		entry := map[string]json.RawMessage{}
		previous := setting.Channels[key]
		if existing := previous; len(existing) > 0 {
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
		if !sameScheduleEntry(previous, encoded) {
			changedChannels++
		}
	}
	// 没有任何渠道需要变更时不写回。写回会把整个共享配置项重写一遍，
	// 与并发写入方（编辑抽屉、自动更新任务）争抢同一行；既然结果不变，
	// 就不该产生这次写。重启时的这条空写正是把 settings 渠道条目
	// （不在 relay channels 表里、本次不会被重建）冲掉的高风险窗口。
	if changedChannels == 0 {
		return nil
	}

	merged, err := json.Marshal(setting)
	if err != nil {
		return fmt.Errorf("marshal merged schedule setting: %w", err)
	}
	if err := UpdateOption(channelPricingScheduleOptionKey, string(merged)); err != nil {
		return fmt.Errorf("persist migrated channel schedules: %w", err)
	}

	if changedChannels > 0 {
		common.SysLog(fmt.Sprintf(
			"autoupdate migration: updated %d of %d schedules",
			changedChannels, changedSchedules,
		))
	}
	return nil
}
