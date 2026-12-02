package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
)

// Regression: Bailian's fixed-multiplier rows are stored as tiered_table. The
// plaza loader used to drop that internal mode in its default branch, so the
// card had no channel price and fell back to the placeholder model_ratio 37.5
// ($75/M) with a bogus x400+ markup badge. The card must show the first
// (lowest) configured tier while billing keeps using the full table.
func TestPricingTieredTableUsesFirstTierDisplayPrice(t *testing.T) {
	resetPricingEndpointTestTables(t)
	require.NoError(t, DB.AutoMigrate(&ChannelModelPricing{}))

	require.NoError(t, DB.Create(&Channel{
		Id: 1403, Type: 17, Key: "key-1403",
		Status: common.ChannelStatusEnabled,
		Name:   "优特-百炼",
	}).Error)
	insertPricingEndpointAbility(t, 1403, "qwen3.5-plus-2026-02-15")

	encoded, err := common.Marshal(ChannelInternalPricing{
		Mode: ChannelPricingModeTieredTable,
		Tiers: []ChannelInternalPricingTier{
			{
				RangeName:           "0<Token≤128K",
				MaxInputTokens:      131072,
				InputUSDPerMillion:  MoneyFromFloatPtr(float64Ptr(0.095952024)),
				OutputUSDPerMillion: MoneyFromFloatPtr(float64Ptr(0.5757121439)),
				Unit:                "per_1m_token",
			},
			{
				RangeName:           "128K<Token≤256K",
				MinInputTokens:      131072,
				MaxInputTokens:      262144,
				InputUSDPerMillion:  MoneyFromFloatPtr(float64Ptr(0.23988006)),
				OutputUSDPerMillion: MoneyFromFloatPtr(float64Ptr(1.4392803598)),
				Unit:                "per_1m_token",
			},
		},
		Note:   "官方阶梯价 × 0.8（固定倍率）",
		Source: "manual",
	})
	require.NoError(t, err)
	normalized := `{"currency":"CNY","normalized_currency":"USD","unit":"per_1m_token","tiers":[{"range_name":"0<Token≤128K","max_input_tokens":131072,"input_per_million_usd":0.11976047904191618,"output_per_million_usd":0.718562874251497,"unit":"per_1m_tokens"}]}`
	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId:         1403,
		Provider:          "qwen",
		ModelName:         "qwen3.5-plus-2026-02-15",
		InternalPricing:   string(encoded),
		NormalizedPricing: normalized,
		PricingStatus:     ChannelPricingStatusConfigured,
	}).Error)

	InvalidatePricingCache()
	var pricing Pricing
	for _, item := range GetPricing() {
		if item.ModelName == "qwen3.5-plus-2026-02-15" {
			pricing = item
			break
		}
	}

	entry, ok := pricing.ChannelPrices["优特-百炼"]
	require.True(t, ok, "tiered_table row must reach the channel price view")
	assert.InDelta(t, 0.095952024/2, entry.ModelRatio, 1e-9)
	assert.InDelta(t, 6, entry.CompletionRatio, 1e-7)
	assert.InDelta(t, 0.11976047904191618/2, entry.OfficialModelRatio, 1e-9)

	// The top-level card must use the configured channel price, never the
	// placeholder 37.5 ratio that produced the $75/M display.
	assert.NotEqual(t, 37.5, pricing.ModelRatio)
	assert.InDelta(t, 0.095952024/2, pricing.ModelRatio, 1e-9)
}
