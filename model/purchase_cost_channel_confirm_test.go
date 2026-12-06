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

	"github.com/uter-ai/uter/common"
)

// setupChannelPurchaseConfirmDB 建立只含价格行与审计表的独立库。
// 单连接是为了复现 SQLite 下事务与全局连接争用的真实条件。
func setupChannelPurchaseConfirmDB(t *testing.T, channelID int) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}, &PurchaseCostAudit{}))
	previous := DB
	DB = db
	InvalidateChannelPricingCache()
	t.Cleanup(func() {
		DB = previous
		InvalidateChannelPricingCache()
	})
	return db
}

// channelMirrorJSON 构造一条与线上同形态的渠道价镜像：tiered_expr + 上游分组来源，
// 尚未确认（无 status、verified=false）。
func channelMirrorJSON(t *testing.T, expr string) string {
	t.Helper()
	const source = "uterapi:/api/pricing#group=Claude-kiro"
	encoded, err := common.Marshal(ChannelPurchaseCost{
		Pricing: ChannelInternalPricing{
			Mode:        ChannelPricingModeTieredExpr,
			BillingExpr: expr,
			Source:      source,
		},
		Source:   source,
		Verified: false,
	})
	require.NoError(t, err)
	return string(encoded)
}

func createChannelPricingRow(t *testing.T, db *gorm.DB, channelID int, modelName, purchase string) ChannelModelPricing {
	t.Helper()
	row := ChannelModelPricing{
		ChannelId:        channelID,
		Provider:         "uterapi",
		ModelName:        modelName,
		PriceDimension:   "MULTI",
		BatchState:       ChannelPricingStateUnknown,
		LongContextState: ChannelPricingStateUnknown,
		PurchasePricing:  purchase,
	}
	row.PricingDimensionKey = channelPricingDimensionsKeyDigest(channelPricingRowDimensions(row))
	require.NoError(t, db.Create(&row).Error)
	return row
}

func validChannelConfirm(channelID int) ChannelPurchaseCostConfirm {
	now := time.Now().Unix()
	return ChannelPurchaseCostConfirm{
		ChannelId:      channelID,
		OperatorID:     42,
		EvidenceID:     "invoice:2",
		EvidenceHash:   "sha256:866bf3e3713255b96c0fe2fcc27f51ae323134669ef2ab70cd26e51e16717c0b",
		Authorization:  "user-authorized-channel-contract", // git-sec-allow: test fixture authorization marker (not a credential), owner=Uter.ai, expires=2027-12-31
		EffectiveFrom:  now - 100,
		EffectiveUntil: now + 365*24*3600,
		Authorize:      func(int) bool { return true },
		ChannelScope: func(operatorID, scopeChannelID int) bool {
			return operatorID == 42 && scopeChannelID == channelID
		},
	}
}

// 渠道级确认必须一次覆盖整条渠道，但金额仍取各行自己的镜像；没有镜像的行
// 必须显式跳过并给出原因，不能被静默忽略，也不能被其他模型的金额填充。
func TestConfirmChannelPurchaseCostConfirmsAllMirrors(t *testing.T) {
	const channelID = 1442
	db := setupChannelPurchaseConfirmDB(t, channelID)
	createChannelPricingRow(t, db, channelID, "claude-opus-5-5", channelMirrorJSON(t, `(tier("standard", p * 0.5988023952 + cr * 0.0299401198 + c * 2.994011976)) * 0.9`))
	createChannelPricingRow(t, db, channelID, "claude-haiku-4-5", channelMirrorJSON(t, `(tier("standard", p * 0.1497005988 + cr * 0.0149700599 + c * 0.748502994)) * 0.9`))
	createChannelPricingRow(t, db, channelID, "claude-no-mirror", "")

	result, err := ConfirmChannelPurchaseCostWithAudit(validChannelConfirm(channelID))
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.ConfirmedCount)
	assert.Equal(t, 1, result.SkippedCount)
	assert.NotEmpty(t, result.AuditID)

	byModel := make(map[string]ChannelPurchaseCostConfirmItem, len(result.Items))
	for _, item := range result.Items {
		byModel[item.ModelKey] = item
	}
	require.Len(t, byModel, 3, "每一行都必须出现在结果里，包括被跳过的行")

	assert.Equal(t, ChannelPurchaseConfirmConfirmed, byModel["claude-opus-5-5"].Status)
	assert.Equal(t, "0.5988023952", byModel["claude-opus-5-5"].PrimaryAmount)
	assert.Equal(t, ChannelPurchaseConfirmConfirmed, byModel["claude-haiku-4-5"].Status)
	assert.Equal(t, "0.1497005988", byModel["claude-haiku-4-5"].PrimaryAmount, "金额必须取该行自己的镜像，不能跨模型复制")
	assert.Equal(t, ChannelPurchaseConfirmSkipped, byModel["claude-no-mirror"].Status)
	assert.Equal(t, ChannelPurchaseSkipNoMirror, byModel["claude-no-mirror"].Reason)

	// 落库核对：两行都已确认，且证据来自渠道级参数。
	for _, modelName := range []string{"claude-opus-5-5", "claude-haiku-4-5"} {
		var stored ChannelModelPricing
		require.NoError(t, db.Where("channel_id = ? AND model_name = ?", channelID, modelName).First(&stored).Error)
		cost := ParseChannelPurchaseCost(stored.PurchasePricing)
		require.NotNil(t, cost)
		assert.Equal(t, PurchaseCostManualConfirmed, cost.TruthStatus())
		assert.True(t, cost.Verified)
		assert.Equal(t, "invoice:2", cost.EvidenceID)
		assert.Equal(t, result.EffectiveFrom, cost.EffectiveFrom)
		assert.Equal(t, result.EffectiveUntil, cost.EffectiveUntil)
	}

	// 没有镜像的行不得被写入任何伪造合同。
	var untouched ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", channelID, "claude-no-mirror").First(&untouched).Error)
	assert.Empty(t, untouched.PurchasePricing)

	// 审计只写一条渠道级记录，Action 与单模型确认区分开。
	var audits []PurchaseCostAudit
	require.NoError(t, db.Where("channel_id = ?", channelID).Find(&audits).Error)
	require.Len(t, audits, 1)
	assert.Equal(t, PurchaseCostAuditChannelConfirm, audits[0].Action)
	assert.Equal(t, int64(42), audits[0].OperatorID)
	assert.Equal(t, "invoice:2", audits[0].EvidenceID)
	assert.Contains(t, audits[0].AfterValue, "claude-opus-5-5")
	assert.Contains(t, audits[0].AfterValue, "claude-haiku-4-5")
}

// 全部行都无法确认时必须整体回滚：不能留下「确认成功但没有任何行生效」的
// 状态，也不能写一条成功审计。
func TestConfirmChannelPurchaseCostRollsBackWhenNothingConfirmable(t *testing.T) {
	const channelID = 1443
	db := setupChannelPurchaseConfirmDB(t, channelID)
	createChannelPricingRow(t, db, channelID, "m-empty", "")
	createChannelPricingRow(t, db, channelID, "m-broken", "{not-json")

	result, err := ConfirmChannelPurchaseCostWithAudit(validChannelConfirm(channelID))
	require.Error(t, err)
	assert.Nil(t, result)

	var audits []PurchaseCostAudit
	require.NoError(t, db.Where("channel_id = ?", channelID).Find(&audits).Error)
	assert.Empty(t, audits, "整体回滚时不得留下审计记录")

	var stored ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", channelID, "m-broken").First(&stored).Error)
	assert.Equal(t, "{not-json", stored.PurchasePricing, "回滚后原始值必须保持不变")
}

// 渠道级确认不放松入口校验：证据、授权、权限、渠道范围任一缺失都必须拒绝，
// 且拒绝时不产生任何写入。
func TestConfirmChannelPurchaseCostEntryGuards(t *testing.T) {
	const channelID = 1444
	db := setupChannelPurchaseConfirmDB(t, channelID)
	createChannelPricingRow(t, db, channelID, "m-ok", channelMirrorJSON(t, `p * 0.5 + c * 2`))

	cases := []struct {
		name   string
		mutate func(in *ChannelPurchaseCostConfirm)
		want   error
	}{
		{
			name:   "缺少证据编号",
			mutate: func(in *ChannelPurchaseCostConfirm) { in.EvidenceID = "" },
			want:   ErrPurchaseCostEvidenceRequired,
		},
		{
			name:   "缺少证据指纹",
			mutate: func(in *ChannelPurchaseCostConfirm) { in.EvidenceHash = "  " },
			want:   ErrPurchaseCostEvidenceRequired,
		},
		{
			name:   "缺少授权依据",
			mutate: func(in *ChannelPurchaseCostConfirm) { in.Authorization = "" },
			want:   errCostAuthorizationMissing,
		},
		{
			name:   "权限不足",
			mutate: func(in *ChannelPurchaseCostConfirm) { in.Authorize = func(int) bool { return false } },
			want:   ErrPurchaseCostPermissionDenied,
		},
		{
			name:   "渠道范围不足",
			mutate: func(in *ChannelPurchaseCostConfirm) { in.ChannelScope = func(int, int) bool { return false } },
			want:   ErrPurchaseCostChannelScopeDenied,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := validChannelConfirm(channelID)
			tc.mutate(&in)
			result, err := ConfirmChannelPurchaseCostWithAudit(in)
			require.ErrorIs(t, err, tc.want)
			assert.Nil(t, result)

			var stored ChannelModelPricing
			require.NoError(t, db.Where("channel_id = ? AND model_name = ?", channelID, "m-ok").First(&stored).Error)
			cost := ParseChannelPurchaseCost(stored.PurchasePricing)
			require.NotNil(t, cost)
			assert.False(t, cost.Verified, "入口被拒绝时不得改动任何合同状态")
		})
	}
}

// ModelNames 过滤必须精确到模型：指定清单时只能确认清单内的行，清单外的行
// 保持原状，避免「顺手确认了整个渠道」。
func TestConfirmChannelPurchaseCostFiltersRequestedModels(t *testing.T) {
	const channelID = 1445
	db := setupChannelPurchaseConfirmDB(t, channelID)
	createChannelPricingRow(t, db, channelID, "m-one", channelMirrorJSON(t, `p * 0.1 + c * 1`))
	createChannelPricingRow(t, db, channelID, "m-two", channelMirrorJSON(t, `p * 0.2 + c * 2`))

	in := validChannelConfirm(channelID)
	in.ModelNames = []string{"m-two"}
	result, err := ConfirmChannelPurchaseCostWithAudit(in)
	require.NoError(t, err)
	assert.Equal(t, 1, result.ConfirmedCount)
	require.Len(t, result.Items, 1)
	assert.Equal(t, "m-two", result.Items[0].ModelKey)

	var one ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", channelID, "m-one").First(&one).Error)
	assert.False(t, ParseChannelPurchaseCost(one.PurchasePricing).Verified, "清单外的行不得被确认")

	var two ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", channelID, "m-two").First(&two).Error)
	assert.True(t, ParseChannelPurchaseCost(two.PurchasePricing).Verified)
}
