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
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/setting/operation_setting"
)

// TestFXDirectionMismatchIsDisplayOnly 覆盖方案 §14「汇率方向错误」
// 场景：CNY 报价必须按 USDExchangeRate 做除法换算成 USD。方向写反（乘汇率）
// 会让金额差 50 倍，交叉核验必须判不一致；但官网官方价只用于展示，
// 不再把记录降为 NeedsReview，也不清空渠道计费契约。
//
// 这里断言的是完整链条：方向错 → 展示核验失败 → 计费链不受影响。
// 只断言换算函数返回值不够，因为换算函数正确并不代表核验路径真的用了它。
func TestFXDirectionMismatchIsDisplayOnly(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.25
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	// 基线是 USD：ModelRatio 5 × 2 = 10 USD/1M input，CompletionRatio 5 = 50 USD/1M output。
	withSynchronizedPricing(t, map[string]map[string]any{
		"ModelRatio":      {"cny-model": 5.0},
		"CompletionRatio": {"cny-model": 5.0},
	})
	baseline := synchronizedOfficialBaseline()
	require.Contains(t, baseline, normalizeModelMatchName("cny-model"))
	// 上游以人民币发布 72.5 CNY/1M，正确换算是 72.5 / 7.25 = 10 USD。
	correct := ChannelOfficialPricing{
		Unit:               "per_1m_token",
		SourceCurrency:     "CNY",
		NormalizedCurrency: "CNY",
		Tiers: []ChannelPricingTier{{
			InputPerMillionUSD:  moneyFromFloat(72.5),
			OutputPerMillionUSD: moneyFromFloat(362.5),
		}},
	}
	reason, ok := crossCheckOfficialPrice(correct, "cny-model", baseline)
	require.True(t, ok, "correct CNY->USD conversion must pass; got %q", reason)

	// 方向写反：72.5 × 7.25 = 525.625 USD，与基线 10 USD 相差 52 倍。
	wrongDirection := correct
	wrongDirection.Tiers = []ChannelPricingTier{{
		InputPerMillionUSD:  moneyFromFloat(72.5 * 7.25),
		OutputPerMillionUSD: moneyFromFloat(362.5 * 7.25),
	}}
	reason, ok = crossCheckOfficialPrice(wrongDirection, "cny-model", baseline)
	require.False(t, ok, "multiplying by the FX rate instead of dividing must be rejected")
	require.Contains(t, reason, "input price")

	// 端到端：官网官方价换算方向错误只影响展示，不再清空渠道计费契约。
	encoded, err := json.Marshal(&wrongDirection)
	require.NoError(t, err)
	const internalJSON = `{"mode":"per_1m_token","input_per_million_usd":10,"output_per_million_usd":50,"updated_at":1}`
	records := []ChannelOfficialPricingRecord{{
		ChannelId:         1,
		ModelName:         "cny-model",
		NormalizedPricing: string(encoded),
		InternalPricing:   internalJSON,
	}}
	applyOfficialCrossCheck(records)
	require.Equal(t, internalJSON, records[0].InternalPricing,
		"官网官方价展示错误不得影响渠道计费契约")

	var reviewed ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(records[0].NormalizedPricing), &reviewed))
	assert.False(t, reviewed.NeedsReview, "官方价换算只作展示，不参与审核判断")
	assert.Empty(t, reviewed.ReviewReasons)

	row := ChannelModelPricing{
		ChannelId: 1, ModelName: "cny-model",
		NormalizedPricing: records[0].NormalizedPricing,
		InternalPricing:   internalJSON,
		PricingStatus:     ChannelPricingStatusConfigured,
	}
	assert.Empty(t, ChannelPricingBillableReason(row, "", time.Now()),
		"唯一计费门禁只看渠道计费契约与 pricing_status")
}

// TestFXConversionIsIdempotentAcrossRepeatedSyncs 覆盖方案 §14「汇率重复换算」：
// 同一条 CNY 记录连续核验/写入不得被反复除以汇率。第二次核验必须仍然通过，
// 且落库金额与第一次完全一致。
func TestFXConversionIsIdempotentAcrossRepeatedSyncs(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.25
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	withSynchronizedPricing(t, map[string]map[string]any{
		"ModelRatio":      {"cny-model": 5.0},
		"CompletionRatio": {"cny-model": 5.0},
	})
	baseline := synchronizedOfficialBaseline()
	view := ChannelOfficialPricing{
		Unit:               "per_1m_token",
		SourceCurrency:     "CNY",
		NormalizedCurrency: "CNY",
		Tiers: []ChannelPricingTier{{
			InputPerMillionUSD:  moneyFromFloat(72.5),
			OutputPerMillionUSD: moneyFromFloat(362.5),
		}},
	}
	first, firstOK := crossCheckOfficialPrice(view, "cny-model", baseline)
	require.True(t, firstOK, first)

	// 第二次核验同一个 view：金额不得被再次换算。
	second, secondOK := crossCheckOfficialPrice(view, "cny-model", baseline)
	require.True(t, secondOK, "repeated cross-check must stay consistent; got %q", second)
	assert.Equal(t, "72.5", view.Tiers[0].InputPerMillionUSD.String(),
		"cross-check must not rewrite the stored raw amount")
	assert.Equal(t, "362.5", view.Tiers[0].OutputPerMillionUSD.String(),
		"cross-check must not rewrite the stored raw amount")

	// 用 Upsert 走完整写入路径两次，落库金额必须稳定（不累积换算）。
	setupOfficialEvidenceDB(t)
	record := ChannelOfficialPricingRecord{
		ChannelId: 911, Provider: "test-provider", ModelProvider: "cny", ModelName: "cny-idem",
		Currency: "CNY", OfficialPricing: `{"input":72.5,"output":362.5}`,
		NormalizedPricing: mustMarshalString(t, view),
		Source:            "official", FetchedAt: time.Now().Unix(),
	}
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	firstRow, err := GetChannelModelPricing(911, "cny-idem")
	require.NoError(t, err)

	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	secondRow, err := GetChannelModelPricing(911, "cny-idem")
	require.NoError(t, err)

	var firstView, secondView ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(firstRow.NormalizedPricing), &firstView))
	require.NoError(t, json.Unmarshal([]byte(secondRow.NormalizedPricing), &secondView))
	require.Len(t, firstView.Tiers, 1)
	require.Len(t, secondView.Tiers, 1)
	assert.Equal(t, firstView.Tiers[0].InputPerMillionUSD.String(), secondView.Tiers[0].InputPerMillionUSD.String(),
		"repeated sync must not convert the same CNY amount twice")
	assert.Equal(t, firstView.Tiers[0].OutputPerMillionUSD.String(), secondView.Tiers[0].OutputPerMillionUSD.String(),
		"repeated sync must not convert the same CNY amount twice")
}

// mustMarshalString 是测试内的 JSON 序列化助手：序列化失败直接终止测试，
// 不允许用空串继续跑出「假通过」。
func mustMarshalString(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	require.NoError(t, err)
	return string(encoded)
}
