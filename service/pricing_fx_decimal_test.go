package service

import (
	"math"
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

	// USD→CNY is not a universal FX rate. JPY/EUR must never be divided by it.
	for _, currency := range []string{"JPY", "EUR", "GBP", "HKD"} {
		_, status = toUSDAmountDecimal(decimal.NewFromInt(20), currency, decimal.RequireFromString("7.2"))
		require.Equal(t, FXUnsupportedCurrency, status, "currency=%s", currency)
	}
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

// CNY values must never be published as USD when the configured FX rate is
// zero, negative, NaN or infinite. Raw values remain available for review.
func TestBailianPricingRejectsInvalidFXRate(t *testing.T) {
	item := BailianModel{
		Model:    "qwen-invalid-fx",
		Provider: "qwen",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{{
				Type: "input_token", Price: "10", PriceUnit: "每百万tokens",
			}},
		}},
	}
	for _, rate := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		view := bailianOfficialPricing(item, BailianRegionBeijing, rate, 1730000000)
		require.True(t, view.NeedsReview, "rate=%v", rate)
		require.Empty(t, view.NormalizedCurrency, "invalid FX cannot claim USD normalization")
		require.Zero(t, view.FXRateToUSD)
		require.Len(t, view.Tiers, 1)
		require.Nil(t, view.Tiers[0].InputPerMillionUSD,
			"unconverted CNY must not become a numeric USD price")
		require.Len(t, view.Tiers[0].RawComponents, 1)
		raw := view.Tiers[0].RawComponents[0]
		require.Equal(t, "CNY", raw.RawCurrency)
		require.Equal(t, "10", raw.RawAmount.String())
		require.Empty(t, raw.NormalizedCurrency)
		require.Zero(t, raw.NormalizedUSD.Float64())
	}
}

// A mixed-currency model is not assigned one false top-level currency. Each
// raw component is normalized with its own currency, while the whole model is
// blocked for review because the current record contract has one currency.
func TestBailianPricingNormalizesMixedCurrenciesPerComponentAndBlocksPublish(t *testing.T) {
	item := BailianModel{
		Model:    "qwen-mixed-currency",
		Provider: "qwen",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{
				{Type: "input_token", Price: "10", PriceUnit: "每百万tokens", Currency: "CNY"},
				{Type: "output_token", Price: "20", PriceUnit: "每百万tokens", Currency: "USD"},
			},
		}},
	}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 10, 1730000000)
	require.True(t, view.NeedsReview)
	require.Empty(t, view.SourceCurrency)
	require.Empty(t, view.NormalizedCurrency)
	require.Len(t, view.Tiers, 1)
	require.InDelta(t, 1, view.Tiers[0].InputPerMillionUSD.Float64(), 1e-12)
	require.InDelta(t, 20, view.Tiers[0].OutputPerMillionUSD.Float64(), 1e-12)
	require.Len(t, view.Tiers[0].RawComponents, 2)
	require.Equal(t, "CNY", view.Tiers[0].RawComponents[0].RawCurrency)
	require.Equal(t, "USD", view.Tiers[0].RawComponents[1].RawCurrency)
	require.Equal(t, "USD", view.Tiers[0].RawComponents[0].NormalizedCurrency)
	require.Equal(t, "USD", view.Tiers[0].RawComponents[1].NormalizedCurrency)
	require.InDelta(t, 10, view.Tiers[0].RawComponents[0].FXRate, 1e-12)
	require.Zero(t, view.Tiers[0].RawComponents[1].FXRate)
}

func TestBailianPricingRejectsUnsupportedSourceCurrency(t *testing.T) {
	item := BailianModel{
		Model:    "qwen-eur",
		Provider: "qwen",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{{
				Type: "input_token", Price: "10", PriceUnit: "每百万tokens", Currency: "EUR",
			}},
		}},
	}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 7.2, time.Now().Unix())
	require.True(t, view.NeedsReview)
	require.Equal(t, "EUR", view.SourceCurrency)
	require.Empty(t, view.NormalizedCurrency)
	require.Len(t, view.Tiers, 1)
	require.Nil(t, view.Tiers[0].InputPerMillionUSD)
	require.Equal(t, "EUR", view.Tiers[0].RawComponents[0].RawCurrency)
	require.Zero(t, view.Tiers[0].RawComponents[0].NormalizedUSD.Float64())
}

// The executable Bailian pricing record must use Decimal end-to-end; keeping
// PriceDecimal only in the sidecar while converting the tier through float64
// would still lose precision in the price actually used by Uter.
func TestBailianOfficialPricingPreservesExactDecimalThroughFX(t *testing.T) {
	item := BailianModel{
		Model:    "qwen-decimal-fx",
		Provider: "qwen",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{
				{Type: "input_token", Price: "0.00000001", PriceUnit: "每百万tokens", Currency: "CNY"},
				{Type: "output_token", Price: "0.00000004", PriceUnit: "每百万tokens", Currency: "CNY"},
			},
		}},
	}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 7.2, 1730000000)
	require.False(t, view.NeedsReview)
	require.Len(t, view.Tiers, 1)
	expected := decimal.RequireFromString("0.00000001").Div(decimal.NewFromFloat(7.2))
	require.True(t, view.Tiers[0].InputPerMillionUSD.Decimal().Equal(expected))
	require.True(t, view.Tiers[0].OutputPerMillionUSD.Decimal().Equal(decimal.RequireFromString("0.00000004").Div(decimal.NewFromFloat(7.2))))
	require.Len(t, view.Tiers[0].RawComponents, 2)
	raw := view.Tiers[0].RawComponents[0]
	require.True(t, raw.RawAmount.Decimal().Equal(decimal.RequireFromString("0.00000001")))
	require.True(t, raw.NormalizedUSD.Decimal().Equal(expected))
}
