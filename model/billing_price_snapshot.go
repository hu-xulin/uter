/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package model

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 快照结算状态。一旦进入 settled / refunded，快照即成为财务凭证，
// 任何自动路径都不得再改写金额或状态。
const (
	BillingSnapshotStatusPending      = "pending"
	BillingSnapshotStatusSettled      = "settled"
	BillingSnapshotStatusRefunded     = "refunded"
	BillingSnapshotStatusSettleFailed = "settle_failed"
)

// ErrBillingSnapshotSettlementConflict 表示本次更新与快照当前状态冲突。
// 调用方必须把它当作「这笔钱已经收口，不得再次改动」，而不是重试。
var ErrBillingSnapshotSettlementConflict = errors.New("billing price snapshot settlement state does not allow this transition")

// ErrBillingSnapshotNotFound 表示本次查找没有匹配的价格凭证，调用方必须走
// fail-closed 分支，不得把缺失快照当成零价或重新定价的许可。
var ErrBillingSnapshotNotFound = errors.New("billing price snapshot not found")

// billingSnapshotSettlementSources 返回目标状态允许的来源状态。
// 空串代表历史写入或插入时未填写（等价于 pending）；NULL 由 SQL 条件单独覆盖。
func billingSnapshotSettlementSources(target string) ([]string, bool) {
	switch target {
	case BillingSnapshotStatusPending:
		return []string{"", BillingSnapshotStatusPending}, true
	case BillingSnapshotStatusSettled:
		return []string{"", BillingSnapshotStatusPending, BillingSnapshotStatusSettleFailed}, true
	case BillingSnapshotStatusRefunded:
		return []string{"", BillingSnapshotStatusPending, BillingSnapshotStatusSettleFailed}, true
	case BillingSnapshotStatusSettleFailed:
		return []string{"", BillingSnapshotStatusPending}, true
	default:
		return nil, false
	}
}

// BillingPriceSnapshot is the immutable price contract one request or task was
// billed with. It is written once per identity and never updated, so a later
// price change cannot rewrite history. RequestId and TaskId are separate
// scopes: a synchronous request has only a request id, an async task has both
// and keeps the creation-time price for its final settlement.
type BillingPriceSnapshot struct {
	Id        int64  `gorm:"primaryKey;autoIncrement"`
	RequestId string `gorm:"size:64;uniqueIndex:idx_billing_snapshot_identity,priority:1"`
	TaskId    string `gorm:"size:64;uniqueIndex:idx_billing_snapshot_identity,priority:2;index:idx_billing_snapshot_task"`
	ModelName string `gorm:"size:255;uniqueIndex:idx_billing_snapshot_identity,priority:3"`
	// ModelFallback freezes the auditable same-channel model replacement, if
	// any. The billing contract must describe the replacement model, so a
	// later reconciliation can tell whether from/to and price_source changed
	// between pre-consume and settlement.
	ModelFallback string `gorm:"type:text"`

	ChannelId       int    `gorm:"index"`
	UserId          int    `gorm:"index"`
	Provider        string `gorm:"size:64"`
	Region          string `gorm:"size:64"`
	DeploymentId    string `gorm:"size:128"`
	PricingVersion  string `gorm:"size:64"`
	PurchaseVersion string `gorm:"size:64"`
	// ReleaseID / SourceRunID / FXVersion / BillingRuleVersion 冻结本次
	// 结算价格所属的版本化发布账本。空值表示历史或未记录，绝不回退到
	// 查询时的当前 release —— 那会把逐行价格与另一个版本错配。
	ReleaseID          string `gorm:"size:64;index"`
	SourceRunID        string `gorm:"size:64;index"`
	FXVersion          string `gorm:"size:64"`
	BillingRuleVersion string `gorm:"type:text"`

	BillingMode           string `gorm:"size:32"`
	BillingExpression     string `gorm:"type:text"`
	BillingExpressionHash string `gorm:"size:64"`
	// PriceContract is the resolved sale contract (every dimension, tier,
	// discount and source) captured at billing time. Sold unit prices are
	// derivable from it; BillingExpression is the executable normal form.
	PriceContract     string `gorm:"type:text"`
	PriceContractHash string `gorm:"size:64"`
	// PurchaseContract freezes the per-dimension contract cost next to the sale
	// contract, so the cost breakdown never depends on the current channel row.
	PurchaseContract     string `gorm:"type:text"`
	PurchaseContractHash string `gorm:"size:64"`
	PriceSource          string `gorm:"size:128"`
	PurchaseUSD          *Money `gorm:"type:decimal(20,8)"`
	PurchaseVerified     bool
	PurchaseSource       string `gorm:"size:128"`
	GroupRatio           float64
	UserPricingRatio     float64
	Currency             string `gorm:"size:16"`
	FXRate               float64
	// QuotaPerUnit freezes the quota-to-USD conversion used when the money
	// ledger is booked, so a later platform setting cannot re-value history.
	QuotaPerUnit float64
	// UsageSemantic freezes the token convention of UsageBreakdown. It must
	// be captured from the settlement that produced the breakdown; a monitor
	// must never infer it from the channel or from a later log marker. Legacy
	// rows leave it empty, which is treated as "not recorded" and fails closed
	// for independent recomputation.
	UsageSemantic  string `gorm:"size:32"`
	UsageBreakdown string `gorm:"type:text"`
	// PricingDimensions freezes the full P0 price-condition identity under
	// which this request was billed (service tier, batch, long context,
	// condition key, unit and price dimension). Empty means undeclared and
	// fails closed for dimension verification; it is never defaulted to
	// standard/batch flags.
	PricingDimensions string `gorm:"type:text"`
	PreConsumedQuota  int64
	SettledQuota      int64
	RefundQuota       int64
	SettleStatus      string `gorm:"size:32"`
	CreatedAt         int64  `gorm:"index"`
}

func (BillingPriceSnapshot) TableName() string { return "billing_price_snapshots" }

// Billing snapshot anomaly reasons. These are queryable accounting incidents;
// a system log alone is not a durable voucher and must never be the only
// record of a charged request without a price contract.
const (
	BillingSnapshotAnomalyWriteFailed   = "SNAPSHOT_WRITE_FAILED"
	BillingSnapshotAnomalyLegacyMissing = "LEGACY_NO_SNAPSHOT"
	BillingSnapshotAnomalySettleMissing = "SETTLEMENT_SNAPSHOT_MISSING"
)

// BillingSnapshotAnomaly records a missing or unwritable price voucher. It
// never carries a fabricated contract: the only authoritative price contract
// is BillingPriceSnapshot, written before the request moves money.
type BillingSnapshotAnomaly struct {
	Id        int64  `gorm:"primaryKey;autoIncrement"`
	RequestId string `gorm:"size:64;index"`
	TaskId    string `gorm:"size:64;index"`
	ModelName string `gorm:"size:255;index"`
	ChannelId int    `gorm:"index"`
	Reason    string `gorm:"size:64;index"`
	Detail    string `gorm:"type:text"`
	CreatedAt int64  `gorm:"index"`
}

func (BillingSnapshotAnomaly) TableName() string { return "billing_snapshot_anomalies" }

func SaveBillingSnapshotAnomaly(anomaly BillingSnapshotAnomaly) error {
	if DB == nil {
		return errors.New("billing snapshot anomaly database is unavailable")
	}
	if anomaly.RequestId == "" && anomaly.TaskId == "" {
		return errors.New("billing snapshot anomaly needs a request or task identity")
	}
	if anomaly.CreatedAt == 0 {
		anomaly.CreatedAt = time.Now().Unix()
	}
	return DB.Create(&anomaly).Error
}

func ListBillingSnapshotAnomalies(limit int) ([]BillingSnapshotAnomaly, error) {
	if DB == nil {
		return nil, errors.New("billing snapshot anomaly database is unavailable")
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []BillingSnapshotAnomaly
	err := DB.Order("id desc").Limit(limit).Find(&rows).Error
	return rows, err
}

// HasBillingSnapshotAnomaly reports whether an incident of this reason is
// already recorded for the request/task, so a later settlement callback does
// not mislabel a known write failure as a legacy request.
func HasBillingSnapshotAnomaly(requestId, taskId, reason string) (bool, error) {
	if DB == nil {
		return false, errors.New("billing snapshot anomaly database is unavailable")
	}
	var count int64
	err := DB.Model(&BillingSnapshotAnomaly{}).
		Where("request_id = ? AND task_id = ? AND reason = ?", requestId, taskId, reason).
		Count(&count).Error
	return count > 0, err
}

// SaveBillingPriceSnapshot inserts one snapshot. A duplicate identity (retry,
// duplicate callback) is ignored so the first record stays authoritative.
func SaveBillingPriceSnapshot(snapshot BillingPriceSnapshot) error {
	if DB == nil || snapshot.ModelName == "" {
		return nil
	}
	if snapshot.CreatedAt == 0 {
		snapshot.CreatedAt = time.Now().Unix()
	}
	return DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&snapshot).Error
}

// SaveBillingPriceSnapshotForCharge is the strict entry point for a charged
// request. Unlike the permissive legacy helper, incomplete input and an
// unavailable database are errors: a new charge must not move money without a
// durable price contract. Duplicate identities remain idempotent (first write
// wins) so retries and duplicate callbacks cannot rewrite history.
func SaveBillingPriceSnapshotForCharge(snapshot BillingPriceSnapshot) error {
	if DB == nil {
		return errors.New("billing snapshot database is unavailable")
	}
	if strings.TrimSpace(snapshot.RequestId) == "" {
		return errors.New("billing snapshot requires a request ID")
	}
	if strings.TrimSpace(snapshot.ModelName) == "" {
		return errors.New("billing snapshot requires a model name")
	}
	if strings.TrimSpace(snapshot.PriceContract) == "" {
		return errors.New("billing snapshot requires a price contract")
	}
	if snapshot.CreatedAt == 0 {
		snapshot.CreatedAt = time.Now().Unix()
	}
	return DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&snapshot).Error
}

// SettlementPatch carries the values that only become known when the request
// settles. It never touches the contract columns, so the sold price stays
// immutable while the voucher still records what actually hit the wallet.
type SettlementPatch struct {
	UsageBreakdown string
	PreConsumed    int64
	Settled        int64
	Refund         int64
	Status         string
}

// UpdateBillingPriceSnapshotSettlement fills in the settlement half of an
// existing snapshot.
//
// 状态机与 CAS 同一条 SQL：只有来源状态在允许集合内的行才会被更新，因此并发
// 回调最多一个能成功；settled / refunded 是终态，refunded 之后迟到的成功回调
// 无法把凭证改回 settled。重复的同状态回调只在金额完全一致时视为幂等成功。
func UpdateBillingPriceSnapshotSettlement(requestId, taskId, modelName string, patch SettlementPatch) error {
	if DB == nil || modelName == "" {
		return nil
	}
	status := patch.Status
	if status == "" {
		status = BillingSnapshotStatusPending
	}
	allowedFrom, ok := billingSnapshotSettlementSources(status)
	if !ok {
		return fmt.Errorf("%w: unknown target status %q (request=%s task=%s model=%s)", ErrBillingSnapshotSettlementConflict, status, requestId, taskId, modelName)
	}

	updates := map[string]any{
		"pre_consumed_quota": patch.PreConsumed,
		"settled_quota":      patch.Settled,
		"refund_quota":       patch.Refund,
		"settle_status":      status,
	}
	// A task without metered facts must not blank the usage captured at
	// contract time.
	if patch.UsageBreakdown != "" {
		updates["usage_breakdown"] = patch.UsageBreakdown
	}

	result := DB.Model(&BillingPriceSnapshot{}).
		Where("request_id = ? AND task_id = ? AND model_name = ?", requestId, taskId, modelName).
		Where("(settle_status IS NULL OR settle_status IN ?)", allowedFrom).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 1 {
		return nil
	}

	var current BillingPriceSnapshot
	err := DB.Where("request_id = ? AND task_id = ? AND model_name = ?", requestId, taskId, modelName).First(&current).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 没有凭证可补全（历史请求或未落快照的数据），保持原有静默语义。
		return nil
	}
	if err != nil {
		return err
	}
	if current.SettleStatus == status &&
		current.PreConsumedQuota == patch.PreConsumed &&
		current.SettledQuota == patch.Settled &&
		current.RefundQuota == patch.Refund {
		return nil
	}
	return fmt.Errorf("%w: request=%s task=%s model=%s status=%q refuses to move to %q",
		ErrBillingSnapshotSettlementConflict, requestId, taskId, modelName, current.SettleStatus, status)
}

// GetBillingPriceSnapshot looks up the snapshot for one exact request/task/model
// identity. It is the settlement/reconciliation lookup: retries carry a fresh
// request id and must NOT use this key to re-discover the creation-time price.
func GetBillingPriceSnapshot(requestId, taskId, modelName string) (*BillingPriceSnapshot, error) {
	var snapshot BillingPriceSnapshot
	err := DB.Where("request_id = ? AND task_id = ? AND model_name = ?", requestId, taskId, modelName).
		First(&snapshot).Error
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}

// GetBillingPriceSnapshotForTaskRetry looks up the creation-time price contract
// for an asynchronous task retry (方案 §9.2/§4.4). A retry gets a NEW request id,
// so the identity must be keyed on the durable task id plus the billing channel
// and model — never on the per-attempt request id. The earliest row is the
// frozen contract written when the task first became durable; later rows from
// re-priced attempts must not overwrite it.
//
// channelId <= 0 removes the channel filter; the caller still re-checks the
// channel before reusing the price (fail-closed on a channel change).
func GetBillingPriceSnapshotForTaskRetry(taskId string, channelId int, modelName string) (*BillingPriceSnapshot, error) {
	if strings.TrimSpace(taskId) == "" || strings.TrimSpace(modelName) == "" {
		return nil, ErrBillingSnapshotNotFound
	}
	query := DB.Where("task_id = ? AND model_name = ?", taskId, modelName)
	if channelId > 0 {
		query = query.Where("channel_id = ?", channelId)
	}
	var snapshot BillingPriceSnapshot
	if err := query.Order("id asc").First(&snapshot).Error; err != nil {
		return nil, err
	}
	return &snapshot, nil
}

// ListBillingPriceSnapshots returns recent snapshots for one channel, for
// admin reconciliation and support.
func ListBillingPriceSnapshots(channelId, limit int) ([]BillingPriceSnapshot, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows []BillingPriceSnapshot
	err := DB.Where("channel_id = ?", channelId).Order("id desc").Limit(limit).Find(&rows).Error
	return rows, err
}

// GetBillingPriceSnapshotByRequest finds the latest voucher for one request id
// without requiring the task id, so a supplier invoice line can be matched to
// either a synchronous request or an async task.
func GetBillingPriceSnapshotByRequest(requestId, modelName string) (*BillingPriceSnapshot, error) {
	var snapshot BillingPriceSnapshot
	query := DB.Where("request_id = ?", requestId)
	if modelName != "" {
		query = query.Where("model_name = ?", modelName)
	}
	err := query.Order("id desc").First(&snapshot).Error
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}

// ListBillingPriceSnapshotsByRelease 反查某一版本化发布产生的所有账单凭证。
// 空 releaseID 是历史凭证语义，不能用空串误查成「所有未记录凭证」。
func ListBillingPriceSnapshotsByRelease(releaseID string) ([]BillingPriceSnapshot, error) {
	releaseID = strings.TrimSpace(releaseID)
	if releaseID == "" {
		return nil, errors.New("release id is required")
	}
	var rows []BillingPriceSnapshot
	if err := DB.Where("release_id = ?", releaseID).Order("id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// ListChannelModelPricingByRelease 反查某一版本化发布写入的所有价格行。
func ListChannelModelPricingByRelease(releaseID string) ([]ChannelModelPricing, error) {
	releaseID = strings.TrimSpace(releaseID)
	if releaseID == "" {
		return nil, errors.New("release id is required")
	}
	var rows []ChannelModelPricing
	if err := DB.Where("release_id = ?", releaseID).Order("model_name, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
