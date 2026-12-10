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
package controller

import (
	"net/http"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
	"gorm.io/gorm"
)

type modelSettingListResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Items        []model.ModelSetting `json:"items"`
		Total        int64                `json:"total"`
		Page         int                  `json:"page"`
		PageSize     int                  `json:"page_size"`
		VendorCounts map[string]int64     `json:"vendor_counts"`
	} `json:"data"`
}

func setupModelSettingListControllerDB(t *testing.T) {
	t.Helper()
	originalDB := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.ChannelSetting{}, &model.Channel{}, &model.ModelSetting{}, &model.ModelSettingVendor{},
	))
	require.NoError(t, db.Create(&model.ChannelSetting{
		Id: 7, Name: "优特-Router", Type: 1002, Group: "default", Status: 1,
		Models: "gpt-6.2-astra,gpt-6.1-sol",
	}).Error)
	require.NoError(t, db.Create(&model.Channel{
		Id: 99, Name: "管理渠道", Type: 1, Group: "internal", Status: 1,
		Models: "gateway-only",
	}).Error)
	require.NoError(t, db.Create(&model.ModelSettingVendor{
		Id: 5, Name: "OpenAI", Status: 1,
	}).Error)
	require.NoError(t, db.Create(&model.ModelSetting{
		ModelName: "documented-model", VendorID: 5, Status: 1, SyncOfficial: 1,
		NameRule: model.NameRuleExact,
	}).Error)
	model.DB = db
	t.Cleanup(func() { model.DB = originalDB })
}

func modelSettingListNames(response modelSettingListResponse) []string {
	names := make([]string, 0, len(response.Data.Items))
	for _, item := range response.Data.Items {
		names = append(names, item.ModelName)
	}
	return names
}

func TestModelSettingListHandlersProjectChannelSettingsModels(t *testing.T) {
	setupModelSettingListControllerDB(t)

	var list modelSettingListResponse
	result := modelManagementRequest(t, GetAllModelSettings, http.MethodGet,
		"/api/model-setting/models/?include_channel_models=true&p=1&page_size=10", nil, &list)
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	require.True(t, list.Success, result.Body.String())
	require.Equal(t, int64(3), list.Data.Total)
	require.ElementsMatch(t,
		[]string{"documented-model", "gpt-6.2-astra", "gpt-6.1-sol"},
		modelSettingListNames(list))
	require.Equal(t, int64(1), list.Data.VendorCounts["5"], "厂商计数必须来自模型设置独立表")
	for _, item := range list.Data.Items {
		if item.ModelName != "gpt-6.2-astra" {
			continue
		}
		require.Len(t, item.BoundChannels, 1)
		require.Equal(t, "优特-Router", item.BoundChannels[0].Name)
	}

	var searched modelSettingListResponse
	result = modelManagementRequest(t, SearchModelSettings, http.MethodGet,
		"/api/model-setting/models/search?include_channel_models=true&keyword=astra&p=1&page_size=10", nil, &searched)
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	require.Equal(t, int64(1), searched.Data.Total)
	require.Equal(t, []string{"gpt-6.2-astra"}, modelSettingListNames(searched))

	var statusFiltered modelSettingListResponse
	result = modelManagementRequest(t, SearchModelSettings, http.MethodGet,
		"/api/model-setting/models/search?include_channel_models=true&status=enabled&p=1&page_size=10", nil, &statusFiltered)
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	require.Equal(t, int64(1), statusFiltered.Data.Total)
	require.Equal(t, []string{"documented-model"}, modelSettingListNames(statusFiltered),
		"带元数据状态过滤时不再追加无状态的渠道模型")
}

func TestModelSettingListSquareStateFilterUsesChannelSettings(t *testing.T) {
	setupModelSettingListControllerDB(t)

	var visible modelSettingListResponse
	result := modelManagementRequest(t, SearchModelSettings, http.MethodGet,
		"/api/model-setting/models/search?include_channel_models=true&square_state=visible&p=1&page_size=10", nil, &visible)
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	require.Equal(t, int64(2), visible.Data.Total)
	require.ElementsMatch(t,
		[]string{"gpt-6.2-astra", "gpt-6.1-sol"},
		modelSettingListNames(visible),
		"未绑定渠道的元数据行是不展示，不应命中 visible")

	var invalid modelSettingListResponse
	result = modelManagementRequest(t, SearchModelSettings, http.MethodGet,
		"/api/model-setting/models/search?square_state=not-a-state&p=1&page_size=10", nil, &invalid)
	require.Equal(t, http.StatusBadRequest, result.Code, result.Body.String())
}
