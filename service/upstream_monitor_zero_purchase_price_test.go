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
)

func setupProbePurchaseDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.ChannelModelPricing{}))
	prev := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = prev })
	return db
}

func insertPurchaseRow(t *testing.T, db *gorm.DB, channelID int, name, purchase string) {
	t.Helper()
	row := model.ChannelModelPricing{
		ChannelId:       channelID,
		Provider:        "internal",
		ModelName:       name,
		Currency:        "USD",
		OfficialPricing: `{}`,
		PurchasePricing: purchase,
		PricingStatus:   model.ChannelPricingStatusConfigured,
	}
	require.NoError(t, db.Create(&row).Error)
}

// 只有「运营已确认 + 输入/输出价都明确为 0」的采购记录才能解除 4 token 上限。
func TestMonitorZeroPurchasePriceRelaxesTokenCap(t *testing.T) {
	db := setupProbePurchaseDB(t)
	insertPurchaseRow(t, db, 23, "groq-gpt-oss-120b",
		`{"verified":true,"source":"operator-confirmed","pricing":{"mode":"per_million_tokens","input_per_million_usd":0,"output_per_million_usd":0}}`)

	price, ok := monitorProbePurchasePrice(23, "groq-gpt-oss-120b")
	require.True(t, ok)
	assert.True(t, price.zeroCost)

	cfg := UpstreamProbeConfig{ChannelID: 23, Model: "groq-gpt-oss-120b"}
	budget, allowed := probePromptBudget(cfg, "1+1=", probeBudgetChatStandard)
	assert.True(t, allowed)
	assert.Equal(t, probeBudgetChatStandard, budget, "免费模型不应被压缩到未知价的 4 token")
}

// 输入空间矩阵：缺任一项、未确认、非零、错渠道、错模型都必须 fail-closed。
func TestMonitorZeroPurchasePriceFailsClosed(t *testing.T) {
	cases := []struct {
		name      string
		channelID int
		model     string
		purchase  string
	}{
		{"未确认", 23, "groq-gpt-oss-120b", `{"verified":false,"pricing":{"mode":"per_million_tokens","input_per_million_usd":0,"output_per_million_usd":0}}`},
		{"缺输出价", 23, "groq-gpt-oss-120b", `{"verified":true,"pricing":{"mode":"per_million_tokens","input_per_million_usd":0}}`},
		{"非零价", 23, "groq-gpt-oss-120b", `{"verified":true,"pricing":{"mode":"per_million_tokens","input_per_million_usd":0,"output_per_million_usd":0.6}}`},
		{"空记录", 23, "groq-gpt-oss-120b", ``},
		{"坏 JSON", 23, "groq-gpt-oss-120b", `not-json`},
		{"错渠道", 999, "groq-gpt-oss-120b", `{"verified":true,"pricing":{"mode":"per_million_tokens","input_per_million_usd":0,"output_per_million_usd":0}}`},
		{"错模型", 23, "other-model", `{"verified":true,"pricing":{"mode":"per_million_tokens","input_per_million_usd":0,"output_per_million_usd":0}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := setupProbePurchaseDB(t)
			localModel := tc.model
			if tc.name == "错模型" || tc.name == "错渠道" {
				localModel = "groq-gpt-oss-120b"
			}
			insertPurchaseRow(t, db, 23, localModel, tc.purchase)
			_, ok := monitorProbePurchasePrice(tc.channelID, tc.model)
			assert.False(t, ok, tc.name)
			budget, allowed := probePromptBudget(
				UpstreamProbeConfig{ChannelID: tc.channelID, Model: tc.model},
				"1+1=", probeBudgetChatStandard)
			assert.Equal(t, probeBudgetChatStandard, budget, tc.name)
			assert.True(t, allowed, "方案 B：未知价由累计预算约束，不再压缩到 4 token")
		})
	}
}
