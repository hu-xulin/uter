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
package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

func TestBrandedUterSixPricesTravelThroughDisplayContract(t *testing.T) {
	cardInput := 2.0
	cardOutput := 10.0
	channelInput := 2 * 1.0304
	channelOutput := 10 * 1.0304
	cardPrice := ChannelPricingTier{
		RangeName:           "card_original",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  MoneyFromFloatPtr(&cardInput),
		OutputPerMillionUSD: MoneyFromFloatPtr(&cardOutput),
	}
	channelPrice := ChannelPricingTier{
		RangeName:           "channel_original",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  MoneyFromFloatPtr(&channelInput),
		OutputPerMillionUSD: MoneyFromFloatPtr(&channelOutput),
	}
	normalized, err := common.Marshal(ChannelOfficialPricing{
		CardOriginalPrice:    &cardPrice,
		ChannelOriginalPrice: &channelPrice,
	})
	require.NoError(t, err)
	sale, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(&channelInput),
		OutputUSDPerMillion: MoneyFromFloatPtr(&channelOutput),
	})
	require.NoError(t, err)

	best, _, _, _ := buildChannelInternalPriceViews(
		map[int]string{1: "Uter-Claude"},
		[]ChannelModelPricing{{
			ChannelId:         1,
			Provider:          "uterclaude",
			ModelName:         "claude-sonnet-5-5",
			NormalizedPricing: string(normalized),
			InternalPricing:   string(sale),
			PricingStatus:     ChannelPricingStatusConfigured,
		}},
	)
	candidate, ok := best["claude-sonnet-5-5"]
	require.True(t, ok)
	view := channelPriceDisplayView("Uter-Claude", candidate)
	require.NotNil(t, view.CardOriginalPrice)
	require.NotNil(t, view.CardOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 2, view.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, view.ChannelOriginalPrice)
	require.NotNil(t, view.ChannelOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, channelInput, view.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
}
