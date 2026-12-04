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

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
)

// 施工单 16.5：历史账单不能依赖当前价格。凭证在请求发生时写入一次，
// 之后无论发布新版本还是回滚，实扣金额、冻结价格契约、版本引用都不变。
func historicalVoucherFixture(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}, &model.BillingFinancialLedger{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
	return db
}

func historicalBillRequest(t *testing.T, requestID, version, contract string, settled int64) *relaycommon.RelayInfo {
	t.Helper()
	info := &relaycommon.RelayInfo{
		RequestId:                  requestID,
		OriginModelName:            "gpt-history",
		ChannelPricingApplied:      true,
		ChannelPricingVersion:      version,
		ChannelPricingMode:         model.ChannelPricingModePerMillionTokens,
		ChannelPricingCurrency:     "USD",
		ChannelPricingFXRate:       1,
		ChannelPricingContractJSON: contract,
		FinalPreConsumedQuota:      int(settled) + 100,
		SettledQuota:               settled,
		SettlementRecorded:         true,
		BillingUsageBreakdown:      map[string]any{"prompt_tokens": 100},
	}
	info.ChannelMeta = &relaycommon.ChannelMeta{ChannelId: 5}
	return info
}

func TestHistoricalBillUsesOriginalPricingVersion(t *testing.T) {
	historicalVoucherFixture(t)
	oldContract := `{"mode":"per_million_tokens","input_per_million_usd":1,"source":"operator"}`
	RecordBillingPriceSnapshot(
		historicalBillRequest(t, "req-old-price", "price-v1", oldContract, 1500), nil)

	before, err := model.GetBillingPriceSnapshot("req-old-price", "", "gpt-history")
	require.NoError(t, err)

	// 模拟请求完成后发布新价格：再次写入新凭证，不触碰旧请求。
	newContract := `{"mode":"per_million_tokens","input_per_million_usd":9,"source":"operator"}`
	RecordBillingPriceSnapshot(
		historicalBillRequest(t, "req-new-price", "price-v2", newContract, 13000), nil)

	after, err := model.GetBillingPriceSnapshot("req-old-price", "", "gpt-history")
	require.NoError(t, err)
	assert.Equal(t, before.PricingVersion, after.PricingVersion,
		"发布新价格不得改写历史账单的版本引用")
	assert.Equal(t, before.PriceContract, after.PriceContract,
		"发布新价格不得改写历史账单的冻结合同")
	assert.Equal(t, before.PriceContractHash, after.PriceContractHash)
	assert.Equal(t, before.SettledQuota, after.SettledQuota,
		"发布新价格不得重算历史实扣金额")
	assert.Equal(t, int64(1500), after.SettledQuota)

	newer, err := model.GetBillingPriceSnapshot("req-new-price", "", "gpt-history")
	require.NoError(t, err)
	assert.Equal(t, "price-v2", newer.PricingVersion)
	assert.Equal(t, int64(13000), newer.SettledQuota,
		"新请求必须使用新版本，历史请求保持旧版本")
}

func TestHistoricalBillSurvivesRollbackAndRuleChange(t *testing.T) {
	db := historicalVoucherFixture(t)
	contract := `{"mode":"per_million_tokens","input_per_million_usd":2,"source":"operator"}`
	info := historicalBillRequest(t, "req-rollback", "price-v1", contract, 2000)
	info.PriceData.GroupRatioInfo.GroupRatio = 0.7
	RecordBillingPriceSnapshot(info, nil)

	before, err := model.GetBillingPriceSnapshot("req-rollback", "", "gpt-history")
	require.NoError(t, err)

	// 模拟回滚后同一 request_id 的迟到回调：只补结算，不改合同与版本。
	err = model.UpdateBillingPriceSnapshotSettlement("req-rollback", "", "gpt-history", model.SettlementPatch{
		UsageBreakdown: `{"prompt_tokens":100}`,
		PreConsumed:    2100,
		Settled:        2000,
		Refund:         100,
		Status:         model.BillingSnapshotStatusSettled,
	})
	require.NoError(t, err)

	after, err := model.GetBillingPriceSnapshot("req-rollback", "", "gpt-history")
	require.NoError(t, err)
	assert.Equal(t, "price-v1", after.PricingVersion)
	assert.Equal(t, before.PriceContract, after.PriceContract)
	assert.Equal(t, before.PriceContractHash, after.PriceContractHash)
	assert.Equal(t, before.GroupRatio, after.GroupRatio, "用户分组倍率必须保持冻结")
	assert.Equal(t, int64(2000), after.SettledQuota)

	var count int64
	require.NoError(t, db.Model(&model.BillingPriceSnapshot{}).
		Where("request_id = ?", "req-rollback").Count(&count).Error)
	assert.Equal(t, int64(1), count, "重复回调不得生成第二条可追溯凭证")
}

func TestHistoricalBillPaginationDoesNotReprice(t *testing.T) {
	historicalVoucherFixture(t)
	for i := 0; i < 3; i++ {
		version := "price-v1"
		if i == 2 {
			version = "price-v2"
		}
		RecordBillingPriceSnapshot(historicalBillRequest(t,
			"req-page-"+string(rune('a'+i)), version,
			`{"mode":"per_million_tokens","input_per_million_usd":1,"source":"operator"}`,
			int64(1000+i)), nil)
	}

	rows, err := model.ListBillingPriceSnapshots(5, 10)
	require.NoError(t, err)
	require.Len(t, rows, 3)
	for _, row := range rows {
		assert.NotEmpty(t, row.PriceContract, "分页查询返回的必须是冻结合同，不是当前价格")
		assert.NotEmpty(t, row.PriceContractHash)
		assert.Greater(t, row.SettledQuota, int64(0))
	}
}
