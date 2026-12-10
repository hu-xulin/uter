package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupModelSettingVendorTestDB(t *testing.T) {
	t.Helper()
	originalDB := DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Vendor{}, &ModelSettingVendor{}, &ModelSetting{}, &ModelSettingVendorMergeRule{}, &Option{}))
	DB = db
	t.Cleanup(func() { DB = originalDB })
}

func TestSeedModelSettingVendorsCopiesWithoutTouchingSource(t *testing.T) {
	setupModelSettingVendorTestDB(t)
	require.NoError(t, DB.Create(&Vendor{Id: 3, Name: "OpenAI", Status: 1}).Error)
	require.NoError(t, DB.Create(&Vendor{Id: 9, Name: "Anthropic", Status: 1}).Error)

	require.NoError(t, SeedModelSettingVendors())

	var copied []ModelSettingVendor
	require.NoError(t, DB.Order("id").Find(&copied).Error)
	require.Len(t, copied, 2)
	require.Equal(t, 3, copied[0].Id)
	require.Equal(t, "OpenAI", copied[0].Name)

	// Seed 幂等：再次调用不会重复插入。
	require.NoError(t, SeedModelSettingVendors())
	var count int64
	require.NoError(t, DB.Model(&ModelSettingVendor{}).Count(&count).Error)
	require.Equal(t, int64(2), count)
}

func TestModelSettingVendorCRUDIsolatedFromVendors(t *testing.T) {
	setupModelSettingVendorTestDB(t)
	require.NoError(t, DB.Create(&Vendor{Id: 9001, Name: "Legacy", Status: 1}).Error)

	setting := &ModelSettingVendor{Name: "Setting Only"}
	require.NoError(t, setting.Insert())
	require.Greater(t, setting.Id, 0)

	// 新表写入不出现在旧表（用不冲突的 ID 验证：新表行的 ID 在旧表不存在）。
	var legacyCount int64
	require.NoError(t, DB.Model(&Vendor{}).Count(&legacyCount).Error)
	require.Equal(t, int64(1), legacyCount)
	var legacy Vendor
	require.Error(t, DB.First(&legacy, 1000+setting.Id).Error)
	require.NoError(t, DB.First(&legacy, 9001).Error)
	require.Equal(t, "Legacy", legacy.Name)

	// 旧表写入也不出现在新表。
	require.NoError(t, DB.Create(&Vendor{Id: 9002, Name: "Legacy Two", Status: 1}).Error)
	items, total, err := SearchModelSettingVendors("", "", 0, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Equal(t, "Setting Only", items[0].Name)
}

func TestModelSettingVendorModelCountFromModelSettings(t *testing.T) {
	setupModelSettingVendorTestDB(t)
	v := &ModelSettingVendor{Name: "Counted"}
	require.NoError(t, v.Insert())
	require.NoError(t, DB.Create(&ModelSetting{ModelName: "m1", VendorID: v.Id}).Error)
	require.NoError(t, DB.Create(&ModelSetting{ModelName: "m2", VendorID: v.Id}).Error)

	got, err := GetModelSettingVendorByID(v.Id)
	require.NoError(t, err)
	require.Equal(t, int64(2), got.ModelCount)
}

func TestDeleteModelSettingVendorRejectsReferenced(t *testing.T) {
	setupModelSettingVendorTestDB(t)
	v := &ModelSettingVendor{Name: "Referenced"}
	require.NoError(t, v.Insert())
	require.NoError(t, DB.Create(&ModelSetting{ModelName: "m1", VendorID: v.Id}).Error)

	err := DeleteModelSettingVendors([]int{v.Id})
	require.Error(t, err)
	var refErr *VendorReferenceError
	require.ErrorAs(t, err, &refErr)
	require.Equal(t, int64(1), refErr.Counts[v.Id])
}
