package model

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestMoneyDecimalPrecision(t *testing.T) {
	a := MustMoney("0.00000001")
	b := MustMoney("0.00000002")

	require.Equal(t, "0.00000003", a.Add(b).String())

	multiplied := a.MulDecimal(decimal.RequireFromString("7.2"))
	require.Equal(t, "0.000000072", multiplied.String())

	// 高精度金额不得在进入 Money 前被 float64 截断。
	big := MustMoney("123456789.123456789")
	require.Equal(t, "123456789.123456789", big.String())
	require.Equal(t, "123456789.12345679", big.Add(MustMoney("0.000000001")).String())
}

func TestMoneySubDivNegativeAndEqual(t *testing.T) {
	require.Equal(t, "0.00000001", MustMoney("0.00000003").Sub(MustMoney("0.00000002")).String())
	require.True(t, MustMoney("0").Sub(MustMoney("0.00000001")).IsNegative())
	require.True(t, MustMoney("1.10").Equal(MustMoney("1.1")))
	require.False(t, MustMoney("1.10").IsNegative())

	divided, err := MustMoney("1").DivDecimal(decimal.RequireFromString("3"))
	require.NoError(t, err)
	require.True(t, divided.Decimal().Mul(decimal.RequireFromString("3")).Sub(decimal.NewFromInt(1)).Abs().LessThan(decimal.RequireFromString("0.00000000000001")))

	_, err = MustMoney("1").DivDecimal(decimal.Zero)
	require.Error(t, err)
}

func TestParseMoneyStrict(t *testing.T) {
	value, err := ParseMoneyStrict("0.00000001")
	require.NoError(t, err)
	require.Equal(t, "0.00000001", value.String())

	value, err = ParseMoneyStrict("123456789.123456789")
	require.NoError(t, err)
	require.Equal(t, "123456789.123456789", value.String())

	_, err = ParseMoneyStrict("")
	require.Error(t, err)

	_, err = ParseMoneyStrict("   ")
	require.Error(t, err)

	_, err = ParseMoneyStrict("not-a-number")
	require.Error(t, err)

	_, err = ParseMoneyStrict("-1")
	require.Error(t, err)

	_, err = ParseMoneyStrict(" 1.5 ")
	require.NoError(t, err)
}
