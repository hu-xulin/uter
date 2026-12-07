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

func mustJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()
	encoded, err := json.Marshal(value)
	require.NoError(t, err)
	return encoded
}

func itoa(value int) string {
	return strconv.Itoa(value)
}
