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
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func setupReverifyDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(
		&model.UpstreamMonitorReport{},
		&model.BillingPriceSnapshot{},
		&model.BillingCostBreakdown{},
		&model.UpstreamBillingInvoice{},
	))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
	return db
}

// 报告是生成时快照，账单行随后才导入。重算必须用同一 request id 的既有凭证
// 把四级链补齐，且不能改探测结论（score/verdict），也不能发起新请求。
func TestReverifyReportBillingChainClosesLateSupplierInvoice(t *testing.T) {
	db := setupReverifyDB(t)
	const (
		reportID  = 5476
		channelID = 1442
		modelName = "claude-opus-5-5"
		requestID = "req-reverify-ok"
	)
	withUpstreamAuthorityVerifier(t, func(gotChannelID int, ids []string) (UpstreamAccountAuthority, error) {
		assert.Equal(t, channelID, gotChannelID)
		assert.Equal(t, []string{requestID}, ids)
		return UpstreamAccountAuthority{
			HasAuthority:    true,
			BalanceDeltaUSD: decimal.NewFromFloat(0.01),
			Evidence:        upstreamAccountAuthorityEvidence,
			VerifiedAt:      123,
		}, nil
	})
	recon := BillingReconciliation{
		Mode:             "full_chain",
		Status:           BillingReconMatched,
		Derivation:       BillingDerivationIndependent,
		UpstreamPrompt:   100,
		UpstreamComplete: 20,
		UterPrompt:       100,
		UterComplete:     20,
		UterRequestID:    requestID,
		TheoreticalQuota: 36,
		UterActualQuota:  36,
		Match:            true,
		QuotaDelta:       0,
		CostVerification: (ChannelCostVerificationEngine{}).Verify(CostVerificationInput{}),
	}
	// 生成时账单行还没到，快照里 supplier_invoice 必然未闭合。
	recon.Verification = buildBillingVerificationChain(recon, nil, nil, false)
	billing, err := common.Marshal(recon)
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.UpstreamMonitorReport{
		Id: reportID, TaskId: 46, Model: modelName, RunId: "run-reverify-ok",
		Score: 89, Verdict: "pass", Billing: string(billing),
	}).Error)
	contract, err := common.Marshal(model.ChannelBillingPricing{ModelRatio: 1, UsePrice: false})
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.BillingPriceSnapshot{
		RequestId:        requestID,
		ModelName:        modelName,
		ChannelId:        channelID,
		SettleStatus:     model.BillingSnapshotStatusSettled,
		PurchaseVerified: true,
		UsageBreakdown:   `{"prompt_tokens":100,"completion_tokens":20}`,
		PriceContract:    string(contract),
		UsageSemantic:    "openai",
		GroupRatio:       1,
		QuotaPerUnit:     12000,
	}).Error)
	require.NoError(t, model.SaveBillingCostBreakdowns([]model.BillingCostBreakdown{
		{
			RequestId: requestID, ModelName: modelName, ChannelId: channelID,
			Dimension: "input", AmountUSD: model.MoneyFromFloat(0.01), Verified: true,
		},
	}))
	encodedRows, err := common.Marshal([]UpstreamInvoiceRow{{
		UpstreamBillingSample: UpstreamBillingSample{
			ModelName: modelName, RequestId: requestID,
			InputTokens: 100, OutputTokens: 20, UpstreamCostUSD: 0.01,
		},
		Status: UpstreamSampleMatched,
	}})
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.UpstreamBillingInvoice{
		ChannelId: channelID, Currency: "USD", Rows: string(encodedRows),
		Matched: 1, Mismatched: 0,
	}).Error)

	chain, err := ReverifyReportBillingChain(reportID)
	require.NoError(t, err)
	require.NotNil(t, chain)
	assert.Equal(t, BillingVerifyUpstreamUsageVerified, chain.UpstreamUsage.Status)
	assert.Equal(t, BillingVerifyUterSettlementVerified, chain.UterSettlement.Status)
	assert.Equal(t, BillingVerifyPurchaseCostVerified, chain.PurchaseCost.Status)
	assert.Equal(t, BillingVerifySupplierInvoiceReconciled, chain.SupplierInvoice.Status)
	assert.True(t, chain.FullyVerified)

	var stored model.UpstreamMonitorReport
	require.NoError(t, db.Where("id = ?", reportID).First(&stored).Error)
	// 只重算验证链，探测结论必须原样保留。
	assert.Equal(t, 89, stored.Score)
	assert.Equal(t, "pass", stored.Verdict)
	var updated map[string]any
	require.NoError(t, common.UnmarshalJsonStr(stored.Billing, &updated))
	assert.NotZero(t, updated["reverified_at"])
	assert.Contains(t, updated["reverify_reason"], "supplier invoice")
	verification, ok := updated["verification"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, true, verification["fully_verified"])

	costVerification, ok := updated["cost_verification"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "VERIFIED", costVerification["outcome"])
	assert.Equal(t, upstreamAccountAuthorityEvidence, costVerification["authority_evidence"])
	assert.Equal(t, "0.01", costVerification["balance_delta_usd"])
	assert.Equal(t, float64(123), costVerification["verified_at"])
}

// 任何前置凭证缺失都必须拒绝重算，不能把生成时的旧链照抄成通过，
// 也不能用别的请求或别的渠道的账单行补齐。
func TestReverifyReportBillingChainFailClosed(t *testing.T) {
	const (
		channelID = 1442
		modelName = "m"
		requestID = "req-reverify"
	)

	type fixture struct {
		reportBilling func() string
		snapshot      *model.BillingPriceSnapshot
		costRows      bool
		invoice       bool
	}
	goodBilling := func() string {
		recon := BillingReconciliation{
			Mode: "full_chain", Status: BillingReconMatched,
			UpstreamPrompt: 100, UpstreamComplete: 20,
			UterPrompt: 100, UterComplete: 20, UterRequestID: requestID, Match: true,
		}
		encoded, _ := common.Marshal(recon)
		return string(encoded)
	}
	goodSnapshot := func() *model.BillingPriceSnapshot {
		return &model.BillingPriceSnapshot{
			RequestId: requestID, ModelName: modelName, ChannelId: channelID,
			SettleStatus: model.BillingSnapshotStatusSettled, PurchaseVerified: true,
			UsageBreakdown: `{"prompt_tokens":100,"completion_tokens":20}`,
		}
	}

	cases := []struct {
		name    string
		fixture fixture
	}{
		{
			name: "请求ID缺失",
			fixture: fixture{
				reportBilling: func() string {
					encoded, _ := common.Marshal(BillingReconciliation{Mode: "full_chain", Match: true})
					return string(encoded)
				},
				snapshot: goodSnapshot(), costRows: true, invoice: true,
			},
		},
		{
			name: "快照未结算",
			fixture: fixture{
				reportBilling: goodBilling,
				snapshot: &model.BillingPriceSnapshot{
					RequestId: requestID, ModelName: modelName, ChannelId: channelID,
					SettleStatus: "pending", UsageBreakdown: `{"prompt_tokens":100}`,
				},
				costRows: true, invoice: true,
			},
		},
		{
			name:    "成本行缺失",
			fixture: fixture{reportBilling: goodBilling, snapshot: goodSnapshot(), costRows: false, invoice: true},
		},
		{
			name:    "账单行未匹配",
			fixture: fixture{reportBilling: goodBilling, snapshot: goodSnapshot(), costRows: true, invoice: false},
		},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := setupReverifyDB(t)
			reportID := 6000 + i
			require.NoError(t, db.Create(&model.UpstreamMonitorReport{
				Id: reportID, TaskId: 46, Model: modelName,
				RunId: "run-" + string(rune('a'+i)), Billing: tc.fixture.reportBilling(),
			}).Error)
			if tc.fixture.snapshot != nil {
				require.NoError(t, db.Create(tc.fixture.snapshot).Error)
			}
			if tc.fixture.costRows {
				require.NoError(t, model.SaveBillingCostBreakdowns([]model.BillingCostBreakdown{
					{RequestId: requestID, ModelName: modelName, Dimension: "input", AmountUSD: model.MoneyFromFloat(0.01), Verified: true},
				}))
			}
			if tc.fixture.invoice {
				encodedRows, err := common.Marshal([]UpstreamInvoiceRow{{
					UpstreamBillingSample: UpstreamBillingSample{ModelName: modelName, RequestId: requestID, UpstreamCostUSD: 0.01},
					Status:                UpstreamSampleMismatched,
				}})
				require.NoError(t, err)
				require.NoError(t, db.Create(&model.UpstreamBillingInvoice{
					ChannelId: channelID, Currency: "USD", Rows: string(encodedRows), Mismatched: 1,
				}).Error)
			}

			chain, err := ReverifyReportBillingChain(reportID)
			require.Error(t, err)
			assert.Nil(t, chain)

			var stored model.UpstreamMonitorReport
			require.NoError(t, db.Where("id = ?", reportID).First(&stored).Error)
			assert.NotContains(t, stored.Billing, "reverified_at", "拒绝重算时不得改写报告")
		})
	}
}
