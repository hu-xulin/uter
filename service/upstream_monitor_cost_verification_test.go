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
	"fmt"
	"os"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// 监测报告必须携带 §4.6 三对账关系的生产结论。这里不调用真实上游，只用
// 已落库的同 request id 冻结成本行、发票行和余额证据验证接线；发票头里的
// 请求授权布尔不算服务端凭据，因此监测侧必须保持 BLOCKED。
func TestMonitorCostVerificationUsesStoredInvoiceEvidence(t *testing.T) {
	withUpstreamAuthorityVerifier(t, func(int, []string) (UpstreamAccountAuthority, error) {
		return UpstreamAccountAuthority{}, nil
	})
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{},
		&model.UpstreamBillingInvoice{},
	))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "monitor-cost-verification", Type: 58}
	require.NoError(t, db.Create(&channel).Error)

	cases := []struct {
		name        string
		authorized  bool
		balanceUSD  float64
		wantOutcome CostVerificationOutcome
	}{
		{name: "stored request flag cannot grant authority", authorized: true, balanceUSD: 0.004, wantOutcome: CostVerificationBlocked},
		{name: "no account authorization", authorized: false, balanceUSD: 0.004, wantOutcome: CostVerificationBlocked},
		{name: "missing balance evidence", authorized: true, balanceUSD: 0, wantOutcome: CostVerificationBlocked},
		{name: "balance differs from invoice", authorized: true, balanceUSD: 0.009, wantOutcome: CostVerificationBlocked},
	}
	// Independent theoretical cost: 1000 prompt tokens × model_ratio 1 × group 1
	// = 1000 quota; quota_per_unit 250000 → $0.004. The price contract is
	// deliberately separate from the stored costRows below, proving VERIFIED is
	// derived independently rather than from the production settlement engine.
	contract, contractErr := common.Marshal(model.ChannelBillingPricing{
		ModelRatio: 1, UsePrice: false,
	})
	require.NoError(t, contractErr)
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requestID := fmt.Sprintf("monitor-cost-%d", i)
			require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
				RequestId:      requestID,
				ModelName:      "gpt-a",
				ChannelId:      channel.Id,
				UsageBreakdown: `{"prompt_tokens":1000,"completion_tokens":0}`,
				PriceContract:  string(contract),
				GroupRatio:     1,
				QuotaPerUnit:   250000,
				SettleStatus:   model.BillingSnapshotStatusSettled,
			}))
			require.NoError(t, model.SaveBillingCostBreakdowns([]model.BillingCostBreakdown{
				{RequestId: requestID, ModelName: "gpt-a", ChannelId: channel.Id,
					Dimension: "input", AmountUSD: model.MoneyFromFloat(0.002), Verified: true},
				{RequestId: requestID, ModelName: "gpt-a", ChannelId: channel.Id,
					Dimension: "output", AmountUSD: model.MoneyFromFloat(0.002), Verified: true},
			}))
			rows := []UpstreamInvoiceRow{{
				UpstreamBillingSample: UpstreamBillingSample{
					ModelName: "gpt-a", RequestId: requestID,
					InputTokens: 1000, OutputTokens: 0, UpstreamCostUSD: 0.004,
				},
				Status: UpstreamSampleMatched,
			}}
			encoded, err := common.Marshal(rows)
			require.NoError(t, err)
			fingerprint := fmt.Sprintf("monitor-cost-fp-%d", i)
			invoice := model.UpstreamBillingInvoice{
				ChannelId: channel.Id, Fingerprint: &fingerprint,
				SupplierAccount: "acct-real", Source: "supplier.csv",
				CostVerificationAuthorized: tc.authorized, BalanceDeltaUSD: tc.balanceUSD,
				Rows: string(encoded),
			}
			require.NoError(t, db.Create(&invoice).Error)

			row, storedInvoice, matched := supplierInvoiceEvidenceForRequest(channel.Id, requestID)
			require.True(t, matched)
			snapshot, err := model.GetBillingPriceSnapshotByRequest(requestID, "gpt-a")
			require.NoError(t, err)
			costRows, err := model.ListBillingCostBreakdowns(requestID, "", "gpt-a")
			require.NoError(t, err)

			got := costVerificationFromMonitorEvidence(requestID, snapshot, costRows, row, storedInvoice)
			assert.Equal(t, tc.wantOutcome, got.Outcome)
			assert.Equal(t, tc.wantOutcome == CostVerificationVerified, got.IsVerified())
			if tc.wantOutcome == CostVerificationVerified {
				assert.True(t, got.TheoreticalVsBill)
				assert.True(t, got.BillVsBalance)
				assert.True(t, got.UsageVsBill)
			}
		})
	}
}

// 静态守卫：成本验证必须留在监测生产链里，不能退化成只在账单导入接口里跑。
func TestMonitorCostVerificationProductionWiring(t *testing.T) {
	billing, err := os.ReadFile("upstream_monitor_billing.go")
	require.NoError(t, err)
	assert.Contains(t, string(billing), "costVerificationFromMonitorEvidence(")
	assert.Contains(t, string(billing), "recon.CostVerification")

	types, err := os.ReadFile("upstream_monitor_types.go")
	require.NoError(t, err)
	assert.Contains(t, string(types), "CostVerification CostVerificationResult `json:\"cost_verification\"`")
}

// 没有服务端真实账户凭据时，即使有独立价格契约、账单与余额完美吻合，也绝
// 不能标记 VERIFIED。这是方案 §4.6/H7 的核心护栏：禁止把请求布尔或夹具
// 当成真实采购成本验证授权。
func TestMonitorCostVerificationWithoutServerAuthorityIsBlocked(t *testing.T) {
	withUpstreamAuthorityVerifier(t, func(int, []string) (UpstreamAccountAuthority, error) {
		return UpstreamAccountAuthority{}, nil
	})
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{},
		&model.UpstreamBillingInvoice{},
	))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "no-independent-contract", Type: 58}
	require.NoError(t, db.Create(&channel).Error)
	requestID := "no-contract-req"
	// Snapshot intentionally has NO PriceContract and NO BillingExpression:
	// the independent recomputation cannot derive a theoretical cost.
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId: requestID, ModelName: "gpt-a", ChannelId: channel.Id,
		UsageBreakdown: `{"prompt_tokens":1000,"completion_tokens":0}`,
		SettleStatus:   model.BillingSnapshotStatusSettled,
	}))
	rows := []UpstreamInvoiceRow{{
		UpstreamBillingSample: UpstreamBillingSample{
			ModelName: "gpt-a", RequestId: requestID,
			InputTokens: 1000, OutputTokens: 0, UpstreamCostUSD: 0.004,
		},
		Status: UpstreamSampleMatched,
	}}
	encoded, err := common.Marshal(rows)
	require.NoError(t, err)
	fingerprint := "no-contract-fp"
	invoice := model.UpstreamBillingInvoice{
		ChannelId: channel.Id, Fingerprint: &fingerprint,
		SupplierAccount: "acct-real", Source: "supplier.csv",
		CostVerificationAuthorized: true, BalanceDeltaUSD: 0.004,
		Rows: string(encoded),
	}
	require.NoError(t, db.Create(&invoice).Error)

	row, storedInvoice, matched := supplierInvoiceEvidenceForRequest(channel.Id, requestID)
	require.True(t, matched)
	snapshot, err := model.GetBillingPriceSnapshotByRequest(requestID, "gpt-a")
	require.NoError(t, err)
	got := costVerificationFromMonitorEvidence(requestID, snapshot, nil, row, storedInvoice)
	assert.Equal(t, CostVerificationBlocked, got.Outcome,
		"without server-side account authority, cost verification must be BLOCKED")
	assert.False(t, got.IsVerified(), "a fixture with no independent contract must never be VERIFIED")
}

// 服务端真实账户授权成功后，监测侧必须只用服务端推导的余额变化；发票头里
// 的旧余额和请求授权布尔不能改变结论，也不能被回显为成本验证依据。
func TestMonitorCostVerificationWithServerAuthorityIgnoresStoredBalance(t *testing.T) {
	requestID := "monitor-server-authority-req"
	expectedChannelID := 0
	withUpstreamAuthorityVerifier(t, func(channelID int, ids []string) (UpstreamAccountAuthority, error) {
		assert.Equal(t, expectedChannelID, channelID)
		assert.Equal(t, []string{requestID}, ids)
		return UpstreamAccountAuthority{
			HasAuthority:    true,
			BalanceDeltaUSD: decimal.NewFromFloat(0.004),
			Evidence:        upstreamAccountAuthorityEvidence,
			VerifiedAt:      456,
		}, nil
	})

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.BillingPriceSnapshot{}, &model.BillingCostBreakdown{},
		&model.UpstreamBillingInvoice{},
	))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	channel := model.Channel{Name: "monitor-server-authority", Type: 58}
	require.NoError(t, db.Create(&channel).Error)
	expectedChannelID = channel.Id

	contract, err := common.Marshal(model.ChannelBillingPricing{ModelRatio: 1, UsePrice: false})
	require.NoError(t, err)
	require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
		RequestId:      requestID,
		ModelName:      "gpt-a",
		ChannelId:      channel.Id,
		UsageBreakdown: `{"prompt_tokens":1000,"completion_tokens":0}`,
		PriceContract:  string(contract),
		UsageSemantic:  "openai",
		GroupRatio:     1,
		QuotaPerUnit:   250000,
		SettleStatus:   model.BillingSnapshotStatusSettled,
	}))
	rows := []UpstreamInvoiceRow{{
		UpstreamBillingSample: UpstreamBillingSample{
			ModelName: "gpt-a", RequestId: requestID,
			InputTokens: 1000, OutputTokens: 0, UpstreamCostUSD: 0.004,
		},
		Status: UpstreamSampleMatched,
	}}
	encoded, err := common.Marshal(rows)
	require.NoError(t, err)
	fingerprint := "monitor-server-authority-fp"
	invoice := model.UpstreamBillingInvoice{
		ChannelId: channel.Id, Fingerprint: &fingerprint,
		SupplierAccount: "acct-real", Source: "supplier.csv",
		CostVerificationAuthorized: true, BalanceDeltaUSD: 0.009,
		Rows: string(encoded),
	}
	require.NoError(t, db.Create(&invoice).Error)

	row, storedInvoice, matched := supplierInvoiceEvidenceForRequest(channel.Id, requestID)
	require.True(t, matched)
	snapshot, err := model.GetBillingPriceSnapshotByRequest(requestID, "gpt-a")
	require.NoError(t, err)
	got := costVerificationFromMonitorEvidence(requestID, snapshot, nil, row, storedInvoice)
	assert.Equal(t, CostVerificationVerified, got.Outcome)
	assert.True(t, got.IsVerified())
	assert.True(t, got.TheoreticalVsBill)
	assert.True(t, got.BillVsBalance)
	assert.True(t, got.UsageVsBill)
	assert.Equal(t, upstreamAccountAuthorityEvidence, got.AuthorityEvidence)
	assert.Equal(t, "0.004", got.BalanceDeltaUSD)
	assert.Equal(t, int64(456), got.VerifiedAt)
}

// 逐维六态结论必须随报告落库并可恢复，否则从报告重建的结果会静默丢失
// 独立验证结论（例如 MISMATCH 变成无判定）。
func TestMonitorReportPersistsDimensionVerdicts(t *testing.T) {
	verdicts := []DimensionVerdictDetail{{
		Dimension: "billing", Verdict: DimensionVerdictMismatch,
		ExpectedUSD: "0.004", ActualUSD: "0.009", DifferenceRatio: "1.25",
		PriceStatus: "NEEDS_REVIEW", Reason: "bill exceeds theoretical cost",
	}}
	encoded, err := common.Marshal(verdicts)
	require.NoError(t, err)
	report := &model.UpstreamMonitorReport{
		Dimensions:        "[]",
		Metrics:           "{}",
		Probes:            "[]",
		DimensionVerdicts: string(encoded),
	}
	restored := monitorResultFromReport(report)
	require.NotNil(t, restored)
	require.Len(t, restored.DimensionVerdicts, 1)
	assert.Equal(t, DimensionVerdictMismatch, restored.DimensionVerdicts[0].Verdict)
	assert.Equal(t, "0.009", restored.DimensionVerdicts[0].ActualUSD)
	assert.Equal(t, "NEEDS_REVIEW", restored.DimensionVerdicts[0].PriceStatus)
}
