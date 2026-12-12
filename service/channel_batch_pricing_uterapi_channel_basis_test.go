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
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// testChannelBasisExprFactor extracts the coefficient of the `p` token leaf
// from an executable billing expression so the channel basis can be asserted
// numerically without depending on formatting.
func testChannelBasisExprFactor(t *testing.T, expr string, want float64) {
	t.Helper()
	// Expressions look like `tier("standard", p * 0.5553 + cr * ...)`.
	idx := strings.Index(expr, "p *")
	require.GreaterOrEqual(t, idx, 0, "expression must carry a p leaf: %s", expr)
	rest := strings.TrimSpace(expr[idx+len("p *"):])
	end := strings.IndexAny(rest, " +)")
	require.Greater(t, end, 0, "p leaf must carry a numeric coefficient: %s", expr)
	var got float64
	_, err := fmt.Sscanf(rest[:end], "%f", &got)
	require.NoError(t, err, "p coefficient must be numeric: %s", rest[:end])
	require.InDelta(t, want, got, 1e-3, "p coefficient in %s", expr)
}

// TestResolveBatchBasePriceUterAPIChannelBasisUsesRealChannelPrice guards the
// Uter-API / xxapi.ai case where the channel quote is a separate, already
// converted amount (official × group ratio × 充值成本率 ÷ USD rate). A naive
// implementation scales the official expression only by the group discount
// ratio (0.9) and silently drops the credit-dollar→real-USD factor, deriving
// the sale price from ~6.5x the real channel cost.
func TestResolveBatchBasePriceUterAPIChannelBasisUsesRealChannelPrice(t *testing.T) {
	official := model.ChannelOfficialPricing{
		Currency:         "USD",
		Unit:             "per_1m_token",
		PriceKind:        "OFFICIAL_LIST",
		BillingExpr:      `tier("standard", p * 4 + cr * 0.2 + c * 20)`,
		ExpressionStatus: "EXECUTABLE",
		Tiers: []model.ChannelPricingTier{{
			RangeName:           "Default",
			Unit:                "per_1m_token",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(floatPtr(4)),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(20)),
		}},
		DiscountGroup: "Claude-kiro",
		DiscountRatio: floatPtr(0.9),
		// Real channel price already converted: 4 × 0.9 × 1.0304 / 6.68.
		ChannelPrice: &model.ChannelPricingTier{
			RangeName:           "channel",
			Unit:                "per_1m_token",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(floatPtr(0.5553053892)),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(2.7765269461)),
		},
		Source: "uter-official-reference",
	}
	encoded, err := common.Marshal(official)
	require.NoError(t, err)
	row := model.ChannelModelPricing{
		ModelName:         "claude-opus-5-5",
		Provider:          "uterapi",
		NormalizedPricing: string(encoded),
		PricingSource:     "uter-official-reference",
	}

	// Channel basis must use the real converted channel quote (0.5553 input),
	// NOT the group ratio (4 × 0.9 = 3.6).
	base, reason := resolveBatchBasePrice(row, BatchPricingBasisChannel)
	require.Empty(t, reason)
	require.Equal(t, model.ChannelPricingModeTieredExpr, base.mode)
	testChannelBasisExprFactor(t, base.expr, 0.5553053892)

	// Official basis must remain the vendor list price (4 input), so the
	// channel fix must not leak into the official comparison basis.
	officialBase, reason := resolveBatchBasePrice(row, BatchPricingBasisOfficial)
	require.Empty(t, reason)
	require.NotNil(t, officialBase.inputUSD)
	require.InDelta(t, 4, *officialBase.inputUSD, 1e-3)
}

// TestBatchDiscountPlusExpressionFactorUsesRealChannelDiscount locks the
// Claude-Basic regression: the upstream group ratio is 0.9 while the real
// channel quote is only 0.13454 of the official list price. A 0.07 discount-plus
// must add seven list-price points to the 0.13 channel discount (0.13 → 0.20),
// not 0.07 of the 0.9 group multiplier (which produced 0.15).
func TestBatchDiscountPlusExpressionFactorUsesRealChannelDiscount(t *testing.T) {
	official := model.ChannelOfficialPricing{
		Currency:         "USD",
		Unit:             "per_1m_token",
		PriceKind:        "OFFICIAL_LIST",
		BillingExpr:      `tier("standard", p * 5 + cr * 0.5 + c * 25)`,
		ExpressionStatus: "EXECUTABLE",
		Tiers: []model.ChannelPricingTier{{
			RangeName:           "Default",
			Unit:                "per_1m_token",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(floatPtr(5)),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(25)),
		}},
		DiscountGroup: "Claude-kiro",
		DiscountRatio: floatPtr(0.9),
		ChannelPrice: &model.ChannelPricingTier{
			RangeName:           "channel",
			Unit:                "per_1m_token",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(floatPtr(0.6727)),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(3.3635)),
		},
		Source: "uter-official-reference",
	}
	encoded, err := common.Marshal(official)
	require.NoError(t, err)
	row := model.ChannelModelPricing{
		ModelName:         "claude-opus-4-6",
		Provider:          "uterclaude",
		NormalizedPricing: string(encoded),
		PricingSource:     "uterclaude:/api/pricing",
	}

	channelDiscount := 0.6727 / 5
	factor, ok := batchDiscountPlusExpressionFactor(row, 0.07)
	require.True(t, ok)
	require.InDelta(t, (channelDiscount+0.07)/channelDiscount, factor, 1e-3)
	require.Greater(t, factor, 1.4, "must not fall back to the 0.9 group ratio")

	// A row without a trustworthy converted quote must fail closed instead of
	// borrowing the upstream group ratio from another channel's contract.
	official.ChannelPrice = nil
	encoded, err = common.Marshal(official)
	require.NoError(t, err)
	row.NormalizedPricing = string(encoded)
	_, ok = batchDiscountPlusExpressionFactor(row, 0.1)
	require.False(t, ok)
}
