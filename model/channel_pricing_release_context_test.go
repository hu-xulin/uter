package model

import (
	"os"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupPricingReleaseContextDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&ChannelModelPricing{}, &ChannelPricingHistory{}, &BillingPriceSnapshot{},
	))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })
	return db
}

// TestPricingReleaseContextMigrationIsAdditive 证明新列是纯增量迁移：
// 历史行在补列后四个上下文字段保持空值，不会被猜测成当前 release。
func TestPricingReleaseContextMigrationIsAdditive(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	tables := []any{&ChannelModelPricing{}, &BillingPriceSnapshot{}}
	require.NoError(t, db.AutoMigrate(tables...))

	priceColumns := []string{"release_id", "source_run_id", "fx_version", "billing_rule_version"}
	for _, column := range priceColumns {
		require.NoError(t, db.Migrator().DropColumn(&ChannelModelPricing{}, column))
		require.NoError(t, db.Migrator().DropColumn(&BillingPriceSnapshot{}, column))
	}

	require.NoError(t, db.Table("channel_model_pricing").Create(map[string]any{
		"channel_id": 42, "model_name": "legacy-model", "provider": "legacy",
		"pricing_version": "legacy-version", "pricing_status": ChannelPricingStatusOfficialOnly,
		"fetched_at": 1, "updated_at": 1,
	}).Error)
	require.NoError(t, db.Table("billing_price_snapshots").Create(map[string]any{
		"request_id": "legacy-req", "model_name": "legacy-model",
		"pricing_version": "legacy-version", "created_at": 1,
	}).Error)

	require.NoError(t, db.AutoMigrate(tables...))
	require.NoError(t, db.AutoMigrate(tables...), "migration must be idempotent")
	for _, column := range priceColumns {
		assert.True(t, db.Migrator().HasColumn(&ChannelModelPricing{}, column), column)
		assert.True(t, db.Migrator().HasColumn(&BillingPriceSnapshot{}, column), column)
	}

	var price ChannelModelPricing
	require.NoError(t, db.Where("model_name = ?", "legacy-model").First(&price).Error)
	assert.Empty(t, price.ReleaseID)
	assert.Empty(t, price.SourceRunID)
	assert.Empty(t, price.FXVersion)
	assert.Empty(t, price.BillingRuleVersion)

	var snapshot BillingPriceSnapshot
	require.NoError(t, db.Where("request_id = ?", "legacy-req").First(&snapshot).Error)
	assert.Empty(t, snapshot.ReleaseID)
	assert.Empty(t, snapshot.SourceRunID)
	assert.Empty(t, snapshot.FXVersion)
	assert.Empty(t, snapshot.BillingRuleVersion)
}

// TestPricingReleaseContextReverseLookup 锁定 release 反查能力，并禁止把空串
// 误当成「所有未记录凭证」的查询条件。
func TestPricingReleaseContextReverseLookup(t *testing.T) {
	db := setupPricingReleaseContextDB(t)
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: 1, Provider: "p", ModelName: "m1", ReleaseID: "release-a",
		SourceRunID: "run-a", PricingVersion: "v1",
	}).Error)
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: 1, Provider: "p", ModelName: "m2", ReleaseID: "release-b",
		PricingVersion: "v2",
	}).Error)
	require.NoError(t, db.Create(&BillingPriceSnapshot{
		RequestId: "r1", ModelName: "m1", ReleaseID: "release-a", SourceRunID: "run-a",
		CreatedAt: 1,
	}).Error)

	prices, err := ListChannelModelPricingByRelease("release-a")
	require.NoError(t, err)
	require.Len(t, prices, 1)
	assert.Equal(t, "m1", prices[0].ModelName)
	assert.Equal(t, "run-a", prices[0].SourceRunID)

	snapshots, err := ListBillingPriceSnapshotsByRelease("release-a")
	require.NoError(t, err)
	require.Len(t, snapshots, 1)
	assert.Equal(t, "r1", snapshots[0].RequestId)

	_, err = ListChannelModelPricingByRelease("  ")
	require.Error(t, err)
	_, err = ListBillingPriceSnapshotsByRelease("")
	require.Error(t, err)
}

// TestManualPricingEditClearsReleaseContext 覆盖人工改价这一非发布写路径：
// 内容变化后旧 release 必须立刻解绑，账单不能冻结到错误发布。
func TestManualPricingEditClearsReleaseContext(t *testing.T) {
	db := setupPricingReleaseContextDB(t)
	price := 2.0
	require.NoError(t, db.Create(&ChannelModelPricing{
		ChannelId: 9, Provider: "p", ModelName: "manual-m",
		PricingStatus:      ChannelPricingStatusConfigured,
		PricingOwner:       ChannelPricingOwnerAuto,
		InternalPricing:    `{"mode":"per_call","per_call_usd":1,"source":"auto"}`,
		PricingVersion:     "old-row-version",
		ReleaseID:          "release-old",
		SourceRunID:        "run-old",
		FXVersion:          "fx-old",
		BillingRuleVersion: `["rule=old"]`,
		UpdatedAt:          1,
	}).Error)

	require.NoError(t, SetChannelInternalPricingFor(
		ChannelPricingIdentity{ChannelId: 9, Provider: "p", ModelName: "manual-m"},
		ChannelInternalPricing{
			Mode:       ChannelPricingModePerCall,
			PerCallUSD: MoneyFromFloatPtr(&price),
			Source:     "manual",
		},
	))

	var row ChannelModelPricing
	require.NoError(t, db.Where("channel_id = ? AND model_name = ?", 9, "manual-m").First(&row).Error)
	assert.Empty(t, row.ReleaseID)
	assert.Empty(t, row.SourceRunID)
	assert.Empty(t, row.FXVersion)
	assert.Empty(t, row.BillingRuleVersion)
	assert.NotEmpty(t, row.PricingVersion)
	assert.NotEqual(t, "old-row-version", row.PricingVersion)
}

// TestNonVersionedPricingWritesClearReleaseContextAtSource 是源头静态守卫：
// 禁止任何写路径绕过统一清空函数自行重算 PricingVersion，也禁止统一函数
// 被批量替换成递归调用。采购成本审计是独立文件，同样纳入守卫。
func TestNonVersionedPricingWritesClearReleaseContextAtSource(t *testing.T) {
	raw, err := os.ReadFile("channel_model_pricing.go")
	require.NoError(t, err)
	source := string(raw)

	assert.NotContains(t, source, "row.PricingVersion = channelPricingVersion(*row)\n\tif err := DB.Model(row).Updates",
		"map 更新路径必须先清空发布上下文")
	assert.Equal(t, 12, strings.Count(source, "markUnversionedChannelPricingChange(row)"),
		"所有非发布改价点必须走同一清空函数")
	assert.Contains(t, source,
		"\trow.BillingRuleVersion = \"\"\n\trow.PricingVersion = channelPricingVersion(*row)\n}",
		"统一函数本身不得递归调用自己")

	audit, err := os.ReadFile("purchase_cost_audit.go")
	require.NoError(t, err)
	auditSource := string(audit)
	assert.Contains(t, auditSource, "markUnversionedChannelPricingChange(row)")
	assert.Contains(t, auditSource, `"billing_rule_version": ""`)
}
