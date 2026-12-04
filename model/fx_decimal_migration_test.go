package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newFXMigrationTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&BillingExchangeRate{}, &UpstreamBillingInvoice{}, &BillingFinancialLedger{}))
	return db
}

func TestMigrateFXDecimalFields(t *testing.T) {
	db := newFXMigrationTestDB(t)
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })

	// 历史数据只有 float64，没有 decimal。
	require.NoError(t, db.Create(&BillingExchangeRate{
		BaseCurrency: "CNY", QuoteCurrency: "USD", EffectiveAt: 1700000000,
		Rate: 7.2, Source: "ecb-daily", Version: "legacy-v",
	}).Error)
	require.NoError(t, db.Create(&UpstreamBillingInvoice{
		ChannelId: 1, Currency: "CNY", FXRate: 7.2,
		OriginalTotal: 14.4, TotalUpstreamUSD: 2, TotalUterUSD: 2.1,
	}).Error)
	require.NoError(t, db.Create(&BillingFinancialLedger{
		EntryKey: "k1", EntryType: BillingLedgerEntrySupplierInvoice,
		Currency: "CNY", FXRate: 7.2, OriginalAmount: MoneyFromFloat(14.4), AmountUSD: MoneyFromFloat(2),
	}).Error)

	report, err := MigrateFXDecimalFields(db)
	require.NoError(t, err)
	require.Equal(t, 1, report.RatesBackfilledFromFloat)
	require.Equal(t, 1, report.InvoicesBackfilled)
	require.Equal(t, 1, report.LedgerBackfilled)

	// 回填值来自 float64，是近似值；原始来源与有效时间保留。
	rate, err := LatestBillingExchangeRate("CNY", "USD", 1700000000)
	require.NoError(t, err)
	require.Equal(t, decimal.NewFromFloat(7.2).String(), rate.RateDecimal)
	require.Equal(t, "ecb-daily", rate.Source)
	require.Equal(t, "legacy-v", rate.Version)
	require.True(t, rate.IsLegacyFloat() == false, "rate_decimal now populated")

	var inv UpstreamBillingInvoice
	require.NoError(t, db.First(&inv).Error)
	require.Equal(t, decimal.NewFromFloat(14.4).String(), inv.OriginalTotalDecimal)
	require.Equal(t, decimal.NewFromFloat(7.2).String(), inv.FXRateDecimal)
	require.Equal(t, 14.4, inv.OriginalTotal, "legacy float field must be preserved")

	var entry BillingFinancialLedger
	require.NoError(t, db.First(&entry).Error)
	require.Equal(t, decimal.NewFromFloat(7.2).String(), entry.FXRateDecimal)

	// 幂等：再跑一次，不再回填任何行。
	report2, err := MigrateFXDecimalFields(db)
	require.NoError(t, err)
	require.Equal(t, 0, report2.RatesBackfilledFromFloat)
	require.Equal(t, 0, report2.InvoicesBackfilled)
	require.Equal(t, 0, report2.LedgerBackfilled)
	require.GreaterOrEqual(t, report2.RatesAlreadyExact, 1)
	require.GreaterOrEqual(t, report2.InvoicesAlreadyExact, 1)
}

func TestMigrateFXDecimalFieldsDoesNotOverwriteExact(t *testing.T) {
	db := newFXMigrationTestDB(t)
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })
	require.NoError(t, db.Create(&BillingExchangeRate{
		BaseCurrency: "EUR", QuoteCurrency: "USD", EffectiveAt: 1700000001,
		Rate: 1.1, RateDecimal: "1.1000000000000001", Source: "official",
	}).Error)

	_, err := MigrateFXDecimalFields(db)
	require.NoError(t, err)
	rate, err := LatestBillingExchangeRate("EUR", "USD", 1700000001)
	require.NoError(t, err)
	require.Equal(t, "1.1000000000000001", rate.RateDecimal, "exact value must never be overwritten by float migration")
}
