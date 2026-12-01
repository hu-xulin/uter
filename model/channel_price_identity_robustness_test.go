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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	billing_setting "github.com/uter-ai/uter/setting/billing_setting"
)

// 本文件锁定「表达式占位价劫持」事故链的读侧守卫，并覆盖定价展示契约的
// 极端/边界输入。全部为纯函数或隔离内存库，不访问生产库。

func TestChannelPricePreferredMatrix(t *testing.T) {
	abs := func(usd float64) channelInternalPrice {
		return channelInternalPrice{quotaType: 0, inputUSD: usd}
	}
	expr := channelInternalPrice{quotaType: 4, inputUSD: 1, billingExpr: `tier("x", p*1)`}

	tests := []struct {
		name      string
		candidate channelInternalPrice
		previous  channelInternalPrice
		want      bool
	}{
		{name: "absolute beats expression placeholder", candidate: abs(6.6), previous: expr, want: true},
		{name: "expression never beats absolute", candidate: expr, previous: abs(6.6), want: false},
		{name: "lower absolute wins", candidate: abs(3.3), previous: abs(6.6), want: true},
		{name: "higher absolute loses", candidate: abs(9.9), previous: abs(6.6), want: false},
		{name: "equal absolute keeps incumbent", candidate: abs(6.6), previous: abs(6.6), want: false},
		{name: "two expressions keep incumbent", candidate: expr, previous: expr, want: false},
		{name: "expression with smaller placeholder still loses", candidate: channelInternalPrice{quotaType: 4, inputUSD: 0.01}, previous: abs(0.1), want: false},
		{name: "zero absolute beats expression", candidate: abs(0), previous: expr, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, channelPricePreferred(tc.candidate, tc.previous))
		})
	}
}

func TestChannelPriceDisplayViewNeverLeaksInternalMode(t *testing.T) {
	t.Run("tiered expr stays quota 0 on wire with expr fields", func(t *testing.T) {
		view := channelPriceDisplayView("m", channelInternalPrice{
			quotaType:   4,
			billingExpr: `tier("base", p*5 + c*10)`,
			status:      ChannelPricingStatusConfigured,
		})
		require.Equal(t, 0, view.QuotaType, "internal mode 4 must not leak")
		require.Equal(t, billing_setting.BillingModeTieredExpr, view.BillingMode)
		require.NotEmpty(t, view.BillingExpr)
	})

	t.Run("review-only row carries no billable price", func(t *testing.T) {
		view := channelPriceDisplayView("m", channelInternalPrice{
			quotaType: -1,
			status:    ChannelPricingStatusNeedsReview,
		})
		require.Equal(t, -1, view.QuotaType)
	})

	t.Run("per-minute and per-second keep their wire types", func(t *testing.T) {
		require.Equal(t, 2, channelPriceDisplayView("m", channelInternalPrice{quotaType: 2, perSecondUSD: 0.02}).QuotaType)
		require.Equal(t, 3, channelPriceDisplayView("m", channelInternalPrice{quotaType: 3, perMinuteUSD: 1.2}).QuotaType)
	})
}

func TestLoadChannelInternalPricesIgnoresMalformedAndDisabledRows(t *testing.T) {
	setupChannelModelPricingDB(t)

	// 构造 1 个启用渠道 + 1 个禁用渠道，各带一条价格行。
	enabledRatio, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(float64Ptr(10)),
		OutputUSDPerMillion: MoneyFromFloatPtr(float64Ptr(50)),
	})
	require.NoError(t, err)

	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		{ChannelId: 101, Provider: "uterroute", ModelName: "enabled-m", Currency: "USD",
			InternalPricing: string(enabledRatio), Source: "uterroute-official"},
		{ChannelId: 102, Provider: "uterroute", ModelName: "disabled-m", Currency: "USD",
			InternalPricing: string(enabledRatio), Source: "uterroute-official"},
	})
	require.NoError(t, err)
	InvalidatePricingCache()

	abilities := []AbilityWithChannel{
		{Ability: Ability{ChannelId: 101, Model: "enabled-m", Enabled: true}, ChannelName: "启用渠道", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 102, Model: "disabled-m", Enabled: true}, ChannelName: "禁用渠道", ChannelStatus: 0},
	}
	best, byChannel, _ := loadChannelInternalPrices(abilities)
	require.Contains(t, best, "enabled-m", "enabled channel price must load")
	require.NotContains(t, best, "disabled-m", "disabled channel must not contribute a price")
	require.Contains(t, byChannel, "enabled-m")
	require.NotContains(t, byChannel, "disabled-m")
}
