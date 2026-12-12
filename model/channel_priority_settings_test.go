package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// Regression guard for the Channel Settings migration: the priority ordering
// UI is shared by both pages, so a settings channel must appear in the merged
// list and a drag must be persisted to channel_settings rather than silently
// updating zero rows in the relay channels table.
func TestChannelPriorityIncludesSettingsChannels(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{TablePrefix: "priority_settings_test_"},
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	// One connection exposes any Migrator lookup performed inside a transaction
	// as a deadlock instead of letting it hide.
	sqlDB.SetMaxOpenConns(1)

	previousDB, previousType := DB, common.MainDatabaseType()
	DB = db
	common.SetMainDatabaseType(common.DatabaseTypeSQLite)
	initCol()
	t.Cleanup(func() {
		DB = previousDB
		common.SetMainDatabaseType(previousType)
		initCol()
		require.NoError(t, db.Migrator().DropTable(&Ability{}, &Channel{}, &ChannelSetting{}))
		require.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(&Channel{}, &ChannelSetting{}, &Ability{}))

	zero, ten := int64(0), int64(10)
	require.NoError(t, db.Create(&Channel{Name: "relay", Priority: &ten, Status: 1}).Error)
	require.NoError(t, db.Create(&ChannelSetting{Id: ChannelSettingIDBase, Name: "brand", Priority: &zero, Status: 1}).Error)

	initial, err := GetChannelPriorityOrder()
	require.NoError(t, err)
	require.Len(t, initial.Items, 2)
	ids := []int{initial.Items[0].ID, initial.Items[1].ID}
	assert.Equal(t, []int{1, ChannelSettingIDBase}, ids, "relay and settings channels share one id-ordered list")

	move := ChannelPriorityMove{
		Revision: initial.Revision,
		ID:       ChannelSettingIDBase,
		TargetID: 1,
		Position: "before",
	}
	applied, err := ReorderChannelPriority(move)
	require.NoError(t, err)
	require.NotEmpty(t, applied.Changes)

	var settingsRow ChannelSetting
	require.NoError(t, db.First(&settingsRow, ChannelSettingIDBase).Error)
	require.NotNil(t, settingsRow.Priority)
	assert.Greater(t, *settingsRow.Priority, int64(0), "the drag must be written to channel_settings")

	var relayRow Channel
	require.NoError(t, db.First(&relayRow, 1).Error)
	require.NotNil(t, relayRow.Priority)
	assert.Equal(t, ten, *relayRow.Priority, "the relay channel keeps its own priority copy")
}
