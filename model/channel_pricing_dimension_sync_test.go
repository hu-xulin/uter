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
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// E: automatic sync must never cross price conditions.
func TestChannelPricingSyncDoesNotCrossConditions(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))

	now := time.Now().Unix()
	standard := ChannelOfficialPricingRecord{
		ChannelId: 51, Provider: "p", ModelName: "sync-model", ServiceTier: "standard",
		NormalizedPricing: `{"unit":"per_1m_tokens","tiers":[]}`,
		OfficialPricing:   `{"unit":"per_1m_tokens"}`,
		Source:            "test", FetchedAt: now,
	}
	_, err = UpsertChannelOfficialPricingInTx(db, []ChannelOfficialPricingRecord{standard})
	require.NoError(t, err)

	batch := standard
	batch.ServiceTier = "batch"
	batch.NormalizedPricing = `{"unit":"per_1m_tokens","service_tier":"batch","tiers":[]}`
	_, err = UpsertChannelOfficialPricingInTx(db, []ChannelOfficialPricingRecord{batch})
	require.NoError(t, err)

	var rows []ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", 51).Find(&rows).Error)
	require.Len(t, rows, 2, "standard and batch are separate rows")

	// Sync standard again with a newer fetch time. Only the standard row changes.
	standard.FetchedAt = now + 100
	_, err = UpsertChannelOfficialPricingInTx(db, []ChannelOfficialPricingRecord{standard})
	require.NoError(t, err)
	var standardRow, batchRow ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND service_tier = ?", 51, "standard").First(&standardRow).Error)
	require.NoError(t, db.Where("channel_id = ? AND service_tier = ?", 51, "batch").First(&batchRow).Error)
	require.Equal(t, now+100, standardRow.FetchedAt, "standard row received the new sync")
	require.Equal(t, now, batchRow.FetchedAt, "batch row must not be touched by a standard sync")
	require.Equal(t, "standard", standardRow.ServiceTier)
	require.Equal(t, "batch", batchRow.ServiceTier,
		"batch price identity must survive a standard sync")
}

// E: a sync with no declared tier cannot pick one of several conditions.
func TestChannelPricingSyncAmbiguousIdentityFailsClosed(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))

	for _, tier := range []string{"standard", "batch"} {
		record := ChannelOfficialPricingRecord{
			ChannelId: 61, Provider: "p", ModelName: "ambiguous-model", ServiceTier: tier,
			NormalizedPricing: `{"tiers":[]}`, Source: "test", FetchedAt: time.Now().Unix(),
		}
		_, err = UpsertChannelOfficialPricingInTx(db, []ChannelOfficialPricingRecord{record})
		require.NoError(t, err)
	}

	ambiguous := ChannelOfficialPricingRecord{
		ChannelId: 61, Provider: "p", ModelName: "ambiguous-model",
		NormalizedPricing: `{"tiers":[],"revision":2}`, Source: "test", FetchedAt: time.Now().Unix(),
	}
	_, err = UpsertChannelOfficialPricingInTx(db, []ChannelOfficialPricingRecord{ambiguous})
	require.ErrorContains(t, err, "identity_ambiguous",
		"partial identity with multiple candidates must fail closed")
}

// E: operator sale price and verified purchase cost survive an automatic sync.
func TestChannelPricingSyncPreservesOperatorPriceAndCost(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))

	operatorSale := `{"mode":"per_1m_token","input_usd_per_million":9}`
	contract := `{"pricing":{"mode":"per_1m_token","input_usd_per_million":4},"verified":true,"source":"contract"}`
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: 71, Provider: "p", ModelName: "owned-model", ServiceTier: "standard",
		InternalPricing: operatorSale, PurchasePricing: contract,
		PricingOwner:  ChannelPricingOwnerOperator,
		PricingStatus: ChannelPricingStatusConfigured,
	}).Error)

	record := ChannelOfficialPricingRecord{
		ChannelId: 71, Provider: "p", ModelName: "owned-model", ServiceTier: "standard",
		NormalizedPricing: `{"tiers":[]}`, OfficialPricing: `{}`,
		Source: "test", FetchedAt: time.Now().Unix(),
	}
	_, err = UpsertChannelOfficialPricingInTx(db, []ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	var row ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", 71).First(&row).Error)
	require.Equal(t, operatorSale, row.InternalPricing, "operator sale price must not be overwritten")
	require.Equal(t, contract, row.PurchasePricing, "verified contract must not be overwritten")
}
