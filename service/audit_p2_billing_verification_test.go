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
		// 上游用量层只认同一请求冻结的 usage 凭证；仅靠 recon 里的两个
		// 数字相等，无法证明它们来自同一次结算，必须保留 UsageBreakdown。
		UsageBreakdown: `{"prompt_tokens":100,"completion_tokens":20}`,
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
		UsageBreakdown:   `{"prompt_tokens":100,"completion_tokens":20}`,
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
			// 直连探针是独立计费腿，它的 prompt 可以与网关腿不同；
			// 真正的 fail-closed 边界是「直连是否提供了正向用量证据」。
			name:       "直连上游用量缺失",
			recon:      func() BillingReconciliation { r := baseRecon; r.UpstreamPrompt = 0; return r }(),
			snapshot:   baseSnapshot,
			rows:       baseRows,
			invoice:    true,
			unverified: BillingVerifyUpstreamUsageUnverified,
		},
		{
			// 同请求响应 usage 与冻结快照不一致，仍必须由凭证层拦住。
			name:       "同请求响应与冻结凭证不一致",
			recon:      func() BillingReconciliation { r := baseRecon; r.UterPrompt = 105; return r }(),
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

// 2026-12-06 真实缺口回归：直连探针和经 Uter 的计费腿是两次独立付费调用，
// 提示词、max_tokens 与随机性都不同，逐维相等门禁把正确扣费判成 UNVERIFIED
// （direct completion=8、gateway completion=3）。证据只要求：直连用量存在，
// 且 Uter 同请求响应 usage 能按冻结语义归一化回快照。
func TestFrozenUsageVoucherConsistentMatrix(t *testing.T) {
	const (
		usageCacheBoth  = `{"prompt_tokens":5,"completion_tokens":3,"cache_read_tokens":2,"cache_creation_tokens":32,"usage_semantic":"anthropic"}`
		usageReadOnly   = `{"prompt_tokens":5,"completion_tokens":3,"cache_read_tokens":7}`
		usageCreateOnly = `{"prompt_tokens":5,"completion_tokens":3,"cache_creation_tokens":7}`
		usageNoCache    = `{"prompt_tokens":100,"completion_tokens":20}`
		usageBroken     = `not-json`
	)

	type usageCase struct {
		name      string
		upstreamP int
		upstreamC int
		uterP     int
		uterC     int
		usage     string
		noSnap    bool
		want      bool
	}

	cases := []usageCase{
		// 真实形态：原生直连报 base 5 / completion 8，网关响应报 aggregate 39 / 3。
		{name: "独立计费腿completion不同但冻结凭证自洽", upstreamP: 5, upstreamC: 8, uterP: 39, uterC: 3, usage: usageCacheBoth, want: true},
		{name: "直连已是aggregate也不影响凭证判定", upstreamP: 39, upstreamC: 9, uterP: 39, uterC: 3, usage: usageCacheBoth, want: true},
		{name: "仅cache_read折算一致", upstreamP: 5, upstreamC: 8, uterP: 12, uterC: 3, usage: usageReadOnly, want: true},
		{name: "仅cache_creation折算一致", upstreamP: 5, upstreamC: 8, uterP: 12, uterC: 3, usage: usageCreateOnly, want: true},
		{name: "无缓存维度凭证自洽", upstreamP: 100, upstreamC: 20, uterP: 100, uterC: 20, usage: usageNoCache, want: true},
		// fail-closed 边界全部落在同请求凭证上，而不是跨计费腿。
		{name: "同请求prompt多5判不一致", upstreamP: 100, upstreamC: 20, uterP: 105, uterC: 20, usage: usageNoCache, want: false},
		{name: "同请求completion多5判不一致", upstreamP: 100, upstreamC: 20, uterP: 100, uterC: 25, usage: usageNoCache, want: false},
		{name: "快照缺失", upstreamP: 100, upstreamC: 20, uterP: 100, uterC: 20, noSnap: true, want: false},
		{name: "冻结usage不可读", upstreamP: 100, upstreamC: 20, uterP: 100, uterC: 20, usage: usageBroken, want: false},
		{name: "直连缺prompt证据", upstreamP: 0, upstreamC: 20, uterP: 100, uterC: 20, usage: usageNoCache, want: false},
		// 容差边界：差值 1 视为一致，2 视为不一致。
		{name: "同请求差值1在容差内", upstreamP: 100, upstreamC: 20, uterP: 101, uterC: 20, usage: usageNoCache, want: true},
		{name: "同请求差值2超出容差", upstreamP: 100, upstreamC: 20, uterP: 102, uterC: 20, usage: usageNoCache, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recon := BillingReconciliation{
				UpstreamPrompt:   tc.upstreamP,
				UpstreamComplete: tc.upstreamC,
				UterPrompt:       tc.uterP,
				UterComplete:     tc.uterC,
			}
			var snapshot *model.BillingPriceSnapshot
			if !tc.noSnap {
				snapshot = &model.BillingPriceSnapshot{UsageBreakdown: tc.usage}
			}
			assert.Equal(t, tc.want, frozenUsageVoucherConsistent(recon, snapshot))
		})
	}
}

// 端到端：真实 opus-5-5 形态必须让 upstream_usage 升为 VERIFIED，但采购成本
// 与供应商账单仍缺证据，因此 FullyVerified 必须保持 false。防止只修一级就把
// 整链误报为完整验证。
func TestFourLevelVerificationNormalizesCachedUpstreamUsage(t *testing.T) {
	recon := BillingReconciliation{
		Mode:             "full_chain",
		Status:           BillingReconMatched,
		UpstreamPrompt:   5,
		UpstreamComplete: 3,
		UterPrompt:       39,
		UterComplete:     3,
		UterRequestID:    "2026120519301757183500026a4fa6bTXbvfpwj",
		Match:            true,
	}
	snapshot := &model.BillingPriceSnapshot{
		RequestId:        recon.UterRequestID,
		ModelName:        "claude-opus-5-5",
		SettleStatus:     model.BillingSnapshotStatusSettled,
		PricingVersion:   "pv-opus",
		UsageSemantic:    model.UsageSemanticAnthropic,
		UsageBreakdown:   `{"prompt_tokens":5,"completion_tokens":3,"cache_read_tokens":2,"cache_creation_tokens":32,"usage_semantic":"anthropic"}`,
		PurchaseVerified: false,
	}
	rows := []model.BillingCostBreakdown{{
		RequestId: recon.UterRequestID,
		ModelName: snapshot.ModelName,
		Dimension: "input",
		AmountUSD: model.MoneyFromFloat(0.0000323892215564),
		Verified:  false,
		Issue:     "purchase_unverified",
	}}

	chain := buildBillingVerificationChain(recon, snapshot, rows, false)

	assert.Equal(t, BillingVerifyUpstreamUsageVerified, chain.UpstreamUsage.Status)
	assert.Equal(t, recon.UterRequestID, chain.UpstreamUsage.EvidenceID)
	assert.Equal(t, BillingVerifyUterSettlementVerified, chain.UterSettlement.Status)
	assert.Equal(t, BillingVerifyPurchaseCostUnverified, chain.PurchaseCost.Status)
	assert.Equal(t, BillingVerifySupplierInvoiceUnreconciled, chain.SupplierInvoice.Status)
	assert.False(t, chain.FullyVerified, "采购成本与供应商账单未闭合时不得报完整验证")
}
