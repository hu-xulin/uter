package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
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
		"basis":                  "official",
		"base_price_kind":        "OFFICIAL_PRICE",
		"mode":                   "multiply",
		"value":                  "0.6",
		"scope":                  "models",
		"selected_models":        []string{"gpt-4o", "claude-sonnet"},
		"dimensions":             []string{"input", "output"},
		"dimension_values":       map[string]float64{"input": 0.42, "output": 0.73},
		"upstream_group_ratio":   0.6,
		"user_group_ratio":       1.2,
		"account_discount_ratio": 0.8,
		"uter_sale_multiplier":   1.1,
		"protection_mode":        "partial",
		"overwrite_manual":       false,
		"min_margin_percent":     "10",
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
	require.Equal(t, "OFFICIAL_PRICE", savedConfig["base_price_kind"])
	require.Equal(t, "models", savedConfig["scope"])
	require.Equal(t, "10", savedConfig["min_margin_percent"])
	savedDimensionValues, ok := savedConfig["dimension_values"].(map[string]any)
	require.True(t, ok, "dimension-specific ratios must survive dedicated config save")
	require.Equal(t, 0.42, savedDimensionValues["input"])
	require.Equal(t, 0.73, savedDimensionValues["output"])
	require.Equal(t, 0.6, savedConfig["upstream_group_ratio"])
	require.Equal(t, 1.2, savedConfig["user_group_ratio"])
	require.Equal(t, 0.8, savedConfig["account_discount_ratio"])
	require.Equal(t, 1.1, savedConfig["uter_sale_multiplier"])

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
	require.Equal(t, "OFFICIAL_PRICE", getResp.Data.Config["base_price_kind"])
	getDimensionValues, ok := getResp.Data.Config["dimension_values"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, 0.42, getDimensionValues["input"])
	require.Equal(t, 0.73, getDimensionValues["output"])
	require.Equal(t, 0.6, getResp.Data.Config["upstream_group_ratio"])
	require.Equal(t, 1.2, getResp.Data.Config["user_group_ratio"])
	require.Equal(t, 0.8, getResp.Data.Config["account_discount_ratio"])
	require.Equal(t, 1.1, getResp.Data.Config["uter_sale_multiplier"])
	selected, ok := getResp.Data.Config["selected_models"].([]any)
	require.True(t, ok)
	require.Len(t, selected, 2)
}

// A new save without an explicit base declaration must fail closed. Historical
// rows may lack the field, but the dedicated save endpoint must never infer
// one and write it as if the operator declared it.
func TestSaveBatchPricingConfigRejectsMissingBasePriceKind(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupUterRouteFlowTestDB(t)

	channel := model.Channel{
		Type: 1, Name: "batch-config-missing-kind", Key: "placeholder-key",
		Status: 1, OtherSettings: `{"proxy":"keep-me"}`,
	}
	require.NoError(t, model.DB.Create(&channel).Error)
	idStr := strconv.Itoa(channel.Id)
	payload := map[string]any{
		"basis": "official", "mode": "multiply", "value": "0.6",
		"scope": "all", "selected_models": []string{}, "dimensions": []string{},
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Params = gin.Params{{Key: "id", Value: idStr}}
	ctx.Request = httptest.NewRequest(
		http.MethodPut, "/api/channel/"+idStr+"/model_pricing/batch_config", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Set("id", 1)
	ctx.Set("role", int(common.RoleRootUser))

	SaveChannelBatchPricingConfig(ctx)
	var rejected struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &rejected))
	assert.False(t, rejected.Success, rec.Body.String())
	assert.Contains(t, rejected.Message, "base_price_kind")

	var stored model.Channel
	require.NoError(t, model.DB.First(&stored, channel.Id).Error)
	assert.NotContains(t, stored.OtherSettings, batchPricingConfigKey,
		"failed save must not persist an inferred declaration")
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

// The Bailian edit guard parks a channel in CHANNEL_SCOPED_PENDING by rewriting
// its settings block. A create-wizard save carries no settings at all, so that
// rewrite has to start from the stored settings: starting from the empty payload
// cleared the draft marker, which left the carrier draft unpublishable
// ("Only draft channels can be published") and forced a second channel.
func TestUpdateChannelBailianReverifyKeepsDraftMarker(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupUterRouteFlowTestDB(t)

	baseURL := "https://ws-verify.cn-beijing.maas.aliyuncs.com"
	channel := model.Channel{
		Type:    constant.ChannelTypeUterBailian,
		Name:    "bailian-draft-carrier",
		BaseURL: &baseURL,
		Key:     "sk-stored-key",
		Models:  "qwen-max",
		Group:   "default",
		Status:  0,
		OtherSettings: marshalSettingsMap(map[string]any{
			"draft":                               true,
			"draft_idempotency_key":               "idem-bailian",
			"pricing_mode":                        "CHANNEL_SCOPED_PENDING",
			"upstream_model_update_check_enabled": true,
			batchPricingConfigKey: map[string]any{
				"basis": "official",
				"mode":  "multiply",
				"value": "0.8",
			},
		}),
	}
	require.NoError(t, model.DB.Create(&channel).Error)

	body, err := json.Marshal(map[string]any{
		"id":       channel.Id,
		"name":     "优特-百炼",
		"type":     constant.ChannelTypeUterBailian,
		"base_url": baseURL,
		"models":   "qwen-max",
		"group":    "default",
		"key":      "sk-rotated-key",
	})
	require.NoError(t, err)

	recorder := putUpdateChannel(t, 1, common.RoleRootUser, string(body))
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var stored model.Channel
	require.NoError(t, model.DB.First(&stored, channel.Id).Error)
	var settings map[string]any
	require.NoError(t, json.Unmarshal([]byte(stored.OtherSettings), &settings))
	require.Equal(t, true, settings["draft"], "Bailian re-verify must not clear the draft marker")
	require.Equal(t, "idem-bailian", settings["draft_idempotency_key"])
	require.Equal(t, true, settings["upstream_model_update_check_enabled"])
	require.Equal(t, "CHANNEL_SCOPED_PENDING", settings["pricing_mode"])
	require.NotNil(t, settings[batchPricingConfigKey], "saved batch rule must survive")

	publishRec := httptest.NewRecorder()
	publishCtx, _ := gin.CreateTestContext(publishRec)
	publishID := strconv.Itoa(stored.Id)
	publishCtx.Params = gin.Params{{Key: "id", Value: publishID}}
	publishCtx.Request = httptest.NewRequest(
		http.MethodPost, "/api/channel/draft/"+publishID+"/publish", bytes.NewReader([]byte(`{}`)))
	PublishChannelDraft(publishCtx)
	require.NotContains(t, publishRec.Body.String(), "Only draft channels can be published",
		"draft marker must survive the Bailian re-verify write")
}

// Publishing rewrites the settings column to clear the draft marker and promote
// the pricing mode. It must not rebuild the whole column from the settings DTO,
// because the saved batch-pricing rule is not a DTO field: recreating it by hand
// after every publish was the old behaviour.
func TestPublishChannelDraftKeepsBatchPricingConfig(t *testing.T) {
	setupModelListControllerTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.ChannelModelPricing{}))

	createRec := httptest.NewRecorder()
	createCtx, _ := gin.CreateTestContext(createRec)
	createCtx.Request = httptest.NewRequest(
		http.MethodPost, "/api/channel/draft",
		bytes.NewReader([]byte(`{"type":1,"name":"rule carrier","base_url":"https://example.com","key":"sk-test","models":"priced-a"}`)))
	createCtx.Request.Header.Set("Content-Type", "application/json")
	CreateChannelDraft(createCtx)
	require.Equal(t, http.StatusOK, createRec.Code, createRec.Body.String())

	var created struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(createRec.Body.Bytes(), &created))
	require.Positive(t, created.Data.ID)

	row := billableDraftPricingRow(t, "priced-a")
	row.ChannelId = created.Data.ID
	require.NoError(t, model.DB.Create(&row).Error)

	id := strconv.Itoa(created.Data.ID)
	saveRec := httptest.NewRecorder()
	saveCtx, _ := gin.CreateTestContext(saveRec)
	saveCtx.Params = gin.Params{{Key: "id", Value: id}}
	saveCtx.Request = httptest.NewRequest(
		http.MethodPut, "/api/channel/"+id+"/model_pricing/batch_config",
		bytes.NewReader([]byte(`{"basis":"official","base_price_kind":"OFFICIAL_PRICE","mode":"multiply","value":"0.8","scope":"all"}`)))
	saveCtx.Request.Header.Set("Content-Type", "application/json")
	saveCtx.Set("id", 1)
	saveCtx.Set("role", int(common.RoleRootUser))
	SaveChannelBatchPricingConfig(saveCtx)
	require.Equal(t, http.StatusOK, saveRec.Code, saveRec.Body.String())

	publishRec := httptest.NewRecorder()
	publishCtx, _ := gin.CreateTestContext(publishRec)
	publishCtx.Params = gin.Params{{Key: "id", Value: id}}
	publishCtx.Request = httptest.NewRequest(
		http.MethodPost, "/api/channel/draft/"+id+"/publish", bytes.NewReader([]byte(`{}`)))
	PublishChannelDraft(publishCtx)
	require.Equal(t, http.StatusOK, publishRec.Code, publishRec.Body.String())
	var payload struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(publishRec.Body.Bytes(), &payload))
	require.True(t, payload.Success, payload.Message)

	channel, err := model.GetChannelById(created.Data.ID, true)
	require.NoError(t, err)
	require.NotNil(t, channel)
	var settings map[string]any
	require.NoError(t, json.Unmarshal([]byte(channel.OtherSettings), &settings))
	assert.NotContains(t, settings, "draft", "publish must clear the draft marker")
	assert.Equal(t, "CHANNEL_SCOPED_ACTIVE", settings["pricing_mode"])
	savedConfig, ok := settings[batchPricingConfigKey].(map[string]any)
	require.True(t, ok, "the saved batch rule must survive publishing")
	assert.Equal(t, "0.8", savedConfig["value"])
}

func runUterAPIBatchPricingRequest(
	t *testing.T,
	channelID int,
	dryRun bool,
	expectedRuleHash string,
	versions map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()
	payload := map[string]any{
		"basis":            "channel",
		"base_price_kind":  "UPSTREAM_QUOTE",
		"mode":             "multiply",
		"value":            0.2,
		"dry_run":          dryRun,
		"overwrite_manual": true,
		"protection_mode":  "partial",
	}
	if expectedRuleHash != "" {
		payload["expected_rule_hash"] = expectedRuleHash
	}
	if len(versions) > 0 {
		payload["versions"] = versions
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)
	id := strconv.Itoa(channelID)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Params = gin.Params{{Key: "id", Value: id}}
	ctx.Request = httptest.NewRequest(
		http.MethodPost, "/api/channel/"+id+"/model_pricing/batch", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Set("id", 1)
	ctx.Set("role", int(common.RoleRootUser))
	BatchChannelModelPricing(ctx)
	return recorder
}

// A channel created with an unbillable price stays PENDING by design. Once the
// operator repairs its sale prices with the batch rule, the same boundary must
// re-check the billable gate and activate it; otherwise the channel remains a
// permanently disabled ghost even though every price row is now valid.
func TestBatchPricingActivatesRepairedPendingUterAPIChannel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupUterAPIRecipeDB(t)
	newUterAPISlotServer(t)

	created := runUterAPICreate(t, `{"slots":[{"name":"batch-activate","group":"Claude-max","keys":["claude-key"]}],"group":"default","models":"claude-a"}`)
	require.Contains(t, created.Body.String(), `"created":1`)

	all, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	var channel *model.Channel
	for _, candidate := range all {
		if candidate.Name == "batch-activate" {
			channel = candidate
			break
		}
	}
	require.NotNil(t, channel)

	settings := parseSettingsMap(channel.OtherSettings)
	settings["pricing_mode"] = "CHANNEL_SCOPED_PENDING"
	require.NoError(t, model.DB.Model(&model.Channel{}).Where("id = ?", channel.Id).Updates(map[string]any{
		"status":   0,
		"settings": marshalSettingsMap(settings),
	}).Error)
	require.NoError(t, model.DB.Model(&model.ChannelModelPricing{}).
		Where("channel_id = ? AND model_name = ?", channel.Id, "claude-a").
		Update("internal_pricing", "").Error)

	preview := runUterAPIBatchPricingRequest(t, channel.Id, true, "", nil)
	require.Equal(t, http.StatusOK, preview.Code, preview.Body.String())
	var previewPayload struct {
		Success bool `json:"success"`
		Data    struct {
			RuleHash string            `json:"rule_hash"`
			Versions map[string]string `json:"versions"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(preview.Body.Bytes(), &previewPayload))
	require.True(t, previewPayload.Success, preview.Body.String())
	require.NotEmpty(t, previewPayload.Data.RuleHash)

	applied := runUterAPIBatchPricingRequest(t, channel.Id, false, previewPayload.Data.RuleHash, previewPayload.Data.Versions)
	require.Equal(t, http.StatusOK, applied.Code, applied.Body.String())
	var appliedPayload struct {
		Success bool `json:"success"`
		Data    struct {
			Activated       bool   `json:"activated"`
			ActivationError string `json:"activation_error"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(applied.Body.Bytes(), &appliedPayload))
	require.True(t, appliedPayload.Success, applied.Body.String())
	require.True(t, appliedPayload.Data.Activated,
		"a repaired pending channel must be activated by the batch pricing boundary: %s", applied.Body.String())
	require.Empty(t, appliedPayload.Data.ActivationError)

	after, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	require.Equal(t, common.ChannelStatusEnabled, after.Status)
	assert.Equal(t, "CHANNEL_SCOPED_ACTIVE", after.GetOtherSettings().PricingMode)

	row, err := model.GetChannelModelPricingFor(model.ChannelPricingIdentity{ChannelId: channel.Id, ModelName: "claude-a"})
	require.NoError(t, err)
	assert.NotEmpty(t, row.InternalPricing, "batch pricing must leave a billable sale price behind")

	var abilities []model.Ability
	require.NoError(t, model.DB.Where("channel_id = ?", channel.Id).Find(&abilities).Error)
	require.NotEmpty(t, abilities)
	for _, ability := range abilities {
		assert.True(t, ability.Enabled, "activation must enable the abilities rebuilt from the served models")
	}
}

// The batch endpoint is not a general "enable any channel" switch. It only
// promotes a Uter-API create-wizard carrier that is still PENDING, and it never
// overrides a draft, an already active channel, an operator-disabled channel
// or a different provider's pricing mode.
func TestBatchPricingActivationGuardSkipsNonRepairTargets(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupUterRouteFlowTestDB(t)

	baseURL := "https://uter.api.example/v1"
	tests := []struct {
		name        string
		channelType int
		status      int
		settings    map[string]any
		wantStatus  int
		wantMode    string
	}{
		{
			name:        "draft carrier",
			channelType: constant.ChannelTypeUterAPI,
			status:      0,
			settings:    map[string]any{"draft": true, "pricing_mode": "CHANNEL_SCOPED_PENDING"},
			wantStatus:  0,
			wantMode:    "CHANNEL_SCOPED_PENDING",
		},
		{
			name:        "already active",
			channelType: constant.ChannelTypeUterAPI,
			status:      common.ChannelStatusEnabled,
			settings:    map[string]any{"pricing_mode": "CHANNEL_SCOPED_ACTIVE"},
			wantStatus:  common.ChannelStatusEnabled,
			wantMode:    "CHANNEL_SCOPED_ACTIVE",
		},
		{
			name:        "operator disabled",
			channelType: constant.ChannelTypeUterAPI,
			status:      3,
			settings:    map[string]any{"pricing_mode": "CHANNEL_SCOPED_PENDING"},
			wantStatus:  3,
			wantMode:    "CHANNEL_SCOPED_PENDING",
		},
		{
			name:        "other provider",
			channelType: 1,
			status:      0,
			settings:    map[string]any{"pricing_mode": "CHANNEL_SCOPED_PENDING"},
			wantStatus:  0,
			wantMode:    "CHANNEL_SCOPED_PENDING",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			channel := model.Channel{
				Type:          tt.channelType,
				Name:          "activation-guard-" + tt.name,
				BaseURL:       &baseURL,
				Key:           "placeholder-key",
				Models:        "model-a",
				Group:         "default",
				Status:        tt.status,
				OtherSettings: marshalSettingsMap(tt.settings),
			}
			require.NoError(t, model.DB.Create(&channel).Error)
			require.NoError(t, model.DB.Model(&model.Channel{}).Where("id = ?", channel.Id).
				Update("status", tt.status).Error)

			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/1/model_pricing/batch", nil)
			activated, err := maybeActivatePendingUterAPIAfterBatchPricing(ctx, channel.Id)
			require.NoError(t, err)
			require.False(t, activated)

			var stored model.Channel
			require.NoError(t, model.DB.First(&stored, channel.Id).Error)
			assert.Equal(t, tt.wantStatus, stored.Status)
			assert.Equal(t, tt.wantMode, stored.GetOtherSettings().PricingMode)
		})
	}
}
