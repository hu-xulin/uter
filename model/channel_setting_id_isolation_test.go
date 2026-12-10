package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// withChannelSettingTestDB points the package-level DB at a throwaway SQLite
// database that owns both channel tables, so the id-allocation and rebase
// contracts can be exercised without touching the shared test fixture.
func withChannelSettingTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := schemaTestDB(t)
	require.NoError(t, db.AutoMigrate(&Channel{}, &ChannelSetting{}, &ChannelModelPricing{}))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })
	return db
}

// The settings table must never hand out an id the relay channels table could
// also own: every per-channel price row is keyed by that bare id.
func TestCreateChannelSettingUsesIsolatedIDRange(t *testing.T) {
	db := withChannelSettingTestDB(t)

	relay := &Channel{Name: "relay-channel", Key: "relay-key", Models: "manual-a"}
	require.NoError(t, db.Create(relay).Error)
	require.Less(t, relay.Id, ChannelSettingIDBase)

	first := NewChannelSetting()
	first.Name = "settings-first"
	first.Key = "settings-key"
	first.Type = 1
	require.NoError(t, CreateChannelSetting(first))
	assert.GreaterOrEqual(t, first.Id, ChannelSettingIDBase,
		"a settings row must land in the isolated id range (base is now the first id)")

	second := NewChannelSetting()
	second.Name = "settings-second"
	second.Key = "settings-key-2"
	second.Type = 1
	require.NoError(t, CreateChannelSetting(second))
	assert.Greater(t, second.Id, first.Id, "ids keep increasing inside the range")
}

// The base ID belongs to migrated rows; allocation on a fresh table must start
// strictly above it so a newly created settings channel never shares a bare ID
// with an already migrated one.
func TestNextChannelSettingIDStartsAboveBase(t *testing.T) {
	withChannelSettingTestDB(t)

	first, err := nextChannelSettingID()
	require.NoError(t, err)
	assert.Equal(t, ChannelSettingIDBase+1, first)

	row := NewChannelSetting()
	row.Name = "occupies-base"
	row.Key = "occupies-base-key"
	row.Id = ChannelSettingIDBase
	require.NoError(t, CreateChannelSetting(row))

	second, err := nextChannelSettingID()
	require.NoError(t, err)
	assert.Equal(t, ChannelSettingIDBase+1, second,
		"the base row is already taken, so the next free id is unchanged")
}

// V5 rebases settings rows that still sit in the relay range into the legacy
// 100000000-space and carries their per-channel configuration rows with them.
// It uses a FROZEN base: changing ChannelSettingIDBase must not rewrite the
// semantics of an already-recorded migration.
func TestV5RebasesExistingSettingsRowsAndReferences(t *testing.T) {
	db := withChannelSettingTestDB(t)

	legacyID := 7
	require.NoError(t, db.Exec(
		`INSERT INTO channel_settings (id, type, key, name, created_time, "group", settings) VALUES (?,?,?,?,?,?,?)`,
		legacyID, 1, "legacy-key", "legacy-settings", 1, "default", "{}",
	).Error)
	require.NoError(t, db.Exec(
		"INSERT INTO channel_model_pricing (channel_id, provider, model_name, pricing_dimension_key) VALUES (?,?,?,?)",
		legacyID, "openai", "manual-a", "dim-1",
	).Error)

	require.NoError(t, migrateV5ChannelSettingIDNamespace(db))

	var moved int
	require.NoError(t, db.Table("channel_settings").Where("id = ?", legacyID+legacyChannelSettingIDBaseV5).Select("id").Scan(&moved).Error)
	assert.Equal(t, legacyID+legacyChannelSettingIDBaseV5, moved, "settings row moved into the legacy isolated range")

	var pricingChannelID int
	require.NoError(t, db.Table("channel_model_pricing").Select("channel_id").Scan(&pricingChannelID).Error)
	assert.Equal(t, legacyID+legacyChannelSettingIDBaseV5, pricingChannelID,
		"the pricing row follows the settings channel, so prices cannot leak to a relay id")

	// Idempotent: a second run must not move anything again.
	require.NoError(t, migrateV5ChannelSettingIDNamespace(db))
	var count int64
	require.NoError(t, db.Table("channel_settings").Where("id = ?", legacyID+legacyChannelSettingIDBaseV5).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}

// Rolling V5 back must refuse to collapse two settings channels onto one relay
// id instead of silently merging their prices.
func TestV5DownRefusesToCollapseIDs(t *testing.T) {
	db := withChannelSettingTestDB(t)

	// A relay-range row already owns the id the rebased row would return to.
	require.NoError(t, db.Exec(
		`INSERT INTO channel_settings (id, type, key, name, created_time, "group", settings) VALUES (?,?,?,?,?,?,?)`,
		9, 1, "relay-range-key", "relay-range", 1, "default", "{}",
	).Error)
	require.NoError(t, db.Exec(
		`INSERT INTO channel_settings (id, type, key, name, created_time, "group", settings) VALUES (?,?,?,?,?,?,?)`,
		9+legacyChannelSettingIDBaseV5, 1, "isolated-key", "isolated", 1, "default", "{}",
	).Error)

	err := migrateV5DropChannelSettingIDNamespace(db)
	require.Error(t, err, "the rollback must fail closed instead of merging two channels")
	assert.Contains(t, err.Error(), "already in use")
}
