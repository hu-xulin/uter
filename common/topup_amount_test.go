package common

import (
	"math"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNormalizeTopUpAmountInputMatrix covers the full input space of the
// recharge amount guard, which is called from controller/topup.go before any
// payment order is created. Each case asserts the exact returned value/error,
// never just "no error".
func TestNormalizeTopUpAmountInputMatrix(t *testing.T) {
	cases := []struct {
		name    string
		input   float64
		want    decimal.Decimal
		wantErr bool
	}{
		{"zero", 0, decimal.Zero, false},
		{"whole number", 10, decimal.NewFromInt(10), false},
		{"one decimal", 10.5, decimal.RequireFromString("10.5"), false},
		{"two decimals", 10.25, decimal.RequireFromString("10.25"), false},
		{"three decimals rejected", 10.125, decimal.Zero, true},
		{"tiny fractional rejected", 0.001, decimal.Zero, true},
		{"negative allowed by normalizer", -5.5, decimal.RequireFromString("-5.5"), false},
		{"NaN rejected", math.NaN(), decimal.Zero, true},
		{"positive inf rejected", math.Inf(1), decimal.Zero, true},
		{"negative inf rejected", math.Inf(-1), decimal.Zero, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeTopUpAmount(tc.input)
			if tc.wantErr {
				require.Error(t, err)
				assert.True(t, got.Equal(tc.want), "expected zero decimal on error, got %s", got.String())
				return
			}
			require.NoError(t, err)
			assert.True(t, got.Equal(tc.want), "got %s, want %s", got.String(), tc.want.String())
		})
	}
}

// TestParseTopUpAmountSettingInputMatrix covers the admin-config amount parser
// used by model/option.go for minimum top-up settings. The historical bug was
// strconv.Atoi silently turning "0.01" into 0; every case asserts exact output.
func TestParseTopUpAmountSettingInputMatrix(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    float64
		wantErr bool
	}{
		{"zero disables minimum", "0", 0, false},
		{"whole number", "10", 10, false},
		{"two decimals", "0.01", 0.01, false},
		{"leading and trailing spaces", "  12.50  ", 12.5, false},
		{"empty string rejected", "", 0, true},
		{"whitespace only rejected", "   ", 0, true},
		{"negative rejected", "-1", 0, true},
		{"three decimals rejected", "0.001", 0, true},
		{"garbage rejected", "not-a-number", 0, true},
		{"scientific notation with excess precision rejected", "1e-3", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseTopUpAmountSetting(tc.input)
			if tc.wantErr {
				require.Error(t, err)
				assert.Equal(t, tc.want, got)
				return
			}
			require.NoError(t, err)
			assert.InDelta(t, tc.want, got, 1e-9)
		})
	}
}
