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
package service

import (
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestVerifyPublishedPricingVersionMissingDBFailsClosed(t *testing.T) {
	previous := model.DB
	model.DB = nil
	t.Cleanup(func() { model.DB = previous })
	verification, err := VerifyPublishedPricingVersion(1, "v1", "hash1", "hash2")
	require.ErrorIs(t, err, ErrPublishVerificationFailed)
	require.False(t, verification.OK)
	require.Contains(t, verification.Mismatches, "database_or_channel_missing")
}

func TestVerifyPublishedPricingVersionNoActiveReleaseFailsClosed(t *testing.T) {
	previous := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.PricingRelease{}, &model.Option{}, &model.ChannelModelPricing{}))
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	verification, err := VerifyPublishedPricingVersion(9, "v1", "hash1", "hash2")
	require.ErrorIs(t, err, ErrPublishVerificationFailed)
	require.False(t, verification.OK)
	require.Contains(t, verification.Mismatches, "active_release_missing")
}

func TestVerifyPublishedPricingVersionDetectsHashMismatch(t *testing.T) {
	previous := model.DB
	previousOptions := common.OptionMap
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.PricingRelease{}, &model.Option{}, &model.ChannelModelPricing{}))
	model.DB = db
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { model.DB = previous; common.OptionMap = previousOptions })

	release := model.PricingRelease{
		ReleaseID: "release-1", ChannelID: 3, Version: 1,
		Status:       model.PricingReleaseStatusActive,
		ModelSetHash: "expected-model", PricingDataHash: "expected-data",
	}
	require.NoError(t, db.Create(&release).Error)
	state := PricingVersionState{
		ChannelID: 3, Status: PricingVersionStateActive, ActiveVersion: "v1",
		ModelSetHash: "expected-model", PricingDataHash: "expected-data",
	}
	require.NoError(t, model.UpdateOption(pricingVersionStateKey(3), stateString(state)))

	verification, err := VerifyPublishedPricingVersion(3, "v1", "wrong-model", "expected-data")
	require.True(t, errors.Is(err, ErrPublishVerificationFailed))
	require.False(t, verification.OK)
	require.Contains(t, verification.Mismatches, "model_set_hash")
	require.Equal(t, "release-1", verification.ActiveReleaseID)
}
