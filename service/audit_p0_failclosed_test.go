package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// 审计报告 P0-1：没有可执行规则的当前计费模型不得让整体验证显示成功。
func TestAuditP0NoRuleCannotYieldSuccess(t *testing.T) {
	setupBatchPricingDB(t)
	valid, err := common.Marshal(model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: `tier("base", p * 1 + c * 2)`, Source: "newapi-expression",
	})
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		{ChannelId: 611, Provider: "newapi-compatible", ModelName: "with-rule", Currency: "USD", NormalizedPricing: `{}`, InternalPricing: string(valid), Source: "newapi:/api/pricing", FetchedAt: 100},
		{ChannelId: 611, Provider: "newapi-compatible", ModelName: "no-rule", Currency: "USD", NormalizedPricing: `{}`, InternalPricing: ``, Source: "official-only", FetchedAt: 100},
	})
	require.NoError(t, err)

	report, err := ReconcileChannelUpstreamBilling(611)
	require.NoError(t, err)
	reviewCount := report.Summary[UpstreamReconcileNoRule] + report.Summary["NEEDS_REVIEW"]
	require.Equal(t, 1, reviewCount, "无规则模型必须进入 Review 分母")
	require.Equal(t, UpstreamReconcilePartial, report.Status, "存在无规则模型时总体不得 RULES_PASSED")

	result := ChannelPricingVerificationResult{
		ContractStatus:  UpstreamReconcileRulesPassed,
		CatalogStatus:   ChannelPricingVerifyCatalogPassed,
		ReportPersisted: true,
		ReviewModels:    1,
	}
	require.Equal(t, ChannelPricingVerifyStatusPartial, result.DeriveOverallStatus(),
		"存在待审模型时即使其余全部通过也不得 SUCCESS")
}

// 审计报告 P0-2：无 Request ID 的供应商账单行不得用 Uter 售价冒充采购成本。
func TestAuditP0NoRequestIdNeverUsesSalePriceAsCost(t *testing.T) {
	setupBatchPricingDB(t)
	base := "https://api.example.com"
	channel := &model.Channel{Id: 981, Type: 60, BaseURL: &base}
	sale, err := common.Marshal(model.ChannelInternalPricing{
		Mode:               model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: model.MoneyFromFloatPtr(p0AuditMoneyPtr(2)), OutputUSDPerMillion: model.MoneyFromFloatPtr(p0AuditMoneyPtr(4)),
		Source: "manual",
	})
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 981, Provider: "uter", ModelName: "m", Currency: "USD",
		NormalizedPricing: `{}`, InternalPricing: string(sale), Source: "manual",
	}})
	require.NoError(t, err)

	// 没有已验证的采购价时，即使售价与账单金额完全一致也不得 MATCH。
	report, err := ReconcileUpstreamBillingSamples(channel, []UpstreamBillingSample{
		{ModelName: "m", InputTokens: 1_000_000, OutputTokens: 1_000_000, UpstreamCostUSD: 6},
	})
	require.NoError(t, err)
	require.Equal(t, "NO_PURCHASE_COST", report.Results[0].Status,
		"无采购价证据时必须返回 NO_PURCHASE_COST，而非拿售价对账")
	require.Zero(t, report.Results[0].UterCostUSD)

	// 有已验证采购价时，对账值必须来自采购价而不是售价。
	purchase, err := common.Marshal(model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:               model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: model.MoneyFromFloatPtr(p0AuditMoneyPtr(1)), OutputUSDPerMillion: model.MoneyFromFloatPtr(p0AuditMoneyPtr(2)),
		},
		Verified: true, Source: "contract",
	})
	require.NoError(t, err)
	require.NoError(t, model.DB.Model(&model.ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", 981, "m").
		Update("purchase_pricing", string(purchase)).Error)

	report, err = ReconcileUpstreamBillingSamples(channel, []UpstreamBillingSample{
		{ModelName: "m", InputTokens: 1_000_000, OutputTokens: 1_000_000, UpstreamCostUSD: 3},
	})
	require.NoError(t, err)
	require.Equal(t, UpstreamSampleMatched, report.Results[0].Status)
	require.InDelta(t, 3, report.Results[0].UterCostUSD, 1e-9, "采购成本必须来自 PurchasePricing")
}

// 审计报告 P0-3：UsageBreakdown 缺失/损坏必须给出显式原因，不得静默放行。
func TestAuditP0UsageEvidenceFailureIsExplicit(t *testing.T) {
	sample := UpstreamBillingSample{InputTokens: 1000, OutputTokens: 500, UpstreamCostUSD: 1}
	cases := []struct {
		name, raw, want string
	}{
		{"empty", "", "MISSING_UTER_USAGE"},
		{"whitespace", "   ", "MISSING_UTER_USAGE"},
		{"invalid json", "{not-json", "INVALID_UTER_USAGE"},
		{"partial dimensions", `{"prompt_tokens":1000}`, "PARTIAL_DIMENSIONS"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := billingUsageMismatchReason(tc.raw, sample)
			require.Contains(t, got, tc.want, "证据缺失必须 fail-closed 且给出结构化原因")
		})
	}
}

func p0AuditMoneyPtr(v float64) *float64 { return &v }
