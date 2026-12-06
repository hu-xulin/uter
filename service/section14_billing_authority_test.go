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

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/model"
)

// TestFixtureInvoiceCannotSatisfySupplierInvoiceGate 覆盖方案 §14「夹具冒充
// 真实账单」场景。报告里的账单夹具（JSON 片段、示例 request id、示例金额）
// 只是展示材料，不能让供应商账单维度变成 RECONCILED：唯一证据是该渠道下
// 已落库且同请求 id 的 MATCHED 账单行。
func TestFixtureInvoiceCannotSatisfySupplierInvoiceGate(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.UpstreamBillingInvoice{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	// 一段看起来完全像真实账单的夹具：有 request id、金额和 matched 状态，
	// 但没有通过导入链路落库，因此不是证据。
	const fixture = `{"request_id":"fixture-req-001","amount_usd":0.001,"status":"matched","channel_id":42}`
	_ = fixture // 夹具只作为文本存在，不能参与任何判定输入

	matched, invoiceID := supplierInvoiceReconciledForRequest(42, "fixture-req-001")
	assert.False(t, matched, "an unimported fixture must never satisfy the invoice gate")
	assert.Zero(t, invoiceID)

	// 身份缺失时同样 fail-closed。
	matched, _ = supplierInvoiceReconciledForRequest(0, "fixture-req-001")
	assert.False(t, matched)
	matched, _ = supplierInvoiceReconciledForRequest(42, "")
	assert.False(t, matched)
}

// TestBillingVerificationChainRejectsFixtureOnlyEvidence 锁定验证链的
// fail-closed 语义：仅凭夹具文本或「金额对得上」不能让 FullyVerified 成立，
// 供应商账单维度必须保持 UNRECONCILED。
func TestBillingVerificationChainRejectsFixtureOnlyEvidence(t *testing.T) {
	recon := BillingReconciliation{
		Mode: "full_chain", Status: BillingReconMatched,
		Derivation:     BillingDerivationIndependent,
		UpstreamPrompt: 100, UpstreamComplete: 50,
		UterPrompt: 100, UterComplete: 50,
		UterRequestID: "fixture-req-001", Match: true,
		Verification: newBillingVerificationChain(),
	}
	// invoiceMatched=false：没有真实账单行，只有夹具。
	// 快照必须存在，否则验证链在入口就 fail-closed 返回全 UNVERIFIED，
	// 这会掩盖 invoice 分支本身的行为。另三维用真实凭证形状填满，确保
	// FullyVerified 的唯一缺口确实是供应商账单。
	snapshot := &model.BillingPriceSnapshot{
		RequestId:        recon.UterRequestID,
		SettleStatus:     model.BillingSnapshotStatusSettled,
		PurchaseVerified: true,
		// 夹具文本本身不是证据；这里补的是同请求冻结凭证里的 usage，
		// 用来单独验证「缺真实账单行」这一条 fail-closed 分支。
		UsageBreakdown: `{"prompt_tokens":100,"completion_tokens":50}`,
	}
	costRows := []model.BillingCostBreakdown{{
		RequestId: "fixture-req-001", AmountUSD: model.MoneyFromFloat(0.001), Verified: true,
	}}
	chain := buildBillingVerificationChain(recon, snapshot, costRows, false)
	assert.Equal(t, BillingVerifySupplierInvoiceUnreconciled, chain.SupplierInvoice.Status)
	assert.False(t, chain.FullyVerified, "fixture-only evidence must not yield full verification")

	// 另三维均由真实凭证成立，缺供应商账单仍不能 FullyVerified。
	assert.Equal(t, BillingVerifyUpstreamUsageVerified, chain.UpstreamUsage.Status)
	assert.Equal(t, BillingVerifyUterSettlementVerified, chain.UterSettlement.Status)
	assert.Equal(t, BillingVerifyPurchaseCostVerified, chain.PurchaseCost.Status)
	assert.False(t, chain.FullyVerified,
		"all three other levels verified still cannot compensate for a missing real bill")

	// 只有真实账单行命中（invoiceMatched=true）才允许升级为 FullyVerified。
	chain = buildBillingVerificationChain(recon, snapshot, costRows, true)
	assert.Equal(t, BillingVerifySupplierInvoiceReconciled, chain.SupplierInvoice.Status)
	assert.True(t, chain.FullyVerified)
}
