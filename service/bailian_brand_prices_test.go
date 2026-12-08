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
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/setting/operation_setting"
)

func withBailianCreditCostRate(t *testing.T, rate float64) {
	t.Helper()
	previous := operation_setting.GetUterBailianCreditPurchaseCostRate()
	operation_setting.SetUterBailianCreditPurchaseCostRate(rate)
	t.Cleanup(func() { operation_setting.SetUterBailianCreditPurchaseCostRate(previous) })
}

// 优特-百炼(68) 五价里的 ②优特官方价 / ③渠道原始价与 Claude 同构：
// CNY 帮助中心价先由 bailianPriceToUSD 按 USDExchangeRate 换成真美元（唯一
// 一次汇率换算），②取该真美元档位，③ = ② × 百炼充值成本率。③绝不能再
// 除一次汇率（那会把美元价再缩小约 1/6.68），也不复用其它渠道的成本率。
func TestBailianBrandPricesCNYToUSDThenCostRate(t *testing.T) {
	const rate = 6.68
	const costRate = 1.0 // 百炼默认充值成本率
	withBailianCreditCostRate(t, costRate)

	// CNY 10 / 30 / 0.5 per million -> USD 10/6.68, 30/6.68, 0.5/6.68。
	wantInput := 10.0 / rate
	wantOutput := 30.0 / rate
	wantCache := 0.5 / rate

	cases := []struct {
		name           string
		model          string
		provider       string
		wantCardSource string // ②来源档位：官网 Tiers 还是渠道档位
	}{
		{
			name:           "阿里系模型百炼即官网，②取官网价",
			model:          "qwen4-max",
			provider:       "qwen",
			wantCardSource: "official",
		},
		{
			name:           "非阿里系模型百炼是渠道，②取渠道一手价",
			model:          "deepseek-v4-pro",
			provider:       "deepseek",
			wantCardSource: "channel",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item := BailianModel{
				Model:             tc.model,
				Provider:          tc.provider,
				InferenceProvider: "aliyun-bailian",
				Prices: []BailianPriceRange{{
					RangeName: "Default",
					Prices: []BailianPrice{
						{Type: "input_token", Price: "10", PriceUnit: "每百万tokens", PriceName: "输入", TimeBand: "standard"},
						{Type: "output_token", Price: "30", PriceUnit: "每百万tokens", PriceName: "输出", TimeBand: "standard"},
						{Type: "input_token_cache", Price: "0.5", PriceUnit: "每百万tokens", PriceName: "缓存命中", TimeBand: "standard"},
					},
				}},
			}
			view := bailianOfficialPricing(item, BailianRegionBeijing, rate, 100)

			// ①官网官方价（阿里系）/ ④渠道销售价均已换算为 USD。
			require.NotNil(t, view.ChannelPrice, "渠道销售价必须存在")
			require.NotNil(t, view.ChannelPrice.InputPerMillionUSD)
			assert.InDelta(t, wantInput, view.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9,
				"CNY 10 必须 ÷ 6.68 换成美元，不能再二次缩放")

			require.NotNil(t, view.CardOriginalPrice, "②优特官方价必须生成")
			require.NotNil(t, view.CardOriginalPrice.InputPerMillionUSD)
			assert.InDelta(t, wantInput, view.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			assert.Equal(t, "card_original", view.CardOriginalPrice.RangeName)
			if tc.wantCardSource == "official" {
				require.NotEmpty(t, view.Tiers, "阿里系模型必须有官网 Tiers")
				assert.InDelta(t, view.Tiers[0].InputPerMillionUSD.Float64(),
					view.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			} else {
				assert.InDelta(t, view.ChannelPrice.InputPerMillionUSD.Float64(),
					view.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			}

			// ③渠道原始价 = ② × 充值成本率(1.0)，已换算 USD 不再除汇率。
			require.NotNil(t, view.ChannelOriginalPrice, "③渠道原始价必须生成")
			require.NotNil(t, view.ChannelOriginalPrice.InputPerMillionUSD)
			assert.InDelta(t, wantInput*costRate, view.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			require.NotNil(t, view.ChannelOriginalPrice.OutputPerMillionUSD)
			assert.InDelta(t, wantOutput*costRate, view.ChannelOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9)
			require.NotNil(t, view.ChannelOriginalPrice.CachePerMillionUSD)
			assert.InDelta(t, wantCache*costRate, view.ChannelOriginalPrice.CachePerMillionUSD.Float64(), 1e-9)
			assert.Equal(t, "channel_original", view.ChannelOriginalPrice.RangeName)
			// 成本率 1.0 时③与②等值，但不等于未换算的 CNY 原值。
			assert.InDelta(t, view.CardOriginalPrice.InputPerMillionUSD.Float64(),
				view.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
		})
	}
}

// ③必须随百炼自己的充值成本率整档缩放，与其它渠道成本率隔离，且不引入汇率。
func TestBailianChannelOriginalUsesBailianCostRateOnly(t *testing.T) {
	const rate = 6.68
	const costRate = 1.25
	withBailianCreditCostRate(t, costRate)
	// 其它渠道成本率保持默认，③不得被它们污染。
	operation_setting.SetUterAPICreditPurchaseCostRate(1.0304)
	operation_setting.SetUterClaudeCreditPurchaseCostRate(1.0304)
	operation_setting.SetUterGPTCreditPurchaseCostRate(1.0304)
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)

	item := BailianModel{
		Model:             "qwen4-max",
		Provider:          "qwen",
		InferenceProvider: "aliyun-bailian",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{
				{Type: "input_token", Price: "10", PriceUnit: "每百万tokens", TimeBand: "standard"},
				{Type: "output_token", Price: "30", PriceUnit: "每百万tokens", TimeBand: "standard"},
				{Type: "input_token_cache_creation_1h", Price: "4", PriceUnit: "每百万tokens", TimeBand: "standard"},
			},
		}},
	}
	view := bailianOfficialPricing(item, BailianRegionBeijing, rate, 100)

	require.NotNil(t, view.CardOriginalPrice)
	require.NotNil(t, view.ChannelOriginalPrice)
	// ②是已换算的真美元，不含成本率。
	assert.InDelta(t, 10.0/rate, view.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	// ③ = ② × 1.25，不是 × 1.0304/6.886，也不是再除一次汇率。
	assert.InDelta(t, (10.0/rate)*costRate, view.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, (30.0/rate)*costRate, view.ChannelOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, view.ChannelOriginalPrice.CreateCache1hPerMillionUSD)
	assert.InDelta(t, (4.0/rate)*costRate,
		view.ChannelOriginalPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)
}

// 无价格档位的行必须 fail-closed：②③留空，不臆造价格。
func TestBailianBrandPricesFailClosedWithoutTiers(t *testing.T) {
	view := bailianOfficialPricing(BailianModel{
		Model:             "mystery-model",
		Provider:          "unknown",
		InferenceProvider: "aliyun-bailian",
	}, BailianRegionBeijing, 6.68, 100)
	assert.Nil(t, view.CardOriginalPrice)
	assert.Nil(t, view.ChannelOriginalPrice)
}

// 充值成本率无效时 fail-closed：②保留，③留空，不臆造价格。
func TestBailianBrandPricesFailClosedOnInvalidCostRate(t *testing.T) {
	item := BailianModel{
		Model:             "qwen4-max",
		Provider:          "qwen",
		InferenceProvider: "aliyun-bailian",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{
				{Type: "input_token", Price: "10", PriceUnit: "每百万tokens", TimeBand: "standard"},
			},
		}},
	}
	for _, rate := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		withBailianCreditCostRate(t, rate)
		view := bailianOfficialPricing(item, BailianRegionBeijing, 6.68, 100)
		require.NotNil(t, view.CardOriginalPrice, "②不依赖充值成本率，仍应生成")
		assert.Nil(t, view.ChannelOriginalPrice, "成本率 %v 无效时③必须 fail-closed", rate)
	}
}

// setBailianBrandPrices 对 nil 视图不可 panic。
func TestSetBailianBrandPricesNilSafe(t *testing.T) {
	assert.NotPanics(t, func() { setBailianBrandPrices(nil, true) })
}

// ②/③必须是完整档位镜像：保留缓存写 1h、图片、音频等全部维度，
// 否则六价表各列维度不齐（与 Claude/Router 的维度完整性契约一致）。
func TestBailianBrandPricesKeepAllDimensions(t *testing.T) {
	withBailianCreditCostRate(t, 1.0)
	item := BailianModel{
		Model:             "qwen3.8-max",
		Provider:          "qwen",
		InferenceProvider: "aliyun-bailian",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{
				{Type: "input_token", Price: "2", PriceUnit: "每百万tokens", TimeBand: "standard"},
				{Type: "output_token", Price: "8", PriceUnit: "每百万tokens", TimeBand: "standard"},
				{Type: "input_token_cache_creation_1h", Price: "4", PriceUnit: "每百万tokens", TimeBand: "standard"},
				{Type: "input_token_cache_creation_12h", Price: "6", PriceUnit: "每百万tokens", TimeBand: "standard"},
			},
		}},
	}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 6.68, 100)
	require.NotNil(t, view.ChannelOriginalPrice)
	require.NotNil(t, view.CardOriginalPrice)
	assert.Equal(t, view.ChannelPrice.CreateCache1hPerMillionUSD,
		view.ChannelOriginalPrice.CreateCache1hPerMillionUSD,
		"③必须保留缓存写 1h 维度")
	assert.Equal(t, view.Tiers[0].CreateCache1hPerMillionUSD,
		view.CardOriginalPrice.CreateCache1hPerMillionUSD,
		"②必须保留缓存写 1h 维度")
	require.NotNil(t, view.CardOriginalPrice.CreateCache12hPerMillionUSD,
		"②必须保留缓存写 12h 维度")
	require.NotNil(t, view.ChannelOriginalPrice.CreateCache12hPerMillionUSD,
		"③必须保留缓存写 12h 维度")

	// 根因回归：②若只有平面 tier，以②为基准的批量定价会走
	// batchBaseFromTier，把 cc1h/cc12h 等维度静默丢弃。②必须同时带一条
	// 可执行表达式，让批量倍率逐系数缩放全部维度。
	require.NotEmpty(t, view.BillingExpr, "②优特官方价必须写入可执行 BillingExpr")
	assert.Equal(t, "EXECUTABLE", view.ExpressionStatus)
	assert.Contains(t, view.BillingExpr, "cc1h")
	assert.Contains(t, view.BillingExpr, "cc12h")
	assert.True(t, NormalizeUpstreamExpression(view.BillingExpr).Executable)
}
