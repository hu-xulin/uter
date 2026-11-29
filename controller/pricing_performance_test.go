package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// setupPricingPayloadTestDB seeds one visible model with a multilingual
// description so the response-shape tests exercise a real pricing build.
func setupPricingPayloadTestDB(t *testing.T) {
	t.Helper()
	db := setupModelListControllerTestDB(t)

	baseURL := "https://pricing-payload.example"
	require.NoError(t, db.Create(&model.Channel{
		Id: 916, Type: 1, Name: "pricing-payload-channel",
		Status: common.ChannelStatusEnabled, BaseURL: &baseURL,
	}).Error)
	require.NoError(t, db.Create(&model.User{
		Id: 916, Username: "pricing-payload-user", Password: "password",
		Group: "default", Status: common.UserStatusEnabled,
	}).Error)
	require.NoError(t, db.Create(&model.Ability{
		Group: "default", Model: "pricing-payload-model", ChannelId: 916, Enabled: true,
	}).Error)
	require.NoError(t, db.Create(&model.Model{
		ModelName:   "pricing-payload-model",
		Description: "English copy",
		Descriptions: model.LocalizedDescription{
			"en": "English copy", "zh": "中文描述", "fr": "Texte français",
		},
		Status: 1,
	}).Error)
	model.InvalidatePricingCache()

	// One rendered model and one preset-only model: the former must survive
	// trimming, the latter must only appear behind the admin opt-in.
	seedPresetRatioCache(t, modelsDevPresetID, map[string]map[string]float64{
		"pricing-payload-model": {"model_ratio": 1},
		"model-not-in-plaza":    {"model_ratio": 1.25},
	})
}

func decodePricingHandlerResponse(t *testing.T, handler gin.HandlerFunc, target string) map[string]any {
	t.Helper()
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, target, nil)
	ctx.Set("id", 916)
	handler(ctx)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var payload map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload))
	return payload
}

// TestGetPricingDefersMultilingualDescriptions locks the payload contract:
// the plaza's first response carries only the visitor-localized single value.
// The full locale map is loaded by a separate, non-blocking endpoint so a
// language switch can hydrate it without inflating the initial payload.
func TestGetPricingDefersMultilingualDescriptions(t *testing.T) {
	setupPricingPayloadTestDB(t)

	payload := decodePricingHandlerResponse(t, GetPricing, "/api/pricing")
	rows, ok := payload["data"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, rows)

	var found bool
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		require.True(t, ok)
		if row["model_name"] != "pricing-payload-model" {
			continue
		}
		found = true
		assert.NotContains(t, row, "descriptions",
			"the initial pricing payload must not inline every locale copy")
		assert.NotEmpty(t, row["description"],
			"the visitor-localized single description must still be present")
	}
	require.True(t, found, "seeded model must be visible to the test user group")

	// Stripping the response must not mutate the shared model cache.
	cached := model.GetPricing()
	for _, row := range cached {
		if row.ModelName == "pricing-payload-model" {
			assert.Len(t, row.Descriptions, 3,
				"pricing cache must keep all locales for the lazy endpoint")
		}
	}
}

// TestGetPricingDescriptionsReturnsAllLocales locks the lazy hydration
// endpoint: it serves the same model set the plaza can see, with every locale.
func TestGetPricingDescriptionsReturnsAllLocales(t *testing.T) {
	setupPricingPayloadTestDB(t)

	payload := decodePricingHandlerResponse(t, GetPricingDescriptions, "/api/pricing/descriptions")
	entries, ok := payload["data"].(map[string]any)
	require.True(t, ok)
	require.Contains(t, entries, "pricing-payload-model")

	copies, ok := entries["pricing-payload-model"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "中文描述", copies["zh"])
	assert.Equal(t, "Texte français", copies["fr"])
}

// TestGetPricingTrimsOfficialPricesToVisibleModels locks the payload bound:
// the plaza only ever looks up reference prices by a rendered model name, so
// thousands of hidden preset entries must not travel to the browser.
func TestGetPricingTrimsOfficialPricesToVisibleModels(t *testing.T) {
	setupPricingPayloadTestDB(t)

	payload := decodePricingHandlerResponse(t, GetPricing, "/api/pricing")
	official, ok := payload["official_prices"].(map[string]any)
	require.True(t, ok)
	assert.Contains(t, official, "pricing-payload-model")
	assert.NotContains(t, official, "model-not-in-plaza",
		"reference prices for models the plaza cannot render are dead payload")
}

// TestGetPricingFullOfficialOptInKeepsAdminCoverage locks the admin escape
// hatch: model pricing editors may reference a name not yet in the plaza.
func TestGetPricingFullOfficialOptInKeepsAdminCoverage(t *testing.T) {
	setupPricingPayloadTestDB(t)

	payload := decodePricingHandlerResponse(t, GetPricing, "/api/pricing?full_official=1")
	official, ok := payload["official_prices"].(map[string]any)
	require.True(t, ok)
	assert.Contains(t, official, "model-not-in-plaza")
}
