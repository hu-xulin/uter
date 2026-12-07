/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

func fxTestFloat(value float64) *float64 { return &value }

func fxTestRecord(
	t *testing.T,
	internal model.ChannelInternalPricing,
	official model.ChannelOfficialPricing,
) model.ChannelOfficialPricingRecord {
	t.Helper()
	internalRaw, err := common.Marshal(internal)
	require.NoError(t, err)
	officialRaw, err := common.Marshal(official)
	require.NoError(t, err)
	return model.ChannelOfficialPricingRecord{
		ModelName:         "test-model",
		InternalPricing:   string(internalRaw),
		NormalizedPricing: string(officialRaw),
	}
}

func withFXRate(t *testing.T, rate float64) {
	t.Helper()
	previous := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = rate
	t.Cleanup(func() { operation_setting.USDExchangeRate = previous })
}

func withCreditCostRate(t *testing.T, rate float64) {
	t.Helper()
	previous := operation_setting.GetUterAPICreditPurchaseCostRate()
	operation_setting.SetUterAPICreditPurchaseCostRate(rate)
	t.Cleanup(func() { operation_setting.SetUterAPICreditPurchaseCostRate(previous) })
}

func TestApplyUterAPICreditExchangeRateScalesChannelPriceOnly(t *testing.T) {
	withFXRate(t, 5)
	withCreditCostRate(t, 1.0304)

	record := fxTestRecord(t,
		model.ChannelInternalPricing{
			Mode:                model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion:  model.MoneyFromFloatPtr(fxTestFloat(10)),
			OutputUSDPerMillion: model.MoneyFromFloatPtr(fxTestFloat(50)),
			CacheUSDPerMillion:  model.MoneyFromFloatPtr(fxTestFloat(1)),
		},
		model.ChannelOfficialPricing{
			Currency: "USD", Unit: "per_1m_token",
			Tiers: []model.ChannelPricingTier{{
				RangeName: "base", Unit: "per_1m_token",
				InputPerMillionUSD: model.MoneyFromFloatPtr(fxTestFloat(2)),
			}},
			ChannelPrice: &model.ChannelPricingTier{
				InputPerMillionUSD:          model.MoneyFromFloatPtr(fxTestFloat(0.8)),
				CreateCache1hPerMillionUSD:  model.MoneyFromFloatPtr(fxTestFloat(3.5)),
				CreateCache12hPerMillionUSD: model.MoneyFromFloatPtr(fxTestFloat(4.5)),
				ImageOutputPerMillionUSD:    model.MoneyFromFloatPtr(fxTestFloat(0.9)),
				ImageCachePerMillionUSD:     model.MoneyFromFloatPtr(fxTestFloat(0.4)),
			},
		},
	)
	records := []model.ChannelOfficialPricingRecord{record}
	require.NoError(t, applyUterAPICreditExchangeRate(records))

	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].InternalPricing, &internal))
	require.InDelta(t, 2, internal.InputUSDPerMillion.Float64(), 1e-12)
	require.InDelta(t, 10, internal.OutputUSDPerMillion.Float64(), 1e-12)
	require.InDelta(t, 0.2, internal.CacheUSDPerMillion.Float64(), 1e-12)

	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
	require.InDelta(t, 2, official.Tiers[0].InputPerMillionUSD.Float64(), 1e-12,
		"official reference price must stay as published")
	// Real channel price = credit-dollar quote ÷ FX × recharge cost rate.
	// internal_pricing carries FX only; the surcharge never reaches billing.
	require.InDelta(t, 0.164864, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-12)
	// Extended dimensions must use the same credit→USD and recharge-cost
	// factor; leaving any of these in credit dollars corrupts model pricing.
	require.InDelta(t, 3.5*0.20608, official.ChannelPrice.CreateCache1hPerMillionUSD.Float64(), 1e-12)
	require.InDelta(t, 4.5*0.20608, official.ChannelPrice.CreateCache12hPerMillionUSD.Float64(), 1e-12)
	require.InDelta(t, 0.9*0.20608, official.ChannelPrice.ImageOutputPerMillionUSD.Float64(), 1e-12)
	require.InDelta(t, 0.4*0.20608, official.ChannelPrice.ImageCachePerMillionUSD.Float64(), 1e-12)
}

func TestApplyUterAPICreditExchangeRateRejectsInvalidCostRate(t *testing.T) {
	previous := operation_setting.GetUterAPICreditPurchaseCostRate()
	t.Cleanup(func() { operation_setting.SetUterAPICreditPurchaseCostRate(previous) })
	withFXRate(t, 6.68)

	record := fxTestRecord(t,
		model.ChannelInternalPricing{
			Mode:               model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: model.MoneyFromFloatPtr(fxTestFloat(10)),
		},
		model.ChannelOfficialPricing{
			Currency: "USD", Unit: "per_1m_token",
			ChannelPrice: &model.ChannelPricingTier{
				InputPerMillionUSD: model.MoneyFromFloatPtr(fxTestFloat(1)),
			},
		},
	)
	before := record.InternalPricing

	for _, rate := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		operation_setting.SetUterAPICreditPurchaseCostRate(rate)
		require.Error(t, applyUterAPICreditExchangeRate(
			[]model.ChannelOfficialPricingRecord{record},
		), "cost rate %v must be rejected", rate)
		require.Equal(t, before, record.InternalPricing,
			"invalid cost rate must leave prices untouched")
	}
}

func TestApplyUterAPICreditExchangeRateKeepsFixedExpressionsExecutable(t *testing.T) {
	withFXRate(t, 5)

	record := fxTestRecord(t,
		model.ChannelInternalPricing{
			Mode:        model.ChannelPricingModeTieredExpr,
			BillingExpr: `tier("standard", fixed(0.05)) * image_count`,
		},
		model.ChannelOfficialPricing{Currency: "USD", Unit: "per_image"},
	)
	records := []model.ChannelOfficialPricingRecord{record}
	require.NoError(t, applyUterAPICreditExchangeRate(records))

	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].InternalPricing, &internal))
	require.Contains(t, internal.BillingExpr, "fixed(0.01)")
	require.True(t, NormalizeUpstreamExpression(internal.BillingExpr).Executable)
}

func TestApplyUterAPICreditExchangeRateRejectsInvalidRate(t *testing.T) {
	previous := operation_setting.USDExchangeRate
	t.Cleanup(func() { operation_setting.USDExchangeRate = previous })

	record := fxTestRecord(t,
		model.ChannelInternalPricing{
			Mode:               model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: model.MoneyFromFloatPtr(fxTestFloat(10)),
		},
		model.ChannelOfficialPricing{Currency: "USD", Unit: "per_1m_token"},
	)
	before := record.InternalPricing

	for _, rate := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		operation_setting.USDExchangeRate = rate
		require.Error(t, applyUterAPICreditExchangeRate(
			[]model.ChannelOfficialPricingRecord{record},
		), "rate %v must be rejected", rate)
		require.Equal(t, before, record.InternalPricing,
			"invalid rate must leave prices untouched")
	}
}

// Each preview regenerates rows from the upstream document, so repeating it
// must not compound the credit-dollar conversion.
func TestPreviewUterAPIPriceCatalogFXIsIdempotent(t *testing.T) {
	raw, _ := loadXXAPIPricingFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/pricing" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	t.Cleanup(server.Close)

	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{UterAPIUpstreamURLOption: server.URL}
	t.Cleanup(func() { common.OptionMap = previousOptions })
	withFXRate(t, 6.68)

	first, err := PreviewUterAPIPriceCatalog(context.Background(), "Codex Pro")
	require.NoError(t, err)
	second, err := PreviewUterAPIPriceCatalog(context.Background(), "Codex Pro")
	require.NoError(t, err)
	// Records carry a fetch timestamp, so compare the converted price itself.
	firstPrice := decodeXXAPIOfficial(t,
		findXXAPIRecord(t, first.Records, "gpt-6-astra"),
	).ChannelPrice.InputPerMillionUSD.Float64()
	secondPrice := decodeXXAPIOfficial(t,
		findXXAPIRecord(t, second.Records, "gpt-6-astra"),
	).ChannelPrice.InputPerMillionUSD.Float64()
	require.InDelta(t, firstPrice, secondPrice, 1e-12)
}

// 创建渠道前的价格预览必须与保存后的真实渠道价同源：只放大
// ChannelPrice，内部计费价保持纯汇率换算。
func TestPreviewUterAPIPriceCatalogAppliesCreditPurchaseCostRate(t *testing.T) {
	raw, _ := loadXXAPIPricingFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/pricing" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	t.Cleanup(server.Close)

	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{UterAPIUpstreamURLOption: server.URL}
	t.Cleanup(func() { common.OptionMap = previousOptions })
	withFXRate(t, 6.68)
	previousCostRate := operation_setting.GetUterAPICreditPurchaseCostRate()
	t.Cleanup(func() {
		operation_setting.SetUterAPICreditPurchaseCostRate(previousCostRate)
	})

	operation_setting.SetUterAPICreditPurchaseCostRate(1)
	baseline, err := PreviewUterAPIPriceCatalog(context.Background(), "Codex Pro")
	require.NoError(t, err)
	operation_setting.SetUterAPICreditPurchaseCostRate(1.0304)
	actual, err := PreviewUterAPIPriceCatalog(context.Background(), "Codex Pro")
	require.NoError(t, err)

	baseRecord := findXXAPIRecord(t, baseline.Records, "gpt-6-astra")
	actualRecord := findXXAPIRecord(t, actual.Records, "gpt-6-astra")
	baseOfficial := decodeXXAPIOfficial(t, baseRecord)
	actualOfficial := decodeXXAPIOfficial(t, actualRecord)
	require.NotNil(t, baseOfficial.ChannelPrice)
	require.NotNil(t, actualOfficial.ChannelPrice)
	require.InDelta(
		t,
		baseOfficial.ChannelPrice.InputPerMillionUSD.Float64()*1.0304,
		actualOfficial.ChannelPrice.InputPerMillionUSD.Float64(),
		1e-12,
		"preview channel price must include the real recharge cost rate",
	)

	require.Equal(
		t,
		baseRecord.InternalPricing,
		actualRecord.InternalPricing,
		"billing price must stay on the FX-only basis",
	)
}

func TestCurrentUterAPICreditChannelFactorIncludesRechargeCost(t *testing.T) {
	withFXRate(t, 6.68)
	withCreditCostRate(t, 1.0304)

	factor, err := currentUterAPICreditChannelFactor()
	require.NoError(t, err)
	require.InDelta(t, 1.0304/6.68, factor.InexactFloat64(), 1e-12)

	// The same factor must be used for the channel price conversion. Compare by
	// value: decimal division/multiplication order changes trailing precision.
	channelFactor := decimal.NewFromInt(1).Div(decimal.NewFromFloat(6.68)).Mul(decimal.NewFromFloat(1.0304))
	require.InDelta(t, channelFactor.InexactFloat64(), factor.InexactFloat64(), 1e-12)
}

func TestCurrentUterAPICreditChannelFactorFailsClosed(t *testing.T) {
	withFXRate(t, 0)
	withCreditCostRate(t, 1.0304)
	_, err := currentUterAPICreditChannelFactor()
	require.Error(t, err)

	withFXRate(t, 6.68)
	withCreditCostRate(t, 0)
	_, err = currentUterAPICreditChannelFactor()
	require.Error(t, err)
}

// The purchase contract must use the same credit→USD factor as the displayed
// channel price, otherwise the operator-confirmed cost is understated by the
// recharge rate. This is the root-cause regression for the Uter-API sync path.
func TestUterAPIPurchaseCostFactorMatchesChannelPrice(t *testing.T) {
	withFXRate(t, 6.68)
	withCreditCostRate(t, 1.0304)

	channelFactor, err := currentUterAPICreditChannelFactor()
	require.NoError(t, err)
	fxOnly := 1 / 6.68

	// Prove the two factors are genuinely different — otherwise the test would
	// pass even if a future regression reverted to the FX-only path.
	require.Greater(t, channelFactor.InexactFloat64(), fxOnly)

	expr := `tier("base", p * 3 + c * 15)`
	channelScaled, ok := scaleBillingExprByDecimal(expr, channelFactor)
	require.True(t, ok)
	fxOnlyScaled, ok := scaleBillingExprByFactor(expr, fxOnly)
	require.True(t, ok)
	require.NotEqual(t, fxOnlyScaled, channelScaled,
		"purchase expression must not stay on the pre-surcharge FX-only basis")
}

// End-to-end regression for the exact Uter-API writer: the purchase contract
// expression must use the same credit→USD factor as the displayed channel
// price, including 充值成本率. A sync regression that reverts to FX-only will
// fail here even if the factor helper itself is still correct.
func TestAttachUterAPICreditGroupPurchaseCostUsesChannelFactor(t *testing.T) {
	withFXRate(t, 6.68)
	withCreditCostRate(t, 1.0304)

	const group = "Claude-kiro"
	payload := &GenericPricingPayload{
		GroupRatio: map[string]float64{group: 0.9},
		Data: []GenericPricingEntry{{
			ModelName:   "claude-sonnet-5",
			BillingExpr: `tier("base", p * 3 + c * 15)`,
		}},
	}
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 99, Provider: "uterapi", ModelName: "claude-sonnet-5",
	}}

	require.NoError(t, attachUterAPICreditGroupPurchaseCost(99, group, payload, records, ""))
	require.NotEmpty(t, records[0].PurchasePricing)

	var cost model.ChannelPurchaseCost
	require.NoError(t, common.UnmarshalJsonStr(records[0].PurchasePricing, &cost))
	factor := 1.0304 / 6.68
	// The scorer rounds serialized coefficients to 10 decimal places. Parse the
	// generated coefficient instead of comparing decimal string spellings.
	coeff := regexp.MustCompile(`p \* ([0-9.]+)`).FindStringSubmatch(cost.Pricing.BillingExpr)
	require.Len(t, coeff, 2, "purchase expression must carry a scaled input coefficient")
	generated, err := strconv.ParseFloat(coeff[1], 64)
	require.NoError(t, err)
	require.InDelta(t, 3*factor, generated, 1e-9,
		"purchase input coefficient must include the recharge cost rate")
	require.Contains(t, cost.Pricing.BillingExpr, "0.9",
		"purchase contract must still carry the upstream group ratio")
}

func TestAttachUterAPICreditGroupPurchaseCostFailsClosedOnInvalidRate(t *testing.T) {
	withFXRate(t, 0)
	withCreditCostRate(t, 1.0304)

	payload := &GenericPricingPayload{GroupRatio: map[string]float64{"g": 1}}
	records := []model.ChannelOfficialPricingRecord{{ModelName: "m"}}
	require.Error(t, attachUterAPICreditGroupPurchaseCost(1, "g", payload, records, ""))
	require.Empty(t, records[0].PurchasePricing)
}
