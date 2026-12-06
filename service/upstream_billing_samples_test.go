package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestReconcileUpstreamBillingSamplesComparesConfiguredPrice(t *testing.T) {
	setupBatchPricingDB(t)
	base := "https://api.example.com"
	channel := &model.Channel{Id: 97, Type: 60, BaseURL: &base}
	input, output := 2.0, 4.0
	pricing, err := common.Marshal(model.ChannelInternalPricing{
		Mode:               model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: model.MoneyFromFloatPtr(&input), OutputUSDPerMillion: model.MoneyFromFloatPtr(&output), Source: "manual",
	})
	require.NoError(t, err)
	// 供应商账单对账只能用已验证的采购价，Uter 售价只用于用户扣费。
	purchase, err := common.Marshal(model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:               model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: model.MoneyFromFloatPtr(&input), OutputUSDPerMillion: model.MoneyFromFloatPtr(&output),
		},
		Verified: true, Source: "contract",
	})
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 97, Provider: "uter", ModelName: "m", Currency: "USD",
		NormalizedPricing: `{}`, InternalPricing: string(pricing), Source: "manual",
	}})
	require.NoError(t, err)
	require.NoError(t, model.DB.Model(&model.ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", 97, "m").
		Update("purchase_pricing", string(purchase)).Error)

	report, err := ReconcileUpstreamBillingSamples(channel, []UpstreamBillingSample{
		{ModelName: "m", InputTokens: 1_000_000, OutputTokens: 1_000_000, UpstreamCostUSD: 6},
		{ModelName: "m", InputTokens: 1_000_000, OutputTokens: 1_000_000, UpstreamCostUSD: 7},
		{ModelName: "missing", InputTokens: 1000, UpstreamCostUSD: 1},
	})
	require.NoError(t, err)
	require.Equal(t, UpstreamSampleMatched, report.Results[0].Status)
	require.InDelta(t, 6, report.Results[0].UterCostUSD, 1e-9)
	require.Equal(t, UpstreamSampleMismatched, report.Results[1].Status)
	require.InDelta(t, -1, report.Results[1].DifferenceUSD, 1e-9)
	require.Equal(t, UpstreamSampleNoPrice, report.Results[2].Status)
}

// 2026-12-06 真实缺口：同 request_id + 逐维用量完全一致时，旧判据用 0.1%
// 金额容差把 2.95% 的经济分组补贴差异判成 MISMATCHED，导致真实账单行不能
// 闭合 supplier_invoice。这里按金额偏差枚举，锁定"身份+用量定配对、金额只
// 作审计"的新契约，同时确认异常偏差与用量不一致仍 fail-closed。
func TestReconcileSampleByRequestIdSubsidyToleranceMatrix(t *testing.T) {
	setupBatchPricingDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}))
	const (
		channelID = 97
		modelName = "subsidy-m"
		requestID = "req-subsidy-5476"
		uterCost  = 0.006728038922048
	)
	channel := &model.Channel{Id: channelID, Type: 60}
	require.NoError(t, model.DB.Create(&model.BillingPriceSnapshot{
		RequestId:      requestID,
		ModelName:      modelName,
		ChannelId:      channelID,
		UsageBreakdown: `{"prompt_tokens":403,"completion_tokens":1,"cache_read_tokens":0,"cache_creation_tokens":9661,"usage_semantic":"anthropic"}`,
	}).Error)
	require.NoError(t, model.SaveBillingCostBreakdowns([]model.BillingCostBreakdown{
		{
			RequestId: requestID, ModelName: modelName, ChannelId: channelID,
			Dimension: "input", AmountUSD: model.MoneyFromFloat(uterCost),
		},
	}))
	base := UpstreamBillingSample{
		ModelName:           modelName,
		RequestId:           requestID,
		InputTokens:         403,
		OutputTokens:        1,
		CacheReadTokens:     0,
		CacheCreationTokens: 9661,
	}

	type amountCase struct {
		name       string
		billUSD    float64
		wantStatus string
	}
	cases := []amountCase{
		{name: "金额完全一致", billUSD: uterCost, wantStatus: UpstreamSampleMatched},
		{name: "经济分组补贴2.95%", billUSD: 0.006932679281437125, wantStatus: UpstreamSampleMatched},
		{name: "偏差9.9%仍在阈值内", billUSD: uterCost * 1.099, wantStatus: UpstreamSampleMatched},
		// 阈值以账单金额为基准，1.12 倍账单相对偏差约 10.7%，已超过 10%。
		{name: "偏差超阈值", billUSD: uterCost * 1.12, wantStatus: UpstreamSampleMismatched},
		{name: "额度美元未归一27倍错配", billUSD: uterCost * 27, wantStatus: UpstreamSampleMismatched},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sample := base
			sample.UpstreamCostUSD = tc.billUSD
			result := reconcileSampleByRequestId(channel, sample, UpstreamBillingSampleResult{RequestId: requestID})
			require.Equal(t, tc.wantStatus, result.Status)
			// 金额差异必须保留为审计字段，不能因为判 MATCHED 就被抹平。
			if tc.billUSD != uterCost {
				require.NotZero(t, result.DifferenceUSD)
				require.NotZero(t, result.DifferencePct)
			}
		})
	}

	t.Run("用量维度不一致仍拒绝", func(t *testing.T) {
		sample := base
		sample.UpstreamCostUSD = 0.006932679281437125
		sample.InputTokens = 500
		result := reconcileSampleByRequestId(channel, sample, UpstreamBillingSampleResult{RequestId: requestID})
		require.Equal(t, UpstreamSampleMismatched, result.Status)
	})

	t.Run("请求ID无冻结凭证仍拒绝", func(t *testing.T) {
		sample := base
		sample.UpstreamCostUSD = 0.006932679281437125
		result := reconcileSampleByRequestId(channel, sample, UpstreamBillingSampleResult{RequestId: "req-absent"})
		require.Equal(t, UpstreamSampleNoRequest, result.Status)
	})
}
