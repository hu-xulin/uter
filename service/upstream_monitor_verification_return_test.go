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
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestReconcileBillingAlwaysReturnsVerificationChain 是根因回归锁。
//
// 根因：reconcileBilling 曾使用非具名返回值，defer 里对 recon.Verification
// 的赋值发生在返回值拷贝之后，导致所有 return 路径返回的四级链都是空对象。
// 真实监测（2026-12-03 Claude-Basic）显示 verification.*.status 全为空串、
// fully_verified=false，旧客户端可能把"空对象"误读为"无异常即通过"。
//
// 本测试覆盖多条 return 路径，断言任何一条路径返回的四级状态都非空且
// fail-closed（不是 VERIFIED）。
func TestReconcileBillingAlwaysReturnsVerificationChain(t *testing.T) {
	cases := []struct {
		name     string
		cfg      UpstreamProbeConfig
		upPrompt int
		upComp   int
		estimate int
	}{
		{
			name:     "无探针token最短路径",
			cfg:      UpstreamProbeConfig{},
			upPrompt: 62, upComp: 1, estimate: 1,
		},
		{
			name:     "有token但无baseURL",
			cfg:      UpstreamProbeConfig{UterToken: "sk-probe-token"},
			upPrompt: 62, upComp: 1, estimate: 1,
		},
		{
			name:     "零上游usage",
			cfg:      UpstreamProbeConfig{},
			upPrompt: 0, upComp: 0, estimate: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recon := reconcileBilling(context.Background(), tc.cfg, tc.upPrompt, tc.upComp, tc.estimate)
			chain := recon.Verification
			require.NotEmpty(t, chain.UpstreamUsage.Status, "上游用量层状态不得为空")
			require.NotEmpty(t, chain.UterSettlement.Status, "Uter 结算层状态不得为空")
			require.NotEmpty(t, chain.PurchaseCost.Status, "采购成本层状态不得为空")
			require.NotEmpty(t, chain.SupplierInvoice.Status, "供应商发票层状态不得为空")
			assert.False(t, chain.FullyVerified, "fail-closed 路径不得 fully_verified")
			assert.NotEqual(t, BillingVerifyUpstreamUsageVerified, chain.UpstreamUsage.Status)
			assert.NotEqual(t, BillingVerifyUterSettlementVerified, chain.UterSettlement.Status)
		})
	}
}

// TestVerificationChainNeverEmptyStatus 直接锁定构造器：四级链任何一层状态都不得为空。
func TestVerificationChainNeverEmptyStatus(t *testing.T) {
	chain := newBillingVerificationChain()
	for name, level := range map[string]BillingVerificationLevel{
		"upstream_usage":   chain.UpstreamUsage,
		"uter_settlement":  chain.UterSettlement,
		"purchase_cost":    chain.PurchaseCost,
		"supplier_invoice": chain.SupplierInvoice,
	} {
		assert.NotEmpty(t, level.Status, "%s 状态不得为空", name)
		assert.NotEmpty(t, level.Reason, "%s 未验证时必须给出原因", name)
	}
}
