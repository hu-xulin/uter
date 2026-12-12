package controller

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/i18n"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
)

func newAdvancedCustomModelListChannel(baseURL string, key string, upstreamPath string, auth *dto.AdvancedCustomRouteAuth) *model.Channel {
	config := &dto.AdvancedCustomConfig{
		Routes: []dto.AdvancedCustomRoute{
			{
				IncomingPath: dto.AdvancedCustomModelListPath,
				UpstreamPath: upstreamPath,
				Converter:    "none",
				Auth:         auth,
			},
		},
	}
	channel := &model.Channel{
		Type:    constant.ChannelTypeAdvancedCustom,
		Key:     key,
		BaseURL: &baseURL,
	}
	channel.SetOtherSettings(dto.ChannelOtherSettings{AdvancedCustom: config})
	return channel
}

func TestRequireAuthoritativeUpstreamModelIDsRejectsEmptyCatalog(t *testing.T) {
	for _, models := range [][]string{nil, {}, {"", "  "}} {
		got, err := requireAuthoritativeUpstreamModelIDs(models)
		require.ErrorContains(t, err, "refusing model removals")
		require.Nil(t, got)
	}

	got, err := requireAuthoritativeUpstreamModelIDs([]string{" model-a ", "model-a", "model-b"})
	require.NoError(t, err)
	require.Equal(t, []string{"model-a", "model-b"}, got)
}

func TestParseOpenAIModelIDsStrictResponseContract(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		want      []string
		wantError string
	}{
		{name: "malformed JSON", body: `{"data":`, wantError: "invalid OpenAI Models response"},
		{name: "missing data", body: `{"object":"list"}`, wantError: "data is required"},
		{name: "null data", body: `{"data":null}`, wantError: "data is required"},
		{name: "empty data", body: `{"data":[]}`, wantError: "no valid model IDs"},
		{name: "all IDs empty", body: `{"data":[{"id":""},{"id":"   "}]}`, wantError: "no valid model IDs"},
		{
			name: "filters empty IDs and normalizes valid IDs",
			body: `{"data":[{"id":" gpt-4.1 "},{"id":""},{"id":"gpt-4.1"},{"id":"o3"}]}`,
			want: []string{"gpt-4.1", "o3"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			models, err := parseOpenAIModelIDs([]byte(test.body))
			if test.wantError != "" {
				require.ErrorContains(t, err, test.wantError)
				require.Nil(t, models)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, models)
		})
	}
}

func TestFetchAdvancedCustomModelsAppliesHeaderOverrideAfterRouteAuth(t *testing.T) {
	type receivedRequest struct {
		Headers http.Header
		Host    string
	}
	received := make(chan receivedRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- receivedRequest{Headers: r.Header.Clone(), Host: r.Host}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4.1"}]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "secret-key", "/provider/models", &dto.AdvancedCustomRouteAuth{
		Type:  dto.AdvancedCustomAuthTypeHeader,
		Name:  "X-Route-Key",
		Value: "route-{api_key}",
	})
	headerOverride := `{
		"X-Route-Key":"global-{api_key}",
		"X-Static":"static-value",
		"X-Client":"{client_header:X-Client}",
		"Host":"models.example.test",
		"*":""
	}`
	channel.HeaderOverride = &headerOverride

	models, err := fetchChannelUpstreamModelIDs(channel)
	require.NoError(t, err)
	require.Equal(t, []string{"gpt-4.1"}, models)

	request := <-received
	require.Equal(t, "global-secret-key", request.Headers.Get("X-Route-Key"))
	require.Equal(t, "static-value", request.Headers.Get("X-Static"))
	require.Empty(t, request.Headers.Get("X-Client"))
	require.Equal(t, "models.example.test", request.Host)
}

func TestFetchAdvancedCustomModelsUsesEnabledSavedMultiKey(t *testing.T) {
	authorization := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization <- r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4.1-mini"}]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "disabled-key\nenabled-key", "/v1/models", nil)
	channel.ChannelInfo = model.ChannelInfo{
		IsMultiKey: true,
		MultiKeyStatusList: map[int]int{
			0: common.ChannelStatusManuallyDisabled,
			1: common.ChannelStatusEnabled,
		},
	}

	models, err := fetchChannelUpstreamModelIDs(channel)
	require.NoError(t, err)
	require.Equal(t, []string{"gpt-4.1-mini"}, models)
	require.Equal(t, "Bearer enabled-key", <-authorization)
}

func TestFetchAdvancedCustomModelsRejectsNonOKResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"data":[{"id":"must-not-be-used"}]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "secret-key", "/v1/models", nil)
	models, err := fetchChannelUpstreamModelIDs(channel)
	require.ErrorContains(t, err, "status code: 502")
	require.Nil(t, models)
}

func TestFetchAdvancedCustomModelsRedactsQueryKeyFromTransportErrors(t *testing.T) {
	const secret = "secret key/+"
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	baseURL := server.URL
	server.Close()

	channel := newAdvancedCustomModelListChannel(baseURL, secret, "/v1/models", &dto.AdvancedCustomRouteAuth{
		Type:  dto.AdvancedCustomAuthTypeQuery,
		Name:  "custom-token",
		Value: "prefix-{api_key}",
	})

	_, err := fetchChannelUpstreamModelIDs(channel)
	require.Error(t, err)
	require.NotContains(t, err.Error(), secret)
	require.NotContains(t, err.Error(), "custom-token")
	require.NotContains(t, err.Error(), "prefix-")

	direct := sanitizeFetchModelsError(&url.Error{
		Op:  http.MethodGet,
		URL: baseURL + "/v1/models?custom-token=prefix-" + url.QueryEscape(secret),
		Err: errors.New("connection refused"),
	}, secret)
	require.EqualError(t, direct, "connection refused")

	queryValue := "prefix-placeholder"
	queryError := sanitizeAdvancedCustomRequestError(
		errors.New("dial "+queryValue+": connection refused"),
		secret,
		baseURL+"/v1/models?custom-token="+queryValue,
	)
	require.NotContains(t, queryError.Error(), queryValue)
	require.EqualError(t, queryError, "dial [REDACTED]: connection refused")
}

func TestFetchOrdinaryOpenAIModelsKeepsExistingEmptyDataBehavior(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"object":"list"}`))
	}))
	defer server.Close()

	baseURL := server.URL
	channel := &model.Channel{
		Type:    constant.ChannelTypeOpenAI,
		Key:     "ordinary-key",
		BaseURL: &baseURL,
	}
	models, err := fetchChannelUpstreamModelIDs(channel)
	require.NoError(t, err)
	require.Empty(t, models)
}

func TestFetchUterRouteModelsUsesPricingCatalogNotRawModelList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/pricing":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"pricing_version":"t1","data":[
				{"model_name":"shown-model","vendor_id":1,"quota_type":0,"model_ratio":2.5,"completion_ratio":5},
				{"model_name":"hidden-model","vendor_id":0,"quota_type":0,"model_ratio":1}
			],"vendors":[{"id":1,"name":"OpenAI"}],"group_ratio":{"default":1},"usable_group":{"default":""}}`))
		default:
			// The raw model list leaks the hidden entry; the catalogue branch
			// must win so it never reaches the selection step.
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"shown-model"},{"id":"hidden-model"}]}`))
		}
	}))
	defer server.Close()

	baseURL := server.URL
	channel := &model.Channel{
		Type:    constant.ChannelTypeUterRoute,
		Key:     "route-key",
		BaseURL: &baseURL,
	}
	models, err := fetchChannelUpstreamModelIDs(channel)
	require.NoError(t, err)
	require.Equal(t, []string{"shown-model"}, models)
}

func TestFetchModelsAdvancedCustomCreatePreview(t *testing.T) {
	receivedAuthorization := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAuthorization <- r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"data":[{"id":"preview-model"}]}`))
	}))
	defer server.Close()

	config := dto.AdvancedCustomConfig{Routes: []dto.AdvancedCustomRoute{{
		IncomingPath: dto.AdvancedCustomModelListPath,
		UpstreamPath: "/preview/models",
		Converter:    "none",
	}}}
	configBytes, err := common.Marshal(config)
	require.NoError(t, err)
	rawConfig := string(configBytes)
	baseURL := server.URL
	emptyProxy := ""
	req := fetchModelsRequest{
		BaseURL:        &baseURL,
		Type:           constant.ChannelTypeAdvancedCustom,
		Key:            "create-preview-key",
		AdvancedCustom: &rawConfig,
		Proxy:          &emptyProxy,
	}
	body, err := common.Marshal(req)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/fetch_models", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	FetchModels(ctx)

	var response struct {
		Success bool     `json:"success"`
		Message string   `json:"message"`
		Data    []string `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success, response.Message)
	require.Equal(t, []string{"preview-model"}, response.Data)
	require.Equal(t, "Bearer create-preview-key", <-receivedAuthorization)
}

func TestFetchModelsAdvancedCustomEditPreviewUsesSavedKeyAndExplicitClears(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	receivedHeaders := make(chan http.Header, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedHeaders <- r.Header.Clone()
		_, _ = w.Write([]byte(`{"data":[{"id":"edited-preview-model"}]}`))
	}))
	defer server.Close()

	savedChannel := newAdvancedCustomModelListChannel("http://127.0.0.1:1", "disabled-saved-key\nenabled-saved-key", "/saved/models", nil)
	savedChannel.Name = "saved advanced channel"
	savedChannel.Models = "old-model"
	savedChannel.ChannelInfo = model.ChannelInfo{
		IsMultiKey: true,
		MultiKeyStatusList: map[int]int{
			0: common.ChannelStatusManuallyDisabled,
			1: common.ChannelStatusEnabled,
		},
	}
	savedHeaderOverride := `{"X-Saved":"must-not-be-sent"}`
	savedChannel.HeaderOverride = &savedHeaderOverride
	savedChannel.SetSetting(dto.ChannelSettings{Proxy: "http://127.0.0.1:1"})
	require.NoError(t, db.Create(savedChannel).Error)

	preserved, err := buildAdvancedCustomModelPreviewChannel(fetchModelsRequest{ChannelID: savedChannel.Id})
	require.NoError(t, err)
	require.Equal(t, "http://127.0.0.1:1", preserved.GetBaseURL())
	require.Equal(t, savedHeaderOverride, *preserved.HeaderOverride)
	require.Equal(t, "http://127.0.0.1:1", preserved.GetSetting().Proxy)

	previewConfig := dto.AdvancedCustomConfig{Routes: []dto.AdvancedCustomRoute{{
		IncomingPath: dto.AdvancedCustomModelListPath,
		UpstreamPath: "/edited/models",
		Converter:    "none",
	}}}
	configBytes, err := common.Marshal(previewConfig)
	require.NoError(t, err)
	rawConfig := string(configBytes)
	baseURL := server.URL
	explicitEmpty := ""
	req := fetchModelsRequest{
		ChannelID:      savedChannel.Id,
		BaseURL:        &baseURL,
		Type:           constant.ChannelTypeAdvancedCustom,
		Key:            "request-key-must-be-ignored",
		AdvancedCustom: &rawConfig,
		HeaderOverride: &explicitEmpty,
		Proxy:          &explicitEmpty,
	}
	cleared, err := buildAdvancedCustomModelPreviewChannel(fetchModelsRequest{
		ChannelID:      savedChannel.Id,
		BaseURL:        &explicitEmpty,
		AdvancedCustom: &rawConfig,
		HeaderOverride: &explicitEmpty,
		Proxy:          &explicitEmpty,
	})
	require.NoError(t, err)
	require.NotNil(t, cleared.BaseURL)
	require.Empty(t, *cleared.BaseURL)
	require.NotNil(t, cleared.HeaderOverride)
	require.Empty(t, *cleared.HeaderOverride)
	require.Empty(t, cleared.GetSetting().Proxy)

	body, err := common.Marshal(req)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/fetch_models", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	FetchModels(ctx)

	var response struct {
		Success bool     `json:"success"`
		Message string   `json:"message"`
		Data    []string `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success, response.Message)
	require.Equal(t, []string{"edited-preview-model"}, response.Data)
	require.NotContains(t, recorder.Body.String(), "enabled-saved-key")
	require.NotContains(t, recorder.Body.String(), "request-key-must-be-ignored")

	headers := <-receivedHeaders
	require.Equal(t, "Bearer enabled-saved-key", headers.Get("Authorization"))
	require.Empty(t, headers.Get("X-Saved"))
}

func TestFailedAdvancedCustomDetectionDoesNotStageFullRemoval(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "secret-key", "/v1/models", nil)
	channel.Name = "empty discovery response"
	channel.Models = "gpt-4.1,o3"
	settings := channel.GetOtherSettings()
	settings.UpstreamModelUpdateCheckEnabled = true
	settings.UpstreamModelUpdateAutoSyncEnabled = true
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(channel).Error)

	modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdates(channel, &settings, true, true)
	require.ErrorContains(t, err, "no valid model IDs")
	require.False(t, modelsChanged)
	require.Zero(t, autoAdded)
	require.Empty(t, settings.UpstreamModelUpdateLastDetectedModels)
	require.Empty(t, settings.UpstreamModelUpdateLastRemovedModels)

	reloaded, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	persistedSettings := reloaded.GetOtherSettings()
	require.Empty(t, persistedSettings.UpstreamModelUpdateLastDetectedModels)
	require.Empty(t, persistedSettings.UpstreamModelUpdateLastRemovedModels)
	require.Equal(t, "gpt-4.1,o3", reloaded.Models)
}

// 分组绑定渠道的自动更新只能采纳该家族的模型：上游偶发返回整账号目录时，
// GPT 模型不能进入 Claude 渠道。
func TestGroupBoundChannelIgnoresOutOfFamilyUpstreamModels(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"claude-a"},{"id":"claude-b"},{"id":"gpt-x"}]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "secret-key", "/v1/models", nil)
	channel.Name = "group bound channel"
	channel.Models = "claude-a"
	settings := channel.GetOtherSettings()
	settings.UpstreamModelUpdateCheckEnabled = true
	settings.UpstreamModelUpdateAutoSyncEnabled = true
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(channel).Error)

	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })
	common.OptionMap[service.GenericUpstreamBillingGroupKey] = fmt.Sprintf(`{"%d":"Claude-max"}`, channel.Id)

	modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdates(channel, &settings, true, true)
	require.NoError(t, err)
	// Even an in-family discovery is only staged for the operator: auto-sync
	// never expands the manually selected model list.
	require.False(t, modelsChanged)
	require.Zero(t, autoAdded)
	require.Contains(t, settings.UpstreamModelUpdateLastDetectedModels, "claude-b")
	require.NotContains(t, settings.UpstreamModelUpdateLastDetectedModels, "gpt-x")

	reloaded, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	require.Equal(t, "claude-a", reloaded.Models)
}

func TestFetchModelsUsesSharedChannelFetchBehavior(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "first-key" {
			t.Errorf("unexpected x-api-key header: %s", r.Header.Get("x-api-key"))
		}
		if r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected Authorization header: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":" claude-sonnet "},{"id":"claude-sonnet"}]}`))
	}))
	t.Cleanup(server.Close)

	body, err := common.Marshal(map[string]any{
		"base_url": server.URL,
		"type":     constant.ChannelTypeAnthropic,
		"key":      "first-key\nsecond-key",
	})
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/fetch_models", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	FetchModels(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.JSONEq(t, `{"success":true,"message":"","data":["claude-sonnet"]}`, recorder.Body.String())
}

func TestFetchNewAPIModelsUsesOpenAIContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/models", r.URL.Path)
		assert.Equal(t, "Bearer new-api-key", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"data":[{"id":"gpt-5"},{"id":" gpt-5-mini "}]}`))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	baseURL := server.URL
	channel := &model.Channel{
		Type:    constant.ChannelTypeNewAPI,
		Key:     "new-api-key",
		BaseURL: &baseURL,
	}

	models, err := fetchChannelUpstreamModelIDs(channel)

	require.NoError(t, err)
	require.Equal(t, []string{"gpt-5", "gpt-5-mini"}, models)
}

func TestNormalizeModelNames(t *testing.T) {
	result := normalizeModelNames([]string{
		" gpt-4o ",
		"",
		"gpt-4o",
		"gpt-4.1",
		"   ",
	})

	require.Equal(t, []string{"gpt-4o", "gpt-4.1"}, result)
}

func TestMergeModelNames(t *testing.T) {
	result := mergeModelNames(
		[]string{"gpt-4o", "gpt-4.1"},
		[]string{"gpt-4.1", " gpt-4.1-mini ", "gpt-4o"},
	)

	require.Equal(t, []string{"gpt-4o", "gpt-4.1", "gpt-4.1-mini"}, result)
}

func TestSubtractModelNames(t *testing.T) {
	result := subtractModelNames(
		[]string{"gpt-4o", "gpt-4.1", "gpt-4.1-mini"},
		[]string{"gpt-4.1", "not-exists"},
	)

	require.Equal(t, []string{"gpt-4o", "gpt-4.1-mini"}, result)
}

func TestIntersectModelNames(t *testing.T) {
	result := intersectModelNames(
		[]string{"gpt-4o", "gpt-4.1", "gpt-4.1", "not-exists"},
		[]string{"gpt-4.1", "gpt-4o-mini", "gpt-4o"},
	)

	require.Equal(t, []string{"gpt-4o", "gpt-4.1"}, result)
}

func TestApplySelectedModelChanges(t *testing.T) {
	t.Run("add and remove together", func(t *testing.T) {
		result := applySelectedModelChanges(
			[]string{"gpt-4o", "gpt-4.1", "claude-3"},
			[]string{"gpt-4.1-mini"},
			[]string{"claude-3"},
		)

		require.Equal(t, []string{"gpt-4o", "gpt-4.1", "gpt-4.1-mini"}, result)
	})

	t.Run("add wins when conflict with remove", func(t *testing.T) {
		result := applySelectedModelChanges(
			[]string{"gpt-4o"},
			[]string{"gpt-4.1"},
			[]string{"gpt-4.1"},
		)

		require.Equal(t, []string{"gpt-4o", "gpt-4.1"}, result)
	})
}

func TestCollectPendingApplyUpstreamModelChanges(t *testing.T) {
	settings := dto.ChannelOtherSettings{
		UpstreamModelUpdateLastDetectedModels: []string{" gpt-4o ", "gpt-4o", "gpt-4.1"},
		UpstreamModelUpdateLastRemovedModels:  []string{" old-model ", "", "old-model"},
	}

	pendingAddModels, pendingRemoveModels := collectPendingApplyUpstreamModelChanges(settings)

	require.Equal(t, []string{"gpt-4o", "gpt-4.1"}, pendingAddModels)
	require.Equal(t, []string{"old-model"}, pendingRemoveModels)
}

func TestNormalizeChannelModelMapping(t *testing.T) {
	modelMapping := `{
		" alias-model ": " upstream-model ",
		"": "invalid",
		"invalid-target": ""
	}`
	channel := &model.Channel{
		ModelMapping: &modelMapping,
	}

	result := normalizeChannelModelMapping(channel)
	require.Equal(t, map[string]string{
		"alias-model": "upstream-model",
	}, result)
}

func TestCollectPendingUpstreamModelChangesFromModels_WithModelMapping(t *testing.T) {
	pendingAddModels, pendingRemoveModels := collectPendingUpstreamModelChangesFromModels(
		[]string{"alias-model", "gpt-4o", "stale-model"},
		[]string{"gpt-4o", "gpt-4.1", "mapped-target"},
		[]string{"gpt-4.1"},
		map[string]string{
			"alias-model": "mapped-target",
		},
	)

	require.Equal(t, []string{}, pendingAddModels)
	require.Equal(t, []string{"stale-model"}, pendingRemoveModels)
}

func TestCollectPendingUpstreamModelChangesFromModels_WithIgnoredRegexPatterns(t *testing.T) {
	pendingAddModels, pendingRemoveModels := collectPendingUpstreamModelChangesFromModels(
		[]string{"gpt-4o"},
		[]string{"gpt-4o", "claude-3-5-sonnet", "sora-video", "gpt-4.1"},
		[]string{"regex:^sora-.*$", "gpt-4.1"},
		nil,
	)

	require.Equal(t, []string{"claude-3-5-sonnet"}, pendingAddModels)
	require.Equal(t, []string{}, pendingRemoveModels)
}

func TestBuildUpstreamModelUpdateTaskNotificationContent_OmitOverflowDetails(t *testing.T) {
	channelSummaries := make([]upstreamModelUpdateChannelSummary, 0, 12)
	for i := range 12 {
		channelSummaries = append(channelSummaries, upstreamModelUpdateChannelSummary{
			ChannelName: "channel-" + string(rune('A'+i)),
			AddCount:    i + 1,
			RemoveCount: i,
		})
	}

	require.NoError(t, i18n.Init())
	content := buildUpstreamModelUpdateTaskNotificationContent(
		i18n.LangEn,
		24,
		12,
		56,
		21,
		9,
		[]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
		channelSummaries,
		[]string{
			"gpt-4.1", "gpt-4.1-mini", "o3", "o4-mini", "gemini-2.5-pro", "claude-3.7-sonnet",
			"qwen-max", "deepseek-r1", "llama-3.3-70b", "mistral-large", "command-r-plus", "doubao-pro-32k",
			"hunyuan-large",
		},
		[]string{
			"gpt-3.5-turbo", "claude-2.1", "gemini-1.5-pro", "mixtral-8x7b", "qwen-plus", "glm-4",
			"yi-large", "moonshot-v1", "doubao-lite",
		},
	)

	require.Contains(t, content, i18n.Translate(i18n.LangEn, i18n.MsgChannelUpstreamUpdateMoreChannels, map[string]any{"Count": 4}))
	require.Contains(t, content, i18n.Translate(i18n.LangEn, i18n.MsgChannelUpstreamUpdateMoreOmitted, map[string]any{"Count": 1}))
	require.Contains(t, content, i18n.Translate(i18n.LangEn, i18n.MsgChannelUpstreamUpdateFailedChannels, map[string]any{
		"Shown": 10,
		"Total": 12,
		"Ids":   "1, 2, 3, 4, 5, 6, 7, 8, 9, 10",
	}))
	require.Contains(t, content, i18n.Translate(i18n.LangEn, i18n.MsgChannelUpstreamUpdateMoreOmitted, map[string]any{"Count": 2}))
}

func TestShouldSendUpstreamModelUpdateNotification(t *testing.T) {
	channelUpstreamModelUpdateNotifyState.Lock()
	channelUpstreamModelUpdateNotifyState.lastNotifiedAt = 0
	channelUpstreamModelUpdateNotifyState.lastChangedChannels = 0
	channelUpstreamModelUpdateNotifyState.lastFailedChannels = 0
	channelUpstreamModelUpdateNotifyState.Unlock()

	baseTime := int64(2000000)

	require.True(t, shouldSendUpstreamModelUpdateNotification(baseTime, 6, 0))
	require.False(t, shouldSendUpstreamModelUpdateNotification(baseTime+3600, 6, 0))
	require.True(t, shouldSendUpstreamModelUpdateNotification(baseTime+3600, 7, 0))
	require.False(t, shouldSendUpstreamModelUpdateNotification(baseTime+7200, 7, 0))
	require.True(t, shouldSendUpstreamModelUpdateNotification(baseTime+8000, 0, 3))
	require.False(t, shouldSendUpstreamModelUpdateNotification(baseTime+9000, 0, 3))
	require.True(t, shouldSendUpstreamModelUpdateNotification(baseTime+10000, 0, 4))
	require.True(t, shouldSendUpstreamModelUpdateNotification(baseTime+90000, 7, 0))
	require.True(t, shouldSendUpstreamModelUpdateNotification(baseTime+90001, 0, 0))
}

func TestDetectAllChannelUpstreamModelUpdatesRejectsExistingActiveTask(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.SystemTask{}, &model.SystemTaskLock{}))

	existing, err := model.CreateSystemTask(model.SystemTaskTypeModelUpdate, nil, nil)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/upstream-models/detect-all", nil)

	DetectAllChannelUpstreamModelUpdates(ctx)

	require.Equal(t, http.StatusConflict, recorder.Code)
	require.Contains(t, recorder.Body.String(), existing.TaskID)
	require.Contains(t, recorder.Body.String(), "A model update task is already running or queued")
}

func TestFetchUterAPIModelsIgnoresStaleFormBaseURL(t *testing.T) {
	requests := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
		require.Equal(t, "Bearer sk-uter", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"claude-sonnet"},{"id":"gpt-5"}]}`))
	}))
	defer server.Close()

	previous := uterapiBaseURLForTest
	uterapiBaseURLForTest = server.URL
	t.Cleanup(func() { uterapiBaseURLForTest = previous })

	staleBase := "https://api.uter.ai"
	channel := &model.Channel{
		Type:    constant.ChannelTypeUterAPI,
		Key:     "sk-uter",
		BaseURL: &staleBase,
	}

	models, err := fetchChannelUpstreamModelIDs(channel)
	require.NoError(t, err)
	require.Equal(t, []string{"claude-sonnet", "gpt-5"}, models)
	require.Equal(t, "/v1/models", <-requests)
}

func TestFetchModelsUterAPIUsesConfiguredUpstreamWhenFormBaseURLIsEmpty(t *testing.T) {
	requests := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
		require.Equal(t, "Bearer sk-uter", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"claude-sonnet"},{"id":"gpt-5"}]}`))
	}))
	t.Cleanup(server.Close)

	previous := uterapiBaseURLForTest
	uterapiBaseURLForTest = server.URL
	t.Cleanup(func() { uterapiBaseURLForTest = previous })

	emptyBase := ""
	body, err := common.Marshal(fetchModelsRequest{
		BaseURL: &emptyBase,
		Type:    constant.ChannelTypeUterAPI,
		Key:     "sk-uter",
	})
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/fetch_models", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	FetchModels(ctx)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.JSONEq(t, `{"success":true,"message":"","data":["claude-sonnet","gpt-5"]}`, recorder.Body.String())
	require.Equal(t, "/v1/models", <-requests)
}

func TestFetchBailianModelsNeverFallsBackToBuiltInCatalogue(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.Create(&model.Model{
		ModelName: "builtin-model-must-not-appear",
		Status:    common.ChannelStatusEnabled,
	}).Error)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	baseURL := server.URL
	channel := &model.Channel{
		Type:    constant.ChannelTypeUterBailian,
		Key:     "bailian-key",
		BaseURL: &baseURL,
	}
	models, err := fetchChannelUpstreamModelIDs(channel)
	require.Error(t, err, "a failed workspace discovery must surface instead of returning the 294-model built-in catalog")
	require.Nil(t, models)
}

func TestFetchBailianModelsUsesWorkspaceCatalogOnly(t *testing.T) {
	allowLocalBailianControllerFixture(t)
	requests := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"output":{"total":2,"models":[{"model":"qwen-plus"},{"model":"qwen-max"}]}}`))
	}))
	defer server.Close()

	baseURL := server.URL
	channel := &model.Channel{
		Type:    constant.ChannelTypeUterBailian,
		Key:     "bailian-key",
		BaseURL: &baseURL,
	}
	models, err := fetchChannelUpstreamModelIDs(channel)
	require.NoError(t, err)
	require.Equal(t, []string{"qwen-max", "qwen-plus"}, models)
	require.Equal(t, "/api/v1/models", <-requests)
}

func TestResolveUterRouteModelFallbackUsesBuiltInCatalogue(t *testing.T) {
	snapshot := &service.UpstreamSnapshot{
		Models: []service.UpstreamModelRecord{
			{UpstreamModelID: "claude-fable-5.1"},
			{UpstreamModelID: "claude-fable-5-1"},
			{UpstreamModelID: "gpt-4o"},
		},
	}
	got, err := resolveUterRouteModelFallback(errors.New("upstream unreachable"), snapshot)
	require.NoError(t, err, "a usable built-in catalogue must suppress the live error")
	require.Equal(t, []string{"claude-fable-5.1", "gpt-4o"}, got)
}

func TestResolveUterRouteModelFallbackPreservesErrorWhenEmpty(t *testing.T) {
	liveErr := errors.New("upstream unreachable")
	_, err := resolveUterRouteModelFallback(liveErr, nil)
	require.ErrorIs(t, err, liveErr, "when no built-in catalogue exists the live error must surface")

	_, err = resolveUterRouteModelFallback(nil, &service.UpstreamSnapshot{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "empty")
}

func TestFetchUterRouteModelsDoesNotUseGenericCatalogFallback(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.Create(&model.Model{
		ModelName: "generic-only",
		Status:    common.ChannelStatusEnabled,
	}).Error)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "route pricing unavailable", http.StatusBadGateway)
	}))
	t.Cleanup(server.Close)

	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })

	baseURL := server.URL
	channel := &model.Channel{
		Type:    constant.ChannelTypeUterRoute,
		Name:    "uter-route",
		BaseURL: &baseURL,
	}
	models, err := fetchChannelUpstreamModelIDs(channel)
	require.ErrorContains(t, err, "HTTP 502", "the generic built-in catalog must not mask a UterRoute live error")
	require.Empty(t, models)
}

func TestResolveCatalogModelFallbackAppliesToAllChannels(t *testing.T) {
	// 上游成功且有模型 → 主路径为准。
	live := []string{"upstream-only"}
	got, err := resolveCatalogModelFallback(live, nil, []string{"built-in"})
	require.NoError(t, err)
	require.Equal(t, live, got)

	// 上游返回空 → 内置资料补全。
	got, err = resolveCatalogModelFallback([]string{}, nil, []string{"claude-fable-5.1", "claude-fable-5-1"})
	require.NoError(t, err)
	require.Equal(t, []string{"claude-fable-5.1"}, got, "separator variants collapse")

	// 上游报错但内置资料可用 → 回退且不泄露错误。
	liveErr := errors.New("upstream unreachable")
	got, err = resolveCatalogModelFallback(nil, liveErr, []string{"built-in"})
	require.NoError(t, err)
	require.Equal(t, []string{"built-in"}, got)

	// 两者都没有 → 保留原始错误。
	_, err = resolveCatalogModelFallback(nil, liveErr, nil)
	require.ErrorIs(t, err, liveErr)
}

// 档位渠道绑定 default group，没有显式 upstream group。共享上游 key 偶发返回
// 整账号目录时，模型发现入口必须按渠道名过滤出本族模型，避免 GPT 档位混入
// claude-*、Claude 档位混入 gpt-*（built-in 全量目录回退同理）。
func TestFetchChannelUpstreamModelIDsFiltersByChannelName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/models", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"id":"claude-sonnet-5"},
			{"id":"gpt-6.2-sol"},
			{"id":"claude-opus-5"},
			{"id":"gpt-image-2"}
		]}`))
	}))
	t.Cleanup(server.Close)

	for _, tc := range []struct {
		name string
		want []string
	}{
		{name: "Claude-Basic", want: []string{"claude-sonnet-5", "claude-opus-5"}},
		{name: "GPT-Max", want: []string{"gpt-6.2-sol", "gpt-image-2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			baseURL := server.URL
			channel := &model.Channel{
				Id:      9001,
				Type:    constant.ChannelTypeNewAPI,
				Name:    tc.name,
				Key:     "test-key",
				BaseURL: &baseURL,
				Group:   "default",
			}
			got, err := fetchChannelUpstreamModelIDs(channel)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

// The manual upstream-price-sync endpoint must reject Bailian channels. The
// generic newapi path has no official-list context and would write supplier
// quotes as official prices plus a placeholder tiered expression, poisoning
// the pricing page. Bailian prices come from the dedicated catalog endpoints.
func TestSyncChannelPricingFromUpstreamRejectsBailian(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	baseURL := "http://127.0.0.1:1"
	channel := &model.Channel{
		Type:    constant.ChannelTypeUterBailian,
		Name:    "bailian-manual-sync",
		Key:     "sk-test",
		BaseURL: &baseURL,
		Status:  1,
	}
	require.NoError(t, db.Create(channel).Error)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Params = gin.Params{{Key: "id", Value: fmt.Sprintf("%d", channel.Id)}}
	ctx.Request = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/channel/%d/upstream/prices/sync", channel.Id), nil)
	SyncGenericChannelPricing(ctx)

	var response struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	assert.False(t, response.Success)
	assert.Contains(t, response.Message, "Bailian")
}

func TestAnnotatedModelNamesFromAllThreeSources(t *testing.T) {
	officialNoPrice := model.ChannelOfficialPricing{
		Source:        "models.dev",
		FetchedAt:     100,
		ReviewReasons: []string{"catalog lists no price"},
	}
	officialChannelNoPrice := model.ChannelOfficialPricing{
		Source:        "bailian",
		FetchedAt:     100,
		ReviewReasons: []string{"NO_UPSTREAM_DISCOUNT"},
	}
	officialPriced := model.ChannelOfficialPricing{
		Source:    "models.dev",
		FetchedAt: 100,
		Tiers: []model.ChannelPricingTier{{
			Unit:               "per_1m_token",
			InputPerMillionUSD: func() *model.Money { m := model.MoneyFromFloat(1); return &m }(),
		}},
	}
	mustJSON := func(t *testing.T, value any) string {
		t.Helper()
		raw, err := common.Marshal(value)
		require.NoError(t, err)
		return string(raw)
	}

	substitutions := []model.ModelSubstitution{
		{RequestedModel: "claude-haiku-5-5", ReturnedModel: "claude-haiku-4-5-20251001"},
		{RequestedModel: " gpt-6-luna ", ReturnedModel: "gpt-6-sol"},
	}
	rows := []model.ChannelModelPricing{
		{ModelName: "model-official-absent", FetchedAt: 100, NormalizedPricing: mustJSON(t, officialNoPrice)},
		{ModelName: "model-channel-absent", FetchedAt: 100, PricingSource: "bailian-channel", NormalizedPricing: mustJSON(t, officialChannelNoPrice)},
		{ModelName: "model-priced", FetchedAt: 100, NormalizedPricing: mustJSON(t, officialPriced)},
		{ModelName: "model-broken-payload", FetchedAt: 100, NormalizedPricing: "{not json"},
		{ModelName: "model-placeholder", FetchedAt: 100},
		{ModelName: " claude-haiku-5-5 ", FetchedAt: 100, NormalizedPricing: mustJSON(t, officialNoPrice)},
	}

	got := annotatedModelNamesFrom(substitutions, rows)
	assert.Equal(t, []string{
		"claude-haiku-5-5",
		"gpt-6-luna",
		"model-official-absent",
		"model-channel-absent",
	}, got)
}

func TestAnnotatedModelNamesFromIgnoresUnconfirmedAbsence(t *testing.T) {
	// 一个未 fetched 的官方条目不能被当作"确认无价"——失败查询绝不能标注。
	rows := []model.ChannelModelPricing{{
		ModelName:         "model-unknown",
		NormalizedPricing: `{"source":"models.dev","review_reasons":["catalog lists no price"]}`,
	}}
	assert.Empty(t, annotatedModelNamesFrom(nil, rows))
}

func TestSubtractModelNamesRemovesAnnotatedAdditionsOnly(t *testing.T) {
	pendingAdd := []string{"gpt-new", "claude-haiku-5-5", "model-official-absent"}
	pendingRemove := []string{"gpt-old"}
	annotated := annotatedModelNamesFrom(
		[]model.ModelSubstitution{{RequestedModel: "claude-haiku-5-5", ReturnedModel: "claude-haiku-4-5"}},
		nil,
	)
	assert.Equal(t, []string{"gpt-new", "model-official-absent"}, subtractModelNames(pendingAdd, annotated))
	// 移除路径不受标注影响：已配置的坏模型仍可被自动移除。
	assert.Equal(t, []string{"gpt-old"}, pendingRemove)
}

// The scheduler must not report a successful model-update run when only part
// of the channel scan completed or when its lease context was cancelled.
func TestModelUpdateTaskErrorReflectsPartialAndInterruptedRuns(t *testing.T) {
	tests := []struct {
		name    string
		summary upstreamModelUpdateSummary
		wantErr string
	}{
		{name: "complete scan", summary: upstreamModelUpdateSummary{}},
		{name: "per-channel failures", summary: upstreamModelUpdateSummary{FailedChannels: 2}, wantErr: "2 channel(s)"},
		{name: "database query failure", summary: upstreamModelUpdateSummary{FatalError: "database unavailable"}, wantErr: "database unavailable"},
		{name: "lease cancellation", summary: upstreamModelUpdateSummary{Interrupted: true}, wantErr: "context canceled"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := modelUpdateTaskError(tc.summary)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

// A model discovery request can overlap an operator edit. The fetched result
// must be discarded rather than writing stale model names/settings over the
// newer channel row.
func TestUpstreamModelDiscoveryDiscardsConcurrentChannelEdit(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	started := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = fmt.Fprint(w, `{"data":[{"id":"manual-a"},{"id":"upstream-x"}]}`)
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "old-secret", "/v1/models", nil)
	channel.Name = "concurrent model discovery"
	channel.Models = "manual-a"
	settings := channel.GetOtherSettings()
	settings.UpstreamModelUpdateCheckEnabled = true
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(channel).Error)

	result := make(chan error, 1)
	go func() {
		_, _, err := checkAndPersistChannelUpstreamModelUpdates(channel, &settings, true, false)
		result <- err
	}()
	<-started
	require.NoError(t, db.Model(&model.Channel{}).Where("id = ?", channel.Id).
		Update("models", "operator-new-model").Error)
	close(release)

	err := <-result
	require.ErrorContains(t, err, "configuration changed during upstream model discovery")
	reloaded, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	assert.Equal(t, "operator-new-model", reloaded.Models,
		"stale upstream discovery must not overwrite the operator's edit")
	assert.Empty(t, reloaded.GetOtherSettings().UpstreamModelUpdateLastDetectedModels,
		"stale discovery must not persist candidate model names")
}

// Model-list HTTP requests must honor the scheduled task context so a lost
// lease/cancelled run does not continue an upstream request in the background.
func TestFetchModelsResponseBodyHonorsContextCancellation(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()

	channel := &model.Channel{}
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		_, err := getFetchModelsResponseBody(ctx, http.MethodGet, server.URL, channel, make(http.Header))
		result <- err
	}()
	<-started
	cancel()
	err := <-result
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestAnnotatedModelNamesFailsClosedWhenLogDBUnavailable(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.ChannelModelPricing{}))
	previous := model.LOG_DB
	model.LOG_DB = nil
	t.Cleanup(func() { model.LOG_DB = previous })

	_, err := annotatedModelNames(42)
	require.ErrorContains(t, err, "log database is not initialized")
}

// newUterBrandedCatalogServer simulates a shared upstream key answering the
// whole account catalogue (the 425-model screenshot) while the branded channel
// is only allowed to serve its own model family.
func newUterBrandedCatalogServer(t *testing.T) *httptest.Server {
	t.Helper()
	entries := make([]string, 0, 425)
	for i := 0; i < 12; i++ {
		entries = append(entries, fmt.Sprintf(`{"id":"claude-sonnet-%d"}`, i))
	}
	for i := 0; i < 400; i++ {
		entries = append(entries, fmt.Sprintf(`{"id":"gpt-%d"}`, i))
	}
	for i := 0; i < 13; i++ {
		entries = append(entries, fmt.Sprintf(`{"id":"gemini-%d"}`, i))
	}
	body := `{"data":[` + strings.Join(entries, ",") + `]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

func assertClaudeOnlyCatalog(t *testing.T, models []string) {
	t.Helper()
	require.NotEmpty(t, models)
	require.Less(t, len(models), 100, "full 425-model upstream catalogue leaked into the Claude channel")
	for _, name := range models {
		assert.Contains(t, strings.ToLower(name), "claude", "non-Claude model %q leaked", name)
	}
}

// 创建态「优特-Claude」同步模型：请求不带 name、渠道尚未落库、无 billing group，
// 唯一可用的身份是渠道类型 1003。必须按类型过滤，禁止把整账号 425 个模型返回。
func TestFetchChannelUpstreamModelIDsUterClaudeCreationPreviewFiltersByType(t *testing.T) {
	server := newUterBrandedCatalogServer(t)
	previous := uterapiBaseURLForTest
	uterapiBaseURLForTest = server.URL
	t.Cleanup(func() { uterapiBaseURLForTest = previous })

	channel := &model.Channel{
		Type: constant.ChannelTypeUterClaude,
		Key:  "sk-uter-claude",
		// Id=0、Name="" 精确复现创建态预览。
	}
	got, err := fetchChannelUpstreamModelIDs(channel)
	require.NoError(t, err)
	assertClaudeOnlyCatalog(t, got)
}

// 中文展示名「优特-Claude」必须被识别为 claude 族；旧的 HasPrefix("claude")
// 只看英文前缀，中文前缀渠道会跳过 guard 并把全量模型带进选择列表。
func TestFetchChannelUpstreamModelIDsChineseBrandedNameFiltersFamily(t *testing.T) {
	setupModelListControllerTestDB(t)
	server := newUterBrandedCatalogServer(t)
	base := server.URL
	channel := &model.Channel{
		Id:      9101,
		Type:    constant.ChannelTypeNewAPI,
		Name:    "优特-Claude",
		Key:     "sk-test",
		BaseURL: &base,
	}
	got, err := fetchChannelUpstreamModelIDs(channel)
	require.NoError(t, err)
	assertClaudeOnlyCatalog(t, got)
}

// 创建态 fetch_models 请求必须携带渠道名，服务端也必须把它放进预览 channel。
func TestFetchModelsCreatePreviewCarriesNameForFamilyGuard(t *testing.T) {
	server := newUterBrandedCatalogServer(t)
	previous := uterapiBaseURLForTest
	uterapiBaseURLForTest = server.URL
	t.Cleanup(func() { uterapiBaseURLForTest = previous })

	body, err := common.Marshal(fetchModelsRequest{
		Name: "优特-Claude",
		Type: constant.ChannelTypeUterClaude,
		Key:  "sk-uter-claude",
	})
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel/fetch_models", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	FetchModels(ctx)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var response struct {
		Success bool     `json:"success"`
		Data    []string `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)
	assertClaudeOnlyCatalog(t, response.Data)
}

// 保存后的品牌渠道通过 channel_settings 投影发现模型时，Name 不得丢失。
func TestChannelSettingDiscoveryChannelPreservesName(t *testing.T) {
	row := &model.ChannelSetting{Id: 2003, Name: "优特-Claude", Type: constant.ChannelTypeUterClaude}
	channel := channelSettingAsDiscoveryChannel(row)
	require.NotNil(t, channel)
	assert.Equal(t, "优特-Claude", channel.Name)
}

// 品牌渠道身份由类型决定：Uter-GPT(1004) 只接受 gpt/codex 模型，且上游
// 无任何本族模型时必须 fail-closed，不能退回 425 个模型的全量目录。
func TestFetchChannelUpstreamModelIDsUterGPTTypeFamilyAndFailClosed(t *testing.T) {
	server := newUterBrandedCatalogServer(t)
	previous := uterapiBaseURLForTest
	uterapiBaseURLForTest = server.URL
	t.Cleanup(func() { uterapiBaseURLForTest = previous })

	gptChannel := &model.Channel{Type: constant.ChannelTypeUterGPT, Key: "sk-uter-gpt"}
	got, err := fetchChannelUpstreamModelIDs(gptChannel)
	require.NoError(t, err)
	require.NotEmpty(t, got)
	require.Less(t, len(got), 450)
	for _, name := range got {
		assert.Contains(t, strings.ToLower(name), "gpt")
	}

	emptyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"gemini-only"}]}`))
	}))
	t.Cleanup(emptyServer.Close)
	uterapiBaseURLForTest = emptyServer.URL
	_, err = fetchChannelUpstreamModelIDs(gptChannel)
	require.Error(t, err, "branded channel must fail closed when no in-family model exists")
	assert.Contains(t, err.Error(), "gpt")
}

// channel_settings 页面的创建态预览走同一发现入口，也必须按类型过滤。
func TestFetchChannelSettingModelsCreatePreviewFiltersByType(t *testing.T) {
	server := newUterBrandedCatalogServer(t)
	previous := uterapiBaseURLForTest
	uterapiBaseURLForTest = server.URL
	t.Cleanup(func() { uterapiBaseURLForTest = previous })

	body, err := common.Marshal(fetchModelsRequest{
		Name: "优特-Claude",
		Type: constant.ChannelTypeUterClaude,
		Key:  "sk-uter-claude",
	})
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel-setting/fetch_models", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	FetchChannelSettingModels(ctx)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var response struct {
		Success bool     `json:"success"`
		Data    []string `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)
	assertClaudeOnlyCatalog(t, response.Data)
}

// 创建态模型发现必须与创建接口使用同一个上游计费分组。上游 key 可见 19 个
// Claude 模型，但 Claude-kiro 分组只授权其中 10 个；预览必须只返回授权的
// 10 个，否则「全部选择」会在创建时被逐项拒绝。
func TestFetchChannelSettingModelsUterClaudeUsesGroupAuthorizedCatalog(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			_, _ = w.Write([]byte(`{"data":[
				{"id":"claude-opus-5-5"},
				{"id":"claude-sonnet-5-5"},
				{"id":"claude-fable-5-5"}
			]}`))
		case "/api/pricing":
			_, _ = w.Write([]byte(`{"success":true,"data":[
				{"model_name":"claude-opus-5-5","enable_groups":["Claude-kiro"],"billing_mode":"tiered_expr","billing_expr":"p"},
				{"model_name":"claude-sonnet-5-5","enable_groups":["Claude-kiro"],"billing_mode":"tiered_expr","billing_expr":"p"},
				{"model_name":"claude-fable-5-5","enable_groups":["Claude-max"],"billing_mode":"tiered_expr","billing_expr":"p"}
			],"group_ratio":{"Claude-kiro":0.13,"Claude-max":0.8}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	previousOptions := common.OptionMap
	options := make(map[string]string, len(previousOptions)+3)
	for key, value := range previousOptions {
		options[key] = value
	}
	options[service.ChannelProviderUterClaudeAPIKeyOption] = "sk-uter-claude-test"
	options[service.ChannelProviderUterClaudeAPIURLOption] = server.URL
	options[service.UterAPIUpstreamURLOption] = server.URL
	common.OptionMap = options
	t.Cleanup(func() { common.OptionMap = previousOptions })

	body, err := common.Marshal(fetchModelsRequest{
		Name:          "Claude-Basic",
		Type:          constant.ChannelTypeUterClaude,
		UpstreamGroup: "Claude-kiro",
	})
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/channel-setting/fetch_models", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	FetchChannelSettingModels(ctx)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var response struct {
		Success bool     `json:"success"`
		Data    []string `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)
	assert.Equal(t, []string{"claude-opus-5-5", "claude-sonnet-5-5"}, response.Data)
	assert.NotContains(t, response.Data, "claude-fable-5-5", "another group's model must not be selectable")
}
