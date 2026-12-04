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
package controller

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/setting"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// TestPaymentDiscountIsAppliedExactlyOnce 覆盖方案 §14「充值折扣重复应用」：
// 折扣只能在下单金额计算时乘一次；回调验单比较的是折扣前 subtotal 快照，
// 不得再把已含折扣的实付金额乘一次折扣，否则用户会被少充值、平台被多收钱。
func TestPaymentDiscountIsAppliedExactlyOnce(t *testing.T) {
	oldUnitPrice := setting.StripeUnitPrice
	oldDiscounts := make(map[int]float64, len(operation_setting.GetPaymentSetting().AmountDiscount))
	maps.Copy(oldDiscounts, operation_setting.GetPaymentSetting().AmountDiscount)
	oldGroupRatio := common.TopupGroupRatio2JSONString()
	t.Cleanup(func() {
		setting.StripeUnitPrice = oldUnitPrice
		operation_setting.GetPaymentSetting().AmountDiscount = oldDiscounts
		require.NoError(t, common.UpdateTopupGroupRatioByJSONString(oldGroupRatio))
	})

	setting.StripeUnitPrice = 2.5
	operation_setting.GetPaymentSetting().AmountDiscount = map[int]float64{10: 0.8}
	require.NoError(t, common.UpdateTopupGroupRatioByJSONString(`{"default":1,"vip":1.2}`))

	// 10 × $2.5 × 1.2 × 0.8 = $24。若折扣被应用两次会得到 $19.2，
	// 若回调再乘一次折扣会进一步偏离快照，均会被此断言拦下。
	payMoney := getStripePayMoney(10, "vip")
	assert.InDelta(t, 24, payMoney, 1e-9)

	// 未配置折扣的金额档位保持 1.0，不得因上一次调用污染折扣状态。
	noDiscount := getStripePayMoney(11, "default")
	assert.InDelta(t, 27.5, noDiscount, 1e-9)

	// 回调侧比较的是签名事件里的折扣前 subtotal 快照（分），金额已由下单时
	// 的快照锁定。重复应用折扣不会让这个比较通过。
	expectedCents := int64(2500)
	assert.True(t, stripeCheckoutSubtotalMatchesOrder("2500", "usd", expectedCents, "USD"))
	assert.False(t, stripeCheckoutSubtotalMatchesOrder("2000", "usd", expectedCents, "USD"),
		"a discounted amount must not be accepted as the pre-discount subtotal")
}
