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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestUterAPIGatewayQuoteIsNeverPromotedToOfficialPrice(t *testing.T) {
	// The gateway's own quote is the billable channel price. Its self-declared
	// OfficialPrice field is deliberately different: it must not be promoted
	// into the official reference side or used as the channel amount.
	official := 1.0
	entry := GenericPricingEntry{
		ModelName:     "gateway-model",
		QuotaType:     1,
		ModelPrice:    2.0,
		OfficialPrice: &official,
	}

	records := GenericChannelPricingRecordsWithQuota(
		0, []string{entry.ModelName}, []GenericPricingEntry{entry},
		time.Unix(1000, 0), 0, "uterapi",
	)
	require.Len(t, records, 1)

	var pricing model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &pricing))
	assert.Equal(t, "CHANNEL_QUOTE", pricing.PriceKind, "Uter.api must not label gateway quotes as vendor official prices")
	assert.Empty(t, pricing.Tiers, "official reference tiers must stay unknown for gateway-only quotes")
	require.NotNil(t, pricing.ChannelPrice)
	assert.Equal(t, 2.0, pricing.ChannelPrice.PerUnitUSD.Float64())
}
