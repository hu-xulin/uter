package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// P2：四级账单验证必须逐层 fail-closed。静态探测只有上游用量，没有任何
// 同请求结算凭证，因此四层都不能显示已验证，更不能显示完整验证成功。
func TestFourLevelVerificationFailClosedInStaticMode(t *testing.T) {
	chain := buildBillingVerificationChain(
		BillingReconciliation{
			Mode:             "static",
			UpstreamPrompt:   100,
			UpstreamComplete: 20,
			InflationRatio:   1,
		},
		nil, nil, false,
	)

	assert.Equal(t, BillingVerifyUpstreamUsageUnverified, chain.UpstreamUsage.Status)
	assert.Equal(t, BillingVerifyUterSettlementUnverified, chain.UterSettlement.Status)
	assert.Equal(t, BillingVerifyPurchaseCostUnverified, chain.PurchaseCost.Status)
	assert.Equal(t, BillingVerifySupplierInvoiceUnreconciled, chain.SupplierInvoice.Status)
	assert.False(t, chain.FullyVerified)
	assert.NotEmpty(t, chain.UpstreamUsage.Reason)
	assert.NotEmpty(t, chain.SupplierInvoice.Reason)
}

// P2：只有四层证据全部来自同一请求且逐层成立，才允许完整验证成功。
func TestFourLevelVerificationAllLevelsVerified(t *testing.T) {
	recon := BillingReconciliation{
		Mode:             "full_chain",
		Status:           BillingReconMatched,
		UpstreamPrompt:   100,
		UpstreamComplete: 20,
		UterPrompt:       100,
		UterComplete:     20,
		UterRequestID:    "req-four-level-ok",
		Match:            true,
	}
	snapshot := &model.BillingPriceSnapshot{
		RequestId:        recon.UterRequestID,
		ModelName:        "m-four-level",
		SettleStatus:     model.BillingSnapshotStatusSettled,
		PricingVersion:   "pv-1",
		PurchaseVersion:  "cv-1",
		PurchaseVerified: true,
	}
	rows := []model.BillingCostBreakdown{
		{
			RequestId: recon.UterRequestID,
			ModelName: snapshot.ModelName,
			Dimension: "input",
			AmountUSD: model.MoneyFromFloat(0.01),
			Verified:  true,
		},
	}

	chain := buildBillingVerificationChain(recon, snapshot, rows, true)

	assert.Equal(t, BillingVerifyUpstreamUsageVerified, chain.UpstreamUsage.Status)
	assert.Equal(t, BillingVerifyUterSettlementVerified, chain.UterSettlement.Status)
	assert.Equal(t, BillingVerifyPurchaseCostVerified, chain.PurchaseCost.Status)
	assert.Equal(t, BillingVerifySupplierInvoiceReconciled, chain.SupplierInvoice.Status)
	assert.True(t, chain.FullyVerified)
	assert.Equal(t, "pv-1", chain.PricingVersion)
	assert.Equal(t, "cv-1", chain.PurchaseVersion)
}

// P2：任意一层证据缺口都必须阻止完整验证成功。此处逐层枚举，避免只补
// 一条复现用例后把其它缺口重新放回“成功”路径。
func TestFourLevelVerificationRejectsPartialEvidence(t *testing.T) {
	baseRecon := BillingReconciliation{
		Mode:             "full_chain",
		Status:           BillingReconMatched,
		UpstreamPrompt:   100,
		UpstreamComplete: 20,
		UterPrompt:       100,
		UterComplete:     20,
		UterRequestID:    "req-partial",
		Match:            true,
	}
	baseSnapshot := &model.BillingPriceSnapshot{
		RequestId:        baseRecon.UterRequestID,
		ModelName:        "m-partial",
		SettleStatus:     model.BillingSnapshotStatusSettled,
		PurchaseVerified: true,
	}
	baseRows := []model.BillingCostBreakdown{{
		RequestId: baseRecon.UterRequestID,
		ModelName: baseSnapshot.ModelName,
		Dimension: "input",
		AmountUSD: model.MoneyFromFloat(0.01),
		Verified:  true,
	}}

	cases := []struct {
		name       string
		recon      BillingReconciliation
		snapshot   *model.BillingPriceSnapshot
		rows       []model.BillingCostBreakdown
		invoice    bool
		unverified string
	}{
		{
			name:       "上游与Uter用量不一致",
			recon:      func() BillingReconciliation { r := baseRecon; r.UpstreamPrompt = 105; return r }(),
			snapshot:   baseSnapshot,
			rows:       baseRows,
			invoice:    true,
			unverified: BillingVerifyUpstreamUsageUnverified,
		},
		{
			name:       "结算凭证不匹配",
			recon:      func() BillingReconciliation { r := baseRecon; r.Match = false; return r }(),
			snapshot:   baseSnapshot,
			rows:       baseRows,
			invoice:    true,
			unverified: BillingVerifyUterSettlementUnverified,
		},
		{
			name:       "采购成本未验证",
			recon:      baseRecon,
			snapshot:   func() *model.BillingPriceSnapshot { s := *baseSnapshot; s.PurchaseVerified = false; return &s }(),
			rows:       baseRows,
			invoice:    true,
			unverified: BillingVerifyPurchaseCostUnverified,
		},
		{
			name:       "冻结采购成本行缺失",
			recon:      baseRecon,
			snapshot:   baseSnapshot,
			rows:       nil,
			invoice:    true,
			unverified: BillingVerifyPurchaseCostUnverified,
		},
		{
			name:       "供应商账单未对账",
			recon:      baseRecon,
			snapshot:   baseSnapshot,
			rows:       baseRows,
			invoice:    false,
			unverified: BillingVerifySupplierInvoiceUnreconciled,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			chain := buildBillingVerificationChain(tc.recon, tc.snapshot, tc.rows, tc.invoice)
			assert.False(t, chain.FullyVerified)
			assert.Contains(t, []string{
				chain.UpstreamUsage.Status,
				chain.UterSettlement.Status,
				chain.PurchaseCost.Status,
				chain.SupplierInvoice.Status,
			}, tc.unverified)
		})
	}
}

// P2：供应商账单层必须按同一 Request ID 查找“已对账”行；仅有未匹配行
// 或别的请求行都不能把该层标记为 SUPPLIER_INVOICE_RECONCILED。
func TestSupplierInvoiceReconciledForRequestRequiresMatchedRow(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.UpstreamBillingInvoice{}))
	prev := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = prev })

	rows := []UpstreamInvoiceRow{
		{
			UpstreamBillingSample: UpstreamBillingSample{RequestId: "req-invoice-ok", ModelName: "m", UpstreamCostUSD: 0.01},
			Status:                UpstreamSampleMatched,
		},
		{
			UpstreamBillingSample: UpstreamBillingSample{RequestId: "req-invoice-bad", ModelName: "m", UpstreamCostUSD: 0.02},
			Status:                UpstreamSampleMismatched,
		},
	}
	encoded, err := common.Marshal(rows)
	require.NoError(t, err)

	invoice := model.UpstreamBillingInvoice{
		ChannelId: 42,
		Provider:  "upstream",
		Period:    "2026-12",
		Currency:  "USD",
		Rows:      string(encoded),
	}
	require.NoError(t, db.Create(&invoice).Error)

	matched, id := supplierInvoiceReconciledForRequest(42, "req-invoice-ok")
	assert.True(t, matched)
	assert.Equal(t, invoice.Id, id)

	matched, _ = supplierInvoiceReconciledForRequest(42, "req-invoice-bad")
	assert.False(t, matched)

	matched, _ = supplierInvoiceReconciledForRequest(42, "req-invoice-missing")
	assert.False(t, matched)

	matched, _ = supplierInvoiceReconciledForRequest(43, "req-invoice-ok")
	assert.False(t, matched)
}
