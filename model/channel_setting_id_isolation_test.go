package model

import (
	"sync"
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

// The first id handed out on a fresh table is the base itself: id 2000 is
// displayed as UD 2000. V6 shows migrated rows starting at the same number, so
// the durable counter must start one below it and hand out 2000 first.
func TestNextChannelSettingIDStartsAtBase(t *testing.T) {
	withChannelSettingTestDB(t)

	first, err := nextChannelSettingID()
	require.NoError(t, err)
	assert.Equal(t, ChannelSettingIDBase, first, "id 2000 must display as UD 2000")

	row := NewChannelSetting()
	row.Name = "occupies-base"
	row.Key = "occupies-base-key"
	row.Id = first
	require.NoError(t, CreateChannelSetting(row))

	second, err := nextChannelSettingID()
	require.NoError(t, err)
	assert.Equal(t, ChannelSettingIDBase+1, second,
		"the base row is already taken, so the next id moves up")
}

// Deleting a settings channel must never put its id back into circulation:
// shared per-channel rows (pricing, sync, invoices) are keyed by this bare id.
func TestNextChannelSettingIDNeverReusesDeletedIDs(t *testing.T) {
	db := withChannelSettingTestDB(t)

	first, err := nextChannelSettingID()
	require.NoError(t, err)
	assert.Equal(t, ChannelSettingIDBase, first)
	second, err := nextChannelSettingID()
	require.NoError(t, err)
	third, err := nextChannelSettingID()
	require.NoError(t, err)
	assert.Equal(t, []int{ChannelSettingIDBase, ChannelSettingIDBase + 1, ChannelSettingIDBase + 2},
		[]int{first, second, third})

	// Remove the highest id and the middle id: neither may be handed out again.
	require.NoError(t, db.Where("id = ?", third).Delete(&ChannelSetting{}).Error)
	require.NoError(t, db.Where("id = ?", second).Delete(&ChannelSetting{}).Error)

	afterDelete, err := nextChannelSettingID()
	require.NoError(t, err)
	assert.Equal(t, third+1, afterDelete,
		"the counter is durable, so deleting rows cannot rewind allocation")
	assert.NotContains(t, []int{second, third}, afterDelete)
}

// An upgrade onto a database that already has settings rows but no counter
// must seed the counter at (at least) the largest existing id, so the next
// creation cannot collide with a row or inherited shared configuration.
func TestNextChannelSettingIDSeededFromExistingRows(t *testing.T) {
	withChannelSettingTestDB(t)

	const highest = ChannelSettingIDBase + 9
	row := NewChannelSetting()
	row.Name = "pre-existing"
	row.Key = "pre-existing-key"
	row.Id = highest
	require.NoError(t, CreateChannelSetting(row))

	next, err := nextChannelSettingID()
	require.NoError(t, err)
	assert.Equal(t, highest+1, next,
		"a database upgraded from the old allocator must not reuse an existing id")
}

// Concurrent allocation must hand out unique ids. The process mutex serialises
// callers; the CAS guard additionally protects against other instances.
func TestNextChannelSettingIDConcurrentAllocationIsUnique(t *testing.T) {
	withChannelSettingTestDB(t)

	const goroutines = 12
	ids := make(chan int, goroutines)
	errs := make(chan error, goroutines)
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := nextChannelSettingID()
			if err != nil {
				errs <- err
				return
			}
			ids <- id
		}()
	}
	wg.Wait()
	close(ids)
	close(errs)

	for err := range errs {
		require.NoError(t, err)
	}
	seen := make(map[int]bool, goroutines)
	for id := range ids {
		assert.False(t, seen[id], "id %d was handed out twice", id)
		seen[id] = true
	}
	assert.Len(t, seen, goroutines)
	for id := range seen {
		assert.GreaterOrEqual(t, id, ChannelSettingIDBase)
		assert.Less(t, id, ChannelSettingIDBase+goroutines+1)
	}
}

// The counter must not be rewound by a late-arriving lower floor: once ids
// have advanced, re-ensuring against a table with fewer rows keeps the value.
func TestEnsureChannelSettingIDCounterDoesNotRewind(t *testing.T) {
	db := withChannelSettingTestDB(t)

	for i := 0; i < 3; i++ {
		_, err := nextChannelSettingID()
		require.NoError(t, err)
	}
	var before ChannelSettingIDCounter
	require.NoError(t, db.First(&before, channelSettingIDCounterRowID).Error)
	require.Equal(t, ChannelSettingIDBase+2, before.LastID)

	require.NoError(t, db.Where("id >= ?", ChannelSettingIDBase).Delete(&ChannelSetting{}).Error)
	require.NoError(t, ensureChannelSettingIDCounter(db))

	var after ChannelSettingIDCounter
	require.NoError(t, db.First(&after, channelSettingIDCounterRowID).Error)
	assert.Equal(t, before.LastID, after.LastID, "an empty table must not rewind the counter")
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
