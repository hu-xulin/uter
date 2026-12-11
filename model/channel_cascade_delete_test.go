package model

import (
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"gorm.io/gorm"
)

// setupChannelCascadeTest builds an in-memory DB containing every table that
// deleteChannelCascadeRows touches, plus sentinel/live rows that must survive.
func setupChannelCascadeTest(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	for _, table := range channelCascadeTables {
		require.NoError(t, db.Exec(
			fmt.Sprintf("CREATE TABLE %s (id INTEGER PRIMARY KEY AUTOINCREMENT, channel_id INTEGER)", table),
		).Error)
	}
	require.NoError(t, db.Exec(
		"CREATE TABLE midjourneys (id INTEGER PRIMARY KEY AUTOINCREMENT, channel_id INTEGER, billing_channel_id INTEGER)",
	).Error)

	// For each table seed: target channel 99, live channel 22, sentinel 0.
	for _, table := range channelCascadeTables {
		require.NoError(t, db.Exec(
			fmt.Sprintf("INSERT INTO %s (channel_id) VALUES (99),(22),(0)", table),
		).Error)
	}
	require.NoError(t, db.Exec(
		"INSERT INTO midjourneys (channel_id,billing_channel_id) VALUES (99,99),(22,22),(0,0),(22,99)",
	).Error)
	return db
}

func countRows(t *testing.T, db *gorm.DB, query string) int {
	t.Helper()
	var n int
	require.NoError(t, db.Raw(query).Scan(&n).Error)
	return n
}

func TestDeleteChannelCascadeRowsPurgesTargetOnly(t *testing.T) {
	db := setupChannelCascadeTest(t)

	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, []int{99})
	}))

	for _, table := range channelCascadeTables {
		assert.Equal(t, 0, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=99", table)), "table %s", table)
		assert.Equal(t, 1, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=22", table)), "live channel in %s", table)
		assert.Equal(t, 1, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=0", table)), "sentinel in %s", table)
	}
	assert.Equal(t, 0, countRows(t, db, "SELECT count(*) FROM midjourneys WHERE channel_id=99"))
	assert.Equal(t, 0, countRows(t, db, "SELECT count(*) FROM midjourneys WHERE billing_channel_id=99"))
	// The (22,99) job is purged too: its billing_channel_id referenced the
	// deleted channel. Only the (22,22) job and the sentinel row survive.
	assert.Equal(t, 1, countRows(t, db, "SELECT count(*) FROM midjourneys WHERE channel_id=22"))
	assert.Equal(t, 0, countRows(t, db, "SELECT count(*) FROM midjourneys WHERE billing_channel_id=99"))
	assert.Equal(t, 1, countRows(t, db, "SELECT count(*) FROM midjourneys WHERE channel_id=0"))
}

func TestDeleteChannelCascadeRowsRollsBackOnFailure(t *testing.T) {
	db := setupChannelCascadeTest(t)

	// A transaction that purges 99 then fails must leave 99 intact everywhere.
	err := db.Transaction(func(tx *gorm.DB) error {
		if e := deleteChannelCascadeRows(tx, []int{99}); e != nil {
			return e
		}
		return fmt.Errorf("forced failure")
	})
	require.Error(t, err)

	for _, table := range channelCascadeTables {
		assert.Equal(t, 1, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=99", table)), "rollback in %s", table)
	}
}

func TestDeleteChannelCascadeRowsIgnoresSentinelAndEmpty(t *testing.T) {
	db := setupChannelCascadeTest(t)

	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, []int{0})
	}))
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, nil)
	}))

	for _, table := range channelCascadeTables {
		assert.Equal(t, 1, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=0", table)), "sentinel preserved in %s", table)
		assert.Equal(t, 1, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=99", table)), "target untouched in %s", table)
	}
}

func TestCascadeTableListCoversAllProductionChannelRefs(t *testing.T) {
	// Guard against adding a channel-referencing table without cascading it.
	// This is the full set of migrated tables carrying a channel_id column.
	// If a new channel_id table is added, it MUST be added here AND to
	// channelCascadeTables (unless it has an explicit audit exemption below).
	for _, name := range []string{
		"abilities", "bailian_billing_source", "billing_cost_breakdowns",
		"billing_financial_ledgers", "billing_price_snapshots",
		"billing_snapshot_anomalies", "channel_model_pricing", "channel_pricing_history",
		"channel_pricing_review", "channel_sync_states", "logs",
		"midjourney_refund_operations", "price_update_runs",
		"pricing_comparison_shadow_diffs", "purchase_cost_audits", "quota_data",
		"tasks", "upstream_billing_invoices", "upstream_monitor_tasks",
	} {
		assert.Contains(t, channelCascadeTables, name, "channel_id table %s must be cascaded", name)
	}
	assert.Len(t, channelCascadeTables, 19)
	assert.Len(t, channelCascadeExtraColumns, 2)
	assert.Equal(t, "midjourneys", channelCascadeExtraColumns[0].table)
	assert.Equal(t, "billing_channel_id", channelCascadeExtraColumns[1].column)
}

// pricing_release carries channel_id but is an append-only immutable pricing
// release/audit snapshot (see pricing_release_immutability.go). It is the sole
// deliberate exemption from channel cascade: deleting a channel keeps the
// historical release record just like audit_logs. If the product decision
// changes, add it to channelCascadeTables and update this test together.
func TestCascadeTableExemptsOnlyImmutablePricingRelease(t *testing.T) {
	assert.NotContains(t, channelCascadeTables, "pricing_release",
		"pricing_release is an immutable audit snapshot and must not be cascade-deleted")
}

// TestDeleteChannelCascadePurgesRunAndReleaseStateRows pins the 2026-12-11
// regression: the deleted channel 2000 left 31 price_update_runs rows behind
// because that table was missing from the cascade list, so the pricing page
// kept reading stale run state for a channel that no longer existed. Every
// newly added cascade table must purge the target channel and keep live ones.
func TestDeleteChannelCascadePurgesRunAndReleaseStateRows(t *testing.T) {
	db := setupChannelCascadeTest(t)
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, []int{99})
	}))
	for _, table := range []string{
		"price_update_runs", "bailian_billing_source", "billing_snapshot_anomalies",
		"pricing_comparison_shadow_diffs", "purchase_cost_audits", "upstream_monitor_tasks",
	} {
		assert.Equal(t, 0, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=99", table)), "deleted channel in %s", table)
		assert.Equal(t, 1, countRows(t, db, fmt.Sprintf("SELECT count(*) FROM %s WHERE channel_id=22", table)), "live channel in %s", table)
	}
}

// 回归测试：以渠道 ID 为键的 JSON 配置项（Uter Route 折扣组映射）不是 channel_id 列里的行，
// 表级联循环无法覆盖。删除渠道 1240 曾残留 "1240":"default" 孤儿键。
// 清理必须只移除已删除的 ID，其余渠道的组值保持原样，并与删除事务原子一致。
func TestDeleteChannelCascadeCleansChannelKeyedOptions(t *testing.T) {
	db := setupChannelCascadeTest(t)
	require.NoError(t, db.AutoMigrate(&Option{}))

	const seed = `{"22":"vip","99":"default","1232":"default","67":"svip"}`
	require.NoError(t, db.Create(&Option{Key: UterRouteDiscountGroupOptionKey, Value: seed}).Error)

	// 删除目标 99；存续渠道 22/1232/67 的折扣组必须保留。
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, []int{99, 0})
	}))

	var row Option
	require.NoError(t, db.Where("key = ?", UterRouteDiscountGroupOptionKey).First(&row).Error)
	var got map[string]string
	require.NoError(t, common.UnmarshalJsonStr(row.Value, &got))
	assert.Equal(t, map[string]string{"22": "vip", "1232": "default", "67": "svip"}, got,
		"只应移除已删除渠道的键，其余渠道的组值保持原样")
	assert.NotContains(t, got, "99")
}

func TestDeleteChannelCascadeKeepsOptionsWhenNoKeyMatches(t *testing.T) {
	db := setupChannelCascadeTest(t)
	require.NoError(t, db.AutoMigrate(&Option{}))

	const seed = `{"22":"vip","67":"svip"}`
	require.NoError(t, db.Create(&Option{Key: UterRouteDiscountGroupOptionKey, Value: seed}).Error)

	// 删除一个没有折扣组键的渠道时不应改写配置（无多余写入、无同步触发）。
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, []int{99})
	}))
	var row Option
	require.NoError(t, db.Where("key = ?", UterRouteDiscountGroupOptionKey).First(&row).Error)
	assert.Equal(t, seed, row.Value)
}

func TestDeleteChannelCascadeToleratesMalformedOption(t *testing.T) {
	db := setupChannelCascadeTest(t)
	require.NoError(t, db.AutoMigrate(&Option{}))

	require.NoError(t, db.Create(&Option{Key: UterRouteDiscountGroupOptionKey, Value: `not-json`}).Error)
	// 配置内容损坏时绝不能让合法的渠道删除回滚。
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, []int{99})
	}))
	assert.Equal(t, 0, countRows(t, db, "SELECT count(*) FROM channel_model_pricing WHERE channel_id=99"))
}

// 回归测试（F11-1）：以“前缀+渠道 ID”为独立行的配置项（定价版本、目录绑定、自动/写入/目录校验、
// 定价身份、Key 健康事件、百炼快照与同步状态）不是 channel_id 列里的行，表级联循环无法覆盖。
// 已删除渠道 1312–1380 曾整批遗留 UterRoutePricingVersion:<id> 孤儿行。
// 清理必须只删已删渠道的行，存续渠道与全局键保持不变。
func TestDeleteChannelCascadePurgesPerChannelOptionRows(t *testing.T) {
	db := setupChannelCascadeTest(t)
	require.NoError(t, db.AutoMigrate(&Option{}))

	seed := []struct{ key, value string }{
		{UterRoutePricingVersionOptionPrefix + "99", `{"stage":"ACTIVE"}`},
		{UterRoutePricingVersionOptionPrefix + "22", `{"stage":"ACTIVE"}`},
		{UterRouteCatalogBindingOptionPrefix + "99", `{}`},
		{ChannelPricingAutoVerifyOptionPrefix + "99", `{}`},
		{ChannelPricingWriteVerifyOptionPrefix + "99", `{}`},
		{ChannelPricingIdentityOptionPrefix + "99", `{}`},
		{ChannelPricingCatalogVerifyPrefix + "99", `{}`},
		{UterAPIKeyHealthEventOptionPrefix + "99", `{}`},
		{BailianCatalogSnapshotOptionPrefix + "99", `{}`},
		{BailianSyncStatusOptionPrefix + "99", `{}`},
		{BailianCatalogSnapshotOptionKey, `{"models":[]}`},
		{BailianSyncStatusOptionKey, `{"state":"OK"}`},
	}
	for _, row := range seed {
		require.NoError(t, db.Create(&Option{Key: row.key, Value: row.value}).Error)
	}

	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, []int{99})
	}))

	for _, row := range seed {
		keep := row.key == UterRoutePricingVersionOptionPrefix+"22" ||
			row.key == BailianCatalogSnapshotOptionKey ||
			row.key == BailianSyncStatusOptionKey
		want := 0
		if keep {
			want = 1
		}
		var n int
		require.NoError(t, db.Raw("SELECT count(*) FROM options WHERE key=?", row.key).Scan(&n).Error)
		assert.Equal(t, want, n, "option key %s", row.key)
	}
}

// 回归测试（F11-1）：JSON 对象配置项内部以渠道 ID 字符串为键（顶层 map 与嵌套
// channels/identities 成员）必须剔除已删渠道的键，其余渠道条目原样保留。
func TestDeleteChannelCascadePrunesChannelIDFromJSONOptions(t *testing.T) {
	db := setupChannelCascadeTest(t)
	require.NoError(t, db.AutoMigrate(&Option{}))

	seed := []struct{ key, value string }{
		{GenericUpstreamSyncBackoffOptionKey, `{"22":{"failures":1,"next_attempt_at":5},"99":{"failures":2,"next_attempt_at":9}}`},
		{GenericUpstreamSyncStateOptionKey, `{"22":100,"99":200}`},
		{GenericUpstreamBillingGroupsKey, `{"22":"group-a","99":"group-b"}`},
		{UterAPISyncBackoffOptionKey, `{"99":{"failures":1,"next_attempt_at":9}}`},
		{UterAPISyncStateOptionKey, `{"22":100,"99":200}`},
		{UterAPIKeyHealthOptionKey, `{"22":{"fp1":{"status":"healthy"}},"99":{"fp2":{"status":"unhealthy"}}}`},
		{UterRouteChannelSyncStateOptionKey, `{"channels":{"22":{"failures":1},"99":{"failures":3}}}`},
		{BailianChannelSyncStateOptionKey, `{"channels":{"22":{"failures":1},"99":{"failures":3}},"identities":{"22":{"a":"b"},"99":{"a":"c"}}}`},
		{ChannelPricingScheduleOptionKey, `{"channels":{"22":{"interval_hours":6},"99":{"interval_hours":12}}}`},
		{ChannelPriceSettingOptionKey, `{"enabled":true,"channels":{"22":{"enabled":true},"99":{"enabled":false}}}`},
		{ChannelModelWeightOptionKey, `{"enabled":true,"channels":{"22":{"gpt-9":{"weight":10}},"99":{"gpt-9":{"weight":20}}}}`},
	}
	for _, row := range seed {
		require.NoError(t, db.Create(&Option{Key: row.key, Value: row.value}).Error)
	}

	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, []int{99})
	}))

	for _, row := range seed {
		var got Option
		require.NoError(t, db.Where("key = ?", row.key).First(&got).Error)
		var doc map[string]any
		require.NoError(t, common.UnmarshalJsonStr(got.Value, &doc), "key %s", row.key)

		member := ""
		switch row.key {
		case UterRouteChannelSyncStateOptionKey, ChannelPricingScheduleOptionKey,
			ChannelPriceSettingOptionKey, ChannelModelWeightOptionKey:
			member = "channels"
		}
		if member != "" {
			doc = doc[member].(map[string]any)
		}
		assert.NotContains(t, doc, "99", "key %s 应剔除已删渠道 99", row.key)
		if _, had22 := doc["22"]; had22 {
			assert.Contains(t, doc, "22", "key %s 存续渠道 22 必须保留", row.key)
		}
	}
	// identities 嵌套成员同样要剔除。
	var got Option
	require.NoError(t, db.Where("key = ?", BailianChannelSyncStateOptionKey).First(&got).Error)
	var doc map[string]any
	require.NoError(t, common.UnmarshalJsonStr(got.Value, &doc))
	ids := doc["identities"].(map[string]any)
	assert.NotContains(t, ids, "99")
	assert.Contains(t, ids, "22")
}

func TestDeleteChannelCascadeJSONPruneKeepsLargeIntegerPrecision(t *testing.T) {
	db := setupChannelCascadeTest(t)
	require.NoError(t, db.AutoMigrate(&Option{}))
	const large = "9007199254740993"
	require.NoError(t, db.Create(&Option{
		Key:   GenericUpstreamSyncStateOptionKey,
		Value: `{"22":` + large + `,"99":200}`,
	}).Error)

	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return deleteChannelCascadeRows(tx, []int{99})
	}))

	var got Option
	require.NoError(t, db.Where("key = ?", GenericUpstreamSyncStateOptionKey).First(&got).Error)
	assert.Contains(t, got.Value, large, "deleting one channel must not round unrelated large IDs")
	assert.NotContains(t, got.Value, `"99"`)
}

// 回归测试（F11-1）：JSON 剔除写入与删除事务原子一致——事务回滚时孤儿键必须复原。
func TestDeleteChannelCascadeJSONPruneRollsBack(t *testing.T) {
	db := setupChannelCascadeTest(t)
	require.NoError(t, db.AutoMigrate(&Option{}))
	require.NoError(t, db.Create(&Option{
		Key:   GenericUpstreamSyncStateOptionKey,
		Value: `{"22":100,"99":200}`,
	}).Error)

	err := db.Transaction(func(tx *gorm.DB) error {
		if e := deleteChannelCascadeRows(tx, []int{99}); e != nil {
			return e
		}
		return fmt.Errorf("forced failure")
	})
	require.Error(t, err)

	var got Option
	require.NoError(t, db.Where("key = ?", GenericUpstreamSyncStateOptionKey).First(&got).Error)
	var doc map[string]any
	require.NoError(t, common.UnmarshalJsonStr(got.Value, &doc))
	assert.Contains(t, doc, "99", "事务回滚后孤儿键必须复原")
}
