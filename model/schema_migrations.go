// Package model — versioned, reversible schema migrations.
//
// This file is the single source of truth for structural schema changes that
// GORM AutoMigrate cannot express (notably real FOREIGN KEY constraints). It
// replaces the ad-hoc model/*_migration.go helpers with an explicit registry,
// a durable schema_migrations ledger, up/down execution and a consistency
// verifier that ties the recorded version to the ACTUAL physical schema.
//
// Design rules:
//   - Every migration runs inside its own transaction; the version row is
//     written only after Up succeeds, so a failed migration rolls back its DDL
//     and leaves no version record.
//   - Up is idempotent (only pending versions are applied, ascending).
//   - Down refuses irreversible migrations BEFORE doing any work (fail closed,
//     no partial rollback).
//   - VerifySchemaVersionConsistency never silently passes: it checks the
//     ledger checksums AND the real schema (PRAGMA foreign_key_list, indexes).
//
// See MIGRATION-INVENTORY.md for the human-facing inventory and policies.
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/uter-ai/uter/common"
	"gorm.io/gorm"
)

const (
	schemaMigrationsTable = "schema_migrations"

	// fkTopUpsUser is the constraint name used for top_ups.user_id -> users.id.
	// SQLite does not persist constraint names (foreign_key_list has no name
	// column), but MySQL/PostgreSQL do, so the name is kept for those dialects.
	fkTopUpsUser = "fk_top_ups_user_id"

	// V2TopUpUserStatusIndex is the reversible index created by V2. MySQL stores
	// top_ups.status as TEXT, so the MySQL DDL bounds its index prefix
	// explicitly while keeping the same logical index on every dialect.
	// Exported so integration tests can assert on its presence/absence.
	V2TopUpUserStatusIndex = "idx_topups_user_status"

	// V3BailianEntryDimIndex is the composite unique index that replaces the
	// old global-unique DimensionKey index. GORM AutoMigrate names the composite
	// index exactly as declared on the model tags, so the migration must use the
	// same name to stay idempotent with AutoMigrate.
	V3BailianEntryDimIndex = "idx_bailian_entry_dim"

	// V4BailianSnapshotScopedPK is the migration that widens the six Bailian
	// mirror tables from a single-column primary key to (snapshot_id, id).
	// Row IDs are content-derived and stable across upstream versions, so the
	// single-column key made every version bump fail with
	// "UNIQUE constraint failed" and froze published prices at the first
	// version. Scoping the key by snapshot keeps history (design §10.3).
	V4BailianSnapshotScopedPK = "bailian_snapshot_scoped_primary_keys"

	// V5ChannelSettingIDNamespace moves the Channel Settings page into its own
	// id range. channel_settings and channels are separate tables with separate
	// auto-increment sequences, yet every per-channel price, sync and invoice
	// row is keyed by the bare channel id. Two independent sequences therefore
	// let settings channel 22 overwrite relay channel 22. Rebasing the settings
	// rows above ChannelSettingIDBase removes the collision permanently without
	// duplicating the price tables.
	V5ChannelSettingIDNamespace = "channel_settings_id_namespace"

	// V6ChannelSettingIDCompact shortens the settings id range from the V5
	// 100000000 base to the compact 2000 base (id 100000002 -> 2000, shown as
	// "UD2000" in the UI). Rows are renumbered by ascending old id starting at
	// ChannelSettingIDBase, and every shared per-channel configuration row is
	// remapped with them so no price/sync/invoice row is stranding on a dead id.
	V6ChannelSettingIDCompact = "channel_settings_id_compact"
)

// SchemaMigration describes one versioned, ordered structural change.
// Fingerprint is the immutable definition of what the migration does; it is
// hashed into Checksum. Changing a migration's behaviour REQUIRES changing its
// Fingerprint, otherwise VerifySchemaVersionConsistency cannot detect that a
// recorded version no longer matches the code (this mirrors how Flyway hashes
// a migration script's content).
type SchemaMigration struct {
	Version     int
	Name        string
	Checksum    string // sha256 of Fingerprint, filled in init()
	Fingerprint string
	Rationale   string
	Reversible  bool
	Up          func(db *gorm.DB) error
	Down        func(db *gorm.DB) error // nil when Reversible == false
}

// SchemaMigrationStatus is one registry entry annotated with its applied state
// read from the schema_migrations ledger. Returned by MigrationInventory.
type SchemaMigrationStatus struct {
	SchemaMigration
	Applied          bool
	AppliedAt        int64
	RecordedChecksum string
}

// schemaRegistry is the ordered, immutable-migration registry. The only
// deliberate irreversible entry is V1: dropping a data-integrity FK
// automatically would silently re-allow orphan rows, so a downgrade past V1
// must be an explicit, manual decision. V2 is a genuinely reversible index.
var schemaRegistry = []SchemaMigration{
	{
		Version:     1,
		Name:        "add_top_ups_user_fk",
		Fingerprint: "v1:top_ups.user_id -> users(id) ON DELETE RESTRICT ON UPDATE CASCADE; sqlite table rebuild / mysql+postgres ALTER TABLE ADD CONSTRAINT " + fkTopUpsUser,
		Rationale: "Enforce the real business relation top_ups.user_id -> users.id. " +
			"Users are soft-deleted (gorm.DeletedAt), so ON DELETE RESTRICT is safe: " +
			"the parent row is never physically removed. Orphan rows fail the " +
			"migration (fail closed) instead of being deleted.",
		Reversible: false,
		Up:         migrateV1AddTopUpUserFK,
		Down:       nil,
	},
	{
		Version:     2,
		Name:        "add_top_ups_user_status_index",
		Fingerprint: "v2:CREATE INDEX " + V2TopUpUserStatusIndex + " ON top_ups(user_id,status); down DROP INDEX",
		Rationale: "Reversible, idempotent index for the hot per-user order queries " +
			"(GetUserTopUps filters user_id, ListPendingTopUpsForReconcile filters " +
			"user_id+status). Serves as a real, safe Down path for the framework.",
		Reversible: true,
		Up:         migrateV2CreateIndex,
		Down:       migrateV2DropIndex,
	},
	{
		Version:     3,
		Name:        "bailian_price_entry_dim_composite_unique",
		Fingerprint: "v3:bailian_price_entry drop unique(dimension_key); create unique(spec_id,dimension_key) " + V3BailianEntryDimIndex,
		Rationale: "DimensionKey is unique only within a spec, not globally: 1910 entries " +
			"collapse to 302 distinct keys with 181 keys shared across specs. A global " +
			"unique index aborted the very first publish (UNIQUE constraint failed) and " +
			"rolled the snapshot back, so the mirror page always reported 'no published " +
			"mirror snapshot'. The composite (spec_id, dimension_key) is the real key.",
		Reversible: true,
		Up:         migrateV3BailianEntryDimIndex,
		Down:       migrateV3DropBailianEntryDimIndex,
	},
	{
		Version:     4,
		Name:        V4BailianSnapshotScopedPK,
		Fingerprint: "v4:bailian mirror tables primary key (id) -> (snapshot_id,id) for spec/entry/component/quota/rule/raw_cell; backfill snapshot_id from spec lineage",
		Rationale: "SpecID/EntryID/ComponentID are content-derived stable hashes, so a new " +
			"upstream version reuses the same IDs. With a single-column primary key the " +
			"second publish always failed (UNIQUE constraint failed: " +
			"bailian_price_spec.spec_id), the transaction rolled back, and prices stayed " +
			"frozen at the first version forever. Scoping every mirror row by snapshot " +
			"lets a new version insert its own rows while the previous version stays " +
			"readable (design §10.3 keeps history; readers filter to the latest published " +
			"snapshot). Down is deliberately lossy: it collapses each ID to its newest " +
			"published snapshot because the pre-V4 key physically cannot hold more than " +
			"one row per ID.",
		Reversible: true,
		Up:         migrateV4BailianSnapshotScopedPK,
		Down:       migrateV4DropBailianSnapshotScopedPK,
	},
	{
		Version:     5,
		Name:        V5ChannelSettingIDNamespace,
		Fingerprint: "v5:channel_settings ids at or below 100000000 rebased by +100000000; channel_id references in per-channel configuration tables remapped with them",
		Rationale: "channel_settings and channels keep separate auto-increment sequences while " +
			"the pricing, sync-state and invoice tables are keyed by the bare channel id. " +
			"The first settings row that reaches an id the relay table also uses would " +
			"silently share that channel's prices. Rebasing existing settings rows into " +
			"the isolated range keeps both pages correct on an upgraded database. Down " +
			"refuses to collapse two settings rows onto one relay id, so a rollback that " +
			"would lose the isolation fails closed instead of merging channels.",
		Reversible: true,
		Up:         migrateV5ChannelSettingIDNamespace,
		Down:       migrateV5DropChannelSettingIDNamespace,
	},
	{
		Version:     6,
		Name:        V6ChannelSettingIDCompact,
		Fingerprint: "v6:channel_settings ids above 100000000 renumbered from 2000 ascending; channel_id references in per-channel configuration tables remapped with them",
		Rationale: "The settings id range was intentionally far above any relay id, which made " +
			"every settings channel an unreadable nine-digit number. V6 keeps the same isolation " +
			"contract but uses a compact base (2000): relay channels are guarded below it, settings " +
			"channels start at it. Renumbering is by ascending old id so the mapping is stable and " +
			"every shared per-channel row follows its channel; Down is deliberately lossy on the " +
			"exact old ids and restores the 100000000-range by rank, because the original sparse " +
			"ids are not recoverable once compacted.",
		Reversible: true,
		Up:         migrateV6ChannelSettingIDCompact,
		Down:       migrateV6DropChannelSettingIDCompact,
	},
}

func init() {
	for i := range schemaRegistry {
		schemaRegistry[i].Checksum = schemaChecksum(schemaRegistry[i])
	}
}

func schemaChecksum(m SchemaMigration) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%s|%t|%s",
		m.Version, m.Name, m.Fingerprint, m.Reversible, m.Rationale)))
	return hex.EncodeToString(sum[:])
}

// dialectName returns a lower-cased dialector name used for dialect-aware DDL.
func dialectName(db *gorm.DB) string {
	if db == nil || db.Dialector == nil {
		return ""
	}
	return strings.ToLower(db.Dialector.Name())
}

// ---------------------------------------------------------------------------
// Public API
// ---------------------------------------------------------------------------

// MigrateSchemaUp applies every pending registered migration in ascending
// order. It is idempotent: re-running it is a no-op and never damages data.
// Wired into migrateDB() after AutoMigrate.
func MigrateSchemaUp(db *gorm.DB) error {
	return migrateSchemaUp(db, schemaRegistry)
}

// MigrateSchemaDown rolls back applied migrations in descending order until the
// schema is at targetVersion. It refuses (before touching anything) if any
// migration that would be rolled back is irreversible.
func MigrateSchemaDown(db *gorm.DB, targetVersion int) error {
	return migrateSchemaDown(db, targetVersion, schemaRegistry)
}

// SchemaVersion returns the highest applied version (0 when none applied).
func SchemaVersion(db *gorm.DB) (int, error) {
	applied, err := appliedVersions(db)
	if err != nil {
		return 0, err
	}
	max := 0
	for v := range applied {
		if v > max {
			max = v
		}
	}
	return max, nil
}

// MigrationInventory returns the registry annotated with applied state read
// from the ledger.
func MigrationInventory(db *gorm.DB) ([]SchemaMigrationStatus, error) {
	applied, err := appliedVersions(db)
	if err != nil {
		return nil, err
	}
	sorted := sortedMigrations(schemaRegistry)
	out := make([]SchemaMigrationStatus, 0, len(sorted))
	for _, m := range sorted {
		status := SchemaMigrationStatus{SchemaMigration: m}
		if rec, ok := applied[m.Version]; ok {
			status.Applied = true
			status.AppliedAt = rec.appliedAt
			status.RecordedChecksum = rec.checksum
		}
		out = append(out, status)
	}
	return out, nil
}

// VerifySchemaVersionConsistency ties the ledger to reality. It returns a
// non-nil error (never a silent pass) when:
//   - the schema_migrations table is missing / no version is recorded,
//   - a recorded version is not in the registry,
//   - a recorded name or checksum no longer matches the registry (tampering),
//   - applied versions are not a contiguous prefix of the registry,
//   - the ACTUAL physical schema disagrees with the ledger (e.g. the
//     top_ups.user_id FK is present but V1 is not recorded, or missing while
//     V1 is recorded, or the V2 index state does not match the V2 record).
func VerifySchemaVersionConsistency(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("schema consistency: nil db")
	}
	if !hasSchemaMigrationsTable(db) {
		return fmt.Errorf("schema consistency: %s table missing — no migration applied; run MigrateSchemaUp", schemaMigrationsTable)
	}
	records, err := appliedVersions(db)
	if err != nil {
		return fmt.Errorf("schema consistency: read ledger: %w", err)
	}
	sorted := sortedMigrations(schemaRegistry)

	// 1) every recorded version must exist in the registry with matching name +
	//    checksum (tamper detection).
	for v, rec := range records {
		m := findMigration(sorted, v)
		if m == nil {
			return fmt.Errorf("schema consistency: recorded V%d is not in the registry", v)
		}
		if rec.name != m.Name {
			return fmt.Errorf("schema consistency: V%d recorded name %q != registry %q", v, rec.name, m.Name)
		}
		if rec.checksum != m.Checksum {
			return fmt.Errorf("schema consistency: V%d checksum mismatch (recorded %q, registry %q)", v, rec.checksum, m.Checksum)
		}
	}
	// 2) applied versions must be a contiguous prefix {1..k}.
	k := len(records)
	if k > len(sorted) {
		return fmt.Errorf("schema consistency: %d versions recorded but registry only has %d", k, len(sorted))
	}
	for v := 1; v <= k; v++ {
		if _, ok := records[v]; !ok {
			return fmt.Errorf("schema consistency: gap — V%d missing while V%d is recorded", v, k)
		}
	}

	// 3) ACTUAL physical schema must match the ledger.
	fkPresent, err := topUpUserFKPresent(db)
	if err != nil {
		return fmt.Errorf("schema consistency: inspect top_ups FK: %w", err)
	}
	_, v1Recorded := records[1]
	if v1Recorded != fkPresent {
		if v1Recorded {
			return fmt.Errorf("schema consistency: V1 is recorded but top_ups.user_id -> users.id FK is MISSING from the physical schema")
		}
		return fmt.Errorf("schema consistency: top_ups.user_id FK exists physically but V1 is NOT recorded (schema drift)")
	}

	idxPresent, err := topUpStatusIndexPresent(db)
	if err != nil {
		return fmt.Errorf("schema consistency: inspect V2 index: %w", err)
	}
	_, v2Recorded := records[2]
	if v2Recorded != idxPresent {
		if v2Recorded {
			return fmt.Errorf("schema consistency: V2 is recorded but index %s is MISSING", V2TopUpUserStatusIndex)
		}
		return fmt.Errorf("schema consistency: index %s exists but V2 is NOT recorded (schema drift)", V2TopUpUserStatusIndex)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Migration engine (registry parameterised so tests can inject a failing Up
// without corrupting the real registry).
// ---------------------------------------------------------------------------

func migrateSchemaUp(db *gorm.DB, registry []SchemaMigration) error {
	if db == nil {
		return fmt.Errorf("schema migration up: nil db")
	}
	if err := validateRegistry(registry); err != nil {
		return err
	}
	if err := ensureSchemaMigrationsTable(db); err != nil {
		return fmt.Errorf("schema migration up: ensure ledger: %w", err)
	}
	applied, err := appliedVersions(db)
	if err != nil {
		return err
	}
	for _, m := range sortedMigrations(registry) {
		if _, ok := applied[m.Version]; ok {
			continue // already applied — idempotent
		}
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := m.Up(tx); err != nil {
				return err
			}
			// Record ONLY after a successful Up, in the same transaction.
			return tx.Exec(
				fmt.Sprintf("INSERT INTO %s (version, name, applied_at, checksum) VALUES (?, ?, ?, ?)", schemaMigrationsTable),
				m.Version, m.Name, common.GetTimestamp(), m.Checksum).Error
		})
		if err != nil {
			return fmt.Errorf("schema migration V%d (%s) failed and was rolled back: %w", m.Version, m.Name, err)
		}
	}
	return nil
}

func migrateSchemaDown(db *gorm.DB, targetVersion int, registry []SchemaMigration) error {
	if db == nil {
		return fmt.Errorf("schema migration down: nil db")
	}
	if targetVersion < 0 {
		return fmt.Errorf("schema migration down: invalid target version %d", targetVersion)
	}
	if err := validateRegistry(registry); err != nil {
		return err
	}
	if err := ensureSchemaMigrationsTable(db); err != nil {
		return err
	}
	applied, err := appliedVersions(db)
	if err != nil {
		return err
	}
	sorted := sortedMigrations(registry)

	// Collect the versions to roll back (descending), then PRE-CHECK for any
	// irreversible migration so we never perform a partial rollback.
	var toRollback []SchemaMigration
	for i := len(sorted) - 1; i >= 0; i-- {
		m := sorted[i]
		if m.Version <= targetVersion {
			break
		}
		if _, ok := applied[m.Version]; !ok {
			continue
		}
		toRollback = append(toRollback, m)
	}
	for _, m := range toRollback {
		if !m.Reversible || m.Down == nil {
			return fmt.Errorf("schema migration V%d (%s) is irreversible; refusing to roll back to %d (no changes applied)", m.Version, m.Name, targetVersion)
		}
	}
	for _, m := range toRollback {
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := m.Down(tx); err != nil {
				return err
			}
			return tx.Exec(
				fmt.Sprintf("DELETE FROM %s WHERE version = ?", schemaMigrationsTable),
				m.Version).Error
		})
		if err != nil {
			return fmt.Errorf("schema migration down V%d (%s) failed and was rolled back: %w", m.Version, m.Name, err)
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Ledger helpers
// ---------------------------------------------------------------------------

type appliedMigration struct {
	name      string
	checksum  string
	appliedAt int64
}

func ensureSchemaMigrationsTable(db *gorm.DB) error {
	return db.Exec(fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (version INTEGER PRIMARY KEY, name TEXT NOT NULL, applied_at INTEGER NOT NULL, checksum TEXT NOT NULL)",
		schemaMigrationsTable)).Error
}

func hasSchemaMigrationsTable(db *gorm.DB) bool {
	return db.Migrator().HasTable(schemaMigrationsTable)
}

func appliedVersions(db *gorm.DB) (map[int]appliedMigration, error) {
	out := make(map[int]appliedMigration)
	if db == nil || !hasSchemaMigrationsTable(db) {
		return out, nil
	}
	var rows []struct {
		Version   int    `gorm:"column:version"`
		Name      string `gorm:"column:name"`
		AppliedAt int64  `gorm:"column:applied_at"`
		Checksum  string `gorm:"column:checksum"`
	}
	if err := db.Raw(fmt.Sprintf("SELECT version, name, applied_at, checksum FROM %s", schemaMigrationsTable)).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.Version] = appliedMigration{name: r.Name, checksum: r.Checksum, appliedAt: r.AppliedAt}
	}
	return out, nil
}

func sortedMigrations(registry []SchemaMigration) []SchemaMigration {
	out := append([]SchemaMigration(nil), registry...)
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out
}

func findMigration(sorted []SchemaMigration, version int) *SchemaMigration {
	for i := range sorted {
		if sorted[i].Version == version {
			return &sorted[i]
		}
	}
	return nil
}

func validateRegistry(registry []SchemaMigration) error {
	sorted := sortedMigrations(registry)
	for i, m := range sorted {
		if m.Version != i+1 {
			return fmt.Errorf("invalid migration registry: expected contiguous V%d at position %d, got V%d", i+1, i+1, m.Version)
		}
		if m.Checksum == "" {
			return fmt.Errorf("invalid migration registry: V%d has an empty checksum", m.Version)
		}
		if m.Up == nil {
			return fmt.Errorf("invalid migration registry: V%d has a nil Up", m.Version)
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Physical-schema probes (dialect aware, fail closed on unknown dialects)
// ---------------------------------------------------------------------------

// topUpUserFKPresent reports whether top_ups has a real FK from user_id to
// users.id.
func topUpUserFKPresent(db *gorm.DB) (bool, error) {
	switch n := dialectName(db); n {
	case "sqlite":
		var fks []struct {
			Table string `gorm:"column:table"`
			From  string `gorm:"column:from"`
			To    string `gorm:"column:to"`
		}
		if err := db.Raw("PRAGMA foreign_key_list(top_ups)").Scan(&fks).Error; err != nil {
			return false, err
		}
		for _, f := range fks {
			if strings.EqualFold(f.Table, "users") && strings.EqualFold(f.From, "user_id") {
				return true, nil
			}
		}
		return false, nil
	case "mysql":
		var count int64
		err := db.Raw("SELECT COUNT(*) FROM information_schema.REFERENTIAL_CONSTRAINTS WHERE CONSTRAINT_SCHEMA = DATABASE() AND TABLE_NAME = 'top_ups' AND CONSTRAINT_NAME = ?", fkTopUpsUser).Scan(&count).Error
		return count > 0, err
	case "postgres":
		var count int64
		err := db.Raw("SELECT COUNT(*) FROM pg_constraint WHERE conname = ? AND conrelid = 'top_ups'::regclass", fkTopUpsUser).Scan(&count).Error
		return count > 0, err
	default:
		return false, fmt.Errorf("unsupported dialect %q for FK inspection (fail closed)", n)
	}
}

func topUpStatusIndexPresent(db *gorm.DB) (bool, error) {
	switch n := dialectName(db); n {
	case "sqlite":
		var count int64
		err := db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?", V2TopUpUserStatusIndex).Scan(&count).Error
		return count > 0, err
	case "mysql":
		var count int64
		err := db.Raw("SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'top_ups' AND INDEX_NAME = ?", V2TopUpUserStatusIndex).Scan(&count).Error
		return count > 0, err
	case "postgres":
		var count int64
		err := db.Raw("SELECT COUNT(*) FROM pg_indexes WHERE tablename = 'top_ups' AND indexname = ?", V2TopUpUserStatusIndex).Scan(&count).Error
		return count > 0, err
	default:
		return false, fmt.Errorf("unsupported dialect %q for index inspection (fail closed)", n)
	}
}

// ---------------------------------------------------------------------------
// V1 — real FK: top_ups.user_id -> users.id
// ON DELETE RESTRICT (users are soft-deleted), ON UPDATE CASCADE.
// ---------------------------------------------------------------------------

func migrateV1AddTopUpUserFK(db *gorm.DB) error {
	switch n := dialectName(db); n {
	case "sqlite":
		return addTopUpUserFKSQLite(db)
	case "mysql", "postgres":
		if !db.Migrator().HasTable("top_ups") || !db.Migrator().HasTable("users") {
			return fmt.Errorf("V1: top_ups and users must exist before adding an FK")
		}
		return db.Exec(
			"ALTER TABLE top_ups ADD CONSTRAINT " + fkTopUpsUser +
				" FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT ON UPDATE CASCADE").Error
	default:
		return fmt.Errorf("V1: unsupported dialect %q; refusing to silently skip the foreign-key migration (fail closed)", n)
	}
}

// addTopUpUserFKSQLite rebuilds top_ups with the FK constraint. SQLite cannot
// ALTER TABLE ADD CONSTRAINT, so the standard transactional rebuild is used:
// back up rows, drop the old table, recreate it with the FK, copy rows back,
// recreate indexes. Pre-existing orphan rows are REPORTED and cause a FAIL
// CLOSED error — no user data is ever deleted to make the migration "pass".
func addTopUpUserFKSQLite(tx *gorm.DB) error {
	if !tx.Migrator().HasTable("top_ups") || !tx.Migrator().HasTable("users") {
		return fmt.Errorf("V1(SQLite): top_ups and users must exist before adding an FK")
	}
	// Idempotent guard: never rebuild twice.
	present, err := topUpUserFKPresent(tx)
	if err != nil {
		return err
	}
	if present {
		return nil
	}

	// Report orphan rows and fail closed. The LEFT JOIN catches user_id values
	// with no parent users row; a soft-deleted user still has a physical row, so
	// it is correctly NOT considered an orphan.
	var orphanCount int64
	if err := tx.Raw(
		"SELECT COUNT(*) FROM top_ups t LEFT JOIN users u ON t.user_id = u.id WHERE u.id IS NULL").
		Scan(&orphanCount).Error; err != nil {
		return fmt.Errorf("V1(SQLite): orphan scan failed: %w", err)
	}
	if orphanCount > 0 {
		var sample []int
		_ = tx.Raw(
			"SELECT DISTINCT t.user_id FROM top_ups t LEFT JOIN users u ON t.user_id = u.id WHERE u.id IS NULL LIMIT 5").
			Scan(&sample).Error
		return fmt.Errorf("V1(SQLite): FAIL CLOSED — %d top_up row(s) reference a non-existent users.id (sample user_id=%v); "+
			"refusing to rebuild so no data is deleted. Repair/quarantine these rows manually, then retry", orphanCount, sample)
	}

	// Capture the exact table DDL and explicit indexes before dropping.
	var createSQL string
	if err := tx.Raw("SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'top_ups'").Scan(&createSQL).Error; err != nil {
		return err
	}
	if strings.TrimSpace(createSQL) == "" {
		return fmt.Errorf("V1(SQLite): could not read top_ups DDL")
	}
	var indexSQLs []string
	if err := tx.Raw("SELECT sql FROM sqlite_master WHERE type = 'index' AND tbl_name = 'top_ups' AND sql IS NOT NULL").Scan(&indexSQLs).Error; err != nil {
		return err
	}

	// Inject the FK as a table-level constraint before the closing parenthesis,
	// keeping every original column/primary key/type/default verbatim.
	closeIdx := strings.LastIndex(createSQL, ")")
	if closeIdx < 0 {
		return fmt.Errorf("V1(SQLite): malformed top_ups DDL (no closing parenthesis)")
	}
	fkClause := ", CONSTRAINT " + fkTopUpsUser +
		" FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT ON UPDATE CASCADE"
	newCreateSQL := createSQL[:closeIdx] + fkClause + createSQL[closeIdx:]

	const backupTable = "top_ups__v1_backup"
	if err := tx.Exec("CREATE TABLE `" + backupTable + "` AS SELECT * FROM `top_ups`").Error; err != nil {
		return fmt.Errorf("V1(SQLite): backing up rows failed: %w", err)
	}
	if err := tx.Exec("DROP TABLE `top_ups`").Error; err != nil {
		return fmt.Errorf("V1(SQLite): dropping old top_ups failed: %w", err)
	}
	if err := tx.Exec(newCreateSQL).Error; err != nil {
		return fmt.Errorf("V1(SQLite): recreating top_ups with FK failed: %w", err)
	}
	// With foreign_keys=ON on the connection this INSERT also re-validates every
	// row against users.id — a second, engine-level fail-closed barrier.
	if err := tx.Exec("INSERT INTO `top_ups` SELECT * FROM `" + backupTable + "`").Error; err != nil {
		return fmt.Errorf("V1(SQLite): restoring rows failed (an orphan user_id would be rejected here): %w", err)
	}
	if err := tx.Exec("DROP TABLE `" + backupTable + "`").Error; err != nil {
		return err
	}
	// The saved index DDL references the table name `top_ups`, which exists again.
	for _, idx := range indexSQLs {
		if err := tx.Exec(idx).Error; err != nil {
			return fmt.Errorf("V1(SQLite): recreating index failed: %w", err)
		}
	}
	// Final engine-level integrity check on the rebuilt table.
	var violations []struct {
		Table string `gorm:"column:table"`
	}
	if err := tx.Raw("PRAGMA foreign_key_check(top_ups)").Scan(&violations).Error; err != nil {
		return fmt.Errorf("V1(SQLite): foreign_key_check failed: %w", err)
	}
	if len(violations) > 0 {
		return fmt.Errorf("V1(SQLite): foreign_key_check reported %d violation(s) after rebuild", len(violations))
	}
	return nil
}

// ---------------------------------------------------------------------------
// V2 — genuinely reversible, idempotent index upgrade
// ---------------------------------------------------------------------------

func migrateV2CreateIndex(db *gorm.DB) error {
	switch n := dialectName(db); n {
	case "sqlite", "postgres":
		return db.Exec("CREATE INDEX IF NOT EXISTS " + V2TopUpUserStatusIndex + " ON top_ups(user_id, status)").Error
	case "mysql":
		var count int64
		if err := db.Raw("SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'top_ups' AND INDEX_NAME = ?", V2TopUpUserStatusIndex).Scan(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		return db.Exec("CREATE INDEX " + V2TopUpUserStatusIndex + " ON top_ups(user_id, status(64))").Error
	default:
		return fmt.Errorf("V2: unsupported dialect %q (fail closed)", n)
	}
}

func migrateV2DropIndex(db *gorm.DB) error {
	switch n := dialectName(db); n {
	case "sqlite", "postgres":
		return db.Exec("DROP INDEX IF EXISTS " + V2TopUpUserStatusIndex).Error
	case "mysql":
		var count int64
		if err := db.Raw("SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'top_ups' AND INDEX_NAME = ?", V2TopUpUserStatusIndex).Scan(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return nil
		}
		return db.Exec("DROP INDEX " + V2TopUpUserStatusIndex + " ON top_ups").Error
	default:
		return fmt.Errorf("V2 down: unsupported dialect %q (fail closed)", n)
	}
}

// bailianEntryDimIndexColumns reports the column list of the existing
// idx_bailian_entry_dim index, or nil when it is absent. Used by V3 to decide
// whether the legacy global-unique index must be replaced.
func bailianEntryDimIndexColumns(db *gorm.DB) []string {
	type idxRow struct {
		Name string
	}
	var rows []idxRow
	switch n := dialectName(db); n {
	case "sqlite":
		if err := db.Raw("SELECT name FROM pragma_index_info('" + V3BailianEntryDimIndex + "')").Scan(&rows).Error; err != nil {
			return nil
		}
	case "postgres":
		if err := db.Raw("SELECT a.attname AS name FROM pg_index i JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey) WHERE i.indexrelid = to_regclass(?)", V3BailianEntryDimIndex).Scan(&rows).Error; err != nil {
			return nil
		}
	case "mysql":
		if err := db.Raw("SELECT COLUMN_NAME AS name FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'bailian_price_entry' AND INDEX_NAME = ? ORDER BY SEQ_IN_INDEX", V3BailianEntryDimIndex).Scan(&rows).Error; err != nil {
			return nil
		}
	default:
		return nil
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Name)
	}
	return out
}

// migrateV3BailianEntryDimIndex replaces the legacy global-unique
// DimensionKey index with the composite (spec_id, dimension_key) unique index.
// Idempotent: when the index is already composite it does nothing.
func migrateV3BailianEntryDimIndex(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&BailianPriceEntry{}) {
		return nil
	}
	cols := bailianEntryDimIndexColumns(db)
	if len(cols) == 2 && cols[0] == "spec_id" && cols[1] == "dimension_key" {
		return nil // already migrated
	}
	// Drop whatever legacy shape exists (global-unique or missing) then create
	// the composite index. DROP INDEX IF EXISTS is supported on every dialect.
	if err := db.Exec("DROP INDEX IF EXISTS " + V3BailianEntryDimIndex).Error; err != nil {
		return err
	}
	switch n := dialectName(db); n {
	case "sqlite", "postgres":
		return db.Exec("CREATE UNIQUE INDEX " + V3BailianEntryDimIndex + " ON bailian_price_entry(spec_id, dimension_key)").Error
	case "mysql":
		return db.Exec("CREATE UNIQUE INDEX " + V3BailianEntryDimIndex + " ON bailian_price_entry(spec_id, dimension_key(160))").Error
	default:
		return fmt.Errorf("V3: unsupported dialect %q (fail closed)", n)
	}
}

func migrateV3DropBailianEntryDimIndex(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	return db.Exec("DROP INDEX IF EXISTS " + V3BailianEntryDimIndex).Error
}

// bailianSnapshotScopedTable describes one mirror table whose primary key must
// become (snapshot_id, id).
type bailianSnapshotScopedTable struct {
	Table string
	Model interface{}
	// LegacyModel is the pre-V4 shape (single-column key) used only by the
	// reversible Down path, which collapses history to the newest snapshot.
	LegacyModel interface{}
	// SnapshotExpr is a SQL expression producing the snapshot_id of an old row
	// aliased "o". Parents are migrated before children so the subquery can read
	// an already-migrated parent table.
	SnapshotExpr string
	// Columns is the explicit column list in the NEW table's order. The first
	// entry is always snapshot_id and is filled from SnapshotExpr; every other
	// entry is copied verbatim from the staged old row.
	Columns []string
	// LegacyColumns is the column list of the pre-V4 table (no snapshot_id for
	// child tables; spec and raw_cell already carried it).
	LegacyColumns []string
}

// bailianSnapshotScopedTables returns the six mirror tables in dependency
// order (spec before entry before component) so the snapshot_id backfill can
// follow the existing spec lineage.
func bailianSnapshotScopedTables() []bailianSnapshotScopedTable {
	return []bailianSnapshotScopedTable{
		{
			Table:        "bailian_price_spec",
			Model:        &BailianPriceSpec{},
			LegacyModel:  &legacyBailianPriceSpec{},
			SnapshotExpr: "COALESCE(NULLIF(o.snapshot_id,''), 'legacy')",
			Columns: []string{
				"snapshot_id", "spec_id", "model_id", "alias_of", "region",
				"deployment_scope", "category", "source_url", "fetched_at",
				"fingerprint", "unit_set",
			},
			LegacyColumns: []string{
				"spec_id", "snapshot_id", "model_id", "alias_of", "region",
				"deployment_scope", "category", "source_url", "fetched_at",
				"fingerprint", "unit_set",
			},
		},
		{
			Table:       "bailian_price_entry",
			Model:       &BailianPriceEntry{},
			LegacyModel: &legacyBailianPriceEntry{},
			SnapshotExpr: "COALESCE((SELECT s.snapshot_id FROM bailian_price_spec s " +
				"WHERE s.spec_id = o.spec_id ORDER BY s.snapshot_id DESC LIMIT 1), 'legacy')",
			Columns: []string{
				"snapshot_id", "entry_id", "spec_id", "dimension_key",
				"path_region", "path_scope", "path_mode", "path_tier",
				"path_modality", "path_output_mod", "path_output_spec",
				"path_translation", "path_charge_type", "path_asset_type",
				"path_window", "path_call", "path_cache", "path_prompt_ext",
				"billing_unit", "credit_rate", "rounding", "duration_rule",
				"cell_state", "cell_reference", "display_note", "raw_cell_id",
			},
			LegacyColumns: []string{
				"entry_id", "spec_id", "dimension_key",
				"path_region", "path_scope", "path_mode", "path_tier",
				"path_modality", "path_output_mod", "path_output_spec",
				"path_translation", "path_charge_type", "path_asset_type",
				"path_window", "path_call", "path_cache", "path_prompt_ext",
				"billing_unit", "credit_rate", "rounding", "duration_rule",
				"cell_state", "cell_reference", "display_note", "raw_cell_id",
			},
		},
		{
			Table:       "bailian_price_component",
			Model:       &BailianPriceComponent{},
			LegacyModel: &legacyBailianPriceComponent{},
			SnapshotExpr: "COALESCE((SELECT e.snapshot_id FROM bailian_price_entry e " +
				"WHERE e.entry_id = o.entry_id ORDER BY e.snapshot_id DESC LIMIT 1), 'legacy')",
			Columns: []string{
				"snapshot_id", "component_id", "entry_id", "item_key", "amount",
				"currency", "unit", "cond_kind", "cond_field", "cond_op",
				"cond_value", "billing_timing",
			},
			LegacyColumns: []string{
				"component_id", "entry_id", "item_key", "amount",
				"currency", "unit", "cond_kind", "cond_field", "cond_op",
				"cond_value", "billing_timing",
			},
		},
		{
			Table:       "bailian_free_quota",
			Model:       &BailianFreeQuota{},
			LegacyModel: &legacyBailianFreeQuota{},
			SnapshotExpr: "COALESCE((SELECT s.snapshot_id FROM bailian_price_spec s " +
				"WHERE s.spec_id = o.spec_id ORDER BY s.snapshot_id DESC LIMIT 1), 'legacy')",
			Columns: []string{
				"snapshot_id", "quota_id", "spec_id", "quantity", "unit", "scope",
				"reset_cycle", "validity_days", "grant_schedule", "effective_from",
				"shared_io",
			},
			LegacyColumns: []string{
				"quota_id", "spec_id", "quantity", "unit", "scope",
				"reset_cycle", "validity_days", "grant_schedule", "effective_from",
				"shared_io",
			},
		},
		{
			Table:       "bailian_rule_set",
			Model:       &BailianRuleSet{},
			LegacyModel: &legacyBailianRuleSet{},
			SnapshotExpr: "COALESCE((SELECT s.snapshot_id FROM bailian_price_spec s " +
				"WHERE s.spec_id = o.spec_id ORDER BY s.snapshot_id DESC LIMIT 1), 'legacy')",
			Columns: []string{
				"snapshot_id", "rule_id", "spec_id", "rule_name", "rule_params",
			},
			LegacyColumns: []string{
				"rule_id", "spec_id", "rule_name", "rule_params",
			},
		},
		{
			Table:        "bailian_raw_cell",
			Model:        &BailianRawCell{},
			LegacyModel:  &legacyBailianRawCell{},
			SnapshotExpr: "COALESCE(NULLIF(o.snapshot_id,''), 'legacy')",
			Columns: []string{
				"snapshot_id", "raw_cell_id", "section_heading", "table_heading",
				"logical_col", "physical_td_index", "inherited_from", "raw_text",
			},
			LegacyColumns: []string{
				"raw_cell_id", "snapshot_id", "section_heading", "table_heading",
				"logical_col", "physical_td_index", "inherited_from", "raw_text",
			},
		},
	}
}

// migrateV4BailianSnapshotScopedPK rebuilds each mirror table with the
// composite (snapshot_id, id) primary key and backfills snapshot_id from the
// existing spec lineage. Idempotent: it does nothing once the key is composite.
func migrateV4BailianSnapshotScopedPK(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&BailianPriceEntry{}) {
		return nil
	}
	if bailianPrimaryKeyHasSnapshot(db, "bailian_price_entry") {
		return nil // already migrated
	}
	for _, t := range bailianSnapshotScopedTables() {
		if !db.Migrator().HasTable(t.Table) {
			continue
		}
		if err := migrateBailianTableScopedPK(db, t); err != nil {
			return err
		}
	}
	return nil
}

// migrateBailianTableScopedPK stages the old rows, drops the legacy table (so
// its single-column primary key and legacy indexes cannot collide with the
// recreated ones), lets AutoMigrate build the snapshot-scoped table, then
// copies the staged rows back with snapshot_id backfilled.
func migrateBailianTableScopedPK(db *gorm.DB, t bailianSnapshotScopedTable) error {
	stage := t.Table + "_v4_stage"
	if db.Migrator().HasTable(stage) {
		if err := db.Migrator().DropTable(stage); err != nil {
			return fmt.Errorf("V4 %s: drop stale stage table: %w", t.Table, err)
		}
	}
	if err := db.Exec("CREATE TABLE " + stage + " AS SELECT * FROM " + t.Table).Error; err != nil {
		return fmt.Errorf("V4 %s: stage rows: %w", t.Table, err)
	}
	if err := db.Migrator().DropTable(t.Table); err != nil {
		return fmt.Errorf("V4 %s: drop legacy table: %w", t.Table, err)
	}
	if err := db.AutoMigrate(t.Model); err != nil {
		return fmt.Errorf("V4 %s: create snapshot-scoped table: %w", t.Table, err)
	}
	selects := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		if i == 0 {
			selects[i] = t.SnapshotExpr
			continue
		}
		selects[i] = "o." + c
	}
	insert := fmt.Sprintf("INSERT INTO %s (%s) SELECT %s FROM %s o",
		t.Table, strings.Join(t.Columns, ", "), strings.Join(selects, ", "), stage)
	if err := db.Exec(insert).Error; err != nil {
		return fmt.Errorf("V4 %s: backfill snapshot_id: %w", t.Table, err)
	}
	if err := db.Migrator().DropTable(stage); err != nil {
		return fmt.Errorf("V4 %s: drop stage table: %w", t.Table, err)
	}
	return nil
}

// migrateV4DropBailianSnapshotScopedPK restores the pre-V4 single-column
// primary keys. It is intentionally lossy: the legacy key cannot hold more
// than one row per ID, so each ID collapses to its newest published snapshot
// (falling back to the highest snapshot id when nothing is published yet).
func migrateV4DropBailianSnapshotScopedPK(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&BailianPriceEntry{}) {
		return nil
	}
	if !bailianPrimaryKeyHasSnapshot(db, "bailian_price_entry") {
		return nil // already single-key
	}
	var keep string
	if db.Migrator().HasTable(&BailianSnapshot{}) {
		_ = db.Raw("SELECT snapshot_id FROM bailian_snapshot WHERE published = ? ORDER BY fetched_at DESC LIMIT 1", true).Scan(&keep).Error
	}
	if keep == "" {
		_ = db.Raw("SELECT COALESCE(MAX(snapshot_id), '') FROM bailian_price_entry").Scan(&keep).Error
	}
	for _, t := range bailianSnapshotScopedTables() {
		if !db.Migrator().HasTable(t.Table) {
			continue
		}
		if err := migrateBailianTableSinglePK(db, t, keep); err != nil {
			return err
		}
	}
	return nil
}

// migrateBailianTableSinglePK collapses one mirror table back to its pre-V4
// shape, keeping only the rows of keepSnapshot.
func migrateBailianTableSinglePK(db *gorm.DB, t bailianSnapshotScopedTable, keepSnapshot string) error {
	stage := t.Table + "_v4_down_stage"
	if db.Migrator().HasTable(stage) {
		if err := db.Migrator().DropTable(stage); err != nil {
			return fmt.Errorf("V4 down %s: drop stale stage table: %w", t.Table, err)
		}
	}
	q := "CREATE TABLE " + stage + " AS SELECT * FROM " + t.Table
	args := []interface{}{}
	if keepSnapshot != "" {
		q += " WHERE snapshot_id = ?"
		args = append(args, keepSnapshot)
	}
	if err := db.Exec(q, args...).Error; err != nil {
		return fmt.Errorf("V4 down %s: stage rows: %w", t.Table, err)
	}
	if err := db.Migrator().DropTable(t.Table); err != nil {
		return fmt.Errorf("V4 down %s: drop scoped table: %w", t.Table, err)
	}
	if err := db.AutoMigrate(t.LegacyModel); err != nil {
		return fmt.Errorf("V4 down %s: recreate legacy table: %w", t.Table, err)
	}
	cols := strings.Join(t.LegacyColumns, ", ")
	insert := fmt.Sprintf("INSERT INTO %s (%s) SELECT %s FROM %s o", t.Table, cols, cols, stage)
	if err := db.Exec(insert).Error; err != nil {
		return fmt.Errorf("V4 down %s: copy rows: %w", t.Table, err)
	}
	if err := db.Migrator().DropTable(stage); err != nil {
		return fmt.Errorf("V4 down %s: drop stage table: %w", t.Table, err)
	}
	return nil
}

// bailianPrimaryKeyHasSnapshot reports whether the table's primary key already
// includes snapshot_id (i.e. V4 has been applied to it).
func bailianPrimaryKeyHasSnapshot(db *gorm.DB, table string) bool {
	for _, col := range bailianTablePrimaryKeyColumns(db, table) {
		if col == "snapshot_id" {
			return true
		}
	}
	return false
}

// bailianTablePrimaryKeyColumns lists the primary key columns of table in key
// order across all three supported dialects.
func bailianTablePrimaryKeyColumns(db *gorm.DB, table string) []string {
	type pkRow struct {
		Name string
	}
	var rows []pkRow
	switch n := dialectName(db); n {
	case "sqlite":
		if err := db.Raw("SELECT name FROM pragma_table_info('" + table + "') WHERE pk > 0 ORDER BY pk").Scan(&rows).Error; err != nil {
			return nil
		}
	case "postgres":
		if err := db.Raw(`SELECT a.attname AS name FROM pg_index i
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = to_regclass(?) AND i.indisprimary
			ORDER BY array_position(i.indkey, a.attnum)`, table).Scan(&rows).Error; err != nil {
			return nil
		}
	case "mysql":
		if err := db.Raw(`SELECT COLUMN_NAME AS name FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_KEY = 'PRI'
			ORDER BY ORDINAL_POSITION`, table).Scan(&rows).Error; err != nil {
			return nil
		}
	default:
		return nil
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Name)
	}
	return out
}

// LatestSchemaVersion is the highest version in the registry. Exported for
// callers/tests that need to assert "everything is applied" without importing
// the private registry.
func LatestSchemaVersion() int {
	return len(schemaRegistry)
}

// ---------------------------------------------------------------------------
// Pre-V4 mirror table shapes. These exist ONLY so the V4 Down path can rebuild
// the legacy single-column primary keys with GORM (dialect-portable DDL).
// They are never registered in AutoMigrate and never used at runtime.
// ---------------------------------------------------------------------------

type legacyBailianPriceSpec struct {
	SpecID          string `gorm:"primaryKey;size:64"`
	SnapshotID      string `gorm:"size:64;index:idx_bailian_spec_snapshot"`
	ModelID         string `gorm:"size:128;index:idx_bailian_spec_model;not null"`
	AliasOf         string `gorm:"size:128"`
	Region          string `gorm:"size:32;not null"`
	DeploymentScope string `gorm:"size:64;not null"`
	Category        string `gorm:"size:128"`
	SourceURL       string `gorm:"size:512"`
	FetchedAt       int64
	Fingerprint     string `gorm:"size:64;index:idx_bailian_spec_fp"`
	UnitSet         string `gorm:"size:512"`
}

func (legacyBailianPriceSpec) TableName() string { return "bailian_price_spec" }

type legacyBailianPriceEntry struct {
	EntryID         string `gorm:"primaryKey;size:64"`
	SpecID          string `gorm:"size:64;index:idx_bailian_entry_spec;uniqueIndex:idx_bailian_entry_dim,priority:1;not null"`
	DimensionKey    string `gorm:"size:160;uniqueIndex:idx_bailian_entry_dim,priority:2;not null"`
	PathRegion      string `gorm:"size:32;not null"`
	PathScope       string `gorm:"size:64;not null"`
	PathMode        string `gorm:"size:32;not null"`
	PathTier        string `gorm:"size:64;not null"`
	PathModality    string `gorm:"size:64;not null"`
	PathOutputMod   string `gorm:"size:32;not null"`
	PathOutputSpec  string `gorm:"size:64;not null"`
	PathTranslation string `gorm:"size:64;not null"`
	PathChargeType  string `gorm:"size:32;not null"`
	PathAssetType   string `gorm:"size:64;not null"`
	PathWindow      string `gorm:"size:16;not null"`
	PathCall        string `gorm:"size:16;not null"`
	PathCache       string `gorm:"size:32;not null"`
	PathPromptExt   string `gorm:"size:16;not null"`
	BillingUnit     string `gorm:"size:32;not null"`
	CreditRate      string `gorm:"size:40"`
	Rounding        string `gorm:"size:16"`
	DurationRule    string `gorm:"size:256"`
	CellState       string `gorm:"size:24;not null"`
	CellReference   string `gorm:"size:128"`
	DisplayNote     string `gorm:"size:256"`
	RawCellID       string `gorm:"size:64;index:idx_bailian_entry_raw"`
}

func (legacyBailianPriceEntry) TableName() string { return "bailian_price_entry" }

type legacyBailianPriceComponent struct {
	ComponentID   string `gorm:"primaryKey;size:64"`
	EntryID       string `gorm:"size:64;index:idx_bailian_comp_entry;not null"`
	ItemKey       string `gorm:"size:48;not null"`
	Amount        string `gorm:"size:40;not null"`
	Currency      string `gorm:"size:8;not null;default:CNY"`
	Unit          string `gorm:"size:48;not null"`
	CondKind      string `gorm:"size:16"`
	CondField     string `gorm:"size:48"`
	CondOp        string `gorm:"size:8"`
	CondValue     string `gorm:"size:64"`
	BillingTiming string `gorm:"size:64"`
}

func (legacyBailianPriceComponent) TableName() string { return "bailian_price_component" }

type legacyBailianFreeQuota struct {
	QuotaID       string `gorm:"primaryKey;size:64"`
	SpecID        string `gorm:"size:64;index:idx_bailian_quota_spec;not null"`
	Quantity      string `gorm:"size:40;not null"`
	Unit          string `gorm:"size:32;not null"`
	Scope         string `gorm:"size:64"`
	ResetCycle    string `gorm:"size:32"`
	ValidityDays  int
	GrantSchedule string `gorm:"size:128"`
	EffectiveFrom string `gorm:"size:128"`
	SharedIO      bool
}

func (legacyBailianFreeQuota) TableName() string { return "bailian_free_quota" }

type legacyBailianRuleSet struct {
	RuleID     string `gorm:"primaryKey;size:64"`
	SpecID     string `gorm:"size:64;index:idx_bailian_rule_spec;not null"`
	RuleName   string `gorm:"size:64;not null"`
	RuleParams string `gorm:"size:1024"`
}

func (legacyBailianRuleSet) TableName() string { return "bailian_rule_set" }

type legacyBailianRawCell struct {
	RawCellID       string `gorm:"primaryKey;size:64"`
	SnapshotID      string `gorm:"size:64;index:idx_bailian_raw_snapshot"`
	SectionHeading  string `gorm:"size:256"`
	TableHeading    string `gorm:"size:512"`
	LogicalCol      int
	PhysicalTdIndex int
	InheritedFrom   string `gorm:"size:64"`
	RawText         string `gorm:"type:text"`
}

func (legacyBailianRawCell) TableName() string { return "bailian_raw_cell" }

// channelSettingSharedTables lists the per-channel configuration tables that
// both channel pages key by the bare channel id. Only configuration is
// remapped: runtime rows (logs, tasks, abilities, quota data) belong to the
// relay page alone and must never be rewritten by a settings rebase.
var channelSettingSharedTables = []string{
	"channel_model_pricing",
	"channel_pricing_history",
	"channel_pricing_review",
	"channel_sync_states",
	"price_update_runs",
	"pricing_release",
	"purchase_cost_audits",
	"bailian_billing_source",
	"upstream_billing_invoices",
	"pricing_comparison_shadow_diffs",
}

// migrateV5ChannelSettingIDNamespace rebases every Channel Settings row that
// still sits inside the relay id range into the isolated range and carries the
// per-channel configuration rows with it. It is idempotent: rows already above
// the base are left untouched, so a second run is a no-op.
func migrateV5ChannelSettingIDNamespace(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if !db.Migrator().HasTable("channel_settings") {
		return nil
	}
	var ids []int
	if err := db.Table("channel_settings").
		Where("id <= ?", legacyChannelSettingIDBaseV5).
		Order("id asc").
		Pluck("id", &ids).Error; err != nil {
		return err
	}
	for _, oldID := range ids {
		newID := oldID + legacyChannelSettingIDBaseV5
		// Rebasing a primary key is not expressible through the ORM update
		// builder, so issue the statement directly. The target id is unique by
		// construction: no settings row can already own the rebased value.
		if err := db.Exec("UPDATE channel_settings SET id = ? WHERE id = ?", newID, oldID).Error; err != nil {
			return err
		}
		for _, table := range channelSettingSharedTables {
			if !db.Migrator().HasTable(table) || !db.Migrator().HasColumn(table, "channel_id") {
				continue
			}
			if err := db.Exec("UPDATE "+table+" SET channel_id = ? WHERE channel_id = ?", newID, oldID).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// migrateV5DropChannelSettingIDNamespace reverses V5: it moves the settings rows
// back into the relay id range and carries their configuration rows with them.
// It fails closed when the target id is already owned by another settings row,
// because collapsing two channels onto one id would silently merge their prices.
func migrateV5DropChannelSettingIDNamespace(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if !db.Migrator().HasTable("channel_settings") {
		return nil
	}
	var ids []int
	if err := db.Table("channel_settings").
		Where("id > ?", legacyChannelSettingIDBaseV5).
		Order("id asc").
		Pluck("id", &ids).Error; err != nil {
		return err
	}
	for _, oldID := range ids {
		newID := oldID - legacyChannelSettingIDBaseV5
		var occupied int64
		if err := db.Table("channel_settings").Where("id = ?", newID).Count(&occupied).Error; err != nil {
			return err
		}
		if occupied > 0 {
			return fmt.Errorf("channel_settings id %d cannot roll back to %d: the target id is already in use", oldID, newID)
		}
		if err := db.Exec("UPDATE channel_settings SET id = ? WHERE id = ?", newID, oldID).Error; err != nil {
			return err
		}
		for _, table := range channelSettingSharedTables {
			if !db.Migrator().HasTable(table) || !db.Migrator().HasColumn(table, "channel_id") {
				continue
			}
			if err := db.Exec("UPDATE "+table+" SET channel_id = ? WHERE channel_id = ?", newID, oldID).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// remapChannelSettingSharedTableIDs carries every per-channel configuration
// row from oldID to newID. Only configuration tables are touched (the same
// list V5 uses); runtime rows keyed by relay id must never be rewritten by a
// settings renumbering. A missing table/column is skipped so older databases
// without every optional table still migrate cleanly.
func remapChannelSettingSharedTableIDs(db *gorm.DB, oldID, newID int) error {
	for _, table := range channelSettingSharedTables {
		if !db.Migrator().HasTable(table) || !db.Migrator().HasColumn(table, "channel_id") {
			continue
		}
		if err := db.Exec("UPDATE "+table+" SET channel_id = ? WHERE channel_id = ?", newID, oldID).Error; err != nil {
			return err
		}
	}
	return nil
}

// migrateV6ChannelSettingIDCompact renumbers settings rows from the legacy
// 100000000-space into the compact range starting at ChannelSettingIDBase.
// Rows are processed by ascending old id so the mapping is deterministic:
// the current single row 100000002 becomes 2000 (shown as "UD2000"). Every
// shared per-channel row follows its channel. It is idempotent: once no row
// remains above the V5 base it is a no-op.
//
// Fail-closed: if a compact target id is already owned by a settings row that
// is NOT being migrated (a mixed legacy/compact database), the migration
// refuses instead of colliding two channels' prices.
func migrateV6ChannelSettingIDCompact(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable("channel_settings") {
		return nil
	}
	var legacyIDs []int
	if err := db.Table("channel_settings").
		Where("id > ?", legacyChannelSettingIDBaseV5).
		Order("id asc").
		Pluck("id", &legacyIDs).Error; err != nil {
		return err
	}
	if len(legacyIDs) == 0 {
		return nil // already compact, or no settings rows
	}

	// ids already present outside the legacy set are occupied targets.
	var allIDs []int
	if err := db.Table("channel_settings").Pluck("id", &allIDs).Error; err != nil {
		return err
	}
	legacySet := make(map[int]bool, len(legacyIDs))
	for _, id := range legacyIDs {
		legacySet[id] = true
	}
	occupied := make(map[int]bool, len(allIDs))
	for _, id := range allIDs {
		if !legacySet[id] {
			occupied[id] = true
		}
	}

	for rank, oldID := range legacyIDs {
		newID := ChannelSettingIDBase + rank
		if occupied[newID] {
			return fmt.Errorf("V6: channel_settings id %d cannot be renumbered to %d: the target id is already in use", oldID, newID)
		}
		if err := db.Exec("UPDATE channel_settings SET id = ? WHERE id = ?", newID, oldID).Error; err != nil {
			return err
		}
		if err := remapChannelSettingSharedTableIDs(db, oldID, newID); err != nil {
			return err
		}
	}
	return nil
}

// migrateV6DropChannelSettingIDCompact reverses V6 by moving compact settings
// rows back into the legacy 100000000-space by rank. It is deliberately lossy
// on the exact previous sparse ids (not recoverable once compacted) but never
// collapses two channels: an occupied target fails closed before any write.
func migrateV6DropChannelSettingIDCompact(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable("channel_settings") {
		return nil
	}
	var compactIDs []int
	if err := db.Table("channel_settings").
		Where("id >= ? AND id < ?", ChannelSettingIDBase, legacyChannelSettingIDBaseV5).
		Order("id asc").
		Pluck("id", &compactIDs).Error; err != nil {
		return err
	}
	if len(compactIDs) == 0 {
		return nil
	}
	for rank, oldID := range compactIDs {
		newID := legacyChannelSettingIDBaseV5 + 1 + rank
		var occupied int64
		if err := db.Table("channel_settings").Where("id = ?", newID).Count(&occupied).Error; err != nil {
			return err
		}
		if occupied > 0 {
			return fmt.Errorf("V6 down: channel_settings id %d cannot return to %d: the target id is already in use", oldID, newID)
		}
		if err := db.Exec("UPDATE channel_settings SET id = ? WHERE id = ?", newID, oldID).Error; err != nil {
			return err
		}
		if err := remapChannelSettingSharedTableIDs(db, oldID, newID); err != nil {
			return err
		}
	}
	return nil
}
