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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// TestGenericGroupPurchaseCostEmitsDisplayTier 锁定 Uter-Claude / Uter-GPT 这类
// 走 generic 目录的渠道：⑤优特进价不能只有 billing_expr。
//
// 前端 formatPurchaseCost 只读 pricing.tiers[0]、各计费模式标量或
// input/output_per_million_usd，**不解析表达式**（表达式系数不是价格身份）。
// 后端此前只下发 BillingExpr，六价预览的「优特进价」列因此恒显示「未配置」，
// 运营看到的现象是「进价没生成」，而数据库里其实有完整契约。修复必须发生在
// 写入侧：用 ②③④ 共用的同一个「表达式→档位」入口把首档金额一并落库。
func TestGenericGroupPurchaseCostEmitsDisplayTier(t *testing.T) {
	// 上游 Claude 官方标价：input $5 / output $25 / cache read $0.5 /
	// cache write $6.25 / 1h cache write $10 per 1M tokens。
	// 两个因子取自 2002 的真实落库契约：fx = 充值成本率 ÷ USD汇率
	// （Uter Select 0.212 ÷ 6.886），ratio = 上游分组倍率 0.9。
	expr := `tier("standard", p * 5 + cr * 0.5 + cc * 6.25 + cc1h * 10 + c * 25)`
	const fx = 0.03080418536
	const ratio = 0.9

	payload := &GenericPricingPayload{
		Data:       []GenericPricingEntry{{ModelName: "claude-opus-4-6", BillingExpr: expr}},
		GroupRatio: map[string]float64{"Claude-kiro": ratio},
	}
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 2002, Provider: UterClaudeProviderID, ModelName: "claude-opus-4-6",
	}}

	attachGenericGroupPurchaseCost(2002, "Claude-kiro", payload, records, "", fx)

	cost := model.ParseChannelPurchaseCost(records[0].PurchasePricing)
	require.NotNil(t, cost, "⑤优特进价必须写入")
	assert.Contains(t, cost.Pricing.BillingExpr, "0.1540209268",
		"计费契约仍必须是「上游表达式 × 充值成本率÷汇率 × 上游分组倍率」")
	assert.Contains(t, cost.Pricing.BillingExpr, "* 0.9")

	require.Len(t, cost.Pricing.Tiers, 1,
		"⑤必须同时下发首档金额，否则前端无法在「优特进价」列显示数值")
	tier := cost.Pricing.Tiers[0]
	assert.Equal(t, "per_1m_token", tier.Unit)

	scale := fx * ratio
	require.NotNil(t, tier.InputUSDPerMillion)
	assert.InDelta(t, 5*scale, tier.InputUSDPerMillion.Float64(), 1e-9)
	require.NotNil(t, tier.OutputUSDPerMillion)
	assert.InDelta(t, 25*scale, tier.OutputUSDPerMillion.Float64(), 1e-9)
	require.NotNil(t, tier.CacheUSDPerMillion)
	assert.InDelta(t, 0.5*scale, tier.CacheUSDPerMillion.Float64(), 1e-9)
	require.NotNil(t, tier.CreateCacheUSDPerMillion)
	assert.InDelta(t, 6.25*scale, tier.CreateCacheUSDPerMillion.Float64(), 1e-9)

	// 展示档位是派生值，不能反过来改变计费真源：契约仍然通过官方校验，
	// Verified 保持 false（上游分组报价是待核估算，needs_review 由
	// pricing_status 阻断，与本次补展示无关）。
	assert.NoError(t, model.ValidateChannelPurchaseCost(cost))
	assert.False(t, cost.Verified,
		"不能借补展示绕过采购成本真实性门禁")
}

// TestGenericGroupPurchaseCostDisplayTierFailsClosed 锁定「解析不出首档就不写
// 金额」：只有输出维度、没有输入基准的表达式，档位保持为空，前端继续显示
// 「未配置」，绝不用 ③渠道原价或 ④渠道售价回填成看起来有价格。
func TestGenericGroupPurchaseCostDisplayTierFailsClosed(t *testing.T) {
	payload := &GenericPricingPayload{
		Data: []GenericPricingEntry{{
			ModelName:   "output-only-model",
			BillingExpr: `tier("standard", c * 25)`,
		}},
		GroupRatio: map[string]float64{"Claude-kiro": 0.5},
	}
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 2002, Provider: UterClaudeProviderID, ModelName: "output-only-model",
	}}

	attachGenericGroupPurchaseCost(2002, "Claude-kiro", payload, records, "", 1)

	cost := model.ParseChannelPurchaseCost(records[0].PurchasePricing)
	require.NotNil(t, cost, "表达式本身仍要写入，计费不能因为展示缺口而中断")
	assert.Empty(t, cost.Pricing.Tiers,
		"没有输入基准时不得写入金额，否则会把未知形态伪装成已知单价")
}

// TestGenericGroupPurchaseCostDisplayTierMatchesCardOriginal 锁定展示档位与
// 计费契约同源：⑤优特进价的金额永远是「②渠道原价 × 充值成本率 ÷ 汇率 ×
// 上游分组倍率」，不能另取 group_ratio 重算，否则同一模型的进价会与契约脱钩。
//
// 金额一律由 ②渠道原价同一个解析入口（factor=1 的首档系数）乘以写入时使用的
// 同一个因子得到，这样 ②/④/⑤ 不会各持一套缩放口径。
func TestGenericGroupPurchaseCostDisplayTierMatchesCardOriginal(t *testing.T) {
	expr := `tier("standard", p * 3 + cr * 0.3 + cc * 3.75 + c * 15)`
	const ratio = 0.25
	const fx = 1.4

	payload := &GenericPricingPayload{
		Data:       []GenericPricingEntry{{ModelName: "claude-haiku-4-5", BillingExpr: expr}},
		GroupRatio: map[string]float64{"Claude-kiro": ratio},
	}
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 2002, Provider: UterClaudeProviderID, ModelName: "claude-haiku-4-5",
	}}

	attachGenericGroupPurchaseCost(2002, "Claude-kiro", payload, records, "", fx)

	cost := model.ParseChannelPurchaseCost(records[0].PurchasePricing)
	require.NotNil(t, cost)
	require.Len(t, cost.Pricing.Tiers, 1)

	// ②渠道原价：同一个表达式在 factor=1 下的首档系数。
	cardTier, ok := upstreamExpressionTier(expr, 1, "card_original")
	require.True(t, ok)
	require.NotNil(t, cardTier.InputPerMillionUSD)
	require.NotNil(t, cardTier.OutputPerMillionUSD)

	scale := fx * ratio
	tier := cost.Pricing.Tiers[0]
	require.NotNil(t, tier.InputUSDPerMillion)
	assert.InDelta(t,
		cardTier.InputPerMillionUSD.Float64()*scale,
		tier.InputUSDPerMillion.Float64(), 1e-9,
		"⑤首档 input 必须等于 ② × 成本率÷汇率 × 分组倍率")
	require.NotNil(t, tier.OutputUSDPerMillion)
	assert.InDelta(t,
		cardTier.OutputPerMillionUSD.Float64()*scale,
		tier.OutputUSDPerMillion.Float64(), 1e-9)
	require.NotNil(t, tier.CacheUSDPerMillion)
	assert.InDelta(t, 0.3*scale, tier.CacheUSDPerMillion.Float64(), 1e-9)
	require.NotNil(t, tier.CreateCacheUSDPerMillion)
	assert.InDelta(t, 3.75*scale, tier.CreateCacheUSDPerMillion.Float64(), 1e-9)
}

// TestGenericGroupPurchaseCostDisplayTierKeepsPerUnitShape 锁定按秒计费的模型：
// ⑤档位必须是 per_second + per_unit_usd，不能被拍平成 token 价格，否则任务型
// 模型的进价会在界面上显示成「每百万 token」。
func TestGenericGroupPurchaseCostDisplayTierKeepsPerUnitShape(t *testing.T) {
	payload := &GenericPricingPayload{
		Data: []GenericPricingEntry{{
			ModelName:   "video-model",
			BillingExpr: `tier("720p", duration * 0.5)`,
		}},
		GroupRatio: map[string]float64{"Claude-kiro": 0.4},
	}
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 2002, Provider: UterClaudeProviderID, ModelName: "video-model",
	}}

	attachGenericGroupPurchaseCost(2002, "Claude-kiro", payload, records, "", 1)

	cost := model.ParseChannelPurchaseCost(records[0].PurchasePricing)
	require.NotNil(t, cost)
	require.Len(t, cost.Pricing.Tiers, 1)
	tier := cost.Pricing.Tiers[0]
	assert.Equal(t, "per_second", tier.Unit)
	require.NotNil(t, tier.PerUnitUSD)
	assert.InDelta(t, 0.5*0.4, tier.PerUnitUSD.Float64(), 1e-9)
	assert.Nil(t, tier.InputUSDPerMillion,
		"按秒计费不得同时写 token 金额，否则同一档位会出现两种计量单位")
}

// TestGenericGroupPurchaseCostDisplayTierIsJSONStable 保证档位随采购契约一起
// 序列化：预览接口直接把 purchase_pricing 原样透传给前端，字段名必须落在
// ChannelInternalPricingTier 的既有 json tag 上，不能另造一套。
func TestGenericGroupPurchaseCostDisplayTierIsJSONStable(t *testing.T) {
	payload := &GenericPricingPayload{
		Data: []GenericPricingEntry{{
			ModelName:   "claude-opus-4-6",
			BillingExpr: `tier("standard", p * 5 + c * 25)`,
		}},
		GroupRatio: map[string]float64{"Claude-kiro": 0.5},
	}
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 2002, Provider: UterClaudeProviderID, ModelName: "claude-opus-4-6",
	}}
	attachGenericGroupPurchaseCost(2002, "Claude-kiro", payload, records, "", 1)

	var decoded map[string]any
	require.NoError(t, common.UnmarshalJsonStr(records[0].PurchasePricing, &decoded))
	pricing, ok := decoded["pricing"].(map[string]any)
	require.True(t, ok)
	tiers, ok := pricing["tiers"].([]any)
	require.True(t, ok, "purchase_pricing.pricing.tiers 必须存在")
	require.Len(t, tiers, 1)
	first, ok := tiers[0].(map[string]any)
	require.True(t, ok)
	assert.Contains(t, first, "input_per_million_usd")
	assert.Contains(t, first, "output_per_million_usd")
	assert.Equal(t, "per_1m_token", first["unit"])
}
