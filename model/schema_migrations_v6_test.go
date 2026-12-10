package model

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

// v6TestDB builds a throwaway DB with the two channel tables plus the two
// shared configuration tables that carry real reference rows today.
func v6TestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := schemaTestDB(t)
	require.NoError(t, db.AutoMigrate(&Channel{}, &ChannelSetting{}, &ChannelModelPricing{}, &ChannelSyncState{}))
	return db
}

func insertV6SettingsRow(t *testing.T, db *gorm.DB, id int, name string) {
	t.Helper()
	require.NoError(t, db.Exec(
		`INSERT INTO channel_settings (id, type, key, name, created_time, "group", settings) VALUES (?,?,?,?,?,?,?)`,
		id, 1, fmt.Sprintf("key-%d", id), name, 1, "default", "{}",
	).Error)
}

type v6MigrationSuite struct {
	suite.Suite
}

func TestV6MigrationSuite(t *testing.T) {
	suite.Run(t, new(v6MigrationSuite))
}

// Dimension 1: input source — legacy 1e8-space settings rows.
func (s *v6MigrationSuite) TestRenumberByAscendingOldID() {
	db := v6TestDB(s.T())
	// Insert out of order to prove the mapping is by ascending id, not insert order.
	insertV6SettingsRow(s.T(), db, legacyChannelSettingIDBaseV5+2, "second")
	insertV6SettingsRow(s.T(), db, legacyChannelSettingIDBaseV5+1, "first")

	require.NoError(s.T(), migrateV6ChannelSettingIDCompact(db))

	var first, second int
	require.NoError(s.T(), db.Table("channel_settings").Where("name = ?", "first").Select("id").Scan(&first).Error)
	require.NoError(s.T(), db.Table("channel_settings").Where("name = ?", "second").Select("id").Scan(&second).Error)
	assert.Equal(s.T(), ChannelSettingIDBase, first)
	assert.Equal(s.T(), ChannelSettingIDBase+1, second)
}

// Dimension 2: value shape — every shared per-channel table follows its channel.
func (s *v6MigrationSuite) TestRemapsAllSharedReferences() {
	db := v6TestDB(s.T())
	oldID := legacyChannelSettingIDBaseV5 + 2
	insertV6SettingsRow(s.T(), db, oldID, "router")
	require.NoError(s.T(), db.Exec(
		"INSERT INTO channel_model_pricing (channel_id, provider, model_name, pricing_dimension_key) VALUES (?,?,?,?)",
		oldID, "openai", "model-a", "dim-1",
	).Error)
	require.NoError(s.T(), db.Exec(
		"INSERT INTO channel_sync_states (channel_id, sync_type) VALUES (?,?)",
		oldID, "pricing",
	).Error)

	require.NoError(s.T(), migrateV6ChannelSettingIDCompact(db))

	var pricingID, syncID int
	require.NoError(s.T(), db.Table("channel_model_pricing").Select("channel_id").Scan(&pricingID).Error)
	require.NoError(s.T(), db.Table("channel_sync_states").Select("channel_id").Scan(&syncID).Error)
	assert.Equal(s.T(), ChannelSettingIDBase, pricingID, "pricing row follows the settings channel")
	assert.Equal(s.T(), ChannelSettingIDBase, syncID, "sync row follows the settings channel")

	// The old id must be entirely vacant across shared tables.
	var stale int64
	require.NoError(s.T(), db.Table("channel_model_pricing").Where("channel_id = ?", oldID).Count(&stale).Error)
	assert.Zero(s.T(), stale)
}

// Dimension 3: field coupling — relay rows in the same shared tables are untouched.
func (s *v6MigrationSuite) TestLeavesRelayReferencesUntouched() {
	db := v6TestDB(s.T())
	insertV6SettingsRow(s.T(), db, legacyChannelSettingIDBaseV5+2, "router")
	require.NoError(s.T(), db.Exec(
		"INSERT INTO channel_model_pricing (channel_id, provider, model_name, pricing_dimension_key) VALUES (?,?,?,?)",
		22, "openai", "relay-a", "dim-relay",
	).Error)
	require.NoError(s.T(), db.Exec(
		"INSERT INTO channel_model_pricing (channel_id, provider, model_name, pricing_dimension_key) VALUES (?,?,?,?)",
		legacyChannelSettingIDBaseV5+2, "openai", "settings-a", "dim-settings",
	).Error)

	require.NoError(s.T(), migrateV6ChannelSettingIDCompact(db))

	var relayIDs []int
	require.NoError(s.T(), db.Table("channel_model_pricing").Where("model_name = ?", "relay-a").Pluck("channel_id", &relayIDs).Error)
	assert.Equal(s.T(), []int{22}, relayIDs, "relay pricing id never rebased")
}

// Dimension 4: state flow — idempotent up and reversible down.
func (s *v6MigrationSuite) TestIdempotentAndReversible() {
	db := v6TestDB(s.T())
	insertV6SettingsRow(s.T(), db, legacyChannelSettingIDBaseV5+2, "router")
	require.NoError(s.T(), db.Exec(
		"INSERT INTO channel_model_pricing (channel_id, provider, model_name, pricing_dimension_key) VALUES (?,?,?,?)",
		legacyChannelSettingIDBaseV5+2, "openai", "model-a", "dim-1",
	).Error)

	require.NoError(s.T(), migrateV6ChannelSettingIDCompact(db))
	require.NoError(s.T(), migrateV6ChannelSettingIDCompact(db)) // second run is a no-op

	var count int64
	require.NoError(s.T(), db.Table("channel_settings").Where("id = ?", ChannelSettingIDBase).Count(&count).Error)
	assert.Equal(s.T(), int64(1), count, "no duplicate rows after re-running up")

	require.NoError(s.T(), migrateV6DropChannelSettingIDCompact(db))
	var restored int
	require.NoError(s.T(), db.Table("channel_settings").Where("name = ?", "router").Select("id").Scan(&restored).Error)
	assert.Equal(s.T(), legacyChannelSettingIDBaseV5+1, restored)
	var pricingRestored int
	require.NoError(s.T(), db.Table("channel_model_pricing").Select("channel_id").Scan(&pricingRestored).Error)
	assert.Equal(s.T(), legacyChannelSettingIDBaseV5+1, pricingRestored, "down carries shared rows back")

	require.NoError(s.T(), migrateV6DropChannelSettingIDCompact(db)) // no-op
}

// Dimension 5: end-to-end fail-closed — a mixed DB with an occupied target refuses.
func (s *v6MigrationSuite) TestOccupiedTargetFailsClosed() {
	db := v6TestDB(s.T())
	insertV6SettingsRow(s.T(), db, legacyChannelSettingIDBaseV5+2, "legacy")
	insertV6SettingsRow(s.T(), db, ChannelSettingIDBase, "already-compact")

	err := migrateV6ChannelSettingIDCompact(db)
	require.Error(s.T(), err)
	assert.Contains(s.T(), err.Error(), "already in use")

	// Fail-closed means no partial write: legacy row stays put.
	var legacyID int
	require.NoError(s.T(), db.Table("channel_settings").Where("name = ?", "legacy").Select("id").Scan(&legacyID).Error)
	assert.Equal(s.T(), legacyChannelSettingIDBaseV5+2, legacyID)
}

// Down must refuse to merge two channels onto one legacy id.
func (s *v6MigrationSuite) TestDownOccupiedTargetFailsClosed() {
	db := v6TestDB(s.T())
	insertV6SettingsRow(s.T(), db, ChannelSettingIDBase, "compact-a")
	insertV6SettingsRow(s.T(), db, legacyChannelSettingIDBaseV5+1, "legacy-occupied")

	err := migrateV6DropChannelSettingIDCompact(db)
	require.Error(s.T(), err)
	assert.Contains(s.T(), err.Error(), "already in use")
}

// Auto-assigned relay ids are guarded; explicit ids are the caller's choice.
func TestGuardRelayChannelID(t *testing.T) {
	assert.NoError(t, guardRelayChannelID(23, true), "small auto id passes")
	assert.NoError(t, guardRelayChannelID(ChannelSettingIDBase+1, false), "explicit id is caller-owned")
	err := guardRelayChannelID(ChannelSettingIDBase, true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Channel Settings range")
}
