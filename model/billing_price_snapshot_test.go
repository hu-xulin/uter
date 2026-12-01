package model

import (
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupBillingSnapshotTest(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&BillingPriceSnapshot{}))
	prev := DB
	DB = db
	t.Cleanup(func() { DB = prev })
}

// TestUpdateBillingPriceSnapshotSettlementCAS covers the money-snapshot CAS
// state machine: only allowed source states may transition, terminal states
// reject late callbacks, and identical replays are idempotent.
func TestUpdateBillingPriceSnapshotSettlementCAS(t *testing.T) {
	setupBillingSnapshotTest(t)

	snap := BillingPriceSnapshot{
		RequestId: "cas-req", ModelName: "m", SettleStatus: "",
		PreConsumedQuota: 5,
	}
	require.NoError(t, SaveBillingPriceSnapshot(snap))

	// pending -> settled succeeds via CAS.
	require.NoError(t, UpdateBillingPriceSnapshotSettlement("cas-req", "", "m", SettlementPatch{
		PreConsumed: 5, Settled: 5, Status: BillingSnapshotStatusSettled,
	}))
	got, err := GetBillingPriceSnapshot("cas-req", "", "m")
	require.NoError(t, err)
	assert.Equal(t, BillingSnapshotStatusSettled, got.SettleStatus)
	assert.EqualValues(t, 5, got.SettledQuota)

	// Identical replay is idempotent (same status + amounts).
	require.NoError(t, UpdateBillingPriceSnapshotSettlement("cas-req", "", "m", SettlementPatch{
		PreConsumed: 5, Settled: 5, Status: BillingSnapshotStatusSettled,
	}))

	// settled is terminal: a late refund callback cannot move it (the refunded
	// transition only allows ""/pending/settle_failed source states).
	err = UpdateBillingPriceSnapshotSettlement("cas-req", "", "m", SettlementPatch{
		PreConsumed: 5, Settled: 5, Refund: 5, Status: BillingSnapshotStatusRefunded,
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrBillingSnapshotSettlementConflict))

	// A fresh pending snapshot can transition to refunded with a differing amount.
	require.NoError(t, SaveBillingPriceSnapshot(BillingPriceSnapshot{RequestId: "cas-refund", ModelName: "m"}))
	require.NoError(t, UpdateBillingPriceSnapshotSettlement("cas-refund", "", "m", SettlementPatch{
		PreConsumed: 3, Refund: 3, Status: BillingSnapshotStatusRefunded,
	}))
	refunded, err := GetBillingPriceSnapshot("cas-refund", "", "m")
	require.NoError(t, err)
	assert.Equal(t, BillingSnapshotStatusRefunded, refunded.SettleStatus)

	// refunded is terminal: a late success callback cannot move it back.
	err = UpdateBillingPriceSnapshotSettlement("cas-refund", "", "m", SettlementPatch{
		PreConsumed: 3, Settled: 3, Status: BillingSnapshotStatusSettled,
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrBillingSnapshotSettlementConflict))
}

// TestUpdateBillingPriceSnapshotSettlementGuardsAndUnknownStatus covers the
// DB/model guards, empty status defaulting, unknown-status rejection, and the
// "no snapshot record" silent path.
func TestUpdateBillingPriceSnapshotSettlementGuardsAndUnknownStatus(t *testing.T) {
	setupBillingSnapshotTest(t)

	// Empty model name is a no-op guard.
	require.NoError(t, UpdateBillingPriceSnapshotSettlement("r", "", "", SettlementPatch{Status: "settled"}))

	// Unknown target status is rejected before any SQL.
	err := UpdateBillingPriceSnapshotSettlement("r", "", "m", SettlementPatch{Status: "bogus"})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrBillingSnapshotSettlementConflict))

	// No snapshot to complete: silent success (historical request).
	require.NoError(t, UpdateBillingPriceSnapshotSettlement("missing", "", "m", SettlementPatch{
		Status: BillingSnapshotStatusSettled, Settled: 1,
	}))

	// Empty status defaults to pending and creates a pending snapshot.
	require.NoError(t, SaveBillingPriceSnapshot(BillingPriceSnapshot{RequestId: "def", ModelName: "m"}))
	require.NoError(t, UpdateBillingPriceSnapshotSettlement("def", "", "m", SettlementPatch{}))
	got, err := GetBillingPriceSnapshot("def", "", "m")
	require.NoError(t, err)
	assert.Equal(t, BillingSnapshotStatusPending, got.SettleStatus)
}

// TestSaveBillingPriceSnapshotGuardsAndIdempotency covers the guard branch and
// duplicate-identity on-conflict behavior that keeps the first contract frozen.
func TestSaveBillingPriceSnapshotGuardsAndIdempotency(t *testing.T) {
	setupBillingSnapshotTest(t)

	require.NoError(t, SaveBillingPriceSnapshot(BillingPriceSnapshot{}))
	var count int64
	DB.Model(&BillingPriceSnapshot{}).Count(&count)
	assert.Equal(t, int64(0), count)

	s := BillingPriceSnapshot{RequestId: "idem", ModelName: "m", PricingVersion: "v1"}
	require.NoError(t, SaveBillingPriceSnapshot(s))
	// A retried callback with the same identity must not rewrite the contract.
	s.PricingVersion = "v2"
	require.NoError(t, SaveBillingPriceSnapshot(s))
	got, err := GetBillingPriceSnapshot("idem", "", "m")
	require.NoError(t, err)
	assert.Equal(t, "v1", got.PricingVersion)
}

// TestListBillingPriceSnapshotsCoversLookupPaths covers Get/List/ByRequest
// lookups used for admin display and invoice matching.
func TestListBillingPriceSnapshotsCoversLookupPaths(t *testing.T) {
	setupBillingSnapshotTest(t)
	require.NoError(t, SaveBillingPriceSnapshot(BillingPriceSnapshot{RequestId: "r1", ModelName: "m"}))
	require.NoError(t, SaveBillingPriceSnapshot(BillingPriceSnapshot{RequestId: "r2", ModelName: "m"}))

	one, err := GetBillingPriceSnapshot("r1", "", "m")
	require.NoError(t, err)
	assert.Equal(t, "r1", one.RequestId)

	byReq, err := GetBillingPriceSnapshotByRequest("r1", "m")
	require.NoError(t, err)
	assert.Equal(t, "r1", byReq.RequestId)

	list, err := ListBillingPriceSnapshots(0, 10)
	require.NoError(t, err)
	assert.Len(t, list, 2)
}
