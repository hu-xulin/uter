package model

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
)

func TestMigrateChannelAutoupdateDefaults(t *testing.T) {
	previousDB := DB
	previousOptionMap := common.OptionMap
	t.Cleanup(func() {
		DB = previousDB
		common.OptionMap = previousOptionMap
	})

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	DB = db
	common.OptionMap = map[string]string{}
	require.NoError(t, db.AutoMigrate(&Channel{}, &Option{}))

	// Pre-existing channels: two Uter-owned relays, one Bailian, one ordinary.
	// Groups are deliberately non-default and must survive the migration
	// untouched; one schedule carries an explicit manual mode plus legacy
	// cadences that must be overwritten.
	channels := []Channel{
		{Name: "uter-api", Type: constant.ChannelTypeUterAPI, Group: "vip"},
		{Name: "uter-route", Type: constant.ChannelTypeUterRoute, Group: "pro"},
		{Name: "bailian", Type: constant.ChannelTypeUterBailian, Group: "enterprise"},
		{Name: "openai", Type: 1, Group: ""},
	}
	for i := range channels {
		require.NoError(t, db.Create(&channels[i]).Error)
	}

	legacySchedule := map[string]any{
		"enabled":                        true,
		"basis":                          "official",
		"mode":                           "multiply",
		"value":                          0.6,
		"model_list_mode":                "manual",
		"official_sync_interval_minutes": 1440,
		"channel_sync_interval_minutes":  60,
	}
	encoded, err := json.Marshal(channelScheduleSettingForMigration{
		Channels: map[string]json.RawMessage{
			"1": mustJSON(t, legacySchedule),
		},
	})
	require.NoError(t, err)
	require.NoError(t, UpdateOption(channelPricingScheduleOptionKey, string(encoded)))

	// Run twice to prove idempotency.
	for range 2 {
		require.NoError(t, MigrateChannelAutoupdateDefaults(db))
	}

	// Operator-owned groups are never rewritten, even across repeated startups.
	var groups []string
	require.NoError(t, db.Model(&Channel{}).Order("id").Pluck("`group`", &groups).Error)
	// The empty group is materialized as "default" by the column default at
	// insert time, before the migration ever runs.
	assert.Equal(t, []string{"vip", "pro", "enterprise", "default"}, groups)

	// Every channel has a schedule; types decide the model mode, cadences are 10.
	var rawSetting channelScheduleSettingForMigration
	require.NoError(t, json.Unmarshal([]byte(common.GetOption(channelPricingScheduleOptionKey)), &rawSetting))
	require.Len(t, rawSetting.Channels, 4)

	wantMode := map[int]string{
		channels[0].Id: "upstream",
		channels[1].Id: "upstream",
		channels[2].Id: "manual",
		channels[3].Id: "manual",
	}
	for id, mode := range wantMode {
		var entry map[string]any
		require.NoError(t, json.Unmarshal(rawSetting.Channels[itoa(id)], &entry))
		assert.Equal(t, mode, entry["model_list_mode"], "channel %d", id)
		assert.Equal(t, float64(10), entry["official_sync_interval_minutes"], "channel %d", id)
		assert.Equal(t, float64(10), entry["channel_sync_interval_minutes"], "channel %d", id)
	}
	// Operator fields on the pre-existing schedule survive the migration.
	var legacyEntry map[string]any
	require.NoError(t, json.Unmarshal(rawSetting.Channels["1"], &legacyEntry))
	assert.Equal(t, "official", legacyEntry["basis"])
	assert.Equal(t, "multiply", legacyEntry["mode"])
	assert.Equal(t, 0.6, legacyEntry["value"])
}

func TestMigrateChannelAutoupdateDefaultsPreservesOperatorGroups(t *testing.T) {
	previousDB := DB
	previousOptionMap := common.OptionMap
	t.Cleanup(func() {
		DB = previousDB
		common.OptionMap = previousOptionMap
	})

	cases := []struct {
		name  string
		group string
	}{
		{name: "explicit internal group", group: "internal"},
		{name: "default group", group: "default"},
		{name: "multiple groups", group: "default,internal"},
		{name: "empty group", group: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
			require.NoError(t, err)
			DB = db
			common.OptionMap = map[string]string{}
			require.NoError(t, db.AutoMigrate(&Channel{}, &Option{}))

			channel := Channel{Name: "operator-owned", Type: 1}
			require.NoError(t, db.Create(&channel).Error)
			// Write the group through a column update so the GORM column
			// default cannot mask what the migration itself does with it.
			require.NoError(t, db.Model(&Channel{}).Where("id = ?", channel.Id).
				UpdateColumn("group", tc.group).Error)

			require.NoError(t, MigrateChannelAutoupdateDefaults(db))
			require.NoError(t, MigrateChannelAutoupdateDefaults(db))

			var stored string
			require.NoError(t,
				db.Model(&Channel{}).Where("id = ?", channel.Id).Pluck("`group`", &stored).Error)
			assert.Equal(t, tc.group, stored)
		})
	}
}

// 回归守卫：迁移必须读「已落库」的计划配置，而不是启动早期的内存缓存。
//
// 只存在于 channel_settings 表（id ≥ 2000，优特-Router/Claude/GPT/Bailian）的
// 渠道不在 relay channels 表里，迁移不会为它们重建条目。一旦迁移按空的内存
// 缓存继续执行并整体写回，这些渠道的自动更新节奏就会被删掉——实测渠道 2002
// 每次重启后从 ChannelPricingSchedule 消失，值退化成只剩 relay 渠道的最小形态。
func TestMigrateChannelAutoupdateDefaultsKeepsSettingsChannelSchedules(t *testing.T) {
	previousDB := DB
	previousOptionMap := common.OptionMap
	t.Cleanup(func() {
		DB = previousDB
		common.OptionMap = previousOptionMap
	})

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	DB = db
	// 启动早期：内存缓存尚未加载，GetOption 返回空。
	common.OptionMap = map[string]string{}
	require.NoError(t, db.AutoMigrate(&Channel{}, &Option{}))

	relay := Channel{Name: "relay", Type: 1}
	require.NoError(t, db.Create(&relay).Error)

	// 2002 是 channel_settings 渠道的计划条目，不在 relay channels 表里。
	settingsEntry := map[string]any{
		"enabled":                        true,
		"basis":                          "channel",
		"mode":                           "discount_plus",
		"value":                          0.07,
		"model_list_mode":                "manual",
		"detection_interval_minutes":     0,
		"official_sync_interval_minutes": 10,
		"channel_sync_interval_minutes":  10,
	}
	seed, err := json.Marshal(channelScheduleSettingForMigration{
		Channels: map[string]json.RawMessage{"2002": mustJSON(t, settingsEntry)},
	})
	require.NoError(t, err)
	// 直接写库，不经过 UpdateOption：内存缓存保持为空，模拟真实启动顺序。
	require.NoError(t, db.Create(&Option{
		Key: channelPricingScheduleOptionKey, Value: string(seed),
	}).Error)

	require.NoError(t, MigrateChannelAutoupdateDefaults(db))

	var stored channelScheduleSettingForMigration
	require.NoError(t, db.Where("key = ?", channelPricingScheduleOptionKey).
		First(&Option{}).Error)
	var row Option
	require.NoError(t, db.Where("key = ?", channelPricingScheduleOptionKey).First(&row).Error)
	require.NoError(t, json.Unmarshal([]byte(row.Value), &stored))

	require.Contains(t, stored.Channels, "2002", "settings 渠道的计划条目不能被迁移删掉")
	var kept map[string]any
	require.NoError(t, json.Unmarshal(stored.Channels["2002"], &kept))
	assert.Equal(t, "discount_plus", kept["mode"])
	assert.Equal(t, 0.07, kept["value"])
	assert.Equal(t, float64(10), kept["official_sync_interval_minutes"])

	// relay 渠道照常补上默认值。
	require.Contains(t, stored.Channels, itoa(relay.Id))
}

// 迁移在结果不变时不得写回：整项重写会与并发写入方（编辑抽屉、自动更新任务）
// 争抢同一行，是 settings 渠道条目被冲掉的高风险窗口。
func TestMigrateChannelAutoupdateDefaultsSkipsNoopWrite(t *testing.T) {
	previousDB := DB
	previousOptionMap := common.OptionMap
	t.Cleanup(func() {
		DB = previousDB
		common.OptionMap = previousOptionMap
	})

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	DB = db
	common.OptionMap = map[string]string{}
	require.NoError(t, db.AutoMigrate(&Channel{}, &Option{}))

	channel := Channel{Name: "relay", Type: 1}
	require.NoError(t, db.Create(&channel).Error)

	// 手工格式化（带缩进）但语义已等于迁移结果的值：迁移若写回，字节会被压紧。
	manual := `{
  "channels": {
    "` + itoa(channel.Id) + `": {
      "enabled": true,
      "model_list_mode": "manual",
      "model_sync_interval_minutes": 10,
      "official_sync_interval_minutes": 10,
      "channel_sync_interval_minutes": 10
    }
  }
}`
	require.NoError(t, db.Create(&Option{
		Key: channelPricingScheduleOptionKey, Value: manual,
	}).Error)

	require.NoError(t, MigrateChannelAutoupdateDefaults(db))

	var row Option
	require.NoError(t, db.Where("key = ?", channelPricingScheduleOptionKey).First(&row).Error)
	assert.Equal(t, manual, row.Value, "结果未变化时迁移不得重写共享配置项")
}

func mustJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()
	encoded, err := json.Marshal(value)
	require.NoError(t, err)
	return encoded
}

func itoa(value int) string {
	return strconv.Itoa(value)
}
