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
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// 模型配置页必须与渠道设置页共享同一个渠道事实源：channel_settings。
// 网关渠道 channels 里故意放入一个同名页面绝不能出现的模型，一旦有人把
// 数据源改回 channels，下面的断言会立即失败。
func setupModelSettingListTestDB(t *testing.T) {
	t.Helper()
	originalDB := DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&ChannelSetting{}, &Channel{}, &ModelSetting{}, &ModelSettingVendor{}, &Option{},
	))
	DB = db
	t.Cleanup(func() { DB = originalDB })
}

func indexModelSettings(items []*ModelSetting) map[string]*ModelSetting {
	index := make(map[string]*ModelSetting, len(items))
	for _, item := range items {
		index[item.ModelName] = item
	}
	return index
}

func TestSearchModelSettingsIncludesChannelSettingsModelsOnly(t *testing.T) {
	setupModelSettingListTestDB(t)
	require.NoError(t, DB.Create(&ChannelSetting{
		Id: 7, Name: "设置页渠道", Type: 1002, Group: "default", Status: 1,
		Models: "gpt-6.2-astra,gpt-6.1-sol",
	}).Error)
	require.NoError(t, DB.Create(&Channel{
		Id: 99, Name: "网关渠道", Type: 1, Group: "internal", Status: 1,
		Models: "gateway-only",
	}).Error)
	require.NoError(t, DB.Create(&ModelSettingVendor{
		Id: 5, Name: "OpenAI", Status: 1,
	}).Error)
	require.NoError(t, DB.Create(&ModelSetting{
		ModelName: "documented-model", VendorID: 5, Status: 1, SyncOfficial: 1,
		NameRule: NameRuleExact,
	}).Error)

	items, total, err := SearchModelSettings("", "", "", "", true, 0, 10)
	require.NoError(t, err)
	require.Equal(t, int64(3), total)
	got := indexModelSettings(items)
	require.Contains(t, got, "documented-model")
	require.Contains(t, got, "gpt-6.2-astra")
	require.Contains(t, got, "gpt-6.1-sol")
	require.NotContains(t, got, "gateway-only", "管理-渠道的 channels 不允许进入模型配置页")

	require.NoError(t, EnrichModelSettings(items))
	astra := got["gpt-6.2-astra"]
	require.False(t, astra.HasMetadata)
	require.Equal(t, 1, astra.ConfiguredChannelCount)
	require.Len(t, astra.BoundChannels, 1)
	require.Equal(t, "设置页渠道", astra.BoundChannels[0].Name)
	require.Equal(t, 1002, astra.BoundChannels[0].Type)
	require.Equal(t, []string{"default"}, astra.EnableGroups)
	require.Equal(t, ModelSquareVisible, astra.SquareState)
	require.Equal(t, 0, astra.Id, "渠道模型只做展示，不能伪造成已落库元数据")
}

func TestSearchModelSettingsFiltersUseModelSettingTables(t *testing.T) {
	setupModelSettingListTestDB(t)
	require.NoError(t, DB.Create(&ChannelSetting{
		Id: 7, Name: "设置页渠道", Type: 1002, Group: "default", Status: 1,
		Models: "channel-only",
	}).Error)
	require.NoError(t, DB.Create(&ModelSettingVendor{
		Id: 5, Name: "OpenAI", Status: 1,
	}).Error)
	require.NoError(t, DB.Create(&ModelSetting{
		ModelName: "vendor-model", VendorID: 5, Status: 1, SyncOfficial: 1,
		NameRule: NameRuleExact,
	}).Error)

	cases := []struct {
		name      string
		keyword   string
		vendor    string
		status    string
		sync      string
		include   bool
		wantNames []string
		wantTotal int64
	}{
		{name: "默认只列已落库模型", include: false, wantNames: []string{"vendor-model"}, wantTotal: 1},
		{name: "包含渠道模型", include: true, wantNames: []string{"channel-only", "vendor-model"}, wantTotal: 2},
		{name: "关键字命中渠道模型", keyword: "channel", include: true, wantNames: []string{"channel-only"}, wantTotal: 1},
		{name: "数字厂商过滤排除渠道模型", vendor: "5", include: true, wantNames: []string{"vendor-model"}, wantTotal: 1},
		{name: "厂商名过滤排除渠道模型", vendor: "OpenAI", include: true, wantNames: []string{"vendor-model"}, wantTotal: 1},
		{name: "状态过滤排除渠道模型", status: "enabled", include: true, wantNames: []string{"vendor-model"}, wantTotal: 1},
		{name: "同步策略过滤排除渠道模型", sync: "yes", include: true, wantNames: []string{"vendor-model"}, wantTotal: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, total, err := SearchModelSettings(
				tc.keyword, tc.vendor, tc.status, tc.sync, tc.include, 0, 10,
			)
			require.NoError(t, err)
			require.Equal(t, tc.wantTotal, total)
			got := make([]string, 0, len(items))
			for _, item := range items {
				got = append(got, item.ModelName)
			}
			require.ElementsMatch(t, tc.wantNames, got)
		})
	}
}

func TestEnrichModelSettingsUsesDisabledChannelAsConfiguredButNotAvailable(t *testing.T) {
	setupModelSettingListTestDB(t)
	require.NoError(t, DB.Create(&ChannelSetting{
		Id: 7, Name: "停用渠道", Type: 1002, Group: "default", Status: 1,
		Models: "disabled-channel-model",
	}).Error)
	// 显式 UPDATE：GORM 会把结构体里的 Status 0 当作未赋值的默认值。
	require.NoError(t, DB.Model(&ChannelSetting{}).Where("id = ?", 7).Update("status", 0).Error)

	items, total, err := SearchModelSettings("", "", "", "", true, 0, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.NoError(t, EnrichModelSettings(items))
	require.Equal(t, 1, items[0].ConfiguredChannelCount, "停用渠道仍属于已配置渠道")
	require.Equal(t, ModelSquareUnavailable, items[0].SquareState)
}

func TestEnrichModelSettingsKeepsMetadataRulePrecedenceFromModelSettingTable(t *testing.T) {
	setupModelSettingListTestDB(t)
	require.NoError(t, DB.Create(&ChannelSetting{
		Id: 7, Name: "设置页渠道", Type: 1002, Group: "default", Status: 1,
		Models: "gpt-6.2-astra",
	}).Error)
	require.NoError(t, DB.Create(&ModelSetting{
		ModelName: "gpt-6.2-astra", Status: 1, NameRule: NameRuleExact,
	}).Error)
	require.NoError(t, DB.Model(&ModelSetting{}).
		Where("model_name = ?", "gpt-6.2-astra").Update("status", 0).Error)

	items, total, err := SearchModelSettings("", "", "", "", true, 0, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), total, "同名的元数据行不能被渠道模型重复投影")
	require.NoError(t, EnrichModelSettings(items))
	require.True(t, items[0].HasMetadata)
	require.Equal(t, ModelSquareHidden, items[0].SquareState)
}
