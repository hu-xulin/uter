package service

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// TestBailianPricingIdentityCommitsAreIdSpaceAware 固定根因：Bailian 的两处
// 价格版本身份校验曾用 tx.First 直接查 relay channels，settings 页渠道
// （>=ChannelSettingIDBase）会 record not found，导致版本提交整体回滚。
// 两处都必须走 id-space-aware 的事务内 helper。
func TestBailianPricingIdentityCommitsAreIdSpaceAware(t *testing.T) {
	src, err := os.ReadFile("bailian_upstream_task.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	count := strings.Count(string(src), "model.GetChannelByIDForPricingInTx(tx, channel.Id, true)")
	require.GreaterOrEqual(t, count, 2,
		"both Bailian identityCommit closures must resolve the channel by id space")
	require.NotContains(t, string(src), `tx.First(&live, "id = ?", channel.Id)`,
		"relay-only lookup would break settings-channel price commits")
}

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
