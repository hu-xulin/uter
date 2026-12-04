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
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestGetPriceUpdateRunDetailReadsPersistedEvidence(t *testing.T) {
	previousDB := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.PriceUpdateRun{}, &model.ChannelModelPricing{},
		&model.ChannelPricingHistory{}, &model.ChannelPricingReview{}, &model.Option{},
	))
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })

	now := time.Now().Unix()
	channel := priceRunChannel(60, []string{"model-a"}, []string{"key-1"})
	channel.CreatedTime = now - 60
	require.NoError(t, db.Create(channel).Error)
	snapshot, err := CollectPriceUpdateSnapshot(channel)
	require.NoError(t, err)
	snapshotRaw, err := common.Marshal(snapshot)
	require.NoError(t, err)
	require.NoError(t, model.CreatePriceUpdateRun(db, model.PriceUpdateRun{
		RunID:        "run-detail-1",
		ChannelID:    60,
		TaskID:       "generic-upstream",
		Status:       model.RunCompleted,
		SnapshotJSON: string(snapshotRaw),
		ConfigHash:   snapshot.ConfigHash,
		CreatedAt:    now - 30,
	}))

	input := model.MoneyFromFloat(1)
	output := model.MoneyFromFloat(2)
	official := model.ChannelOfficialPricing{
		Source:    "official-page",
		FetchedAt: now - 20,
		Tiers:     []model.ChannelPricingTier{{InputPerMillionUSD: &input, OutputPerMillionUSD: &output}},
		ChannelPrice: &model.ChannelPricingTier{
			InputPerMillionUSD: &input, OutputPerMillionUSD: &output,
		},
		Evidence: map[string]model.OfficialPriceEvidence{
			"input": {
				EvidenceKey: "official-evidence-1",
				Dimension:   model.OfficialPriceDimension("input"),
				FetchedAt:   now - 20,
				Status:      model.PriceVerificationVerified,
			},
		},
	}
	officialRaw, err := common.Marshal(official)
	require.NoError(t, err)
	purchase := model.ChannelPurchaseCost{
		Verified:   true,
		EvidenceID: "purchase-evidence-1",
		Status:     model.PurchaseCostManualConfirmed,
		Source:     "contract",
		VerifiedAt: now - 10,
		Pricing:    model.ChannelInternalPricing{InputUSDPerMillion: &input, OutputUSDPerMillion: &output},
	}
	purchaseRaw, err := common.Marshal(purchase)
	require.NoError(t, err)
	sale := model.ChannelInternalPricing{
		Source:              "batch-rule",
		InputUSDPerMillion:  &input,
		OutputUSDPerMillion: &output,
	}
	saleRaw, err := common.Marshal(sale)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId:           60,
		ModelName:           "model-a",
		PricingDimensionKey: "dim-1",
		Currency:            "USD",
		PricingUnit:         "1M tokens",
		NormalizedPricing:   string(officialRaw),
		PurchasePricing:     string(purchaseRaw),
		InternalPricing:     string(saleRaw),
		PricingVersion:      "v1",
		FetchedAt:           now - 20,
		UpdatedAt:           now - 10,
	}).Error)

	oldInput := model.MoneyFromFloat(0.8)
	oldPricing, err := common.Marshal(model.ChannelInternalPricing{InputUSDPerMillion: &oldInput})
	require.NoError(t, err)
	newPricing, err := common.Marshal(sale)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.ChannelPricingHistory{
		ChannelID:  60,
		ModelName:  "model-a",
		Source:     "batch-rule",
		OldPricing: string(oldPricing),
		NewPricing: string(newPricing),
		ChangedAt:  now - 5,
	}).Error)

	detail, err := GetPriceUpdateRunDetail("run-detail-1")
	require.NoError(t, err)
	require.Equal(t, "run-detail-1", detail.Run.RunID)
	require.NotNil(t, detail.Snapshot)
	require.NotEmpty(t, detail.Changes)
	require.Equal(t, model.ChangePriceIncreased, detail.Changes[0].ChangeType)
	require.Len(t, detail.Evidence, 1)
	require.True(t, detail.Evidence[0].HasOfficialEvidence)
	require.True(t, detail.Evidence[0].HasPurchaseEvidence)
	require.Equal(t, "official-evidence-1", detail.Evidence[0].OfficialEvidenceID)
	require.Equal(t, "purchase-evidence-1", detail.Evidence[0].PurchaseEvidenceID)
	require.Len(t, detail.Calculation, 1)
	require.Equal(t, "batch-rule", detail.Calculation[0].SaleSource)
	require.Equal(t, "v1", detail.Calculation[0].PricingVersion)
	require.Contains(t, detail.ImpactedModels, "model-a")
	require.Empty(t, detail.Risks)
}

func TestGetPriceUpdateRunDetailMissingRunFailsClosed(t *testing.T) {
	previousDB := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.PriceUpdateRun{}))
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })

	_, err = GetPriceUpdateRunDetail("missing-run")
	require.Error(t, err)
}
