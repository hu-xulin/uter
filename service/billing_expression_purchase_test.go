package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
)

// TestExpressionPurchaseCostUsesFrozenPurchaseExpression proves a purchase
// contract is priced from its own frozen expression, never from the sale
// expression of the same request.
func TestExpressionPurchaseCostUsesFrozenPurchaseExpression(t *testing.T) {
	const purchaseExpr = `tier("base", p * 3)`
	const saleExpr = `tier("base", p * 9)`
	_ = saleExpr // sale expression is held on the channel row, not the purchase contract
	cost := &model.ChannelPurchaseCost{
		Pricing:  model.ChannelInternalPricing{Mode: model.ChannelPricingModeTieredExpr, BillingExpr: purchaseExpr},
		Verified: true,
		Source:   "contract-2026",
	}
	usage := map[string]any{"prompt_tokens": float64(1_000_000)}

	row := expressionPurchaseCostRow(cost, usage)
	require.Empty(t, row.Issue)
	require.True(t, row.Verified, "a verified contract with a valid expression must stay verified")
	assert.InDelta(t, 3.0, row.AmountUSD.Float64(), 1e-9,
		"purchase cost must use the purchase expression (3 USD), not the sale expression (9 USD)")
}

// TestExpressionPurchaseCostFailureIsUnverified locks the fail-closed rule:
// an invalid expression on a "verified" contract must never be reported as a
// verified zero cost.
func TestExpressionPurchaseCostFailureIsUnverified(t *testing.T) {
	cost := &model.ChannelPurchaseCost{
		Pricing:  model.ChannelInternalPricing{Mode: model.ChannelPricingModeTieredExpr, BillingExpr: `tier("base", p * )`},
		Verified: true,
	}
	row := expressionPurchaseCostRow(cost, map[string]any{"prompt_tokens": float64(1000)})
	assert.Equal(t, "purchase_expression_failed", row.Issue)
	assert.False(t, row.Verified, "a failed expression must strip the verified flag")
}

// TestExpressionPurchaseCostFixedRequestUnit proves a fixed request fee is
// converted exactly once. fixed(0.02) returns 0.02*1M in the engine, so the
// single /1M conversion yields 0.02 USD — not 0.02/1M.
func TestExpressionPurchaseCostFixedRequestUnit(t *testing.T) {
	cost := &model.ChannelPurchaseCost{
		Pricing:  model.ChannelInternalPricing{Mode: model.ChannelPricingModeTieredExpr, BillingExpr: `tier("request", fixed(0.02))`},
		Verified: true,
	}
	row := expressionPurchaseCostRow(cost, map[string]any{"prompt_tokens": float64(1_000_000)})
	require.Empty(t, row.Issue)
	assert.InDelta(t, 0.02, row.AmountUSD.Float64(), 1e-9,
		"fixed request fee must not be divided by token count")
}
