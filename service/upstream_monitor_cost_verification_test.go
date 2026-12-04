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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// 监测报告必须携带 §4.6 三对账关系的生产结论。这里不调用真实上游，只用
// 已落库的同 request id 冻结成本行、发票行和授权余额证据验证接线。
func TestMonitorCostVerificationUsesStoredInvoiceEvidence(t *testing.T) {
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
		{name: "real balance reconciles", authorized: true, balanceUSD: 0.004, wantOutcome: CostVerificationVerified},
		{name: "no account authorization", authorized: false, balanceUSD: 0.004, wantOutcome: CostVerificationBlocked},
		{name: "missing balance evidence", authorized: true, balanceUSD: 0, wantOutcome: CostVerificationBlocked},
		{name: "balance differs from invoice", authorized: true, balanceUSD: 0.009, wantOutcome: CostVerificationMismatch},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requestID := fmt.Sprintf("monitor-cost-%d", i)
			require.NoError(t, model.SaveBillingPriceSnapshot(model.BillingPriceSnapshot{
				RequestId:      requestID,
				ModelName:      "gpt-a",
				ChannelId:      channel.Id,
				UsageBreakdown: `{"prompt_tokens":1000,"completion_tokens":500}`,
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
					InputTokens: 1000, OutputTokens: 500, UpstreamCostUSD: 0.004,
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
