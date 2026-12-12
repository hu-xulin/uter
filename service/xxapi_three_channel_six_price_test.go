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
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// setSixPriceCostRateForProvider 设置指定 provider 的充值成本率并在测试后恢复。
// 三个品牌渠道各有独立的成本率设置，不能互相串味。
func setSixPriceCostRateForProvider(t *testing.T, provider string, rate float64) {
	t.Helper()
	var previous float64
	var restore func(float64)
	switch provider {
	case "uterapi":
		previous = operation_setting.GetUterAPICreditPurchaseCostRate()
		restore = operation_setting.SetUterAPICreditPurchaseCostRate
	case "uterclaude":
		previous = operation_setting.GetUterClaudeCreditPurchaseCostRate()
		restore = operation_setting.SetUterClaudeCreditPurchaseCostRate
	case "utergpt":
		previous = operation_setting.GetUterGPTCreditPurchaseCostRate()
		restore = operation_setting.SetUterGPTCreditPurchaseCostRate
	case "uterroute":
		previous = operation_setting.GetUterRouteCreditPurchaseCostRate()
		restore = operation_setting.SetUterRouteCreditPurchaseCostRate
	default:
		t.Fatalf("unexpected six-price provider %q", provider)
	}
	restore(rate)
	t.Cleanup(func() { restore(previous) })
}

// tierExprForSixPrice 生成一个以 b 为输入首档系数的单档 tier 表达式。
func tierExprForSixPrice(b float64) string {
	base := strconv.FormatFloat(b, 'f', -1, 64)
	out := strconv.FormatFloat(b*5, 'f', -1, 64)
	return fmt.Sprintf(`tier("standard", p * %s + c * %s)`, base, out)
}

// 用户 2026-12-12 六价口径的三渠道回归锁：
//
//	②面值原价 = billing_expr 首档系数原值
//	③优特原价 = ②
//	④渠道售价 = ② × group_ratio ÷ USD汇率（不含充值成本率）
//	⑤优特进价 = ④ × 充值成本率（成本率全链路仅此一次）
//
// 本测试分别锁定 UTER-API / UTER-CLAUDE / UTER-GPT 三份独立规范的金标准换算层数值，
// 仅做并行回归调度；每个 provider 的成本率、价格行与断言仍各取各的独立真源。
func TestXXAPIThreeChannelSixPriceGoldStandard(t *testing.T) {
	const fxRate = 6.69
	withFXRate(t, fxRate)

	cases := []struct {
		name     string
		provider string
		group    string
		ratio    float64
		base     float64 // 面值原价 b（输入维度首档系数）
		costRate float64 // 该 provider 充值成本率
	}{
		// want④ = b×r÷A；want⑤ = b×r×c÷A（c 只出现一次）。
		{name: "优特-API/Claude-企业 r5", provider: "uterapi", group: "Claude-企业", ratio: 5, base: 5, costRate: 1.0304},
		{name: "优特-Claude/Claude-企业 r5", provider: "uterclaude", group: "Claude-企业", ratio: 5, base: 5, costRate: 2.5},
		{name: "优特-GPT/Codex Pro r0.4", provider: "utergpt", group: "Codex Pro", ratio: 0.4, base: 10, costRate: 3.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setSixPriceCostRateForProvider(t, tc.provider, tc.costRate)

			expr := tierExprForSixPrice(tc.base)
			officialView := model.ChannelOfficialPricing{Currency: "USD", Unit: "per_1m_token", BillingExpr: expr}
			// ②面值原价由记录生成阶段从 billing_expr 首档写入（canWriteUterOfficialPrice）。
			setBrandedCardOriginalPrice(&officialView, expr, tc.provider)
			require.NotNil(t, officialView.CardOriginalPrice, "构造阶段应写入②")
			record := fxTestRecord(t,
				model.ChannelInternalPricing{Mode: model.ChannelPricingModeTieredExpr, BillingExpr: expr},
				officialView,
			)
			records := []model.ChannelOfficialPricingRecord{record}
			applyGroupRatioToRecord(&records[0], tc.group, tc.ratio)
			require.NoError(t, applyUterAPICreditExchangeRateForProvider(records, tc.provider))

			official := decodeXXAPIOfficial(t, records[0])
			// ②面值原价与③优特原价都必须是首档原值，不乘倍率/成本率/汇率。
			require.NotNil(t, official.CardOriginalPrice, "②面值原价必须写入")
			assert.InDelta(t, tc.base, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			require.NotNil(t, official.ChannelOriginalPrice, "③优特原价必须写入")
			assert.InDelta(t, tc.base, official.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			// ④渠道售价 = 面值原价×分组倍率÷汇率，不含成本率（用 provider 各自成本率不同来验证不串味）。
			wantChannel := tc.base * tc.ratio / fxRate
			require.NotNil(t, official.ChannelPrice)
			assert.InDelta(t, wantChannel, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9,
				"④渠道售价必须是 面值原价×分组倍率÷汇率，不得含充值成本率")
			// ⑤优特进价的换算因子是 成本率÷汇率（成本率只出现一次）。
			factor, err := currentUterAPICreditChannelFactorForProvider(tc.provider)
			require.NoError(t, err)
			assert.InDelta(t, tc.costRate/fxRate, factor.InexactFloat64(), 1e-9)
		})
	}
}
