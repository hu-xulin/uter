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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupPurchaseCostAuditDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}, &PurchaseCostAudit{}))
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: 7, Provider: "provider-a", ModelName: "model-a",
		PricingDimensionKey: channelPricingDimensionsKeyDigest(channelPricingRowDimensions(ChannelModelPricing{
			ChannelId: 7, Provider: "provider-a", ModelName: "model-a", PriceDimension: "MULTI",
			BatchState: ChannelPricingStateUnknown, LongContextState: ChannelPricingStateUnknown,
		})),
		PriceDimension: "MULTI",
	}).Error)
	previous := DB
	DB = db
	InvalidateChannelPricingCache()
	t.Cleanup(func() {
		DB = previous
		InvalidateChannelPricingCache()
	})
	return db
}

func validManualConfirm() ManualPurchaseCostConfirm {
	now := time.Now().Unix()
	return ManualPurchaseCostConfirm{
		Identity:   ChannelPricingIdentity{ChannelId: 7, Provider: "provider-a", ModelName: "model-a"},
		OperatorID: 42,
		Authorize:  func(int) bool { return true },
		ChannelScope: func(operatorID, channelID int) bool {
			return operatorID == 42 && channelID == 7
		},
		EvidenceID:    "evidence-1",
		Authorization: "auth-ticket-1",
		Cost: ChannelPurchaseCost{
			Pricing: ChannelInternalPricing{
				Mode:               ChannelPricingModePerMillionTokens,
				InputUSDPerMillion: moneyPtrForTest(2),
			},
			EvidenceHash:   "sha256:abc",
			VerifiedAt:     now,
			EffectiveFrom:  now - 100,
			EffectiveUntil: now + 100,
		},
	}
}

func TestConfirmManualPurchaseCostWithAudit(t *testing.T) {
	db := setupPurchaseCostAuditDB(t)
	in := validManualConfirm()
	require.NoError(t, ConfirmManualPurchaseCostWithAudit(in))

	var stored ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 7, "model-a").First(&stored).Error)
	cost := ParseChannelPurchaseCost(stored.PurchasePricing)
	require.NotNil(t, cost)
	assert.Equal(t, PurchaseCostManualConfirmed, cost.TruthStatus())
	assert.True(t, cost.Verified)
	assert.Equal(t, "evidence-1", cost.EvidenceID)

	var audits []PurchaseCostAudit
	require.NoError(t, db.Where("channel_id = ?", 7).Find(&audits).Error)
	require.Len(t, audits, 1)
	assert.Equal(t, int64(42), audits[0].OperatorID)
	assert.Equal(t, PurchaseCostAuditManualConfirm, audits[0].Action)
	assert.Equal(t, "auth-ticket-1", audits[0].Authorization)
	assert.NotEmpty(t, audits[0].AfterValue)
}

func TestConfirmManualPurchaseCostAuthorizationDenied(t *testing.T) {
	db := setupPurchaseCostAuditDB(t)
	in := validManualConfirm()
	in.Authorize = func(int) bool { return false }
	err := ConfirmManualPurchaseCostWithAudit(in)
	require.ErrorIs(t, err, ErrPurchaseCostPermissionDenied)

	var stored ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", 7).First(&stored).Error)
	assert.Empty(t, stored.PurchasePricing, "denied authorization must not write cost")
	var audits []PurchaseCostAudit
	require.NoError(t, db.Find(&audits).Error)
	assert.Empty(t, audits, "denied authorization must not write audit")
}

func TestConfirmManualPurchaseCostScopeDenied(t *testing.T) {
	db := setupPurchaseCostAuditDB(t)
	in := validManualConfirm()
	in.ChannelScope = func(int, int) bool { return false }
	err := ConfirmManualPurchaseCostWithAudit(in)
	require.ErrorIs(t, err, ErrPurchaseCostChannelScopeDenied)

	var audits []PurchaseCostAudit
	require.NoError(t, db.Find(&audits).Error)
	assert.Empty(t, audits)
}

func TestConfirmManualPurchaseCostEvidenceRequired(t *testing.T) {
	db := setupPurchaseCostAuditDB(t)
	in := validManualConfirm()
	in.EvidenceID = ""
	err := ConfirmManualPurchaseCostWithAudit(in)
	require.ErrorIs(t, err, ErrPurchaseCostEvidenceRequired)

	var audits []PurchaseCostAudit
	require.NoError(t, db.Find(&audits).Error)
	assert.Empty(t, audits)
}

// TestManualCostAuditSameTransaction 验证审计写入失败时成本回滚。
func TestManualCostAuditSameTransaction(t *testing.T) {
	db := setupPurchaseCostAuditDB(t)
	// 用唯一键冲突制造审计写入失败：预置相同 AuditID 不可行（运行时生成），
	// 改为删除审计表模拟审计写入失败。
	require.NoError(t, db.Migrator().DropTable(&PurchaseCostAudit{}))
	in := validManualConfirm()
	require.Error(t, ConfirmManualPurchaseCostWithAudit(in))

	var stored ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", 7).First(&stored).Error)
	assert.Empty(t, stored.PurchasePricing, "cost write must roll back when audit write fails")
}

func TestConfirmManualPurchaseCostExpressionUsesComparableInput(t *testing.T) {
	db := setupPurchaseCostAuditDB(t)
	in := validManualConfirm()
	in.Cost.Pricing = ChannelInternalPricing{
		Mode:        ChannelPricingModeTieredExpr,
		BillingExpr: `(tier("standard", p * 0.2994011976 + cr * 0.0299401198 + cc * 0.374251497 + c * 1.497005988)) * 0.9`,
	}
	require.NoError(t, ConfirmManualPurchaseCostWithAudit(in))

	var stored ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 7, "model-a").First(&stored).Error)
	cost := ParseChannelPurchaseCost(stored.PurchasePricing)
	require.NotNil(t, cost)
	assert.True(t, cost.Verified)
	assert.Equal(t, PurchaseCostManualConfirmed, cost.TruthStatus())
	assert.Equal(t, "0.2994011976", cost.Pricing.PrimaryAmountString())
}
