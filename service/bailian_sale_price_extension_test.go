package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// These fixtures mirror the normalized pricing snapshots of the six Bailian
// channel rows (channel 1273) that were parked in needs_review. Only fields
// that drive the sale-price expression are reproduced; the FX-normalized USD
// amounts are the exact values stored in the database.

func money(v float64) model.Money { return model.MoneyFromFloat(v) }
func moneyPtr(v float64) *model.Money {
	m := money(v)
	return &m
}

func TestBailianSalePriceExtensionExecutableSnapshots(t *testing.T) {
	cases := []struct {
		name     string
		view     model.ChannelOfficialPricing
		wantExpr string
		contains []string
	}{
		{
			name: "wan2.6-t2i single per-image quote",
			view: model.ChannelOfficialPricing{
				Source: "https://help.aliyun.com/zh/model-studio/model-pricing", FetchedAt: 1795937127,
				Unit: "per_image", NeedsReview: true,
				ReviewReasons: []string{"no executable price can be derived"},
				Tiers: []model.ChannelPricingTier{{
					RangeName: "Default", Unit: "per_image",
				}},
				ComponentPrices: []model.ChannelPricingComponent{{
					Type: "image_standard", Unit: "per_image", USD: money(0.029985007496251877),
				}},
			},
			contains: []string{`tier("official-image"`, `u("image_count")`, "0.029985007496251877"},
		},
		{
			name: "qwen-image-3.0 two equal image quotes plus input price",
			view: model.ChannelOfficialPricing{
				Source: "https://help.aliyun.com/zh/model-studio/model-pricing", FetchedAt: 1795937127,
				Unit: "per_image", NeedsReview: true,
				ReviewReasons: []string{
					"context tier ranges could not be parsed",
					"mixed price units across tiers need manual pricing",
					"multiple price ranges",
				},
				Tiers: []model.ChannelPricingTier{
					{RangeName: "Default|1k", Unit: "per_image", InputPerMillionUSD: moneyPtr(0.0029985007496251873)},
					{RangeName: "Default|2k", Unit: "per_image", InputPerMillionUSD: moneyPtr(0.0029985007496251873)},
				},
				ComponentPrices: []model.ChannelPricingComponent{
					{Type: "image_standard", Unit: "per_image", USD: money(0.026986506746626684)},
					{Type: "image_standard", Unit: "per_image", USD: money(0.026986506746626684)},
				},
			},
			contains: []string{`u("image_count")`, `u("input_image_count")`, "0.026986506746626684", "0.0029985007496251873"},
		},
		{
			name: "qwen-image-3.0-pro two distinct image quotes",
			view: model.ChannelOfficialPricing{
				Source: "https://help.aliyun.com/zh/model-studio/model-pricing", FetchedAt: 1795937127,
				Unit: "per_image", NeedsReview: true,
				ReviewReasons: []string{
					"context tier ranges could not be parsed",
					"mixed price units across tiers need manual pricing",
					"multiple price ranges",
				},
				Tiers: []model.ChannelPricingTier{
					{RangeName: "Default|1k", Unit: "per_image", InputPerMillionUSD: moneyPtr(0.0029985007496251873)},
					{RangeName: "Default|2k", Unit: "per_image", InputPerMillionUSD: moneyPtr(0.0029985007496251873)},
				},
				ComponentPrices: []model.ChannelPricingComponent{
					{Type: "image_standard", Unit: "per_image", USD: money(0.037481259370314844)},
					{Type: "image_standard", Unit: "per_image", USD: money(0.07496251874062969)},
				},
			},
			contains: []string{`u("output_image_type")`, "0.07496251874062969", "0.037481259370314844", `u("input_image_count")`},
		},
		{
			name: "deepseek-v4-pro-0813 peak/offpeak with duplicated standard",
			view: model.ChannelOfficialPricing{
				Source: "https://help.aliyun.com/zh/model-studio/model-pricing", FetchedAt: 1795937127,
				Unit: "per_1m_token", PriceKind: "CHANNEL_QUOTE", NeedsReview: true,
				ReviewReasons: []string{"unsupported time band combination"},
				ChannelPriceTiers: []model.ChannelPricingTier{
					{RangeName: "Default", TimeBand: "peak", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(1.3493253373313343), OutputPerMillionUSD: moneyPtr(4.047976011994003)},
					{RangeName: "Default", TimeBand: "offpeak", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(0.6746626686656672), OutputPerMillionUSD: moneyPtr(2.0239880059970017)},
					{RangeName: "Default", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(1.3493253373313343), OutputPerMillionUSD: moneyPtr(4.047976011994003)},
				},
			},
			contains: []string{`hour("Asia/Shanghai")`, "1.3493253373313343", "0.6746626686656672"},
		},
		{
			name: "deepseek-v4.1-flash peak/offpeak with duplicated standard",
			view: model.ChannelOfficialPricing{
				Source: "https://help.aliyun.com/zh/model-studio/model-pricing", FetchedAt: 1795937127,
				Unit: "per_1m_token", PriceKind: "CHANNEL_QUOTE", NeedsReview: true,
				ReviewReasons: []string{"unsupported time band combination"},
				ChannelPriceTiers: []model.ChannelPricingTier{
					{RangeName: "Default", TimeBand: "peak", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(0.29985007496251875), OutputPerMillionUSD: moneyPtr(1.199400299850075)},
					{RangeName: "Default", TimeBand: "offpeak", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(0.14992503748125938), OutputPerMillionUSD: moneyPtr(0.5997001499250375)},
					{RangeName: "Default", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(0.29985007496251875), OutputPerMillionUSD: moneyPtr(1.199400299850075)},
				},
			},
			contains: []string{`hour("Asia/Shanghai")`, "0.29985007496251875", "0.14992503748125938"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			encoded := bailianInternalPricing(tc.view)
			require.NotEmpty(t, encoded, "snapshot must now yield a sale price")
			var internal model.ChannelInternalPricing
			require.NoError(t, common.UnmarshalJsonStr(encoded, &internal))
			assert.Equal(t, model.ChannelPricingModeTieredExpr, internal.Mode)
			for _, part := range tc.contains {
				assert.Contains(t, internal.BillingExpr, part)
			}
		})
	}
}

func TestBailianSalePriceExtensionStaysFailClosed(t *testing.T) {
	t.Run("deepseek-v4-pro mixed unbanded duplicate stays review-only", func(t *testing.T) {
		// v4-pro's normalized snapshot keeps only an unbanded tier that
		// duplicates the peak quote; there is no clean peak/offpeak pair, so no
		// time-band expression can be built and the row must stay fail-closed.
		view := model.ChannelOfficialPricing{
			Source:      "https://help.aliyun.com/zh/model-studio/model-pricing",
			NeedsReview: true, ReviewReasons: []string{"unsupported time band combination"},
			ChannelPriceTiers: []model.ChannelPricingTier{
				{RangeName: "Default", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(1.7991004497751124), OutputPerMillionUSD: moneyPtr(3.598200899550225)},
				{RangeName: "Default", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(1.7991004497751124), OutputPerMillionUSD: moneyPtr(3.598200899550225)},
			},
		}
		assert.Empty(t, bailianInternalPricing(view))
	})

	t.Run("three distinct image prices stay review-only", func(t *testing.T) {
		view := model.ChannelOfficialPricing{
			NeedsReview: true, ReviewReasons: []string{"multiple price ranges"},
			ComponentPrices: []model.ChannelPricingComponent{
				{Type: "image_standard", Unit: "per_image", USD: money(0.01)},
				{Type: "image_standard", Unit: "per_image", USD: money(0.02)},
				{Type: "image_standard", Unit: "per_image", USD: money(0.03)},
			},
		}
		assert.Empty(t, bailianInternalPricing(view))
	})

	t.Run("mixed component units stay review-only", func(t *testing.T) {
		view := model.ChannelOfficialPricing{
			NeedsReview: true, ReviewReasons: []string{"mixed price units across tiers need manual pricing"},
			ComponentPrices: []model.ChannelPricingComponent{
				{Type: "image_standard", Unit: "per_image", USD: money(0.02)},
				{Type: "image_standard", Unit: "per_second", USD: money(0.03)},
			},
		}
		assert.Empty(t, bailianInternalPricing(view))
	})

	t.Run("unrelated review reason blocks expression", func(t *testing.T) {
		view := model.ChannelOfficialPricing{
			NeedsReview: true, ReviewReasons: []string{"catalog lists no price"},
			ComponentPrices: []model.ChannelPricingComponent{
				{Type: "image_standard", Unit: "per_image", USD: money(0.02)},
			},
		}
		assert.Empty(t, bailianInternalPricing(view))
	})
}

func TestBailianDeepSeekV4ProStandardPricing(t *testing.T) {
	view := model.ChannelOfficialPricing{
		Source: "https://help.aliyun.com/zh/model-studio/model-pricing", FetchedAt: 1795937127,
		Unit: "per_1m_token", PriceKind: "CHANNEL_QUOTE", NeedsReview: true,
		ReviewReasons: []string{"unsupported time band combination"},
		ChannelPriceTiers: []model.ChannelPricingTier{
			{RangeName: "Default", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(1.7991004497751124), OutputPerMillionUSD: moneyPtr(3.598200899550225)},
			{RangeName: "Default", TimeBand: "peak", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(1.3493253373313343), OutputPerMillionUSD: moneyPtr(4.047976011994003)},
			{RangeName: "Default", TimeBand: "offpeak", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(0.6746626686656672), OutputPerMillionUSD: moneyPtr(2.0239880059970017)},
		},
	}

	t.Run("exact model uses only the standard tier", func(t *testing.T) {
		encoded := bailianDeepSeekV4ProStandardPricing("deepseek-v4-pro", view)
		require.NotEmpty(t, encoded)
		var internal model.ChannelInternalPricing
		require.NoError(t, common.UnmarshalJsonStr(encoded, &internal))
		assert.Equal(t, model.ChannelPricingModePerMillionTokens, internal.Mode)
		require.NotNil(t, internal.InputUSDPerMillion)
		require.NotNil(t, internal.OutputUSDPerMillion)
		assert.Equal(t, "1.7991004497751124", formatExprNumber(*internal.InputUSDPerMillion))
		assert.Equal(t, "3.598200899550225", formatExprNumber(*internal.OutputUSDPerMillion))
		assert.NotContains(t, encoded, "hour", "no peak/offpeak schedule for this model id")
	})

	t.Run("case-insensitive and trimmed model name", func(t *testing.T) {
		assert.NotEmpty(t, bailianDeepSeekV4ProStandardPricing("  DeepSeek-V4-Pro ", view))
	})

	t.Run("other models stay fail-closed", func(t *testing.T) {
		assert.Empty(t, bailianDeepSeekV4ProStandardPricing("deepseek-v4-pro-0813", view))
		assert.Empty(t, bailianDeepSeekV4ProStandardPricing("deepseek-v4.1-flash", view))
	})

	t.Run("missing or incomplete standard tier stays fail-closed", func(t *testing.T) {
		noStandard := view
		noStandard.ChannelPriceTiers = view.ChannelPriceTiers[1:]
		assert.Empty(t, bailianDeepSeekV4ProStandardPricing("deepseek-v4-pro", noStandard))

		noOutput := view
		noOutput.ChannelPriceTiers = []model.ChannelPricingTier{{
			RangeName: "Default", Unit: "per_1m_tokens", InputPerMillionUSD: moneyPtr(1.8),
		}}
		assert.Empty(t, bailianDeepSeekV4ProStandardPricing("deepseek-v4-pro", noOutput))
	})
}
