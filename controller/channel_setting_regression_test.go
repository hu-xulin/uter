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
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// setupChannelSettingRegressionDB wires an isolated in-memory channel_settings
// table plus a deliberately DIFFERENT channels table. Both bugs in this file
// came from confusing the two: the masked-key read omitted the key, and model
// discovery fell back to the relay channels table where the id did not exist.
func setupChannelSettingRegressionDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	original := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.ChannelSetting{}, &model.Channel{}, &model.Option{}))
	model.DB = db
	t.Cleanup(func() { model.DB = original })

	baseURL := "https://dreamrouter.ai"
	require.NoError(t, db.Create(&model.ChannelSetting{
		Id:      3,
		Name:    "优特-Router",
		Type:    constant.ChannelTypeUterRoute,
		Group:   "default",
		Status:  common.ChannelStatusEnabled,
		Key:     "sk-uterroute-primary-key\nsk-uterroute-secondary-key",
		BaseURL: &baseURL,
		Models:  "gpt-6.2-astra,gpt-6.1-sol",
	}).Error)
	// The relay table intentionally has no id=3. Discovering through it must
	// fail; the channel-settings handler must read its own row instead.
	require.NoError(t, db.Create(&model.Channel{
		Id: 22, Name: "内部渠道", Type: 40, Group: "internal", Status: 1,
	}).Error)
	return db
}

func channelSettingDetailRequest(t *testing.T, handler gin.HandlerFunc, id string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/channel-setting/"+id, nil)
	context.Params = gin.Params{{Key: "id", Value: id}}
	context.Set("role", common.RoleRootUser)
	handler(context)
	return recorder
}

// Bug 1 root cause: GetChannelSetting read the row with Omit("key") and then
// masked the empty key, so the edit drawer showed only the placeholder. The
// mask must be built from the stored key in a separate narrow query, with the
// plaintext never present in the response.
func TestGetChannelSettingReturnsMaskedKeyWithoutPlaintext(t *testing.T) {
	setupChannelSettingRegressionDB(t)

	recorder := channelSettingDetailRequest(t, GetChannelSetting, "3")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	body := recorder.Body.String()
	require.Contains(t, body, "masked_key", "the edit drawer needs the display mask")
	require.NotContains(t, body, "sk-uterroute-primary-key", "plaintext key must never be returned")
	require.NotContains(t, body, "sk-uterroute-secondary-key", "plaintext key must never be returned")

	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Id        int    `json:"id"`
			Key       string `json:"key"`
			MaskedKey string `json:"masked_key"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)
	require.Equal(t, 3, response.Data.Id)
	require.Empty(t, response.Data.Key, "plaintext key field must stay empty")
	require.NotEmpty(t, response.Data.MaskedKey)
	require.Contains(t, response.Data.MaskedKey, "\n", "multi-key channels must show one masked line per credential")
	require.Equal(t, 2, len(strings.Split(response.Data.MaskedKey, "\n")))
}

// Same root cause on the list/search paths: masking an Omit("key") row yields
// an empty mask. The batch helper must build masks from the stored keys.
func TestChannelSettingListAndSearchReturnMaskedKeys(t *testing.T) {
	setupChannelSettingRegressionDB(t)

	for _, tc := range []struct {
		name    string
		handler gin.HandlerFunc
		path    string
	}{
		{name: "list", handler: GetAllChannelSettings, path: "/api/channel-setting/?p=1&page_size=10"},
		{name: "search", handler: SearchChannelSettings, path: "/api/channel-setting/search?p=1&page_size=10"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			context.Request = httptest.NewRequest(http.MethodGet, tc.path, nil)
			context.Set("role", common.RoleRootUser)
			tc.handler(context)

			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
			body := recorder.Body.String()
			require.NotContains(t, body, "sk-uterroute-primary-key", "plaintext key must never be returned")

			var response struct {
				Success bool `json:"success"`
				Data    struct {
					Items []struct {
						Id        int    `json:"id"`
						Key       string `json:"key"`
						MaskedKey string `json:"masked_key"`
					} `json:"items"`
				} `json:"data"`
			}
			require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
			require.True(t, response.Success)
			var found bool
			for _, item := range response.Data.Items {
				if item.Id == 3 {
					found = true
					require.NotEmpty(t, item.MaskedKey, "list/search must return a display mask")
					require.Empty(t, item.Key, "plaintext key must stay empty")
				}
			}
			require.True(t, found, "the channel-settings row must be present")
		})
	}
}

// The conversion must carry every field model discovery reads, so discovery
// through the isolated row behaves identically to the relay channel path.
func TestChannelSettingAsDiscoveryChannelKeepsFields(t *testing.T) {
	baseURL := "https://dreamrouter.ai"
	setting := "{\"proxy\":\"http://127.0.0.1:7890\"}"
	headerOverride := "{\"X-Test\":\"1\"}"
	row := &model.ChannelSetting{
		Id:             3,
		Type:           constant.ChannelTypeUterRoute,
		Key:            "sk-a\nsk-b",
		BaseURL:        &baseURL,
		Group:          "vip",
		Models:         "m1,m2",
		Status:         common.ChannelStatusEnabled,
		Setting:        &setting,
		HeaderOverride: &headerOverride,
		OtherSettings:  "{}",
		ChannelInfo: model.ChannelSettingInfo{
			IsMultiKey:         true,
			MultiKeySize:       2,
			MultiKeyMode:       constant.MultiKeyModePolling,
			MultiKeyStatusList: map[int]int{0: common.ChannelStatusEnabled, 1: common.ChannelStatusManuallyDisabled},
		},
	}
	channel := channelSettingAsDiscoveryChannel(row)
	require.NotNil(t, channel)
	require.Equal(t, row.Id, channel.Id)
	require.Equal(t, row.Type, channel.Type)
	require.Equal(t, row.Key, channel.Key)
	require.Equal(t, *row.BaseURL, channel.GetBaseURL())
	require.Equal(t, row.Group, channel.Group)
	require.Equal(t, row.Models, channel.Models)
	require.Equal(t, row.Setting, channel.Setting)
	require.Equal(t, row.HeaderOverride, channel.HeaderOverride)
	require.Equal(t, row.OtherSettings, channel.OtherSettings)
	require.True(t, channel.ChannelInfo.IsMultiKey)
	require.Equal(t, 2, channel.ChannelInfo.MultiKeySize)
	// Discovery normalizes polling to random so a read-only probe never loads
	// the relay-table polling cursor or persists a cursor.
	require.Equal(t, constant.MultiKeyModeRandom, channel.ChannelInfo.MultiKeyMode)
	require.Equal(t, row.ChannelInfo.MultiKeyStatusList, channel.ChannelInfo.MultiKeyStatusList)

	key, _, err := channel.GetNextEnabledKey()
	require.Nil(t, err)
	require.Equal(t, "sk-a", key, "disabled second key must be skipped")
}

// Bug 2 root cause: /api/channel-setting/fetch_models/:id inherited the relay
// handler that queried the channels table, so an isolated channel (id=3) got
// "record not found". The dedicated handler must read channel_settings and
// return a successful discovery result. Use a Uter Route row with an httptest
// pricing endpoint so discovery is deterministic and offline.
func TestFetchChannelSettingUpstreamModelsUsesIsolatedRow(t *testing.T) {
	setupChannelSettingRegressionDB(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"pricing_version":"v1","data":[{"model_name":"gpt-6.2-astra","vendor_id":1,"quota_type":0,"model_ratio":1,"model_price":0,"completion_ratio":1,"enable_groups":["default"]}],"vendors":[{"id":1,"name":"V"}],"group_ratio":{"default":1},"auto_groups":["default"],"usable_group":{"default":""}}`))
	}))
	defer server.Close()

	require.NoError(t, model.DB.Model(&model.ChannelSetting{}).Where("id = ?", 3).
		Update("base_url", server.URL).Error)

	recorder := channelSettingDetailRequest(t, FetchChannelSettingUpstreamModels, "3")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.NotContains(t, recorder.Body.String(), "record not found", recorder.Body.String())

	var response struct {
		Success bool     `json:"success"`
		Message string   `json:"message"`
		Data    []string `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success, response.Message)
	require.Contains(t, response.Data, "gpt-6.2-astra")
}

// Same root cause on the preview POST path: editing a managed channel and
// changing its provider sends channel_id but no key, so the handler must load
// the saved credential from channel_settings and never touch the relay table.
func TestFetchChannelSettingModelsPreviewUsesIsolatedCredential(t *testing.T) {
	setupChannelSettingRegressionDB(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"pricing_version":"v1","data":[{"model_name":"preview-model-from-saved-key","vendor_id":1,"quota_type":0,"model_ratio":1,"model_price":0,"completion_ratio":1,"enable_groups":["default"]}],"vendors":[{"id":1,"name":"V"}],"group_ratio":{"default":1},"auto_groups":["default"],"usable_group":{"default":""}}`))
	}))
	defer server.Close()

	require.NoError(t, model.DB.Model(&model.ChannelSetting{}).Where("id = ?", 3).
		Updates(map[string]any{"base_url": server.URL}).Error)

	body := `{"channel_id":3,"type":` + strconv.Itoa(constant.ChannelTypeUterRoute) + `,"base_url":"` + server.URL + `","key":""}`
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/api/channel-setting/fetch_models", strings.NewReader(body))
	context.Request.Header.Set("Content-Type", "application/json")
	context.Set("role", common.RoleRootUser)
	FetchChannelSettingModels(context)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.NotContains(t, recorder.Body.String(), "record not found", recorder.Body.String())
	var response struct {
		Success bool     `json:"success"`
		Message string   `json:"message"`
		Data    []string `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success, response.Message)
	require.Contains(t, response.Data, "preview-model-from-saved-key")
}

// A missing channel_settings row must fail clearly, not leak a raw GORM
// "record not found" that made the UI show a confusing error.
func TestFetchChannelSettingUpstreamModelsRejectsMissingRow(t *testing.T) {
	setupChannelSettingRegressionDB(t)

	recorder := channelSettingDetailRequest(t, FetchChannelSettingUpstreamModels, "999")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var response struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.False(t, response.Success)
	require.Contains(t, response.Message, "Channel not found")
}

// 自动更新共用函数在网络 I/O 后重读渠道时，必须沿用调用方的 id 空间。
// 设置页渠道 2003 只存在于 channel_settings；裸 GetChannelById 会查 relay
// channels 表并返回 "record not found"，让「立即更新」整体失败。
func TestCheckAndPersistChannelUpstreamModelUpdatesUsesSettingsIDSpace(t *testing.T) {
	setupChannelSettingRegressionDB(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"pricing_version":"v1","data":[{"model_name":"gpt-6.2-astra","vendor_id":1,"quota_type":0,"model_ratio":1,"model_price":0,"completion_ratio":1,"enable_groups":["default"]},{"model_name":"gpt-6.1-sol","vendor_id":1,"quota_type":0,"model_ratio":1,"model_price":0,"completion_ratio":1,"enable_groups":["default"]}],"vendors":[{"id":1,"name":"V"}],"group_ratio":{"default":1},"auto_groups":["default"],"usable_group":{"default":""}}`))
	}))
	defer server.Close()

	settingsID := model.ChannelSettingIDBase + 3
	baseURL := server.URL
	require.NoError(t, model.DB.Create(&model.ChannelSetting{
		Id:      settingsID,
		Name:    "优特-Router-自动更新",
		Type:    constant.ChannelTypeUterRoute,
		Group:   "default",
		Status:  common.ChannelStatusEnabled,
		Key:     "sk-uterroute-regression",
		BaseURL: &baseURL,
		Models:  "gpt-6.2-astra,gpt-6.1-sol",
	}).Error)

	channel, err := model.GetChannelSettingAsChannel(settingsID, true)
	require.NoError(t, err)
	settings := channel.GetOtherSettings()
	modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdatesWithContext(
		context.Background(), channel, &settings, true, false,
	)
	require.NoError(t, err, "settings 渠道不得再从 relay channels 表重读")
	require.False(t, modelsChanged)
	require.Zero(t, autoAdded)
	require.Positive(t, settings.UpstreamModelUpdateLastCheckTime)

	reloaded, err := model.GetChannelSettingAsChannel(settingsID, true)
	require.NoError(t, err)
	require.Positive(t, reloaded.GetOtherSettings().UpstreamModelUpdateLastCheckTime,
		"检测结果必须写回 channel_settings，而不是 relay channels")
}
