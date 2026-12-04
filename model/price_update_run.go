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
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
)

// PriceUpdateRunStatus 是第 15 章定义的「一次自动更新运行」的阶段状态。
//
// 它和仓库里已有的三套状态互不替代、互不混用：
//   - SystemTaskStatus（pending/running/succeeded/failed）描述系统任务存活；
//   - PricingVersionStage（STAGED/ACTIVE/FAILED）描述价格版本提交结果；
//   - TaskExecutionStatus（SUCCESS/FAILED/BLOCKED/PARTIALLY_COMPLETED）描述任务执行结论。
//
// 本状态机只描述 SCHEDULE→…→COMPLETE 的执行阶段，任何取值都不代表价格已验证、
// 已发布或可计费。终态不能被普通 Worker 重新执行；恢复必须新建 run 或显式恢复动作。
type PriceUpdateRunStatus string

const (
	RunPending            PriceUpdateRunStatus = "PENDING"
	RunRunning            PriceUpdateRunStatus = "RUNNING"
	RunFetched            PriceUpdateRunStatus = "FETCHED"
	RunValidated          PriceUpdateRunStatus = "VALIDATED"
	RunChangeDetected     PriceUpdateRunStatus = "CHANGE_DETECTED"
	RunAwaitingApproval   PriceUpdateRunStatus = "AWAITING_APPROVAL"
	RunPublishing         PriceUpdateRunStatus = "PUBLISHING"
	RunPublished          PriceUpdateRunStatus = "PUBLISHED"
	RunCompleted          PriceUpdateRunStatus = "COMPLETED"
	RunPartiallyCompleted PriceUpdateRunStatus = "PARTIALLY_COMPLETED"
	RunFailed             PriceUpdateRunStatus = "FAILED"
	RunBlocked            PriceUpdateRunStatus = "BLOCKED"
	RunCancelled          PriceUpdateRunStatus = "CANCELLED"
	RunInvalidated        PriceUpdateRunStatus = "INVALIDATED"
)

// priceUpdateRunTransitions 是唯一的合法迁移表。表外跳转一律拒绝。
// 示例表来自施工单 §15.3.2；终态（COMPLETED/PARTIALLY_COMPLETED/FAILED/BLOCKED/
// CANCELLED/INVALIDATED）没有任何出边。
var priceUpdateRunTransitions = map[PriceUpdateRunStatus][]PriceUpdateRunStatus{
	RunPending:   {RunRunning, RunCancelled},
	RunRunning:   {RunFetched, RunFailed, RunBlocked},
	RunFetched:   {RunValidated, RunFailed, RunBlocked},
	RunValidated: {RunChangeDetected, RunCompleted, RunBlocked},
	// CHANGE_DETECTED 的两个额外出口：INVALIDATED 是 §15.4 配置漂移阻断，
	// FAILED 是 §15.11 发布准备阶段（售价计算/事务）硬失败。二者都不能静默继续发布。
	RunChangeDetected:   {RunAwaitingApproval, RunPublishing, RunBlocked, RunInvalidated, RunFailed},
	RunAwaitingApproval: {RunPublishing, RunCancelled, RunInvalidated},
	RunPublishing:       {RunPublished, RunFailed, RunBlocked},
	RunPublished:        {RunCompleted, RunPartiallyCompleted},
}

// CanTransition 判定一次运行状态迁移是否合法。任何非法跳转返回 false，
// 包括任意自环、跳过阶段、从终态复活。
func CanTransition(from, to PriceUpdateRunStatus) bool {
	for _, candidate := range priceUpdateRunTransitions[from] {
		if candidate == to {
			return true
		}
	}
	return false
}

// IsTerminalPriceUpdateRun 判定是否为终态。终态不允许普通 Worker 继续执行。
func IsTerminalPriceUpdateRun(status PriceUpdateRunStatus) bool {
	switch status {
	case RunCompleted, RunPartiallyCompleted, RunFailed, RunBlocked, RunCancelled, RunInvalidated:
		return true
	default:
		return false
	}
}

// ParsePriceUpdateRunStatus 对未知值 fail-closed 为 RunBlocked，绝不当成可继续状态。
func ParsePriceUpdateRunStatus(raw string) PriceUpdateRunStatus {
	switch PriceUpdateRunStatus(strings.ToUpper(strings.TrimSpace(raw))) {
	case RunPending, RunRunning, RunFetched, RunValidated, RunChangeDetected,
		RunAwaitingApproval, RunPublishing, RunPublished, RunCompleted,
		RunPartiallyCompleted, RunFailed, RunBlocked, RunCancelled, RunInvalidated:
		return PriceUpdateRunStatus(strings.ToUpper(strings.TrimSpace(raw)))
	default:
		return RunBlocked
	}
}

// PriceUpdateSnapshot 冻结一次运行所使用的全部配置版本。
// 任何字段在发布前发生变化都必须把 run 置 INVALIDATED / CONFIG_SNAPSHOT_CHANGED，
// 禁止静默用新配置继续发布旧任务的候选结果。
type PriceUpdateSnapshot struct {
	RunID                      string `json:"run_id"`
	ChannelID                  int    `json:"channel_id"`
	ModelScopeVersion          string `json:"model_scope_version"`
	ChannelAccountVersion      string `json:"channel_account_version"`
	OfficialPricePolicyVersion string `json:"official_price_policy_version"`
	ChannelPricePolicyVersion  string `json:"channel_price_policy_version"`
	PricingRuleVersion         string `json:"pricing_rule_version"`
	ExchangeRateVersion        string `json:"exchange_rate_version"`
	ModelSelectionMode         string `json:"model_selection_mode"`
	BillingDimensionsVersion   string `json:"billing_dimensions_version"`
	StartedAt                  int64  `json:"started_at"`
	ConfigHash                 string `json:"config_hash"`
}

// snapshotConfigParts 返回参与 ConfigHash 的全部版本字段，键名稳定排序后参与摘要。
// RunID / ChannelID / StartedAt / ConfigHash 自身不参与：它们是身份而非配置。
func (s PriceUpdateSnapshot) snapshotConfigParts() map[string]string {
	return map[string]string{
		"model_scope":           s.ModelScopeVersion,
		"channel_account":       s.ChannelAccountVersion,
		"official_price_policy": s.OfficialPricePolicyVersion,
		"channel_price_policy":  s.ChannelPricePolicyVersion,
		"pricing_rule":          s.PricingRuleVersion,
		"exchange_rate":         s.ExchangeRateVersion,
		"model_selection_mode":  s.ModelSelectionMode,
		"billing_dimensions":    s.BillingDimensionsVersion,
	}
}

// ComputePriceUpdateConfigHash 由配置版本集合计算确定性摘要。
// 传入的 snapshot.ConfigHash 被忽略，避免自引用。
func ComputePriceUpdateConfigHash(s PriceUpdateSnapshot) string {
	parts := s.snapshotConfigParts()
	keys := make([]string, 0, len(parts))
	for key := range parts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	for _, key := range keys {
		fmt.Fprintf(&builder, "%s=%s\n", key, strings.TrimSpace(parts[key]))
	}
	sum := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sum[:])
}

// FrozenWithHash 返回一个 ConfigHash 已按当前版本字段重算的快照副本。
func (s PriceUpdateSnapshot) FrozenWithHash() PriceUpdateSnapshot {
	s.ConfigHash = ComputePriceUpdateConfigHash(s)
	return s
}

const PriceUpdateRunInvalidationReasonConfigChanged = "CONFIG_SNAPSHOT_CHANGED"

// SnapshotDrift 比较冻结快照与当前配置，返回发生变化的字段键。
// 空切片表示配置未漂移，可以进入发布阶段。
func SnapshotDrift(frozen, current PriceUpdateSnapshot) []string {
	frozenParts, currentParts := frozen.snapshotConfigParts(), current.snapshotConfigParts()
	keys := make([]string, 0, len(frozenParts))
	for key := range frozenParts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var drift []string
	for _, key := range keys {
		if strings.TrimSpace(frozenParts[key]) != strings.TrimSpace(currentParts[key]) {
			drift = append(drift, key)
		}
	}
	return drift
}

// PriceUpdateRun 是一次自动更新运行的持久化记录。价格数据本身不在这里，
// 全部读写仍走 CommitAutomaticPricingVersion → ActivatePricingVersion 唯一入口。
type PriceUpdateRun struct {
	ID            int64                `gorm:"primaryKey;autoIncrement"`
	RunID         string               `gorm:"size:64;uniqueIndex:idx_price_update_run_id"`
	ChannelID     int                  `gorm:"index:idx_price_update_run_channel"`
	TaskID        string               `gorm:"size:64;index"`
	Status        PriceUpdateRunStatus `gorm:"size:32;index:idx_price_update_run_channel"`
	TriggeredBy   string               `gorm:"size:128"`
	TriggerReason string               `gorm:"size:128"`
	Actor         string               `gorm:"size:128"`
	SnapshotJSON  string               `gorm:"type:text"`
	ConfigHash    string               `gorm:"size:64;index"`
	// 失败恢复字段（§15.11.4 死信记录）
	FailedStage      string `gorm:"size:64"`
	ErrorCode        string `gorm:"size:64"`
	ErrorMessage     string `gorm:"type:text"`
	AttemptCount     int    `gorm:"not null;default:0"`
	LastAttemptAt    int64
	CandidateVersion string `gorm:"size:64"`
	PublishedVersion string `gorm:"size:64"`
	RecoveryAction   string `gorm:"size:64"`
	CreatedAt        int64
	UpdatedAt        int64
}

func (PriceUpdateRun) TableName() string { return "price_update_runs" }

var (
	ErrPriceUpdateRunNotFound     = errors.New("price update run not found")
	ErrPriceUpdateRunConflict     = errors.New("price update run transition conflict")
	ErrPriceUpdateRunInvalidState = errors.New("price update run invalid state transition")
	ErrPriceUpdateRunSnapshot     = errors.New("price update run snapshot missing or malformed")
)

// CreatePriceUpdateRun 创建一条 PENDING 运行记录。重复 RunID 直接失败，不覆盖。
func CreatePriceUpdateRun(tx *gorm.DB, run PriceUpdateRun) error {
	if tx == nil {
		return ErrPriceUpdateRunNotFound
	}
	runID := strings.TrimSpace(run.RunID)
	if runID == "" || run.ChannelID <= 0 {
		return ErrPriceUpdateRunNotFound
	}
	if run.Status == "" {
		run.Status = RunPending
	}
	if !IsKnownPriceUpdateRunStatus(run.Status) {
		return ErrPriceUpdateRunInvalidState
	}
	now := time.Now().Unix()
	if run.CreatedAt == 0 {
		run.CreatedAt = now
	}
	run.UpdatedAt = now
	run.RunID = runID
	return tx.Create(&run).Error
}

// IsKnownPriceUpdateRunStatus 判定状态值是否在枚举内（含终态）。
func IsKnownPriceUpdateRunStatus(status PriceUpdateRunStatus) bool {
	return ParsePriceUpdateRunStatus(string(status)) == status
}

// TransitionPriceUpdateRun 用数据库条件更新做状态迁移 CAS。
// 只有 run_id + 当前 status 同时匹配才写入；非法迁移在写库前被拒绝。
// actor 必须非空，禁止无身份的状态变更。
func TransitionPriceUpdateRun(
	tx *gorm.DB,
	runID string,
	from, to PriceUpdateRunStatus,
	actor string,
	extra map[string]any,
) error {
	if tx == nil {
		return ErrPriceUpdateRunNotFound
	}
	runID = strings.TrimSpace(runID)
	actor = strings.TrimSpace(actor)
	if runID == "" || actor == "" {
		return ErrPriceUpdateRunNotFound
	}
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s -> %s", ErrPriceUpdateRunInvalidState, from, to)
	}
	// 终态绝不允许再被迁移（CanTransition 已保证没有出边，这里做二次防御）。
	if IsTerminalPriceUpdateRun(from) {
		return fmt.Errorf("%w: terminal %s", ErrPriceUpdateRunInvalidState, from)
	}
	updates := map[string]any{
		"status":     to,
		"actor":      actor,
		"updated_at": time.Now().Unix(),
	}
	for key, value := range extra {
		if _, reserved := updates[key]; reserved {
			continue
		}
		updates[key] = value
	}
	result := tx.Model(&PriceUpdateRun{}).
		Where("run_id = ? AND status = ?", runID, from).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("%w: run_id=%s from=%s", ErrPriceUpdateRunConflict, runID, from)
	}
	return nil
}

// GetPriceUpdateRun 读取一条运行记录。
func GetPriceUpdateRun(tx *gorm.DB, runID string) (*PriceUpdateRun, error) {
	if tx == nil || strings.TrimSpace(runID) == "" {
		return nil, ErrPriceUpdateRunNotFound
	}
	var run PriceUpdateRun
	if err := tx.Where("run_id = ?", strings.TrimSpace(runID)).First(&run).Error; err != nil {
		return nil, err
	}
	return &run, nil
}

// LatestActivePriceUpdateRun 返回某渠道最近一条非终态运行记录。
// 发布门禁用它确认"本次发布归属于一个仍在合法阶段的 run"；
// 没有活跃 run 的旧调用路径返回 nil，由调用方决定是否放行。
func LatestActivePriceUpdateRun(tx *gorm.DB, channelID int) (*PriceUpdateRun, error) {
	if tx == nil || channelID <= 0 {
		return nil, ErrPriceUpdateRunNotFound
	}
	terminal := []PriceUpdateRunStatus{
		RunCompleted, RunPartiallyCompleted, RunFailed, RunBlocked, RunCancelled, RunInvalidated,
	}
	var run PriceUpdateRun
	err := tx.Where("channel_id = ? AND status NOT IN ?", channelID, terminal).
		Order("id desc").First(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// DecodeSnapshot 解析冻结快照。缺失或无法解析一律 fail-closed。
func (r *PriceUpdateRun) DecodeSnapshot() (PriceUpdateSnapshot, error) {
	var snapshot PriceUpdateSnapshot
	if r == nil || strings.TrimSpace(r.SnapshotJSON) == "" {
		return snapshot, ErrPriceUpdateRunSnapshot
	}
	if err := common.Unmarshal([]byte(r.SnapshotJSON), &snapshot); err != nil {
		return snapshot, fmt.Errorf("%w: %v", ErrPriceUpdateRunSnapshot, err)
	}
	if strings.TrimSpace(snapshot.ConfigHash) == "" {
		return snapshot, ErrPriceUpdateRunSnapshot
	}
	if ComputePriceUpdateConfigHash(snapshot) != snapshot.ConfigHash {
		return snapshot, ErrPriceUpdateRunSnapshot
	}
	return snapshot, nil
}
