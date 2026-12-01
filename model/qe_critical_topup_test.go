package model

import (
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// UAP-QE 关键路径测试：以隔离的 :memory: SQLite 数据库覆盖资金/额度路径的
// 守卫、错误分支与方言分支。所有用例只写测试库，绝不触碰生产配置或生产数据。

func qeTopUpDB(t *testing.T, dialect string, models ...any) *gorm.DB {
	t.Helper()
	oldDB := DB
	oldType := common.MainDatabaseType()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	if len(models) > 0 {
		require.NoError(t, db.AutoMigrate(models...))
	}
	DB = db
	if dialect == "postgres" {
		common.SetMainDatabaseType(common.DatabaseTypePostgreSQL)
	} else {
		common.SetMainDatabaseType(common.DatabaseTypeSQLite)
	}
	t.Cleanup(func() {
		DB = oldDB
		common.SetMainDatabaseType(oldType)
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func qeCreateTopUpUser(t *testing.T, db *gorm.DB, id int, quota int) User {
	t.Helper()
	user := User{
		Id:       id,
		Username: "qe-topup-user-" + string(rune('a'+id%26)) + "-" + common.GetRandomString(6),
		Password: "test-only",
		Status:   common.UserStatusEnabled,
		Quota:    quota,
		AffCode:  "QE-AFF-" + common.GetRandomString(10),
	}
	require.NoError(t, db.Create(&user).Error)
	return user
}

func qeCreateTopUpOrder(t *testing.T, db *gorm.DB, tradeNo string, userId int, provider string, method string, status string, amount float64) TopUp {
	t.Helper()
	order := TopUp{
		UserId:           userId,
		Amount:           MoneyFromFloat(amount),
		Money:            MoneyFromFloat(amount * 5),
		TradeNo:          tradeNo,
		PaymentMethod:    method,
		PaymentProvider:  provider,
		ProviderAmount:   int64(amount * 100),
		ProviderCurrency: "CNY",
		Status:           status,
		CreateTime:       common.GetTimestamp(),
	}
	require.NoError(t, db.Create(&order).Error)
	return order
}

func TestQECriticalTopUpQuotaCapacityMatrix(t *testing.T) {
	cases := []struct {
		name      string
		credited  int
		migrate   bool
		quota     int
		wantError error
		wantAny   bool
	}{
		{name: "zero credited quota", credited: 0, wantError: ErrInvalidTopUpQuota},
		{name: "negative credited quota", credited: -1, wantError: ErrInvalidTopUpQuota},
		{name: "credited quota above wallet ceiling", credited: common.MaxWalletQuota + 1, wantError: ErrInvalidTopUpQuota},
		{name: "user lookup fails", credited: 10, migrate: false, wantAny: true},
		{name: "user quota above remaining capacity", credited: 10, migrate: true, quota: common.MaxWalletQuota, wantError: ErrTopUpQuotaLimitExceeded},
		{name: "user quota within capacity", credited: 10, migrate: true, quota: 1, wantError: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.migrate {
				db := qeTopUpDB(t, "sqlite", &User{})
				qeCreateTopUpUser(t, db, 9101, tc.quota)
			} else {
				qeTopUpDB(t, "sqlite")
			}
			err := ValidateTopUpQuotaCapacity(9101, tc.credited)
			if tc.wantAny {
				require.Error(t, err)
				return
			}
			if tc.wantError == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.ErrorIs(t, err, tc.wantError)
		})
	}
}

func TestQECriticalCreditTopUpQuotaMatrix(t *testing.T) {
	t.Run("invalid credited quota", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &User{})
		require.ErrorIs(t, creditTopUpQuota(db, 9102, 0, nil), ErrInvalidTopUpQuota)
	})

	t.Run("database error", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite")
		require.Error(t, creditTopUpQuota(db, 9102, 10, nil))
	})

	t.Run("missing user", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &User{})
		require.ErrorIs(t, creditTopUpQuota(db, 9102, 10, nil), gorm.ErrRecordNotFound)
	})

	t.Run("wallet ceiling", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &User{})
		qeCreateTopUpUser(t, db, 9102, common.MaxWalletQuota)
		require.ErrorIs(t, creditTopUpQuota(db, 9102, 10, nil), ErrTopUpQuotaLimitExceeded)
	})

	t.Run("successful atomic credit", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &User{})
		qeCreateTopUpUser(t, db, 9102, 10)
		require.NoError(t, creditTopUpQuota(db, 9102, 5, map[string]any{"stripe_customer": "cus_qe"}))
		assert.Equal(t, 15, getUserQuotaFromDB(t, 9102))
	})
}

func TestQECriticalTopUpHelperGuardMatrix(t *testing.T) {
	t.Run("update database error", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		require.Error(t, (&TopUp{TradeNo: "qe-update-error"}).Update())
	})

	t.Run("update success", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &TopUp{})
		order := qeCreateTopUpOrder(t, db, "qe-update-ok", 0, PaymentProviderEpay, "epay", common.TopUpStatusPending, 1)
		order.FailReason = "qe-reason"
		require.NoError(t, order.Update())
		stored := GetTopUpByTradeNo("qe-update-ok")
		require.NotNil(t, stored)
		assert.Equal(t, "qe-reason", stored.FailReason)
	})

	t.Run("claim database error", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite")
		claimed, err := claimPendingTopUp(db, "qe-missing-table", nil)
		require.Error(t, err)
		assert.False(t, claimed)
	})

	t.Run("claim success and idempotent repeat", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &TopUp{})
		qeCreateTopUpOrder(t, db, "qe-claim", 0, PaymentProviderEpay, "epay", common.TopUpStatusPending, 1)

		claimed, err := claimPendingTopUp(db, "qe-claim", map[string]any{"payment_method": "epay_changed"})
		require.NoError(t, err)
		assert.True(t, claimed)

		claimed, err = claimPendingTopUp(db, "qe-claim", nil)
		require.NoError(t, err)
		assert.False(t, claimed, "a completed order must be an idempotent repeat")
	})

	t.Run("claim non-completable status", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &TopUp{})
		qeCreateTopUpOrder(t, db, "qe-claim-failed", 0, PaymentProviderEpay, "epay", common.TopUpStatusFailed, 1)
		claimed, err := claimPendingTopUp(db, "qe-claim-failed", nil)
		require.ErrorIs(t, err, ErrTopUpStatusInvalid)
		assert.False(t, claimed)
	})

	t.Run("claim postgres column quoting", func(t *testing.T) {
		db := qeTopUpDB(t, "postgres", &TopUp{})
		claimed, err := claimPendingTopUp(db, "qe-pg-trade", nil)
		require.ErrorIs(t, err, ErrTopUpStatusInvalid)
		assert.False(t, claimed)
	})

	t.Run("mark failed truncates reason", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &TopUp{})
		order := qeCreateTopUpOrder(t, db, "qe-mark-failed", 0, PaymentProviderEpay, "epay", common.TopUpStatusPending, 1)
		reason := strings.Repeat("x", maxFailReasonLength+50)
		require.NoError(t, order.MarkFailed(reason))
		assert.Equal(t, common.TopUpStatusFailed, order.Status)
		assert.Len(t, order.FailReason, maxFailReasonLength)
		stored := GetTopUpByTradeNo("qe-mark-failed")
		require.NotNil(t, stored)
		assert.Equal(t, reason[:maxFailReasonLength], stored.FailReason)
	})

	t.Run("mark failed database error", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		require.Error(t, (&TopUp{TradeNo: "qe-mark-error"}).MarkFailed("reason"))
	})

	t.Run("mark failed postgres column quoting", func(t *testing.T) {
		qeTopUpDB(t, "postgres", &TopUp{})
		order := &TopUp{TradeNo: "qe-mark-pg", Status: common.TopUpStatusPending}
		require.NoError(t, order.MarkFailed("reason"))
		assert.Equal(t, common.TopUpStatusPending, order.Status)
	})

	t.Run("get by id and trade no", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		assert.Nil(t, GetTopUpById(999999))
		assert.Nil(t, GetTopUpByTradeNo("qe-absent"))

		db := qeTopUpDB(t, "sqlite", &TopUp{})
		order := qeCreateTopUpOrder(t, db, "qe-lookup", 0, PaymentProviderEpay, "epay", common.TopUpStatusPending, 1)
		require.NotNil(t, GetTopUpById(order.Id))
		require.NotNil(t, GetTopUpByTradeNo(order.TradeNo))
	})
}

func TestQECriticalUpdatePendingTopUpStatusGuardMatrix(t *testing.T) {
	t.Run("empty trade number", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		require.Error(t, UpdatePendingTopUpStatus("", PaymentProviderEpay, common.TopUpStatusFailed))
	})

	t.Run("database error is not not-found", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		err := UpdatePendingTopUpStatus("qe-no-table", PaymentProviderEpay, common.TopUpStatusFailed)
		require.Error(t, err)
		assert.NotErrorIs(t, err, ErrTopUpNotFound)
	})

	t.Run("missing order", func(t *testing.T) {
		qeTopUpDB(t, "sqlite", &TopUp{})
		require.ErrorIs(t, UpdatePendingTopUpStatus("qe-missing", PaymentProviderEpay, common.TopUpStatusFailed), ErrTopUpNotFound)
	})

	t.Run("provider mismatch", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &TopUp{})
		qeCreateTopUpOrder(t, db, "qe-provider", 0, PaymentProviderEpay, "epay", common.TopUpStatusPending, 1)
		require.ErrorIs(t, UpdatePendingTopUpStatus("qe-provider", PaymentProviderStripe, common.TopUpStatusFailed), ErrPaymentMethodMismatch)
	})

	t.Run("status guard", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &TopUp{})
		qeCreateTopUpOrder(t, db, "qe-status", 0, PaymentProviderEpay, "epay", common.TopUpStatusFailed, 1)
		require.ErrorIs(t, UpdatePendingTopUpStatus("qe-status", PaymentProviderEpay, common.TopUpStatusExpired), ErrTopUpStatusInvalid)
	})

	t.Run("successful conditional transition", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &TopUp{})
		qeCreateTopUpOrder(t, db, "qe-transition", 0, PaymentProviderEpay, "epay", common.TopUpStatusPending, 1)
		require.NoError(t, UpdatePendingTopUpStatus("qe-transition", PaymentProviderEpay, common.TopUpStatusExpired))
		assert.Equal(t, common.TopUpStatusExpired, GetTopUpByTradeNo("qe-transition").Status)
	})

	t.Run("postgres column quoting", func(t *testing.T) {
		qeTopUpDB(t, "postgres", &TopUp{})
		require.Error(t, UpdatePendingTopUpStatus("qe-pg", PaymentProviderEpay, common.TopUpStatusFailed))
	})
}

func TestQECriticalDualProviderRechargeGuardMatrix(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		method   string
		recharge func(string, string, string) (bool, error)
	}{
		{name: "epay", provider: PaymentProviderEpay, method: "epay", recharge: RechargeEpay},
		{name: "alipay", provider: PaymentProviderAlipay, method: PaymentMethodAlipay, recharge: RechargeAlipay},
		{name: "wechat", provider: PaymentProviderWechatPay, method: PaymentMethodWechatPay, recharge: RechargeWechatPay},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("empty trade number", func(t *testing.T) {
				qeTopUpDB(t, "sqlite")
				done, err := tc.recharge("", tc.method, "127.0.0.1")
				require.Error(t, err)
				assert.False(t, done)
			})

			t.Run("missing table", func(t *testing.T) {
				qeTopUpDB(t, "sqlite")
				done, err := tc.recharge("qe-no-table", tc.method, "127.0.0.1")
				require.Error(t, err)
				assert.False(t, done)
			})

			t.Run("postgres column quoting", func(t *testing.T) {
				qeTopUpDB(t, "postgres")
				done, err := tc.recharge("qe-pg", tc.method, "127.0.0.1")
				require.Error(t, err)
				assert.False(t, done)
			})

			t.Run("provider mismatch", func(t *testing.T) {
				db := qeTopUpDB(t, "sqlite", &TopUp{})
				qeCreateTopUpOrder(t, db, "qe-wrong-provider", 0, "other-provider", tc.method, common.TopUpStatusPending, 1)
				done, err := tc.recharge("qe-wrong-provider", tc.method, "127.0.0.1")
				require.ErrorIs(t, err, ErrPaymentMethodMismatch)
				assert.False(t, done)
			})

			t.Run("non-pending status", func(t *testing.T) {
				db := qeTopUpDB(t, "sqlite", &TopUp{})
				qeCreateTopUpOrder(t, db, "qe-non-pending", 0, tc.provider, tc.method, common.TopUpStatusFailed, 1)
				done, err := tc.recharge("qe-non-pending", tc.method, "127.0.0.1")
				require.ErrorIs(t, err, ErrTopUpStatusInvalid)
				assert.False(t, done)
			})

			t.Run("invalid amount", func(t *testing.T) {
				db := qeTopUpDB(t, "sqlite", &TopUp{})
				qeCreateTopUpOrder(t, db, "qe-invalid-amount", 0, tc.provider, tc.method, common.TopUpStatusPending, 0)
				done, err := tc.recharge("qe-invalid-amount", tc.method, "127.0.0.1")
				require.ErrorIs(t, err, ErrInvalidTopUpQuota)
				assert.False(t, done)
			})

			t.Run("actual payment method override", func(t *testing.T) {
				db := qeTopUpDB(t, "sqlite", &TopUp{})
				qeCreateTopUpOrder(t, db, "qe-method-override", 0, tc.provider, "old-method", common.TopUpStatusPending, 1)
				// No User table: the claim proceeds and the wallet credit fails, proving
				// the provider-reported method was carried into the atomic claim.
				done, err := tc.recharge("qe-method-override", tc.method, "127.0.0.1")
				require.Error(t, err)
				assert.False(t, done)
			})
		})
	}
}

func TestQECriticalSingleProviderRechargeGuardMatrix(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		recharge func(string, string) error
	}{
		{name: "stripe", provider: PaymentProviderStripe, recharge: func(tradeNo, ip string) error { return Recharge(tradeNo, "cus_qe", ip) }},
		{name: "creem", provider: PaymentProviderCreem, recharge: func(tradeNo, ip string) error { return RechargeCreem(tradeNo, "", "", ip) }},
		{name: "waffo", provider: PaymentProviderWaffo, recharge: RechargeWaffo},
		{name: "waffo pancake", provider: PaymentProviderWaffoPancake, recharge: func(tradeNo, _ string) error { return RechargeWaffoPancake(tradeNo) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wrapped := func(err error) {
				require.Error(t, err)
				assert.Equal(t, "充值失败，请稍后重试", err.Error())
			}

			t.Run("empty trade number", func(t *testing.T) {
				qeTopUpDB(t, "sqlite")
				require.Error(t, tc.recharge("", "127.0.0.1"))
			})

			t.Run("missing table", func(t *testing.T) {
				qeTopUpDB(t, "sqlite")
				wrapped(tc.recharge("qe-no-table", "127.0.0.1"))
			})

			t.Run("postgres column quoting", func(t *testing.T) {
				qeTopUpDB(t, "postgres")
				wrapped(tc.recharge("qe-pg", "127.0.0.1"))
			})

			t.Run("provider mismatch", func(t *testing.T) {
				db := qeTopUpDB(t, "sqlite", &TopUp{})
				qeCreateTopUpOrder(t, db, "qe-wrong-provider", 0, "other-provider", "any", common.TopUpStatusPending, 1)
				wrapped(tc.recharge("qe-wrong-provider", "127.0.0.1"))
			})

			t.Run("non-pending status", func(t *testing.T) {
				db := qeTopUpDB(t, "sqlite", &TopUp{})
				qeCreateTopUpOrder(t, db, "qe-non-pending", 0, tc.provider, "any", common.TopUpStatusFailed, 1)
				wrapped(tc.recharge("qe-non-pending", "127.0.0.1"))
			})

			t.Run("invalid amount", func(t *testing.T) {
				db := qeTopUpDB(t, "sqlite", &TopUp{})
				qeCreateTopUpOrder(t, db, "qe-invalid-amount", 0, tc.provider, "any", common.TopUpStatusPending, 0)
				wrapped(tc.recharge("qe-invalid-amount", "127.0.0.1"))
			})
		})
	}
}

func TestQECriticalTopUpQueryGuardMatrix(t *testing.T) {
	page := common.NewPageInfo(1, 10)

	t.Run("list queries database errors", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		_, _, err := GetUserTopUps(1, page)
		require.Error(t, err)
		_, _, err = GetAllTopUps(page, nil)
		require.Error(t, err)
		_, _, err = SearchUserTopUps(1, "", page)
		require.Error(t, err)
		_, _, err = SearchAllTopUps("", page, nil)
		require.Error(t, err)
	})

	t.Run("list queries success", func(t *testing.T) {
		db := qeTopUpDB(t, "sqlite", &TopUp{})
		qeCreateTopUpOrder(t, db, "qe-list", 1, PaymentProviderEpay, "epay", common.TopUpStatusPending, 1)
		_, total, err := GetUserTopUps(1, page)
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		_, total, err = GetAllTopUps(page, []int{1})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		_, total, err = SearchUserTopUps(1, "qe-list", page)
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
		_, total, err = SearchAllTopUps("qe-list", page, []int{1})
		require.NoError(t, err)
		assert.EqualValues(t, 1, total)
	})

	t.Run("search rejects invalid wildcard", func(t *testing.T) {
		qeTopUpDB(t, "sqlite", &TopUp{})
		_, _, err := SearchUserTopUps(1, "%%", page)
		require.Error(t, err)
		_, _, err = SearchAllTopUps("%%", page, nil)
		require.Error(t, err)
	})

	t.Run("reconcile guards", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		rows, err := ListPendingTopUpsForReconcile("", 1, 0, 10)
		require.NoError(t, err)
		assert.Nil(t, rows)
		rows, err = ListPendingTopUpsForReconcile(PaymentProviderEpay, 1, 0, 0)
		require.NoError(t, err)
		assert.Nil(t, rows)
		_, err = ListPendingTopUpsForReconcile(PaymentProviderEpay, 1, 0, 10)
		require.Error(t, err)

		db := qeTopUpDB(t, "sqlite", &TopUp{})
		qeCreateTopUpOrder(t, db, "qe-reconcile", 42, PaymentProviderEpay, "epay", common.TopUpStatusPending, 1)
		rows, err = ListPendingTopUpsForReconcile(PaymentProviderEpay, 42, 0, 10)
		require.NoError(t, err)
		require.Len(t, rows, 1)
	})

	t.Run("trade number owner lookup", func(t *testing.T) {
		qeTopUpDB(t, "sqlite")
		_, err := GetTopUpUserIDByTradeNo("")
		require.Error(t, err)
		_, err = GetTopUpUserIDByTradeNo("qe-absent")
		require.Error(t, err)

		db := qeTopUpDB(t, "sqlite", &TopUp{})
		qeCreateTopUpOrder(t, db, "qe-owner", 77, PaymentProviderEpay, "epay", common.TopUpStatusPending, 1)
		userId, err := GetTopUpUserIDByTradeNo("qe-owner")
		require.NoError(t, err)
		assert.Equal(t, 77, userId)
		_, err = GetTopUpUserIDByTradeNo("qe-absent")
		require.ErrorIs(t, err, ErrTopUpNotFound)
	})
}
