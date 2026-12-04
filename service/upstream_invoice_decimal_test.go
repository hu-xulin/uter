package service

import (
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/model"
)

func newInvoiceDecimalTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.ChannelModelPricing{}, &model.UpstreamBillingInvoice{}, &model.BillingFinancialLedger{}, &model.BillingExchangeRate{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
}

func TestImportInvoiceDecimalAccumulation(t *testing.T) {
	newInvoiceDecimalTestDB(t)
	channel := model.Channel{Name: "invoice-decimal", Type: 58}
	require.NoError(t, model.DB.Create(&channel).Error)

	// 100 行极小金额：每行 0.00000001 CNY，换算率 0.1，累加不能漂移。
	rows := make([]UpstreamBillingSample, 100)
	for i := range rows {
		rows[i] = UpstreamBillingSample{
			ModelName:           fmt.Sprintf("unknown-%d", i),
			OriginalCostDecimal: "0.00000001",
		}
	}
	result, err := ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period: "2026-12-decimal", Currency: "CNY", Source: "precision.csv",
		FXRateDecimal: "0.1",
		Rows:          rows,
	})
	require.NoError(t, err)

	expectedOriginal := decimal.RequireFromString("0.00000001").Mul(decimal.NewFromInt(100))
	expectedUSD := expectedOriginal.Mul(decimal.RequireFromString("0.1"))
	require.Equal(t, expectedOriginal.String(), result.Invoice.OriginalTotalDecimal)
	require.Equal(t, expectedUSD.String(), result.Invoice.TotalUpstreamUSDDecimal)
	require.Equal(t, "0.1", result.Invoice.FXRateDecimal)

	// 明细与汇总一致：每行 UpstreamCostDecimal 之和 == 汇总。
	sum := decimal.Zero
	for _, row := range result.Rows {
		amount, err := decimal.NewFromString(row.UpstreamCostDecimal)
		require.NoError(t, err)
		sum = sum.Add(amount)
	}
	require.Equal(t, result.Invoice.TotalUpstreamUSDDecimal, sum.String())

	// 财务流水与账单金额一致，且流水读的是精确快照。
	var entries []model.BillingFinancialLedger
	require.NoError(t, model.DB.Where("entry_type = ?", model.BillingLedgerEntrySupplierInvoice).Find(&entries).Error)
	require.Len(t, entries, 1)
	require.Equal(t, expectedOriginal.String(), entries[0].OriginalAmount.String())
	require.Equal(t, expectedUSD.String(), entries[0].AmountUSD.String())
	require.Equal(t, "0.1", entries[0].FXRateDecimal)
	require.Equal(t, result.Invoice.FXVersion, entries[0].FXVersion)
}

func TestImportInvoiceDecimal5000Rows(t *testing.T) {
	newInvoiceDecimalTestDB(t)
	channel := model.Channel{Name: "invoice-decimal-5000", Type: 58}
	require.NoError(t, model.DB.Create(&channel).Error)

	rows := make([]UpstreamBillingSample, 5000)
	for i := range rows {
		rows[i] = UpstreamBillingSample{
			ModelName:           fmt.Sprintf("m-%d", i),
			OriginalCostDecimal: "0.00000001",
		}
	}
	result, err := ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period: "2026-12-5000", Currency: "CNY", Source: "bulk.csv",
		FXRateDecimal: "0.138888888888",
		Rows:          rows,
	})
	require.NoError(t, err)
	expected := decimal.RequireFromString("0.00000001").Mul(decimal.NewFromInt(5000)).Mul(decimal.RequireFromString("0.138888888888"))
	require.Equal(t, expected.String(), result.Invoice.TotalUpstreamUSDDecimal)
}

func TestImportInvoiceRejectsConflictingFXFields(t *testing.T) {
	newInvoiceDecimalTestDB(t)
	channel := model.Channel{Name: "invoice-fx-conflict", Type: 58}
	require.NoError(t, model.DB.Create(&channel).Error)
	rows := []UpstreamBillingSample{{ModelName: "m", OriginalCostDecimal: "1"}}

	// 新旧字段数值不同 -> 拒绝，不能静默选一个。
	_, err := ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period: "2026-12-conflict", Currency: "CNY", Source: "x.csv",
		FXRate: 7.2, FXRateDecimal: "7.3", Rows: rows,
	})
	require.Error(t, err)

	// 归一化后相同 -> 接受。
	_, err = ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period: "2026-12-same", Currency: "CNY", Source: "x.csv",
		FXRate: 7.2, FXRateDecimal: "7.200000", Rows: rows,
	})
	require.NoError(t, err)
}

func TestImportInvoiceNegativeDecimalRejected(t *testing.T) {
	newInvoiceDecimalTestDB(t)
	channel := model.Channel{Name: "invoice-neg", Type: 58}
	require.NoError(t, model.DB.Create(&channel).Error)

	_, err := ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period: "2026-12-neg", Currency: "USD", Source: "x.csv",
		Rows: []UpstreamBillingSample{{ModelName: "m", OriginalCostDecimal: "-1"}},
	})
	require.Error(t, err, "negative invoice amount must be rejected")
}
