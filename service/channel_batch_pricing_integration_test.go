package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"gorm.io/gorm"
)

func setupBatchPricingDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.ChannelModelPricing{}, &model.ChannelPricingHistory{}, &model.Option{}, &model.PricingRelease{}))
	previous := model.DB
	model.DB = db
	model.InvalidateChannelPricingCache()
	t.Cleanup(func() {
		model.DB = previous
		model.InvalidateChannelPricingCache()
	})
}

func batchOfficialRecord(channelID int, modelName string) model.ChannelOfficialPricingRecord {
	input, output := 3.0, 6.0
	normalized := model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		Tiers: []model.ChannelPricingTier{{
			RangeName:           "Default",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
			Unit:                "per_1m_token",
		}},
	}
	encoded, _ := common.Marshal(normalized)
	return model.ChannelOfficialPricingRecord{
		ChannelId:         channelID,
		Provider:          "test",
		ModelName:         modelName,
		Currency:          "USD",
		OfficialPricing:   `{}`,
		NormalizedPricing: string(encoded),
		Source:            "test",
		FetchedAt:         100,
	}
}

func TestApplyChannelBatchPricingWritesOnlyTargetChannelAndPrefix(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchOfficialRecord(1, "gpt-a"),
		batchOfficialRecord(1, "claude-a"),
		batchOfficialRecord(2, "gpt-a"),
	})
	require.NoError(t, err)

	// Dry run reports matches but writes nothing.
	preview, err := ApplyChannelBatchPricingWithOptions(1, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.6,
		ModelPrefixes: []string{"gpt-"}, DryRun: true,
	})
	require.NoError(t, err)
	require.Equal(t, 1, preview.Updated)
	_, billable := model.ResolveChannelBillingPricing(1, "gpt-a")
	require.False(t, billable, "dry run must not write")

	applied, err := ApplyChannelBatchPricingWithOptions(1, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.6,
		ModelPrefixes: []string{"gpt-"}, DryRun: false,
	})
	require.NoError(t, err)
	require.Equal(t, 1, applied.Updated)

	pricing, ok := model.ResolveChannelBillingPricing(1, "gpt-a")
	require.True(t, ok)
	assert.InDelta(t, 0.9, pricing.ModelRatio, 1e-9) // $3 * 0.6 / 2
	assert.InDelta(t, 2.0, *pricing.CompletionRatio, 1e-9)

	// The non-matching model on the same channel and the same model on another
	// channel stay unbillable.
	if _, ok := model.ResolveChannelBillingPricing(1, "claude-a"); ok {
		t.Fatal("prefix scope must not price claude-a")
	}
	if _, ok := model.ResolveChannelBillingPricing(2, "gpt-a"); ok {
		t.Fatal("another channel must not inherit the price")
	}
}

func TestApplyChannelBatchPricingSupportsFixedAmountAndFixedPrice(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchOfficialRecord(3, "gpt-fixed"),
	})
	require.NoError(t, err)

	_, err = ApplyChannelBatchPricingWithOptions(3, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeAdd, Value: 1,
	})
	require.NoError(t, err)
	pricing, ok := model.ResolveChannelBillingPricing(3, "gpt-fixed")
	require.True(t, ok)
	assert.InDelta(t, 2.0, pricing.ModelRatio, 1e-9) // ($3 + 1) / 2

	_, err = ApplyChannelBatchPricingWithOptions(3, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeFixed, Value: 4,
	})
	require.NoError(t, err)
	pricing, ok = model.ResolveChannelBillingPricing(3, "gpt-fixed")
	require.True(t, ok)
	assert.InDelta(t, 2.0, pricing.ModelRatio, 1e-9) // fixed $4 / 2
}

func TestApplyChannelBatchPricingSupportsPerSecondAndCurrentBasis(t *testing.T) {
	setupBatchPricingDB(t)
	perSecond := 0.08
	normalized, _ := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_second",
		Tiers: []model.ChannelPricingTier{{
			RangeName: "video", PerUnitUSD: model.MoneyFromFloatPtr(&perSecond), Unit: "per_second",
		}},
	})
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		{
			ChannelId: 9, Provider: "test", ModelName: "wan-video", Currency: "USD",
			OfficialPricing: `{}`, NormalizedPricing: string(normalized),
			Source: "test", FetchedAt: 100,
		},
		batchOfficialRecord(9, "gpt-plain"),
	})
	require.NoError(t, err)

	result, err := ApplyChannelBatchPricingWithOptions(9, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		Models: []string{"wan-video"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, result.Updated)
	require.NotNil(t, result.Items[0].PerSecondUSD)
	assert.InDelta(t, 0.04, *result.Items[0].PerSecondUSD, 1e-9)
	effective := model.ResolveEffectiveChannelPricing(9, "wan-video")
	require.True(t, effective.Billable)
	require.NotNil(t, effective.Pricing)
	require.True(t, effective.Pricing.UsePerSecond)
	assert.InDelta(t, 0.04, effective.Pricing.PerSecondPrice, 1e-9)
	if _, ok := model.ResolveChannelBillingPricing(9, "wan-video"); ok {
		t.Fatal("the token/per-call accessor must not expose a per-second price")
	}

	// The current basis rebases on the sale price just written.
	result, err = ApplyChannelBatchPricingWithOptions(9, BatchPricingOptions{
		Basis: BatchPricingBasisCurrent, Mode: BatchPricingModeMarkup, Value: 0.1,
		Models: []string{"wan-video", "gpt-plain"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, result.Updated)
	require.Len(t, result.Skipped, 1)
	require.Equal(t, "gpt-plain", result.Skipped[0].ModelName)
	require.Contains(t, result.Skipped[0].Reason, "no current channel price")
	effective = model.ResolveEffectiveChannelPricing(9, "wan-video")
	require.NotNil(t, effective.Pricing)
	assert.InDelta(t, 0.044, effective.Pricing.PerSecondPrice, 1e-9)
}

func TestApplyChannelBatchPricingTargetsSelectedDimensions(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchOfficialRecord(31, "gpt-dimensions"),
	})
	require.NoError(t, err)

	_, err = ApplyChannelBatchPricingWithOptions(31, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		Dimensions: []string{"input"},
	})
	require.NoError(t, err)
	row, err := model.GetChannelModelPricing(31, "gpt-dimensions")
	require.NoError(t, err)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	require.NotNil(t, internal.InputUSDPerMillion)
	require.NotNil(t, internal.OutputUSDPerMillion)
	assert.InDelta(t, 1.5, internal.InputUSDPerMillion.Float64(), 1e-9)
	assert.InDelta(t, 6.0, internal.OutputUSDPerMillion.Float64(), 1e-9, "output must stay at the base price")
	assert.Contains(t, internal.Note, "base 3.0000", "the applied base must be auditable")

	_, err = ApplyChannelBatchPricingWithOptions(31, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		Dimensions: []string{"audio"},
	})
	require.ErrorContains(t, err, "unknown price dimension")
}

func TestApplyChannelBatchPricingReportsMarginAndChange(t *testing.T) {
	setupBatchPricingDB(t)
	input, output := 3.0, 6.0
	purchaseInput, purchaseOutput := 2.0, 4.0
	normalized, _ := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		Tiers: []model.ChannelPricingTier{{
			RangeName: "base", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), OutputPerMillionUSD: model.MoneyFromFloatPtr(&output), Unit: "per_1m_token",
		}},
		ChannelPrice: &model.ChannelPricingTier{
			RangeName: "channel", InputPerMillionUSD: model.MoneyFromFloatPtr(&purchaseInput), OutputPerMillionUSD: model.MoneyFromFloatPtr(&purchaseOutput), Unit: "per_1m_token",
		},
	})
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 21, Provider: "test", ModelName: "gpt-margin", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(normalized), Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)
	require.NoError(t, model.SetChannelInternalPricing(21, "gpt-margin", model.ChannelInternalPricing{
		Mode: model.ChannelPricingModePerMillionTokens, InputUSDPerMillion: model.MoneyFromFloatPtr(&input), OutputUSDPerMillion: model.MoneyFromFloatPtr(&output),
		Note: "batch: seed", Source: "batch",
	}))

	result, err := ApplyChannelBatchPricingWithOptions(21, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5, DryRun: true,
	})
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	item := result.Items[0]
	require.NotNil(t, item.PurchaseUSD)
	assert.Equal(t, 2.0, *item.PurchaseUSD)
	require.NotNil(t, item.PreviousUSD)
	assert.Equal(t, 3.0, *item.PreviousUSD)
	require.NotNil(t, item.ChangePercent)
	assert.InDelta(t, -50, *item.ChangePercent, 1e-9)
	require.NotNil(t, item.MarginUSD)
	assert.InDelta(t, -0.5, *item.MarginUSD, 1e-9)
	require.NotNil(t, item.MarginRate)
	assert.InDelta(t, -1.0/3.0, *item.MarginRate, 1e-9)
}

func TestApplyChannelBatchPricingRejectsStalePreviewVersion(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchOfficialRecord(11, "gpt-versioned"),
	})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(11, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		ModelCategories: []string{"text"}, DryRun: true,
	})
	require.NoError(t, err)
	require.Equal(t, 1, preview.Updated)
	require.NotEmpty(t, preview.Items[0].Version)

	// A re-sync changes the row version after the preview was taken.
	updated := batchOfficialRecord(11, "gpt-versioned")
	updated.NormalizedPricing = `{"currency":"USD","unit":"per_1m_token","tiers":[
		{"range_name":"Default","input_per_million_usd":5,"output_per_million_usd":10,"unit":"per_1m_token"}]}`
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{updated})
	require.NoError(t, err)

	applied, err := ApplyChannelBatchPricingWithOptions(11, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		ModelCategories:  []string{"text"},
		ExpectedVersions: map[string]string{"gpt-versioned": preview.Items[0].Version},
	})
	require.NoError(t, err)
	require.Zero(t, applied.Updated)
	require.Equal(t, []string{"gpt-versioned|test|||"}, applied.Conflicts)
	require.Contains(t, applied.Skipped[0].Reason, "re-run the preview")

	// Re-previewing against the new version applies cleanly.
	fresh, err := ApplyChannelBatchPricingWithOptions(11, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		ModelCategories: []string{"text"}, DryRun: true,
	})
	require.NoError(t, err)
	_, err = ApplyChannelBatchPricingWithOptions(11, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		ModelCategories:  []string{"text"},
		ExpectedVersions: map[string]string{"gpt-versioned": fresh.Items[0].Version},
	})
	require.NoError(t, err)
	pricing, ok := model.ResolveChannelBillingPricing(11, "gpt-versioned")
	require.True(t, ok)
	assert.InDelta(t, 1.25, pricing.ModelRatio, 1e-9) // $5 * 0.5 / 2
}

func TestApplyChannelBatchPricingHonorsCategoryAndManualPriority(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		batchOfficialRecord(4, "gpt-chat"),
		batchOfficialRecord(4, "qwen-image-plus"),
	})
	require.NoError(t, err)

	// Category scope only touches image models.
	result, err := ApplyChannelBatchPricingWithOptions(4, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		ModelCategories: []string{"image"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, result.Updated)
	if _, ok := model.ResolveChannelBillingPricing(4, "gpt-chat"); ok {
		t.Fatal("text model must not match the image category")
	}

	// A hand-edited price outranks a later batch rule.
	input, output := 1.25, 2.5
	require.NoError(t, model.SetChannelInternalPricing(4, "gpt-chat", model.ChannelInternalPricing{
		Mode: model.ChannelPricingModePerMillionTokens, InputUSDPerMillion: model.MoneyFromFloatPtr(&input), OutputUSDPerMillion: model.MoneyFromFloatPtr(&output),
	}))
	_, err = ApplyChannelBatchPricingWithOptions(4, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
	})
	require.NoError(t, err)
	pricing, ok := model.ResolveChannelBillingPricing(4, "gpt-chat")
	require.True(t, ok)
	assert.InDelta(t, 0.625, pricing.ModelRatio, 1e-9) // manual $1.25 / 2

	// Explicit opt-in replaces the manual price; batch-owned rows keep updating.
	_, err = ApplyChannelBatchPricingWithOptions(4, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		OverwriteManual: true,
	})
	require.NoError(t, err)
	pricing, ok = model.ResolveChannelBillingPricing(4, "gpt-chat")
	require.True(t, ok)
	assert.InDelta(t, 0.75, pricing.ModelRatio, 1e-9) // $3 * 0.5 / 2
}

func TestApplyChannelBatchPricingSupportsPerMinute(t *testing.T) {
	setupBatchPricingDB(t)
	perMinute := 6.0
	normalized, err := common.Marshal(model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_minute",
		Tiers: []model.ChannelPricingTier{{
			RangeName: "Default", Unit: "per_minute", PerUnitUSD: model.MoneyFromFloatPtr(&perMinute),
		}},
	})
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 5, Provider: "uter", ModelName: "video-per-minute", Currency: "USD",
		NormalizedPricing: string(normalized), Source: "uter-official",
	}})
	require.NoError(t, err)

	result, err := ApplyChannelBatchPricingWithOptions(5, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeMultiply, Value: 0.5,
	})
	require.NoError(t, err)
	require.Equal(t, 1, result.Updated)
	require.NotNil(t, result.Items[0].PerMinuteUSD)
	assert.InDelta(t, 3.0, *result.Items[0].PerMinuteUSD, 1e-9)

	effective := model.ResolveEffectiveChannelPricing(5, "video-per-minute")
	require.True(t, effective.Billable)
	require.True(t, effective.Pricing.UsePerSecond)
	assert.InDelta(t, 0.05, effective.Pricing.PerSecondPrice, 1e-9)
}

func seedMarginRow(t *testing.T, channelID int, modelName string, purchase, sale [4]float64) {
	t.Helper()
	pInput, pOutput, pCache, pCacheWrite := purchase[0], purchase[1], purchase[2], purchase[3]
	normalized := model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		ChannelPrice: &model.ChannelPricingTier{
			RangeName: "Default", Unit: "per_1m_token",
			InputPerMillionUSD: model.MoneyFromFloatPtr(&pInput), OutputPerMillionUSD: model.MoneyFromFloatPtr(&pOutput),
			CachePerMillionUSD: model.MoneyFromFloatPtr(&pCache), CreateCachePerMillionUSD: model.MoneyFromFloatPtr(&pCacheWrite),
		},
	}
	encoded, _ := common.Marshal(normalized)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: channelID, Provider: "test", ModelName: modelName,
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(encoded),
		Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)
	sInput, sOutput, sCache, sCacheWrite := sale[0], sale[1], sale[2], sale[3]
	require.NoError(t, model.SetChannelInternalPricingFor(model.ChannelPricingIdentity{
		ChannelId: channelID, Provider: "test", ModelName: modelName,
	}, model.ChannelInternalPricing{
		Mode:               model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: model.MoneyFromFloatPtr(&sInput), OutputUSDPerMillion: model.MoneyFromFloatPtr(&sOutput),
		CacheUSDPerMillion: model.MoneyFromFloatPtr(&sCache), CreateCacheUSDPerMillion: model.MoneyFromFloatPtr(&sCacheWrite),
		Source: "manual",
	}))
}

func TestBatchPricingPartialSkipsOnlyTheLossDimension(t *testing.T) {
	setupBatchPricingDB(t)
	seedMarginRow(t, 9, "good-model", [4]float64{1, 2, 0.1, 0.2}, [4]float64{1.2, 2.4, 0.12, 0.24})
	seedMarginRow(t, 9, "bad-cache-model", [4]float64{1, 2, 0.1, 0.2}, [4]float64{1.2, 2.4, 0.08, 0.24})

	minMargin := 0.1
	result, err := ApplyChannelBatchPricingWithOptions(9, BatchPricingOptions{
		Models: []string{"good-model", "bad-cache-model"},
		Basis:  BatchPricingBasisCurrent, Mode: BatchPricingModeMarkup, Value: 0.1,
		MinMarginRate: &minMargin, ProtectionMode: BatchProtectionModePartial,
		OverwriteManual: true,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, result.Blocked)
	require.Len(t, result.Skipped, 1)
	assert.Equal(t, "bad-cache-model", result.Skipped[0].ModelName)
	assert.Contains(t, result.Skipped[0].Reason, "cache_read")

	var bad []model.ChannelModelPricing
	require.NoError(t, model.DB.Where("channel_id = ? AND model_name = ?", 9, "bad-cache-model").Find(&bad).Error)
	require.Len(t, bad, 1)
	assert.Contains(t, bad[0].InternalPricing, `"source":"manual"`, "a blocked model must not be overwritten")

	var good []model.ChannelModelPricing
	require.NoError(t, model.DB.Where("channel_id = ? AND model_name = ?", 9, "good-model").Find(&good).Error)
	require.Len(t, good, 1)
	assert.Contains(t, good[0].InternalPricing, `"source":"batch"`)
}

func TestBatchPricingStrictBlocksEveryWrite(t *testing.T) {
	setupBatchPricingDB(t)
	seedMarginRow(t, 11, "good-model", [4]float64{1, 2, 0.1, 0.2}, [4]float64{1.2, 2.4, 0.12, 0.24})
	seedMarginRow(t, 11, "bad-cache-model", [4]float64{1, 2, 0.1, 0.2}, [4]float64{1.2, 2.4, 0.08, 0.24})

	minMargin := 0.1
	result, err := ApplyChannelBatchPricingWithOptions(11, BatchPricingOptions{
		Models: []string{"good-model", "bad-cache-model"},
		Basis:  BatchPricingBasisCurrent, Mode: BatchPricingModeMarkup, Value: 0.1,
		MinMarginRate: &minMargin, ProtectionMode: BatchProtectionModeStrict,
		OverwriteManual: true,
	})
	require.NoError(t, err)
	assert.Equal(t, 0, result.Updated)
	assert.Equal(t, 1, result.Blocked)
	require.Len(t, result.Skipped, 2, "strict mode must explain every model it held back")

	var good []model.ChannelModelPricing
	require.NoError(t, model.DB.Where("channel_id = ? AND model_name = ?", 11, "good-model").Find(&good).Error)
	require.Len(t, good, 1)
	assert.Contains(t, good[0].InternalPricing, `"source":"manual"`)
}

func TestBatchPricingApprovalRequiresNoteAndRecordsSource(t *testing.T) {
	setupBatchPricingDB(t)
	seedMarginRow(t, 13, "bad-cache-model", [4]float64{1, 2, 0.1, 0.2}, [4]float64{1.2, 2.4, 0.08, 0.24})

	minMargin := 0.1
	blocked, err := ApplyChannelBatchPricingWithOptions(13, BatchPricingOptions{
		Models: []string{"bad-cache-model"},
		Basis:  BatchPricingBasisCurrent, Mode: BatchPricingModeMarkup, Value: 0.1,
		MinMarginRate: &minMargin, ProtectionMode: BatchProtectionModeApproval,
		OverwriteManual: true,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, blocked.Blocked)
	require.Len(t, blocked.Skipped, 1)
	assert.Contains(t, blocked.Skipped[0].Reason, "approval note")

	approved, err := ApplyChannelBatchPricingWithOptions(13, BatchPricingOptions{
		Models: []string{"bad-cache-model"},
		Basis:  BatchPricingBasisCurrent, Mode: BatchPricingModeMarkup, Value: 0.1,
		MinMarginRate: &minMargin, ProtectionMode: BatchProtectionModeApproval,
		ApprovalNote: "finance approved campaign pricing", OverwriteManual: true,
	})
	require.NoError(t, err)
	assert.Equal(t, 0, approved.Blocked, "skipped=%+v", approved.Skipped)

	var rows []model.ChannelModelPricing
	require.NoError(t, model.DB.Where("channel_id = ? AND model_name = ?", 13, "bad-cache-model").Find(&rows).Error)
	require.Len(t, rows, 1)
	assert.Contains(t, rows[0].InternalPricing, `"source":"batch"`)
	assert.Contains(t, rows[0].InternalPricing, "approved: finance approved campaign pricing")

	history, err := model.ListChannelPricingHistory(13, 10)
	require.NoError(t, err)
	require.NotEmpty(t, history)
	assert.Equal(t, "batch-approved", history[0].Source)
}

func TestBatchPricingRejectsInvalidProtectionOptions(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := ApplyChannelBatchPricingWithOptions(1, BatchPricingOptions{
		Basis: BatchPricingBasisCurrent, Mode: BatchPricingModeNone,
		ProtectionMode: "yolo",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "protection mode")

	negative := -0.1
	_, err = ApplyChannelBatchPricingWithOptions(1, BatchPricingOptions{
		Basis: BatchPricingBasisCurrent, Mode: BatchPricingModeNone,
		MinMarginRate: &negative,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "minimum margin rate")
}

func seedTieredSaleRow(t *testing.T, channelID int, modelName string, saleInput [2]float64) {
	t.Helper()
	purchaseInput1, purchaseOutput1 := 1.0, 4.0
	purchaseInput2, purchaseOutput2 := 2.0, 8.0
	normalized := model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		ChannelPriceTiers: []model.ChannelPricingTier{
			{RangeName: "0-32k", MaxInputTokens: 32 * 1024, Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&purchaseInput1), OutputPerMillionUSD: model.MoneyFromFloatPtr(&purchaseOutput1)},
			{RangeName: "32k-128k", MinInputTokens: 32 * 1024, MaxInputTokens: 128 * 1024, Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&purchaseInput2), OutputPerMillionUSD: model.MoneyFromFloatPtr(&purchaseOutput2)},
		},
	}
	encoded, _ := common.Marshal(normalized)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: channelID, Provider: "test", ModelName: modelName,
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(encoded),
		Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)

	saleOutput1, saleOutput2 := saleInput[0]*4, saleInput[1]*4
	require.NoError(t, model.SetChannelInternalPricingFor(model.ChannelPricingIdentity{
		ChannelId: channelID, Provider: "test", ModelName: modelName,
	}, model.ChannelInternalPricing{
		Mode: model.ChannelPricingModeTieredTable,
		Tiers: []model.ChannelInternalPricingTier{
			{RangeName: "0-32k", MaxInputTokens: 32 * 1024, Unit: "per_1m_token", InputUSDPerMillion: model.MoneyFromFloatPtr(&saleInput[0]), OutputUSDPerMillion: model.MoneyFromFloatPtr(&saleOutput1)},
			{RangeName: "32k-128k", MinInputTokens: 32 * 1024, MaxInputTokens: 128 * 1024, Unit: "per_1m_token", InputUSDPerMillion: model.MoneyFromFloatPtr(&saleInput[1]), OutputUSDPerMillion: model.MoneyFromFloatPtr(&saleOutput2)},
		},
		Source: "manual",
	}))
}

func TestBatchPricingScalesTieredSalePrices(t *testing.T) {
	setupBatchPricingDB(t)
	seedTieredSaleRow(t, 21, "tiered-model", [2]float64{1.2, 2.4})

	result, err := ApplyChannelBatchPricingWithOptions(21, BatchPricingOptions{
		Models: []string{"tiered-model"},
		Basis:  BatchPricingBasisCurrent, Mode: BatchPricingModeMarkup, Value: 0.1,
		OverwriteManual: true,
	})
	require.NoError(t, err)
	require.Equal(t, 1, result.Updated)
	require.Len(t, result.Items, 1)
	require.Len(t, result.Items[0].Tiers, 2)
	assert.InDelta(t, 1.32, *result.Items[0].Tiers[0].InputUSD, 1e-9)
	assert.InDelta(t, 2.64, *result.Items[0].Tiers[1].InputUSD, 1e-9)

	row, err := model.GetChannelModelPricingFor(model.ChannelPricingIdentity{
		ChannelId: 21, Provider: "test", ModelName: "tiered-model",
	})
	require.NoError(t, err)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	assert.Equal(t, model.ChannelPricingModeTieredTable, internal.Mode)
	require.Len(t, internal.Tiers, 2)
	assert.InDelta(t, 1.32, internal.Tiers[0].InputUSDPerMillion.Float64(), 1e-9)

	effective := model.ResolveEffectiveChannelPricingFor(model.ChannelPricingIdentity{
		ChannelId: 21, Provider: "test", ModelName: "tiered-model",
	})
	require.True(t, effective.Billable)
	require.NotNil(t, effective.Pricing)
	assert.Contains(t, effective.Pricing.BillingExpr, "len <= 32768")
}

func TestBatchPricingTieredMarginBlocksLossBand(t *testing.T) {
	setupBatchPricingDB(t)
	seedTieredSaleRow(t, 23, "tiered-model", [2]float64{1.2, 1.5})

	minMargin := 0.1
	result, err := ApplyChannelBatchPricingWithOptions(23, BatchPricingOptions{
		Models: []string{"tiered-model"},
		Basis:  BatchPricingBasisCurrent, Mode: BatchPricingModeNone,
		OverwriteManual: true, MinMarginRate: &minMargin,
		ProtectionMode: BatchProtectionModePartial,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, result.Blocked)
	require.Len(t, result.Skipped, 1)
	assert.Contains(t, result.Skipped[0].Reason, "32k-128k/input")
}

func seedAudioMarginRow(t *testing.T, channelID int, modelName string, saleAudio float64) {
	t.Helper()
	pInput, pOutput, pAudioIn, pAudioOut := 1.0, 2.0, 0.1, 0.2
	normalized := model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		ChannelPrice: &model.ChannelPricingTier{
			RangeName: "Default", Unit: "per_1m_token",
			InputPerMillionUSD: model.MoneyFromFloatPtr(&pInput), OutputPerMillionUSD: model.MoneyFromFloatPtr(&pOutput),
			AudioInputPerMillionUSD: model.MoneyFromFloatPtr(&pAudioIn), AudioOutputPerMillionUSD: model.MoneyFromFloatPtr(&pAudioOut),
		},
	}
	encoded, _ := common.Marshal(normalized)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: channelID, Provider: "test", ModelName: modelName,
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(encoded),
		Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)

	sInput, sOutput := 1.2, 2.4
	sAudioOut := saleAudio * 2
	require.NoError(t, model.SetChannelInternalPricingFor(model.ChannelPricingIdentity{
		ChannelId: channelID, Provider: "test", ModelName: modelName,
	}, model.ChannelInternalPricing{
		Mode:               model.ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: model.MoneyFromFloatPtr(&sInput), OutputUSDPerMillion: model.MoneyFromFloatPtr(&sOutput),
		AudioInputUSDPerMillion: model.MoneyFromFloatPtr(&saleAudio), AudioOutputUSDPerMillion: model.MoneyFromFloatPtr(&sAudioOut),
		Source: "manual",
	}))
}

func TestBatchPricingScalesAudioDimension(t *testing.T) {
	setupBatchPricingDB(t)
	seedAudioMarginRow(t, 31, "audio-model", 0.12)

	result, err := ApplyChannelBatchPricingWithOptions(31, BatchPricingOptions{
		Models: []string{"audio-model"},
		Basis:  BatchPricingBasisCurrent, Mode: BatchPricingModeMarkup, Value: 0.1,
		OverwriteManual: true,
	})
	require.NoError(t, err)
	require.Equal(t, 1, result.Updated)
	require.Len(t, result.Items, 1)
	require.NotNil(t, result.Items[0].AudioInputUSD)
	assert.InDelta(t, 0.132, *result.Items[0].AudioInputUSD, 1e-9)

	effective := model.ResolveEffectiveChannelPricingFor(model.ChannelPricingIdentity{
		ChannelId: 31, Provider: "test", ModelName: "audio-model",
	})
	require.True(t, effective.Billable)
	require.NotNil(t, effective.Pricing.AudioRatio)
	assert.InDelta(t, 0.1, *effective.Pricing.AudioRatio, 1e-9)
}

func TestBatchPricingBlocksAudioLoss(t *testing.T) {
	setupBatchPricingDB(t)
	seedAudioMarginRow(t, 33, "audio-model", 0.09)

	minMargin := 0.1
	result, err := ApplyChannelBatchPricingWithOptions(33, BatchPricingOptions{
		Models: []string{"audio-model"},
		Basis:  BatchPricingBasisCurrent, Mode: BatchPricingModeNone,
		OverwriteManual: true, MinMarginRate: &minMargin,
		ProtectionMode: BatchProtectionModePartial,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, result.Blocked)
	require.Len(t, result.Skipped, 1)
	assert.Contains(t, result.Skipped[0].Reason, "audio_input")
}

func TestBatchPricingScalesThinkingAndImageDimensions(t *testing.T) {
	setupBatchPricingDB(t)
	input, output, image, thinkingOut := 3.0, 6.0, 1.5, 9.0
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		Tiers: []model.ChannelPricingTier{{
			RangeName: "Default", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
			ImageInputPerMillionUSD: model.MoneyFromFloatPtr(&image), ThinkingOutputPerMillionUSD: model.MoneyFromFloatPtr(&thinkingOut),
			Unit: "per_1m_token",
		}},
	}
	encoded, _ := common.Marshal(normalized)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 41, Provider: "test", ModelName: "omni-model", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)

	result, err := ApplyChannelBatchPricingWithOptions(41, BatchPricingOptions{
		Models: []string{"omni-model"},
		Basis:  BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		Dimensions: []string{"thinking_output"}, DryRun: false,
	})
	require.NoError(t, err)
	require.Equal(t, 1, result.Updated)
	require.Len(t, result.Items, 1)
	item := result.Items[0]
	require.NotNil(t, item.InputUSD)
	assert.InDelta(t, 3.0, *item.InputUSD, 1e-9, "unselected dimensions keep the base price")
	require.NotNil(t, item.ImageInputUSD)
	assert.InDelta(t, 1.5, *item.ImageInputUSD, 1e-9)
	require.NotNil(t, item.ThinkingOutputUSD)
	assert.InDelta(t, 4.5, *item.ThinkingOutputUSD, 1e-9)

	row, err := model.GetChannelModelPricing(41, "omni-model")
	require.NoError(t, err)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	require.NotNil(t, internal.ThinkingOutputUSDPerMillion)
	assert.InDelta(t, 4.5, internal.ThinkingOutputUSDPerMillion.Float64(), 1e-9)

	effective := model.ResolveEffectiveChannelPricingFor(model.ChannelPricingIdentity{
		ChannelId: 41, Provider: "test", ModelName: "omni-model",
	})
	require.True(t, effective.Billable)
	assert.Contains(t, effective.Pricing.BillingExpr, "rt > 0 ? 4.5 : 6")
}

func TestBatchPricingUsesContractCostAndMarksVerification(t *testing.T) {
	setupBatchPricingDB(t)
	input, output, quote := 2.0, 4.0, 1.5
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		Tiers:        []model.ChannelPricingTier{{RangeName: "base", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), OutputPerMillionUSD: model.MoneyFromFloatPtr(&output), Unit: "per_1m_token"}},
		ChannelPrice: &model.ChannelPricingTier{RangeName: "quote", InputPerMillionUSD: model.MoneyFromFloatPtr(&quote), Unit: "per_1m_token"},
	}
	encoded, _ := common.Marshal(normalized)
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 51, Provider: "test", ModelName: "contract-model", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "test", FetchedAt: 1,
	}})
	require.NoError(t, err)
	identity := model.ChannelPricingIdentity{ChannelId: 51, Provider: "test", ModelName: "contract-model"}
	require.NoError(t, model.SetChannelInternalPricingFor(identity, model.ChannelInternalPricing{
		Mode: model.ChannelPricingModePerMillionTokens, InputUSDPerMillion: model.MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: model.MoneyFromFloatPtr(&output), Source: "manual", UpdatedAt: 2,
	}))
	contractInput, contractOutput := 1.0, 2.0
	require.NoError(t, model.SetChannelPurchaseCostFor(identity, model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:               model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: model.MoneyFromFloatPtr(&contractInput), OutputUSDPerMillion: model.MoneyFromFloatPtr(&contractOutput),
		},
		Verified: true, Source: "contract",
	}))

	result, err := ApplyChannelBatchPricingWithOptions(51, BatchPricingOptions{
		Models: []string{"contract-model"}, Basis: BatchPricingBasisCurrent,
		Mode: BatchPricingModeNone, OverwriteManual: true, DryRun: true,
	})
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	item := result.Items[0]
	require.NotNil(t, item.PurchaseUSD)
	assert.InDelta(t, 1.0, *item.PurchaseUSD, 1e-9, "contract cost must replace the public quote")
	assert.True(t, item.CostVerified)
	assert.True(t, item.MarginVerified)
	require.NotNil(t, item.MarginRate)
	assert.InDelta(t, 0.5, *item.MarginRate, 1e-9)

	// An unverified cost still enables the comparison but cannot claim a
	// verified margin.
	require.NoError(t, model.SetChannelPurchaseCostFor(identity, model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode:               model.ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: model.MoneyFromFloatPtr(&contractInput), OutputUSDPerMillion: model.MoneyFromFloatPtr(&contractOutput),
		},
		Verified: false, Source: "draft",
	}))
	result, err = ApplyChannelBatchPricingWithOptions(51, BatchPricingOptions{
		Models: []string{"contract-model"}, Basis: BatchPricingBasisCurrent,
		Mode: BatchPricingModeNone, OverwriteManual: true, DryRun: true,
	})
	require.NoError(t, err)
	require.False(t, result.Items[0].CostVerified)
	require.False(t, result.Items[0].MarginVerified)
}

func TestBatchPricingFiltersByRegionAndDeployment(t *testing.T) {
	setupBatchPricingDB(t)
	beijing := batchOfficialRecord(1, "model-a")
	beijing.Region = "cn-beijing"
	beijing.DeploymentId = "deploy-1"
	shanghai := batchOfficialRecord(1, "model-a")
	shanghai.Region = "cn-shanghai"
	shanghai.DeploymentId = "deploy-2"
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{beijing, shanghai})
	require.NoError(t, err)

	result, err := ApplyChannelBatchPricingWithOptions(1, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		Regions: []string{"cn-beijing"}, Deployments: []string{"deploy-1"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, result.Updated)

	rows, err := model.ListChannelModelPricing(1)
	require.NoError(t, err)
	byRegion := map[string]string{}
	for _, row := range rows {
		byRegion[row.Region] = row.InternalPricing
	}
	assert.NotEmpty(t, byRegion["cn-beijing"])
	assert.Empty(t, byRegion["cn-shanghai"], "identity filter must not touch the other deployment")
}

func TestBatchPricingAppliesPerTierRule(t *testing.T) {
	setupBatchPricingDB(t)
	seedTieredSaleRow(t, 24, "tiered-model", [2]float64{1.2, 2.4})

	result, err := ApplyChannelBatchPricingWithOptions(24, BatchPricingOptions{
		Models: []string{"tiered-model"},
		Basis:  BatchPricingBasisCurrent, Mode: BatchPricingModeDiscount, Value: 0.5,
		OverwriteManual: true,
		TierRules: []BatchTierRule{{
			RangeName: "32k-128k", Mode: BatchPricingModeDiscount, Value: 0.8,
		}},
	})
	require.NoError(t, err)
	require.Equal(t, 1, result.Updated)
	require.Len(t, result.Items, 1)
	require.Len(t, result.Items[0].Tiers, 2)
	assert.InDelta(t, 0.6, *result.Items[0].Tiers[0].InputUSD, 1e-9)
	assert.InDelta(t, 1.92, *result.Items[0].Tiers[1].InputUSD, 1e-9)
	assert.InDelta(t, 2.4, *result.Items[0].Tiers[0].OutputUSD, 1e-9)
	assert.InDelta(t, 7.68, *result.Items[0].Tiers[1].OutputUSD, 1e-9)

	// An invalid per-tier rule is rejected before any write.
	_, err = ApplyChannelBatchPricingWithOptions(24, BatchPricingOptions{
		Models: []string{"tiered-model"}, Basis: BatchPricingBasisCurrent,
		Mode: BatchPricingModeDiscount, Value: 0.5,
		TierRules: []BatchTierRule{{RangeName: "0-32k", Mode: "bogus", Value: 1}},
	})
	require.Error(t, err)
}

// 同名模型存在多个区域/部署身份时，模型名版本键无法唯一定位：必须拒绝写入
// 并要求调用方提供完整身份键。
func TestBatchPricingRejectsModelNameVersionForMultiIdentityModel(t *testing.T) {
	setupBatchPricingDB(t)
	us := batchOfficialRecord(21, "gpt-multi")
	us.Region = "us"
	eu := batchOfficialRecord(21, "gpt-multi")
	eu.Region = "eu"
	_, err := model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{us, eu})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(21, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5, DryRun: true,
	})
	require.NoError(t, err)
	require.Len(t, preview.Items, 2)

	blocked, err := ApplyChannelBatchPricingWithOptions(21, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		ExpectedVersions: map[string]string{"gpt-multi": preview.Items[0].Version},
	})
	require.NoError(t, err)
	assert.Zero(t, blocked.Updated)
	require.NotEmpty(t, blocked.Skipped)
	assert.Equal(t, "gpt-multi|test|us||", blocked.Skipped[0].Identity)
	assert.Contains(t, blocked.Skipped[0].Reason, "full identity version key")

	versions := make(map[string]string, len(preview.Items))
	for _, item := range preview.Items {
		key := item.ModelName + "|" + item.Provider + "|" + item.Region + "|" + item.DeploymentId + "|" + item.ConditionKey
		versions[key] = item.Version
	}
	applied, err := ApplyChannelBatchPricingWithOptions(21, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeDiscount, Value: 0.5,
		ExpectedVersions: versions,
	})
	require.NoError(t, err)
	assert.Equal(t, 2, applied.Updated)
}

// 复核中的三档示例：0–32K 毛利 33%，32K–128K 9.1%，128K–256K -14.3%，
// 最低毛利 10% 时后两档都必须进入保护，且不能写入任何价格。
func TestBatchPricingThreeTierMarginBoundaries(t *testing.T) {
	setupBatchPricingDB(t)
	const channelID = 44
	const modelName = "tiered-three"

	purchase := []float64{1.0, 2.0, 4.0}
	sale := []float64{1.5, 2.2, 3.5}
	ranges := []struct {
		name string
		min  int64
		max  int64
	}{
		{"0-32k", 0, 32 * 1024},
		{"32k-128k", 32 * 1024, 128 * 1024},
		{"128k-256k", 128 * 1024, 256 * 1024},
	}
	officialTiers := make([]model.ChannelPricingTier, 0, len(ranges))
	saleTiers := make([]model.ChannelInternalPricingTier, 0, len(ranges))
	purchaseTiers := make([]model.ChannelInternalPricingTier, 0, len(ranges))
	for i, band := range ranges {
		inputPurchase, outputPurchase := purchase[i], purchase[i]*4
		inputSale, outputSale := sale[i], sale[i]*4
		officialTiers = append(officialTiers, model.ChannelPricingTier{
			RangeName: band.name, MinInputTokens: band.min, MaxInputTokens: band.max,
			Unit: "per_1m_token", InputPerMillionUSD: model.MoneyFromFloatPtr(&inputPurchase), OutputPerMillionUSD: model.MoneyFromFloatPtr(&outputPurchase),
		})
		saleTiers = append(saleTiers, model.ChannelInternalPricingTier{
			RangeName: band.name, MinInputTokens: band.min, MaxInputTokens: band.max,
			Unit: "per_1m_token", InputUSDPerMillion: model.MoneyFromFloatPtr(&inputSale), OutputUSDPerMillion: model.MoneyFromFloatPtr(&outputSale),
		})
		purchaseTiers = append(purchaseTiers, model.ChannelInternalPricingTier{
			RangeName: band.name, MinInputTokens: band.min, MaxInputTokens: band.max,
			Unit: "per_1m_token", InputUSDPerMillion: model.MoneyFromFloatPtr(&inputPurchase), OutputUSDPerMillion: model.MoneyFromFloatPtr(&outputPurchase),
		})
	}
	encoded, err := common.Marshal(model.ChannelOfficialPricing{Currency: "USD", Unit: "per_1m_token", ChannelPriceTiers: officialTiers})
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: channelID, Provider: "test", ModelName: modelName,
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(encoded),
		Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)
	identity := model.ChannelPricingIdentity{
		ChannelId: channelID, Provider: "test", ModelName: modelName,
	}
	require.NoError(t, model.SetChannelInternalPricingFor(identity, model.ChannelInternalPricing{
		Mode: model.ChannelPricingModeTieredTable, Tiers: saleTiers, Source: "manual",
	}))
	require.NoError(t, model.SetChannelPurchaseCostFor(identity, model.ChannelPurchaseCost{
		Pricing: model.ChannelInternalPricing{
			Mode: model.ChannelPricingModeTieredTable, Tiers: purchaseTiers, UpdatedAt: 100,
		},
		Verified: true, Source: "contract",
	}))

	minMargin := 0.1
	result, err := ApplyChannelBatchPricingWithOptions(channelID, BatchPricingOptions{
		Models: []string{modelName}, Basis: BatchPricingBasisCurrent, Mode: BatchPricingModeNone,
		OverwriteManual: true, MinMarginRate: &minMargin, ProtectionMode: BatchProtectionModePartial,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, result.Blocked)
	require.Len(t, result.Items, 1)
	margins := map[string]BatchDimensionMargin{}
	for _, margin := range result.Items[0].DimensionMargins {
		margins[margin.Dimension] = margin
	}
	require.Contains(t, margins, "0-32k/input")
	assert.Empty(t, margins["0-32k/input"].Issue)
	require.InDelta(t, 1.0/3.0, *margins["0-32k/input"].MarginRate, 1e-6)

	require.Contains(t, margins, "32k-128k/input")
	assert.Equal(t, "below_min_margin", margins["32k-128k/input"].Issue)
	require.InDelta(t, 0.2/2.2, *margins["32k-128k/input"].MarginRate, 1e-6)

	require.Contains(t, margins, "128k-256k/input")
	assert.Equal(t, "below_min_margin", margins["128k-256k/input"].Issue)
	require.InDelta(t, -0.5/3.5, *margins["128k-256k/input"].MarginRate, 1e-6)

	// 采购成本齐全，因此 cost verified；被阻止的是毛利，不是数据完整性。
	assert.True(t, result.Items[0].CostVerified)

	row, err := model.GetChannelModelPricingFor(model.ChannelPricingIdentity{
		ChannelId: channelID, Provider: "test", ModelName: modelName,
	})
	require.NoError(t, err)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	require.Len(t, internal.Tiers, 3)
	assert.InDelta(t, 1.5, internal.Tiers[0].InputUSDPerMillion.Float64(), 1e-9, "blocked batch must not write")
}

func TestApplyChannelBatchPricingDiscountPlusAddsOfficialPoints(t *testing.T) {
	setupBatchPricingDB(t)
	input, output := 10.0, 20.0
	channelInput, channelOutput := 6.0, 12.0
	withChannel := model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		Tiers: []model.ChannelPricingTier{{
			RangeName:           "Default",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
			Unit:                "per_1m_token",
		}},
		ChannelPrice: &model.ChannelPricingTier{
			RangeName:           "Default",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&channelInput),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&channelOutput),
			Unit:                "per_1m_token",
		},
	}
	withoutChannel := model.ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		Tiers: []model.ChannelPricingTier{{
			RangeName:           "Default",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output),
			Unit:                "per_1m_token",
		}},
	}
	encodedWith, err := common.Marshal(withChannel)
	require.NoError(t, err)
	encodedWithout, err := common.Marshal(withoutChannel)
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		{ChannelId: 7, Provider: "test", ModelName: "gpt-plus", Currency: "USD",
			OfficialPricing: `{}`, NormalizedPricing: string(encodedWith), Source: "test", FetchedAt: 100},
		{ChannelId: 7, Provider: "test", ModelName: "gpt-official-only", Currency: "USD",
			OfficialPricing: `{}`, NormalizedPricing: string(encodedWithout), Source: "test", FetchedAt: 100},
	})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(7, BatchPricingOptions{
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeDiscountPlus, Value: 0.1, DryRun: true,
	})
	require.NoError(t, err)
	require.Len(t, preview.Items, 1)
	// 渠道 6 是官方 10 的 0.6 折扣；加 10 个百分点 -> 0.7 折扣 -> 7。
	assert.InDelta(t, 7.0, *preview.Items[0].InputUSD, 1e-9)
	assert.InDelta(t, 14.0, *preview.Items[0].OutputUSD, 1e-9)
	require.Len(t, preview.Skipped, 1)
	assert.Equal(t, "gpt-official-only", preview.Skipped[0].ModelName)

	applied, err := ApplyChannelBatchPricingWithOptions(7, BatchPricingOptions{
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeDiscountPlus, Value: 0.1,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, applied.Updated)
	pricing, ok := model.ResolveChannelBillingPricing(7, "gpt-plus")
	require.True(t, ok)
	assert.InDelta(t, 3.5, pricing.ModelRatio, 1e-9) // $7 / 2
	if _, ok := model.ResolveChannelBillingPricing(7, "gpt-official-only"); ok {
		t.Fatal("model without a channel price must stay unbillable")
	}
}

func TestApplyChannelBatchPricingOfficialListBasis(t *testing.T) {
	setupBatchPricingDB(t)
	input, output := 1.5, 4.5
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", PriceKind: "OFFICIAL_LIST",
		Source: "https://help.aliyun.com/zh/model-studio/model-pricing",
		Tiers: []model.ChannelPricingTier{{
			RangeName: "base", InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&output), Unit: "per_1m_token",
		}},
	}
	encoded, err := common.Marshal(normalized)
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 14, Provider: "alibaba-bailian", ModelName: "official-list-sale", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "bailian-channel", FetchedAt: 100,
	}})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(14, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeMultiply, Value: 0.8, DryRun: true,
	})
	require.NoError(t, err)
	require.Empty(t, preview.Skipped)
	require.Len(t, preview.Items, 1)
	assert.InDelta(t, 1.2, *preview.Items[0].InputUSD, 1e-9)
	assert.InDelta(t, 3.6, *preview.Items[0].OutputUSD, 1e-9)

	applied, err := ApplyChannelBatchPricingWithOptions(14, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeMultiply, Value: 0.8,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, applied.Updated)
	pricing, ok := model.ResolveChannelBillingPricing(14, "official-list-sale")
	require.True(t, ok)
	assert.InDelta(t, 0.6, pricing.ModelRatio, 1e-9) // $1.2 / 2
}

func TestApplyChannelBatchPricingOfficialListInputOnlyWritesZeroOutput(t *testing.T) {
	setupBatchPricingDB(t)
	input := 0.075
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", PriceKind: "OFFICIAL_LIST",
		Source: "https://help.aliyun.com/zh/model-studio/model-pricing",
		Tiers: []model.ChannelPricingTier{{
			RangeName: "base", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), Unit: "per_1m_token",
		}},
	}
	encoded, err := common.Marshal(normalized)
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 14, Provider: "alibaba-bailian", ModelName: "official-list-input-only", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "bailian-channel", FetchedAt: 100,
	}})
	require.NoError(t, err)

	applied, err := ApplyChannelBatchPricingWithOptions(14, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeMultiply, Value: 0.8,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, applied.Updated)
	assert.Empty(t, applied.Skipped)

	rows, err := model.ListChannelModelPricing(14)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(rows[0].InternalPricing, &internal))
	require.NotNil(t, internal.InputUSDPerMillion)
	assert.InDelta(t, 0.06, internal.InputUSDPerMillion.Float64(), 1e-9)
	require.NotNil(t, internal.OutputUSDPerMillion)
	assert.Equal(t, 0.0, internal.OutputUSDPerMillion.Float64())
}

func TestApplyChannelBatchPricingDiscountPlusScalesBillingExpression(t *testing.T) {
	setupBatchPricingDB(t)
	discount := 0.6
	expr := `tier("base", p * 5 + c * 25 + cr * 0.5 + img * 8)`
	withRatio := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "expression", PriceKind: "BILLING_EXPRESSION",
		BillingExpr: expr, ExpressionStatus: "EXECUTABLE", DiscountRatio: &discount,
	}
	withoutRatio := withRatio
	withoutRatio.DiscountRatio = nil
	encodedWith, err := common.Marshal(withRatio)
	require.NoError(t, err)
	encodedWithout, err := common.Marshal(withoutRatio)
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{
		{ChannelId: 11, Provider: "uterroute", ModelName: "expr-plus", Currency: "USD",
			OfficialPricing: `{}`, NormalizedPricing: string(encodedWith), Source: "uterroute-official", FetchedAt: 100},
		{ChannelId: 11, Provider: "uterroute", ModelName: "expr-no-ratio", Currency: "USD",
			OfficialPricing: `{}`, NormalizedPricing: string(encodedWithout), Source: "uterroute-official", FetchedAt: 100},
	})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(11, BatchPricingOptions{
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeDiscountPlus, Value: 0.1, DryRun: true,
	})
	require.NoError(t, err)
	require.Len(t, preview.Items, 1, "a priced expression must not be skipped just because it is not a flat amount")
	require.Len(t, preview.Skipped, 1)
	assert.Equal(t, "expr-no-ratio", preview.Skipped[0].ModelName)
	assert.Contains(t, preview.Skipped[0].Reason, "channel discount ratio")
	// Channel 0.6 + 0.1 points of the official rule = 0.7 of every coefficient.
	assert.Contains(t, preview.Items[0].BillingExpr, "p * 3.5")
	assert.Contains(t, preview.Items[0].BillingExpr, "c * 17.5")
	assert.Contains(t, preview.Items[0].BillingExpr, "cr * 0.35")
	assert.Contains(t, preview.Items[0].BillingExpr, "img * 5.6")

	applied, err := ApplyChannelBatchPricingWithOptions(11, BatchPricingOptions{
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeDiscountPlus, Value: 0.1,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, applied.Updated)
	pricing, ok := model.ResolveChannelBillingPricing(11, "expr-plus")
	require.True(t, ok, "the discounted expression must become billable")
	require.Equal(t, model.ChannelPricingModeTieredExpr, pricing.Mode)
	assert.Contains(t, pricing.BillingExpr, "img * 5.6")
	if _, ok := model.ResolveChannelBillingPricing(11, "expr-no-ratio"); ok {
		t.Fatal("an expression without a channel discount ratio must not be priced by guessing")
	}
}

func TestApplyChannelBatchPricingDiscountPlusUsesUterRouteReferenceTiers(t *testing.T) {
	setupBatchPricingDB(t)
	for _, kind := range []string{"RATIO_ONLY", "HISTORICAL_SNAPSHOT", "DERIVED_FROM_RATIOS"} {
		t.Run(kind, func(t *testing.T) {
			setupBatchPricingDB(t)
			input, output, zero := 10.0, 20.0, 0.0
			channelInput, channelOutput := 6.0, 12.0
			discount := 0.6
			normalized := model.ChannelOfficialPricing{
				Currency: "USD", Unit: "per_1m_token", PriceKind: kind,
				Source:        "uterroute-ratio-reference",
				DiscountRatio: &discount,
				Tiers: []model.ChannelPricingTier{{
					RangeName: "base", InputPerMillionUSD: model.MoneyFromFloatPtr(&input),
					OutputPerMillionUSD: model.MoneyFromFloatPtr(&output), CachePerMillionUSD: model.MoneyFromFloatPtr(&zero), Unit: "per_1m_token",
				}},
				ChannelPrice: &model.ChannelPricingTier{
					RangeName: "base", InputPerMillionUSD: model.MoneyFromFloatPtr(&channelInput),
					OutputPerMillionUSD: model.MoneyFromFloatPtr(&channelOutput), CachePerMillionUSD: model.MoneyFromFloatPtr(&zero), Unit: "per_1m_token",
				},
			}
			encoded, err := common.Marshal(normalized)
			require.NoError(t, err)
			_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
				ChannelId: 12, Provider: "uterroute", ModelName: "reference-plus", Currency: "USD",
				OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "uterroute-official", FetchedAt: 100,
			}})
			require.NoError(t, err)

			preview, err := ApplyChannelBatchPricingWithOptions(12, BatchPricingOptions{
				Basis: BatchPricingBasisChannel, Mode: BatchPricingModeDiscountPlus, Value: 0.1, DryRun: true,
			})
			require.NoError(t, err)
			require.Empty(t, preview.Skipped)
			require.Len(t, preview.Items, 1)
			assert.InDelta(t, 7.0, *preview.Items[0].InputUSD, 1e-9)
			assert.InDelta(t, 14.0, *preview.Items[0].OutputUSD, 1e-9)
			require.NotNil(t, preview.Items[0].CacheUSD, "a zero-priced dimension must stay in the stored price record")
			assert.Zero(t, *preview.Items[0].CacheUSD)

			applied, err := ApplyChannelBatchPricingWithOptions(12, BatchPricingOptions{
				Basis: BatchPricingBasisChannel, Mode: BatchPricingModeDiscountPlus, Value: 0.1,
			})
			require.NoError(t, err)
			assert.Equal(t, 1, applied.Updated)
			pricing, ok := model.ResolveChannelBillingPricing(12, "reference-plus")
			require.True(t, ok)
			assert.InDelta(t, 3.5, pricing.ModelRatio, 1e-9)
		})
	}
}

func TestApplyChannelBatchPricingDiscountPlusKeepsStrictOfficialGuard(t *testing.T) {
	setupBatchPricingDB(t)
	input, channelInput := 10.0, 6.0
	discount := 0.6
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", PriceKind: "RATIO_ONLY",
		DiscountRatio: &discount,
		Tiers: []model.ChannelPricingTier{{
			RangeName: "base", InputPerMillionUSD: model.MoneyFromFloatPtr(&input), Unit: "per_1m_token",
		}},
		ChannelPrice: &model.ChannelPricingTier{
			RangeName: "base", InputPerMillionUSD: model.MoneyFromFloatPtr(&channelInput), Unit: "per_1m_token",
		},
	}
	encoded, err := common.Marshal(normalized)
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 13, Provider: "other", ModelName: "estimated-reference", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "other", FetchedAt: 100,
	}})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(13, BatchPricingOptions{
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeDiscountPlus, Value: 0.1, DryRun: true,
	})
	require.NoError(t, err)
	require.Empty(t, preview.Items)
	require.Len(t, preview.Skipped, 1)
	assert.Contains(t, preview.Skipped[0].Reason, "official basis unavailable")
}

func TestApplyChannelBatchPricingDiscountPlusRejectsCurrentBasisAndTierRules(t *testing.T) {
	setupBatchPricingDB(t)
	_, err := ApplyChannelBatchPricingWithOptions(8, BatchPricingOptions{
		Basis: BatchPricingBasisCurrent, Mode: BatchPricingModeDiscountPlus, Value: 0.1,
	})
	require.ErrorContains(t, err, "official or channel basis")

	_, err = ApplyChannelBatchPricingWithOptions(8, BatchPricingOptions{
		Basis:     BatchPricingBasisChannel,
		Mode:      BatchPricingModeDiscount,
		Value:     0.5,
		TierRules: []BatchTierRule{{Mode: BatchPricingModeDiscountPlus, Value: 0.1}},
	})
	require.ErrorContains(t, err, "only supported as the channel rule")
}

func TestApplyChannelBatchPricingScalesBillingExpression(t *testing.T) {
	setupBatchPricingDB(t)
	discount := 0.75
	expr := `tier("base", p * 5 + c * 0 + cr * 1.25 + img * 8 + img_o * 30)`
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "expression", PriceKind: "BILLING_EXPRESSION",
		BillingExpr: expr, ExpressionStatus: "EXECUTABLE", DiscountRatio: &discount,
	}
	encoded, err := common.Marshal(normalized)
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 9, Provider: "uterroute", ModelName: "gpt-image-2", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "uterroute-official", FetchedAt: 100,
	}})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(9, BatchPricingOptions{
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeMarkup, Value: 0.1, DryRun: true,
	})
	require.NoError(t, err)
	require.Empty(t, preview.Skipped, "an expression-priced model must not be flattened or skipped")
	require.Len(t, preview.Items, 1)
	// channel basis discounts the official rule (0.75) then the markup (1.1):
	// p 5*0.75*1.1=4.125, c 0 stays 0, img 8*0.75*1.1=6.6, img_o 30*0.75*1.1=24.75.
	assert.Contains(t, preview.Items[0].BillingExpr, "p * 4.125")
	assert.Contains(t, preview.Items[0].BillingExpr, "c * 0")
	assert.Contains(t, preview.Items[0].BillingExpr, "img * 6.6")
	assert.Contains(t, preview.Items[0].BillingExpr, "img_o * 24.75")

	applied, err := ApplyChannelBatchPricingWithOptions(9, BatchPricingOptions{
		Basis: BatchPricingBasisChannel, Mode: BatchPricingModeMarkup, Value: 0.1, DryRun: false,
	})
	require.NoError(t, err)
	require.Empty(t, applied.Skipped)

	pricing, ok := model.ResolveChannelBillingPricing(9, "gpt-image-2")
	require.True(t, ok, "the scaled expression must become billable")
	require.Equal(t, model.ChannelPricingModeTieredExpr, pricing.Mode)
	assert.Contains(t, pricing.BillingExpr, "img_o * 24.75")
}

func TestApplyChannelBatchPricingRefusesAdditiveRuleOnExpression(t *testing.T) {
	setupBatchPricingDB(t)
	expr := `tier("base", p * 5 + c * 0 + img * 8 + img_o * 30)`
	normalized := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "expression", PriceKind: "BILLING_EXPRESSION",
		BillingExpr: expr, ExpressionStatus: "EXECUTABLE",
	}
	encoded, err := common.Marshal(normalized)
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 10, Provider: "uterroute", ModelName: "gpt-image-2", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "uterroute-official", FetchedAt: 100,
	}})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(10, BatchPricingOptions{
		Basis: BatchPricingBasisOfficial, Mode: BatchPricingModeAdd, Value: 0.5, DryRun: true,
	})
	require.NoError(t, err)
	require.Len(t, preview.Skipped, 1)
	assert.Contains(t, preview.Skipped[0].Reason, "cannot be applied to a billing expression")
	require.Empty(t, preview.Items)
}

// 2026-12-07 五价口径：UterRoute 的 discount_plus 加点基准是渠道原价②
// （= 渠道售价③ / 上游折扣 group_ratio），不是官网原价①。
// 这批行（CHANNEL_RATIO/QUOTE，无官网 Tiers）此前因拿不到官网价被跳过，
// 新口径下必须从本行渠道原价算出基准，让优特价可计算。
// Uter-API 不受影响（row.Provider != "uterroute" 时维持原逻辑）。
func TestUterRouteDiscountPlusOfficialBaseUsesChannelOriginal(t *testing.T) {
	// 渠道售价 = 渠道原价 × 0.6。原价 $2 → 售价 $1.2。
	channelSaleInput, channelSaleOutput := 1.2, 6.0
	discount := 0.6
	view := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", PriceKind: "CHANNEL_RATIO",
		Source: "uterroute:/api/pricing",
		ChannelPrice: &model.ChannelPricingTier{
			RangeName: "base", Unit: "per_1m_token",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&channelSaleInput),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&channelSaleOutput),
		},
		DiscountRatio: &discount,
	}
	normalized, err := common.Marshal(view)
	require.NoError(t, err)
	row := model.ChannelModelPricing{
		Provider:          "uterroute",
		ModelName:         "claude-sonnet-5",
		NormalizedPricing: string(normalized),
		PricingSource:     "uterroute:/api/pricing",
	}

	base, reason := resolveBatchDiscountPlusOfficialBase(row)
	require.Empty(t, reason, "UterRoute must derive official base from channel original price: %s", reason)
	require.NotNil(t, base.inputUSD)
	assert.InDelta(t, 2.0, *base.inputUSD, 1e-9)   // 原价 = 售价 1.2 / 0.6
	assert.InDelta(t, 10.0, *base.outputUSD, 1e-9) // 6.0 / 0.6
}

// 端到端：UterRoute 的 CHANNEL_RATIO 行（无官网 Tiers）在 discount_plus 规则下
// 必须算出优特价⑤ = 渠道售价③ + 渠道原价②×0.1 = 1.2 + 2×0.1 = 1.4。
// 此行此前因拿不到官网价被整行跳过（official_only），新口径下从渠道原价取基准。
// Uter-API 的同类规则由既有用例覆盖，行为不变。
func TestUterRouteDiscountPlusEndToEndFromChannelOriginal(t *testing.T) {
	setupBatchPricingDB(t)
	saleInput, saleOutput := 1.2, 6.0
	discount := 0.6
	view := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", PriceKind: "CHANNEL_RATIO",
		Source: "uterroute:/api/pricing",
		ChannelPrice: &model.ChannelPricingTier{
			RangeName: "base", Unit: "per_1m_token",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(&saleInput),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(&saleOutput),
		},
		DiscountRatio: &discount,
	}
	normalized, err := common.Marshal(view)
	require.NoError(t, err)
	_, err = model.UpsertChannelOfficialPricing([]model.ChannelOfficialPricingRecord{{
		ChannelId: 71, Provider: "uterroute", ModelName: "claude-sonnet-5", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(normalized),
		Source: "uterroute:/api/pricing", FetchedAt: 100,
	}})
	require.NoError(t, err)

	preview, err := ApplyChannelBatchPricingWithOptions(71, BatchPricingOptions{
		Basis: BatchPricingBasisChannel, BasePriceKind: "upstream_quote",
		Mode: BatchPricingModeDiscountPlus, Value: 0.1, DryRun: true,
	})
	require.NoError(t, err)
	require.Len(t, preview.Items, 1, "UterRoute row must be priced, not skipped: %+v", preview.Skipped)
	assert.InDelta(t, 1.4, *preview.Items[0].InputUSD, 1e-9)  // 1.2 + 2×0.1
	assert.InDelta(t, 7.0, *preview.Items[0].OutputUSD, 1e-9) // 6.0 + 10×0.1
}
