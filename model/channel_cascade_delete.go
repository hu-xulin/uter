package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
)

// 渠道 ID 关联配置项名称。所有以渠道 ID 为键（或内部 map 以渠道 ID 字符串为键）的
// 配置项都必须在渠道删除的同一事务内原子清理，否则渠道删除后会留下孤儿状态
// （例如已删除渠道 1283/1375 遗留的 UterRoutePricingVersion:<id> 行，污染聚合与矩阵口径）。
// 常量放在 model 层，service / setting 层通过别名引用，保证每个名称只有一个定义来源。
const (
	// UterRouteDiscountGroupOptionKey 是按渠道 ID 为键保存 Uter Route 折扣组的配置项名称。
	UterRouteDiscountGroupOptionKey = "UterRouteChannelDiscountGroups"

	// 以下为“每渠道一行”的配置项前缀，键 = 前缀 + strconv.Itoa(channelID)。
	UterRoutePricingVersionOptionPrefix   = "UterRoutePricingVersion:"
	UterRouteCatalogBindingOptionPrefix   = "UterRouteCatalogBinding:"
	ChannelPricingAutoVerifyOptionPrefix  = "ChannelPricingAutoVerify:"
	ChannelPricingWriteVerifyOptionPrefix = "ChannelPricingWriteVerify:"
	ChannelPricingIdentityOptionPrefix    = "ChannelPricingIdentity:"
	ChannelPricingCatalogVerifyPrefix     = "ChannelPricingCatalogVerify:"
	UterAPIKeyHealthEventOptionPrefix     = "UterAPIKeyHealthEvent:"
	BailianCatalogSnapshotOptionKey       = "BailianCatalogSnapshot"
	BailianCatalogSnapshotOptionPrefix    = BailianCatalogSnapshotOptionKey + ":"
	BailianSyncStatusOptionKey            = "BailianSyncStatus"
	BailianSyncStatusOptionPrefix         = BailianSyncStatusOptionKey + ":"

	// 以下为顶层 JSON 对象以渠道 ID 字符串为 map 键的配置项。
	GenericUpstreamSyncBackoffOptionKey = "GenericUpstreamSyncBackoff"
	GenericUpstreamSyncStateOptionKey   = "GenericUpstreamSyncState"
	GenericUpstreamBillingGroupsKey     = "GenericUpstreamBillingGroups"
	UterAPISyncBackoffOptionKey         = "UterAPISyncBackoff"
	UterAPISyncStateOptionKey           = "UterAPISyncState"
	UterAPIKeyHealthOptionKey           = "UterAPIKeyHealth"

	// 以下为嵌套成员对象以渠道 ID 字符串为 map 键的配置项。
	UterRouteChannelSyncStateOptionKey = "UterRouteChannelSyncState"
	BailianChannelSyncStateOptionKey   = "BailianChannelSyncState"
	ChannelPricingScheduleOptionKey    = "ChannelPricingSchedule"
	ChannelPriceSettingOptionKey       = "ChannelPriceSetting"
	ChannelModelWeightOptionKey        = "ChannelModelWeight"
)

// channelKeyedOptionPrefixes 是删除渠道时必须整行清除的“每渠道一行”配置项前缀。
var channelKeyedOptionPrefixes = []string{
	UterRoutePricingVersionOptionPrefix,
	UterRouteCatalogBindingOptionPrefix,
	ChannelPricingAutoVerifyOptionPrefix,
	ChannelPricingWriteVerifyOptionPrefix,
	ChannelPricingIdentityOptionPrefix,
	ChannelPricingCatalogVerifyPrefix,
	UterAPIKeyHealthEventOptionPrefix,
	BailianCatalogSnapshotOptionPrefix,
	BailianSyncStatusOptionPrefix,
}

// channelKeyedMapOptions 列出需要从 JSON 对象中剔除渠道 ID 键的配置项；
// member 为空表示顶层对象本身以渠道 ID 字符串为键，否则剔除指定嵌套成员。
var channelKeyedMapOptions = []struct{ key, member string }{
	{UterRouteDiscountGroupOptionKey, ""},
	{GenericUpstreamSyncBackoffOptionKey, ""},
	{GenericUpstreamSyncStateOptionKey, ""},
	{GenericUpstreamBillingGroupsKey, ""},
	{UterAPISyncBackoffOptionKey, ""},
	{UterAPISyncStateOptionKey, ""},
	{UterAPIKeyHealthOptionKey, ""},
	{UterRouteChannelSyncStateOptionKey, "channels"},
	{BailianChannelSyncStateOptionKey, "channels"},
	{BailianChannelSyncStateOptionKey, "identities"},
	{ChannelPricingScheduleOptionKey, "channels"},
	{ChannelPriceSettingOptionKey, "channels"},
	{ChannelModelWeightOptionKey, "channels"},
}

// channelCascadeTables enumerates EVERY table that carries a channel_id logical
// foreign reference to channels.id. Deleting a channel MUST clear these rows in
// the same transaction; leaving them behind produced 10,647 orphan rows across
// the retired 优特精选 / 阿里百炼 / Uter.ai channels and polluted pricing, sync and
// quota statistics for subsequently created channels.
//
// Completeness contract (2026-12-11): a channel delete must remove ALL of that
// channel's business data, not a hand-picked subset. The list below is kept in
// lockstep with every migrated table that has a channel_id column. A missing
// entry is a regression: after deleting the channel the orphan rows keep being
// read by pricing/monitor/statistics and surface stale data (e.g. the deleted
// channel 2000 left 31 price_update_runs + 28 pricing_release rows that still
// polluted the pricing page). TestCascadeTableListCoversAllChannelIDTables
// enforces this against the live migration schema so future channel_id tables
// cannot be added without being cascaded.
//
// Deliberately NOT included:
//   - audit_logs: append-only compliance history (stores channel name as text),
//     never a channel business row;
//   - tokens: an API token is a user resource, not channel data. A token that
//     merely shares a channel's name is preserved (deleting it could break a
//     live integration).
//   - pricing_release: append-only immutable pricing release/audit snapshots.
//     It is an immutable compliance record (see pricing_release_immutability.go),
//     same class as audit_logs; it is NOT a channel business row and is kept
//     even after the channel is deleted. Remove it only with explicit approval.
//
// channel_id = 0 is a sentinel meaning "no channel" (system billing
// adjustments / quota records). All callers pass concrete channel IDs, so the
// IN (?) predicate never touches 0.
var channelCascadeTables = []string{
	"abilities",
	"bailian_billing_source",
	"billing_cost_breakdowns",
	"billing_financial_ledgers",
	"billing_price_snapshots",
	"billing_snapshot_anomalies",
	"channel_model_pricing",
	"channel_pricing_history",
	"channel_pricing_review",
	"channel_sync_states",
	"logs",
	"midjourney_refund_operations",
	"price_update_runs",
	"pricing_comparison_shadow_diffs",
	"purchase_cost_audits",
	"quota_data",
	"tasks",
	"upstream_billing_invoices",
	"upstream_monitor_tasks",
}

// channelCascadeExtraColumns covers secondary channel columns on tables that
// are already in channelCascadeTables. midjourneys.billing_channel_id records
// which channel funded a MJ job; it must be purged together with channel_id.
var channelCascadeExtraColumns = []struct{ table, column string }{
	{"midjourneys", "channel_id"},
	{"midjourneys", "billing_channel_id"},
}

// deleteChannelCascadeRows removes every row in the channel-referencing tables
// that belongs to any of ids. The caller MUST supply an open transaction so the
// channel row and its dependent rows commit or roll back atomically.
//
// Table and column names are compile-time constants from the slices above; ids
// are always bound parameters. Nothing here is derived from user input.
func deleteChannelCascadeRows(tx *gorm.DB, ids []int) error {
	if tx == nil {
		return fmt.Errorf("deleteChannelCascadeRows: nil transaction")
	}
	if len(ids) == 0 {
		return nil
	}
	// Defensive: drop the "no channel" sentinel and any invalid id even if a
	// caller passes a malformed list. A channel row can never have id <= 0.
	valid := make([]int, 0, len(ids))
	for _, id := range ids {
		if id > 0 {
			valid = append(valid, id)
		}
	}
	if len(valid) == 0 {
		return nil
	}

	// In production every table below exists (all 56 are migrated). Isolated
	// in-memory test databases may only migrate a subset, so skip absent tables
	// rather than turning a valid channel delete into an error. Real SQL errors
	// on tables that DO exist still fail the transaction (no silent success).
	for _, table := range channelCascadeTables {
		if !tx.Migrator().HasTable(table) {
			continue
		}
		if err := tx.Exec(fmt.Sprintf("DELETE FROM %s WHERE channel_id IN (?)", table), valid).Error; err != nil {
			return fmt.Errorf("cascade delete %s: %w", table, err)
		}
	}
	for _, extra := range channelCascadeExtraColumns {
		if !tx.Migrator().HasTable(extra.table) {
			continue
		}
		if err := tx.Exec(fmt.Sprintf("DELETE FROM %s WHERE %s IN (?)", extra.table, extra.column), valid).Error; err != nil {
			return fmt.Errorf("cascade delete %s.%s: %w", extra.table, extra.column, err)
		}
	}
	// 以渠道 ID 为键的 JSON 配置项不是 channel_id 列里的行，上面的表循环无法覆盖。
	// 必须在同一事务内清理，避免留下孤儿键（例如已删除的渠道 1240 在折扣组映射里残留 "1240":"default"）。
	if err := cleanupChannelKeyedOptions(tx, valid); err != nil {
		return err
	}
	return nil
}

// cleanupChannelKeyedOptions 清理所有以渠道 ID 为键的配置项：整行删除“每渠道一行”的
// 前缀键，并从 JSON 对象配置项中剔除已删除渠道的键。只改动实际存在的内容，
// 其余渠道的设置值保持不变。写入走调用方的事务，因此与渠道删除一起原子提交或回滚。
func cleanupChannelKeyedOptions(tx *gorm.DB, ids []int) error {
	if tx == nil || len(ids) == 0 {
		return nil
	}
	// 隔离的内存测试库可能没有迁移 options 表，跳过即可。
	if !tx.Migrator().HasTable(&Option{}) {
		return nil
	}
	changed := false
	for _, prefix := range channelKeyedOptionPrefixes {
		keys := make([]string, 0, len(ids))
		for _, id := range ids {
			keys = append(keys, prefix+strconv.Itoa(id))
		}
		res := tx.Where("key IN ?", keys).Delete(&Option{})
		if res.Error != nil {
			return fmt.Errorf("delete options with prefix %s: %w", prefix, res.Error)
		}
		if res.RowsAffected > 0 {
			changed = true
		}
	}
	for _, opt := range channelKeyedMapOptions {
		pruned, err := pruneChannelKeysFromOption(tx, opt.key, opt.member, ids)
		if err != nil {
			return err
		}
		changed = changed || pruned
	}
	if !changed {
		return nil
	}
	// 刷新各节点的内存配置（折扣组、调度、价格规则等均从内存读取）。同步任务与本事务
	// 一起提交，因此回滚不会导致重新加载到一个从未落库的值。
	// 隔离测试库可能没有迁移 system_tasks 表；生产环境始终有。
	if tx.Migrator().HasTable(&SystemTask{}) {
		if err := bumpSyncTopic(tx, SyncTopicOptions); err != nil {
			return fmt.Errorf("bump options sync topic: %w", err)
		}
	}
	return nil
}

// pruneChannelKeysFromOption 从 JSON 配置项的渠道 ID map 中剔除已删除渠道的键后回写。
// member 为空表示顶层对象本身按渠道 ID 键控，否则只处理指定嵌套成员。配置项不存在、
// 结构不符或内容损坏时跳过该项——损坏的配置绝不能让一次合法的渠道删除回滚。
func pruneChannelKeysFromOption(tx *gorm.DB, key, member string, ids []int) (bool, error) {
	var row Option
	err := tx.Where("key = ?", key).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read option %s: %w", key, err)
	}
	raw := strings.TrimSpace(row.Value)
	if raw == "" {
		return false, nil
	}
	var doc map[string]any
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&doc); err != nil {
		common.SysError(common.LogText("cleanup %s: malformed JSON, skipped: %v", key, err))
		return false, nil
	}
	target := doc
	if member != "" {
		nested, ok := doc[member].(map[string]any)
		if !ok {
			return false, nil
		}
		target = nested
	}
	changed := false
	for _, id := range ids {
		idKey := strconv.Itoa(id)
		if _, ok := target[idKey]; ok {
			delete(target, idKey)
			changed = true
		}
	}
	if !changed {
		return false, nil
	}
	encoded, err := common.Marshal(doc)
	if err != nil {
		return false, fmt.Errorf("encode option %s: %w", key, err)
	}
	if err := tx.Model(&Option{}).Where("key = ?", key).
		Update("value", string(encoded)).Error; err != nil {
		return false, fmt.Errorf("update option %s: %w", key, err)
	}
	return true, nil
}
