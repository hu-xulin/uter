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
	"time"

	"gorm.io/gorm"
)

// PricingRelease 是价格原子发布的版本记录（方案 §10.2）。
// 原子范围是：单个渠道 + 单次同步任务 + 明确模型选择集合 + 对应规则与来源版本。
type PricingRelease struct {
	ID             int64  `gorm:"primaryKey;autoIncrement"`
	ReleaseID      string `gorm:"size:64;uniqueIndex:idx_pricing_release_id"`
	ChannelID      int    `gorm:"index:idx_pricing_release_channel"`
	Version        int64  `gorm:"index:idx_pricing_release_channel"`
	TaskID         string `gorm:"size:64;index"`
	ModelScope     string `gorm:"type:text"`
	ModelSnapshot  string `gorm:"type:text"`
	SourceVersions string `gorm:"type:text"`
	RuleVersions   string `gorm:"type:text"`
	FXVersion      string `gorm:"size:64"`
	// ModelSetHash is the stable digest of the ordered model set in this
	// release (§P1 §3.3). It lets a diff/audit prove exactly which models a
	// version covered without re-parsing ModelScope.
	ModelSetHash string `gorm:"size:64;index"`
	// PricingDataHash is the digest of the price rows themselves (the content
	// fingerprint). It is the CAS identity used for idempotent retries.
	PricingDataHash    string `gorm:"size:64;index"`
	DiffJSON           string `gorm:"type:text"`
	VerificationResult string `gorm:"type:text"`
	Status             string `gorm:"size:32;index"`
	// PublishResult is SUCCESS / FAILED / CONFLICT for this publish attempt.
	PublishResult string `gorm:"size:32"`
	// FailureReason carries the human-readable cause when PublishResult is not
	// SUCCESS. FAILED release rows are retained for audit, never deleted.
	FailureReason  string `gorm:"type:text"`
	RolledBackFrom string `gorm:"size:64"`
	// CacheStatus 独立于价格验证状态：PUBLISHED / INVALIDATED /
	// INVALIDATION_PENDING。禁止把它并入 VERIFIED 等价格验证枚举。
	CacheStatus string `gorm:"size:32"`
	CreatedAt   int64
	PublishedAt int64
}

func (PricingRelease) TableName() string { return "pricing_release" }

const (
	PricingReleaseStatusStaged     = "STAGED"
	PricingReleaseStatusActive     = "ACTIVE"
	PricingReleaseStatusSuperseded = "SUPERSEDED"  // 被新版本正常取代
	PricingReleaseStatusRolledBack = "ROLLED_BACK" // 被回滚取代
	PricingReleaseStatusFailed     = "FAILED"
)

var ErrPricingReleaseVersionConflict = errors.New("pricing release version conflict")

// ActivatePricingRelease 用 CAS 把 staged 版本切为 ACTIVE。
// 只有当前 active 版本 == expectedActiveVersion 时才切换，
// 防止并发发布覆盖（方案 §10.4）。
func ActivatePricingRelease(tx *gorm.DB, releaseID string, channelID int, expectedActiveVersion int64) error {
	if tx == nil || releaseID == "" || channelID <= 0 {
		return ErrPricingReleaseVersionConflict
	}
	var current PricingRelease
	err := tx.Where("channel_id = ? AND status = ?", channelID, PricingReleaseStatusActive).
		Order("version desc").First(&current).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	actualVersion := int64(0)
	if err == nil {
		actualVersion = current.Version
	}
	if actualVersion != expectedActiveVersion {
		return ErrPricingReleaseVersionConflict
	}
	now := time.Now().Unix()
	// 先把同渠道旧 ACTIVE 降级，再激活目标版本；两步在同一事务内原子提交。
	if err := tx.Model(&PricingRelease{}).
		Where("channel_id = ? AND status = ?", channelID, PricingReleaseStatusActive).
		Update("status", PricingReleaseStatusSuperseded).Error; err != nil {
		return err
	}
	result := tx.Model(&PricingRelease{}).
		Where("release_id = ? AND channel_id = ? AND status = ?", releaseID, channelID, PricingReleaseStatusStaged).
		Updates(map[string]any{"status": PricingReleaseStatusActive, "published_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrPricingReleaseVersionConflict
	}
	return nil
}

// RollbackPricingRelease 回滚到指定历史版本。
// rollback 本身也是一个新版本（不删除记录），rolled_back_from 指向被回滚的版本。
// 后续人工修改不会被覆盖：调用方必须先确认当前 active 之后没有人工写入。
func RollbackPricingRelease(tx *gorm.DB, channelID int, targetReleaseID string, currentActiveVersion int64) (*PricingRelease, error) {
	if tx == nil || channelID <= 0 || targetReleaseID == "" {
		return nil, ErrPricingReleaseVersionConflict
	}
	var target PricingRelease
	if err := tx.Where("release_id = ? AND channel_id = ?", targetReleaseID, channelID).First(&target).Error; err != nil {
		return nil, err
	}
	var current PricingRelease
	err := tx.Where("channel_id = ? AND status = ?", channelID, PricingReleaseStatusActive).Order("version desc").First(&current).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil && current.Version != currentActiveVersion {
		return nil, ErrPricingReleaseVersionConflict
	}
	// 回滚版本必须大于当前 active 版本，否则会在 CAS 激活后成为"旧版本"，
	// 破坏版本单调递增与并发冲突检测。
	nextVersion := target.Version + 1
	if current.Version+1 > nextVersion {
		nextVersion = current.Version + 1
	}
	rollback := PricingRelease{
		ReleaseID:      "rollback-" + targetReleaseID + "-" + time.Now().Format("20060102150405"),
		ChannelID:      channelID,
		Version:        nextVersion,
		TaskID:         "rollback",
		ModelScope:     target.ModelScope,
		ModelSnapshot:  target.ModelSnapshot,
		SourceVersions: target.SourceVersions,
		RuleVersions:   target.RuleVersions,
		FXVersion:      target.FXVersion,
		DiffJSON:       target.DiffJSON,
		Status:         PricingReleaseStatusStaged,
		RolledBackFrom: targetReleaseID,
		CreatedAt:      time.Now().Unix(),
	}
	if err := tx.Create(&rollback).Error; err != nil {
		return nil, err
	}
	if err := ActivatePricingRelease(tx, rollback.ReleaseID, channelID, currentActiveVersion); err != nil {
		return nil, err
	}
	return &rollback, nil
}

// CurrentActivePricingReleaseVersionInTx 返回调用方事务内可见的当前 ACTIVE
// 版本号，供发布 CAS 使用。没有历史发布时返回 0，nil error。
func CurrentActivePricingReleaseVersionInTx(tx *gorm.DB, channelID int) (int64, error) {
	if tx == nil || channelID <= 0 {
		return 0, ErrPricingReleaseVersionConflict
	}
	var release PricingRelease
	err := tx.Where("channel_id = ? AND status = ?", channelID, PricingReleaseStatusActive).
		Order("version desc").First(&release).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return release.Version, nil
}

// CurrentActivePricingRelease 返回渠道当前 active 版本。
func CurrentActivePricingRelease(channelID int) (*PricingRelease, error) {
	if DB == nil || channelID <= 0 {
		return nil, errors.New("invalid channel")
	}
	var release PricingRelease
	err := DB.Where("channel_id = ? AND status = ?", channelID, PricingReleaseStatusActive).
		Order("version desc").First(&release).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &release, nil
}

// ListPricingReleases 返回渠道的发布历史（含 ACTIVE/SUPERSEDED/ROLLED_BACK/
// FAILED），按版本倒序。limit<=0 时取默认 100，上限 500。
func ListPricingReleases(channelID int, limit int) ([]PricingRelease, error) {
	if DB == nil || channelID <= 0 {
		return nil, errors.New("invalid channel")
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	var releases []PricingRelease
	err := DB.Where("channel_id = ?", channelID).
		Order("version desc, id desc").Limit(limit).Find(&releases).Error
	return releases, err
}

// ListActivePricingReleases 返回所有渠道当前 ACTIVE 发布记录，
// 供定价页面构建真实版本元数据；禁止前端自行推算版本。
func ListActivePricingReleases() ([]PricingRelease, error) {
	if DB == nil {
		return nil, errors.New("database is not initialized")
	}
	var releases []PricingRelease
	err := DB.Where("status = ?", PricingReleaseStatusActive).
		Order("published_at desc, version desc").Find(&releases).Error
	return releases, err
}

// GetPricingRelease 按 release_id 读取单条发布记录（限定渠道）。
func GetPricingRelease(channelID int, releaseID string) (*PricingRelease, error) {
	if DB == nil || channelID <= 0 || releaseID == "" {
		return nil, errors.New("invalid channel or release id")
	}
	var release PricingRelease
	err := DB.Where("channel_id = ? AND release_id = ?", channelID, releaseID).First(&release).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &release, nil
}
