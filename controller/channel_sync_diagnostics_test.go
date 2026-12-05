package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// insertDiagnosticPricingRow 写入一行已落库价格，NormalizedPricing 直接给定，
// 用于复现「上游未声明官方字段，但官方金额来自参考链」的诊断口径。
func insertDiagnosticPricingRow(t *testing.T, channelID int, modelName string, official model.ChannelOfficialPricing) {
	t.Helper()
	encoded, err := common.Marshal(official)
	require.NoError(t, err)
	require.NoError(t, model.DB.Create(&model.ChannelModelPricing{
		ChannelId: channelID, Provider: "uterapi", ModelName: modelName,
		NormalizedPricing: string(encoded),
	}).Error)
}

func vendorPageOfficial(modelName string) model.ChannelOfficialPricing {
	return model.ChannelOfficialPricing{
		Currency: "USD", NormalizedCurrency: "USD", Unit: "per_1m_token",
		PriceKind: "OFFICIAL_LIST", Source: "uter-official-reference",
		SourceURL: "https://docs.anthropic.com/en/docs/about-claude/pricing",
		Reference: &model.OfficialReferenceProvenance{
			Origin: model.OfficialReferenceVendorPage, SourceID: "anthropic",
			SourceURL:       "https://docs.anthropic.com/en/docs/about-claude/pricing",
			ContentHash:     "8a1c2b3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f9",
			FetchedAt:       1730000000,
			AbsoluteAmounts: true,
		},
		ModelName: modelName,
		Tiers:     []model.ChannelPricingTier{{RangeName: "Default", Unit: "per_1m_token"}},
	}
}

// 诊断口径拆分（2026-12）：上游文档没有 official_price 字段与「官方金额的出处」
// 是两个正交事实。厂商页面参考链已落库时，official_resolution 必须报
// vendor_page，而不是沿用 official_pricing_unavailable 的误报。
func TestOfficialResolutionCheckReportsVendorPage(t *testing.T) {
	setupModelListControllerTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.ChannelModelPricing{}))
	insertDiagnosticPricingRow(t, 1438, "Claude-Basic", vendorPageOfficial("Claude-Basic"))

	check := officialResolutionCheck(1438)
	assert.Equal(t, "OK", check.Status)
	assert.Equal(t, "vendor_page", check.Code)
	assert.Equal(t, 1, check.Count)
	assert.Equal(t, 1, check.Details["vendor_page"])
	assert.Equal(t, 0, check.Details["ratio_only"])
}

// 倍率换算行不得被报成「官方价格不可用」：它有金额，只是身份是派生价。
func TestOfficialResolutionCheckSeparatesDerivedAndMissing(t *testing.T) {
	setupModelListControllerTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.ChannelModelPricing{}))
	derived := vendorPageOfficial("gpt-ratio")
	derived.PriceKind = "OFFICIAL_RATIO"
	derived.Reference = &model.OfficialReferenceProvenance{Origin: model.OfficialReferenceAggregate, SourceID: "models.dev"}
	insertDiagnosticPricingRow(t, 1439, "gpt-ratio", derived)
	insertDiagnosticPricingRow(t, 1439, "no-official", model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", PriceKind: "CHANNEL_QUOTE",
	})

	check := officialResolutionCheck(1439)
	assert.Equal(t, "THIRD_PARTY", check.Status)
	assert.Equal(t, "aggregate", check.Code, "第三方汇编出处与倍率派生分开统计")
	assert.Equal(t, 1, check.Details["aggregate"])
	assert.Equal(t, 1, check.Details["none"])

	// ratio_only 与 none 数量相等时，按可靠性顺序取 aggregate 之后的下一档；
	// 此处只剩派生与缺失，必须报 ratio_only 而不是 none。
	require.NoError(t, model.DB.Where("channel_id = ? AND model_name = ?", 1439, "no-official").
		Delete(&model.ChannelModelPricing{}).Error)
	require.NoError(t, model.DB.Where("channel_id = ? AND model_name = ?", 1439, "gpt-ratio").
		Delete(&model.ChannelModelPricing{}).Error)
	ratio := vendorPageOfficial("gpt-ratio")
	ratio.PriceKind = "OFFICIAL_RATIO"
	ratio.Reference = nil
	ratio.RatioBasis = &model.ChannelRatioBasis{}
	insertDiagnosticPricingRow(t, 1439, "gpt-ratio", ratio)

	ratioCheck := officialResolutionCheck(1439)
	assert.Equal(t, "DERIVED", ratioCheck.Status)
	assert.Equal(t, "ratio_only", ratioCheck.Code)

	empty := officialResolutionCheck(1440)
	assert.Equal(t, "NOT_CONFIGURED", empty.Status)
	assert.Equal(t, "none", empty.Code)
}
