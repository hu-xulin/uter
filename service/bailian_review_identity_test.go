package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func TestBailianSeenChannelModelsIncludesDeclaredTaskPluginModels(t *testing.T) {
	catalog := &BailianCatalog{}

	seen := BailianSeenChannelModels(catalog, []string{
		"qwen-image",
		"qwen-image-edit-max-2026-01-16",
		"unknown-model",
	})

	assert.Equal(t, []string{"qwen-image", "qwen-image-edit-max-2026-01-16"}, seen,
		"plugin-declared models are observed identities even without a catalog price")
}

func TestAutomaticVersionReviewRowPassesStructuralGatesWithoutSalePrice(t *testing.T) {
	view := model.ChannelOfficialPricing{
		Currency:      "USD",
		PriceKind:     "CHANNEL_QUOTE",
		NeedsReview:   true,
		ReviewReasons: []string{"catalog lists no price"},
	}
	normalized, err := common.Marshal(view)
	require.NoError(t, err)
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId:         93,
		Provider:          UterBailianProviderID,
		ModelProvider:     "aliyun-bailian",
		ModelName:         "qwen-image",
		Currency:          "USD",
		NormalizedPricing: string(normalized),
		Source:            "bailian-catalog",
		FetchedAt:         1,
	}}

	checks := buildAutomaticVersionChecks(records, map[string]bool{"qwen-image": true})

	assert.True(t, automaticVersionCheckByName(checks, "official_price").Passed,
		"a review marker is a parsed non-billable contract, not an invented price")
	assert.True(t, automaticVersionCheckByName(checks, "upstream_discount").Passed)
	assert.True(t, automaticVersionCheckByName(checks, "channel_price").Passed)
	assert.True(t, automaticVersionCheckByName(checks, "billing_expr").Passed)
	assert.True(t, automaticVersionCheckByName(checks, "price_identity").Passed)
}
