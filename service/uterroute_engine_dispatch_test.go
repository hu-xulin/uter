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
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// 65（UterRoute）拥有独立的快照/版本同步链路，不得进入共享 Uter 定价引擎；
// 64（Uter-API）仍走共享引擎且保持自己的 provider 身份。
func TestUterRouteIsDispatchedToDedicatedEngine(t *testing.T) {
	assert.False(t, usesUterCatalogPricingEngine(&model.Channel{Type: constant.ChannelTypeUterRoute}))
	assert.True(t, usesUterCatalogPricingEngine(&model.Channel{Type: constant.ChannelTypeUterAPI}))
	assert.False(t, usesUterCatalogPricingEngine(&model.Channel{Type: constant.ChannelTypeOpenAI}))
	// 原 helper 语义保持为“Uter.api 契约”，不得被 65 污染，避免误伤
	// 凭证槽回退与自动验证的既有分派。
	assert.False(t, isUterAPIPricingChannel(&model.Channel{Type: constant.ChannelTypeUterRoute}))
}

// providerID 参数化：未传显式值时默认 "uterapi"，显式传 "uterroute" 时
// 返回 "uterroute"。这是保住双身份（64=uterapi / 65=uterroute）的关键。
func TestResolveUterCatalogProviderID(t *testing.T) {
	assert.Equal(t, "uterapi", resolveUterCatalogProviderID())
	assert.Equal(t, "uterroute", resolveUterCatalogProviderID("uterroute"))
	assert.Equal(t, "uterapi", resolveUterCatalogProviderID(""))
}

// Legacy 渠道（非 65 类型）只要指向已配置的 Dreamrouter 端点，仍进入共享
// 引擎并落 "uterroute" 身份；但 65 类型即便指向同 host 也必须走专用链路，
// 不得被 host 回退拉回共享引擎。
func TestUterRouteHostFallbackExcludesDedicatedType(t *testing.T) {
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	previous := common.OptionMap[UterRouteUpstreamURLOption]
	t.Cleanup(func() { common.OptionMap[UterRouteUpstreamURLOption] = previous })
	common.OptionMap[UterRouteUpstreamURLOption] = "https://api.dreamrouter.ai"

	base := "https://api.dreamrouter.ai"
	legacy := &model.Channel{Type: constant.ChannelTypeOpenAI, BaseURL: &base}
	assert.True(t, usesUterCatalogPricingEngine(legacy))
	assert.Equal(t, "uterroute", catalogProviderIDForChannel(legacy))

	route := &model.Channel{Type: constant.ChannelTypeUterRoute, BaseURL: &base}
	assert.False(t, usesUterCatalogPricingEngine(route))
	assert.Equal(t, "uterroute", catalogProviderIDForChannel(route))

	api := &model.Channel{Type: constant.ChannelTypeUterAPI, BaseURL: &base}
	assert.True(t, usesUterCatalogPricingEngine(api))
	assert.Equal(t, "uterapi", catalogProviderIDForChannel(api))
}

// 类型 65 没有 GenericUpstreamBillingGroup option，必须回退到 UterRoute
// 自己的折扣组 option（GetUterRouteDiscountGroup），否则引擎会因 group 为空
// 而拒绝同步。
func TestGetGenericUpstreamBillingGroupUterRouteFallback(t *testing.T) {
	db := setupUterAPIFixDB(t)
	base := "https://api.dreamrouter.ai"
	channel := &model.Channel{
		Type: constant.ChannelTypeUterRoute, Name: "UterRoute", BaseURL: &base,
		Key: "sk-dreamrouter-test", Models: "gpt-5.4", Group: "default", Status: 1,
	}
	require.NoError(t, db.Create(channel).Error)

	previousGeneric := common.OptionMap[GenericUpstreamBillingGroupKey]
	previousRoute := common.OptionMap[UterRouteDiscountGroupOptionKey]
	t.Cleanup(func() {
		common.OptionMap[GenericUpstreamBillingGroupKey] = previousGeneric
		common.OptionMap[UterRouteDiscountGroupOptionKey] = previousRoute
	})
	common.OptionMap[GenericUpstreamBillingGroupKey] = ""
	common.OptionMap[UterRouteDiscountGroupOptionKey] = fmt.Sprintf(`{"%d":"default"}`, channel.Id)

	assert.Equal(t, "default", GetGenericUpstreamBillingGroup(channel.Id))
}

// 采购成本附加必须按 provider 取成本率：UterRoute 用 6.886 而非 1.0304，
// 否则账单侧采购成本会被低估约 6.68 倍。
func TestCurrentUterAPICreditChannelFactorForProvider(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	previousAPI := operation_setting.GetUterAPICreditPurchaseCostRate()
	previousRoute := operation_setting.GetUterRouteCreditPurchaseCostRate()
	t.Cleanup(func() {
		operation_setting.USDExchangeRate = previousRate
		operation_setting.SetUterAPICreditPurchaseCostRate(previousAPI)
		operation_setting.SetUterRouteCreditPurchaseCostRate(previousRoute)
	})
	operation_setting.USDExchangeRate = 7.3
	operation_setting.SetUterAPICreditPurchaseCostRate(1.0304)
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)

	expected, err := UterAPICreditUSDToRealUSDFactor(7.3, 6.886)
	require.NoError(t, err)
	actual, err := currentUterAPICreditChannelFactorForProvider("uterroute")
	require.NoError(t, err)
	assert.True(t, expected.Equal(actual), "UterRoute factor=%s expected=%s", actual.String(), expected.String())

	apiExpected, err := UterAPICreditUSDToRealUSDFactor(7.3, 1.0304)
	require.NoError(t, err)
	apiActual, err := currentUterAPICreditChannelFactorForProvider("uterapi")
	require.NoError(t, err)
	assert.True(t, apiExpected.Equal(apiActual), "UterAPI factor=%s expected=%s", apiActual.String(), apiExpected.String())
}

// quota_per_unit 注入：DreamRouter 的 /api/pricing 无该字段，引擎必须给
// UterRoute 注入默认 500000，否则全部模型走 RATIO_ONLY + needs_review 无法计费。
func TestUterCatalogQuotaPerUnitForProvider(t *testing.T) {
	assert.Equal(t, float64(500000), uterCatalogQuotaPerUnitForProvider("uterroute", genericQuotaPerUnit(GenericPricingEntry{}, &GenericPricingPayload{})))
	assert.Equal(t, float64(0), uterCatalogQuotaPerUnitForProvider("uterapi", genericQuotaPerUnit(GenericPricingEntry{}, &GenericPricingPayload{})))
}

// 采购合同是 Uter.api 标准的独立写入字段。UterRoute 复用同一 writer，但必须
// 读 6.886 而不是 1.0304，否则账单侧采购成本会系统性低估约 6.68 倍。
func TestAttachUterAPICreditGroupPurchaseCostForUterRouteMatchesUterAPI(t *testing.T) {
	withFXRate(t, 7.3)
	withCreditCostRate(t, 1.0304)
	previousRouteRate := operation_setting.GetUterRouteCreditPurchaseCostRate()
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)
	t.Cleanup(func() { operation_setting.SetUterRouteCreditPurchaseCostRate(previousRouteRate) })

	const group = "default"
	payload := &GenericPricingPayload{
		GroupRatio: map[string]float64{group: 0.8},
		Data: []GenericPricingEntry{{
			ModelName:   "claude-sonnet-5",
			BillingExpr: `tier("base", p * 3 + c * 15)`,
		}},
	}
	records := []model.ChannelOfficialPricingRecord{
		{ChannelId: 1, Provider: "uterapi", ModelName: "claude-sonnet-5"},
		{ChannelId: 2, Provider: "uterroute", ModelName: "claude-sonnet-5"},
	}
	for i, provider := range []string{"uterapi", "uterroute"} {
		require.NoError(t, attachUterAPICreditGroupPurchaseCostForProvider(
			records[i].ChannelId, group, payload, records[i:i+1], "", provider,
		))
		require.NotEmpty(t, records[i].PurchasePricing, "%s must carry an independent purchase contract", provider)

		var cost model.ChannelPurchaseCost
		require.NoError(t, common.UnmarshalJsonStr(records[i].PurchasePricing, &cost))
		require.False(t, cost.Verified, "auto-derived purchase cost must stay unverified")
		require.Contains(t, cost.Source, provider+":/api/pricing#group=default")

		rate := 1.0304
		if provider == "uterroute" {
			rate = 6.886
		}
		coeff := regexp.MustCompile(`p \* ([0-9.]+)`).FindStringSubmatch(cost.Pricing.BillingExpr)
		require.Len(t, coeff, 2, "%s purchase contract must keep a scaled input coefficient", provider)
		generated, err := strconv.ParseFloat(coeff[1], 64)
		require.NoError(t, err)
		// Group ratio is applied as a trailing multiplier on the whole tier;
		// the raw coefficient must already carry the provider's recharge rate.
		require.InDelta(t, 3*rate/7.3, generated, 1e-9)
		require.Contains(t, cost.Pricing.BillingExpr, "* 0.8",
			"%s purchase contract must still carry the upstream group ratio", provider)
	}

	require.NotEqual(t, records[0].PurchasePricing, records[1].PurchasePricing,
		"UterRoute and Uter.api must not share the same recharge cost basis")
}
