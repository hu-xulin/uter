package service

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
)

func TestConvertMoneyToUSDDecimal(t *testing.T) {
	original := model.MustMoney("100.12345678")
	fx := ResolvedExchangeRate{
		BaseCurrency: "CNY", QuoteCurrency: "USD",
		Rate:   decimal.RequireFromString("0.138888888888"),
		Source: "test-official", Version: "test-version",
		EffectiveAt: 1700000000, ResolvedAt: 1700000001,
	}

	result, err := ConvertMoneyToUSD(original, "CNY", fx)
	require.NoError(t, err)
	expected := original.Decimal().Mul(fx.Rate)
	require.True(t, result.ConvertedAmount.Decimal().Equal(expected))
	require.Equal(t, "CNY", result.OriginalCurrency)
	require.Equal(t, "USD", result.ConvertedCurrency)
	require.Equal(t, fx.Version, result.FXVersion)
	require.Equal(t, fx.Source, result.FXSource)
	require.Equal(t, int64(1700000000), result.FXEffectiveAt)
	require.Equal(t, int64(1700000001), result.ConvertedAt)
}

// 方向、来源、版本、有效时间、金额符号任一项缺失或错误都必须失败，
// 不能产生一个数值看似合理的结果。
func TestConvertMoneyToUSDFailClosed(t *testing.T) {
	base := ResolvedExchangeRate{
		BaseCurrency: "CNY", QuoteCurrency: "USD",
		Rate:   decimal.RequireFromString("0.138888888888"),
		Source: "test-official", Version: "test-version",
		EffectiveAt: 1700000000, ResolvedAt: 1700000001,
	}
	amount := model.MustMoney("100")

	// 币种不一致 / 反向汇率误传。
	reversed := base
	reversed.BaseCurrency, reversed.QuoteCurrency = "USD", "CNY"
	_, err := ConvertMoneyToUSD(amount, "CNY", reversed)
	require.Error(t, err)

	_, err = ConvertMoneyToUSD(amount, "EUR", base)
	require.Error(t, err)

	// 非法汇率。
	zero := base
	zero.Rate = decimal.Zero
	_, err = ConvertMoneyToUSD(amount, "CNY", zero)
	require.Error(t, err)
	negative := base
	negative.Rate = decimal.RequireFromString("-1")
	_, err = ConvertMoneyToUSD(amount, "CNY", negative)
	require.Error(t, err)

	// 来源/版本/有效时间缺失。
	noSource := base
	noSource.Source = ""
	_, err = ConvertMoneyToUSD(amount, "CNY", noSource)
	require.Error(t, err)
	noVersion := base
	noVersion.Version = ""
	_, err = ConvertMoneyToUSD(amount, "CNY", noVersion)
	require.Error(t, err)
	noTime := base
	noTime.EffectiveAt = 0
	_, err = ConvertMoneyToUSD(amount, "CNY", noTime)
	require.Error(t, err)

	// 负金额不可换算。
	_, err = ConvertMoneyToUSD(model.MustMoney("0").Sub(model.MustMoney("1")), "CNY", base)
	require.Error(t, err)
}

func TestConvertUSDToCurrencyDirection(t *testing.T) {
	amount := model.MustMoney("10")
	cny, err := ConvertUSDToCurrency(amount, "CNY", decimal.RequireFromString("7.2"))
	require.NoError(t, err)
	require.Equal(t, "72", cny.String())

	// USD→USD 身份换算只能由明确的 1 倍率表达。
	identity, err := ConvertUSDToCurrency(amount, " usd ", decimal.NewFromInt(1))
	require.NoError(t, err)
	require.Equal(t, "10", identity.String())

	_, err = ConvertUSDToCurrency(amount, "", decimal.NewFromInt(1))
	require.Error(t, err)
	_, err = ConvertUSDToCurrency(amount, "CNY", decimal.Zero)
	require.Error(t, err)
	_, err = ConvertUSDToCurrency(amount, "CNY", decimal.RequireFromString("-7.2"))
	require.Error(t, err)
}
