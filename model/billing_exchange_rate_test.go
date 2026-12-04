package model

import (
	"fmt"
	"sync"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestBillingExchangeRateVersionDecimal(t *testing.T) {
	a := decimal.RequireFromString("7.2")
	b := decimal.RequireFromString("7.200000")
	c := decimal.RequireFromString("7.200001")

	versionA := BillingExchangeRateVersionDecimal("CNY", "USD", a)
	versionB := BillingExchangeRateVersionDecimal("cny", "usd", b)
	versionC := BillingExchangeRateVersionDecimal("CNY", "USD", c)

	require.Equal(t, versionA, versionB, "trailing zeros must normalize to the same version")
	require.NotEqual(t, versionA, versionC, "different rates must produce different versions")

	reverse := BillingExchangeRateVersionDecimal("USD", "CNY", a)
	require.NotEqual(t, versionA, reverse, "CNY>USD and USD>CNY must never collide")
}

func TestBillingExchangeRateDecimalRate(t *testing.T) {
	exact := BillingExchangeRate{RateDecimal: "0.138888888888"}
	rate, err := exact.DecimalRate()
	require.NoError(t, err)
	require.Equal(t, "0.138888888888", rate.String())
	require.False(t, exact.IsLegacyFloat())

	legacy := BillingExchangeRate{Rate: 7.2}
	rate, err = legacy.DecimalRate()
	require.NoError(t, err)
	require.Equal(t, "7.2", rate.String())
	require.True(t, legacy.IsLegacyFloat(), "float-derived value must be flagged as legacy approximation")

	_, err = (BillingExchangeRate{RateDecimal: "0"}).DecimalRate()
	require.Error(t, err)
	_, err = (BillingExchangeRate{RateDecimal: "bad"}).DecimalRate()
	require.Error(t, err)
	_, err = (BillingExchangeRate{}).DecimalRate()
	require.Error(t, err)
}

func TestSaveBillingExchangeRateDecimal(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&BillingExchangeRate{}))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })

	rate := decimal.RequireFromString("7.2")
	require.NoError(t, SaveBillingExchangeRateDecimal(" cny ", "usd", 1700000000, rate, FXSourceOfficial))

	stored, err := LatestBillingExchangeRate("CNY", "USD", 1700000000)
	require.NoError(t, err)
	require.NotNil(t, stored)
	require.Equal(t, "7.2", stored.RateDecimal)
	require.Equal(t, BillingExchangeRateVersionDecimal("CNY", "USD", rate), stored.Version)
	require.Equal(t, FXSourceOfficial, stored.Source)
	exact, err := stored.DecimalRate()
	require.NoError(t, err)
	require.True(t, exact.Equal(rate))

	// 校验：方向与来源必须明确，且不允许身份汇率作为市场汇率入库。
	require.Error(t, SaveBillingExchangeRateDecimal("CNY", "CNY", 1700000001, rate, FXSourceOfficial))
	require.Error(t, SaveBillingExchangeRateDecimal("CNY", "USD", 1700000001, rate, "UNTRUSTED"))
	require.Error(t, SaveBillingExchangeRateDecimal("CNY", "USD", 0, rate, FXSourceOfficial))
	require.Error(t, SaveBillingExchangeRateDecimal("CNY", "USD", 1700000001, decimal.Zero, FXSourceOfficial))
}

// 两个同步任务对同一币种、同一有效时间写入不同值时，唯一键必须让先写入者
// 保持权威，不能产生两条记录（否则历史回放会随同步顺序漂移）。
func TestSaveBillingExchangeRateDecimalConcurrentSameKey(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:fxrate_concurrent?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	// SQLite in-memory creates a separate DB per connection; pin to one
	// connection so concurrent goroutines share the migrated schema.
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(&BillingExchangeRate{}))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })

	const goroutines = 8
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rate := decimal.RequireFromString(fmt.Sprintf("7.%d", i))
			errs <- SaveBillingExchangeRateDecimal("CNY", "USD", 1700000000, rate, FXSourceProvider)
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}

	var count int64
	require.NoError(t, db.Model(&BillingExchangeRate{}).Where("base_currency = ? AND quote_currency = ? AND effective_at = ?", "CNY", "USD", 1700000000).Count(&count).Error)
	require.Equal(t, int64(1), count, "concurrent writers must not create two rates for one business moment")

	stored, err := LatestBillingExchangeRate("CNY", "USD", 1700000000)
	require.NoError(t, err)
	require.NotNil(t, stored)
	require.NotEmpty(t, stored.RateDecimal)
}
