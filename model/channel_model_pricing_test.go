package model

import (
	"math"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/relaykit/dto"
	"gorm.io/gorm"
)

func TestPrepareChannelModelPricingOwnerBackfillsHistory(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`
		CREATE TABLE channel_model_pricing (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			channel_id INTEGER,
			provider TEXT,
			model_name TEXT,
			region TEXT,
			deployment_id TEXT,
			pricing_source TEXT,
			internal_pricing TEXT,
			pricing_status TEXT,
			pricing_version TEXT,
			normalized_pricing TEXT
		)`).Error)
	require.NoError(t, db.Exec(`
		INSERT INTO channel_model_pricing (id, pricing_source, internal_pricing) VALUES
		(1, 'uterroute-official', ''),
		(2, '', '{"source":"batch"}'),
		(3, 'operator-manual', ''),
		(4, 'review-approved', '')`).Error)

	require.NoError(t, PrepareChannelModelPricingOwner(db))
	require.True(t, db.Migrator().HasColumn(&ChannelModelPricing{}, "pricing_owner"))
	require.True(t, db.Migrator().HasIndex(&ChannelModelPricing{}, "idx_channel_model_pricing_pricing_owner"))

	got := map[int64]string{}
	rows, err := db.Raw("SELECT id, pricing_owner FROM channel_model_pricing").Rows()
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var id int64
		var owner string
		require.NoError(t, rows.Scan(&id, &owner))
		got[id] = owner
	}
	assert.Equal(t, map[int64]string{
		1: ChannelPricingOwnerAuto,
		2: ChannelPricingOwnerBatch,
		3: ChannelPricingOwnerOperator,
		4: ChannelPricingOwnerApproved,
	}, got)

	require.NoError(t, db.Exec("UPDATE channel_model_pricing SET pricing_owner = ? WHERE id = ?",
		ChannelPricingOwnerOperator, 1).Error)
	require.NoError(t, PrepareChannelModelPricingOwner(db))
	var preserved string
	require.NoError(t, db.Raw("SELECT pricing_owner FROM channel_model_pricing WHERE id = 1").Scan(&preserved).Error)
	assert.Equal(t, ChannelPricingOwnerOperator, preserved)
}

func setupChannelModelPricingDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}, &ChannelPricingHistory{}))
	previous := DB
	DB = db
	InvalidateChannelPricingCache()
	t.Cleanup(func() {
		DB = previous
		InvalidateChannelPricingCache()
	})
	return db
}

func officialRecord(channelID int, modelName, source string) ChannelOfficialPricingRecord {
	normalized := ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		Tiers: []ChannelPricingTier{{
			RangeName:           "Default",
			InputPerMillionUSD:  MoneyFromFloatPtr(floatPtr(3)),
			OutputPerMillionUSD: MoneyFromFloatPtr(floatPtr(6)),
			Unit:                "per_1m_token",
		}},
		Source: source,
	}
	encoded, _ := common.Marshal(normalized)
	official := string(encoded)
	return ChannelOfficialPricingRecord{
		ChannelId:         channelID,
		Provider:          "aliyun-bailian",
		Region:            "cn-beijing",
		ModelName:         modelName,
		Currency:          "USD",
		OfficialPricing:   `{"model":"` + modelName + `"}`,
		NormalizedPricing: official,
		Source:            source,
		FetchedAt:         time.Now().Unix(),
	}
}

func floatPtr(value float64) *float64 { return &value }

// 百炼帮助中心对第三方模型发布的是百炼渠道报价，不能因为 URL 属于阿里云
// 就晋升为第三方厂商的官方价证据。
func TestBailianThirdPartyCatalogPriceIsNeverOfficial(t *testing.T) {
	record := officialRecord(100, "deepseek-v4-pro", "https://help.aliyun.com/zh/model-studio/model-pricing")
	record.Provider = "alibaba-bailian"
	record.ModelProvider = "deepseek"

	var view ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &view))

	require.False(t, officialEvidenceSourceEligible(&record, view),
		"third-party model listed by Bailian must not become vendor official price")
}

// 阿里自有模型在百炼帮助中心发布的目录价仍是官方价候选。
func TestBailianAlibabaOwnedCatalogCanBeOfficialCandidate(t *testing.T) {
	record := officialRecord(100, "qwen-plus", "https://help.aliyun.com/zh/model-studio/model-pricing")
	record.Provider = "alibaba-bailian"
	record.ModelProvider = "qwen"

	var view ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &view))

	require.True(t, officialEvidenceSourceEligible(&record, view))
}

// TestProviderIdentityMigrationDetectsConflict verifies that the legacy
// 第 7.4 节：一个新 Provider 的同步不得借用或合并任何已有 Provider 的记录。
// 旧实现会用只约束 region/deployment 的兼容查询把多条候选当成迁移目标，
// 现在它创建独立身份行，原有两条记录必须保持原样。
func TestProviderIdentityMigrationDetectsConflict(t *testing.T) {
	setupChannelModelPricingDB(t)
	for _, provider := range []string{"provider-a", "provider-b"} {
		row := officialRecord(90, "same-model", "test")
		row.Provider = provider
		row.Region = ""
		row.DeploymentId = ""
		require.NoError(t, DB.Create(&ChannelModelPricing{
			ChannelId: row.ChannelId, Provider: provider, ModelName: row.ModelName,
			Currency: row.Currency, OfficialPricing: row.OfficialPricing,
			NormalizedPricing: row.NormalizedPricing, PricingSource: row.Source,
			PricingStatus: ChannelPricingStatusOfficialOnly,
			FetchedAt:     row.FetchedAt, UpdatedAt: 100,
		}).Error)
	}
	incoming := officialRecord(90, "same-model", "test")
	incoming.Provider = "provider-new"
	incoming.Region = ""
	incoming.DeploymentId = ""
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{incoming})
	require.NoError(t, err)

	rows, err := ListChannelModelPricing(90)
	require.NoError(t, err)
	require.Len(t, rows, 3)
	providers := map[string]bool{}
	for _, row := range rows {
		providers[row.Provider] = true
	}
	assert.True(t, providers["provider-a"])
	assert.True(t, providers["provider-b"])
	assert.True(t, providers["provider-new"], "a new identity must be created, never borrowed")
}

func TestChannelPricingIsolatedPerChannel(t *testing.T) {
	setupChannelModelPricingDB(t)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialRecord(1, "qwen-plus", "bailian-official"),
		officialRecord(2, "qwen-plus", "newapi:/api/pricing"),
	})
	require.NoError(t, err)

	first, err := GetChannelModelPricing(1, "qwen-plus")
	require.NoError(t, err)
	second, err := GetChannelModelPricing(2, "qwen-plus")
	require.NoError(t, err)
	assert.Equal(t, "bailian-official", first.PricingSource)
	assert.Equal(t, "newapi:/api/pricing", second.PricingSource)
	assert.Equal(t, ChannelPricingStatusOfficialOnly, first.PricingStatus)
	assert.Equal(t, ChannelPricingStatusOfficialOnly, second.PricingStatus)
	assert.NotEqual(t, first.PricingVersion, second.PricingVersion)

	// Official-only rows never bill.
	if pricing, ok := ResolveChannelBillingPricing(1, "qwen-plus"); ok {
		t.Fatalf("official-only row must not be billable: %#v", pricing)
	}

	require.NoError(t, SetChannelInternalPricing(1, "qwen-plus", ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(2)),
		OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(8)),
		CacheUSDPerMillion:  MoneyFromFloatPtr(floatPtr(0.5)),
	}))
	firstPricing, ok := ResolveChannelBillingPricing(1, "qwen-plus")
	require.True(t, ok)
	assert.InDelta(t, 1.0, firstPricing.ModelRatio, 1e-9) // $2 / 2
	require.NotNil(t, firstPricing.CompletionRatio)
	assert.InDelta(t, 4.0, *firstPricing.CompletionRatio, 1e-9)
	require.NotNil(t, firstPricing.CacheRatio)
	assert.InDelta(t, 0.25, *firstPricing.CacheRatio, 1e-9)

	// Channel 2 stays official-only: setting channel 1's internal price did not
	// leak into the same model on another channel.
	if pricing, ok := ResolveChannelBillingPricing(2, "qwen-plus"); ok {
		t.Fatalf("channel 2 must remain unbillable: %#v", pricing)
	}
}

func TestChannelInternalPricingRejectsInvalidValues(t *testing.T) {
	setupChannelModelPricingDB(t)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialRecord(1, "qwen-plus", "bailian-official"),
	})
	require.NoError(t, err)

	for name, pricing := range map[string]ChannelInternalPricing{
		"missing input": {
			Mode:                ChannelPricingModePerMillionTokens,
			OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(2)),
		},
		"missing output": {
			Mode:               ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: MoneyFromFloatPtr(floatPtr(2)),
		},
		"negative price": {
			Mode:                ChannelPricingModePerMillionTokens,
			InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(-1)),
			OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(2)),
		},
		"unknown mode":           {Mode: "tiered"},
		"per-call without price": {Mode: ChannelPricingModePerCall},
	} {
		t.Run(name, func(t *testing.T) {
			require.Error(t, SetChannelInternalPricing(1, "qwen-plus", pricing))
		})
	}
}

func TestChannelPerCallPricingAndCachedInvalidation(t *testing.T) {
	setupChannelModelPricingDB(t)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialRecord(7, "image-model", "newapi:/api/pricing"),
	})
	require.NoError(t, err)

	require.NoError(t, SetChannelInternalPricing(7, "image-model", ChannelInternalPricing{
		Mode:       ChannelPricingModePerCall,
		PerCallUSD: MoneyFromFloatPtr(floatPtr(0.04)),
	}))
	pricing, ok := ResolveChannelBillingPricing(7, "image-model")
	require.True(t, ok)
	assert.True(t, pricing.UsePrice)
	assert.InDelta(t, 0.04, pricing.ModelPrice, 1e-9)

	// A save invalidates the cached value immediately.
	require.NoError(t, SetChannelInternalPricing(7, "image-model", ChannelInternalPricing{
		Mode:       ChannelPricingModePerCall,
		PerCallUSD: MoneyFromFloatPtr(floatPtr(0.02)),
	}))
	pricing, ok = ResolveChannelBillingPricing(7, "image-model")
	require.True(t, ok)
	assert.InDelta(t, 0.02, pricing.ModelPrice, 1e-9)

	names, err := ChannelPricedModelNames()
	require.NoError(t, err)
	assert.True(t, names["image-model"])
}

func TestResolveEffectiveChannelPricingIsSingleDecisionPoint(t *testing.T) {
	setupChannelModelPricingDB(t)

	// No row: exists=false, not billable.
	absent := ResolveEffectiveChannelPricing(41, "never-synced-model")
	assert.False(t, absent.Exists)
	assert.False(t, absent.Billable)
	assert.Nil(t, absent.Pricing)
	assert.Empty(t, absent.Status)

	// Official-only row: exists=true but must never be billable (no free pass).
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialRecord(42, "official-only-model", "bailian-official"),
	})
	require.NoError(t, err)
	official := ResolveEffectiveChannelPricing(42, "official-only-model")
	assert.True(t, official.Exists)
	assert.False(t, official.Billable)
	assert.Equal(t, ChannelPricingStatusOfficialOnly, official.Status)
	assert.Nil(t, official.Pricing)

	// Configured row: billable, and every accessor agrees with the unified result.
	require.NoError(t, SetChannelInternalPricing(42, "official-only-model", ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(2)),
		OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(8)),
	}))
	configured := ResolveEffectiveChannelPricing(42, "official-only-model")
	require.True(t, configured.Billable)
	require.NotNil(t, configured.Pricing)
	assert.Equal(t, ChannelPricingStatusConfigured, configured.Status)
	assert.InDelta(t, 1.0, configured.Pricing.ModelRatio, 1e-9)

	legacyPricing, legacyOK := ResolveChannelBillingPricing(42, "official-only-model")
	assert.Equal(t, configured.Billable, legacyOK)
	assert.Equal(t, configured.Pricing, legacyPricing)
	legacyStatus, legacyExists := ChannelPricingState(42, "official-only-model")
	assert.Equal(t, configured.Status, legacyStatus)
	assert.Equal(t, configured.Exists, legacyExists)
}

func TestUpsertOfficialPricingPreservesInternalPrice(t *testing.T) {
	setupChannelModelPricingDB(t)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		officialRecord(3, "qwen-plus", "bailian-official"),
	})
	require.NoError(t, err)
	require.NoError(t, SetChannelInternalPricing(3, "qwen-plus", ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(1)),
		OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(2)),
	}))

	updated := officialRecord(3, "qwen-plus", "bailian-official")
	updated.FetchedAt = 200
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{updated})
	require.NoError(t, err)

	row, err := GetChannelModelPricing(3, "qwen-plus")
	require.NoError(t, err)
	assert.Equal(t, ChannelPricingStatusConfigured, row.PricingStatus)
	assert.Contains(t, row.InternalPricing, `"per_1m_token"`)
	assert.Equal(t, int64(200), row.FetchedAt)
}

func TestChannelModelPricingMigrationAndUniqueKey(t *testing.T) {
	path := t.TempDir() + "/channel-pricing.db"
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))
	// Running migration again must be a no-op.
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))

	row := ChannelModelPricing{
		ChannelId: 1, Provider: "aliyun-bailian", Region: "cn-beijing",
		ModelName: "qwen-plus", PricingStatus: ChannelPricingStatusOfficialOnly,
	}
	require.NoError(t, db.Create(&row).Error)
	duplicate := ChannelModelPricing{
		ChannelId: 1, Provider: "aliyun-bailian", Region: "cn-beijing",
		ModelName: "qwen-plus", PricingStatus: ChannelPricingStatusOfficialOnly,
	}
	require.Error(t, db.Create(&duplicate).Error)
	// The same model in another region or on another channel is a separate row.
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: 1, Provider: "aliyun-bailian", Region: "ap-southeast-1",
		ModelName: "qwen-plus", PricingStatus: ChannelPricingStatusOfficialOnly,
	}).Error)
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: 2, ModelName: "qwen-plus", PricingStatus: ChannelPricingStatusOfficialOnly,
	}).Error)
}

func TestPrepareChannelModelPricingIdentityMergesLegacyDuplicates(t *testing.T) {
	path := t.TempDir() + "/channel-pricing-migrate.db"
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	require.NoError(t, err)

	// Build the legacy shape: unique (channel, model), no identity columns in
	// the index. Dropping the new index afterwards reproduces a pre-migration
	// database that already contains duplicate identities.
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))
	if db.Migrator().HasIndex(&ChannelModelPricing{}, "idx_channel_model_pricing_identity") {
		require.NoError(t, db.Migrator().DropIndex(&ChannelModelPricing{}, "idx_channel_model_pricing_identity"))
	}
	internal, _ := common.Marshal(ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(floatPtr(2)), UpdatedAt: 10,
	})
	older := ChannelModelPricing{
		ChannelId: 1, Provider: "aliyun-bailian", Region: "cn-beijing", ModelName: "qwen-plus",
		PricingStatus: ChannelPricingStatusOfficialOnly, FetchedAt: 10, UpdatedAt: 10,
	}
	newer := ChannelModelPricing{
		ChannelId: 1, Provider: "aliyun-bailian", Region: "cn-beijing", ModelName: "qwen-plus",
		PricingStatus: ChannelPricingStatusConfigured, InternalPricing: string(internal), FetchedAt: 20, UpdatedAt: 20,
	}
	require.NoError(t, db.Create(&older).Error)
	require.NoError(t, db.Create(&newer).Error)

	require.NoError(t, PrepareChannelModelPricingIdentity(db))
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))

	var rows []ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ?", 1).Find(&rows).Error)
	require.Len(t, rows, 1)
	assert.Equal(t, ChannelPricingStatusConfigured, rows[0].PricingStatus)
	assert.False(t, db.Migrator().HasIndex(&ChannelModelPricing{}, legacyChannelPricingIndex))
	assert.True(t, db.Migrator().HasIndex(&ChannelModelPricing{}, "idx_channel_model_pricing_identity"))
}

func TestUpsertKeepsRegionAndDeploymentIsolated(t *testing.T) {
	setupChannelModelPricingDB(t)
	beijing := officialRecord(1, "qwen-plus", "bailian-official")
	singapore := officialRecord(1, "qwen-plus", "bailian-official")
	singapore.Region = "ap-southeast-1"
	deployment := officialRecord(1, "qwen-plus", "bailian-official")
	deployment.DeploymentId = "deploy-2"

	written, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{beijing, singapore, deployment})
	require.NoError(t, err)
	assert.Equal(t, 3, written)

	var rows []ChannelModelPricing
	require.NoError(t, DB.Where("channel_id = ? AND model_name = ?", 1, "qwen-plus").Find(&rows).Error)
	require.Len(t, rows, 3)
	regions := map[string]bool{}
	for _, row := range rows {
		regions[row.Region+"/"+row.DeploymentId] = true
	}
	assert.Contains(t, regions, "cn-beijing/")
	assert.Contains(t, regions, "ap-southeast-1/")
	assert.Contains(t, regions, "cn-beijing/deploy-2")

	// Re-syncing one identity updates only that row.
	updated := singapore
	updated.Source = "bailian-official-v2"
	written, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{updated})
	require.NoError(t, err)
	assert.Equal(t, 1, written)
	var refreshed []ChannelModelPricing
	require.NoError(t, DB.Where("channel_id = ? AND model_name = ?", 1, "qwen-plus").Find(&refreshed).Error)
	require.Len(t, refreshed, 3)
	for _, row := range refreshed {
		if row.Region == "ap-southeast-1" {
			assert.Equal(t, "bailian-official-v2", row.PricingSource)
		} else {
			assert.Equal(t, "bailian-official", row.PricingSource)
		}
	}
}

func TestGetChannelModelPricingPrefersConfiguredIdentity(t *testing.T) {
	setupChannelModelPricingDB(t)
	official := ChannelModelPricing{
		ChannelId: 1, Provider: "aliyun-bailian", Region: "cn-beijing", ModelName: "qwen-plus",
		PricingStatus: ChannelPricingStatusOfficialOnly, FetchedAt: 200, UpdatedAt: 200,
	}
	internal, _ := common.Marshal(ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(floatPtr(2)), UpdatedAt: 10,
	})
	configured := ChannelModelPricing{
		ChannelId: 1, Provider: "aliyun-bailian", Region: "ap-southeast-1", ModelName: "qwen-plus",
		PricingStatus: ChannelPricingStatusConfigured, InternalPricing: string(internal), FetchedAt: 100, UpdatedAt: 100,
	}
	require.NoError(t, DB.Create(&official).Error)
	require.NoError(t, DB.Create(&configured).Error)

	row, err := GetChannelModelPricing(1, "qwen-plus")
	require.NoError(t, err)
	assert.Equal(t, ChannelPricingStatusConfigured, row.PricingStatus)
	assert.Equal(t, "ap-southeast-1", row.Region)
}

func TestNormalizeChannelInternalPricingCacheWrite(t *testing.T) {
	pricing := &ChannelInternalPricing{
		Mode:                     ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:       MoneyFromFloatPtr(floatPtr(2)),
		OutputUSDPerMillion:      MoneyFromFloatPtr(floatPtr(4)),
		CacheUSDPerMillion:       MoneyFromFloatPtr(floatPtr(1)),
		CreateCacheUSDPerMillion: MoneyFromFloatPtr(floatPtr(2.5)),
	}
	normalized, err := NormalizeChannelInternalPricing(pricing)
	require.NoError(t, err)
	require.NotNil(t, normalized.CacheRatio)
	require.InDelta(t, 0.5, *normalized.CacheRatio, 1e-9)
	require.NotNil(t, normalized.CreateCacheRatio)
	require.InDelta(t, 1.25, *normalized.CreateCacheRatio, 1e-9)
}

func TestUpsertDerivedPricingPreservesManualOperatorPrice(t *testing.T) {
	setupChannelModelPricingDB(t)
	derived := func(input float64) string {
		encoded, err := common.Marshal(ChannelInternalPricing{
			Mode:                ChannelPricingModePerMillionTokens,
			InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(input)),
			OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(input * 5)),
			Source:              "uterroute-discount",
		})
		require.NoError(t, err)
		return string(encoded)
	}
	record := officialRecord(7, "gpt-a", "uterroute-official")
	record.InternalPricing = derived(3)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	row, err := GetChannelModelPricing(7, "gpt-a")
	require.NoError(t, err)
	require.Equal(t, ChannelPricingStatusConfigured, row.PricingStatus)
	require.Contains(t, row.InternalPricing, `"input_per_million_usd":3`)

	// A later sync may refresh a price it derived itself.
	record.InternalPricing = derived(2.5)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	row, err = GetChannelModelPricing(7, "gpt-a")
	require.NoError(t, err)
	require.Contains(t, row.InternalPricing, `"input_per_million_usd":2.5`)

	// An operator-saved price is never overwritten by a sync.
	require.NoError(t, SetChannelInternalPricing(7, "gpt-a", ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(9)),
		OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(45)),
	}))
	record.InternalPricing = derived(1)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	row, err = GetChannelModelPricing(7, "gpt-a")
	require.NoError(t, err)
	require.Contains(t, row.InternalPricing, `"input_per_million_usd":9`)
}

func TestResolveChannelUsageDiscountUsesChannelPrice(t *testing.T) {
	setupChannelModelPricingDB(t)
	official := 0.1
	channel := 0.06
	view := ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_second",
		Tiers: []ChannelPricingTier{{
			RangeName:  "base",
			Unit:       "per_second",
			PerUnitUSD: MoneyFromFloatPtr(&official),
		}},
		ChannelPrice: &ChannelPricingTier{
			RangeName:  "base",
			Unit:       "per_second",
			PerUnitUSD: MoneyFromFloatPtr(&channel),
		},
		Source: "uterroute-official",
	}
	normalized, err := common.Marshal(view)
	require.NoError(t, err)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 8, Provider: "uterroute", ModelName: "wan-video",
		Currency: "USD", NormalizedPricing: string(normalized), Source: "uterroute-official",
	}})
	require.NoError(t, err)

	require.InDelta(t, 0.6, ResolveChannelUsageDiscount(8, "wan-video"), 0.0001)
	require.Equal(t, float64(1), ResolveChannelUsageDiscount(8, "unknown-model"))

	// A per-second internal price is stored for display but is not a token
	// price, so the token relay path must not treat it as billable.
	seconds := 0.06
	internal, err := common.Marshal(ChannelInternalPricing{
		Mode:         ChannelPricingModePerSecond,
		PerSecondUSD: MoneyFromFloatPtr(&seconds),
		Source:       "uterroute-discount",
	})
	require.NoError(t, err)
	var row ChannelModelPricing
	require.NoError(t, DB.Where("channel_id = ? AND model_name = ?", 8, "wan-video").First(&row).Error)
	row.InternalPricing = string(internal)
	row.PricingStatus = ChannelPricingStatusConfigured
	require.NoError(t, DB.Save(&row).Error)
	InvalidateChannelPricingCache()

	if _, ok := ResolveChannelBillingPricing(8, "wan-video"); ok {
		t.Fatal("per-second pricing must not become a token/per-call price")
	}
	require.InDelta(t, 0.6, ResolveChannelUsageDiscount(8, "wan-video"), 0.0001)
}

func TestNormalizeChannelInternalPricingPerSecond(t *testing.T) {
	price := 0.08
	normalized, err := NormalizeChannelInternalPricing(&ChannelInternalPricing{
		Mode: ChannelPricingModePerSecond, PerSecondUSD: MoneyFromFloatPtr(&price),
	})
	require.NoError(t, err)
	require.True(t, normalized.UsePerSecond)
	require.InDelta(t, 0.08, normalized.PerSecondPrice, 1e-9)
}

// Channels are isolated: a model served by two channels keeps BOTH prices, and
// the compatibility representative is chosen by channel ID — never by which
// channel is cheaper, because cross-channel prices are not comparable.
func TestLoadChannelInternalPricesKeepsChannelsIndependent(t *testing.T) {
	setupChannelModelPricingDB(t)
	internal := func(input, output float64) string {
		encoded, err := common.Marshal(ChannelInternalPricing{
			Mode:                ChannelPricingModePerMillionTokens,
			InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(input)),
			OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(output)),
			Source:              "uterroute-discount",
		})
		require.NoError(t, err)
		return string(encoded)
	}
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		{ChannelId: 1, Provider: "uterroute", ModelName: "m", Currency: "USD", InternalPricing: internal(0.3, 1.2), Source: "uterroute-official"},
		{ChannelId: 2, Provider: "uterroute", ModelName: "m", Currency: "USD", InternalPricing: internal(0.2, 0.8), Source: "uterroute-official"},
	})
	require.NoError(t, err)
	prices, _, byChannelID, _ := loadChannelInternalPrices([]AbilityWithChannel{
		{Ability: Ability{ChannelId: 1, Model: "m", Enabled: true}, ChannelName: "渠道一", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 2, Model: "m", Enabled: true}, ChannelName: "渠道二", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 3, Model: "m", Enabled: true}, ChannelName: "停用渠道", ChannelStatus: common.ChannelStatusManuallyDisabled},
	})
	// Every enabled channel keeps its own amount untouched.
	perChannel := byChannelID["m"]
	require.Len(t, perChannel, 2)
	require.InDelta(t, 0.3, perChannel[1].inputUSD, 0.0001)
	require.InDelta(t, 0.2, perChannel[2].inputUSD, 0.0001)

	// Compatibility representative: deterministic by channel ID.
	price, ok := prices["m"]
	require.True(t, ok)
	require.Equal(t, "渠道一", price.channelName)
	require.InDelta(t, 0.15, price.modelRatio, 0.0001)
	require.InDelta(t, 4, price.completionRatio, 0.0001)
}

func TestNormalizeChannelInternalPricingPerMinuteConvertsToSeconds(t *testing.T) {
	price := 6.0
	normalized, err := NormalizeChannelInternalPricing(&ChannelInternalPricing{
		Mode: ChannelPricingModePerMinute, PerMinuteUSD: MoneyFromFloatPtr(&price),
	})
	require.NoError(t, err)
	require.True(t, normalized.UsePerSecond)
	require.InDelta(t, 0.1, normalized.PerSecondPrice, 1e-9)
}

func TestNormalizeChannelInternalPricingRejectsNonPositivePerMinute(t *testing.T) {
	zero := 0.0
	_, err := NormalizeChannelInternalPricing(&ChannelInternalPricing{
		Mode: ChannelPricingModePerMinute, PerMinuteUSD: MoneyFromFloatPtr(&zero),
	})
	require.ErrorContains(t, err, "per-minute price is required")
}

func TestOfficialSyncClearsOnlyAutoDerivedInternalPrice(t *testing.T) {
	setupChannelModelPricingDB(t)
	// record.Source 是官方证据来源；销售价自身必须是 H2 允许的规则派生来源。
	// 不能把 bailian-official 这类官方标价源写成销售价来源，否则会绕过
	// batch_pricing_config 的唯一售价入口。
	derived := `{"mode":"per_1m_token","input_per_million_usd":3,"output_per_million_usd":6,"source":"bailian-catalog"}`
	record := officialRecord(51, "qwen-auto", "bailian-official")
	record.InternalPricing = derived
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	row, err := GetChannelModelPricing(51, "qwen-auto")
	require.NoError(t, err)
	require.Equal(t, ChannelPricingStatusConfigured, row.PricingStatus)

	// The next official sync carries no internal price; the auto-derived one
	// must not stay billable.
	record.InternalPricing = ""
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	row, err = GetChannelModelPricing(51, "qwen-auto")
	require.NoError(t, err)
	require.Equal(t, ChannelPricingStatusOfficialOnly, row.PricingStatus)
	require.Empty(t, row.InternalPricing)

	// An operator price (source empty) is preserved across the same sync.
	require.NoError(t, SetChannelInternalPricing(51, "qwen-auto", ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(1)),
		OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(2)),
	}))
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	row, err = GetChannelModelPricing(51, "qwen-auto")
	require.NoError(t, err)
	require.Equal(t, ChannelPricingStatusConfigured, row.PricingStatus)
	require.Contains(t, row.InternalPricing, `"per_1m_token"`)
}

func TestClearAutoDerivedChannelPricingPreservesOperatorAndOtherChannels(t *testing.T) {
	setupChannelModelPricingDB(t)
	derived, _ := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(3)),
		OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(6)),
		Source:              "bailian-catalog",
	})
	autoA := officialRecord(61, "auto-a", "bailian-official")
	autoA.InternalPricing = string(derived)
	autoB := officialRecord(61, "auto-b", "bailian-official")
	autoB.InternalPricing = string(derived)
	other := officialRecord(62, "auto-a", "bailian-official")
	other.InternalPricing = string(derived)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{autoA, autoB, other})
	require.NoError(t, err)
	require.NoError(t, SetChannelInternalPricing(61, "auto-a", ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(1)),
		OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(2)),
	}))

	cleared, err := ClearAutoDerivedChannelPricing(61, "bailian-")
	require.NoError(t, err)
	require.Equal(t, 1, cleared)

	manual, err := GetChannelModelPricing(61, "auto-a")
	require.NoError(t, err)
	require.Equal(t, ChannelPricingStatusConfigured, manual.PricingStatus)
	derivedRow, err := GetChannelModelPricing(61, "auto-b")
	require.NoError(t, err)
	require.Equal(t, ChannelPricingStatusOfficialOnly, derivedRow.PricingStatus)
	require.Empty(t, derivedRow.InternalPricing)
	otherRow, err := GetChannelModelPricing(62, "auto-a")
	require.NoError(t, err)
	require.Equal(t, ChannelPricingStatusConfigured, otherRow.PricingStatus,
		"another channel must not be cleared")
}

func TestOfficialPricingReviewStateRequiresOperatorConfiguration(t *testing.T) {
	setupChannelModelPricingDB(t)
	reviewView, err := common.Marshal(ChannelOfficialPricing{
		Unit:          "per_1m_token",
		NeedsReview:   true,
		ReviewReasons: []string{"multiple time bands"},
	})
	require.NoError(t, err)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 12, Provider: "aliyun-bailian", ModelName: "deepseek-v4-flash",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(reviewView),
		Source: "bailian-official", FetchedAt: 100,
	}})
	require.NoError(t, err)
	row, err := GetChannelModelPricing(12, "deepseek-v4-flash")
	require.NoError(t, err)
	assert.Equal(t, ChannelPricingStatusNeedsReview, row.PricingStatus)
	if _, ok := ResolveChannelBillingPricing(12, "deepseek-v4-flash"); ok {
		t.Fatal("a review-only row must not bill")
	}

	clearView, err := common.Marshal(ChannelOfficialPricing{Unit: "per_1m_token"})
	require.NoError(t, err)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 12, Provider: "aliyun-bailian", ModelName: "deepseek-v4-flash",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(clearView),
		Source: "bailian-official", FetchedAt: 101,
	}})
	require.NoError(t, err)
	row, err = GetChannelModelPricing(12, "deepseek-v4-flash")
	require.NoError(t, err)
	assert.Equal(t, ChannelPricingStatusOfficialOnly, row.PricingStatus)
}

func TestResolveEffectiveChannelPricingUsesFullIdentity(t *testing.T) {
	setupChannelModelPricingDB(t)
	input := func(value float64) *float64 { v := value; return &v }
	makeRecord := func(region, deployment string) ChannelOfficialPricingRecord {
		record := officialRecord(1, "qwen-max", "bailian-official")
		record.Provider = "aliyun-bailian"
		record.Region = region
		record.DeploymentId = deployment
		return record
	}
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		makeRecord("cn-beijing", ""),
		makeRecord("cn-beijing", "deploy-x"),
		makeRecord("ap-southeast-1", ""),
		makeRecord("ap-southeast-1", "deploy-x"),
	})
	require.NoError(t, err)

	prices := map[string]float64{
		"cn-beijing/":             1.0,
		"cn-beijing/deploy-x":     2.0,
		"ap-southeast-1/":         3.0,
		"ap-southeast-1/deploy-x": 4.0,
	}
	for key, price := range prices {
		parts := strings.SplitN(key, "/", 2)
		out := price * 2
		require.NoError(t, SetChannelInternalPricingFor(ChannelPricingIdentity{
			ChannelId: 1, Provider: "aliyun-bailian", Region: parts[0], DeploymentId: parts[1], ModelName: "qwen-max",
		}, ChannelInternalPricing{
			Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(input(price)), OutputUSDPerMillion: MoneyFromFloatPtr(&out),
		}))
	}
	for key, price := range prices {
		parts := strings.SplitN(key, "/", 2)
		effective := ResolveEffectiveChannelPricingFor(ChannelPricingIdentity{
			ChannelId: 1, Provider: "aliyun-bailian", Region: parts[0], DeploymentId: parts[1], ModelName: "qwen-max",
		})
		require.True(t, effective.Billable, key)
		require.NotNil(t, effective.Pricing)
		assert.InDelta(t, price/2, effective.Pricing.ModelRatio, 1e-9, key)
	}

	unknown := ResolveEffectiveChannelPricingFor(ChannelPricingIdentity{
		ChannelId: 1, Provider: "aliyun-bailian", Region: "eu-central-1", ModelName: "qwen-max",
	})
	assert.True(t, unknown.Exists)
	assert.False(t, unknown.Billable)
	assert.Equal(t, ChannelPricingReasonIdentityMissing, unknown.Reason)

	legacy := ResolveEffectiveChannelPricing(1, "qwen-max")
	assert.False(t, legacy.Billable, "legacy lookup must not pick one of several identities")
	assert.NotEmpty(t, legacy.Reason)
}

// Bailian rows store the model's inference provider, not the channel vendor.
// A single region/deployment row must still match without guessing between
// different identities.
func TestResolveIdentityAcceptsSingleBailianInferenceProviderRow(t *testing.T) {
	setupChannelModelPricingDB(t)
	record := officialRecord(1, "qwen-plus", "bailian-official")
	record.Provider = "qwen"
	record.ModelProvider = "qwen"
	record.Region = "cn-beijing"
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	input, output := 2.0, 4.0
	require.NoError(t, SetChannelInternalPricingFor(ChannelPricingIdentity{
		ChannelId: 1, Provider: "uterbailian", Region: "cn-beijing", ModelName: "qwen-plus",
	}, ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output)}))

	effective := ResolveEffectiveChannelPricingFor(ChannelPricingIdentity{
		ChannelId: 1, Provider: "uterbailian", Region: "cn-beijing", ModelName: "qwen-plus",
	})
	require.True(t, effective.Billable)
	assert.InDelta(t, 1.0, effective.Pricing.ModelRatio, 1e-9)
}

func TestResolveChannelPricingIdentityConcurrentIsolation(t *testing.T) {
	// A file-backed database keeps every pooled connection on the same data;
	// :memory: opens a separate empty database per connection.
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/pricing-concurrent.db"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))
	previous := DB
	DB = db
	InvalidateChannelPricingCache()
	t.Cleanup(func() {
		DB = previous
		InvalidateChannelPricingCache()
	})
	input := func(value float64) *float64 { v := value; return &v }
	identities := []struct {
		region     string
		deployment string
		price      float64
	}{
		{"cn-beijing", "", 1},
		{"cn-beijing", "deploy-x", 2},
		{"ap-southeast-1", "", 3},
		{"ap-southeast-1", "deploy-x", 4},
	}
	for _, item := range identities {
		record := officialRecord(1, "qwen-max", "bailian-official")
		record.Provider = "aliyun-bailian"
		record.Region = item.region
		record.DeploymentId = item.deployment
		_, upsertErr := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
		require.NoError(t, upsertErr)
		out := item.price * 2
		require.NoError(t, SetChannelInternalPricingFor(ChannelPricingIdentity{
			ChannelId: 1, Provider: "aliyun-bailian", Region: item.region, DeploymentId: item.deployment, ModelName: "qwen-max",
		}, ChannelInternalPricing{
			Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(input(item.price)), OutputUSDPerMillion: MoneyFromFloatPtr(&out),
		}))
	}

	var wg sync.WaitGroup
	failures := make(chan string, 1)
	report := func(reason string) {
		select {
		case failures <- reason:
		default:
		}
	}
	for i := 0; i < 8; i++ {
		for _, item := range identities {
			item := item
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 5; j++ {
					effective := ResolveEffectiveChannelPricingFor(ChannelPricingIdentity{
						ChannelId: 1, Provider: "aliyun-bailian",
						Region: item.region, DeploymentId: item.deployment, ModelName: "qwen-max",
					})
					if !effective.Billable || effective.Pricing == nil {
						report("not billable")
						return
					}
					if math.Abs(effective.Pricing.ModelRatio-item.price/2) > 1e-9 {
						report("cross-region price")
						return
					}
				}
			}()
		}
	}
	wg.Wait()
	close(failures)
	for failure := range failures {
		t.Fatal(failure)
	}
}

func TestResolveSnapshotsPurchasePrice(t *testing.T) {
	setupChannelModelPricingDB(t)
	purchase, purchaseOutput := 0.5, 1.5
	normalized, _ := common.Marshal(ChannelOfficialPricing{
		Currency:    "CNY",
		FXRateToUSD: 7.3,
		Unit:        "per_1m_token",
		ChannelPrice: &ChannelPricingTier{
			RangeName: "Default", Unit: "per_1m_token", InputPerMillionUSD: MoneyFromFloatPtr(&purchase),
			OutputPerMillionUSD: MoneyFromFloatPtr(&purchaseOutput),
		},
		Tiers: []ChannelPricingTier{{RangeName: "Default", Unit: "per_1m_token", InputPerMillionUSD: MoneyFromFloatPtr(&purchase)}},
	})
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 3, Provider: "aliyun-bailian", Region: "cn-beijing", ModelName: "qwen-snap",
		Currency: "USD", OfficialPricing: `{}`, NormalizedPricing: string(normalized),
		Source: "bailian-official", FetchedAt: time.Now().Unix(),
	}})
	require.NoError(t, err)
	input, output := 1.0, 2.0
	require.NoError(t, SetChannelInternalPricingFor(ChannelPricingIdentity{
		ChannelId: 3, Provider: "aliyun-bailian", Region: "cn-beijing", ModelName: "qwen-snap",
	}, ChannelInternalPricing{Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output)}))

	effective := ResolveEffectiveChannelPricingFor(ChannelPricingIdentity{
		ChannelId: 3, Provider: "aliyun-bailian", Region: "cn-beijing", ModelName: "qwen-snap",
	})
	require.True(t, effective.Billable)
	require.NotNil(t, effective.Pricing.PurchaseUSD)
	assert.InDelta(t, 0.5, *effective.Pricing.PurchaseUSD, 1e-9)
	assert.Equal(t, "CNY", effective.Pricing.Currency)
	assert.InDelta(t, 7.3, effective.Pricing.FXRate, 1e-9)

	// No operator contract exists, so the quote is frozen as an unverified
	// per-dimension estimate: the output price must be present and the contract
	// version must stay empty, which is what separates an estimate from a deal.
	require.Contains(t, effective.Pricing.PurchaseContract, `"output_per_million_usd":1.5`)
	assert.Empty(t, effective.Pricing.PurchaseVersion)
	assert.False(t, effective.Pricing.PurchaseVerified)
}

func TestChannelPurchasePrimaryUSDFromUniqueComponent(t *testing.T) {
	component := func(amount float64) ChannelPricingRawComponent {
		return ChannelPricingRawComponent{Type: "per_image", NormalizedUSD: MoneyFromFloat(amount)}
	}
	perUnit, single, repeated := 0.04, 0.017, 0.09
	for _, tc := range []struct {
		name     string
		tier     ChannelPricingTier
		expected *float64
	}{
		{name: "per unit wins", tier: ChannelPricingTier{Unit: "per_image", PerUnitUSD: MoneyFromFloatPtr(&perUnit)}, expected: &perUnit},
		{name: "single component", tier: ChannelPricingTier{Unit: "per_image", RawComponents: []ChannelPricingRawComponent{component(single)}}, expected: &single},
		{name: "repeated component", tier: ChannelPricingTier{Unit: "per_second", RawComponents: []ChannelPricingRawComponent{component(repeated), component(repeated)}}, expected: &repeated},
		{name: "conflicting resolutions", tier: ChannelPricingTier{Unit: "per_second", RawComponents: []ChannelPricingRawComponent{component(0.09), component(0.18)}}},
		{name: "no positive amount", tier: ChannelPricingTier{Unit: "per_image", RawComponents: []ChannelPricingRawComponent{component(0)}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := common.Marshal(ChannelOfficialPricing{Unit: tc.tier.Unit, ChannelPrice: &tc.tier})
			require.NoError(t, err)
			got := channelPurchasePrimaryUSD(string(raw))
			if tc.expected == nil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.InDelta(t, *tc.expected, *got, 1e-9)
		})
	}
}

func TestChannelPurchaseEstimatePricesEveryTokenDimension(t *testing.T) {
	input, output, cache := 1.7964071856287427, 5.389221556886228, 0.3592814371257485
	perImage := 0.020989505247376312
	tokenQuote, err := common.Marshal(ChannelOfficialPricing{
		Unit:   ChannelPricingModePerMillionTokens,
		Source: "https://help.aliyun.com/zh/model-studio/model-pricing",
		ChannelPrice: &ChannelPricingTier{
			RangeName: "0-1M", Unit: "per_1m_tokens",
			InputPerMillionUSD:  MoneyFromFloatPtr(&input),
			OutputPerMillionUSD: MoneyFromFloatPtr(&output),
			CachePerMillionUSD:  MoneyFromFloatPtr(&cache),
		},
	})
	require.NoError(t, err)
	expressionQuote, err := common.Marshal(ChannelOfficialPricing{
		Unit:        ChannelPricingModePerMillionTokens,
		BillingExpr: `tier("base", p * 1)`,
		ChannelPrice: &ChannelPricingTier{
			RangeName: "base", InputPerMillionUSD: MoneyFromFloatPtr(&input),
		},
	})
	require.NoError(t, err)
	imageQuote, err := common.Marshal(ChannelOfficialPricing{
		Unit: "per_image",
		ChannelPrice: &ChannelPricingTier{
			RangeName: "standard", Unit: "per_image",
			RawComponents: []ChannelPricingRawComponent{{Type: "image_standard", NormalizedUSD: MoneyFromFloat(perImage)}},
		},
	})
	require.NoError(t, err)

	cost := channelPurchaseEstimateCost(string(tokenQuote))
	require.NotNil(t, cost)
	assert.False(t, cost.Verified, "a public quote is never a confirmed contract")
	assert.Equal(t, ChannelPricingModePerMillionTokens, cost.Pricing.Mode)
	require.Len(t, cost.Pricing.Tiers, 1)
	tier := cost.Pricing.Tiers[0]
	require.NotNil(t, tier.OutputUSDPerMillion)
	assert.InDelta(t, output, tier.OutputUSDPerMillion.Float64(), 1e-12)
	require.NotNil(t, tier.CacheUSDPerMillion)
	assert.InDelta(t, cache, tier.CacheUSDPerMillion.Float64(), 1e-12)
	assert.Equal(t, "https://help.aliyun.com/zh/model-studio/model-pricing", cost.Source)

	// An expression quote cannot be reduced to scalars, and a single-unit image
	// quote already is its whole cost, so neither becomes an estimate.
	assert.Nil(t, channelPurchaseEstimateCost(string(expressionQuote)))
	assert.Nil(t, channelPurchaseEstimateCost(string(imageQuote)))
}

func TestNormalizeTieredTablePricingBuildsExecutableExpression(t *testing.T) {
	input1, output1 := 1.0, 4.0
	input2, output2 := 2.0, 8.0
	pricing := ChannelInternalPricing{
		Mode: ChannelPricingModeTieredTable,
		Tiers: []ChannelInternalPricingTier{
			{RangeName: "0-32k", MaxInputTokens: 32 * 1024, InputUSDPerMillion: MoneyFromFloatPtr(&input1), OutputUSDPerMillion: MoneyFromFloatPtr(&output1), Unit: ChannelPricingModePerMillionTokens},
			{RangeName: "32k-128k", MinInputTokens: 32 * 1024, MaxInputTokens: 128 * 1024, InputUSDPerMillion: MoneyFromFloatPtr(&input2), OutputUSDPerMillion: MoneyFromFloatPtr(&output2), Unit: ChannelPricingModePerMillionTokens},
		},
	}
	billing, err := NormalizeChannelInternalPricing(&pricing)
	require.NoError(t, err)
	require.Equal(t, ChannelPricingModeTieredTable, billing.Mode)
	assert.Contains(t, billing.BillingExpr, `tier("0-32k"`)
	assert.Contains(t, billing.BillingExpr, `tier("32k-128k"`)
	assert.Contains(t, billing.BillingExpr, "len <= 32768")

	mixed := pricing
	mixed.Tiers = append([]ChannelInternalPricingTier(nil), pricing.Tiers...)
	mixed.Tiers[1].TimeBand = "night"
	_, err = NormalizeChannelInternalPricing(&mixed)
	require.ErrorContains(t, err, "mix time bands")

	missing := pricing
	missing.Tiers = append([]ChannelInternalPricingTier(nil), pricing.Tiers...)
	missing.Tiers[1].InputUSDPerMillion = nil
	_, err = NormalizeChannelInternalPricing(&missing)
	require.ErrorContains(t, err, "positive input")

	nonToken := pricing
	nonToken.Tiers = append([]ChannelInternalPricingTier(nil), pricing.Tiers...)
	nonToken.Tiers[1].Unit = ChannelPricingModePerSecond
	nonToken.Tiers[1].PerUnitUSD = MoneyFromFloatPtr(&input1)
	_, err = NormalizeChannelInternalPricing(&nonToken)
	require.ErrorContains(t, err, "not executable")
}

func TestNormalizeModalityPricesBuildExpression(t *testing.T) {
	input, output := 2.0, 4.0
	image, thinkingInput, thinkingOutput := 1.5, 3.0, 6.0
	thinkingCache, multiOutput, cache := 0.5, 5.0, 1.0
	pricing := ChannelInternalPricing{
		Mode:               ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output), CacheUSDPerMillion: MoneyFromFloatPtr(&cache),
		ImageInputUSDPerMillion: MoneyFromFloatPtr(&image), ThinkingInputUSDPerMillion: MoneyFromFloatPtr(&thinkingInput),
		ThinkingOutputUSDPerMillion: MoneyFromFloatPtr(&thinkingOutput), ThinkingCacheUSDPerMillion: MoneyFromFloatPtr(&thinkingCache),
		MultiInputOutputUSDPerMillion: MoneyFromFloatPtr(&multiOutput),
	}
	billing, err := NormalizeChannelInternalPricing(&pricing)
	require.NoError(t, err)
	require.Equal(t, ChannelPricingModePerMillionTokens, billing.Mode)
	require.NotEmpty(t, billing.BillingExpr)
	assert.Contains(t, billing.BillingExpr, "img * 1.5")
	assert.Contains(t, billing.BillingExpr, "rt > 0 ? 3 : 2")
	assert.Contains(t, billing.BillingExpr, "rt > 0 ? 6 : (img > 0 ? 5 : 4)")
	assert.Contains(t, billing.BillingExpr, "cr * (rt > 0 ? 0.5 : ")

	tierPricing := ChannelInternalPricing{
		Mode: ChannelPricingModeTieredTable,
		Tiers: []ChannelInternalPricingTier{{
			RangeName: "base", InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
			ImageInputUSDPerMillion: MoneyFromFloatPtr(&image), ThinkingOutputUSDPerMillion: MoneyFromFloatPtr(&thinkingOutput),
			Unit: ChannelPricingModePerMillionTokens,
		}},
	}
	billing, err = NormalizeChannelInternalPricing(&tierPricing)
	require.NoError(t, err)
	assert.Contains(t, billing.BillingExpr, "img * 1.5")
	assert.Contains(t, billing.BillingExpr, "rt > 0 ? 6 : 4")
}

func TestNormalizeAudioAbsolutePricesDeriveRatios(t *testing.T) {
	input, output := 2.0, 4.0
	audioInput, audioOutput := 0.5, 1.0
	stale := 0.1
	pricing := ChannelInternalPricing{
		Mode:               ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
		AudioInputUSDPerMillion: MoneyFromFloatPtr(&audioInput), AudioOutputUSDPerMillion: MoneyFromFloatPtr(&audioOutput),
		AudioRatio: &stale,
	}
	billing, err := NormalizeChannelInternalPricing(&pricing)
	require.NoError(t, err)
	require.NotNil(t, billing.AudioRatio)
	require.NotNil(t, billing.AudioCompletionRatio)
	assert.InDelta(t, 0.25, *billing.AudioRatio, 1e-9)
	assert.InDelta(t, 0.25, *billing.AudioCompletionRatio, 1e-9)
}

func TestSetChannelInternalPricingWithAuditIsAtomic(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	input, output := 1.0, 2.0
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 5, Provider: "test", ModelName: "atomic-model",
		Currency: "USD", Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)
	identity := ChannelPricingIdentity{ChannelId: 5, Provider: "test", ModelName: "atomic-model"}
	old := input
	newPrice := 2.0
	require.NoError(t, SetChannelInternalPricingWithAudit(identity, ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&old), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
	}, "", ChannelPricingHistory{Source: "manual"}))
	var history []ChannelPricingHistory
	require.NoError(t, db.Where("channel_id = ?", 5).Find(&history).Error)
	require.Len(t, history, 1)

	require.NoError(t, db.Migrator().DropTable(&ChannelPricingHistory{}))
	err = SetChannelInternalPricingWithAudit(identity, ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&newPrice), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
	}, "", ChannelPricingHistory{Source: "manual"})
	require.Error(t, err, "a failed history write must fail the price change")

	row, err := GetChannelModelPricingFor(identity)
	require.NoError(t, err)
	var stored ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &stored))
	require.NotNil(t, stored.InputUSDPerMillion)
	assert.InDelta(t, 1.0, stored.InputUSDPerMillion.Float64(), 1e-9, "price must roll back with the history failure")
}

func TestSetChannelInternalPricingWithAuditKeepsUpstreamGroupInHistory(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	conditionKey := UpstreamGroupConditionKey("claude")
	input, output := 1.0, 2.0
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 9, Provider: "uterroute", ModelName: "group-model",
		ConditionKey: conditionKey, Currency: "USD", Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)
	identity := ChannelPricingIdentity{
		ChannelId: 9, Provider: "uterroute", ModelName: "group-model",
		Dimensions: ChannelPricingDimensions{ConditionKey: conditionKey},
	}
	require.NoError(t, SetChannelInternalPricingWithAudit(identity, ChannelInternalPricing{
		Mode:               ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
	}, "", ChannelPricingHistory{Source: "manual"}))

	var history []ChannelPricingHistory
	require.NoError(t, db.Where("channel_id = ?", 9).Find(&history).Error)
	require.Len(t, history, 1)
	assert.Equal(t, conditionKey, history[0].ConditionKey)
}

func TestSetChannelInternalPricingWithAuditRejectsStaleVersion(t *testing.T) {
	setupChannelModelPricingDB(t)
	input, output := 1.0, 2.0
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 6, Provider: "test", ModelName: "versioned-model",
		Currency: "USD", Source: "test", FetchedAt: 100,
	}})
	require.NoError(t, err)
	identity := ChannelPricingIdentity{ChannelId: 6, Provider: "test", ModelName: "versioned-model"}
	require.NoError(t, SetChannelInternalPricingFor(identity, ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
	}))
	err = SetChannelInternalPricingWithAudit(identity, ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&output), OutputUSDPerMillion: MoneyFromFloatPtr(&input),
	}, "stale-version", ChannelPricingHistory{Source: "manual"})
	require.ErrorIs(t, err, ErrChannelPricingVersionConflict)
	var history []ChannelPricingHistory
	require.NoError(t, DB.Where("channel_id = ?", 6).Find(&history).Error)
	assert.Empty(t, history, "a version conflict must not write history")
}

func TestLoadChannelInternalPricesKeepsPerChannelAndReviewEntries(t *testing.T) {
	setupChannelModelPricingDB(t)
	inputA, outputA := 1.0, 2.0
	inputB, outputB := 0.8, 1.6
	normalized := func(input, output float64) string {
		encoded, err := common.Marshal(ChannelOfficialPricing{
			Currency: "USD",
			Unit:     "per_1m_token",
			Tiers: []ChannelPricingTier{{
				RangeName: "Default", Unit: "per_1m_token",
				InputPerMillionUSD: MoneyFromFloatPtr(&input), OutputPerMillionUSD: MoneyFromFloatPtr(&output),
			}},
		})
		require.NoError(t, err)
		return string(encoded)
	}
	internal := func(input, output float64) string {
		encoded, err := common.Marshal(ChannelInternalPricing{
			Mode:               ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
			Source: "bailian-catalog",
		})
		require.NoError(t, err)
		return string(encoded)
	}
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{
		{ChannelId: 1, Provider: "bailian", ModelName: "shared", Currency: "USD", NormalizedPricing: normalized(inputA, outputA), InternalPricing: internal(inputA, outputA), Source: "bailian-official"},
		{ChannelId: 2, Provider: "bailian", ModelName: "shared", Currency: "USD", NormalizedPricing: normalized(inputB, outputB), InternalPricing: internal(inputB, outputB), Source: "bailian-official"},
		{ChannelId: 3, Provider: "bailian", ModelName: "review-only", Currency: "USD", NormalizedPricing: normalized(3, 6), Source: "bailian-official"},
	})
	require.NoError(t, err)
	// Mark channel 3's row review-only.
	require.NoError(t, DB.Model(&ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", 3, "review-only").
		Update("pricing_status", ChannelPricingStatusNeedsReview).Error)
	InvalidatePricingCache()

	best, byChannel, _, _ := loadChannelInternalPrices([]AbilityWithChannel{
		{Ability: Ability{ChannelId: 1, Model: "shared", Enabled: true}, ChannelName: "阿里百炼", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 2, Model: "shared", Enabled: true}, ChannelName: "优特渠道", ChannelStatus: common.ChannelStatusEnabled},
		{Ability: Ability{ChannelId: 3, Model: "review-only", Enabled: true}, ChannelName: "阿里百炼", ChannelStatus: common.ChannelStatusEnabled},
	})
	// Channels stay isolated: the representative is the lowest channel ID, and
	// both channels keep their own ratio untouched.
	require.InDelta(t, 0.5, best["shared"].modelRatio, 1e-9, "representative follows channel ID, not price")
	require.Len(t, byChannel["shared"], 2)
	require.InDelta(t, 0.5, byChannel["shared"]["阿里百炼"].modelRatio, 1e-9)
	require.InDelta(t, 0.4, byChannel["shared"]["优特渠道"].modelRatio, 1e-9)
	review := byChannel["review-only"]["阿里百炼"]
	require.Equal(t, -1, review.quotaType)
	require.Equal(t, ChannelPricingStatusNeedsReview, review.status)
	require.NotNil(t, review.officialTier)
}

// Regression: a tiered-expression row carries no single amount (its inputUSD is
// a placeholder of 1). It must never win the lowest-price comparison against a
// configured absolute row for the same channel and model, whichever order the
// database returns them in.
func TestLoadChannelInternalPricesAbsolutePriceWinsOverExpressionRow(t *testing.T) {
	setupChannelModelPricingDB(t)
	input, output := 6.6, 33.0
	officialInput, officialOutput := 10.0, 50.0
	normalized, err := common.Marshal(ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
		Tiers: []ChannelPricingTier{{
			RangeName: "Default", Unit: "per_1m_token",
			InputPerMillionUSD: MoneyFromFloatPtr(&officialInput), OutputPerMillionUSD: MoneyFromFloatPtr(&officialOutput),
		}},
	})
	require.NoError(t, err)
	absolute, err := common.Marshal(ChannelInternalPricing{
		Mode:               ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
		Source: "batch",
	})
	require.NoError(t, err)
	expression, err := common.Marshal(ChannelInternalPricing{
		Mode:        ChannelPricingModeTieredExpr,
		BillingExpr: `tier("base", p * 10 + c * 50) * 1.1`,
		Source:      "newapi-expression",
	})
	require.NoError(t, err)
	records := []ChannelOfficialPricingRecord{
		{ChannelId: 9, Provider: "uterroute", ModelName: "m", Currency: "USD",
			NormalizedPricing: string(normalized), InternalPricing: string(absolute), Source: "uterroute-official"},
		{ChannelId: 9, Provider: "newapi-compatible", ModelName: "m", Currency: "USD",
			NormalizedPricing: `{}`, InternalPricing: string(expression), Source: "newapi:/api/pricing"},
	}
	// Both orders must select the absolute row.
	for _, order := range [][]ChannelOfficialPricingRecord{records, {records[1], records[0]}} {
		require.NoError(t, DB.Exec("DELETE FROM channel_model_pricing").Error)
		_, err = UpsertChannelOfficialPricing(order)
		require.NoError(t, err)
		InvalidatePricingCache()

		best, byChannel, _, _ := loadChannelInternalPrices([]AbilityWithChannel{
			{Ability: Ability{ChannelId: 9, Model: "m", Enabled: true}, ChannelName: "优特精选", ChannelStatus: common.ChannelStatusEnabled},
		})
		require.Equal(t, 0, best["m"].quotaType, "expression placeholder must not outrank the absolute price")
		require.InDelta(t, 3.3, best["m"].modelRatio, 1e-9) // $6.6 / 2
		require.Equal(t, 0, byChannel["m"]["优特精选"].quotaType)
	}
}

func TestCanonicalModelTagClassifiesSixCategories(t *testing.T) {
	// models.dev semantics: modalities.output decides what a model GENERATES;
	// modalities.input only describes what it accepts. A vision chat model
	// (text+image in, text out) is a Text model, not an Image generator.
	withModalities := func(input, output string) *Model {
		return &Model{InputModalities: input, OutputModalities: output}
	}
	cases := []struct {
		name      string
		model     *Model
		endpoints []constant.EndpointType
		want      string
	}{
		{"qwen4-max", withModalities("text", "text"), nil, "Text"},
		// Vision understanding must NOT be tagged as image generation.
		{"gpt-4o", withModalities("text,image", "text"), nil, "Text"},
		{"claude-opus-4-6", withModalities("text,image,file", "text"), nil, "Text"},
		// Actual image generators have image in the output modality.
		{"gpt-image-1", withModalities("text", "image"), nil, "Image"},
		{"wan3.0-video", withModalities("text,image", "video"), nil, "Video"},
		{"qwen3-tts-flash", withModalities("text", "audio"), nil, "Audio"},
		{"qwen3.7-text-embedding", nil, nil, "Embedding"},
		{"qwen3.5-omni-plus", nil, nil, "Omni"},
		{"qwen3-coder-plus", withModalities("text", "text"), nil, "Code"},
		// Unsynced model without modality data falls back to legacy names.
		{"un-synced-image-model", &Model{}, nil, "Image"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, canonicalModelTag(tc.name, tc.model, tc.endpoints))
		})
	}
}

func TestUpsertAdoptsLegacyBailianModelProviderIdentity(t *testing.T) {
	setupChannelModelPricingDB(t)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 95, Provider: "qwen", ModelName: "qwen-max", Currency: "USD",
		NormalizedPricing: `{"currency":"USD","channel_price_tiers":[]}`, Source: "bailian-channel",
	}})
	require.NoError(t, err)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 95, Provider: "uterbailian", ModelProvider: "qwen", ModelName: "qwen-max",
		Currency: "USD", NormalizedPricing: `{"currency":"USD","channel_price_tiers":[]}`, Source: "bailian-channel",
	}})
	require.NoError(t, err)

	rows, err := ListChannelModelPricing(95)
	require.NoError(t, err)
	require.Len(t, rows, 1, "the legacy row must be adopted, not duplicated")
	require.Equal(t, "uterbailian", rows[0].Provider)
	require.Equal(t, "qwen", rows[0].ModelProvider)
}

// 第 7.2/7.4 节：newapi-compatible 与 uterapi 是两个独立的渠道身份。
// 旧实现把不同 Provider 的同名模型合并重写，实际会让 Uter-API 借用通用
// New API 渠道的价格。现在必须保留为两条记录。
func TestUpsertKeepsGenericAndUterAPIProvidersIsolated(t *testing.T) {
	setupChannelModelPricingDB(t)
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 96, Provider: "newapi-compatible", ModelName: "claude-a", Currency: "USD",
		NormalizedPricing: `{"currency":"USD","channel_price_tiers":[]}`, Source: "newapi:/api/pricing",
	}})
	require.NoError(t, err)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 96, Provider: "uterapi", ModelName: "claude-a", Currency: "USD",
		NormalizedPricing: `{"currency":"USD","channel_price_tiers":[]}`, Source: "newapi:/api/pricing",
	}})
	require.NoError(t, err)

	rows, err := ListChannelModelPricing(96)
	require.NoError(t, err)
	require.Len(t, rows, 2, "different providers must never be merged or rewritten")
	providers := map[string]bool{}
	for _, row := range rows {
		providers[row.Provider] = true
	}
	assert.True(t, providers["newapi-compatible"])
	assert.True(t, providers["uterapi"])

	// 计费身份也必须各取各的，Uter-API 不会落回通用渠道的价格行。
	generic, reason := selectChannelPricingRow(rows, ChannelPricingIdentity{
		ChannelId: 96, Provider: "newapi-compatible", ModelName: "claude-a",
	})
	require.NotNil(t, generic)
	assert.Empty(t, reason)
	uter, reason := selectChannelPricingRow(rows, ChannelPricingIdentity{
		ChannelId: 96, Provider: "uterapi", ModelName: "claude-a",
	})
	require.NotNil(t, uter)
	assert.Empty(t, reason)
	assert.NotEqual(t, generic.Id, uter.Id)
}

func TestPurchaseCostIsSeparateFromQuoteAndFeedsSnapshot(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	input, output, quote := 2.0, 4.0, 1.2
	normalized := ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		Tiers:        []ChannelPricingTier{{RangeName: "base", InputPerMillionUSD: MoneyFromFloatPtr(&input), OutputPerMillionUSD: MoneyFromFloatPtr(&output), Unit: "per_1m_token"}},
		ChannelPrice: &ChannelPricingTier{RangeName: "quote", InputPerMillionUSD: MoneyFromFloatPtr(&quote), Unit: "per_1m_token"},
	}
	encoded, err := common.Marshal(normalized)
	require.NoError(t, err)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 7, Provider: "test", ModelName: "costed", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "test", FetchedAt: 1,
	}})
	require.NoError(t, err)

	identity := ChannelPricingIdentity{ChannelId: 7, Provider: "test", ModelName: "costed"}
	require.NoError(t, SetChannelInternalPricingFor(identity, ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: MoneyFromFloatPtr(&output), Source: "manual", UpdatedAt: 2,
	}))

	effective := ResolveEffectiveChannelPricingFor(identity)
	require.True(t, effective.Billable)
	require.NotNil(t, effective.Pricing.PurchaseUSD)
	assert.InDelta(t, 1.2, *effective.Pricing.PurchaseUSD, 1e-9, "without a contract cost the public quote is used")
	assert.False(t, effective.Pricing.PurchaseVerified)

	contractInput, contractOutput := 0.8, 1.6
	require.NoError(t, SetChannelPurchaseCostFor(identity, ChannelPurchaseCost{
		Pricing: ChannelInternalPricing{
			Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&contractInput),
			OutputUSDPerMillion: MoneyFromFloatPtr(&contractOutput),
		},
		Verified: true, Source: "contract-2026",
	}))

	effective = ResolveEffectiveChannelPricingFor(identity)
	require.NotNil(t, effective.Pricing.PurchaseUSD)
	assert.InDelta(t, 0.8, *effective.Pricing.PurchaseUSD, 1e-9, "contract cost overrides the quote")
	assert.True(t, effective.Pricing.PurchaseVerified)
	assert.Equal(t, "contract-2026", effective.Pricing.PurchaseSource)

	var row ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 7, "costed").First(&row).Error)
	assert.Contains(t, row.PurchasePricing, `"verified":true`)
}

func TestBillingPriceSnapshotIsImmutablePerIdentity(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&BillingPriceSnapshot{}))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })

	first := BillingPriceSnapshot{
		RequestId: "req-1", ModelName: "gpt-a", ChannelId: 3,
		PricingVersion: "v1", BillingMode: ChannelPricingModePerMillionTokens, CreatedAt: 10,
	}
	require.NoError(t, SaveBillingPriceSnapshot(first))
	require.NoError(t, SaveBillingPriceSnapshot(BillingPriceSnapshot{
		RequestId: "req-1", ModelName: "gpt-a", ChannelId: 3,
		PricingVersion: "v2", CreatedAt: 20,
	}))

	got, err := GetBillingPriceSnapshot("req-1", "", "gpt-a")
	require.NoError(t, err)
	assert.Equal(t, "v1", got.PricingVersion, "a retry must not rewrite the original contract")

	require.NoError(t, SaveBillingPriceSnapshot(BillingPriceSnapshot{
		RequestId: "req-2", TaskId: "task-9", ModelName: "video-a", ChannelId: 3, PricingVersion: "v3",
	}))
	got, err = GetBillingPriceSnapshot("req-2", "task-9", "video-a")
	require.NoError(t, err)
	assert.Equal(t, "v3", got.PricingVersion)

	rows, err := ListBillingPriceSnapshots(3, 10)
	require.NoError(t, err)
	assert.Len(t, rows, 2)
}

func TestUpsertDisplayOnlyReviewRecordKeepsSaleContract(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	input, output := 2.0, 4.0
	internal, err := common.Marshal(ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: MoneyFromFloatPtr(&output), Source: "uterroute-discount", UpdatedAt: 1,
	})
	require.NoError(t, err)
	normalized := `{"currency":"USD","unit":"expression","needs_review":true,"review_reasons":["HISTORICAL_SNAPSHOT"]}`
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 61, Provider: "uterroute", ModelName: "reviewed", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: normalized,
		InternalPricing: string(internal), Source: "uterroute-official", FetchedAt: time.Now().Unix(),
	}})
	require.NoError(t, err)
	var row ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 61, "reviewed").First(&row).Error)
	assert.NotEmpty(t, row.InternalPricing, "展示型来源保留⑥定价契约，不靠清空价格字段做门禁")
	assert.Equal(t, ChannelPricingStatusConfigured, row.PricingStatus,
		"倍率/历史快照来源只作展示 provenance，不参与审核判断")
	effective := ResolveEffectiveChannelPricing(61, "reviewed")
	assert.True(t, effective.Billable, "真实阻断条件只剩 pricing_status 与计费契约")
}

func TestReviewGateKeepsBatchPriceAndParksAutoPrice(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	input, output := 2.0, 4.0
	batchPricing, _ := common.Marshal(ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: MoneyFromFloatPtr(&output), Source: "batch", UpdatedAt: 1,
	})
	autoPricing, _ := common.Marshal(ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: MoneyFromFloatPtr(&output), Source: "bailian-channel", UpdatedAt: 1,
	})
	normalized := `{"currency":"USD","unit":"per_1m_token","needs_review":true,"review_reasons":["multiple cache read prices"]}`
	for name, internal := range map[string]string{"batch-row": string(batchPricing), "auto-row": string(autoPricing)} {
		require.NoError(t, db.Create(&ChannelModelPricing{
			ChannelId: 71, Provider: "test", ModelName: name, NormalizedPricing: normalized,
			InternalPricing: internal, PricingStatus: ChannelPricingStatusConfigured,
		}).Error)
	}
	parked, err := EnforcePricingReviewGate()
	require.NoError(t, err)
	assert.Equal(t, 1, parked)

	var batchRow, autoRow ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 71, "batch-row").First(&batchRow).Error)
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 71, "auto-row").First(&autoRow).Error)
	assert.Equal(t, ChannelPricingStatusConfigured, batchRow.PricingStatus)
	assert.NotEmpty(t, batchRow.InternalPricing)
	assert.Equal(t, ChannelPricingStatusNeedsReview, autoRow.PricingStatus)
	assert.NotEmpty(t, autoRow.InternalPricing, "⑥契约保留，计费由 pricing_status 阻断")
	assert.Equal(t, "STATUS_NOT_CONFIGURED",
		ChannelPricingBillableReason(autoRow, "", time.Now()))
}

func TestAutoDerivedSourcesAgreeAcrossFunctions(t *testing.T) {
	for _, source := range []string{
		"uterroute-discount", "bailian-channel", "newapi:/api/pricing",
		"generic:/api/pricing", "uterapi-group", "apiko-expression",
	} {
		require.True(t, autoDerivedInternalSource(source), source)
		encoded, err := common.Marshal(ChannelInternalPricing{Source: source})
		require.NoError(t, err)
		require.True(t, internalPricingReplaceable(string(encoded)), source)
	}
	encoded, err := common.Marshal(ChannelInternalPricing{Source: "operator"})
	require.NoError(t, err)
	require.False(t, internalPricingReplaceable(string(encoded)))
}

func TestChannelUsesScopedPricing(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: 77, Provider: "uterapi", ModelName: "gpt-a",
	}).Error)
	InvalidateChannelPricingPresence(77)
	InvalidateChannelPricingPresence(78)

	assert.True(t, ChannelUsesScopedPricing(77))
	assert.False(t, ChannelUsesScopedPricing(78))
}

// 显式定价模式必须压过“价格表是否有行”的旧推断。
func TestChannelScopedPricingRequiredHonoursExplicitMode(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: 79, Provider: "uterroute", ModelName: "m-a",
	}).Error)
	InvalidateChannelPricingPresence(79)
	InvalidateChannelPricingPresence(80)

	assert.True(t, ChannelScopedPricingRequired(80, "CHANNEL_SCOPED_PENDING"))
	assert.True(t, ChannelScopedPricingRequired(79, "CHANNEL_SCOPED_ACTIVE"))
	assert.False(t, ChannelScopedPricingRequired(79, "GLOBAL_LEGACY"))
	// 未打标签的旧渠道保持历史行为。
	assert.True(t, ChannelScopedPricingRequired(79, ""))
	assert.False(t, ChannelScopedPricingRequired(80, ""))
}

func TestListOrphanChannelPricing(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	require.NoError(t, db.AutoMigrate(&Channel{}))
	require.NoError(t, db.Create(&Channel{Id: 1, Name: "live", Status: 1}).Error)
	require.NoError(t, db.Create(&ChannelModelPricing{ChannelId: 1, Provider: "p", ModelName: "a"}).Error)
	require.NoError(t, db.Create(&ChannelModelPricing{ChannelId: 99, Provider: "p", ModelName: "b"}).Error)
	require.NoError(t, db.Create(&ChannelModelPricing{ChannelId: 99, Provider: "p", ModelName: "c"}).Error)

	orphans, err := ListOrphanChannelPricing()
	require.NoError(t, err)
	require.Len(t, orphans, 1)
	assert.Equal(t, 99, orphans[0].ChannelId)
	assert.EqualValues(t, 2, orphans[0].Count)

	rows, err := ListOrphanChannelPricingRows()
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, 99, rows[0].ChannelId)
}

func TestPricingOwnerMapping(t *testing.T) {
	assert.Equal(t, ChannelPricingOwnerAuto, PricingOwnerForSource("newapi-expression"))
	assert.Equal(t, ChannelPricingOwnerAuto, PricingOwnerForSource("bailian-channel"))
	assert.Equal(t, ChannelPricingOwnerApproved, PricingOwnerForSource("review-approved"))
	assert.Equal(t, ChannelPricingOwnerApproved, PricingOwnerForSource("batch-approved"))
	assert.Equal(t, ChannelPricingOwnerBatch, PricingOwnerForSource("batch"))
	assert.Equal(t, ChannelPricingOwnerOperator, PricingOwnerForSource("manual"))
	assert.Empty(t, PricingOwnerForSource(""))
}

func TestPricingOwnerBlocksBatchRule(t *testing.T) {
	cases := []struct {
		name     string
		owner    string
		source   string
		expected bool
	}{
		{"人工售价", "", "manual", true},
		{"审批售价", "", "review-approved", true},
		{"批量审批售价", "", "batch-approved", true},
		{"批量售价可被批量规则刷新", "", "batch", false},
		{"未知来源历史售价", "", "legacy-import", true},
		{"空来源历史售价", "", "", true},
		{"自动来源售价", "", "newapi-expression", false},
		{"Uter Route 自动来源", "", "uterroute-discount", false},
		{"显式 OPERATOR 覆盖自动来源", ChannelPricingOwnerOperator, "newapi-expression", true},
		{"残留 AUTO owner 保护人工来源", ChannelPricingOwnerAuto, "manual", true},
		{"AUTO owner 可刷新自动来源", ChannelPricingOwnerAuto, "newapi-expression", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, PricingOwnerBlocksBatchRule(tc.owner, tc.source))
		})
	}
}

// Uter-API 的自动派生售价带分组倍率后，来源被改写为
// "uterapi:/api/pricing#group=<name>"。它仍是自动价：失去分组授权时必须能被
// MarkChannelPricingNeedsReviewForModels 清除，不能因来源前缀不识别而被当作
// 人工价保护起来继续计费。
//
// 品牌渠道（66 Uter-Claude / 67 Uter-GPT）走同一套来源格式，只是 provider
// 前缀不同。缺它们的白名单时，自动售价被判成 OPERATOR，批量规则永久返回
// RULE_MANUAL_PRICE_PROTECTED，运营配的倍率一次也应用不上。
func TestUterAPIGroupRatioSourceIsAutoDerived(t *testing.T) {
	cases := []string{
		"uterapi:/api/pricing",
		"uterapi:/api/pricing#group=Claude-max",
		"uterapi:/api/pricing#group=Codex Pro",
		"uterclaude:/api/pricing#group=Claude-kiro",
		"uterclaude:/api/pricing",
		"utergpt:/api/pricing#group=Codex Pro",
		"utergpt:/api/pricing",
	}
	for _, source := range cases {
		assert.True(t, IsAutoDerivedPricingSource(source), "source=%q", source)
		assert.Equal(t, ChannelPricingOwnerAuto, PricingOwnerForSource(source), "source=%q", source)
		// 自动来源必须能被批量规则重算，否则售价永远停在同步时的换算值。
		assert.False(t, PricingOwnerBlocksBatchRule("", source),
			"source=%q must not block the batch rule", source)
	}
}

// 人工价格必须靠显式所有权阻止自动同步覆盖，而不是继续猜测 Source 字符串。
func TestPricingOwnerProtectsOperatorPriceFromSync(t *testing.T) {
	setupChannelModelPricingDB(t)
	record := officialRecord(97, "owner-protected", "newapi-expression")
	record.InternalPricing = `{"mode":"per_1m_token","input_per_million_usd":1,"output_per_million_usd":2,"source":"manual"}`
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	row, err := GetChannelModelPricing(97, "owner-protected")
	require.NoError(t, err)
	assert.Equal(t, ChannelPricingOwnerOperator, row.PricingOwner)

	record.InternalPricing = `{"mode":"per_1m_token","input_per_million_usd":9,"output_per_million_usd":9,"source":"newapi-expression"}`
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	row, err = GetChannelModelPricing(97, "owner-protected")
	require.NoError(t, err)
	assert.Contains(t, row.InternalPricing, `"input_per_million_usd":1`)
	assert.Equal(t, ChannelPricingOwnerOperator, row.PricingOwner)
}

// AUTO 价格可以被后续同步刷新；APPROVED 价格即使官方记录被标记待审核也不清除。
// 原始 SQL 改价可能留下过期 owner；此时必须以价格自身的 Source 为准，
// 不能把人工价格当作自动价格覆盖。
func TestStaleAutoOwnerDoesNotOverwriteManualPrice(t *testing.T) {
	setupChannelModelPricingDB(t)
	record := officialRecord(100, "stale-owner", "newapi-expression")
	record.InternalPricing = `{"mode":"per_1m_token","input_per_million_usd":1,"source":"newapi-expression"}`
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	require.NoError(t, DB.Model(&ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", 100, "stale-owner").
		Update("internal_pricing", `{"mode":"per_1m_token","input_per_million_usd":9,"source":"manual"}`).Error)

	record.InternalPricing = `{"mode":"per_1m_token","input_per_million_usd":2,"source":"newapi-expression"}`
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	row, err := GetChannelModelPricing(100, "stale-owner")
	require.NoError(t, err)
	assert.Contains(t, row.InternalPricing, `"input_per_million_usd":9`)
}

func TestPricingOwnerRefreshesAutoAndKeepsApproved(t *testing.T) {
	setupChannelModelPricingDB(t)
	record := officialRecord(98, "owner-auto", "newapi-expression")
	record.InternalPricing = `{"mode":"per_1m_token","input_per_million_usd":1,"source":"newapi-expression"}`
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	row, err := GetChannelModelPricing(98, "owner-auto")
	require.NoError(t, err)
	assert.Equal(t, ChannelPricingOwnerAuto, row.PricingOwner)

	record.InternalPricing = `{"mode":"per_1m_token","input_per_million_usd":2,"source":"newapi-expression"}`
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	row, err = GetChannelModelPricing(98, "owner-auto")
	require.NoError(t, err)
	assert.Contains(t, row.InternalPricing, `"input_per_million_usd":2`)

	approved := `{"mode":"per_1m_token","input_per_million_usd":3,"source":"review-approved"}`
	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId: 99, Provider: "newapi-compatible", ModelName: "owner-approved",
		NormalizedPricing: `{"currency":"USD","needs_review":true}`,
		InternalPricing:   approved, PricingOwner: ChannelPricingOwnerApproved,
		PricingStatus: ChannelPricingStatusConfigured,
	}).Error)
	cleared, err := EnforcePricingReviewGate()
	require.NoError(t, err)
	assert.Zero(t, cleared)
	row, err = GetChannelModelPricing(99, "owner-approved")
	require.NoError(t, err)
	assert.Equal(t, approved, row.InternalPricing)
}

// TestChannelPricingBillableReasonGate is the shared eligibility gate used by
// BOTH the Relay billing path and the admin audit page. These cases prove the
// gate rejects every condition that must block a charge, so the audit can never
// claim a model is billable when the runtime would refuse it.
func TestChannelPricingBillableReasonGate(t *testing.T) {
	now := time.Unix(2_000_000, 0)
	validInternal, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(2)),
		OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(4)),
	})
	require.NoError(t, err)
	base := ChannelModelPricing{
		PricingStatus:   ChannelPricingStatusConfigured,
		LifecycleStatus: ChannelModelLifecycleActive,
		InternalPricing: string(validInternal),
		PricingSource:   "uterroute-official",
		FetchedAt:       now.Unix(),
	}
	// Fully eligible row must have no blocking reason.
	assert.Equal(t, "", ChannelPricingBillableReason(base, "", now))

	cases := []struct {
		name   string
		mutate func(*ChannelModelPricing)
		mode   string
		want   string
	}{
		{"pending mode", func(*ChannelModelPricing) {}, dto.ChannelPricingModeScopedPending, "PENDING_MODE"},
		{"global legacy mode", func(*ChannelModelPricing) {}, dto.ChannelPricingModeGlobalLegacy, "GLOBAL_LEGACY_MODE"},
		{"official only", func(r *ChannelModelPricing) { r.PricingStatus = ChannelPricingStatusOfficialOnly }, "", "STATUS_NOT_CONFIGURED"},
		{"needs review", func(r *ChannelModelPricing) { r.PricingStatus = ChannelPricingStatusNeedsReview }, "", "STATUS_NOT_CONFIGURED"},
		{"lifecycle disabled", func(r *ChannelModelPricing) { r.LifecycleStatus = ChannelModelLifecycleDisabled }, "", "LIFECYCLE_NOT_BILLABLE"},
		{"lifecycle not found", func(r *ChannelModelPricing) { r.LifecycleStatus = ChannelModelLifecycleNotFound }, "", "LIFECYCLE_NOT_BILLABLE"},
		{"lifecycle sync failed", func(r *ChannelModelPricing) { r.LifecycleStatus = ChannelModelLifecycleSyncFailed }, "", "LIFECYCLE_NOT_BILLABLE"},
		{"missing internal", func(r *ChannelModelPricing) { r.InternalPricing = "" }, "", "INTERNAL_PRICING_INVALID"},
		{"invalid json", func(r *ChannelModelPricing) { r.InternalPricing = "not json" }, "", "INTERNAL_PRICING_INVALID"},
		{"invalid expression", func(r *ChannelModelPricing) {
			r.InternalPricing = `{"mode":"tiered_expr","billing_expr":"tier(\"x\", ("}`
		}, "", "INTERNAL_PRICING_INVALID"},
		{"stale price", func(r *ChannelModelPricing) { r.FetchedAt = now.Add(-49 * time.Hour).Unix() }, "", "PRICE_EXPIRED"},
		{"operator price not expired by stale fetch", func(r *ChannelModelPricing) {
			r.FetchedAt = now.Add(-49 * time.Hour).Unix()
			r.PricingSource = "manual"
			r.PricingOwner = ChannelPricingOwnerOperator
		}, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row := base
			tc.mutate(&row)
			assert.Equal(t, tc.want, ChannelPricingBillableReason(row, tc.mode, now))
		})
	}
}

// TestSelectChannelPricingRowIdentityIsolation proves that provider, region and
// deployment participate in price selection and that an unresolvable identity
// can never silently borrow another identity's price.
func TestSelectChannelPricingRowIdentityIsolation(t *testing.T) {
	beijing := ChannelModelPricing{Provider: "alibaba-bailian", Region: "beijing", ModelName: "qwen", InternalPricing: "beijing"}
	singapore := ChannelModelPricing{Provider: "alibaba-bailian", Region: "singapore", ModelName: "qwen", InternalPricing: "singapore"}
	rows := []ChannelModelPricing{beijing, singapore}

	row, reason := selectChannelPricingRow(rows, ChannelPricingIdentity{
		Provider: "alibaba-bailian", Region: "beijing", ModelName: "qwen",
	})
	require.NotNil(t, row)
	assert.Empty(t, reason)
	assert.Equal(t, "beijing", row.InternalPricing)

	row, reason = selectChannelPricingRow(rows, ChannelPricingIdentity{
		Provider: "alibaba-bailian", Region: "", ModelName: "qwen",
	})
	assert.Nil(t, row)
	assert.Equal(t, ChannelPricingReasonIdentityMissing, reason,
		"an empty request region must not pick either region's price")

	// A request without a Provider cannot borrow the single row that happens to
	// match its region. Only the proven Bailian inference-vendor mapping may
	// bridge a Provider mismatch, and that requires the request to name the
	// Bailian channel explicitly.
	row, reason = selectChannelPricingRow(rows, ChannelPricingIdentity{Region: "singapore", ModelName: "qwen"})
	assert.Nil(t, row)
	assert.Equal(t, ChannelPricingReasonIdentityMissing, reason,
		"a missing request provider must not select a row by region alone")

	ambiguous := []ChannelModelPricing{
		{Provider: "qwen", Region: "beijing", ModelName: "shared"},
		{Provider: "deepseek", Region: "beijing", ModelName: "shared"},
	}
	row, reason = selectChannelPricingRow(ambiguous, ChannelPricingIdentity{Region: "beijing", ModelName: "shared"})
	assert.Nil(t, row)
	assert.Equal(t, ChannelPricingReasonIdentityMissing, reason,
		"an unnamed request provider never reaches the ambiguity check")

	deployments := []ChannelModelPricing{
		{Provider: "alibaba-bailian", Region: "beijing", DeploymentId: "d1", ModelName: "qwen", InternalPricing: "d1"},
		{Provider: "alibaba-bailian", Region: "beijing", DeploymentId: "d2", ModelName: "qwen", InternalPricing: "d2"},
	}
	row, reason = selectChannelPricingRow(deployments, ChannelPricingIdentity{
		Provider: "alibaba-bailian", Region: "beijing", DeploymentId: "d2", ModelName: "qwen",
	})
	require.NotNil(t, row)
	assert.Empty(t, reason)
	assert.Equal(t, "d2", row.InternalPricing)

	row, reason = selectChannelPricingRow(deployments, ChannelPricingIdentity{
		Provider: "alibaba-bailian", Region: "beijing", ModelName: "qwen",
	})
	assert.Nil(t, row)
	assert.Equal(t, ChannelPricingReasonIdentityMissing, reason)
}

func TestCanonicalModelCategoryUsesApiReferenceGroups(t *testing.T) {
	withModalities := func(input, output string) *Model {
		return &Model{InputModalities: input, OutputModalities: output}
	}
	cases := []struct {
		name      string
		model     *Model
		endpoints []constant.EndpointType
		want      string
	}{
		{"gpt-4o", nil, nil, ModelCategoryChat},
		{"claude-fable-5-1", nil, nil, ModelCategoryChat},
		{"qwen3.7-text-embedding", nil, nil, ModelCategoryEmbeddings},
		{"qwen3-tts-flash", nil, nil, ModelCategoryAudio},
		{"qwen3.5-omni-plus", nil, nil, ModelCategoryRealtime},
		{"gpt-image-1", nil, nil, ModelCategoryImage},
		{"wan3.0-video", nil, nil, ModelCategoryVideo},
		{"jina-reranker-v2", nil, nil, ModelCategoryRerank},
		{"text-moderation-stable", nil, nil, ModelCategoryModeration},
		{"gpt-4o-completion", nil, nil, ModelCategoryCompletions},
		{"text", nil, nil, ModelCategoryChat},
		{"unknown-xyz", nil, nil, ModelCategoryModel},
		{"by-modality", &Model{InputModalities: "audio"}, nil, ModelCategoryAudio},
		{"by-endpoint", nil, []constant.EndpointType{constant.EndpointTypeEmbeddings}, ModelCategoryEmbeddings},
		// models.dev output modality drives generation categories.
		{"vision-stays-chat", withModalities("text,image,file", "text"), nil, ModelCategoryChat},
		{"image-generator", withModalities("text", "image"), nil, ModelCategoryImage},
		{"video-generator", withModalities("text,image", "video"), nil, ModelCategoryVideo},
		{"audio-generator", withModalities("text", "audio"), nil, ModelCategoryAudio},
		{"code-model", withModalities("text", "text"), nil, ModelCategoryCode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, canonicalModelCategory(tc.name, tc.model, tc.endpoints))
		})
	}
}

// 采购价允许运营确认的零价：免费模型必须能被记录，否则监测探针只能把它
// 当「未知价」压到 4 token。nil（未配置）与负价仍必须被拒绝。
func TestPurchaseCostAcceptsConfirmedZeroAndRejectsInvalid(t *testing.T) {
	db := setupChannelModelPricingDB(t)
	zero := 0.0
	negative := -0.1
	input, output := 2.0, 4.0
	normalized := ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		Tiers: []ChannelPricingTier{{RangeName: "base",
			InputPerMillionUSD: MoneyFromFloatPtr(&input), OutputPerMillionUSD: MoneyFromFloatPtr(&output), Unit: "per_1m_token"}},
	}
	encoded, err := common.Marshal(normalized)
	require.NoError(t, err)
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{{
		ChannelId: 7, Provider: "test", ModelName: "free-model", Currency: "USD",
		OfficialPricing: `{}`, NormalizedPricing: string(encoded), Source: "test", FetchedAt: 1,
	}})
	require.NoError(t, err)

	identity := ChannelPricingIdentity{ChannelId: 7, Provider: "test", ModelName: "free-model"}
	require.NoError(t, SetChannelInternalPricingFor(identity, ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens, InputUSDPerMillion: MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: MoneyFromFloatPtr(&output), Source: "manual", UpdatedAt: 2,
	}))
	require.NoError(t, SetChannelPurchaseCostFor(identity, ChannelPurchaseCost{
		Pricing: ChannelInternalPricing{
			Mode:               ChannelPricingModePerMillionTokens,
			InputUSDPerMillion: MoneyFromFloatPtr(&zero), OutputUSDPerMillion: MoneyFromFloatPtr(&zero),
		},
		Verified: true, Source: "operator-confirmed-free",
	}))

	effective := ResolveEffectiveChannelPricingFor(identity)
	require.NotNil(t, effective.Pricing.PurchaseUSD)
	assert.InDelta(t, 0, *effective.Pricing.PurchaseUSD, 1e-9)
	assert.True(t, effective.Pricing.PurchaseVerified)

	require.Error(t, validatePurchaseCost(&ChannelInternalPricing{
		Mode: ChannelPricingModePerMillionTokens,
	}))
	require.Error(t, validatePurchaseCost(&ChannelInternalPricing{
		Mode:               ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: MoneyFromFloatPtr(&negative), OutputUSDPerMillion: MoneyFromFloatPtr(&zero),
	}))
	_ = db
}

// TestWriteFunctionsEnforceSourceSovereignty 锁定写入主权守卫已接入真实写入函数
// （审计 P0-1）：官方标价源经销售价/采购成本写入函数必须 fail-closed 拒绝，且
// 不得落库；现网合法来源（manual/contract）必须写入成功（零行为回归）。
func TestWriteFunctionsEnforceSourceSovereignty(t *testing.T) {
	setupChannelModelPricingDB(t)
	// SetChannelInternalPricingFor 是更新函数、不创建行，先用 Upsert 建行。
	record := officialRecord(77, "sovereignty-model", "newapi-expression")
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)
	identity := ChannelPricingIdentity{ChannelId: 77, Provider: "aliyun-bailian", Region: "cn-beijing", ModelName: "sovereignty-model"}
	input, output := 1.0, 2.0
	price := ChannelInternalPricing{
		Mode:               ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: MoneyFromFloatPtr(&input), OutputUSDPerMillion: MoneyFromFloatPtr(&output),
	}

	// 先用合法来源建行，确保后续拒绝不是"记录不存在"造成的假阴性。
	price.Source = "manual"
	require.NoError(t, SetChannelInternalPricingFor(identity, price))
	row, err := GetChannelModelPricingFor(identity)
	require.NoError(t, err)
	require.NotNil(t, row)
	require.NotEmpty(t, row.InternalPricing)

	// 官方标价源写销售价 → 拒绝，且库内价格保持不变。
	before := row.InternalPricing
	price.Source = "official_api"
	err = SetChannelInternalPricingFor(identity, price)
	require.Error(t, err, "官方标价源不得直写销售价")
	assert.Contains(t, err.Error(), "cross-class price write rejected")
	after, err := GetChannelModelPricingFor(identity)
	require.NoError(t, err)
	assert.Equal(t, before, after.InternalPricing, "拒绝写入后库内价格不得变化")

	// 官方标价源写采购成本 → 拒绝。
	cost := ChannelPurchaseCost{
		Pricing:  price,
		Verified: true,
		Source:   "uter-official-reference",
	}
	err = SetChannelPurchaseCostFor(identity, cost)
	require.Error(t, err, "官方标价源不得写采购成本")
	assert.Contains(t, err.Error(), "cross-class price write rejected")

	// 合法合同来源写采购成本 → 成功（零行为回归）。
	cost.Source = "contract-2026"
	cost.Pricing.Source = "contract-2026"
	require.NoError(t, SetChannelPurchaseCostFor(identity, cost))
	final, err := GetChannelModelPricingFor(identity)
	require.NoError(t, err)
	assert.NotNil(t, ParseChannelPurchaseCost(final.PurchasePricing), "合法合同成本必须落库")
}

func officialSyncSalePriceJSON(t *testing.T, source string, input, output float64) string {
	t.Helper()
	raw, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(&input),
		OutputUSDPerMillion: MoneyFromFloatPtr(&output),
		Source:              source,
	})
	require.NoError(t, err)
	return string(raw)
}

// P0-1 回归锁：官方价同步链新建行时也必须经过销售价写入主权守卫。
// 官方标价源只允许写官方价字段，销售价字段必须保持为空且不可计费。
func TestOfficialSyncSalePriceGuardOnCreate(t *testing.T) {
	cases := []struct {
		name      string
		source    string
		wantWrite bool
	}{
		{"官方接口标价源拒绝", "official_api", false},
		{"官方列表标价源拒绝", "official-list", false},
		{"百炼官方标价源拒绝", "bailian-official", false},
		{"自动派生源放行", "newapi-expression", true},
		{"人工配置源建行放行", "manual", true},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupChannelModelPricingDB(t)
			channelID := 430 + i
			modelName := "official-sync-create-" + strings.ReplaceAll(tc.source, "_", "-")
			record := officialRecord(channelID, modelName, tc.source)
			incoming := officialSyncSalePriceJSON(t, tc.source, 3, 6)
			record.InternalPricing = incoming

			_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
			require.NoError(t, err, "守卫拒绝销售价不应阻断官方价同步")

			row, err := GetChannelModelPricing(channelID, modelName)
			require.NoError(t, err)
			assert.NotEmpty(t, row.NormalizedPricing, "官方价必须照常落库")
			if tc.wantWrite {
				assert.Equal(t, incoming, row.InternalPricing)
				assert.Equal(t, ChannelPricingStatusConfigured, row.PricingStatus)
				return
			}
			assert.Empty(t, row.InternalPricing, "官方标价源不得写入销售价")
			assert.Empty(t, row.PricingOwner)
			assert.Equal(t, ChannelPricingStatusOfficialOnly, row.PricingStatus)
		})
	}
}

// P0-1 回归锁：被拒绝的传入销售价不能当作"本次没有销售价"来清空既有价格。
// 否则官方同步会把人工或自动价格误删，破坏价格主权与计费连续性。
func TestOfficialSyncSalePriceRejectionPreservesExistingPrice(t *testing.T) {
	setupChannelModelPricingDB(t)
	const channelID = 440
	const modelName = "official-sync-update-preserve"
	record := officialRecord(channelID, modelName, "newapi-expression")
	legal := officialSyncSalePriceJSON(t, "newapi-expression", 1, 2)
	record.InternalPricing = legal
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	before, err := GetChannelModelPricing(channelID, modelName)
	require.NoError(t, err)
	require.Equal(t, legal, before.InternalPricing)

	record.InternalPricing = officialSyncSalePriceJSON(t, "official_api", 9, 9)
	record.FetchedAt = before.FetchedAt + 1
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err, "守卫拒绝销售价不应阻断官方价更新")

	after, err := GetChannelModelPricing(channelID, modelName)
	require.NoError(t, err)
	assert.Equal(t, legal, after.InternalPricing, "被拒绝的销售价不得覆盖既有自动价")
	assert.Equal(t, ChannelPricingOwnerAuto, after.PricingOwner)
	assert.Equal(t, ChannelPricingStatusConfigured, after.PricingStatus)
	assert.Equal(t, before.FetchedAt+1, after.FetchedAt, "官方价字段仍须更新")
}

// P0-1 静态守卫：channel_model_pricing.go 中所有非空 InternalPricing 写入点，
// 其所在函数必须包含统一守卫调用。新增写入路径若绕过守卫，本测试立即失败。
func TestInternalPricingAssignmentsAreGuarded(t *testing.T) {
	raw, err := os.ReadFile("channel_model_pricing.go")
	require.NoError(t, err)
	lines := strings.Split(string(raw), "\n")

	type funcSpan struct {
		name       string
		start, end int // 1-based，end 为下一函数起始行（不含）
	}
	funcStart := regexp.MustCompile(`^func\s+(?:\([^)]*\)\s*)?([A-Za-z0-9_]+)`)
	var spans []funcSpan
	for i, line := range lines {
		matched := funcStart.FindStringSubmatch(line)
		if matched == nil {
			continue
		}
		if len(spans) > 0 {
			spans[len(spans)-1].end = i + 1
		}
		spans = append(spans, funcSpan{name: matched[1], start: i + 1})
	}
	if len(spans) > 0 {
		spans[len(spans)-1].end = len(lines) + 1
	}

	assignment := regexp.MustCompile(`\bInternalPricing\s*=`)
	checked := 0
	for i, line := range lines {
		located := assignment.FindStringIndex(line)
		if located == nil {
			continue
		}
		equalAt := located[1] - 1
		if equalAt+1 < len(line) && line[equalAt+1] == '=' {
			continue // 比较运算，不是赋值
		}
		right := strings.TrimSpace(line[equalAt+1:])
		if strings.HasPrefix(right, `""`) {
			continue // 清空路径不写价格，单独由状态机与 owner 规则约束
		}
		lineNo := i + 1
		var body string
		funcName := ""
		for _, span := range spans {
			if lineNo >= span.start && lineNo < span.end {
				funcName = span.name
				body = strings.Join(lines[span.start-1:span.end-1], "\n")
				break
			}
		}
		require.NotEmpty(t, funcName, "line %d 未能定位所属函数", lineNo)
		checked++
		guarded := strings.Contains(body, "GuardPriceWriteBySource(") ||
			strings.Contains(body, "guardPriceWriteToSalePrice(") ||
			strings.Contains(body, "guardOfficialSyncSalePriceWrite(")
		assert.True(t, guarded,
			"line %d in %s 写入 InternalPricing 但所在函数没有统一守卫: %s",
			lineNo, funcName, strings.TrimSpace(line))
	}
	assert.GreaterOrEqual(t, checked, 4, "静态守卫必须覆盖所有非空销售价写入点")
}

func TestExplicitNonPublishPricingWritersFailClosed(t *testing.T) {
	reviewNormalized, err := common.Marshal(ChannelOfficialPricing{NeedsReview: true})
	require.NoError(t, err)

	_, err = UpsertChannelOfficialPricingForReview([]ChannelOfficialPricingRecord{{
		ChannelId: 1, ModelName: "review-m", NormalizedPricing: string(reviewNormalized),
		InternalPricing: `{"source":"manual"}`,
	}})
	assert.ErrorIs(t, err, ErrReviewPricingWriteRejected)

	_, err = UpsertChannelOfficialPricingForReview([]ChannelOfficialPricingRecord{{
		ChannelId: 1, ModelName: "review-m", NormalizedPricing: `{"currency":"USD"}`,
	}})
	assert.ErrorIs(t, err, ErrReviewPricingWriteRejected)

	_, err = UpsertChannelOfficialPricingForDraftSeed([]ChannelOfficialPricingRecord{{
		ChannelId: 1, ModelName: "draft-m", Source: "uterapi", PurchasePricing: `{"verified":true}`,
	}})
	assert.ErrorIs(t, err, ErrDraftPricingSeedRejected)

	_, err = UpsertChannelOfficialPricingForDraftSeed([]ChannelOfficialPricingRecord{{
		ChannelId: 1, ModelName: "draft-m",
	}})
	assert.ErrorIs(t, err, ErrDraftPricingSeedRejected)
}

// 官方价同步不得覆盖已确认的人工采购成本。
func TestOfficialSyncDoesNotOverwritePurchaseCost(t *testing.T) {
	setupChannelModelPricingDB(t)

	purchase := `{"verified":true,"source":"operator-confirmed-contract","pricing":{"mode":"per_1m_token"}}`
	record := officialRecord(101, "test-model", "vendor-official")

	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId:       101,
		Provider:        "aliyun-bailian",
		Region:          "cn-beijing",
		ModelName:       "test-model",
		PurchasePricing: purchase,
		PricingSource:   "vendor-official",
		PricingStatus:   ChannelPricingStatusOfficialOnly,
	}).Error)

	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	saved, err := GetChannelModelPricing(101, "test-model")
	require.NoError(t, err)
	require.JSONEq(t, purchase, saved.PurchasePricing,
		"official price sync must not overwrite purchase cost")
}

// 官方价同步不得覆盖已确认的人工销售价，也不得改写 owner。
func TestOfficialSyncDoesNotOverwriteOperatorSalePrice(t *testing.T) {
	setupChannelModelPricingDB(t)

	sale := ChannelInternalPricing{
		Mode:               ChannelPricingModePerMillionTokens,
		InputUSDPerMillion: MoneyFromFloatPtr(floatPtr(8)),
	}
	saleRaw, err := common.Marshal(sale)
	require.NoError(t, err)

	record := officialRecord(102, "test-model", "vendor-official")

	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId:       102,
		Provider:        "aliyun-bailian",
		Region:          "cn-beijing",
		ModelName:       "test-model",
		InternalPricing: string(saleRaw),
		PricingOwner:    ChannelPricingOwnerOperator,
		PricingStatus:   ChannelPricingStatusConfigured,
		PricingSource:   "vendor-official",
	}).Error)

	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	saved, err := GetChannelModelPricing(102, "test-model")
	require.NoError(t, err)
	require.JSONEq(t, string(saleRaw), saved.InternalPricing)
	require.Equal(t, ChannelPricingOwnerOperator, saved.PricingOwner)
}

func TestCanReplacePurchaseCostMatrix(t *testing.T) {
	costJSON := func(verified bool, source string) string {
		t.Helper()
		encoded, err := common.Marshal(ChannelPurchaseCost{
			Pricing:   ChannelInternalPricing{Source: source},
			Verified:  verified,
			Source:    source,
			UpdatedAt: 1,
		})
		require.NoError(t, err)
		return string(encoded)
	}
	operatorUnverified := costJSON(false, "contract-legacy")
	operatorVerified := costJSON(true, "contract-2026")
	autoUnverified := costJSON(false, "newapi-compatible:/api/pricing#group=default")
	incomingVerified := costJSON(true, "supplier-invoice-2026")

	cases := []struct {
		name     string
		existing string
		incoming string
		want     bool
	}{
		{name: "无旧成本允许写入未验证估算", existing: "", incoming: autoUnverified, want: true},
		{name: "未验证估算不得覆盖已验证合同", existing: operatorVerified, incoming: autoUnverified, want: false},
		{name: "未验证估算不得覆盖 operator 持有成本", existing: operatorUnverified, incoming: autoUnverified, want: false},
		{name: "未验证估算可刷新 AUTO 旧估算", existing: autoUnverified, incoming: autoUnverified, want: true},
		{name: "已验证合同可覆盖任何旧值", existing: operatorVerified, incoming: incomingVerified, want: true},
		{name: "非法新值不得覆盖", existing: autoUnverified, incoming: "{", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, CanReplacePurchaseCost(tc.existing, tc.incoming))
		})
	}
}

// ---------------------------------------------------------------------------
// 第 7 章 P0：完整身份隔离回归矩阵。候选行数量永远不是身份证明。
// ---------------------------------------------------------------------------

func TestSelectChannelPricingRowRejectsUnknownProviderFallback(t *testing.T) {
	rows := []ChannelModelPricing{{
		Provider: "unknown-provider", ModelProvider: "", Region: "region-a",
		DeploymentId: "deployment-a", ModelName: "shared-model", InternalPricing: "wrong-price",
	}}
	row, reason := selectChannelPricingRow(rows, ChannelPricingIdentity{
		Provider: "uterapi", Region: "region-a", DeploymentId: "deployment-a", ModelName: "shared-model",
	})
	assert.Nil(t, row)
	assert.Equal(t, ChannelPricingReasonIdentityMissing, reason)
}

func TestSelectChannelPricingRowRejectsCrossProviderPrice(t *testing.T) {
	rows := []ChannelModelPricing{{
		Provider: "provider-a", Region: "region-a", DeploymentId: "deployment-a", ModelName: "model-a",
	}}
	row, reason := selectChannelPricingRow(rows, ChannelPricingIdentity{
		Provider: "provider-b", Region: "region-a", DeploymentId: "deployment-a", ModelName: "model-a",
	})
	assert.Nil(t, row)
	assert.Equal(t, ChannelPricingReasonIdentityMissing, reason)
}

func TestSelectChannelPricingRowRejectsMissingRegion(t *testing.T) {
	rows := []ChannelModelPricing{{
		Provider: "provider-a", Region: "region-a", DeploymentId: "deployment-a", ModelName: "model-a",
	}}
	row, reason := selectChannelPricingRow(rows, ChannelPricingIdentity{
		Provider: "provider-a", Region: "", DeploymentId: "deployment-a", ModelName: "model-a",
	})
	assert.Nil(t, row)
	assert.Equal(t, ChannelPricingReasonIdentityMissing, reason)
}

func TestSelectChannelPricingRowRejectsMissingDeployment(t *testing.T) {
	rows := []ChannelModelPricing{{
		Provider: "provider-a", Region: "region-a", DeploymentId: "deployment-a", ModelName: "model-a",
	}}
	row, reason := selectChannelPricingRow(rows, ChannelPricingIdentity{
		Provider: "provider-a", Region: "region-a", DeploymentId: "", ModelName: "model-a",
	})
	assert.Nil(t, row)
	assert.Equal(t, ChannelPricingReasonIdentityMissing, reason)
}

func TestSelectChannelPricingRowRequiresFullIdentity(t *testing.T) {
	rows := []ChannelModelPricing{
		{Provider: "provider-a", Region: "region-a", DeploymentId: "deployment-a", ModelName: "model-a", InternalPricing: "price-a"},
		{Provider: "provider-a", Region: "region-a", DeploymentId: "deployment-b", ModelName: "model-a", InternalPricing: "price-b"},
		{Provider: "provider-a", Region: "region-b", DeploymentId: "deployment-a", ModelName: "model-a", InternalPricing: "price-c"},
	}
	row, reason := selectChannelPricingRow(rows, ChannelPricingIdentity{
		Provider: "provider-a", Region: "region-a", DeploymentId: "deployment-b", ModelName: "model-a",
	})
	require.NotNil(t, row)
	assert.Empty(t, reason)
	assert.Equal(t, "price-b", row.InternalPricing)
}

// The Bailian exception is evidence-based, not "only one row"-based. Every
// rejection below has exactly one candidate row, which is the shape that used
// to be silently accepted.
func TestSelectChannelPricingRowBailianCompatibilityMatrix(t *testing.T) {
	base := ChannelModelPricing{
		Provider: "qwen", ModelProvider: "qwen", Region: "cn-beijing",
		DeploymentId: "deploy-1", ModelName: "model-a", InternalPricing: "bailian-price",
	}
	request := ChannelPricingIdentity{
		Provider: "uterbailian", Region: "cn-beijing",
		DeploymentId: "deploy-1", ModelName: "model-a",
	}
	row, reason := selectChannelPricingRow([]ChannelModelPricing{base}, request)
	require.NotNil(t, row, "proven Bailian inference vendor must stay compatible")
	assert.Empty(t, reason)
	assert.Equal(t, "bailian-price", row.InternalPricing)

	cases := []struct {
		name    string
		row     func(*ChannelModelPricing)
		req     func(*ChannelPricingIdentity)
		wantWhy string
	}{
		{"unregistered inference vendor", func(r *ChannelModelPricing) {
			r.Provider, r.ModelProvider = "unknown-provider", "unknown-provider"
		}, nil, ChannelPricingReasonIdentityMissing},
		{"missing model provider", func(r *ChannelModelPricing) {
			r.ModelProvider = ""
		}, nil, ChannelPricingReasonIdentityMissing},
		{"provider and model provider conflict", func(r *ChannelModelPricing) {
			r.ModelProvider = "deepseek"
		}, nil, ChannelPricingReasonIdentityMissing},
		{"region mismatch", func(r *ChannelModelPricing) {
			r.Region = "ap-southeast-1"
		}, nil, ChannelPricingReasonIdentityMissing},
		{"deployment mismatch", func(r *ChannelModelPricing) {
			r.DeploymentId = "deploy-2"
		}, nil, ChannelPricingReasonIdentityMissing},
		{"non-bailian requester", nil, func(i *ChannelPricingIdentity) {
			i.Provider = "uterapi"
		}, ChannelPricingReasonIdentityMissing},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changedRow, changedReq := base, request
			if tc.row != nil {
				tc.row(&changedRow)
			}
			if tc.req != nil {
				tc.req(&changedReq)
			}
			row, reason := selectChannelPricingRow([]ChannelModelPricing{changedRow}, changedReq)
			assert.Nil(t, row)
			assert.Equal(t, tc.wantWhy, reason)
		})
	}
}

// 白名单必须覆盖真实百炼目录里出现的推理厂商标识，否则合法的历史迁移
// 会被误判为身份冲突。这里逐项锁定本地生产形状扫描到的全部取值。
func TestKnownBailianInferenceProvidersCoversCatalogValues(t *testing.T) {
	for _, provider := range []string{
		"qwen", "qwen-domain-model", "deepseek", "zhipu", "zhipu-ai", "glm",
		"moonshot", "moonshot-ai", "kimi", "minimax", "mini-max", "wan",
		"happyhorse", "happyoyster",
	} {
		assert.True(t, IsKnownBailianInferenceProvider(provider), provider)
		assert.True(t, IsKnownBailianInferenceProvider(" "+strings.ToUpper(provider)+" "), provider)
	}
	assert.False(t, IsKnownBailianInferenceProvider("unknown-provider"))
	assert.False(t, IsKnownBailianInferenceProvider(""))
}

func TestUpsertDoesNotMergeDifferentProviders(t *testing.T) {
	setupChannelModelPricingDB(t)

	first := officialRecord(1, "shared-model", "source-a")
	first.Provider = "provider-a"
	first.Region = "region-1"
	first.DeploymentId = "deployment-1"
	second := officialRecord(1, "shared-model", "source-b")
	second.Provider = "provider-b"
	second.Region = "region-1"
	second.DeploymentId = "deployment-1"

	written, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{first, second})
	require.NoError(t, err)
	require.Equal(t, 2, written)

	var rows []ChannelModelPricing
	require.NoError(t, DB.Where("channel_id = ? AND model_name = ?", 1, "shared-model").Find(&rows).Error)
	require.Len(t, rows, 2)
	providers := map[string]bool{}
	for _, row := range rows {
		providers[row.Provider] = true
	}
	assert.True(t, providers["provider-a"])
	assert.True(t, providers["provider-b"])
}

func TestUpsertDoesNotOverwriteAnotherDeployment(t *testing.T) {
	setupChannelModelPricingDB(t)

	first := officialRecord(1, "deployment-model", "source-a")
	first.Provider = "provider-a"
	first.Region = "region-1"
	first.DeploymentId = "deployment-a"
	second := officialRecord(1, "deployment-model", "source-b")
	second.Provider = "provider-a"
	second.Region = "region-1"
	second.DeploymentId = "deployment-b"

	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{first, second})
	require.NoError(t, err)

	updated := second
	updated.Source = "source-b-updated"
	_, err = UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{updated})
	require.NoError(t, err)

	var rows []ChannelModelPricing
	require.NoError(t, DB.Where("channel_id = ? AND model_name = ?", 1, "deployment-model").Find(&rows).Error)
	require.Len(t, rows, 2)
	for _, row := range rows {
		if row.DeploymentId == "deployment-a" {
			assert.Equal(t, "source-a", row.PricingSource)
		}
		if row.DeploymentId == "deployment-b" {
			assert.Equal(t, "source-b-updated", row.PricingSource)
		}
	}
}

func TestPrimaryAmountStringTieredExprUsesComparableInput(t *testing.T) {
	pricing := ChannelInternalPricing{
		Mode:        ChannelPricingModeTieredExpr,
		BillingExpr: `(tier("standard", p * 0.2994011976 + cr * 0.0299401198 + cc * 0.374251497 + c * 1.497005988)) * 0.9`,
	}
	assert.Equal(t, "0.2994011976", pricing.PrimaryAmountString())

	// 没有 prompt token 系数的表达式不能拿占位金额通过采购成本资格校验。
	fixed := ChannelInternalPricing{
		Mode:        ChannelPricingModeTieredExpr,
		BillingExpr: `fixed(0.02)`,
	}
	assert.Empty(t, fixed.PrimaryAmountString())
}

// 价格条件身份必须跟随实际选中的渠道价格行进入运行时，供快照冻结和
// 管理-监测声明使用；不能靠模型名或金额事后推断。
func TestResolveEffectiveChannelPricingCarriesFullDimensions(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&ChannelModelPricing{}))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })

	dims := testDimensions()
	row := dimensionTestRow(7771, "dimension-carrier-model", dims)
	internal, err := common.Marshal(ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  MoneyFromFloatPtr(floatPtr(1)),
		OutputUSDPerMillion: MoneyFromFloatPtr(floatPtr(2)),
		Source:              "operator",
	})
	require.NoError(t, err)
	normalized, err := common.Marshal(ChannelOfficialPricing{
		Currency:           "USD",
		SourceCurrency:     "USD",
		NormalizedCurrency: "USD",
		Unit:               dims.Unit,
	})
	require.NoError(t, err)
	row.InternalPricing = string(internal)
	row.NormalizedPricing = string(normalized)
	row.PricingVersion = "dimension-v1"
	require.NoError(t, db.Create(&row).Error)

	effective := ResolveEffectiveChannelPricing(row.ChannelId, row.ModelName)
	require.NotNil(t, effective.Pricing)
	want := dims
	assert.Equal(t, want, effective.Pricing.Dimensions)
}
