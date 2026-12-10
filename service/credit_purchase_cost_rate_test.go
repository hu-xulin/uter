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

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

func withRouteCreditCostRate(t *testing.T, rate float64) {
	t.Helper()
	previous := operation_setting.GetUterRouteCreditPurchaseCostRate()
	operation_setting.SetUterRouteCreditPurchaseCostRate(rate)
	t.Cleanup(func() { operation_setting.SetUterRouteCreditPurchaseCostRate(previous) })
}

// Uter Route must use its own select-configured recharge rate (6.886), never
// the Uter.api subscription rate (1.0304). Same engine, different cost basis.
func TestApplyCreditExchangeRateUterRouteUsesSelectRate(t *testing.T) {
	withFXRate(t, 7.3)
	withCreditCostRate(t, 1.0304)
	withRouteCreditCostRate(t, 6.886)

	record := fxTestRecord(t,
		model.ChannelInternalPricing{
			Mode:               model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: model.MoneyFromFloatPtr(fxTestFloat(10)),
		},
		model.ChannelOfficialPricing{
			Currency: "USD", Unit: "per_1m_token",
			ChannelPrice: &model.ChannelPricingTier{
				InputPerMillionUSD: model.MoneyFromFloatPtr(fxTestFloat(1)),
			},
		},
	)
	records := []model.ChannelOfficialPricingRecord{record}
	require.NoError(t, applyUterAPICreditExchangeRateForProvider(records, "uterroute"))

	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
	// 2026-12-10 新口径：④渠道售价 = ②×分组折扣÷USD汇率，不再包含充值成本率。
	// 1 ÷ 7.3 ≈ 0.136986；旧口径的成本率÷汇率 ≈ 0.943288 只能用于⑤优特进价。
	require.InDelta(t, 1/7.3, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	// 成本率按 provider 独立配置，只进入⑤的换算因子，不能混入④。
	factor, err := currentUterAPICreditChannelFactorForProvider("uterroute")
	require.NoError(t, err)
	require.InDelta(t, 6.886/7.3, factor.InexactFloat64(), 1e-9)
}

func TestApplyCreditExchangeRateUterAPIUsesSubscriptionRate(t *testing.T) {
	withFXRate(t, 7.3)
	withCreditCostRate(t, 1.0304)
	withRouteCreditCostRate(t, 6.886)

	record := fxTestRecord(t,
		model.ChannelInternalPricing{Mode: model.ChannelPricingModePerMillionTokens},
		model.ChannelOfficialPricing{
			Currency: "USD", Unit: "per_1m_token",
			ChannelPrice: &model.ChannelPricingTier{
				InputPerMillionUSD: model.MoneyFromFloatPtr(fxTestFloat(1)),
			},
		},
	)
	records := []model.ChannelOfficialPricingRecord{record}
	require.NoError(t, applyUterAPICreditExchangeRateForProvider(records, "uterapi"))

	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
	require.InDelta(t, 1.0304/7.3, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
}

func TestUterAPICreditUSDToRealUSDFactorForProvider(t *testing.T) {
	previousAPI := operation_setting.GetUterAPICreditPurchaseCostRate()
	previousRoute := operation_setting.GetUterRouteCreditPurchaseCostRate()
	previousClaude := operation_setting.GetUterClaudeCreditPurchaseCostRate()
	previousGPT := operation_setting.GetUterGPTCreditPurchaseCostRate()
	t.Cleanup(func() {
		operation_setting.SetUterAPICreditPurchaseCostRate(previousAPI)
		operation_setting.SetUterRouteCreditPurchaseCostRate(previousRoute)
		operation_setting.SetUterClaudeCreditPurchaseCostRate(previousClaude)
		operation_setting.SetUterGPTCreditPurchaseCostRate(previousGPT)
	})
	operation_setting.SetUterAPICreditPurchaseCostRate(1.0304)
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)
	operation_setting.SetUterClaudeCreditPurchaseCostRate(2.5)
	operation_setting.SetUterGPTCreditPurchaseCostRate(3.5)
	previousFX := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.3
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousFX })

	cases := []struct {
		provider string
		want     float64
	}{
		{"uterroute", 6.886 / 7.3},
		{"uterclaude", 2.5 / 7.3},
		{"utergpt", 3.5 / 7.3},
		{"uterapi", 1.0304 / 7.3},
	}
	for _, tc := range cases {
		t.Run(tc.provider, func(t *testing.T) {
			factor, err := currentUterAPICreditUSDToRealUSDFactorForProvider(tc.provider)
			require.NoError(t, err)
			require.InDelta(t, tc.want, factor.InexactFloat64(), 1e-9)
		})
	}
}

func TestApplyCreditExchangeRateUterAPIFamilyUsesOwnRates(t *testing.T) {
	withFXRate(t, 7.3)
	withCreditCostRate(t, 1.0304)
	withRouteCreditCostRate(t, 6.886)
	previousClaude := operation_setting.GetUterClaudeCreditPurchaseCostRate()
	previousGPT := operation_setting.GetUterGPTCreditPurchaseCostRate()
	t.Cleanup(func() {
		operation_setting.SetUterClaudeCreditPurchaseCostRate(previousClaude)
		operation_setting.SetUterGPTCreditPurchaseCostRate(previousGPT)
	})
	operation_setting.SetUterClaudeCreditPurchaseCostRate(2.5)
	operation_setting.SetUterGPTCreditPurchaseCostRate(3.5)

	cases := []struct {
		provider string
		costRate float64
	}{
		{"uterclaude", 2.5},
		{"utergpt", 3.5},
	}
	for _, tc := range cases {
		t.Run(tc.provider, func(t *testing.T) {
			record := fxTestRecord(t,
				model.ChannelInternalPricing{Mode: model.ChannelPricingModePerMillionTokens},
				model.ChannelOfficialPricing{
					Currency: "USD", Unit: "per_1m_token",
					ChannelPrice: &model.ChannelPricingTier{
						InputPerMillionUSD: model.MoneyFromFloatPtr(fxTestFloat(1)),
					},
				},
			)
			records := []model.ChannelOfficialPricingRecord{record}
			require.NoError(t, applyUterAPICreditExchangeRateForProvider(records, tc.provider))

			var official model.ChannelOfficialPricing
			require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
			// ④对所有品牌统一为纯汇率因子，provider 各自的充值成本率不再进入④。
			require.InDelta(t, 1/7.3, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
			// provider 独立成本率仍必须在⑤的换算因子中生效，否则不同品牌的采购价会串味。
			factor, err := currentUterAPICreditChannelFactorForProvider(tc.provider)
			require.NoError(t, err)
			require.InDelta(t, tc.costRate/7.3, factor.InexactFloat64(), 1e-9)
		})
	}
}
