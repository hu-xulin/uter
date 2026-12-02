package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/model"
)

// P0-A：同一份供应商账单重复导入不得重复入账。幂等键必须来自稳定的
// 文档身份（渠道+期间+币种+原始行内容哈希），而不是数据库自增 ID。
func TestAuditP0DuplicateInvoiceImportIsIdempotent(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelModelPricing{}, &model.UpstreamBillingInvoice{},
		&model.BillingFinancialLedger{}, &model.BillingExchangeRate{},
	))
	prev := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = prev })

	channel := model.Channel{Name: "invoice-idem", Type: 58}
	require.NoError(t, db.Create(&channel).Error)

	req := UpstreamInvoiceImportRequest{
		Period: "2026-11", Source: "supplier-2026-11.csv", Currency: "USD",
		Rows: []UpstreamBillingSample{
			{ModelName: "unknown-a", InputTokens: 100, UpstreamCostUSD: 0.01},
			{ModelName: "unknown-b", InputTokens: 200, UpstreamCostUSD: 0.02},
		},
	}
	first, err := ImportUpstreamBillingInvoice(&channel, req)
	require.NoError(t, err)
	second, err := ImportUpstreamBillingInvoice(&channel, req)
	require.NoError(t, err)

	require.Equal(t, first.Invoice.Id, second.Invoice.Id,
		"重复导入必须返回同一张发票，不得新建记录")
	require.NotEmpty(t, first.Invoice.Fingerprint, "发票必须有稳定文档指纹")

	var invoices []model.UpstreamBillingInvoice
	require.NoError(t, db.Find(&invoices).Error)
	require.Len(t, invoices, 1, "重复导入只能有一条发票")

	var entries []model.BillingFinancialLedger
	require.NoError(t, db.Where("entry_type = ?", model.BillingLedgerEntrySupplierInvoice).Find(&entries).Error)
	require.Len(t, entries, 1, "重复导入只能有一条财务账本记录")
	require.NotNil(t, first.Invoice.Fingerprint)
	require.Contains(t, entries[0].EntryKey, *first.Invoice.Fingerprint,
		"账本幂等键必须绑定稳定指纹而非自增 ID")
	require.InDelta(t, 0.03, entries[0].AmountUSD.Float64(), 1e-9)
}

// P0-A：财务 Ledger 写入失败必须让整次发票导入失败，且发票不得落库。
// 用未迁移 ledger 表的数据库注入真实写入失败；在修复前发票会先落库、
// Ledger 失败只记日志，读者会看到"导入成功但无账本"。
func TestAuditP0LedgerFailureRollsBackInvoice(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	// 故意不迁移 BillingFinancialLedger：写入账本必然失败。
	require.NoError(t, db.AutoMigrate(
		&model.Channel{}, &model.ChannelModelPricing{}, &model.UpstreamBillingInvoice{},
	))
	prev := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = prev })

	channel := model.Channel{Name: "invoice-tx", Type: 58}
	require.NoError(t, db.Create(&channel).Error)

	_, err = ImportUpstreamBillingInvoice(&channel, UpstreamInvoiceImportRequest{
		Period: "2026-12", Source: "supplier.csv", Currency: "USD",
		Rows: []UpstreamBillingSample{{ModelName: "unknown", InputTokens: 100, UpstreamCostUSD: 0.01}},
	})
	require.Error(t, err, "账本写入失败时整次导入必须失败")

	var invoices []model.UpstreamBillingInvoice
	require.NoError(t, db.Find(&invoices).Error)
	require.Empty(t, invoices, "事务失败后发票不得残留")
}
