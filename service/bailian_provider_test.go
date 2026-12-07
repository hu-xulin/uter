package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	"github.com/uter-ai/uter/setting/operation_setting"
	"gorm.io/gorm"
)

// 百炼帮助页价格按模型归属落到官方价或渠道价；多数价格解析测试只关心
// 实际价格层，不关心它属于哪一层。
func bailianTestTiers(view model.ChannelOfficialPricing) []model.ChannelPricingTier {
	if len(view.Tiers) > 0 {
		return view.Tiers
	}
	return view.ChannelPriceTiers
}

func TestIsBailianConsoleURL(t *testing.T) {
	require.True(t, IsBailianConsoleURL("https://bailian.console.aliyun.com/cn-beijing/model/market"))
	require.True(t, IsBailianConsoleURL("https://bailian.console.aliyun.com/ap-southeast-1/model/market"))
	require.True(t, IsBailianConsoleURL("bailian.console.aliyun.com"))
	require.False(t, IsBailianConsoleURL("https://ws-1.cn-beijing.maas.aliyuncs.com"))
	require.False(t, IsBailianConsoleURL("https://dashscope.aliyuncs.com"))
	require.False(t, IsBailianConsoleURL(""))
}

func TestBailianWorkspaceHosts(t *testing.T) {
	cases := []struct {
		region BailianRegion
		suffix string
	}{
		{BailianRegionBeijing, "cn-beijing.maas.aliyuncs.com"},
		{BailianRegionSingapore, "ap-southeast-1.maas.aliyuncs.com"},
		{BailianRegionHongKong, "cn-hongkong.maas.aliyuncs.com"},
		{BailianRegionGermany, "eu-central-1.maas.aliyuncs.com"},
		{BailianRegionJapan, "ap-northeast-1.maas.aliyuncs.com"},
		// Official 2026-11-30 region table: US also has a workspace-scoped host.
		{BailianRegionUS, "us-east-1.maas.aliyuncs.com"},
	}
	for _, tc := range cases {
		base, err := BailianWorkspaceBaseURL(tc.region, "ws-test")
		require.NoError(t, err)
		assert.Equal(t, "https://ws-test."+tc.suffix, base)
		workspace, region, ok := ParseBailianWorkspace(base)
		assert.True(t, ok)
		assert.Equal(t, "ws-test", workspace)
		assert.Equal(t, tc.region, region)
	}
	// The legacy workspace-free DashScope host is recognised (US) but never
	// generated: official docs publish the workspace-scoped host for US too.
	var err error
	legacyWorkspace, legacyRegion, ok := ParseBailianWorkspace("https://dashscope-us.aliyuncs.com")
	assert.True(t, ok)
	assert.Empty(t, legacyWorkspace)
	assert.Equal(t, BailianRegionUS, legacyRegion)
	// Hong Kong's DashScope host must map to HK, never to Beijing.
	hkWorkspace, hkRegion, ok := ParseBailianWorkspace("https://cn-hongkong.dashscope.aliyuncs.com")
	assert.True(t, ok)
	assert.Empty(t, hkWorkspace)
	assert.Equal(t, BailianRegionHongKong, hkRegion)
	_, err = BailianWorkspaceBaseURL(BailianRegionUS, "ws/evil")
	require.Error(t, err)
	_, err = BailianWorkspaceBaseURL(BailianRegionBeijing, "")
	require.Error(t, err)
	_, err = BailianWorkspaceBaseURL(BailianRegionBeijing, "ws/evil")
	require.Error(t, err)
	// Unknown regions must stay unspecified rather than defaulting to Beijing.
	assert.Equal(t, BailianRegionUnspecified, BailianRegionOf("https://ws-test.xx-fake.maas.aliyuncs.com"))
}

func TestBailianPriceNormalization(t *testing.T) {
	catalog := &BailianCatalog{
		Region:    BailianRegionBeijing,
		FetchedAt: time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC),
		Models: []BailianModel{{
			Model:             "qwen4-max",
			Provider:          "qwen",
			InferenceProvider: "aliyun-bailian",
			Prices: []BailianPriceRange{
				{RangeName: "Default", Prices: []BailianPrice{
					{Type: "input_token", Price: "10", PriceUnit: "每百万tokens", PriceName: "输入", TimeBand: "standard"},
					{Type: "output_token", Price: "30", PriceUnit: "每百万tokens", PriceName: "输出", TimeBand: "standard"},
					{Type: "input_token_cache", Price: "0.5", PriceUnit: "每百万tokens", PriceName: "缓存命中", TimeBand: "standard"},
				}},
				{RangeName: "0-32K", Prices: []BailianPrice{
					{Type: "input_token", Price: "12.5", PriceUnit: "每百万tokens", TimeBand: "peak"},
					{Type: "output_token", Price: "not-a-number", PriceUnit: "每百万tokens"},
				}},
				{RangeName: "image", Prices: []BailianPrice{
					{Type: "image_output", Price: "0.2", PriceUnit: "每张"},
				}},
			},
		}},
	}
	prices := NormalizeBailianPrices(catalog)
	require.Len(t, prices, 6)
	assert.Equal(t, "CNY", prices[0].Currency)
	assert.True(t, prices[0].CurrencyInferred)
	assert.Equal(t, "per_1m_tokens", prices[0].Unit)
	assert.Equal(t, 10.0, prices[0].PriceValue)
	assert.Equal(t, "0-32K", prices[3].RangeName)
	assert.Equal(t, "peak", prices[3].TimeBand)
	assert.Equal(t, 0.0, prices[4].PriceValue, "unparsable numbers keep raw and report 0")
	assert.Equal(t, "not-a-number", prices[4].Price)
	assert.Equal(t, "per_image", prices[5].Unit)
	assert.Equal(t, "bailian-channel", prices[0].Source)
}

func TestBailianMetadataMapping(t *testing.T) {
	item := BailianModel{
		Model:       "qwen4-max",
		Name:        "Qwen4-Max",
		Description: "旗舰多模态模型",
		Provider:    "qwen",
		Capabilities: []string{
			"TG", "Reasoning", "VU",
		},
		Features:      []string{"function-calling", "web-search", "cache"},
		PublishedTime: "2026-11-16 10:00:00",
		InferenceMetadata: map[string]any{
			"request_modality":  []any{"Text", "Image", "Video"},
			"response_modality": []any{"Text"},
		},
		ModelInfo: map[string]any{
			"context_window":    float64(1000000),
			"max_output_tokens": float64(131072),
		},
	}
	values := BailianMetadata(item)
	assert.Equal(t, "旗舰多模态模型", values.Description)
	assert.Equal(t, "Qwen", values.Vendor)
	assert.Equal(t, 1000000, values.ContextLength)
	assert.Equal(t, 131072, values.MaxOutputTokens)
	assert.Equal(t, "2026-11-16", values.ReleaseDate)
	assert.Equal(t, "image,text,video", values.InputModalities)
	assert.Equal(t, "text", values.OutputModalities)
	assert.Equal(t, model.NameRuleExact, values.NameRule)
	assert.Contains(t, values.Tags, "Reasoning")
}

func TestApplyBailianCatalogKeepsManualFieldsAndChannelScope(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Model{}, &model.Vendor{}, &model.Option{}, &model.VendorMergeRule{}, &model.Ability{}, &model.Channel{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	manualDescription := "手工维护的描述"
	local := model.Model{
		ModelName:   "qwen4-max",
		Description: manualDescription,
		VendorID:    0,
		Status:      1,
		NameRule:    model.NameRuleExact,
	}
	require.NoError(t, db.Create(&local).Error)

	catalog := &BailianCatalog{
		Region: BailianRegionBeijing,
		Models: []BailianModel{
			{
				Model: "qwen4-max", Provider: "qwen", Description: "官方描述",
				InferenceMetadata: map[string]any{"request_modality": []any{"Text"}},
				ModelInfo:         map[string]any{"context_window": float64(1000000)},
			},
			{
				Model: "catalog-only", Provider: "qwen", Description: "目录独有",
				InferenceMetadata: map[string]any{"request_modality": []any{"Text"}},
			},
		},
	}
	result, err := ApplyBailianCatalog(catalog, []string{"qwen4-max"})
	require.NoError(t, err)
	assert.Equal(t, 1, result.MatchedModels)
	assert.Equal(t, 2, result.CatalogModels)

	var stored model.Model
	require.NoError(t, db.Where("model_name = ?", "qwen4-max").First(&stored).Error)
	assert.Equal(t, manualDescription, stored.Description, "manual description must not be overwritten")
	assert.Equal(t, 1000000, stored.ContextLength, "blank specs are filled")

	var catalogOnly int64
	require.NoError(t, db.Model(&model.Model{}).Where("model_name = ?", "catalog-only").Count(&catalogOnly).Error)
	assert.Zero(t, catalogOnly, "catalog-only models must not be added to the channel")

	second, err := ApplyBailianCatalog(catalog, []string{"qwen4-max"})
	require.NoError(t, err)
	require.NotNil(t, second.Metadata)
	assert.Zero(t, len(second.Metadata.CreatedModels), "repeat apply must not create models")
	assert.Zero(t, len(second.Metadata.UpdatedModels), "repeat apply must be idempotent")
}

func TestApplyBailianCatalogCountsAliasesWithStatusPanel(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Model{}, &model.Vendor{}, &model.Option{}, &model.VendorMergeRule{}, &model.Ability{}, &model.Channel{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })

	catalog := &BailianCatalog{
		Region: BailianRegionBeijing,
		Models: []BailianModel{{
			Model: "qwen-max", Provider: "qwen", Description: "官方描述",
			InferenceMetadata: map[string]any{"request_modality": []any{"Text"}},
		}},
	}
	channelModels := []string{"cmaas-qwen-max", "missing-model"}

	result, err := ApplyBailianCatalog(catalog, channelModels)
	require.NoError(t, err)
	assert.Equal(t, 1, result.MatchedModels, "wrapped alias must count as matched")
	assert.Equal(t, []string{"missing-model"}, result.UnmatchedModels)
	assert.Equal(
		t,
		BailianSeenChannelModels(catalog, channelModels),
		[]string{"cmaas-qwen-max"},
		"status panel and apply step must use one matcher",
	)
}

func TestBailianPricingRecordsStayChannelScoped(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.3
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	catalog := &BailianCatalog{
		ChannelID:                5,
		Region:                   BailianRegionBeijing,
		FetchedAt:                time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC),
		OfficialPricingSourceURL: "https://help.aliyun.com/zh/model-studio/getting-started/models",
		OfficialPricingHash:      "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Models: []BailianModel{
			{
				Model: "qwen-plus", Provider: "qwen", InferenceProvider: "aliyun-bailian",
				Prices: []BailianPriceRange{{
					RangeName: "Default",
					Prices: []BailianPrice{
						{Type: "input_token", Price: "10", PriceUnit: "每百万tokens", TimeBand: "standard"},
						{Type: "output_token", Price: "30", PriceUnit: "每百万tokens", TimeBand: "standard"},
					},
				}},
			},
			{
				Model: "not-served", Provider: "qwen", InferenceProvider: "aliyun-bailian",
			},
		},
	}
	records := BailianPricingRecords(catalog, []string{"qwen-plus"})
	require.Len(t, records, 1)
	assert.Equal(t, 5, records[0].ChannelId)
	assert.Equal(t, UterBailianProviderID, records[0].Provider)
	assert.Equal(t, "qwen", records[0].ModelProvider)
	assert.Equal(t, "https://help.aliyun.com/zh/model-studio/getting-started/models", records[0].SourceURL)
	assert.Equal(t, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", records[0].SourceDocumentHash)
	assert.Contains(t, records[0].OfficialPricing, "qwen-plus")
	assert.Empty(t, records[0].InternalPricing, "official sync must not create a sale price")

	var normalized model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &normalized))
	require.NotEmpty(t, normalized.Tiers, "Alibaba-owned qwen models publish the vendor list price")
	require.NotEmpty(t, normalized.ChannelPriceTiers, "Bailian is also the channel for Alibaba-owned models")
	require.NotNil(t, normalized.ChannelPrice)
	require.Len(t, bailianTestTiers(normalized), 1)
	require.NotNil(t, bailianTestTiers(normalized)[0].InputPerMillionUSD)
	require.NotNil(t, bailianTestTiers(normalized)[0].OutputPerMillionUSD)
	assert.InDelta(t, 10.0/7.3, bailianTestTiers(normalized)[0].InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 30.0/7.3, bailianTestTiers(normalized)[0].OutputPerMillionUSD.Float64(), 1e-9)
	assert.False(t, normalized.NeedsReview)
}

func TestBailianPricingEvidenceUsesFetchedMarkdownURLForHTMLDisplayRows(t *testing.T) {
	catalog := &BailianCatalog{
		OfficialPricingSourceURL: bailianOfficialPricingMarkdownURLForTest,
		OfficialPricingHash:      strings.Repeat("d", 64),
	}
	item := BailianModel{Prices: []BailianPriceRange{{Prices: []BailianPrice{{
		Type: "input_token", Price: "2", PriceUnit: "每百万tokens",
		Source: bailianOfficialPricingPageURL,
	}}}}}
	sourceURL, sourceHash := bailianPricingEvidenceSource(catalog, item)
	assert.Equal(t, bailianOfficialPricingMarkdownURLForTest, sourceURL)
	assert.Equal(t, strings.Repeat("d", 64), sourceHash,
		"the hash belongs to the Markdown representation actually fetched and parsed")
}

func TestBailianPricingRecordsDoNotReuseAggregateHashForHappyHorseSource(t *testing.T) {
	catalog := &BailianCatalog{
		ChannelID: 8, Region: BailianRegionBeijing,
		FetchedAt:                time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		OfficialPricingSourceURL: "https://help.aliyun.com/zh/model-studio/model-pricing",
		OfficialPricingHash:      strings.Repeat("a", 64),
		Models: []BailianModel{{
			// Keep the HappyHorse vendor page, but give the row a third-party
			// supplier identity: this test locks the rule that a separate page
			// quote cannot be promoted even when the alias looks familiar.
			Model: "happyhorse-1.1-t2v", Provider: "deepseek",
			Prices: []BailianPriceRange{{RangeName: "Default", Prices: []BailianPrice{{
				Type: "video_ratio_720p", Price: "0.123769", PriceUnit: "每秒",
				Currency: "USD", Source: happyhorseOfficialRateSource,
			}}}},
		}},
	}
	records := BailianPricingRecords(catalog, []string{"happyhorse-1.1-t2v"})
	require.Len(t, records, 1)
	assert.Equal(t, happyhorseOfficialRateSource, records[0].SourceURL)
	assert.Empty(t, records[0].SourceDocumentHash,
		"the aggregate model-pricing page hash must not attest a separate HappyHorse model-info page")
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &view))
	assert.Equal(t, "CHANNEL_QUOTE", view.PriceKind,
		"a separate vendor-page quote without Alibaba-owned identity must remain a channel quote")
	assert.Empty(t, view.Evidence, "a channel quote must not be promoted into official-price evidence")
	require.Len(t, view.ChannelPriceTiers, 1)
	assert.Equal(t, "per_second", view.ChannelPriceTiers[0].Unit)
	// Resolution-aware video prices are executable components selected by the
	// task plugin; they are not flattened into a single flat PerUnitUSD tier.
	require.Len(t, view.ComponentPrices, 1)
	assert.Equal(t, "video_ratio_720p", view.ComponentPrices[0].Type)
	assert.Equal(t, "per_second", view.ComponentPrices[0].Unit)
	assert.InDelta(t, 0.123769, view.ComponentPrices[0].USD.Float64(), 1e-9)
	assert.Equal(t, happyhorseOfficialRateSource, records[0].SourceURL)
}

func TestBailianPricingRecordsPreserveTiersAndRanges(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.3
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	catalog := &BailianCatalog{
		ChannelID: 6,
		Region:    BailianRegionBeijing,
		FetchedAt: time.Now(),
		Models: []BailianModel{{
			Model: "qwen-tiered", Provider: "qwen", InferenceProvider: "aliyun-bailian",
			Prices: []BailianPriceRange{
				{RangeName: "0-32K", Prices: []BailianPrice{
					{Type: "input_token", Price: "10", PriceUnit: "每百万tokens"},
					{Type: "output_token", Price: "30", PriceUnit: "每百万tokens"},
				}},
				{RangeName: "32K-128K", Prices: []BailianPrice{
					{Type: "input_token", Price: "20", PriceUnit: "每百万tokens"},
					{Type: "output_token", Price: "60", PriceUnit: "每百万tokens"},
				}},
			},
		}},
	}
	records := BailianPricingRecords(catalog, []string{"qwen-tiered"})
	require.Len(t, records, 1)
	var normalized model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &normalized))
	require.NotEmpty(t, normalized.Tiers)
	require.Len(t, normalized.ChannelPriceTiers, len(normalized.Tiers))
	require.NotNil(t, normalized.ChannelPrice)
	require.Len(t, bailianTestTiers(normalized), 2)
	// Token tiers are fully representable by one tiered expression.
	assert.False(t, normalized.NeedsReview, normalized.ReviewReasons)
	assert.Equal(t, int64(0), bailianTestTiers(normalized)[0].MinInputTokens)
	assert.Equal(t, int64(32*1024), bailianTestTiers(normalized)[0].MaxInputTokens)
	assert.Equal(t, int64(32*1024), bailianTestTiers(normalized)[1].MinInputTokens)
	assert.Equal(t, int64(128*1024), bailianTestTiers(normalized)[1].MaxInputTokens)
}

func TestBailianCombinedAndPageUnitPricesBecomeExecutable(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.3
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	price := func(priceType, unit string) []BailianPriceRange {
		return []BailianPriceRange{{
			RangeName: "Default",
			Prices:    []BailianPrice{{Type: priceType, Price: "7.3", PriceUnit: unit, TimeBand: "standard"}},
		}}
	}
	catalog := &BailianCatalog{
		ChannelID: 17,
		Region:    BailianRegionBeijing,
		FetchedAt: time.Now(),
		Models: []BailianModel{
			{Model: "combined-token", Prices: price("combined_input_output", "每百万tokens")},
			{Model: "page-token", Prices: price("page_unit_price", "每千tokens")},
			{Model: "page-call", Prices: price("page_unit_price", "每次")},
		},
	}
	names := []string{"combined-token", "page-token", "page-call"}
	records := BailianPricingRecords(catalog, names)
	require.Len(t, records, 3)

	for index, name := range names {
		var normalized model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(records[index].NormalizedPricing, &normalized))
		require.False(t, normalized.NeedsReview, "%s stayed review-only: %v", name, normalized.ReviewReasons)
	}

	var combined model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &combined))
	require.NotNil(t, bailianTestTiers(combined)[0].InputPerMillionUSD)
	require.NotNil(t, bailianTestTiers(combined)[0].OutputPerMillionUSD)
	assert.InDelta(t, 1, bailianTestTiers(combined)[0].InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 1, bailianTestTiers(combined)[0].OutputPerMillionUSD.Float64(), 1e-9)

	// 7.3 CNY per 1k tokens is 1 USD per 1k tokens, i.e. 1000 USD per 1M.
	// The parser must keep the per-thousand unit so this scaling actually runs
	// instead of leaving a unitless CNY amount.
	var pageToken model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[1].NormalizedPricing, &pageToken))
	require.NotNil(t, bailianTestTiers(pageToken)[0].InputPerMillionUSD)
	assert.InDelta(t, 1000, bailianTestTiers(pageToken)[0].InputPerMillionUSD.Float64(), 1e-9)

	var pageCall model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[2].NormalizedPricing, &pageCall))
	require.NotNil(t, bailianTestTiers(pageCall)[0].PerUnitUSD)
	assert.Equal(t, "per_call", bailianTestTiers(pageCall)[0].Unit)
}

func TestBailianTTSUnitsBecomeExecutablePrices(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.3
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	price := func(unit string) []BailianPriceRange {
		return []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{{
				Type: "cosy_tts_number", Price: "7.3", PriceUnit: unit, TimeBand: "standard",
			}},
		}}
	}
	catalog := &BailianCatalog{
		ChannelID: 7,
		Region:    BailianRegionBeijing,
		FetchedAt: time.Now(),
		Models: []BailianModel{
			{Model: "tts-per-10k-chars", Prices: price("每万字符")},
			{Model: "tts-per-call", Prices: price("每次")},
		},
	}
	records := BailianPricingRecords(catalog, []string{"tts-per-10k-chars", "tts-per-call"})
	require.Len(t, records, 2)

	var chars model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &chars))
	require.Len(t, bailianTestTiers(chars), 1)
	require.NotNil(t, bailianTestTiers(chars)[0].InputPerMillionUSD)
	assert.InDelta(t, 100, bailianTestTiers(chars)[0].InputPerMillionUSD.Float64(), 1e-9, "one character bills as one token, so 1 USD per 10k chars is 100 USD per 1M")
	assert.Equal(t, "per_1m_tokens", bailianTestTiers(chars)[0].Unit)
	assert.False(t, chars.NeedsReview)

	var call model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[1].NormalizedPricing, &call))
	require.Len(t, bailianTestTiers(call), 1)
	require.NotNil(t, bailianTestTiers(call)[0].PerUnitUSD)
	assert.InDelta(t, 1, bailianTestTiers(call)[0].PerUnitUSD.Float64(), 1e-9)
	assert.Equal(t, "per_call", bailianTestTiers(call)[0].Unit)
	assert.False(t, call.NeedsReview)

	internal := bailianInternalPricing(chars)
	require.NotEmpty(t, internal)
	assert.Contains(t, internal, `"mode":"per_1m_token"`)
	internal = bailianInternalPricing(call)
	require.NotEmpty(t, internal)
	assert.Contains(t, internal, `"mode":"per_call"`)
}

func TestBailianMultimodalPrimaryTokenPrice(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	omni := BailianModel{Model: "omni-flash", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "text_input_token", Price: "1.8", PriceUnit: "每百万tokens"},
			{Type: "audio_input_token", Price: "15.8", PriceUnit: "每百万tokens"},
			{Type: "vision_input_token", Price: "3.3", PriceUnit: "每百万tokens"},
			{Type: "purein_text_output_token", Price: "6.9", PriceUnit: "每百万tokens"},
			{Type: "multi_output_token", Price: "62.6", PriceUnit: "每百万tokens"},
			{Type: "thinking_text_input_token", Price: "1.8", PriceUnit: "每百万tokens"},
		},
	}}}
	normalized := bailianOfficialPricing(omni, BailianRegionBeijing, 1, 100)
	require.Len(t, bailianTestTiers(normalized), 1)
	tier := bailianTestTiers(normalized)[0]
	require.NotNil(t, tier.InputPerMillionUSD)
	require.NotNil(t, tier.OutputPerMillionUSD)
	require.NotNil(t, tier.AudioInputPerMillionUSD)
	require.NotNil(t, tier.AudioOutputPerMillionUSD)
	assert.InDelta(t, 1.8, tier.InputPerMillionUSD.Float64(), 1e-9, "text input stays the primary input price")
	assert.InDelta(t, 6.9, tier.OutputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 15.8, tier.AudioInputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 62.6, tier.AudioOutputPerMillionUSD.Float64(), 1e-9)
	assert.NotContains(t, normalized.ReviewReasons, "multiple input token prices")
	require.NotNil(t, tier.ImageInputPerMillionUSD)
	assert.InDelta(t, 3.3, tier.ImageInputPerMillionUSD.Float64(), 1e-9)
	internal := bailianInternalPricing(normalized)
	require.NotEmpty(t, internal)
	var pricing model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Contains(t, pricing.BillingExpr, "img * 3.3")
	assert.Contains(t, pricing.BillingExpr, "ai * 15.8")

	sameVision := BailianModel{Model: "omni-same", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "text_input_token", Price: "1.8", PriceUnit: "每百万tokens"},
			{Type: "vision_input_token", Price: "1.8", PriceUnit: "每百万tokens"},
			{Type: "purein_text_output_token", Price: "6.9", PriceUnit: "每百万tokens"},
		},
	}}}
	normalized = bailianOfficialPricing(sameVision, BailianRegionBeijing, 1, 100)
	assert.Empty(t, normalized.ReviewReasons)
	assert.NotEmpty(t, bailianInternalPricing(normalized), "identical modality prices are the same price")

	mt := BailianModel{Model: "mt-uni", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "mt_character_input_token", Price: "65", PriceUnit: "每百万tokens"},
			{Type: "mt_image_input_token", Price: "32", PriceUnit: "每百万tokens"},
		},
	}}}
	normalized = bailianOfficialPricing(mt, BailianRegionBeijing, 1, 100)
	require.NotNil(t, bailianTestTiers(normalized)[0].InputPerMillionUSD)
	assert.InDelta(t, 65, bailianTestTiers(normalized)[0].InputPerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, bailianTestTiers(normalized)[0].ImageInputPerMillionUSD)
	assert.InDelta(t, 32, bailianTestTiers(normalized)[0].ImageInputPerMillionUSD.Float64(), 1e-9)
	assert.NotContains(t, normalized.ReviewReasons, "multiple input token prices")
	internal = bailianInternalPricing(normalized)
	require.NotEmpty(t, internal)
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Contains(t, pricing.BillingExpr, "img * 32")
}

func TestBailianThinkingPricesBecomeReasoningAware(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	item := BailianModel{Model: "qwen-plus", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "input_token", Price: "2", PriceUnit: "每百万tokens"},
			{Type: "output_token", Price: "2", PriceUnit: "每百万tokens"},
			{Type: "thinking_input_token", Price: "2", PriceUnit: "每百万tokens"},
			{Type: "thinking_output_token", Price: "8", PriceUnit: "每百万tokens"},
			{Type: "input_token_cache", Price: "0.16", PriceUnit: "每百万tokens"},
			{Type: "thinking_input_token_cache", Price: "0.32", PriceUnit: "每百万tokens"},
		},
	}}}
	normalized := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
	assert.Empty(t, normalized.ReviewReasons)
	internal := bailianInternalPricing(normalized)
	require.NotEmpty(t, internal)
	var pricing model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Contains(t, pricing.BillingExpr, "c * (rt > 0 ? 8.0000000000000000 : 2.0000000000000000)")
	assert.Contains(t, pricing.BillingExpr, "cr * (rt > 0 ? 0.3200000000000000 : 0.1600000000000000)")
}

func TestBailianPerCallServiceNextToTokenPrice(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	speech := BailianModel{Model: "speech-02-hd", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "tts_vc_model", Price: "9.9", PriceUnit: "每次", PriceName: "声音复刻及声音设计"},
			{Type: "cosy_tts_number", Price: "3.5", PriceUnit: "每万字符", PriceName: "语音合成"},
		},
	}}}
	normalized := bailianOfficialPricing(speech, BailianRegionBeijing, 1, 100)
	require.Len(t, bailianTestTiers(normalized), 1)
	require.NotNil(t, bailianTestTiers(normalized)[0].InputPerMillionUSD)
	assert.InDelta(t, 350, bailianTestTiers(normalized)[0].InputPerMillionUSD.Float64(), 1e-9, "synthesis stays the billable primary")
	assert.Nil(t, bailianTestTiers(normalized)[0].PerUnitUSD, "the per-call service must not become the flat price")
	require.Len(t, normalized.ComponentPrices, 1)
	component := normalized.ComponentPrices[0]
	assert.Equal(t, "per_call", component.Unit)
	assert.InDelta(t, 9.9, component.USD.Float64(), 1e-9)
	assert.Equal(t, "声音复刻及声音设计", component.Name)
	assert.NotContains(t, normalized.ReviewReasons, "mixed per-call and token prices")
	internal := bailianInternalPricing(normalized)
	require.NotEmpty(t, internal)
	assert.Contains(t, internal, `"mode":"per_1m_token"`)
}

func TestBailianInternalPricingRejectsConflictingPerCallPrices(t *testing.T) {
	two := 2.0
	normalized := model.ChannelOfficialPricing{
		ChannelPriceTiers: []model.ChannelPricingTier{{
			RangeName: "Default", Unit: "per_call", PerUnitUSD: model.MoneyFromFloatPtr(&two),
		}},
		ReviewReasons: []string{"multiple per-call prices"},
	}
	assert.Empty(t, bailianInternalPricing(normalized))
}

func TestSeedBailianInternalPricingIsExplicit(t *testing.T) {
	setupBatchPricingDB(t)
	seedBailianBatchPricingConfig(t, 41, BatchPricingBasisChannel, BatchPricingModeDiscount, 1)
	input, output := 3.0, 6.0
	normalized, _ := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		ChannelPriceTiers: []model.ChannelPricingTier{{
			RangeName:           "Default",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
			Unit:                "per_1m_token",
		}},
	})
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 41, Provider: "aliyun-bailian", ModelName: "qwen-plus",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(normalized),
		Source: "bailian-official", FetchedAt: time.Now().Unix() - 10,
	}})
	require.NoError(t, err)

	row, err := model.GetChannelModelPricing(41, "qwen-plus")
	require.NoError(t, err)
	require.Equal(t, model.ChannelPricingStatusOfficialOnly, row.PricingStatus)
	require.Empty(t, row.InternalPricing)
	if _, ok := model.ResolveChannelBillingPricing(41, "qwen-plus"); ok {
		t.Fatal("official-only row must not bill before an explicit seed")
	}

	seeded, skipped, err := SeedBailianInternalPricing(41, nil, false)
	require.NoError(t, err)
	require.Equal(t, 1, seeded)
	require.Zero(t, skipped)
	pricing, ok := model.ResolveChannelBillingPricing(41, "qwen-plus")
	require.True(t, ok)
	// H2：优特价完全由 batch_pricing_config 的 channel/discount 1.0 规则生成。
	assert.InDelta(t, 1.5, pricing.ModelRatio, 1e-9)

	// A later sync does not create a sale price, but an operator-seeded one is
	// retained because its source is no longer the automatic provider value.
	manual := model.ChannelInternalPricing{
		Mode: model.ChannelPricingModePerCall, PerCallUSD: model.MoneyFromFloatPtr(floatPtr64(0.1)),
	}
	require.NoError(t, model.SetChannelInternalPricing(41, "qwen-plus", manual))
	updated := model.ChannelOfficialPricingRecord{
		ChannelId: 41, Provider: "aliyun-bailian", ModelName: "qwen-plus",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(normalized),
		Source: "bailian-official", FetchedAt: time.Now().Unix(),
	}
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{updated})
	require.NoError(t, err)
	row, err = model.GetChannelModelPricing(41, "qwen-plus")
	require.NoError(t, err)
	require.Equal(t, model.ChannelPricingStatusConfigured, row.PricingStatus)
	require.Contains(t, row.InternalPricing, `"per_call"`)
}

func floatPtr64(value float64) *float64 { return &value }

// seedBailianBatchPricingConfig 创建 H2 唯一authority：channels.settings 中
// 运营保存的 batch_pricing_config。百炼目录同步没有它时必须 fail-closed。
func seedBailianBatchPricingConfig(t *testing.T, channelID int, basis, mode string, value float64) {
	t.Helper()
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}))
	settings, err := common.Marshal(map[string]any{
		channelManualBatchPricingConfigKey: map[string]any{
			"basis": basis,
			"mode":  mode,
			"value": value,
			"scope": "all",
		},
	})
	require.NoError(t, err)
	channel := model.Channel{
		Id:            channelID,
		Type:          1,
		Name:          "bailian-h2-test",
		Key:           "test-key",
		Status:        1,
		Group:         "default",
		OtherSettings: string(settings),
	}
	require.NoError(t, model.DB.Create(&channel).Error)
	model.InvalidateChannelPricingCache()
}

func TestBailianCacheAndBatchPriceMapping(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	modelWithCache := BailianModel{Model: "qwen-cache", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "input_token", Price: "2", PriceUnit: "每百万tokens"},
			{Type: "output_token", Price: "8", PriceUnit: "每百万tokens"},
			{Type: "input_token_cache", Price: "0.4", PriceUnit: "每百万tokens"},
			{Type: "input_token_cache_creation_5m", Price: "2.5", PriceUnit: "每百万tokens"},
			{Type: "input_token_batch", Price: "1", PriceUnit: "每百万tokens"},
			{Type: "output_token_batch", Price: "4", PriceUnit: "每百万tokens"},
		},
	}}}
	normalized := bailianOfficialPricing(modelWithCache, BailianRegionBeijing, 1, 100)
	require.False(t, normalized.NeedsReview)
	tier := bailianTestTiers(normalized)[0]
	require.NotNil(t, tier.CachePerMillionUSD)
	require.NotNil(t, tier.CreateCachePerMillionUSD)
	assert.InDelta(t, 0.4, tier.CachePerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 2.5, tier.CreateCachePerMillionUSD.Float64(), 1e-9)
	assert.NotContains(t, tier.RawPriceTypes, "input_token_batch", "batch endpoints are a separate service")

	internal := bailianInternalPricing(normalized)
	require.NotEmpty(t, internal)
	assert.Contains(t, internal, `"cache_per_million_usd":0.4`)
	assert.Contains(t, internal, `"create_cache_per_million_usd":2.5`)
}

func TestBailianImplicitCacheHitWinsOverExplicitRead(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	cases := []struct {
		name         string
		prices       []BailianPrice
		wantCache    float64
		wantThinking float64
		wantExpr     string
		wantJSON     string
	}{
		{
			name: "explicit read published first",
			prices: []BailianPrice{
				{Type: "input_token", Price: "2", PriceUnit: "每百万tokens"},
				{Type: "output_token", Price: "8", PriceUnit: "每百万tokens"},
				{Type: "input_token_cache_read", Price: "0.15", PriceUnit: "每百万tokens"},
				{Type: "input_token_cache", Price: "0.4", PriceUnit: "每百万tokens"},
				{Type: "thinking_input_token_cache_read", Price: "0.2", PriceUnit: "每百万tokens"},
				{Type: "thinking_input_token_cache", Price: "0.32", PriceUnit: "每百万tokens"},
			},
			wantCache: 0.4, wantThinking: 0.32,
			wantExpr: `cr * (rt > 0 ? 0.3200000000000000 : 0.4000000000000000)`,
		},
		{
			name: "implicit cache published first",
			prices: []BailianPrice{
				{Type: "input_token", Price: "2", PriceUnit: "每百万tokens"},
				{Type: "output_token", Price: "8", PriceUnit: "每百万tokens"},
				{Type: "input_token_cache", Price: "0.4", PriceUnit: "每百万tokens"},
				{Type: "input_token_cache_read", Price: "0.1", PriceUnit: "每百万tokens"},
			},
			wantCache: 0.4, wantJSON: `"cache_per_million_usd":0.4`,
		},
		{
			name: "explicit read is the only cache price",
			prices: []BailianPrice{
				{Type: "input_token", Price: "2", PriceUnit: "每百万tokens"},
				{Type: "output_token", Price: "8", PriceUnit: "每百万tokens"},
				{Type: "input_token_cache_read", Price: "0.15", PriceUnit: "每百万tokens"},
			},
			wantCache: 0.15, wantJSON: `"cache_per_million_usd":0.15`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item := BailianModel{Model: "qwen-cache-read", Prices: []BailianPriceRange{{
				RangeName: "Default", Prices: tc.prices,
			}}}
			view := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
			require.Empty(t, view.ReviewReasons)
			require.Len(t, bailianTestTiers(view), 1)
			tier := bailianTestTiers(view)[0]
			require.NotNil(t, tier.CachePerMillionUSD)
			assert.InDelta(t, tc.wantCache, tier.CachePerMillionUSD.Float64(), 1e-9)
			if tc.wantThinking > 0 {
				require.NotNil(t, tier.ThinkingCachePerMillionUSD)
				assert.InDelta(t, tc.wantThinking, tier.ThinkingCachePerMillionUSD.Float64(), 1e-9)
			}
			rawTypes := make([]string, 0, len(tier.RawComponents))
			for _, component := range tier.RawComponents {
				rawTypes = append(rawTypes, component.Type)
			}
			assert.Contains(t, rawTypes, "input_token_cache_read", "explicit price stays auditable")
			internal := bailianInternalPricing(view)
			require.NotEmpty(t, internal)
			if tc.wantExpr != "" {
				var pricing model.ChannelInternalPricing
				require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
				assert.Contains(t, pricing.BillingExpr, tc.wantExpr)
			} else {
				assert.Contains(t, internal, tc.wantJSON)
			}
		})
	}
}

func TestBailianAudioAndEmbeddingTokenTypesBecomeExecutablePrices(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	cases := []struct {
		name       string
		model      string
		prices     []BailianPrice
		wantInput  float64
		wantOutput float64
		wantImage  float64
		wantExpr   string
	}{
		{
			name:  "tts tokens",
			model: "qwen-audio-3.1-tts-flash",
			prices: []BailianPrice{
				{Type: "tts_input_token", Price: "1.5", PriceUnit: "每百万tokens"},
				{Type: "tts_output_token", Price: "12", PriceUnit: "每百万tokens"},
			},
			wantInput: 1.5, wantOutput: 12,
		},
		{
			name:  "asr tokens",
			model: "qwen-audio-3.1-asr-flash",
			prices: []BailianPrice{
				{Type: "asr_input_token", Price: "0.8", PriceUnit: "每百万tokens"},
				{Type: "asr_output_token", Price: "2.7", PriceUnit: "每百万tokens"},
			},
			wantInput: 0.8, wantOutput: 2.7,
		},
		{
			name:  "sambert characters",
			model: "sambert-betty-v1",
			prices: []BailianPrice{
				{Type: "tts_text_number", Price: "1", PriceUnit: "每万字符"},
			},
			wantInput: 100,
		},
		{
			name:  "vision embedding tokens",
			model: "tongyi-embedding-vision-flash",
			prices: []BailianPrice{
				{Type: "embedding_token", Price: "0.15", PriceUnit: "每百万tokens"},
				{Type: "embedding_image_token", Price: "0.15", PriceUnit: "每百万tokens"},
			},
			wantInput: 0.15, wantImage: 0.15, wantExpr: "img * 0.15",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item := BailianModel{Model: tc.model, Prices: []BailianPriceRange{{
				RangeName: "Default", Prices: tc.prices,
			}}}
			view := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
			require.Empty(t, view.ReviewReasons, view.ReviewReasons)
			require.Len(t, bailianTestTiers(view), 1)
			tier := bailianTestTiers(view)[0]
			require.NotNil(t, tier.InputPerMillionUSD)
			assert.InDelta(t, tc.wantInput, tier.InputPerMillionUSD.Float64(), 1e-9)
			if tc.wantOutput > 0 {
				require.NotNil(t, tier.OutputPerMillionUSD)
				assert.InDelta(t, tc.wantOutput, tier.OutputPerMillionUSD.Float64(), 1e-9)
			}
			if tc.wantImage > 0 {
				require.NotNil(t, tier.ImageInputPerMillionUSD)
				assert.InDelta(t, tc.wantImage, tier.ImageInputPerMillionUSD.Float64(), 1e-9)
			}
			internal := bailianInternalPricing(view)
			require.NotEmpty(t, internal)
			if tc.wantExpr != "" {
				assert.Contains(t, internal, tc.wantExpr)
			}
		})
	}
}

func TestBailianVideoResolutionPricesBecomeUsageExpression(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	video := BailianModel{Model: "wan2.7-t2v", Prices: []BailianPriceRange{{
		RangeName: "Default", Prices: []BailianPrice{
			{Type: "video_ratio_720p", Price: "0.6", PriceUnit: "每秒"},
			{Type: "video_ratio_1080p", Price: "1", PriceUnit: "每秒"},
		},
	}}}
	view := bailianOfficialPricing(video, BailianRegionBeijing, 1, 100)
	require.Empty(t, view.ReviewReasons, view.ReviewReasons)
	internal := bailianInternalPricing(view)
	require.NotEmpty(t, internal)
	var pricing model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Equal(t, model.ChannelPricingModeTieredExpr, pricing.Mode)
	assert.Contains(t, pricing.BillingExpr, `u("resolution") == "720P" ? 0.6000000000000000 : 1.0000000000000000`)
	_, err := billingexpr.CompileFromCache(pricing.BillingExpr)
	require.NoError(t, err)

	audioVideo := BailianModel{Model: "wan2.6-i2v-flash", Prices: []BailianPriceRange{{
		RangeName: "Default", Prices: []BailianPrice{
			{Type: "video_ratio_720p", Price: "0.3", PriceUnit: "每秒"},
			{Type: "video_ratio_1080p", Price: "0.5", PriceUnit: "每秒"},
			{Type: "720P_no_audio", Price: "0.15", PriceUnit: "每秒"},
			{Type: "1080P_no_audio", Price: "0.25", PriceUnit: "每秒"},
		},
	}}}
	view = bailianOfficialPricing(audioVideo, BailianRegionBeijing, 1, 100)
	require.Empty(t, view.ReviewReasons, view.ReviewReasons)
	internal = bailianInternalPricing(view)
	require.NotEmpty(t, internal)
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Contains(t, pricing.BillingExpr, `u("audio") ? 0.5000000000000000 : 0.2500000000000000`)
	assert.Contains(t, pricing.BillingExpr, `u("audio") ? 0.3000000000000000 : 0.1500000000000000`)
	_, err = billingexpr.CompileFromCache(pricing.BillingExpr)
	require.NoError(t, err)

	happyhorse := BailianModel{Model: "happyhorse-1.1-t2v", Prices: []BailianPriceRange{{
		RangeName: "Default", Prices: []BailianPrice{
			{Type: "video_ratio_720p", Price: "0.9", PriceUnit: "每秒"},
			{Type: "video_ratio_1080p", Price: "1.2", PriceUnit: "每秒"},
		},
	}}}
	view = bailianOfficialPricing(happyhorse, BailianRegionBeijing, 1, 100)
	require.Empty(t, view.ReviewReasons, view.ReviewReasons)
	internal = bailianInternalPricing(view)
	require.NotEmpty(t, internal, "happyhorse is in the alibaba task plugin and gets a per-second expression")
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Equal(t, model.ChannelPricingModeTieredExpr, pricing.Mode)
	assert.Contains(t, pricing.BillingExpr, `u("resolution") == "720P" ? 0.9000000000000000 : 1.2000000000000000`)
	_, err = billingexpr.CompileFromCache(pricing.BillingExpr)
	require.NoError(t, err)

	// When the plugin omits `resolution`, the conservative default must be the
	// highest published tier. Falling back to the cheapest tier undercharges.
	request := func(resolution string) billingexpr.RequestInput {
		usage := map[string]any{"seconds": 3.0}
		if resolution != "" {
			usage["resolution"] = resolution
		}
		return billingexpr.RequestInput{Usage: usage}
	}
	withoutResolution, _, err := billingexpr.RunExprWithRequest(pricing.BillingExpr, billingexpr.TokenParams{}, request(""))
	require.NoError(t, err)
	at720, _, err := billingexpr.RunExprWithRequest(pricing.BillingExpr, billingexpr.TokenParams{}, request("720P"))
	require.NoError(t, err)
	at1080, _, err := billingexpr.RunExprWithRequest(pricing.BillingExpr, billingexpr.TokenParams{}, request("1080P"))
	require.NoError(t, err)
	assert.InDelta(t, at1080, withoutResolution, 1e-6, "missing resolution must use the highest published price")
	assert.Greater(t, withoutResolution, at720)
}

func TestBailianSilentNonBillableRowsAreFlagged(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	inputOnly := BailianModel{Model: "decision-model", Prices: []BailianPriceRange{{
		RangeName: "Default", Prices: []BailianPrice{
			{Type: "input_token", Price: "0.3", PriceUnit: "每百万tokens"},
		},
	}}}
	view := bailianOfficialPricing(inputOnly, BailianRegionBeijing, 1, 100)
	assert.Contains(t, view.ReviewReasons, "no executable price can be derived")

	batchOnly := BailianModel{Model: "non-plugin-batch-model", Prices: []BailianPriceRange{{
		RangeName: "Default", Prices: []BailianPrice{
			{Type: "720P_batch", Price: "0.6", PriceUnit: "每秒"},
			{Type: "1080P_batch", Price: "1", PriceUnit: "每秒"},
		},
	}}}
	view = bailianOfficialPricing(batchOnly, BailianRegionBeijing, 1, 100)
	assert.True(t, view.NeedsReview, "unknown batch-only rows must stay review-only")
	assert.Empty(t, bailianInternalPricing(view))

	// The Alibaba task plugin calls the async Batch Chat service, so the same
	// batch-resolution rows are executable for its declared video models.
	pluginBatch := BailianModel{Model: "wan2.6-t2v", Prices: batchOnly.Prices}
	view = bailianOfficialPricing(pluginBatch, BailianRegionBeijing, 1, 100)
	assert.Empty(t, view.ReviewReasons, view.ReviewReasons)
	assert.NotEmpty(t, bailianInternalPricing(view))
}

func TestBailianImageDimensionPricesBecomeTaskExpression(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	image := BailianModel{Model: "qwen-image-3.0", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "qima_input_1k", Price: "0.02", PriceUnit: "每张"},
			{Type: "qima_input_2k", Price: "0.18", PriceUnit: "每张"},
			{Type: "qima_output_1k", Price: "0.02", PriceUnit: "每张"},
			{Type: "qima_output_2k", Price: "0.18", PriceUnit: "每张"},
		},
	}}}
	normalized := bailianOfficialPricing(image, BailianRegionBeijing, 1, 100)
	assert.Empty(t, normalized.ReviewReasons)
	internal := bailianInternalPricing(normalized)
	require.NotEmpty(t, internal)
	var pricing model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Contains(t, pricing.BillingExpr, `u("output_image_type") == "qima_output_2k"`)
	assert.Contains(t, pricing.BillingExpr, `u("input_image_count")`)

	zimage := BailianModel{Model: "z-image-turbo", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "image_standard", Price: "0.1", PriceUnit: "每张"},
			{Type: "image_thinking", Price: "0.2", PriceUnit: "每张"},
		},
	}}}
	normalized = bailianOfficialPricing(zimage, BailianRegionBeijing, 1, 100)
	assert.Empty(t, normalized.ReviewReasons)
	internal = bailianInternalPricing(normalized)
	require.NotEmpty(t, internal)
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Contains(t, pricing.BillingExpr, `u("prompt_extend")`)
}

func TestBailianUnsupportedTimeBandsStayReviewOnly(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	timeBanded := BailianModel{Model: "deepseek-v4-flash", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "input_token", Price: "1", PriceUnit: "每百万tokens", TimeBand: "峰时"},
			{Type: "output_token", Price: "4", PriceUnit: "每百万tokens", TimeBand: "峰时"},
			{Type: "input_token", Price: "0.5", PriceUnit: "每百万tokens", TimeBand: "非峰时"},
			{Type: "output_token", Price: "2", PriceUnit: "每百万tokens", TimeBand: "非峰时"},
		},
	}}}
	normalized := bailianOfficialPricing(timeBanded, BailianRegionBeijing, 1, 100)
	assert.Contains(t, normalized.ReviewReasons, "unsupported time band: 峰时")
	assert.Empty(t, bailianInternalPricing(normalized))
}

func TestBailianPeakOffpeakPricingBecomesTimeAware(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	timeBanded := BailianModel{Model: "deepseek-v4-flash", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "input_token", Price: "2", PriceUnit: "每百万tokens", TimeBand: "peak"},
			{Type: "output_token", Price: "8", PriceUnit: "每百万tokens", TimeBand: "peak"},
			{Type: "input_token", Price: "1", PriceUnit: "每百万tokens", TimeBand: "offpeak"},
			{Type: "output_token", Price: "4", PriceUnit: "每百万tokens", TimeBand: "offpeak"},
		},
	}}}
	normalized := bailianOfficialPricing(timeBanded, BailianRegionBeijing, 1, 100)
	assert.Empty(t, normalized.ReviewReasons)
	internal := bailianInternalPricing(normalized)
	require.NotEmpty(t, internal)
	var pricing model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Contains(t, pricing.BillingExpr, `hour("Asia/Shanghai") >= 22`)
	assert.Contains(t, pricing.BillingExpr, "peak:Default")
	assert.Contains(t, pricing.BillingExpr, "offpeak:Default")
}

func TestBailianSynchronousASRDurationPriceStaysReviewOnly(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	asr := BailianModel{
		Model: "qwen-audio-3.0-asr-flash", Capabilities: []string{"ASR"},
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{{
				Type: "content_duration", Price: "0.00022", PriceUnit: "每秒",
			}},
		}},
	}
	normalized := bailianOfficialPricing(asr, BailianRegionBeijing, 1, 100)
	assert.Contains(t, normalized.ReviewReasons, "duration-based audio requires task billing")
	assert.Empty(t, bailianInternalPricing(normalized), "the relay cannot settle ASR duration per second")

	video := BailianModel{
		Model: "wan-video", Capabilities: []string{"Video-Generation"},
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{{
				Type: "content_duration", Price: "0.08", PriceUnit: "每秒",
			}},
		}},
	}
	normalized = bailianOfficialPricing(video, BailianRegionBeijing, 1, 100)
	assert.NotContains(t, normalized.ReviewReasons, "duration-based audio requires task billing")
	assert.NotEmpty(t, bailianInternalPricing(normalized), "async video tasks support per-second settlement")
}

func TestBailianMultiTierAudioBecomesExpression(t *testing.T) {
	item := BailianModel{Model: "qwen-audio-tiered", Prices: []BailianPriceRange{
		{RangeName: "0-32k", Prices: []BailianPrice{
			{Type: "input_token", Price: "1", PriceUnit: "每百万tokens", TimeBand: "standard"},
			{Type: "audio_input_token", Price: "2", PriceUnit: "每百万tokens", TimeBand: "standard"},
		}},
		{RangeName: "32k-128k", Prices: []BailianPrice{
			{Type: "input_token", Price: "2", PriceUnit: "每百万tokens", TimeBand: "standard"},
			{Type: "audio_input_token", Price: "4", PriceUnit: "每百万tokens", TimeBand: "standard"},
		}},
	}}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
	assert.Empty(t, view.ReviewReasons)
	internal := bailianInternalPricing(view)
	require.NotEmpty(t, internal)
	var pricing model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(internal, &pricing))
	assert.Contains(t, pricing.BillingExpr, "ai * 2")
	assert.Contains(t, pricing.BillingExpr, "ai * 4")
	for _, tier := range bailianTestTiers(view) {
		require.NotNil(t, tier.AudioInputPerMillionUSD, "the audio dimension must stay visible")
	}
}

func TestBailianMultiTierMixedUnitsStayReviewOnly(t *testing.T) {
	item := BailianModel{Model: "mixed-units", Prices: []BailianPriceRange{
		{RangeName: "0-32k", Prices: []BailianPrice{
			{Type: "input_token", Price: "1", PriceUnit: "每百万tokens", TimeBand: "standard"},
		}},
		{RangeName: "32k-128k", Prices: []BailianPrice{
			{Type: "video_duration", Price: "0.3", PriceUnit: "每秒", TimeBand: "standard"},
		}},
	}}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
	require.True(t, view.NeedsReview, view.ReviewReasons)
	assert.Contains(t, view.ReviewReasons, "mixed price units across tiers need manual pricing")
	assert.Empty(t, bailianInternalPricing(view))
}

func TestBailianTokenTiersBecomeCompleteExpression(t *testing.T) {
	item := BailianModel{Model: "qwen-long-context", Prices: []BailianPriceRange{
		{RangeName: "0-32k", Prices: []BailianPrice{
			{Type: "input_token", Price: "1", PriceUnit: "每百万tokens", TimeBand: "standard"},
			{Type: "output_token", Price: "4", PriceUnit: "每百万tokens", TimeBand: "standard"},
		}},
		{RangeName: "32k-128k", Prices: []BailianPrice{
			{Type: "input_token", Price: "2", PriceUnit: "每百万tokens", TimeBand: "standard"},
			{Type: "output_token", Price: "8", PriceUnit: "每百万tokens", TimeBand: "standard"},
		}},
	}}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
	require.False(t, view.NeedsReview, view.ReviewReasons)
	encoded := bailianInternalPricing(view)
	require.NotEmpty(t, encoded)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(encoded, &internal))
	assert.Equal(t, model.ChannelPricingModeTieredExpr, internal.Mode)
	assert.Contains(t, internal.BillingExpr, `tier("0-32k"`)
	assert.Contains(t, internal.BillingExpr, `tier("32k-128k"`)
	assert.Contains(t, internal.BillingExpr, "len <= 32768")
	if _, err := billingexpr.CompileFromCache(internal.BillingExpr); err != nil {
		t.Fatalf("tiered expression does not compile: %v", err)
	}
}

func TestBailianSeenModelsIncludesAliasesAndExcludesRemovedModels(t *testing.T) {
	catalog := &BailianCatalog{Models: []BailianModel{{Model: "qwen-plus"}, {Model: "qwen-max"}}}
	seen := BailianSeenChannelModels(catalog, []string{"qwen-plus", "cmaas-qwen-max", "qwen-removed"})
	require.Equal(t, []string{"qwen-plus", "cmaas-qwen-max"}, seen)
}

func TestBailianPricingKeepsRawCurrencyUnitAndFXAudit(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 7.3
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	catalog := &BailianCatalog{
		ChannelID: 93, Region: BailianRegionBeijing, FetchedAt: time.Unix(1234, 0),
		Models: []BailianModel{{
			Model: "qwen-audit", Provider: "qwen", InferenceProvider: "aliyun-bailian",
			Prices: []BailianPriceRange{{
				RangeName: "Default",
				Prices: []BailianPrice{{
					Type: "input_token", Price: "10", PriceUnit: "每百万tokens",
				}},
			}},
		}},
	}
	records := BailianPricingRecords(catalog, []string{"qwen-audit"})
	require.Len(t, records, 1)
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &view))
	require.NotEmpty(t, view.Tiers)
	require.Len(t, view.ChannelPriceTiers, len(view.Tiers))
	require.NotNil(t, view.ChannelPrice)
	require.Len(t, bailianTestTiers(view), 1)
	require.Len(t, bailianTestTiers(view)[0].RawComponents, 1)
	raw := bailianTestTiers(view)[0].RawComponents[0]
	assert.Equal(t, 10.0, raw.RawAmount.Float64())
	assert.Equal(t, "CNY", raw.RawCurrency)
	assert.Equal(t, "每百万tokens", raw.RawUnit)
	assert.InDelta(t, 10.0/7.3, raw.NormalizedUSD.Float64(), 1e-9)
	assert.Equal(t, 7.3, raw.FXRate)
	assert.True(t, raw.CurrencyInferred)
	assert.Equal(t, "bailian-channel", raw.PriceSource)
	assert.Equal(t, int64(1234), raw.FXTimestamp)
}

func stubBailianPricingPageForCoverage(t *testing.T, prices map[BailianRegion]map[string][]BailianPriceRange) {
	t.Helper()
	original := fetchBailianPricingPageForCoverage
	fetchBailianPricingPageForCoverage = func(context.Context) (*bailianOfficialPricingPage, error) {
		return &bailianOfficialPricingPage{prices: prices}, nil
	}
	t.Cleanup(func() { fetchBailianPricingPageForCoverage = original })
}

func bailianCoverageTestPriceRanges(price string) []BailianPriceRange {
	return []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{{
			Type:      "input_token",
			Price:     price,
			PriceUnit: "每千tokens",
			Currency:  "CNY",
		}},
	}}
}

func TestBailianPageModelAliasesStripRoutingEnvelopes(t *testing.T) {
	aliases := bailianPageModelAliases("MiniMax/MiniMax-M2.1")
	assert.Contains(t, aliases, "minimax/minimax-m2.1")
	assert.Contains(t, aliases, "minimax-m2.1")

	aliases = bailianPageModelAliases("cmaas-glm-5.3")
	assert.Contains(t, aliases, "cmaas-glm-5.3")
	assert.Contains(t, aliases, "glm-5.3")

	aliases = bailianPageModelAliases("MiniMax Speech 2.8 HD")
	assert.Contains(t, aliases, "minimax/speech-2.8-hd")
	assert.Contains(t, aliases, "speech-2.8-hd")
	assert.Equal(t, "MiniMax Speech 2.8 HD", normalizeBailianPageModel("MiniMax Speech 2.8 HD"))
}

func TestBailianSeenChannelModelsIncludesOfficialPagePricedModels(t *testing.T) {
	catalog := &BailianCatalog{
		Region: BailianRegionBeijing,
		Models: []BailianModel{{Model: "qwen-a"}},
		officialPagePrices: map[BailianRegion]map[string][]BailianPriceRange{
			BailianRegionBeijing: {
				"minimax-m2.1": bailianCoverageTestPriceRanges("1"),
			},
		},
	}

	seen := BailianSeenChannelModels(catalog, []string{
		"qwen-a", "MiniMax/MiniMax-M2.1", "not-priced-anywhere",
	})
	require.Equal(t, []string{"qwen-a", "MiniMax/MiniMax-M2.1"}, seen,
		"an official-page priced model must stay active for lifecycle parity")
}

func TestBailianOfficialPricingUsesDimensionFromPriceType(t *testing.T) {
	catalog := &BailianCatalog{
		Region:    BailianRegionBeijing,
		FetchedAt: time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC),
		Models: []BailianModel{
			{
				Model:        "qwen3-asr-flash",
				Capabilities: []string{"speech_recognition"},
				Prices: []BailianPriceRange{{RangeName: "Default", Prices: []BailianPrice{
					{Type: "asr_input_token", Price: "0.00022", PriceUnit: "每秒", Currency: "USD", PriceName: "ASR"},
				}}},
			},
			{
				Model: "qwen-image-3.0",
				Prices: []BailianPriceRange{{RangeName: "Default", Prices: []BailianPrice{
					{Type: "input_token", Price: "0.02", PriceUnit: "每张", Currency: "USD", PriceName: "输入图"},
					{Type: "image_standard", Price: "0.18", PriceUnit: "每张", Currency: "USD", PriceName: "标准出图"},
				}}},
			},
			{
				Model: "qwen-audio-3.1-asr-flash",
				Prices: []BailianPriceRange{{RangeName: "Default", Prices: []BailianPrice{
					{Type: "input_token", Price: "0.8", PriceUnit: "元", Currency: "USD", PriceName: "输入"},
					{Type: "output_token", Price: "2.7", PriceUnit: "元", Currency: "USD", PriceName: "输出"},
				}}},
			},
		},
	}

	records := BailianPricingRecords(catalog, []string{
		"qwen3-asr-flash", "qwen-image-3.0", "qwen-audio-3.1-asr-flash",
	})
	views := map[string]model.ChannelOfficialPricing{}
	for _, record := range records {
		var view model.ChannelOfficialPricing
		require.NoError(t, common.Unmarshal([]byte(record.NormalizedPricing), &view))
		views[record.ModelName] = view
	}

	asr := views["qwen3-asr-flash"]
	require.Equal(t, "per_second", asr.Unit)
	asrTier := bailianTestTiers(asr)[0]
	require.Equal(t, "per_second", asrTier.Unit)
	require.NotNil(t, asrTier.PerUnitUSD)
	assert.InDelta(t, 0.00022, asrTier.PerUnitUSD.Float64(), 1e-12)
	assert.Nil(t, asrTier.InputPerMillionUSD, "duration price must not be stored as a token price")
	assert.Contains(t, asr.ReviewReasons, "duration-based audio requires task billing")

	image := views["qwen-image-3.0"]
	require.Equal(t, "per_image", image.Unit)
	imageTier := bailianTestTiers(image)[0]
	require.Equal(t, "per_image", imageTier.Unit)
	require.NotNil(t, imageTier.PerUnitUSD)
	assert.InDelta(t, 0.02, imageTier.PerUnitUSD.Float64(), 1e-12)
	assert.Nil(t, imageTier.InputPerMillionUSD)

	yuanToken := views["qwen-audio-3.1-asr-flash"]
	yuanTier := bailianTestTiers(yuanToken)[0]
	require.Equal(t, "per_1m_tokens", yuanTier.Unit)
	require.NotNil(t, yuanTier.InputPerMillionUSD)
	require.NotNil(t, yuanTier.OutputPerMillionUSD)
	assert.InDelta(t, 0.8, yuanTier.InputPerMillionUSD.Float64(), 1e-12)
	assert.InDelta(t, 2.7, yuanTier.OutputPerMillionUSD.Float64(), 1e-12)
	assert.NotContains(t, yuanToken.ReviewReasons, "unsupported price unit: 元")
}

func TestBailianPricingRecordsIncludeOfficialPageOnlyModel(t *testing.T) {
	catalog := &BailianCatalog{
		ChannelID: 99,
		Region:    BailianRegionBeijing,
		FetchedAt: time.Now().UTC(),
		officialPagePrices: map[BailianRegion]map[string][]BailianPriceRange{
			BailianRegionBeijing: {
				"minimax-m2.1": bailianCoverageTestPriceRanges("1"),
			},
		},
	}
	records := BailianPricingRecords(catalog, []string{"MiniMax/MiniMax-M2.1"})
	require.Len(t, records, 1)
	var view model.ChannelOfficialPricing
	require.NoError(t, common.Unmarshal([]byte(records[0].NormalizedPricing), &view))
	require.Equal(t, "CHANNEL_QUOTE", view.PriceKind)
	require.NotEmpty(t, view.ChannelPriceTiers)
	require.Empty(t, view.Tiers)
}

func TestBuildBailianCatalogCoverageMarksUnmatchedModels(t *testing.T) {
	setupBatchPricingDB(t)
	stubBailianPricingPageForCoverage(t, nil)
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}))
	channel := model.Channel{Id: 96, Name: "bailian", Type: 17, Models: "qwen-a,private-x", Status: 1}
	require.NoError(t, model.DB.Create(&channel).Error)

	catalog := &BailianCatalog{ChannelID: 96, Models: []BailianModel{{Model: "qwen-a"}}}
	raw, err := common.Marshal(catalog)
	require.NoError(t, err)
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	old, had := common.OptionMap[BailianCatalogSnapshotKey+":96"]
	common.OptionMap[BailianCatalogSnapshotKey+":96"] = string(raw)
	t.Cleanup(func() {
		if had {
			common.OptionMap[BailianCatalogSnapshotKey+":96"] = old
		} else {
			delete(common.OptionMap, BailianCatalogSnapshotKey+":96")
		}
	})
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		{ChannelId: 96, Provider: "alibaba-bailian", ModelName: "private-x", Currency: "USD", NormalizedPricing: `{}`, Source: "bailian-channel"},
	})
	require.NoError(t, err)
	price := 2.0
	require.NoError(t, model.SetChannelInternalPricing(96, "private-x", model.ChannelInternalPricing{
		Mode: model.ChannelPricingModePerMillionTokens, InputUSDPerMillion: model.MoneyFromFloatPtr(&price), OutputUSDPerMillion: model.MoneyFromFloatPtr(&price), Source: "manual",
	}))

	report, err := BuildBailianCatalogCoverage(96)
	require.NoError(t, err)
	require.Equal(t, 1, report.Matched)
	require.Equal(t, 1, report.Unmatched)
	byName := map[string]BailianCoverageModel{}
	for _, item := range report.Models {
		byName[item.ModelName] = item
	}
	require.Equal(t, "KEEP_MANUAL", byName["private-x"].Action)
	require.Equal(t, "IN_CATALOG", byName["qwen-a"].Action)
}

func TestBuildBailianCatalogCoveragePrefersFreshCatalogOverStaleSnapshot(t *testing.T) {
	setupBatchPricingDB(t)
	stubBailianPricingPageForCoverage(t, nil)
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}))
	channel := model.Channel{
		Id:     97,
		Name:   "bailian-fresh",
		Type:   17,
		Key:    "sk-live",
		Models: "qwen-a,MiniMax/MiniMax-M2.1",
		Status: 1,
	}
	require.NoError(t, model.DB.Create(&channel).Error)

	stale, err := common.Marshal(&BailianCatalog{
		ChannelID: 97,
		Models:    []BailianModel{{Model: "qwen-a"}},
	})
	require.NoError(t, err)
	old, had := common.OptionMap[BailianCatalogSnapshotKey+":97"]
	common.OptionMap[BailianCatalogSnapshotKey+":97"] = string(stale)
	t.Cleanup(func() {
		if had {
			common.OptionMap[BailianCatalogSnapshotKey+":97"] = old
		} else {
			delete(common.OptionMap, BailianCatalogSnapshotKey+":97")
		}
	})

	originalFetch := fetchBailianCatalogForCoverage
	fetchBailianCatalogForCoverage = func(_ context.Context, _ string, apiKey string) (*BailianCatalog, error) {
		require.Equal(t, "sk-live", apiKey)
		return &BailianCatalog{
			ChannelID: 97,
			Models: []BailianModel{
				{Model: "qwen-a"},
				{Model: "MiniMax/MiniMax-M2.1"},
			},
		}, nil
	}
	t.Cleanup(func() { fetchBailianCatalogForCoverage = originalFetch })

	report, err := BuildBailianCatalogCoverageWithContext(context.Background(), 97)
	require.NoError(t, err)
	require.Equal(t, 2, report.Matched)
	require.Equal(t, 0, report.Unmatched)
	byName := map[string]BailianCoverageModel{}
	for _, item := range report.Models {
		byName[item.ModelName] = item
	}
	require.Equal(t, "IN_CATALOG", byName["MiniMax/MiniMax-M2.1"].Action)
}

func TestBuildBailianCatalogCoverageCountsOfficialPagePricedModels(t *testing.T) {
	setupBatchPricingDB(t)
	stubBailianPricingPageForCoverage(t, map[BailianRegion]map[string][]BailianPriceRange{
		BailianRegionBeijing: {
			"minimax-m2.1":          bailianCoverageTestPriceRanges("1"),
			"speech-02-hd":          bailianCoverageTestPriceRanges("2"),
			"minimax/speech-2.8-hd": bailianCoverageTestPriceRanges("3"),
		},
	})
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}))
	channel := model.Channel{
		Id:     98,
		Name:   "bailian-page-price",
		Type:   17,
		Key:    "sk-live",
		Models: "qwen-a,MiniMax/MiniMax-M2.1,speech-02-hd,MiniMax Speech 2.8 HD",
		Status: 1,
	}
	require.NoError(t, model.DB.Create(&channel).Error)

	originalFetch := fetchBailianCatalogForCoverage
	fetchBailianCatalogForCoverage = func(_ context.Context, _ string, _ string) (*BailianCatalog, error) {
		return &BailianCatalog{
			ChannelID: 98,
			Region:    BailianRegionBeijing,
			Models:    []BailianModel{{Model: "qwen-a"}},
		}, nil
	}
	t.Cleanup(func() { fetchBailianCatalogForCoverage = originalFetch })

	report, err := BuildBailianCatalogCoverageWithContext(context.Background(), 98)
	require.NoError(t, err)
	require.Equal(t, 4, report.Matched)
	require.Equal(t, 0, report.Unmatched)
	byName := map[string]BailianCoverageModel{}
	for _, item := range report.Models {
		byName[item.ModelName] = item
	}
	require.Equal(t, "IN_CATALOG", byName["qwen-a"].Action)
	require.Equal(t, "OFFICIAL_PRICE_AVAILABLE", byName["MiniMax/MiniMax-M2.1"].Action)
	require.True(t, byName["MiniMax/MiniMax-M2.1"].PricedByOfficialPage)
	require.Equal(t, "OFFICIAL_PRICE_AVAILABLE", byName["speech-02-hd"].Action)
	require.Equal(t, "OFFICIAL_PRICE_AVAILABLE", byName["MiniMax Speech 2.8 HD"].Action)
	require.True(t, byName["MiniMax Speech 2.8 HD"].PricedByOfficialPage)
}

func TestBailianUnknownAndUSRegionsAreExplicit(t *testing.T) {
	assert.Equal(t, BailianRegionUS, BailianRegionOf("https://dashscope-us.aliyuncs.com"))
	assert.Equal(t, BailianRegionBeijing, BailianRegionOf("https://dashscope.aliyuncs.com"))
	assert.Equal(t, BailianRegionUnspecified, BailianRegionOf("https://dashscope-unknown.aliyuncs.com"))

	catalog := &BailianCatalog{Region: BailianRegionUnspecified, Models: []BailianModel{{Model: "m"}}}
	assert.Empty(t, BailianPricingRecords(catalog, []string{"m"}), "unknown region must not produce price records")
	currency, inferred := bailianCurrencyForRegion(BailianRegionUnspecified)
	assert.Empty(t, currency)
	assert.False(t, inferred)
}

func TestBailianMissingOutputIsNotFreeAndCacheConflictsBlock(t *testing.T) {
	input := 1.0
	missingOutput := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		ChannelPriceTiers: []model.ChannelPricingTier{{
			RangeName: "Default", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), Unit: "per_1m_token",
			RawPriceTypes: []string{"text_input_token"},
		}},
	}
	assert.Empty(t, bailianInternalPricing(missingOutput), "chat model without output must stay review-only")

	conflict := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		ReviewReasons: []string{"multiple cache read prices"},
		ChannelPriceTiers: []model.ChannelPricingTier{{
			RangeName: "Default", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), OutputPerMillionUSD: model.MoneyFromFloatPtr(&input),
			Unit: "per_1m_token",
		}},
	}
	assert.Empty(t, bailianInternalPricing(conflict), "conflicting cache prices must block automatic pricing")

	ttsInput := 100.0
	tts := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		ChannelPriceTiers: []model.ChannelPricingTier{{
			RangeName: "Default", InputPerMillionUSD: model.MoneyFromFloatPtr(&ttsInput), Unit: "per_1m_tokens",
			RawPriceTypes: []string{"cosy_tts_number"},
		}},
	}
	assert.NotEmpty(t, bailianInternalPricing(tts), "audio synthesis has no output-token dimension")
}

func TestSeedBailianRefreshesConfiguredPrice(t *testing.T) {
	setupBatchPricingDB(t)
	seedBailianBatchPricingConfig(t, 42, BatchPricingBasisChannel, BatchPricingModeDiscount, 1)
	input, output := 3.0, 6.0
	normalized, _ := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		ChannelPriceTiers: []model.ChannelPricingTier{{
			RangeName: "Default", InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output), Unit: "per_1m_token",
		}},
	})
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 42, Provider: "aliyun-bailian", ModelName: "qwen-auto",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(normalized),
		Source: "bailian-official", FetchedAt: time.Now().Unix(),
	}})
	require.NoError(t, err)
	require.NoError(t, model.SetChannelInternalPricingFor(model.ChannelPricingIdentity{
		ChannelId: 42, Provider: "aliyun-bailian", ModelName: "qwen-auto",
	}, model.ChannelInternalPricing{
		Mode:               model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: model.MoneyFromFloatPtr(&input), OutputUSDPerMillion: model.MoneyFromFloatPtr(&output), Source: "bailian-channel",
	}))

	seeded, _, err := SeedBailianInternalPricing(42, nil, false)
	require.NoError(t, err)
	assert.Equal(t, 1, seeded)
	pricing, ok := model.ResolveChannelBillingPricing(42, "qwen-auto")
	require.True(t, ok)
	// 自动派生价刷新同样必须按已保存的 batch_pricing_config 重算，不得保留目录默认价。
	assert.InDelta(t, 3.0/2, pricing.ModelRatio, 1e-9)
}

func TestSeedBailianInternalPricingFailsClosedWithoutConfiguredRule(t *testing.T) {
	setupBatchPricingDB(t)
	input, output := 3.0, 6.0
	normalized, _ := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		ChannelPriceTiers: []model.ChannelPricingTier{{
			RangeName:           "Default",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
			Unit:                "per_1m_token",
		}},
	})
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 43, Provider: "aliyun-bailian", ModelName: "qwen-norule",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(normalized),
		Source: "bailian-official", FetchedAt: time.Now().Unix(),
	}})
	require.NoError(t, err)

	seeded, skipped, err := SeedBailianInternalPricing(43, nil, false)
	require.NoError(t, err)
	assert.Zero(t, seeded)
	assert.Equal(t, 1, skipped)
	_, billable := model.ResolveChannelBillingPricing(43, "qwen-norule")
	assert.False(t, billable, "无 batch_pricing_config 时百炼目录价不得变成销售价")
}

// 原始币种与标准化金额币种必须分开记录，不能从 Currency 再次推断金额单位。
func TestBailianCurrencyProvenanceIsExplicit(t *testing.T) {
	item := BailianModel{
		Model: "qwen-provenance",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{
				{Type: "input_token", Price: "10", PriceUnit: "每百万tokens"},
			},
		}},
	}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 7, 100)

	assert.Equal(t, "CNY", view.SourceCurrency)
	assert.Equal(t, "USD", view.NormalizedCurrency)
	assert.True(t, view.CurrencyInferred)
	require.NotEmpty(t, bailianTestTiers(view))
	require.NotEmpty(t, bailianTestTiers(view)[0].RawComponents)
	component := bailianTestTiers(view)[0].RawComponents[0]
	assert.Equal(t, "CNY", component.SourceCurrency)
	assert.Equal(t, "USD", component.NormalizedCurrency)
	assert.Equal(t, 10.0, component.RawAmount.Float64())
	require.NotNil(t, bailianTestTiers(view)[0].InputPerMillionUSD)
	assert.InDelta(t, 10.0/7, bailianTestTiers(view)[0].InputPerMillionUSD.Float64(), 1e-9)

	catalog := &BailianCatalog{
		Region: BailianRegionBeijing,
		Models: []BailianModel{item},
	}
	reference := NormalizeBailianPrices(catalog)
	require.Len(t, reference, 1)
	assert.Equal(t, "CNY", reference[0].SourceCurrency)
	assert.Equal(t, "USD", reference[0].NormalizedCurrency)
}

// 币种无法确认或缺少汇率时必须进入待审核，不能自动发布。
func TestBailianUnconfirmedCurrencyNeedsReview(t *testing.T) {
	item := BailianModel{
		Model: "qwen-unknown",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{
				{Type: "input_token", Price: "10", PriceUnit: "每百万tokens"},
			},
		}},
	}

	unknown := bailianOfficialPricing(item, BailianRegionUnspecified, 7, 100)
	assert.True(t, unknown.NeedsReview)
	assert.Empty(t, unknown.SourceCurrency)
	assert.Empty(t, unknown.NormalizedCurrency)
	assert.Contains(t, unknown.ReviewReasons, "source currency cannot be confirmed")

	noRate := bailianOfficialPricing(item, BailianRegionBeijing, 0, 100)
	assert.True(t, noRate.NeedsReview)
	assert.Contains(t, noRate.ReviewReasons, "CNY quote has no valid USD exchange rate")
}

// Regression: a model can publish multiple explicit cache-creation TTLs.
// The 5-minute price is the executable default, while 1h/12h remain separate
// dimensions and raw components; different TTL prices must not conflict.
func TestBailianCacheCreation5mPreferredOver1h(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	item := BailianModel{Model: "qwen4-max", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "input_token", Price: "10", PriceUnit: "每百万tokens"},
			{Type: "output_token", Price: "30", PriceUnit: "每百万tokens"},
			{Type: "input_token_cache_creation_5m", Price: "12.5", PriceUnit: "每百万tokens"},
			{Type: "input_token_cache_creation_1h", Price: "20", PriceUnit: "每百万tokens"},
		},
	}}}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
	require.False(t, view.NeedsReview, "5m/1h cache-creation pair must not block the row")
	require.Len(t, bailianTestTiers(view), 1)
	tier := bailianTestTiers(view)[0]
	require.NotNil(t, tier.CreateCachePerMillionUSD)
	require.NotNil(t, tier.CreateCache1hPerMillionUSD)
	assert.InDelta(t, 12.5, tier.CreateCachePerMillionUSD.Float64(), 1e-9, "5m is the executable default")
	assert.InDelta(t, 20, tier.CreateCache1hPerMillionUSD.Float64(), 1e-9, "1h remains a separate dimension")
	assert.Len(t, tier.RawComponents, 4, "both cache-creation prices stay auditable")

	internal := bailianInternalPricing(view)
	require.NotEmpty(t, internal, "a flagship model with clear input/output prices must have a channel price")
	assert.Contains(t, internal, `"create_cache_per_million_usd":12.5`)
}

func TestBailianCacheCreationOrderIndependent(t *testing.T) {
	previousRate := operation_setting.USDExchangeRate
	operation_setting.USDExchangeRate = 1
	t.Cleanup(func() { operation_setting.USDExchangeRate = previousRate })

	// 1h published before 5m: 5m must still win the executable default.
	item := BailianModel{Model: "qwen4-max", Prices: []BailianPriceRange{{
		RangeName: "Default",
		Prices: []BailianPrice{
			{Type: "input_token", Price: "10", PriceUnit: "每百万tokens"},
			{Type: "output_token", Price: "30", PriceUnit: "每百万tokens"},
			{Type: "input_token_cache_creation_12h", Price: "30", PriceUnit: "每百万tokens"},
			{Type: "input_token_cache_creation_1h", Price: "20", PriceUnit: "每百万tokens"},
			{Type: "input_token_cache_creation_5m", Price: "12.5", PriceUnit: "每百万tokens"},
		},
	}}}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
	require.False(t, view.NeedsReview)
	require.NotNil(t, bailianTestTiers(view)[0].CreateCachePerMillionUSD)
	tier := bailianTestTiers(view)[0]
	assert.InDelta(t, 12.5, tier.CreateCachePerMillionUSD.Float64(), 1e-9)
	require.NotNil(t, tier.CreateCache1hPerMillionUSD)
	require.NotNil(t, tier.CreateCache12hPerMillionUSD)
	assert.InDelta(t, 20, tier.CreateCache1hPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 30, tier.CreateCache12hPerMillionUSD.Float64(), 1e-9)
	assert.NotEmpty(t, bailianInternalPricing(view))
}

func setupBailianRejudgeTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.ChannelModelPricing{}, &model.ChannelPricingHistory{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
	return db
}

func bailianRejudgeNormalizedPricing(t *testing.T, priceKind string, source string, reasons []string) string {
	t.Helper()
	input := model.MoneyFromFloat(1)
	output := model.MoneyFromFloat(2)
	raw := model.MoneyFromFloat(10)
	view := model.ChannelOfficialPricing{
		Currency:           "CNY",
		NormalizedCurrency: "USD",
		Unit:               "per_1m_token",
		PriceKind:          priceKind,
		Source:             source,
		FetchedAt:          1,
		NeedsReview:        true,
		ReviewReasons:      reasons,
		Tiers: []model.ChannelPricingTier{{
			RangeName:           "Default",
			Unit:                "per_1m_tokens",
			InputPerMillionUSD:  &input,
			OutputPerMillionUSD: &output,
			RawComponents: []model.ChannelPricingRawComponent{{
				Type: "input_token", RawAmount: raw,
				RawCurrency: "CNY", RawUnit: "每百万tokens",
			}},
		}},
	}
	encoded, err := common.Marshal(view)
	require.NoError(t, err)
	return string(encoded)
}

func insertBailianRejudgeRow(t *testing.T, db *gorm.DB, modelName string, normalized string) model.ChannelModelPricing {
	t.Helper()
	row := model.ChannelModelPricing{
		ChannelId:         1273,
		Provider:          "alibaba-bailian",
		ModelName:         modelName,
		Currency:          "CNY",
		NormalizedPricing: normalized,
		OfficialPricing:   `{}`,
		PricingSource:     "https://help.aliyun.com/zh/model-studio/model-pricing",
		PricingStatus:     model.ChannelPricingStatusNeedsReview,
		FetchedAt:         1,
	}
	require.NoError(t, db.Create(&row).Error)
	return row
}

func TestRejudgeBailianOfficialListCrossCheckDryRunDoesNotWrite(t *testing.T) {
	db := setupBailianRejudgeTestDB(t)
	seedBailianBatchPricingConfig(t, 1273, BatchPricingBasisOfficial, BatchPricingModeDiscount, 1)
	normalized := bailianRejudgeNormalizedPricing(t, "OFFICIAL_LIST",
		"https://help.aliyun.com/zh/model-studio/model-pricing",
		[]string{bailianCrossCheckInputDisagreementReason})
	insertBailianRejudgeRow(t, db, "qwen-dry-run", normalized)

	result, err := RejudgeBailianOfficialListCrossCheck(1273, false)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Scanned)
	assert.Equal(t, 1, result.Eligible)
	assert.Equal(t, []string{"qwen-dry-run"}, result.WouldApply)
	assert.Empty(t, result.Rejudged)

	var row model.ChannelModelPricing
	require.NoError(t, db.Where("model_name = ?", "qwen-dry-run").First(&row).Error)
	assert.Equal(t, model.ChannelPricingStatusNeedsReview, row.PricingStatus)
	assert.Empty(t, row.InternalPricing)
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(row.NormalizedPricing, &view))
	assert.True(t, view.NeedsReview)
}

func TestRejudgeBailianOfficialListCrossCheckRestoresConfiguredPrice(t *testing.T) {
	db := setupBailianRejudgeTestDB(t)
	seedBailianBatchPricingConfig(t, 1273, BatchPricingBasisOfficial, BatchPricingModeDiscount, 1)
	normalized := bailianRejudgeNormalizedPricing(t, "OFFICIAL_LIST",
		"https://help.aliyun.com/zh/model-studio/model-pricing",
		[]string{bailianCrossCheckInputDisagreementReason})
	insertBailianRejudgeRow(t, db, "qwen-restored", normalized)

	result, err := RejudgeBailianOfficialListCrossCheck(1273, true)
	require.NoError(t, err)
	assert.Equal(t, []string{"qwen-restored"}, result.Rejudged)
	assert.Empty(t, result.Skipped)

	var row model.ChannelModelPricing
	require.NoError(t, db.Where("model_name = ?", "qwen-restored").First(&row).Error)
	assert.Equal(t, model.ChannelPricingStatusConfigured, row.PricingStatus)
	assert.Equal(t, model.ChannelPricingOwnerBatch, row.PricingOwner,
		"H2：重新裁决也必须由 batch_pricing_config 写下销售价")
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(row.NormalizedPricing, &view))
	assert.False(t, view.NeedsReview)
	assert.Empty(t, view.ReviewReasons)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	require.NotNil(t, internal.InputUSDPerMillion)
	// 恢复后的售价同样由已保存规则生成，而不是目录默认价或审核修复逻辑。
	assert.InDelta(t, 1.0, internal.InputUSDPerMillion.Float64(), 1e-9)
	assert.Equal(t, "batch", internal.Source)
}

func TestRejudgeBailianOfficialListCrossCheckKeepsIndependentReviewReason(t *testing.T) {
	db := setupBailianRejudgeTestDB(t)
	normalized := bailianRejudgeNormalizedPricing(t, "OFFICIAL_LIST",
		"https://help.aliyun.com/zh/model-studio/model-pricing",
		[]string{bailianCrossCheckInputDisagreementReason, "catalog lists no price"})
	insertBailianRejudgeRow(t, db, "qwen-other-review", normalized)

	result, err := RejudgeBailianOfficialListCrossCheck(1273, true)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Eligible)
	assert.Empty(t, result.Rejudged)

	var row model.ChannelModelPricing
	require.NoError(t, db.Where("model_name = ?", "qwen-other-review").First(&row).Error)
	assert.Equal(t, model.ChannelPricingStatusNeedsReview, row.PricingStatus)
	assert.Empty(t, row.InternalPricing)
}

func TestRejudgeBailianOfficialListCrossCheckSkipsDerivedPricing(t *testing.T) {
	db := setupBailianRejudgeTestDB(t)
	normalized := bailianRejudgeNormalizedPricing(t, "BILLING_EXPRESSION", "bailian-channel",
		[]string{bailianCrossCheckInputDisagreementReason})
	insertBailianRejudgeRow(t, db, "qwen-derived", normalized)

	result, err := RejudgeBailianOfficialListCrossCheck(1273, true)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Eligible)
	assert.Empty(t, result.Rejudged)

	var row model.ChannelModelPricing
	require.NoError(t, db.Where("model_name = ?", "qwen-derived").First(&row).Error)
	assert.Equal(t, model.ChannelPricingStatusNeedsReview, row.PricingStatus)
}

// Video task models publish several per-second resolution prices as distinct
// ranges. These are exactly selectable by the plugin's `resolution` usage
// fact, so they must not be flagged as ambiguous mixed-unit / unparseable-
// context prices — that would leave every video model needs_review with an
// empty sale price. This is the root cause of HappyHorse rows staying
// unbillable even after a fresh official-page sync.
func TestBailianVideoResolutionTiersAreNotFalseReview(t *testing.T) {
	item := BailianModel{Model: "happyhorse-1.1-t2v", Prices: []BailianPriceRange{
		{RangeName: "Default|480P", Prices: []BailianPrice{
			{Type: "video_ratio_480p", Price: "0.45", PriceUnit: "每秒", Currency: "CNY"},
		}},
		{RangeName: "Default|720P", Prices: []BailianPrice{
			{Type: "video_ratio_720p", Price: "0.9", PriceUnit: "每秒", Currency: "CNY"},
		}},
		{RangeName: "Default|1080P", Prices: []BailianPrice{
			{Type: "video_ratio_1080p", Price: "1.2", PriceUnit: "每秒", Currency: "CNY"},
		}},
	}}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 7, 1700000000)
	assert.NotContains(t, view.ReviewReasons, "mixed price units across tiers need manual pricing")
	assert.NotContains(t, view.ReviewReasons, "context tier ranges could not be parsed")
	assert.False(t, view.NeedsReview, "resolution tiers are executable, review=%v", view.ReviewReasons)

	encoded := bailianInternalPricing(view)
	require.NotEmpty(t, encoded, "resolution tiers must produce a sale price")
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(encoded, &internal))
	assert.Contains(t, internal.BillingExpr, `u("resolution")`)
}

// Thinking-cache TTL prices must not suppress normal cache-write dimensions.
func TestBailianThinkingCacheTTLDoesNotMaskNormalCacheTTL(t *testing.T) {
	item := BailianModel{
		Model: "qwen-thinking-cache",
		Prices: []BailianPriceRange{{
			RangeName: "Default",
			Prices: []BailianPrice{
				{Type: "input_token", Price: "10", PriceUnit: "每百万tokens"},
				{Type: "output_token", Price: "30", PriceUnit: "每百万tokens"},
				{Type: "thinking_input_token_cache_creation_5m", Price: "4", PriceUnit: "每百万tokens"},
				{Type: "input_token_cache_creation_1h", Price: "20", PriceUnit: "每百万tokens"},
			},
		}},
	}
	view := bailianOfficialPricing(item, BailianRegionBeijing, 1, 100)
	require.False(t, view.NeedsReview)
	require.Len(t, bailianTestTiers(view), 1)
	tier := bailianTestTiers(view)[0]
	require.NotNil(t, tier.ThinkingCreateCachePerMillionUSD)
	require.NotNil(t, tier.CreateCache1hPerMillionUSD)
	require.NotNil(t, tier.CreateCachePerMillionUSD)
	assert.InDelta(t, 4, tier.ThinkingCreateCachePerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 20, tier.CreateCache1hPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, 20, tier.CreateCachePerMillionUSD.Float64(), 1e-9)
}

func bailianEvidenceForDimension(evidence map[string]model.OfficialPriceEvidence, dimension model.OfficialPriceDimension) (model.OfficialPriceEvidence, bool) {
	for _, item := range evidence {
		if item.Dimension == dimension {
			return item, true
		}
	}
	return model.OfficialPriceEvidence{}, false
}

// Bailian price rows must be keyed by the served alias while the quote is
// sourced from the final upstream model identity in model_mapping.
func TestBailianPricingRecordsResolvesChannelModelMapping(t *testing.T) {
	catalog := &BailianCatalog{
		ChannelID: 31, Region: BailianRegionBeijing,
		FetchedAt: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		Models: []BailianModel{{
			Model: "qwen-plus", Provider: "qwen",
			Prices: []BailianPriceRange{{
				RangeName: "Default",
				Prices: []BailianPrice{{
					Type: "input_token", Price: "2.5",
					PriceUnit: "每百万tokens", Currency: "CNY",
				}},
			}},
		}},
	}
	records := BailianPricingRecords(
		catalog,
		[]string{"selling-alias"},
		`{"selling-alias":"middle-alias","middle-alias":"qwen-plus"}`,
	)
	require.Len(t, records, 1, "a mapped selling alias must retain its upstream price")
	assert.Equal(t, "selling-alias", records[0].ModelName)
	assert.Equal(t, "qwen", records[0].ModelProvider)
	assert.Contains(t, records[0].OfficialPricing, "qwen-plus",
		"raw source data must preserve the actual upstream catalogue identity")
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &view))
	require.NotEmpty(t, view.Tiers)
	require.NotNil(t, view.Tiers[0].InputPerMillionUSD)
}
