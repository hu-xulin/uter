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
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newPricingReleaseTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&PricingRelease{}))
	return db
}

func stagedRelease(releaseID string, channelID int, version int64) PricingRelease {
	return PricingRelease{
		ReleaseID: releaseID, ChannelID: channelID, Version: version,
		ModelScope: `["gpt-6-luna"]`, ModelSnapshot: `{"models":["gpt-6-luna"]}`,
		RuleVersions: `{"rule":"v1"}`, FXVersion: "fx-1",
		DiffJSON: `{"changed":1}`, Status: PricingReleaseStatusStaged,
		CreatedAt: 1,
	}
}

// TestActivatePricingReleaseCAS 覆盖并发发布的 CAS 语义：
// 只有 expectedActiveVersion 与当前一致才切换；错配一律拒绝（方案 §10.4）。
func TestActivatePricingReleaseCAS(t *testing.T) {
	db := newPricingReleaseTestDB(t)

	// 首次发布：当前 active 版本为 0，expected=0，应成功。
	require.NoError(t, db.Create(&[]PricingRelease{
		stagedRelease("rel-1", 1, 1),
		stagedRelease("rel-2", 1, 2),
	}).Error)
	require.NoError(t, ActivatePricingRelease(db, "rel-1", 1, 0))
	active, err := CurrentActivePricingReleaseFromDB(db, 1)
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Equal(t, "rel-1", active.ReleaseID)

	// 并发场景：另一发布者仍以 expected=0 尝试切换 rel-2，必须 CAS 失败。
	err = ActivatePricingRelease(db, "rel-2", 1, 0)
	assert.True(t, errors.Is(err, ErrPricingReleaseVersionConflict), "并发发布必须被 CAS 拒绝")

	// 用正确版本 expected=1 再切 rel-2，应成功。
	require.NoError(t, ActivatePricingRelease(db, "rel-2", 1, 1))
	active, err = CurrentActivePricingReleaseFromDB(db, 1)
	require.NoError(t, err)
	assert.Equal(t, "rel-2", active.ReleaseID)
}

// TestActivatePricingReleaseInvalidInput 覆盖 fail-closed 输入。
func TestActivatePricingReleaseInvalidInput(t *testing.T) {
	db := newPricingReleaseTestDB(t)
	for _, tc := range []struct {
		name      string
		releaseID string
		channelID int
	}{
		{"空releaseID", "", 1},
		{"非法channelID", "rel-1", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ActivatePricingRelease(db, tc.releaseID, tc.channelID, 0)
			assert.True(t, errors.Is(err, ErrPricingReleaseVersionConflict))
		})
	}
}

// TestRollbackPricingRelease 覆盖回滚：回滚产生新版本，且能定位到目标版本。
func TestRollbackPricingRelease(t *testing.T) {
	db := newPricingReleaseTestDB(t)
	require.NoError(t, db.Create(&[]PricingRelease{
		stagedRelease("rel-1", 1, 1),
		stagedRelease("rel-2", 1, 2),
	}).Error)
	require.NoError(t, ActivatePricingRelease(db, "rel-1", 1, 0))
	require.NoError(t, ActivatePricingRelease(db, "rel-2", 1, 1))

	// 回滚到 rel-1：当前 active 版本是 2。
	rollback, err := RollbackPricingRelease(db, 1, "rel-1", 2)
	require.NoError(t, err)
	require.NotNil(t, rollback)
	assert.Equal(t, "rel-1", rollback.RolledBackFrom)
	assert.Equal(t, int64(3), rollback.Version, "回滚本身是一个新版本，不删除历史")
	active, err := CurrentActivePricingReleaseFromDB(db, 1)
	require.NoError(t, err)
	assert.Equal(t, rollback.ReleaseID, active.ReleaseID)

	// 用陈旧 version 回滚必须 CAS 失败（防止覆盖后续人工写入）。
	_, err = RollbackPricingRelease(db, 1, "rel-1", 1)
	assert.True(t, errors.Is(err, ErrPricingReleaseVersionConflict))
}

// CurrentActivePricingReleaseFromDB 是本测试文件用的注入 DB 版本，
// 与生产 CurrentActivePricingRelease 共享同一查询语义。
func CurrentActivePricingReleaseFromDB(db *gorm.DB, channelID int) (*PricingRelease, error) {
	var release PricingRelease
	err := db.Where("channel_id = ? AND status = ?", channelID, PricingReleaseStatusActive).
		Order("version desc").First(&release).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &release, nil
}

// TestRollbackRejectsStaleVersionAfterNewWrite 锁定审计 O9 的"回滚遇新人工修改
// 的保护"场景：回滚本身是一个新版本；若其后又有新写入（模拟人工改价产生新
// version），用陈旧 expectedVersion 再回滚必须 CAS 失败，绝不覆盖新修改。
func TestRollbackRejectsStaleVersionAfterNewWrite(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&PricingRelease{}))

	staged := PricingRelease{
		ReleaseID: "rel-new-write", ChannelID: 9, Version: 1,
		Status: PricingReleaseStatusStaged,
	}
	require.NoError(t, db.Create(&staged).Error)
	require.NoError(t, ActivatePricingRelease(db, "rel-new-write", 9, 0))

	// 第一次回滚成功，产生版本 2（当前 active 版本 1 + 1）。
	rollback1, err := RollbackPricingRelease(db, 9, "rel-new-write", 1)
	require.NoError(t, err)
	require.Equal(t, int64(2), rollback1.Version)

	// 模拟其后又有一个新版本写入（例如人工改价经规则引擎产生的新发布）。
	manualWrite := PricingRelease{
		ReleaseID: "rel-manual-write", ChannelID: 9, Version: 3,
		Status: PricingReleaseStatusActive,
	}
	require.NoError(t, db.Create(&manualWrite).Error)
	// 用回滚生成时的 version(1) 再回滚，必须因版本陈旧而失败。
	_, err = RollbackPricingRelease(db, 9, "rel-new-write", 1)
	require.ErrorIs(t, err, ErrPricingReleaseVersionConflict,
		"新写入后陈旧 version 的回滚必须失败，不得覆盖人工修改")

	active, err := CurrentActivePricingReleaseFromDB(db, 9)
	require.NoError(t, err)
	require.Equal(t, "rel-manual-write", active.ReleaseID,
		"新写入必须仍是 ACTIVE，回滚不得覆盖")
}
