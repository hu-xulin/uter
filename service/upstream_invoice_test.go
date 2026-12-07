package service

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

func TestImportUpstreamBillingInvoicePersistsReconciliation(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.ChannelModelPricing{}, &model.ChannelPricingHistory{}, &model.UpstreamBillingInvoice{}, &model.BillingFinancialLedger{}, &model.Channel{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "invoice-test", Type: 58}
	require.NoError(t, db.Create(&channel).Error)

	input, output := 2.0, 4.0
	// The reconciliation path resolves the provider from the real channel
	// capability (type 58 without a base URL => newapi-compatible). The price
	// row must carry that same identity or the strict identity match fails.
	identity := model.ChannelPricingIdentity{ChannelId: channel.Id, Provider: "newapi-compatible", ModelName: "gpt-a"}
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: channel.Id, Provider: identity.Provider, ModelName: "gpt-a", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_ABSOLUTE","tiers":[{"range_name":"base","input_per_million_usd":2,"output_per_million_usd":4,"unit":"per_1m_token"}]}`,
		Source: "test", FetchedAt: 1,
	}})
	require.NoError(t, err)
	require.NoError(t, model.SetChannelInternalPricingFor(identity, model.ChannelInternalPricing{
		Mode: model.ChannelPricingModePerMillionTokens, InputUSDPerMillion: model.MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: model.MoneyFromFloatPtr(&output), Source: "manual", UpdatedAt: 2,
	}))
	// 供应商账单对账使用已验证采购价；Uter 售价只用于用户扣费。
	purchase, err := common.Marshal(model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:               model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: model.MoneyFromFloatPtr(&input), OutputUSDPerMillion: model.MoneyFromFloatPtr(&output),
		},
		Verified: true, Source: "contract",
	})
	require.NoError(t, err)
	require.NoError(t, db.Model(&model.ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", channel.Id, "gpt-a").
		Update("purchase_pricing", string(purchase)).Error)

	result, err := ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period: "2026-11", Source: "supplier.csv",
		Rows: []UpstreamBillingSample{
			{ModelName: "gpt-a", InputTokens: 1000, OutputTokens: 500, UpstreamCostUSD: 0.004},
			{ModelName: "unknown-model", InputTokens: 100, UpstreamCostUSD: 0.01},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, result.Invoice.Matched)
	assert.Equal(t, 1, result.Invoice.Unmatched)
	assert.InDelta(t, 0.014, result.Invoice.TotalUpstreamUSD, 1e-9)
	assert.InDelta(t, 0.004, result.Invoice.TotalUterUSD, 1e-9)

	stored, err := model.GetUpstreamBillingInvoice(channel.Id, result.Invoice.Id)
	require.NoError(t, err)
	assert.Contains(t, stored.Rows, `"status":"MATCHED"`)
	assert.Contains(t, stored.Rows, `"status":"NO_PRICE"`)

	list, err := model.ListUpstreamBillingInvoices(channel.Id, 10)
	require.NoError(t, err)
	assert.Len(t, list, 1)

	_, err = ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{})
	require.Error(t, err)
	_, err = ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Rows: []UpstreamBillingSample{{ModelName: "gpt-a", UpstreamCostUSD: -1}},
	})
	require.Error(t, err)
}

// 非 USD 发票必须显式换算：缺少汇率时拒绝导入，有汇率时原始金额与
// 换算后的 USD 同时留痕，并写入供应商账单财务流水。
func TestImportUpstreamBillingInvoiceConvertsNonUSDWithFX(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.UpstreamBillingInvoice{}, &model.BillingFinancialLedger{}, &model.BillingExchangeRate{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "invoice-cny", Type: 58}
	require.NoError(t, db.Create(&channel).Error)
	request := UpstreamInvoiceImportRequest{
		Period: "2026-11", Currency: "CNY", Source: "supplier.csv",
		Rows: []UpstreamBillingSample{{ModelName: "unknown-model", InputTokens: 100, UpstreamCostUSD: 0.014}},
	}

	_, err = ImportUpstreamBillingInvoice(&channel, request)
	require.Error(t, err, "non-USD invoice without a rate must be rejected")

	request.FXRate = 7.2
	result, err := ImportUpstreamBillingInvoice(&channel, request)
	require.NoError(t, err)
	assert.Equal(t, "CNY", result.Invoice.Currency)
	assert.InDelta(t, 0.014, result.Invoice.OriginalTotal, 1e-9)
	assert.InDelta(t, 0.014*7.2, result.Invoice.TotalUpstreamUSD, 1e-9)
	assert.InDelta(t, 7.2, result.Invoice.FXRate, 1e-9)

	var entries []model.BillingFinancialLedger
	require.NoError(t, db.Where("entry_type = ?", model.BillingLedgerEntrySupplierInvoice).Find(&entries).Error)
	require.Len(t, entries, 1)
	assert.InDelta(t, 0.014, entries[0].OriginalAmount.Float64(), 1e-9)
	assert.InDelta(t, 0.014*7.2, entries[0].AmountUSD.Float64(), 1e-9)
	assert.Equal(t, "CNY", entries[0].Currency)
	assert.Equal(t, model.BillingLedgerStatusRecorded, entries[0].Status)
}

// 非 USD 账单在没有显式汇率时可以使用已登记的历史汇率，并记录来源与版本。
func TestImportUpstreamBillingInvoiceUsesRecordedExchangeRate(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.UpstreamBillingInvoice{}, &model.BillingFinancialLedger{}, &model.BillingExchangeRate{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "invoice-eur", Type: 58}
	require.NoError(t, db.Create(&channel).Error)
	require.NoError(t, model.SaveBillingExchangeRate(model.BillingExchangeRate{
		BaseCurrency: "EUR", QuoteCurrency: "USD",
		EffectiveAt: time.Now().Add(-time.Hour).Unix(), Rate: 1.1, Source: "ecb-daily",
	}))

	result, err := ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period: "2026-11", Currency: "EUR",
		Rows: []UpstreamBillingSample{{ModelName: "unknown-model", UpstreamCostUSD: 2}},
	})
	require.NoError(t, err)
	assert.InDelta(t, 2.2, result.Invoice.TotalUpstreamUSD, 1e-9)
	assert.Equal(t, "ecb-daily", result.Invoice.FXSource)
	assert.NotEmpty(t, result.Invoice.FXVersion)

	rate, source, version, err := ResolveExchangeRateToUSD("EUR", 0, "")
	require.NoError(t, err)
	assert.InDelta(t, 1.1, rate, 1e-9)
	assert.Equal(t, "ecb-daily", source)
	assert.NotEmpty(t, version)

	_, _, _, err = ResolveExchangeRateToUSD("JPY", 0, "")
	require.Error(t, err, "a currency without any recorded rate must not be guessed")
}

// 带 request_id 的账单行必须匹配 Uter 的不可变凭证：成本取冻结的逐维采购
// 成本，用量与渠道不一致时进入人工核对，而不是重新按当前价估算。
func TestReconcileUpstreamBillingMatchesRequestSnapshotCost(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "invoice-line", Type: 58}
	require.NoError(t, db.Create(&channel).Error)

	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId: "req-line-1", ModelName: "gpt-a", ChannelId: channel.Id, UserId: 7,
		UsageBreakdown: `{"prompt_tokens":1000,"completion_tokens":500,"cache_read_tokens":200}`,
	}))
	require.NoError(t, model.SaveBillingCostBreakdowns([]model.BillingCostBreakdown{
		{RequestId: "req-line-1", ModelName: "gpt-a", ChannelId: channel.Id, Dimension: "input", Quantity: 800, AmountUSD: model.MoneyFromFloat(0.0008)},
		{RequestId: "req-line-1", ModelName: "gpt-a", ChannelId: channel.Id, Dimension: "output", Quantity: 500, AmountUSD: model.MoneyFromFloat(0.001)},
		{RequestId: "req-line-1", ModelName: "gpt-a", ChannelId: channel.Id, Dimension: "cache_read", Quantity: 200, AmountUSD: model.MoneyFromFloat(0.00002)},
	}))

	report, err := ReconcileUpstreamBillingSamples(&channel, []UpstreamBillingSample{{
		ModelName: "gpt-a", RequestId: "req-line-1", BillingLineId: "line-1",
		InputTokens: 1000, OutputTokens: 500, CacheReadTokens: 200, UpstreamCostUSD: 0.00182,
	}})
	require.NoError(t, err)
	require.Len(t, report.Results, 1)
	assert.Equal(t, UpstreamSampleMatched, report.Results[0].Status)
	assert.InDelta(t, 0.00182, report.Results[0].UterCostUSD, 1e-9)
	assert.InDelta(t, 0, report.Results[0].DifferenceUSD, 1e-9)

	// A request id with no Uter voucher is a manual-matching case.
	report, err = ReconcileUpstreamBillingSamples(&channel, []UpstreamBillingSample{{
		ModelName: "gpt-a", RequestId: "req-missing", UpstreamCostUSD: 1,
	}})
	require.NoError(t, err)
	assert.Equal(t, UpstreamSampleNoRequest, report.Results[0].Status)

	// An amount of usage that the voucher does not support is not auto-approved.
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId: "req-line-2", ModelName: "gpt-b", ChannelId: channel.Id,
		UsageBreakdown: `{"prompt_tokens":1000,"completion_tokens":500}`,
	}))
	require.NoError(t, model.SaveBillingCostBreakdowns([]model.BillingCostBreakdown{
		{RequestId: "req-line-2", ModelName: "gpt-b", Dimension: "input", Quantity: 1000, AmountUSD: model.MoneyFromFloat(0.001)},
	}))
	report, err = ReconcileUpstreamBillingSamples(&channel, []UpstreamBillingSample{{
		ModelName: "gpt-b", RequestId: "req-line-2", InputTokens: 9999, UpstreamCostUSD: 0.001,
	}})
	require.NoError(t, err)
	assert.Equal(t, UpstreamSampleMismatched, report.Results[0].Status)
	assert.Contains(t, report.Results[0].Reason, "input tokens differs")

	// 没有冻结 usage 证据的凭证不得对账成功，必须显式标 UNVERIFIED。
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId: "req-line-3", ModelName: "gpt-c", ChannelId: channel.Id,
	}))
	report, err = ReconcileUpstreamBillingSamples(&channel, []UpstreamBillingSample{{
		ModelName: "gpt-c", RequestId: "req-line-3", UpstreamCostUSD: 0.001,
	}})
	require.NoError(t, err)
	assert.Equal(t, UpstreamSampleUnverified, report.Results[0].Status)
	assert.Contains(t, report.Results[0].Reason, "MISSING_UTER_USAGE")

	// usage 完整但缺少冻结采购成本，仍是独立的 NO_COST 失败。
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId: "req-line-4", ModelName: "gpt-d", ChannelId: channel.Id,
		UsageBreakdown: `{"prompt_tokens":1000}`,
	}))
	report, err = ReconcileUpstreamBillingSamples(&channel, []UpstreamBillingSample{{
		ModelName: "gpt-d", RequestId: "req-line-4", InputTokens: 1000, UpstreamCostUSD: 0.001,
	}})
	require.NoError(t, err)
	assert.Equal(t, UpstreamSampleNoCost, report.Results[0].Status)
}

// 账单导入成功后必须调用真实成本验证引擎。导入请求中的授权布尔只是审计
// 证据，不能替代服务端真实账户认证；即使账单与理论成本完全吻合，导入接口
// 本身也不得把成本验证标成 VERIFIED。
func TestImportUpstreamBillingInvoiceRunsCostVerification(t *testing.T) {
	withUpstreamAuthorityVerifier(t, func(int, []string) (UpstreamAccountAuthority, error) {
		return UpstreamAccountAuthority{}, nil
	})
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelModelPricing{}, &model.ChannelPricingHistory{},
		&model.UpstreamBillingInvoice{}, &model.BillingFinancialLedger{},
		&model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{},
	))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "invoice-cost-verification", Type: 58}
	require.NoError(t, db.Create(&channel).Error)
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId:      "invoice-cost-req",
		ModelName:      "gpt-a",
		ChannelId:      channel.Id,
		UsageBreakdown: `{"prompt_tokens":1000,"completion_tokens":500}`,
		SettleStatus:   model.BillingSnapshotStatusSettled,
	}))
	require.NoError(t, model.SaveBillingCostBreakdowns([]model.BillingCostBreakdown{
		{RequestId: "invoice-cost-req", ModelName: "gpt-a", ChannelId: channel.Id,
			Dimension: "input", AmountUSD: model.MoneyFromFloat(0.002), Verified: true},
		{RequestId: "invoice-cost-req", ModelName: "gpt-a", ChannelId: channel.Id,
			Dimension: "output", AmountUSD: model.MoneyFromFloat(0.002), Verified: true},
	}))

	cases := []struct {
		name        string
		period      string
		authorized  bool
		balanceUSD  float64
		wantOutcome CostVerificationOutcome
	}{
		{name: "request flag cannot grant authority", period: "2026-12-verified", authorized: true, balanceUSD: 0.004, wantOutcome: CostVerificationBlocked},
		{name: "no authorization", period: "2026-12-blocked", authorized: false, balanceUSD: 0.004, wantOutcome: CostVerificationBlocked},
		{name: "missing balance evidence", period: "2026-12-unverified", authorized: true, balanceUSD: 0, wantOutcome: CostVerificationBlocked},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
				Period:                     tc.period,
				Source:                     "supplier.csv",
				SupplierAccount:            "acct-real",
				CostVerificationAuthorized: tc.authorized,
				BalanceDeltaUSD:            tc.balanceUSD,
				Rows: []UpstreamBillingSample{{
					ModelName: "gpt-a", RequestId: "invoice-cost-req",
					InputTokens: 1000, OutputTokens: 500, UpstreamCostUSD: 0.004,
				}},
			})
			require.NoError(t, err)
			assert.Equal(t, tc.wantOutcome, result.CostVerification.Outcome)
			assert.Equal(t, tc.authorized, result.Invoice.CostVerificationAuthorized)
			assert.Equal(t, tc.balanceUSD, result.Invoice.BalanceDeltaUSD)
			assert.Equal(t, "acct-real", result.Invoice.SupplierAccount)
			if tc.wantOutcome == CostVerificationVerified {
				assert.True(t, result.CostVerification.IsVerified())
				assert.True(t, result.CostVerification.TheoreticalVsBill)
				assert.True(t, result.CostVerification.BillVsBalance)
				assert.True(t, result.CostVerification.UsageVsBill)
			} else {
				assert.False(t, result.CostVerification.IsVerified())
			}
		})
	}
}

// 服务端授权成功后，账单导入必须用服务端推导的余额变化完成对账；请求体里的
// 授权布尔与旧余额只保留为审计证据，不能把 MISMATCH 伪装成 VERIFIED。
func TestImportedInvoiceCostVerificationUsesServerAuthority(t *testing.T) {
	requestID := "import-server-authority-req"
	expectedChannelID := 0
	withUpstreamAuthorityVerifier(t, func(channelID int, ids []string) (UpstreamAccountAuthority, error) {
		assert.Equal(t, expectedChannelID, channelID)
		assert.Equal(t, []string{requestID}, ids)
		return UpstreamAccountAuthority{
			HasAuthority:    true,
			BalanceDeltaUSD: decimal.NewFromFloat(0.004),
			Evidence:        upstreamAccountAuthorityEvidence,
			VerifiedAt:      789,
		}, nil
	})

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "invoice-server-authority", Type: 58}
	require.NoError(t, db.Create(&channel).Error)
	expectedChannelID = channel.Id
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId:      requestID,
		ModelName:      "gpt-a",
		ChannelId:      channel.Id,
		UsageBreakdown: `{"prompt_tokens":1000,"completion_tokens":0}`,
		SettleStatus:   model.BillingSnapshotStatusSettled,
	}))

	rows := []UpstreamInvoiceRow{{
		UpstreamBillingSample: UpstreamBillingSample{
			ModelName: "gpt-a", RequestId: requestID,
			InputTokens: 1000, UpstreamCostUSD: 0.004,
		},
		Status: UpstreamSampleMatched,
	}}
	got := verifyImportedInvoiceCost(&channel, UpstreamInvoiceImportRequest{
		CostVerificationAuthorized: true,
		BalanceDeltaUSD:            0.009,
	}, rows, 0.004, 0.004)
	assert.Equal(t, CostVerificationVerified, got.Outcome)
	assert.True(t, got.IsVerified())
	assert.True(t, got.TheoreticalVsBill)
	assert.True(t, got.BillVsBalance)
	assert.True(t, got.UsageVsBill)
	assert.Equal(t, upstreamAccountAuthorityEvidence, got.AuthorityEvidence)
	assert.Equal(t, "0.004", got.BalanceDeltaUSD)
	assert.Equal(t, int64(789), got.VerifiedAt)
}

func TestUterAPICreditUSDToRealUSDFactorFailClosed(t *testing.T) {
	factor, err := UterAPICreditUSDToRealUSDFactor(6.68, 1.0304)
	require.NoError(t, err)
	factorValue, _ := factor.Float64()
	assert.InDelta(t, 0.154251497005988, factorValue, 1e-12)

	for _, tc := range []struct {
		name     string
		rate     float64
		costRate float64
	}{
		{name: "zero exchange rate", rate: 0, costRate: 1.0304},
		{name: "negative exchange rate", rate: -6.68, costRate: 1.0304},
		{name: "zero cost rate", rate: 6.68, costRate: 0},
		{name: "negative cost rate", rate: 6.68, costRate: -1.0304},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := UterAPICreditUSDToRealUSDFactor(tc.rate, tc.costRate)
			require.Error(t, err)
		})
	}
}

func TestImportUpstreamInvoiceNormalizesUterAPICreditUSD(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{},
		&model.BillingPriceSnapshot{},
		&model.BillingCostBreakdown{},
		&model.UpstreamBillingInvoice{},
		&model.BillingFinancialLedger{},
	))
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })

	previousRate := operation_setting.USDExchangeRate
	previousCostRate := operation_setting.GetUterAPICreditPurchaseCostRate()
	operation_setting.USDExchangeRate = 6.68
	operation_setting.SetUterAPICreditPurchaseCostRate(1.0304)
	t.Cleanup(func() {
		operation_setting.USDExchangeRate = previousRate
		operation_setting.SetUterAPICreditPurchaseCostRate(previousCostRate)
	})

	channel := model.Channel{Name: "credit-usd", Type: constant.ChannelTypeUterAPI}
	require.NoError(t, db.Create(&channel).Error)
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId: "req-credit-usd", ModelName: "gpt-a", ChannelId: channel.Id,
		UsageBreakdown: `{"prompt_tokens":1000}`,
	}))
	factor, err := UterAPICreditUSDToRealUSDFactor(6.68, 1.0304)
	require.NoError(t, err)
	wantRealUSD, _ := decimal.NewFromFloat(0.01).Mul(factor).Float64()
	require.NoError(t, model.SaveBillingCostBreakdowns([]model.BillingCostBreakdown{
		{RequestId: "req-credit-usd", ModelName: "gpt-a", ChannelId: channel.Id, Dimension: "input", Quantity: 1000, AmountUSD: model.MoneyFromFloat(wantRealUSD)},
	}))

	result, err := ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period:             "2026-12-06 01:55:43",
		Currency:           "USD",
		CreditUSDToRealUSD: true,
		Source:             "test-credit-usd",
		InvoiceNumber:      "test-credit-usd:13",
		Rows: []UpstreamBillingSample{{
			ModelName:           "gpt-a",
			RequestId:           "req-credit-usd",
			InputTokens:         1000,
			OriginalCostDecimal: "0.01",
			UpstreamCostUSD:     0.01,
		}},
	})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, UpstreamSampleMatched, result.Rows[0].Status)
	assert.InDelta(t, wantRealUSD, result.Rows[0].UpstreamCostUSD, 1e-12)
	assert.InDelta(t, 0, result.Rows[0].DifferenceUSD, 1e-12)

	// 非 Uter-API 渠道显式声明额度美元时必须 fail-closed，不能悄悄换算。
	other := model.Channel{Name: "not-uter-api", Type: 58}
	_, err = ImportUpstreamBillingInvoice(&other, UpstreamInvoiceImportRequest{
		Currency: "USD", CreditUSDToRealUSD: true,
		Rows: []UpstreamBillingSample{{ModelName: "gpt-a", UpstreamCostUSD: 0.01}},
	})
	require.Error(t, err)
}

// 显式发票导入必须按渠道区分额度美元身份：Uter-API/xxapi.ai 用 1.0304，
// Uter Route/Dreamrouter 用 6.886，其它渠道仍然 fail-closed。
func TestCreditUSDProviderForChannel(t *testing.T) {
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	previous := common.OptionMap[UterRouteUpstreamURLOption]
	t.Cleanup(func() { common.OptionMap[UterRouteUpstreamURLOption] = previous })
	common.OptionMap[UterRouteUpstreamURLOption] = "https://api.dreamrouter.ai"

	routeBase := "https://api.dreamrouter.ai"
	apiBase := "https://xxapi.ai"
	otherBase := "https://example.com"
	assert.Equal(t, "uterapi", creditUSDProviderForChannel(&model.Channel{Type: constant.ChannelTypeUterAPI}))
	assert.Equal(t, "uterroute", creditUSDProviderForChannel(&model.Channel{Type: constant.ChannelTypeUterRoute}))
	assert.Equal(t, "uterroute", creditUSDProviderForChannel(&model.Channel{Type: constant.ChannelTypeOpenAI, BaseURL: &routeBase}))
	assert.Equal(t, "uterapi", creditUSDProviderForChannel(&model.Channel{Type: constant.ChannelTypeOpenAI, BaseURL: &apiBase}))
	assert.Empty(t, creditUSDProviderForChannel(&model.Channel{Type: 58, BaseURL: &otherBase}))
	assert.Empty(t, creditUSDProviderForChannel(nil))
}

func TestImportUpstreamInvoiceNormalizesUterRouteCreditUSD(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{},
		&model.BillingPriceSnapshot{},
		&model.BillingCostBreakdown{},
		&model.UpstreamBillingInvoice{},
		&model.BillingFinancialLedger{},
	))
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })

	previousRate := operation_setting.USDExchangeRate
	previousAPI := operation_setting.GetUterAPICreditPurchaseCostRate()
	previousRoute := operation_setting.GetUterRouteCreditPurchaseCostRate()
	operation_setting.USDExchangeRate = 7.3
	operation_setting.SetUterAPICreditPurchaseCostRate(1.0304)
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)
	t.Cleanup(func() {
		operation_setting.USDExchangeRate = previousRate
		operation_setting.SetUterAPICreditPurchaseCostRate(previousAPI)
		operation_setting.SetUterRouteCreditPurchaseCostRate(previousRoute)
	})

	channel := model.Channel{Name: "route-credit-usd", Type: constant.ChannelTypeUterRoute}
	require.NoError(t, db.Create(&channel).Error)
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId: "req-route-credit", ModelName: "gpt-a", ChannelId: channel.Id,
		UsageBreakdown: `{"prompt_tokens":1000}`,
	}))
	factor, err := currentUterAPICreditUSDToRealUSDFactorForProvider("uterroute")
	require.NoError(t, err)
	wantRealUSD, _ := decimal.NewFromFloat(0.01).Mul(factor).Float64()
	require.NoError(t, model.SaveBillingCostBreakdowns([]model.BillingCostBreakdown{
		{RequestId: "req-route-credit", ModelName: "gpt-a", ChannelId: channel.Id, Dimension: "input", Quantity: 1000, AmountUSD: model.MoneyFromFloat(wantRealUSD)},
	}))

	result, err := ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period:             "2026-12-07",
		Currency:           "USD",
		CreditUSDToRealUSD: true,
		Source:             "test-route-credit",
		InvoiceNumber:      "test-route-credit:1",
		Rows: []UpstreamBillingSample{{
			ModelName:           "gpt-a",
			RequestId:           "req-route-credit",
			InputTokens:         1000,
			OriginalCostDecimal: "0.01",
			UpstreamCostUSD:     0.01,
		}},
	})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, UpstreamSampleMatched, result.Rows[0].Status)
	assert.InDelta(t, wantRealUSD, result.Rows[0].UpstreamCostUSD, 1e-12)
	assert.InDelta(t, 0, result.Rows[0].DifferenceUSD, 1e-12)

	// 用 Uter-API 成本率换算的旧口径必须无法匹配，证明两条链路确实隔离。
	apiFactor, err := currentUterAPICreditUSDToRealUSDFactorForProvider("uterapi")
	require.NoError(t, err)
	wrongUSD, _ := decimal.NewFromFloat(0.01).Mul(apiFactor).Float64()
	assert.NotEqual(t, wantRealUSD, wrongUSD)
}
