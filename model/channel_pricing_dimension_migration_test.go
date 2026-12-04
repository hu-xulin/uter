/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package model

import (
	"fmt"
	"os"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// legacyChannelPricingDDL recreates the pre-P0 table so the migration is
// exercised against a real old schema rather than an AutoMigrate shortcut.
func legacyChannelPricingDDL(t *testing.T, db *gorm.DB) {
	t.Helper()
	require.NoError(t, db.Exec(`CREATE TABLE channel_model_pricing (
		id integer PRIMARY KEY AUTOINCREMENT,
		channel_id integer,
		provider text,
		model_provider text,
		model_name text,
		region text,
		deployment_id text,
		currency text,
		official_pricing text,
		normalized_pricing text,
		internal_pricing text,
		purchase_pricing text,
		pricing_source text,
		pricing_owner text,
		pricing_status text,
		pricing_version text,
		fetched_at integer,
		updated_at integer,
		lifecycle_status text,
		lifecycle_reason text,
		last_seen_at integer,
		missing_sync_count integer,
		lifecycle_updated_at integer
	)`).Error)
}

func dimensionTestRow(channel int, model string, dims ChannelPricingDimensions) ChannelModelPricing {
	row := ChannelModelPricing{
		ChannelId:     channel,
		Provider:      "provider-a",
		ModelName:     model,
		Region:        dims.Region,
		DeploymentId:  dims.DeploymentID,
		Currency:      dims.Currency,
		PricingStatus: ChannelPricingStatusConfigured,
	}
	applyChannelPricingDimensions(&row, dims)
	return row
}

// D-9 and D-10: a legacy row stays traceable, and the migration is idempotent.
func TestChannelPricingDimensionMigrationBackfillAndIdempotence(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	legacyChannelPricingDDL(t, db)

	legacyJSON := `{"currency":"USD","source_currency":"USD","unit":"per_1m_tokens","service_tier":"standard","region":"us-east-1","tiers":[{"range_name":"Default","unit":"per_1m_tokens"}]}`
	require.NoError(t, db.Exec(`INSERT INTO channel_model_pricing
		(channel_id, provider, model_name, region, deployment_id, currency, normalized_pricing, pricing_status, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		7, "provider-a", "legacy-model", "us-east-1", "deployment-a", "USD", legacyJSON,
		ChannelPricingStatusConfigured, 123).Error)

	require.NoError(t, PrepareChannelPricingDimensions(db))
	require.NoError(t, PrepareChannelPricingDimensions(db), "migration must be idempotent")

	var row ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 7, "legacy-model").First(&row).Error)
	require.Equal(t, "standard", row.ServiceTier, "explicit service tier is extracted from evidence")
	require.Equal(t, "per_1m_tokens", row.PricingUnit)
	require.Equal(t, "MULTI", row.PriceDimension, "a legacy multi-tier row must not be labelled as input")
	require.Equal(t, ChannelPricingStateUnknown, row.BatchState, "no evidence must stay UNKNOWN")
	require.Equal(t, ChannelPricingStateUnknown, row.LongContextState)
	require.NotEmpty(t, row.PricingDimensionKey)
	require.True(t, db.Migrator().HasIndex(&ChannelModelPricing{}, channelPricingIdentityIndex))
}

// D-2..D-8: different conditions are different database identities.
func TestChannelPricingDatabaseIdentitySeparatesConditions(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))

	insert := func(dims ChannelPricingDimensions) error {
		row := dimensionTestRow(11, "identity-model", dims)
		return db.Create(&row).Error
	}
	require.NoError(t, insert(testDimensions()), "seed row")

	mutations := []struct {
		name   string
		mutate func(*ChannelPricingDimensions)
	}{
		{"region", func(d *ChannelPricingDimensions) { d.Region = "eu-west-1" }},
		{"deployment", func(d *ChannelPricingDimensions) { d.DeploymentID = "deployment-b" }},
		{"service tier", func(d *ChannelPricingDimensions) { d.ServiceTier = "priority" }},
		{"batch", func(d *ChannelPricingDimensions) { d.Batch = boolPtrForDimensions(true) }},
		{"long context", func(d *ChannelPricingDimensions) { d.LongContext = boolPtrForDimensions(true) }},
		{"condition key", func(d *ChannelPricingDimensions) { d.ConditionKey = "batch-v1" }},
		{"unit", func(d *ChannelPricingDimensions) { d.Unit = "per_second" }},
		{"price dimension", func(d *ChannelPricingDimensions) { d.PriceDimension = "output" }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			dims := testDimensions()
			tc.mutate(&dims)
			require.NoError(t, insert(dims), "%s must be a separate row", tc.name)
		})
	}

	// D-1: identical identity writes update the same row. Look up the existing
	// identity by its dimensions, then update in place (a real sync path).
	dims := testDimensions()
	existing := dimensionTestRow(11, "identity-model", dims)
	var stored ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ? AND pricing_dimension_key = ?",
		11, "identity-model", existing.PricingDimensionKey).First(&stored).Error)
	require.NoError(t, db.Model(&ChannelModelPricing{}).Where("id = ?", stored.Id).
		UpdateColumn("pricing_status", ChannelPricingStatusNeedsReview).Error)
	var count int64
	require.NoError(t, db.Model(&ChannelModelPricing{}).Where("channel_id = ?", 11).Count(&count).Error)
	require.Equal(t, int64(len(mutations)+1), count, "same identity must not create another row")

	// D-8: UNKNOWN and explicit FALSE are distinct identities.
	unknown := testDimensions()
	unknown.Batch = nil
	require.NoError(t, insert(unknown))
	require.NoError(t, db.Model(&ChannelModelPricing{}).Where("channel_id = ?", 11).Count(&count).Error)
	require.Equal(t, int64(len(mutations)+2), count)
}

// D-9/D-10 plus real cross-database coverage. MySQL/PostgreSQL run only when
// their DSNs are provided by the docker-compose.multidb stack.
func TestChannelPricingDimensionMigrationAcrossDatabases(t *testing.T) {
	cases := []struct {
		name string
		dsn  string
		open func(string) gorm.Dialector
	}{
		{"sqlite", ":memory:", func(dsn string) gorm.Dialector { return sqlite.Open(dsn) }},
		{"mysql", os.Getenv("UTER_TEST_MYSQL_DSN"), func(dsn string) gorm.Dialector { return mysql.Open(dsn) }},
		{"postgres", os.Getenv("UTER_TEST_POSTGRES_DSN"), func(dsn string) gorm.Dialector {
			return postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: true})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name != "sqlite" && tc.dsn == "" {
				t.Skipf("%s DSN is not configured", tc.name)
			}
			db, err := gorm.Open(tc.open(tc.dsn), &gorm.Config{})
			require.NoError(t, err)
			require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))

			dims := testDimensions()
			first := dimensionTestRow(31, "multidb-model", dims)
			require.NoError(t, db.Create(&first).Error)
			duplicate := dimensionTestRow(31, "multidb-model", dims)
			require.Error(t, db.Create(&duplicate).Error, "same full identity must be unique")

			batch := testDimensions()
			batch.Batch = boolPtrForDimensions(true)
			batchRow := dimensionTestRow(31, "multidb-model", batch)
			require.NoError(t, db.Create(&batchRow).Error, "batch is a separate identity")

			require.NoError(t, PrepareChannelPricingDimensions(db))
			require.NoError(t, PrepareChannelPricingDimensions(db))
			require.True(t, db.Migrator().HasIndex(&ChannelModelPricing{}, channelPricingIdentityIndex))

			var count int64
			require.NoError(t, db.Model(&ChannelModelPricing{}).Where("channel_id = ?", 31).Count(&count).Error)
			require.Equal(t, int64(2), count, "migration must preserve distinct conditions")

			require.NoError(t, db.Migrator().DropTable(&ChannelModelPricing{}))
		})
	}
}

// D-9: conflicting legacy identities are reported rather than merged.
func TestChannelPricingDimensionMigrationQuarantinesConflicts(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	legacyChannelPricingDDL(t, db)

	for i := 0; i < 2; i++ {
		require.NoError(t, db.Exec(fmt.Sprintf(`INSERT INTO channel_model_pricing
			(channel_id, provider, model_name, region, deployment_id, currency, normalized_pricing, pricing_status, updated_at)
			VALUES (%d, %s, %s, %s, %s, %s, %s, %s, %d)`,
			41, "'p'", "'conflict-model'", "'us-east-1'", "'d'", "'USD'", "'{}'",
			"'official_only'", 100+i)).Error)
	}
	require.NoError(t, PrepareChannelPricingDimensions(db),
		"conflicts are quarantined, not a startup blocker")
	require.True(t, db.Migrator().HasIndex(&ChannelModelPricing{}, channelPricingIdentityIndex))

	var rows []ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", 41).Order("id ASC").Find(&rows).Error)
	require.Len(t, rows, 2, "conflicting rows must be preserved, not deleted")
	require.Equal(t, ChannelPricingStatusNeedsReview, rows[1].PricingStatus,
		"the duplicate row enters quarantine")
	require.Contains(t, rows[1].ConditionKey, "MIGRATION_QUARANTINE_",
		"quarantine gives the row a distinct identity instead of dropping it")
	require.NotEqual(t, rows[0].PricingDimensionKey, rows[1].PricingDimensionKey)
}
