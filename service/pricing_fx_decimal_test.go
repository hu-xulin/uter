package service

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestToUSDAmountDecimal(t *testing.T) {
	// USD 直通，无需汇率。
	out, status := toUSDAmountDecimal(decimal.RequireFromString("0.00000001"), "USD", decimal.Zero)
	require.Equal(t, FXOK, status)
	require.Equal(t, "0.00000001", out.String())

	// CNY → USD：rate 方向为 1 USD = rate CNY，人民币金额除以 rate。
	out, status = toUSDAmountDecimal(decimal.RequireFromString("20"), "cny", decimal.RequireFromString("7.2"))
	require.Equal(t, FXOK, status)
	require.True(t, out.Equal(decimal.RequireFromString("20").Div(decimal.RequireFromString("7.2"))))

	// 高精度金额不因 float64 汇率丢失精度。
	exact := decimal.RequireFromString("123456789.123456789")
	out, status = toUSDAmountDecimal(exact, "CNY", decimal.RequireFromString("7.2"))
	require.Equal(t, FXOK, status)
	require.True(t, out.Equal(exact.Div(decimal.RequireFromString("7.2"))))

	// 错误状态：金额负数、币种缺失、无有效汇率。
	_, status = toUSDAmountDecimal(decimal.RequireFromString("-1"), "CNY", decimal.RequireFromString("7.2"))
	require.Equal(t, FXAmountParseFailed, status)
	_, status = toUSDAmountDecimal(decimal.NewFromInt(1), "  ", decimal.NewFromInt(7))
	require.Equal(t, FXCurrencyUnknown, status)
	_, status = toUSDAmountDecimal(decimal.NewFromInt(20), "CNY", decimal.Zero)
	require.Equal(t, FXMissing, status)
}

func TestBailianPriceDecimalPreserved(t *testing.T) {
	catalog := &BailianCatalog{
		Region:    BailianRegionBeijing,
		FetchedAt: time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC),
		Models: []BailianModel{{
			Model: "qwen-decimal-test", InferenceProvider: "aliyun-bailian",
			Prices: []BailianPriceRange{
				{RangeName: "Default", Prices: []BailianPrice{
					{Type: "input_token", Price: "0.00000001", PriceUnit: "每百万tokens"},
					{Type: "output_token", Price: "not-a-number", PriceUnit: "每百万tokens"},
				}},
			},
		}},
	}
	prices := NormalizeBailianPrices(catalog)
	require.NotEmpty(t, prices)

	var foundExact, foundReview bool
	for _, p := range prices {
		if p.Price == "0.00000001" {
			require.Equal(t, "0.00000001", p.PriceDecimal)
			require.Equal(t, "0.00000001", p.Price)
			require.Equal(t, p.RawUnit, p.RawUnit)
			foundExact = true
		}
		if p.Price == "not-a-number" {
			require.Contains(t, p.ReviewReasons, string(FXAmountParseFailed))
			require.Equal(t, "not-a-number", p.Price, "raw price text must be preserved")
			foundReview = true
		}
	}
	require.True(t, foundExact, "high-precision CNY price must be preserved")
	require.True(t, foundReview, "unparsable price must be flagged for review, not dropped")
}
