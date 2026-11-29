package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// A saved batch-pricing rule must be readable back verbatim and must never
// rewrite unrelated channel settings, because those settings carry billing
// fail-closed state (draft marker, pricing_mode) and operator-entered values.
func TestBatchPricingConfigSaveAndGetPreservesOtherSettings(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupUterRouteFlowTestDB(t)
	_ = db

	channel := model.Channel{
		Type:          1,
		Name:          "batch-config-target",
		Key:           "placeholder-key",
		Status:        1,
		OtherSettings: `{"draft":true,"pricing_mode":"CHANNEL_SCOPED_PENDING","proxy":"keep-me"}`,
	}
	require.NoError(t, model.DB.Create(&channel).Error)
	require.NotZero(t, channel.Id)
	idStr := strconv.Itoa(channel.Id)

	payload := map[string]any{
		"basis":              "official",
		"mode":               "multiply",
		"value":              "0.6",
		"scope":              "models",
		"selected_models":    []string{"gpt-4o", "claude-sonnet"},
		"dimensions":         []string{"input"},
		"protection_mode":    "partial",
		"overwrite_manual":   false,
		"min_margin_percent": "10",
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)

	saveRec := httptest.NewRecorder()
	saveCtx, _ := gin.CreateTestContext(saveRec)
	saveCtx.Params = gin.Params{{Key: "id", Value: idStr}}
	saveCtx.Request = httptest.NewRequest(
		http.MethodPut, "/api/channel/"+idStr+"/model_pricing/batch_config", bytes.NewReader(body))
	saveCtx.Request.Header.Set("Content-Type", "application/json")
	saveCtx.Set("id", 1)
	saveCtx.Set("role", int(common.RoleRootUser))

	SaveChannelBatchPricingConfig(saveCtx)
	require.Equal(t, http.StatusOK, saveRec.Code, saveRec.Body.String())

	var stored model.Channel
	require.NoError(t, model.DB.First(&stored, channel.Id).Error)
	var settings map[string]any
	require.NoError(t, json.Unmarshal([]byte(stored.OtherSettings), &settings))
	require.Equal(t, true, settings["draft"], "draft marker must be preserved")
	require.Equal(t, "CHANNEL_SCOPED_PENDING", settings["pricing_mode"], "pricing mode must be preserved")
	require.Equal(t, "keep-me", settings["proxy"], "operator-entered setting must be preserved")

	savedConfig, ok := settings[batchPricingConfigKey].(map[string]any)
	require.True(t, ok, "batch config block must be stored")
	require.Equal(t, "0.6", savedConfig["value"])
	require.Equal(t, "models", savedConfig["scope"])
	require.Equal(t, "10", savedConfig["min_margin_percent"])

	getRec := httptest.NewRecorder()
	getCtx, _ := gin.CreateTestContext(getRec)
	getCtx.Params = gin.Params{{Key: "id", Value: idStr}}
	getCtx.Request = httptest.NewRequest(
		http.MethodGet, "/api/channel/"+idStr+"/model_pricing/batch_config", nil)
	getCtx.Set("id", 1)
	getCtx.Set("role", int(common.RoleRootUser))

	GetChannelBatchPricingConfig(getCtx)
	require.Equal(t, http.StatusOK, getRec.Code, getRec.Body.String())
	var getResp struct {
		Success bool `json:"success"`
		Data    struct {
			Config map[string]any `json:"config"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(getRec.Body.Bytes(), &getResp))
	require.True(t, getResp.Success)
	require.Equal(t, "0.6", getResp.Data.Config["value"])
	selected, ok := getResp.Data.Config["selected_models"].([]any)
	require.True(t, ok)
	require.Len(t, selected, 2)
}

// A channel that never had a saved rule returns null with success=true so the
// panel keeps its defaults without surfacing a false error.
func TestGetBatchPricingConfigAbsentReturnsNull(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupUterRouteFlowTestDB(t)
	_ = db

	channel := model.Channel{
		Type: 1, Name: "batch-config-empty", Key: "placeholder-key",
		Status: 1, OtherSettings: `{"proxy":"keep-me"}`,
	}
	require.NoError(t, model.DB.Create(&channel).Error)
	idStr := strconv.Itoa(channel.Id)

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Params = gin.Params{{Key: "id", Value: idStr}}
	ctx.Request = httptest.NewRequest(
		http.MethodGet, "/api/channel/"+idStr+"/model_pricing/batch_config", nil)
	ctx.Set("id", 1)
	ctx.Set("role", int(common.RoleRootUser))

	GetChannelBatchPricingConfig(ctx)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			Config any `json:"config"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.True(t, resp.Success)
	require.Nil(t, resp.Data.Config)
}

// The channel edit drawer sends the whole settings JSON from the snapshot it
// loaded when the drawer opened. Since the batch-pricing rule is saved by a
// separate endpoint after that snapshot was taken, a later drawer save must
// not roll the rule back to the stale value (or erase it entirely).
func TestUpdateChannelPreservesSavedBatchPricingConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)

	storedRule := map[string]any{
		"basis":              "channel",
		"mode":               "discount_plus",
		"value":              "0.1",
		"scope":              "all",
		"selected_models":    []string{},
		"dimensions":         []string{},
		"overwrite_manual":   false,
		"min_margin_percent": "",
		"protection_mode":    "partial",
		"approval_note":      "",
	}

	tests := []struct {
		name     string
		settings map[string]any
	}{
		{
			name: "stale rule in settings snapshot",
			settings: map[string]any{
				"batch_pricing_config": map[string]any{
					"basis":              "official",
					"mode":               "multiply",
					"value":              "0.6",
					"scope":              "all",
					"selected_models":    []string{},
					"dimensions":         []string{},
					"overwrite_manual":   false,
					"min_margin_percent": "",
					"protection_mode":    "partial",
					"approval_note":      "",
				},
				"pricing_mode": "CHANNEL_SCOPED_ACTIVE",
				"proxy":        "keep-me",
			},
		},
		{
			name: "rule missing from settings snapshot",
			settings: map[string]any{
				"pricing_mode": "CHANNEL_SCOPED_ACTIVE",
				"proxy":        "keep-me",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupUterRouteFlowTestDB(t)
			baseURL := "https://uter.api.example/v1"
			channel := model.Channel{
				Type:    constant.ChannelTypeUterAPI,
				Name:    "batch-config-edit-target",
				BaseURL: &baseURL,
				Key:     "placeholder-key",
				Models:  "model-a,model-b",
				Group:   "default",
				Status:  common.ChannelStatusEnabled,
				OtherSettings: marshalSettingsMap(map[string]any{
					batchPricingConfigKey: storedRule,
					"pricing_mode":        "CHANNEL_SCOPED_ACTIVE",
					"proxy":               "keep-me",
				}),
			}
			require.NoError(t, model.DB.Create(&channel).Error)

			body, err := json.Marshal(map[string]any{
				"id":       channel.Id,
				"name":     "batch-config-renamed",
				"type":     constant.ChannelTypeUterAPI,
				"base_url": baseURL,
				"models":   "model-a,model-b",
				"group":    "default",
				"settings": tt.settings,
			})
			require.NoError(t, err)

			recorder := putUpdateChannel(t, 1, common.RoleRootUser, string(body))
			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

			var stored model.Channel
			require.NoError(t, model.DB.First(&stored, channel.Id).Error)
			var settings map[string]any
			require.NoError(t, json.Unmarshal([]byte(stored.OtherSettings), &settings))
			require.Equal(t, "keep-me", settings["proxy"], "unrelated settings must survive")

			savedConfig, ok := settings[batchPricingConfigKey].(map[string]any)
			require.True(t, ok, "saved batch rule must survive a generic channel save")
			require.Equal(t, "channel", savedConfig["basis"])
			require.Equal(t, "discount_plus", savedConfig["mode"])
			require.Equal(t, "0.1", savedConfig["value"])
		})
	}
}
