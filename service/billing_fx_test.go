package service

import (
	"math"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/model"
)

func newFXTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.BillingExchangeRate{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
}

func TestResolveExchangeRateToUSDDecimalIdentityAndExplicit(t *testing.T) {
	// 空币种被拒绝；USD 为身份汇率。
	_, err := ResolveExchangeRateToUSDDecimal("  ", "", "", 0)
	require.Error(t, err)

	identity, err := ResolveExchangeRateToUSDDecimal("usd", "", "", 1700000000)
	require.NoError(t, err)
	require.True(t, identity.Rate.Equal(decimal.NewFromInt(1)))
	require.Equal(t, "identity", identity.Source)

	// 显式汇率必须带来源。
	_, err = ResolveExchangeRateToUSDDecimal("CNY", "7.2", "", 0)
	require.Error(t, err, "explicit rate without source must fail closed")
	_, err = ResolveExchangeRateToUSDDecimal("CNY", "0", "op", 0)
	require.Error(t, err)
	_, err = ResolveExchangeRateToUSDDecimal("CNY", "-1", "op", 0)
	require.Error(t, err)
	_, err = ResolveExchangeRateToUSDDecimal("CNY", "not-a-number", "op", 0)
	require.Error(t, err)

	explicit, err := ResolveExchangeRateToUSDDecimal("cny", " 0.138888888888 ", "operator-entered", 0)
	require.NoError(t, err)
	require.Equal(t, "0.138888888888", explicit.Rate.String())
	require.Equal(t, "operator-entered", explicit.Source)
	require.Equal(t, model.BillingExchangeRateVersionDecimal("CNY", "USD", explicit.Rate), explicit.Version)
}

func TestResolveExchangeRateAtHistorical(t *testing.T) {
	newFXTestDB(t)
	now := time.Now().Unix()
	oldAt, newAt := now-100000, now-1000

	require.NoError(t, model.SaveBillingExchangeRateDecimal("CNY", "USD", oldAt, decimal.RequireFromString("7.1"), model.FXSourceOfficial))
	require.NoError(t, model.SaveBillingExchangeRateDecimal("CNY", "USD", newAt, decimal.RequireFromString("7.2"), model.FXSourceOfficial))

	// 历史账单按账单时间取当时汇率；未来汇率不能用于过去账单。
	old, err := ResolveExchangeRateAt("CNY", oldAt+1)
	require.NoError(t, err)
	require.Equal(t, "7.1", old.Rate.String())
	require.Equal(t, oldAt, old.EffectiveAt)

	current, err := ResolveExchangeRateAt("CNY", newAt+1)
	require.NoError(t, err)
	require.Equal(t, "7.2", current.Rate.String())

	// 有效时间之后的汇率不能倒灌到之前。
	future, err := ResolveExchangeRateAt("CNY", oldAt-1)
	require.Error(t, err, "rate effective later must not apply to an earlier bill")
	_ = future

	// 无汇率的币种 fail-closed。
	_, err = ResolveExchangeRateAt("JPY", now)
	require.Error(t, err)
}

func TestResolveExchangeRateLegacyFacadeDelegates(t *testing.T) {
	newFXTestDB(t)
	// 旧接口对 NaN/Inf/负数仍拒绝；空币种与 USD 为身份；缺失汇率仍报错。
	_, _, _, err := ResolveExchangeRateToUSD("CNY", math.NaN(), "")
	require.Error(t, err)
	_, _, _, err = ResolveExchangeRateToUSD("CNY", math.Inf(1), "")
	require.Error(t, err)
	_, _, _, err = ResolveExchangeRateToUSD("CNY", -1, "")
	require.Error(t, err)
	_, _, _, err = ResolveExchangeRateToUSD("JPY", 0, "")
	require.Error(t, err)

	rate, source, version, err := ResolveExchangeRateToUSD("EUR", 1.1, "ecb-daily")
	require.NoError(t, err)
	require.InDelta(t, 1.1, rate, 1e-9)
	require.Equal(t, "ecb-daily", source)
	require.NotEmpty(t, version)
	// 版本必须与 Decimal 入口一致（单一真源）。
	require.Equal(t,
		model.BillingExchangeRateVersionDecimal("EUR", "USD", decimal.RequireFromString("1.1")),
		version,
	)
}
