package model

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// createLegacyBailianMirrorTables builds the pre-V4 shape of the two core
// mirror tables: a single-column primary key with no snapshot scope.
func createLegacyBailianMirrorTables(t *testing.T, db *gorm.DB) {
	t.Helper()
	stmts := []string{
		`CREATE TABLE bailian_price_spec (
			spec_id text PRIMARY KEY, snapshot_id text, model_id text NOT NULL,
			alias_of text, region text NOT NULL, deployment_scope text NOT NULL,
			category text, source_url text, fetched_at integer, fingerprint text, unit_set text)`,
		`CREATE TABLE bailian_price_entry (
			entry_id text PRIMARY KEY, spec_id text NOT NULL, dimension_key text NOT NULL,
			path_region text NOT NULL, path_scope text NOT NULL, path_mode text NOT NULL,
			path_tier text NOT NULL, path_modality text NOT NULL, path_output_mod text NOT NULL,
			path_output_spec text NOT NULL, path_translation text NOT NULL,
			path_charge_type text NOT NULL, path_asset_type text NOT NULL,
			path_window text NOT NULL, path_call text NOT NULL, path_cache text NOT NULL,
			path_prompt_ext text NOT NULL, billing_unit text NOT NULL,
			credit_rate text, rounding text, duration_rule text,
			cell_state text NOT NULL, cell_reference text, display_note text, raw_cell_id text)`,
	}
	for _, s := range stmts {
		require.NoError(t, db.Exec(s).Error)
	}
}

// TestV4ScopesBailianMirrorPrimaryKeysBySnapshot pins the fix that lets a new
// upstream version publish: row IDs are content-derived and stable, so a
// single-column primary key rejected the second version forever. V4 must
// widen the key to (snapshot_id, id), backfill snapshot_id from the existing
// spec lineage, keep every row, and be idempotent.
func TestV4ScopesBailianMirrorPrimaryKeysBySnapshot(t *testing.T) {
	db := schemaTestDB(t)
	createLegacyBailianMirrorTables(t, db)

	require.NoError(t, db.Exec(`INSERT INTO bailian_price_spec
		(spec_id, snapshot_id, model_id, region, deployment_scope)
		VALUES ('spec-a','snap-1','model-a','cn-beijing','cn'),
		       ('spec-b','snap-1','model-b','cn-beijing','cn')`).Error)
	require.NoError(t, db.Exec(`INSERT INTO bailian_price_entry
		(entry_id, spec_id, dimension_key, path_region, path_scope, path_mode,
		 path_tier, path_modality, path_output_mod, path_output_spec,
		 path_translation, path_charge_type, path_asset_type, path_window,
		 path_call, path_cache, path_prompt_ext, billing_unit, cell_state)
		VALUES ('entry-a','spec-a','key-a','cn-beijing','cn','not_applicable',
		 'not_applicable','not_applicable','not_applicable','not_applicable',
		 'not_applicable','not_applicable','not_applicable','not_applicable',
		 'none','not_applicable','not_applicable','TOKEN_PER_MILLION','VERIFIED')`).Error)

	require.NoError(t, migrateV4BailianSnapshotScopedPK(db))

	require.Equal(t, []string{"snapshot_id", "spec_id"}, bailianTablePrimaryKeyColumns(db, "bailian_price_spec"))
	require.Equal(t, []string{"snapshot_id", "entry_id"}, bailianTablePrimaryKeyColumns(db, "bailian_price_entry"))

	var specs, entries int64
	require.NoError(t, db.Table("bailian_price_spec").Count(&specs).Error)
	require.NoError(t, db.Table("bailian_price_entry").Count(&entries).Error)
	require.EqualValues(t, 2, specs, "spec rows must survive the rebuild")
	require.EqualValues(t, 1, entries, "entry rows must survive the rebuild")

	var entrySnapshot string
	require.NoError(t, db.Raw(`SELECT snapshot_id FROM bailian_price_entry WHERE entry_id = 'entry-a'`).Scan(&entrySnapshot).Error)
	require.Equal(t, "snap-1", entrySnapshot, "entry snapshot_id must be backfilled from its spec")

	// The whole point: the same content-derived ID must now coexist across
	// two snapshots instead of aborting the publish.
	require.NoError(t, db.Exec(`INSERT INTO bailian_price_spec
		(snapshot_id, spec_id, model_id, region, deployment_scope)
		VALUES ('snap-2','spec-a','model-a','cn-beijing','cn')`).Error)

	// Idempotent: a second run must not rebuild or lose rows.
	require.NoError(t, migrateV4BailianSnapshotScopedPK(db))
	require.NoError(t, db.Table("bailian_price_spec").Count(&specs).Error)
	require.EqualValues(t, 3, specs, "idempotent rerun must not change row count")
}
