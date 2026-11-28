package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func needsReviewRow(t *testing.T, channelID int, name string, view model.ChannelOfficialPricing) model.ChannelOfficialPricingRecord {
	t.Helper()
	encoded, err := common.Marshal(view)
	require.NoError(t, err)
	return model.ChannelOfficialPricingRecord{
		ChannelId: channelID, Provider: "bailian", ModelName: name,
		NormalizedPricing: string(encoded), Source: "test",
	}
}

func TestInspectNeedsReviewPricingClassifiesRowsWithoutWriting(t *testing.T) {
	setupBatchPricingDB(t)

	input, output := 3.0, 6.0
	tier := model.ChannelPricingTier{
		InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
	}
	rows := []model.ChannelOfficialPricingRecord{
		needsReviewRow(t, 42, "tiered-model", model.ChannelOfficialPricing{
			Tiers:        []model.ChannelPricingTier{tier, tier},
			ChannelPrice: &tier,
			NeedsReview:  true, ReviewReasons: []string{"multiple tiers"},
		}),
		needsReviewRow(t, 42, "no-channel-price", model.ChannelOfficialPricing{
			Tiers:       []model.ChannelPricingTier{tier},
			NeedsReview: true, ReviewReasons: []string{"official only"},
		}),
	}
	_, err := model.UpsertChannelOfficialPricing(rows)
	require.NoError(t, err)

	inspection, err := InspectNeedsReviewPricing(42)
	require.NoError(t, err)
	require.Equal(t, 2, inspection.NeedsReview)
	require.Empty(t, inspection.Remediable, "unknown/tiered reasons must never be auto-remediated")
	require.Len(t, inspection.Manual, 2)
	classifications := map[string]string{}
	for _, row := range inspection.Manual {
		classifications[row.ModelName] = row.Classification
	}
	require.Equal(t, needsReviewClassTiered, classifications["tiered-model"])
	require.Equal(t, needsReviewClassNoChannel, classifications["no-channel-price"])
}

func TestInspectNeedsReviewPricingRequiresChannel(t *testing.T) {
	_, err := InspectNeedsReviewPricing(0)
	require.Error(t, err)
}

func TestInspectNeedsReviewPricingReportsActionableCategories(t *testing.T) {
	setupBatchPricingDB(t)

	input, output := 3.0, 6.0
	tier := model.ChannelPricingTier{
		InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
		OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
		Unit:                "per_1m_tokens", RawPriceTypes: []string{"input_token", "output_token"},
	}
	namedTier := tier
	namedTier.RangeName = "Default"
	rows := []model.ChannelOfficialPricingRecord{
		needsReviewRow(t, 52, "no-catalog-price", model.ChannelOfficialPricing{
			NeedsReview: true, ReviewReasons: []string{"catalog lists no price"},
		}),
		needsReviewRow(t, 52, "no-executable", model.ChannelOfficialPricing{
			NeedsReview: true, ReviewReasons: []string{"no executable price can be derived"},
			Tiers: []model.ChannelPricingTier{{Unit: "per_image", RawPriceTypes: []string{"image_standard"}}},
		}),
		needsReviewRow(t, 52, "audio-task", model.ChannelOfficialPricing{
			NeedsReview: true, ReviewReasons: []string{"duration-based audio requires task billing"},
			Tiers: []model.ChannelPricingTier{tier},
		}),
		needsReviewRow(t, 52, "unsupported-unit", model.ChannelOfficialPricing{
			NeedsReview: true, ReviewReasons: []string{"unsupported price unit: 元"},
			Tiers: []model.ChannelPricingTier{{Unit: "元", InputPerMillionUSD: tier.InputPerMillionUSD}},
		}),
		needsReviewRow(t, 52, "ambiguous-output", model.ChannelOfficialPricing{
			NeedsReview: true, ReviewReasons: []string{"multiple output token prices"},
			Tiers: []model.ChannelPricingTier{namedTier},
		}),
	}
	_, err := model.UpsertChannelOfficialPricing(rows)
	require.NoError(t, err)

	inspection, err := InspectNeedsReviewPricing(52)
	require.NoError(t, err)
	require.Equal(t, 5, inspection.NeedsReview)
	require.Empty(t, inspection.Remediable)
	classifications := map[string]NeedsReviewRow{}
	for _, row := range inspection.Manual {
		classifications[row.ModelName] = row
	}
	require.Equal(t, needsReviewClassNoOfficial, classifications["no-catalog-price"].Classification)
	require.Equal(t, needsReviewClassNoExecutable, classifications["no-executable"].Classification)
	require.Equal(t, needsReviewClassTaskBilling, classifications["audio-task"].Classification)
	require.Equal(t, needsReviewClassUnsupported, classifications["unsupported-unit"].Classification)
	require.Equal(t, needsReviewClassAmbiguous, classifications["ambiguous-output"].Classification)
	require.Equal(t, []string{"no_official_price"}, classifications["no-catalog-price"].ReasonCategories)
	require.Equal(t, []string{"input_token", "output_token"}, classifications["ambiguous-output"].RawPriceTypes)
	require.Contains(t, classifications["ambiguous-output"].RecommendedAction, "manually")
	for classification, count := range inspection.Summary {
		require.Equal(t, 1, count, classification)
	}
}
