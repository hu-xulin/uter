package model

import (
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// setupChannelSettingCascadeTest builds an isolated DB with a settings channel
// table, every cascade target table, and option rows keyed by channel id. Rows
// for a second, live channel are seeded so a cascade bug cannot hide behind an
// "everything was deleted" result.
func setupChannelSettingCascadeTest(t *testing.T) (*gorm.DB, int, int) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelSetting{}, &Option{}))
	for _, table := range channelCascadeTables {
		require.NoError(t, db.Exec(
			fmt.Sprintf("CREATE TABLE %s (id INTEGER PRIMARY KEY AUTOINCREMENT, channel_id INTEGER)", table),
		).Error)
	}
	require.NoError(t, db.Exec(
		"CREATE TABLE midjourneys (id INTEGER PRIMARY KEY AUTOINCREMENT, channel_id INTEGER, billing_channel_id INTEGER)",
	).Error)

	const target, live = ChannelSettingIDBase, ChannelSettingIDBase + 1
	for _, ch := range []struct {
		id   int
		name string
	}{{target, "target"}, {live, "live"}} {
		require.NoError(t, db.Exec(
			`INSERT INTO channel_settings (id, type, key, name, created_time, "group", settings) VALUES (?,?,?,?,?,?,?)`,
			ch.id, 1, "key-"+ch.name, ch.name, 1, "default", "{}",
		).Error)
	}
	for _, table := range channelCascadeTables {
		require.NoError(t, db.Exec(
			fmt.Sprintf("INSERT INTO %s (channel_id) VALUES (?),(?)", table), target, live,
		).Error)
	}
	require.NoError(t, db.Exec(
		"INSERT INTO midjourneys (channel_id,billing_channel_id) VALUES (?,?),(?,?)",
		target, target, live, live,
	).Error)

	seed := fmt.Sprintf(`{"%d":"default","%d":"vip"}`, target, live)
	require.NoError(t, db.Create(&Option{Key: UterRouteDiscountGroupOptionKey, Value: seed}).Error)

	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })
	return db, target, live
}

func assertSettingsCascadeComplete(t *testing.T, db *gorm.DB, target, live int) {
	t.Helper()
	var settingsCount int64
	require.NoError(t, db.Model(&ChannelSetting{}).Where("id = ?", target).Count(&settingsCount).Error)
	assert.Zero(t, settingsCount, "the settings channel row must be deleted")

	for _, table := range channelCascadeTables {
		assert.Equal(t, 0, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=%d", table, target)),
			"deleted settings channel in %s", table)
		assert.Equal(t, 1, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=%d", table, live)),
			"live channel in %s", table)
	}
	assert.Equal(t, 0, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM midjourneys WHERE channel_id=%d OR billing_channel_id=%d", target, target)))
	assert.Equal(t, 1, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM midjourneys WHERE channel_id=%d", live)))

	var opt Option
	require.NoError(t, db.Where("key = ?", UterRouteDiscountGroupOptionKey).First(&opt).Error)
	assert.NotContains(t, opt.Value, fmt.Sprintf(`"%d"`, target), "channel-keyed option must drop the deleted id")
	assert.Contains(t, opt.Value, fmt.Sprintf(`"%d"`, live), "channel-keyed option must keep the live id")
}

// A settings-channel delete must purge exactly the same per-channel data as a
// relay-channel delete. Before this regression the settings delete removed only
// the channel_settings row, leaving pricing/sync/invoice rows keyed by the old
// id that a later channel (with a recycled id) would inherit.
func TestDeleteChannelSettingByIdCascadesSharedRows(t *testing.T) {
	db, target, live := setupChannelSettingCascadeTest(t)

	require.NoError(t, DeleteChannelSettingById(target))

	assertSettingsCascadeComplete(t, db, target, live)
}

// Batch deletion from the settings page goes through the same atomic cascade.
func TestDeleteChannelSettingsBatchCascadesSharedRows(t *testing.T) {
	db, target, live := setupChannelSettingCascadeTest(t)

	deleted, err := DeleteChannelSettings([]int{target})
	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)

	assertSettingsCascadeComplete(t, db, target, live)
}

// A failure mid-transaction must roll back both the channel row and its
// dependent rows; no partial orphan state may survive.
func TestDeleteChannelSettingsRollsBackCascadeOnFailure(t *testing.T) {
	db, target, _ := setupChannelSettingCascadeTest(t)

	// Make one cascade table's cleanup SQL fail after the settings row was
	// deleted inside the same transaction: keep the table but remove the
	// channel_id column it is queried by.
	require.NoError(t, db.Exec("DROP TABLE channel_model_pricing").Error)
	require.NoError(t, db.Exec("CREATE TABLE channel_model_pricing (id INTEGER PRIMARY KEY)").Error)

	_, err := DeleteChannelSettings([]int{target})
	require.Error(t, err, "a real SQL error in a cascade table must abort the delete")

	var count int64
	require.NoError(t, db.Model(&ChannelSetting{}).Where("id = ?", target).Count(&count).Error)
	assert.Equal(t, int64(1), count, "the settings channel must survive a failed cascade")
}
