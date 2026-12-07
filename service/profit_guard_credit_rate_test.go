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

	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// 利润守卫必须按 provider 取充值成本率：UterRoute 的采购快照用 6.886，
// Uter.api 用 1.0304。否则引擎切换后 UterRoute 的毛利被系统性高估。
func TestRuntimeProfitGuardCreditCostRateByProvider(t *testing.T) {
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

	cases := []struct {
		provider string
		want     float64
	}{
		{"uterroute", 6.886},
		{"uterclaude", 2.5},
		{"utergpt", 3.5},
		{"uterapi", 1.0304},
		{"", 1.0304},
	}
	for _, tc := range cases {
		t.Run(tc.provider, func(t *testing.T) {
			info := &relaycommon.RelayInfo{ChannelPricingProvider: tc.provider}
			assert.Equal(t, tc.want, runtimeProfitGuardCreditCostRate(info))
		})
	}
}
