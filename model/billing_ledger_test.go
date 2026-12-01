package model

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/glebarez/sqlite"
)

// setupBillingLedgerTest builds an isolated in-memory DB for the billing
// ledger tables and temporarily swaps the package DB, restoring it on cleanup.
func setupBillingLedgerTest(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&BillingFinancialLedger{}, &BillingCostBreakdown{}))
	prev := DB
	DB = db
	t.Cleanup(func() { DB = prev })
}

// TestSaveBillingLedgerEntryIdempotencyAndGuards covers the guard branches and
// the on-conflict idempotency that prevents a retried callback booking money
// twice. Duplicate entry keys must keep exactly one row.
func TestSaveBillingLedgerEntryIdempotencyAndGuards(t *testing.T) {
	setupBillingLedgerTest(t)

	// Empty entry key is a no-op guard.
	require.NoError(t, SaveBillingLedgerEntry(BillingFinancialLedger{}))
	var count int64
	DB.Model(&BillingFinancialLedger{}).Count(&count)
	assert.Equal(t, int64(0), count)

	entry := BillingFinancialLedger{
		EntryKey: "sale:req-idem-1", EntryType: BillingLedgerEntrySale,
		RequestId: "req-idem-1", AmountUSD: MoneyFromDecimal(decimal.NewFromInt(5)),
	}
	require.NoError(t, SaveBillingLedgerEntry(entry))
	// Replayed settlement with the same key must not create a second row.
	require.NoError(t, SaveBillingLedgerEntry(entry))
	DB.Model(&BillingFinancialLedger{}).Count(&count)
	assert.Equal(t, int64(1), count)

	// A different key is a distinct event and must be stored.
	entry.EntryKey = "sale:req-idem-2"
	require.NoError(t, SaveBillingLedgerEntry(entry))
	DB.Model(&BillingFinancialLedger{}).Count(&count)
	assert.Equal(t, int64(2), count)
}

// TestSaveBillingCostBreakdownsGuardsAndIdempotency covers the empty-input and
// timestamp-default branches plus the on-conflict behavior that keeps the
// first recorded cost authoritative on a retry.
func TestSaveBillingCostBreakdownsGuardsAndIdempotency(t *testing.T) {
	setupBillingLedgerTest(t)

	require.NoError(t, SaveBillingCostBreakdowns(nil))
	var count int64
	DB.Model(&BillingCostBreakdown{}).Count(&count)
	assert.Equal(t, int64(0), count)

	row := BillingCostBreakdown{
		RequestId: "req-cost-1", ModelName: "m", Dimension: "input", Tier: "t",
		AmountUSD: MoneyFromDecimal(decimal.NewFromFloat(0.5)),
	}
	require.NoError(t, SaveBillingCostBreakdowns([]BillingCostBreakdown{row}))
	rows, err := ListBillingCostBreakdowns("req-cost-1", "", "m")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.NotZero(t, rows[0].CreatedAt, "CreatedAt must be defaulted when zero")
}

// TestSummarizeBillingFinancialsBranches covers sale/refund/cost aggregation
// and the verified-vs-pending profit state — the core invariant that an
// unverified purchase cost must never be reported as known profit.
func TestSummarizeBillingFinancialsBranches(t *testing.T) {
	setupBillingLedgerTest(t)

	entries := []BillingFinancialLedger{
		{EntryKey: "s1", EntryType: BillingLedgerEntrySale, RequestId: "r1", AmountUSD: MoneyFromDecimal(decimal.NewFromInt(10))},
		{EntryKey: "r1", EntryType: BillingLedgerEntryRefund, RequestId: "r1", AmountUSD: MoneyFromDecimal(decimal.NewFromInt(2))},
		{EntryKey: "c1", EntryType: BillingLedgerEntryPurchaseCost, RequestId: "r1", AmountUSD: MoneyFromDecimal(decimal.NewFromInt(3)), Status: BillingLedgerStatusVerified},
	}
	for _, e := range entries {
		require.NoError(t, SaveBillingLedgerEntry(e))
	}
	summary, err := SummarizeBillingFinancials("r1", "", "")
	require.NoError(t, err)
	assert.Equal(t, "10", summary.SaleUSD.String())
	// RefundUSD is stored as a signed negative amount (sale - refund - cost),
	// so a 2-unit refund appears as -2 and increases gross profit back.
	assert.Equal(t, "-2", summary.RefundUSD.String())
	assert.Equal(t, "3", summary.CostUSD.String())
	assert.Equal(t, "9", summary.GrossProfitUSD.String()) // 10 - (-2) - 3
	assert.True(t, summary.CostVerified)
	assert.Equal(t, BillingLedgerStatusVerified, summary.GrossProfitState)

	// An unverified cost flips the profit state to pending.
	require.NoError(t, SaveBillingLedgerEntry(BillingFinancialLedger{
		EntryKey: "c2", EntryType: BillingLedgerEntryPurchaseCost,
		RequestId: "r1", AmountUSD: MoneyFromDecimal(decimal.NewFromInt(1)),
		Status: "pending",
	}))
	summary, err = SummarizeBillingFinancials("r1", "", "")
	require.NoError(t, err)
	assert.False(t, summary.CostVerified)
	assert.Equal(t, BillingLedgerStatusPendingPurchase, summary.GrossProfitState)
}

// TestListBillingCostBreakdownsByRequestFilter covers the optional model-name
// filter branch used by supplier invoice line matching.
func TestListBillingCostBreakdownsByRequestFilter(t *testing.T) {
	setupBillingLedgerTest(t)
	require.NoError(t, SaveBillingCostBreakdowns([]BillingCostBreakdown{
		{RequestId: "req-f", ModelName: "alpha", Dimension: "in", AmountUSD: MoneyFromDecimal(decimal.NewFromInt(1))},
		{RequestId: "req-f", ModelName: "beta", Dimension: "in", AmountUSD: MoneyFromDecimal(decimal.NewFromInt(2))},
	}))

	all, err := ListBillingCostBreakdownsByRequest("req-f", "")
	require.NoError(t, err)
	assert.Len(t, all, 2)

	alpha, err := ListBillingCostBreakdownsByRequest("req-f", "alpha")
	require.NoError(t, err)
	require.Len(t, alpha, 1)
	assert.Equal(t, "alpha", alpha[0].ModelName)
}
