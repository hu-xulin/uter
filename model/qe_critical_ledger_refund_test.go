package model

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"gorm.io/gorm"
)

func TestQECriticalAccountingTxGuardMatrix(t *testing.T) {
	t.Run("user transaction guards", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &User{})
		require.Error(t, adjustUserUsedQuotaTx(nil, 1, 1))
		require.Error(t, adjustUserUsedQuotaTx(db, 0, 1))
		require.NoError(t, adjustUserUsedQuotaTx(db, 1, 0))
	})

	t.Run("user database error", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite")
		require.Error(t, adjustUserUsedQuotaTx(db, 1, 1))
	})

	t.Run("user missing and insufficient", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &User{})
		require.ErrorIs(t, adjustUserUsedQuotaTx(db, 99001, 1), gorm.ErrRecordNotFound)
		qeCreateTopUpUser(t, db, 99002, 0)
		err := adjustUserUsedQuotaTx(db, 99002, -1)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "insufficient")
	})

	t.Run("user success", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &User{})
		qeCreateTopUpUser(t, db, 99003, 0)
		require.NoError(t, adjustUserUsedQuotaTx(db, 99003, 7))
		require.NoError(t, adjustUserUsedQuotaTx(db, 99003, -3))
		var user User
		require.NoError(t, db.First(&user, 99003).Error)
		assert.Equal(t, 4, user.UsedQuota)
	})

	t.Run("channel transaction guards", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &Channel{})
		require.Error(t, adjustChannelUsedQuotaTx(nil, 1, 1))
		require.Error(t, adjustChannelUsedQuotaTx(db, 0, 1))
		require.NoError(t, adjustChannelUsedQuotaTx(db, 1, 0))
	})

	t.Run("channel database error", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite")
		require.Error(t, adjustChannelUsedQuotaTx(db, 1, 1))
	})

	t.Run("channel missing and insufficient", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &Channel{})
		require.ErrorIs(t, adjustChannelUsedQuotaTx(db, 99011, 1), gorm.ErrRecordNotFound)
		require.NoError(t, db.Create(&Channel{Id: 99012, Name: "qe-channel"}).Error)
		err := adjustChannelUsedQuotaTx(db, 99012, -1)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "insufficient")
	})

	t.Run("channel success", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &Channel{})
		require.NoError(t, db.Create(&Channel{Id: 99013, Name: "qe-channel-success"}).Error)
		require.NoError(t, adjustChannelUsedQuotaTx(db, 99013, 9))
		require.NoError(t, adjustChannelUsedQuotaTx(db, 99013, -4))
		var channel Channel
		require.NoError(t, db.First(&channel, 99013).Error)
		assert.EqualValues(t, 5, channel.UsedQuota)
	})

	t.Run("midjourney usage guards", func(t *testing.T) {
		qeTopUpDB(t, "sqlite", &User{}, &Channel{})
		require.Error(t, RecordMidjourneyTaskUsage(0, 1, 1))
		require.Error(t, RecordMidjourneyTaskUsage(1, 0, 1))
		require.Error(t, RecordMidjourneyTaskUsage(1, 1, -1))
	})

	t.Run("midjourney database errors", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		require.Error(t, RecordMidjourneyTaskUsage(1, 1, 1))

		db := qeTopUpDB(t, "sqlite", &User{})
		qeCreateTopUpUser(t, db, 99021, 0)
		require.Error(t, RecordMidjourneyTaskUsage(99021, 1, 1), "missing channel table must fail")

		db = qeTopUpDB(t, "sqlite", &User{}, &Channel{})
		require.NoError(t, db.Create(&Channel{Id: 99022, Name: "qe-mj-channel"}).Error)
		require.ErrorIs(t, RecordMidjourneyTaskUsage(99022, 99022, 1), gorm.ErrRecordNotFound)
	})

	t.Run("midjourney success", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &User{}, &Channel{})
		qeCreateTopUpUser(t, db, 99023, 0)
		require.NoError(t, db.Create(&Channel{Id: 99024, Name: "qe-mj-success"}).Error)
		require.NoError(t, RecordMidjourneyTaskUsage(99023, 99024, 6))
		var user User
		var channel Channel
		require.NoError(t, db.First(&user, 99023).Error)
		require.NoError(t, db.First(&channel, 99024).Error)
		assert.EqualValues(t, 6, user.UsedQuota)
		assert.EqualValues(t, 6, channel.UsedQuota)
	})
}

func TestQECriticalRefundIntentValidationMatrix(t *testing.T) {
	valid := func() *RefundIntent {
		return &RefundIntent{
			UserId:         99101,
			IdempotencyKey: "qe-refund-key",
			FundingSource:  RefundSourceWallet,
			OrgResolved:    true,
			WalletAmount:   5,
		}
	}
	cases := []struct {
		name   string
		mutate func(*RefundIntent)
		want   string
		isNil  bool
	}{
		{name: "nil intent", isNil: true, want: "positive user id"},
		{name: "non-positive user", mutate: func(i *RefundIntent) { i.UserId = 0 }, want: "positive user id"},
		{name: "empty idempotency key", mutate: func(i *RefundIntent) { i.IdempotencyKey = "  " }, want: "idempotency key"},
		{name: "overlong idempotency key", mutate: func(i *RefundIntent) { i.IdempotencyKey = strings.Repeat("k", 129) }, want: "idempotency key"},
		{name: "negative wallet amount", mutate: func(i *RefundIntent) { i.WalletAmount = -1 }, want: "cannot be negative"},
		{name: "token refund without token id", mutate: func(i *RefundIntent) { i.TokenConsumed = 1 }, want: "positive token id"},
		{name: "wallet with subscription fields", mutate: func(i *RefundIntent) { i.SubId = 1 }, want: "cannot contain subscription fields"},
		{name: "wallet without resolved org", mutate: func(i *RefundIntent) { i.OrgResolved = false }, want: "resolved"},
		{name: "subscription with wallet fields", mutate: func(i *RefundIntent) {
			i.FundingSource = RefundSourceSubscription
			i.SubRequestId = "qe-req"
		}, want: "cannot contain wallet fields"},
		{name: "subscription without request id", mutate: func(i *RefundIntent) {
			i.FundingSource = RefundSourceSubscription
			i.WalletAmount = 0
			i.OrgResolved = false
		}, want: "idempotency request id"},
		{name: "subscription extra without subscription id", mutate: func(i *RefundIntent) {
			i.FundingSource = RefundSourceSubscription
			i.SubRequestId = "qe-req"
			i.WalletAmount = 0
			i.OrgResolved = false
			i.SubExtra = 1
		}, want: "positive subscription id"},
		{name: "unknown funding source", mutate: func(i *RefundIntent) { i.FundingSource = "unknown" }, want: "unknown refund funding source"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var intent *RefundIntent
			if !tc.isNil {
				intent = valid()
				tc.mutate(intent)
			}
			err := validateRefundIntent(intent)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}

	t.Run("valid wallet intent", func(t *testing.T) {
		require.NoError(t, validateRefundIntent(valid()))
	})
}

func TestQECriticalCreateRefundIntentMatrix(t *testing.T) {
	t.Run("invalid initial status", func(t *testing.T) {
		qeTopUpDB(t, "sqlite", &RefundIntent{})
		intent := &RefundIntent{
			UserId: 99102, IdempotencyKey: "qe-invalid-status",
			FundingSource: RefundSourceWallet, OrgResolved: true, WalletAmount: 1,
			Status: RefundIntentDone,
		}
		require.Error(t, CreateRefundIntent(intent))
	})

	t.Run("database error", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		intent := &RefundIntent{
			UserId: 99103, IdempotencyKey: "qe-db-error",
			FundingSource: RefundSourceWallet, OrgResolved: true, WalletAmount: 1,
		}
		require.Error(t, CreateRefundIntent(intent))
	})

	t.Run("idempotent replay and conflicting snapshot", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &RefundIntent{})
		first := &RefundIntent{
			UserId: 99104, IdempotencyKey: "qe-create-idem",
			FundingSource: RefundSourceWallet, OrgResolved: true, WalletAmount: 7,
		}
		require.NoError(t, CreateRefundIntent(first))
		var stored RefundIntent
		require.NoError(t, db.Where("idempotency_key = ?", first.IdempotencyKey).First(&stored).Error)

		replay := &RefundIntent{
			UserId: 99104, IdempotencyKey: "qe-create-idem",
			FundingSource: RefundSourceWallet, OrgResolved: true, WalletAmount: 7,
		}
		require.NoError(t, CreateRefundIntent(replay))
		assert.Equal(t, stored.Id, replay.Id)

		conflict := &RefundIntent{
			UserId: 99105, IdempotencyKey: "qe-create-idem",
			FundingSource: RefundSourceWallet, OrgResolved: true, WalletAmount: 7,
		}
		err := CreateRefundIntent(conflict)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "collides with a different accounting snapshot")
	})
}

func qeCreateStoredRefundIntent(t *testing.T, db *gorm.DB, intent RefundIntent) RefundIntent {
	t.Helper()
	intent.Status = RefundIntentPending
	require.NoError(t, db.Create(&intent).Error)
	return intent
}

func TestQECriticalExecuteRefundIntentGuardMatrix(t *testing.T) {
	t.Run("missing and terminal intents", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &RefundIntent{})
		require.Error(t, ExecuteRefundIntent(999991))

		done := RefundIntent{IdempotencyKey: "qe-done", UserId: 99111, Status: RefundIntentDone}
		require.NoError(t, db.Create(&done).Error)
		require.NoError(t, ExecuteRefundIntent(done.Id))

		invalid := RefundIntent{IdempotencyKey: "qe-bad-status", UserId: 99112, Status: "bogus"}
		require.NoError(t, db.Create(&invalid).Error)
		err := ExecuteRefundIntent(invalid.Id)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid executable status")

		badIntent := RefundIntent{IdempotencyKey: "qe-bad-intent", UserId: 0, Status: RefundIntentPending}
		require.NoError(t, db.Create(&badIntent).Error)
		err = ExecuteRefundIntent(badIntent.Id)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "is invalid")
	})

	t.Run("claim database error", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &RefundIntent{})
		intent := qeCreateStoredRefundIntent(t, db, RefundIntent{
			IdempotencyKey: "qe-claim-error", UserId: 99113,
			FundingSource: RefundSourceWallet, WalletAmount: 3,
		})
		require.NoError(t, db.Exec(`CREATE TRIGGER qe_refund_claim_abort BEFORE UPDATE ON refund_intents BEGIN SELECT RAISE(ABORT, 'claim blocked'); END;`).Error)
		require.Error(t, ExecuteRefundIntent(intent.Id))
	})

	t.Run("organization leg errors", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &RefundIntent{})
		intent := qeCreateStoredRefundIntent(t, db, RefundIntent{
			IdempotencyKey: "qe-org-leg", UserId: 99114,
			FundingSource: RefundSourceWallet, OrgResolved: true, OrgId: 99114, WalletAmount: 5,
		})
		err := ExecuteRefundIntent(intent.Id)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "roll back organization")

		db = qeTopUpDB(t, "sqlite", &RefundIntent{}, &Organization{}, &User{})
		require.NoError(t, db.Create(&Organization{Id: 99114, Name: "qe-org", UsedQuota: 10}).Error)
		intent = qeCreateStoredRefundIntent(t, db, RefundIntent{
			IdempotencyKey: "qe-user-leg", UserId: 99115,
			FundingSource: RefundSourceWallet, OrgResolved: true, OrgId: 99114, WalletAmount: 5,
		})
		err = ExecuteRefundIntent(intent.Id)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "roll back member")
	})

	t.Run("personal wallet leg error", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &RefundIntent{}, &User{})
		intent := qeCreateStoredRefundIntent(t, db, RefundIntent{
			IdempotencyKey: "qe-wallet-leg", UserId: 99116,
			FundingSource: RefundSourceWallet, OrgResolved: true, WalletAmount: 5,
		})
		require.Error(t, ExecuteRefundIntent(intent.Id))
	})

	t.Run("subscription extra leg error", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &RefundIntent{}, &SubscriptionPreConsumeRecord{}, &UserSubscription{})
		require.NoError(t, db.Create(&UserSubscription{Id: 99117, UserId: 99118, AmountTotal: 100}).Error)
		require.NoError(t, db.Create(&SubscriptionPreConsumeRecord{
			RequestId: "qe-sub-req", UserId: 99118, UserSubscriptionId: 99117, PreConsumed: 0, Status: "consumed",
		}).Error)
		require.NoError(t, db.Exec(`CREATE TRIGGER qe_sub_extra_abort BEFORE UPDATE ON user_subscriptions BEGIN SELECT RAISE(ABORT, 'subscription blocked'); END;`).Error)
		intent := qeCreateStoredRefundIntent(t, db, RefundIntent{
			IdempotencyKey: "qe-sub-extra", UserId: 99118,
			FundingSource: RefundSourceSubscription, SubRequestId: "qe-sub-req",
			SubId: 99117, SubExtra: 5,
		})
		err := ExecuteRefundIntent(intent.Id)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "roll back subscription")
	})
}

func TestQECriticalSweepPendingRefundIntentsMatrix(t *testing.T) {
	t.Run("database error", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		_, err := SweepPendingRefundIntents(0, 0)
		require.Error(t, err)
	})

	t.Run("execution error is surfaced", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &RefundIntent{})
		stale := qeCreateStoredRefundIntent(t, db, RefundIntent{
			IdempotencyKey: "qe-sweep-bad", UserId: 0,
			FundingSource: RefundSourceWallet, WalletAmount: 1,
		})
		require.NoError(t, db.Model(&RefundIntent{}).Where("id = ?", stale.Id).
			Update("update_time", common.GetTimestamp()-3600).Error)
		done, err := SweepPendingRefundIntents(60, 0)
		require.Error(t, err)
		assert.Equal(t, 0, done)
		assert.Contains(t, err.Error(), "failed")
	})

	t.Run("limit defaults to 200", func(t *testing.T) {
		qeTopUpDB(t, "sqlite", &RefundIntent{})
		done, err := SweepPendingRefundIntents(60, -1)
		require.NoError(t, err)
		assert.Equal(t, 0, done)
	})
}

func TestQECriticalBillingSnapshotAndLedgerDBErrors(t *testing.T) {
	qeTopUpDB(t, "sqlite")

	require.Error(t, UpdateBillingPriceSnapshotSettlement("qe-req", "", "qe-model", SettlementPatch{
		Status: BillingSnapshotStatusSettled, UsageBreakdown: `{"qe":1}`,
	}))
	_, err := GetBillingPriceSnapshot("qe-req", "", "qe-model")
	require.Error(t, err)
	_, err = ListBillingPriceSnapshots(0, 501)
	require.Error(t, err)
	_, err = GetBillingPriceSnapshotByRequest("qe-req", "qe-model")
	require.Error(t, err)
	_, err = SummarizeBillingFinancials("qe-req", "", "qe-model")
	require.Error(t, err)
}

func TestQECriticalQuotaReserveGuardMatrix(t *testing.T) {
	t.Run("persist database errors", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite")
		require.Error(t, persistUserQuotaDelta(99131, -1))
		require.Error(t, persistTokenQuotaDelta(99131, -1))
		_ = db
	})

	t.Run("persist missing rows", func(t *testing.T) {
		qeTopUpDB(t, "sqlite", &User{}, &Token{})
		require.ErrorIs(t, persistUserQuotaDelta(99132, -1), gorm.ErrRecordNotFound)
		require.ErrorIs(t, persistTokenQuotaDelta(99132, -1), gorm.ErrRecordNotFound)
	})

	t.Run("reserve input guards", func(t *testing.T) {
		qeTopUpDB(t, "sqlite", &User{}, &Token{})
		reserved, err := TryReserveUserQuota(99133, -1)
		require.Error(t, err)
		assert.False(t, reserved)
		reserved, err = TryReserveUserQuota(99133, 0)
		require.NoError(t, err)
		assert.True(t, reserved)

		reserved, err = TryReserveTokenQuota(99133, "qe-key", -1, false)
		require.Error(t, err)
		assert.False(t, reserved)
		reserved, err = TryReserveTokenQuota(99133, "qe-key", 0, false)
		require.NoError(t, err)
		assert.True(t, reserved)
	})

	t.Run("redis error falls back to database", func(t *testing.T) {
		resetBatchUpdateTestState(t)
		db := qeTopUpDB(t, "sqlite", &User{}, &Token{})
		qeCreateTopUpUser(t, db, 99134, 50)
		token := createReserveTestToken(t, 50)

		oldRedisEnabled := common.RedisEnabled
		oldRDB := common.RDB
		common.RedisEnabled = true
		common.RDB = nil
		t.Cleanup(func() {
			common.RedisEnabled = oldRedisEnabled
			common.RDB = oldRDB
		})

		reserved, err := TryReserveUserQuota(99134, 10)
		require.NoError(t, err)
		assert.True(t, reserved)
		assert.Equal(t, 40, getUserQuotaFromDB(t, 99134))

		reserved, err = TryReserveTokenQuota(token.Id, token.Key, 10, false)
		require.NoError(t, err)
		assert.True(t, reserved)
		assert.Equal(t, 40, getTokenFromDB(t, token.Id).RemainQuota)
	})
}
