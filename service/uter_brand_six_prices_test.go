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
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestBrandedUterCardOriginalPriceIsRawFirstTier(t *testing.T) {
	expr := `tier("standard", p * 2 + cr * 0.2 + cc * 2.5 + cc1h * 4 + c * 10)`
	official := model.ChannelOfficialPricing{}

	setBrandedCardOriginalPrice(&official, expr, "uterclaude")
	require.NotNil(t, official.CardOriginalPrice)
	require.NotNil(t, official.CardOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 2, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, official.CardOriginalPrice.OutputPerMillionUSD)
	assert.InDelta(t, 10, official.CardOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, official.CardOriginalPrice.CachePerMillionUSD)
	assert.InDelta(t, 0.2, official.CardOriginalPrice.CachePerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, official.CardOriginalPrice.CreateCachePerMillionUSD)
	assert.InDelta(t, 2.5, official.CardOriginalPrice.CreateCachePerMillionUSD.Float64(), 1e-9)

	legacy := model.ChannelOfficialPricing{}
	setBrandedCardOriginalPrice(&legacy, expr, "uterapi")
	assert.Nil(t, legacy.CardOriginalPrice, "legacy channels must stay byte-for-byte unchanged")
}

func TestBrandedUterChannelOriginalPriceUsesSameFactorWithoutGroupRatio(t *testing.T) {
	card := model.ChannelPricingTier{
		RangeName:           "card_original",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(2)),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(10)),
		CachePerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(0.2)),
	}
	normalized, err := common.Marshal(model.ChannelOfficialPricing{CardOriginalPrice: &card})
	require.NoError(t, err)
	records := []model.ChannelOfficialPricingRecord{
		{ModelName: "claude-sonnet-5-5", NormalizedPricing: string(normalized)},
	}

	factor := decimal.NewFromFloat(1.0304)
	require.NoError(t, setBrandedChannelOriginalPricing(records, factor, "utergpt"))

	var updated model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &updated))
	require.NotNil(t, updated.ChannelOriginalPrice)
	require.NotNil(t, updated.ChannelOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 2*1.0304, updated.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 10*1.0304, updated.ChannelOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9)

	legacyNormalized := string(normalized)
	legacy := []model.ChannelOfficialPricingRecord{{NormalizedPricing: legacyNormalized}}
	require.NoError(t, setBrandedChannelOriginalPricing(legacy, factor, "uterapi"))
	assert.Equal(t, legacyNormalized, legacy[0].NormalizedPricing)
}

func TestChannelOriginalPriceBaseIsAvailableForBrandedRows(t *testing.T) {
	assert.Equal(t, SalePriceBaseChannelOriginal, ResolveSalePriceBaseKind("CHANNEL_ORIGINAL_PRICE"))
	assert.Equal(t, SalePriceBaseChannelOriginal, LegacyBasisToBaseKind("channel_original"))

	input := 2 * 1.0304
	tier := model.ChannelPricingTier{
		RangeName:          "channel_original",
		Unit:               "per_1m_token",
		InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
	}
	normalized, err := common.Marshal(model.ChannelOfficialPricing{ChannelOriginalPrice: &tier})
	require.NoError(t, err)
	base, reason := resolveBatchBasePrice(model.ChannelModelPricing{NormalizedPricing: string(normalized)}, BatchPricingBasisChannelOriginal)
	assert.Empty(t, reason)
	require.NotNil(t, base.inputUSD)
	assert.InDelta(t, input, *base.inputUSD, 1e-9)

	missing, reason := resolveBatchBasePrice(model.ChannelModelPricing{}, BatchPricingBasisChannelOriginal)
	assert.Empty(t, missing.expr)
	assert.NotEmpty(t, reason, "missing ③ must fail closed")
}

func TestCardOriginalPriceIsTheOnlyBadgeDenominator(t *testing.T) {
	card := model.ChannelPricingTier{
		Unit:                "per_1m_token",
		InputPerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(2)),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(10)),
	}
	view := &model.Pricing{
		ModelName:         "claude-sonnet-5-5",
		QuotaType:         0,
		ModelRatio:        0.9,
		CompletionRatio:   5,
		CardOriginalPrice: &card,
	}
	result := (PricingComparisonEngine{}).CompareFromPricingViewWithEvidence(
		view,
		map[string]float64{"model_ratio": 50}, // 官网①绝不能被当作分母
		1,
		"",
		time.Unix(0, 0).UTC(),
		ComparisonEvidence{CardOriginalBasis: true},
	)
	require.True(t, result.Badge.Visible)
	assert.Equal(t, "2.000000", result.Dimensions["input"].Official)
	assert.Equal(t, "1.800000", result.Dimensions["input"].Utter)
	assert.Equal(t, "card_original", result.Dimensions["input"].SourceType)
	assert.Equal(t, "card_original", result.Basis.SourceVersions["comparison_basis"])
}

func ptrFloat64ForTest(v float64) *float64 {
	return &v
}
