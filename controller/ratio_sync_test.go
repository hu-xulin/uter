package controller

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/setting/billing_setting"
	"github.com/uter-ai/uter/setting/config"
	"github.com/uter-ai/uter/setting/ratio_setting"
	"github.com/uter-ai/uter/setting/system_setting"
	"gorm.io/gorm"
)

func TestPricingSyncExpressionPriority(t *testing.T) {
	expression := `tier("base", p * 2 + c * 8 + cr * 0)`
	cases := []struct {
		name       string
		local      map[string]any
		source     map[string]any
		wantFields []string
	}{
		{"equal expressions suppress stale ratios", map[string]any{"billing_mode": map[string]string{"m": "tiered_expr"}, "billing_expr": map[string]string{"m": expression}}, map[string]any{"billing_mode": map[string]string{"m": "tiered_expr"}, "billing_expr": map[string]string{"m": expression}, "model_ratio": map[string]float64{"m": 3}, "model_price": map[string]float64{"m": 2}}, nil},
		{"local expression excludes legacy-only source", map[string]any{"billing_mode": map[string]string{"m": "tiered_expr"}, "billing_expr": map[string]string{"m": expression}}, map[string]any{"model_ratio": map[string]float64{"m": 3}, "completion_ratio": map[string]float64{"m": 2}}, nil},
		{"expression imports without legacy conflicts", map[string]any{"model_ratio": map[string]float64{"m": 1}}, map[string]any{"billing_mode": map[string]string{"m": "tiered_expr"}, "billing_expr": map[string]string{"m": expression}, "model_ratio": map[string]float64{"m": 3}, "model_price": map[string]float64{"m": 2}}, []string{"billing_mode", "billing_expr"}},
		{"inactive expression follows explicit ratio mode", map[string]any{"model_ratio": map[string]float64{"m": 1}}, map[string]any{"billing_mode": map[string]string{"m": "ratio"}, "billing_expr": map[string]string{"m": expression}, "model_ratio": map[string]float64{"m": 3}}, []string{"model_ratio"}},
		{"empty active expression never imports a false free price", map[string]any{}, map[string]any{"billing_mode": map[string]string{"m": "tiered_expr"}, "billing_expr": map[string]string{"m": " "}, "model_ratio": map[string]float64{"m": 0}}, nil},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			diff := buildDifferences(tt.local, []struct {
				name string
				data map[string]any
			}{{"source", tt.source}})
			fields := make([]string, 0, len(diff["m"]))
			for field := range diff["m"] {
				fields = append(fields, field)
			}
			assert.ElementsMatch(t, tt.wantFields, fields)
		})
	}
}

func TestEffectivePricingSyncDataFlagsInvalidValues(t *testing.T) {
	// F-11: values that cannot be trusted must be reported, not silently dropped,
	// and a legitimate zero (free) price must survive.
	input := map[string]any{
		"model_ratio": map[string]any{
			"good":     float64(1),
			"free":     float64(0),
			"negative": float64(-1),
			"nan":      math.NaN(),
			"inf":      math.Inf(1),
			"badtype":  "not-a-number",
		},
	}
	cleaned, invalid := effectivePricingSyncData(input)

	assert.Equal(t, float64(1), valueMap(cleaned["model_ratio"])["good"], "valid value preserved")
	assert.Equal(t, float64(0), valueMap(cleaned["model_ratio"])["free"], "zero (free) price preserved")
	assert.NotContains(t, valueMap(cleaned["model_ratio"]), "negative")
	assert.NotContains(t, valueMap(cleaned["model_ratio"]), "nan")
	assert.NotContains(t, valueMap(cleaned["model_ratio"]), "inf")
	assert.NotContains(t, valueMap(cleaned["model_ratio"]), "badtype")

	require.Len(t, invalid, 4, "all four untrusted values must be reported")
	byModel := make(map[string]InvalidPricingValue)
	for _, v := range invalid {
		byModel[v.Model] = v
		assert.Equal(t, "model_ratio", v.Field)
	}
	assert.Equal(t, "negative value", byModel["negative"].Reason)
	assert.Equal(t, "NaN or Inf", byModel["nan"].Reason)
	assert.Equal(t, "NaN or Inf", byModel["inf"].Reason)
	assert.Equal(t, "non-numeric value", byModel["badtype"].Reason)
}

func TestRatioConfigExportsEffectiveExpressions(t *testing.T) {
	before := config.GlobalConfig.ExportAllConfigs()
	expose := ratio_setting.IsExposeRatioEnabled()
	t.Cleanup(func() {
		config.UpdateConfigFromMap(config.GlobalConfig.Get("billing_setting"), map[string]string{"billing_mode": before["billing_setting.billing_mode"], "billing_expr": before["billing_setting.billing_expr"]})
		ratio_setting.SetExposeRatioEnabled(expose)
	})
	config.UpdateConfigFromMap(config.GlobalConfig.Get("billing_setting"), map[string]string{"billing_mode": `{"sync-export":"tiered_expr"}`, "billing_expr": `{"sync-export":"tier(\"base\", p * 2)"}`})
	ratio_setting.SetExposeRatioEnabled(true)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ratio_config", nil)
	GetRatioConfig(c)
	var response struct {
		Success bool
		Data    map[string]any
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)
	assert.Equal(t, billing_setting.BillingModeTieredExpr, valueMap(response.Data["billing_mode"])["sync-export"])
	assert.Equal(t, `tier("base", p * 2)`, valueMap(response.Data["billing_expr"])["sync-export"])
}

// priceSyncTestDB 给 FetchUpstreamRatios 装一张空的内存 channels 表。
//
// 请求体里带了渠道 id，handler 会按 id 回库读 model_mapping 来反解上游别名
// （见 buildPriceSyncAliasResolvers）。不建表时 model.DB 为 nil，测试直接
// nil pointer panic —— 这曾让 TestPricingSyncCompleteSourcesAndArrayFormats
// 长期是红的。
func priceSyncTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
}

func allowPrivatePricingSyncTest(t *testing.T) {
	t.Helper()
	originalFetchSetting := *system_setting.GetFetchSetting()
	system_setting.GetFetchSetting().EnableSSRFProtection = true
	system_setting.GetFetchSetting().AllowPrivateIp = true
	system_setting.GetFetchSetting().AllowedPorts = []string{"1-65535"}
	t.Cleanup(func() { *system_setting.GetFetchSetting() = originalFetchSetting })
	service.InitHttpClient()
}

func TestPricingSyncCompleteSourcesAndArrayFormats(t *testing.T) {
	// 上游定价源用 httptest 随机端口（默认不在 AllowedPorts 白名单内），放行以便触达测试服务器。
	allowPrivatePricingSyncTest(t)
	priceSyncTestDB(t)
	before := config.GlobalConfig.ExportAllConfigs()
	oldRatios, oldCompletion := ratio_setting.ModelRatio2JSONString(), ratio_setting.CompletionRatio2JSONString()
	t.Cleanup(func() {
		config.UpdateConfigFromMap(config.GlobalConfig.Get("billing_setting"), map[string]string{"billing_mode": before["billing_setting.billing_mode"], "billing_expr": before["billing_setting.billing_expr"]})
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(oldRatios))
		require.NoError(t, ratio_setting.UpdateCompletionRatioByJSONString(oldCompletion))
	})
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{"sync-token":1}`))
	require.NoError(t, ratio_setting.UpdateCompletionRatioByJSONString(`{"sync-token":2}`))
	expression := `len <= 200000 ? tier("short", p * 2 + c * 8 + cr * 0) : tier("long", p * 4 + c * 12)`
	expressions, err := common.Marshal(map[string]string{"sync-already": expression})
	require.NoError(t, err)
	config.UpdateConfigFromMap(config.GlobalConfig.Get("billing_setting"), map[string]string{"billing_mode": `{"sync-already":"tiered_expr"}`, "billing_expr": string(expressions)})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data any
		if r.URL.Path == "/ratio_config" {
			data = map[string]any{
				"billing_mode":     map[string]string{"sync-already": "tiered_expr", "sync-expression": "tiered_expr"},
				"billing_expr":     map[string]string{"sync-already": expression, "sync-expression": expression},
				"model_ratio":      map[string]float64{"sync-already": 9, "sync-expression": 9, "sync-token": 1},
				"model_price":      map[string]float64{"sync-expression": 4},
				"completion_ratio": map[string]float64{"sync-token": 4},
				"cache_ratio":      map[string]float64{"sync-token": 0},
			}
		} else {
			data = []map[string]any{
				{"model_name": "sync-already", "model_ratio": 5, "completion_ratio": 3},
				{"model_name": "sync-expression", "model_ratio": 2, "model_price": 1},
				{"model_name": "sync-array-expression", "billing_mode": "tiered_expr", "billing_expr": expression, "quota_type": 1, "model_price": 0},
				{"model_name": "sync-unpriced"},
				{"model_name": "sync-invalid-expression", "billing_mode": "tiered_expr", "billing_expr": "", "model_ratio": 0},
				{"model_name": "sync-free", "model_ratio": 0, "completion_ratio": 0},
			}
		}
		encoded, err := common.Marshal(map[string]any{"success": true, "data": data})
		require.NoError(t, err)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(encoded)
	}))
	defer server.Close()
	var response struct {
		Success bool
		Data    struct {
			Differences map[string]map[string]dto.DifferenceItem
			Prices      map[string]struct {
				Current   map[string]any
				Upstreams map[string]map[string]any
			}
			TestResults []dto.TestResult `json:"test_results"`
		}
	}
	body := map[string]any{"upstreams": []map[string]any{
		{"id": 1, "name": "Expressions", "base_url": server.URL, "endpoint": "/ratio_config"},
		{"id": 2, "name": "Legacy", "base_url": server.URL, "endpoint": "/pricing"},
	}}
	recorder := modelManagementRequest(t, FetchUpstreamRatios, http.MethodPost, "/api/channel/fetch_upstream_ratios", body, &response)
	require.True(t, response.Success, recorder.Body.String())
	require.Len(t, response.Data.TestResults, 2)
	for _, result := range response.Data.TestResults {
		require.Equal(t, "success", result.Status, result.Error)
	}
	assert.NotContains(t, response.Data.Differences, "sync-already")
	assert.NotContains(t, response.Data.Differences, "sync-unpriced")
	assert.NotContains(t, response.Data.Differences, "sync-invalid-expression")
	assert.Equal(t, map[string]any{"billing_mode": "tiered_expr", "billing_expr": expression}, response.Data.Prices["sync-expression"].Upstreams["Expressions(1)"])
	assert.NotContains(t, response.Data.Prices["sync-expression"].Upstreams, "Legacy(2)")
	assert.Equal(t, map[string]any{"billing_mode": "tiered_expr", "billing_expr": expression}, response.Data.Prices["sync-array-expression"].Upstreams["Legacy(2)"])
	assert.Equal(t, float64(1), response.Data.Prices["sync-token"].Upstreams["Expressions(1)"]["model_ratio"], "unchanged base prices are included for a complete price preview")
	assert.Equal(t, float64(4), response.Data.Prices["sync-token"].Upstreams["Expressions(1)"]["completion_ratio"])
	assert.Equal(t, float64(0), response.Data.Prices["sync-token"].Upstreams["Expressions(1)"]["cache_ratio"])
	assert.Equal(t, float64(0), response.Data.Prices["sync-free"].Upstreams["Legacy(2)"]["model_ratio"])
	assert.NotContains(t, response.Data.Prices, "sync-already")
	body["include_unchanged"] = true
	recorder = modelManagementRequest(t, FetchUpstreamRatios, http.MethodPost, "/api/ratio_sync/fetch", body, &response)
	require.True(t, response.Success, recorder.Body.String())
	assert.Equal(t, map[string]any{"billing_mode": "tiered_expr", "billing_expr": expression}, response.Data.Prices["sync-already"].Upstreams["Expressions(1)"])
	assert.NotContains(t, response.Data.Prices["sync-already"].Upstreams, "Legacy(2)")
	assert.NotContains(t, response.Data.Prices, "sync-unpriced")
	assert.NotContains(t, response.Data.Prices, "sync-invalid-expression")
	assert.NotContains(t, response.Data.Differences, "sync-already")
}

// modelsDevFixture mirrors the shapes found in models.dev/api.json: plain
// token prices, reasoning, a >200K context override and a context tier.
const modelsDevFixture = `{
  "openai": {"models": {
    "openai/gpt-4o": {"cost": {"input": 2.5, "output": 10, "cache_read": 0.25}},
    "openai/gpt-6-luna": {"cost": {
      "input": 0.1, "output": 0.5, "reasoning": 1.147,
      "context_over_200k": {"input": 0.2, "output": 0.75},
      "tiers": [{"input": 0.345, "output": 2.868, "reasoning": 3.441,
                 "tier": {"type": "context", "size": 128000}}]
    }}
  }},
  "bytedance": {"models": {
    "bytedance/seedream-4.0": {"cost": {"input": 1, "output": 2}}
  }}
}`

func TestParseModelsDevPricingRejectsCheaperResellerCandidate(t *testing.T) {
	const officialOnly = `{
		"openai": {"doc": "https://platform.openai.com/docs/pricing", "models": {
			"gpt-6-luna": {"cost": {"input": 0.1, "output": 0.5}}
		}}
	}`
	const withReseller = `{
		"reseller-a": {"doc": "https://reseller.example/pricing", "models": {
			"gpt-6-luna": {"cost": {"input": 0.01, "output": 0.02}}
		}},
		"openai": {"doc": "https://platform.openai.com/docs/pricing", "models": {
			"gpt-6-luna": {"cost": {"input": 0.1, "output": 0.5}}
		}}
	}`
	official, _, err := parseModelsDevPricing(strings.NewReader(officialOnly))
	require.NoError(t, err)
	mixed, _, err := parseModelsDevPricing(strings.NewReader(withReseller))
	require.NoError(t, err)
	officialRatios := official["model_ratio"].(map[string]any)
	mixedRatios := mixed["model_ratio"].(map[string]any)
	assert.Equal(t, officialRatios["gpt-6-luna"], mixedRatios["gpt-6-luna"])
	assert.NotEqual(t, 0.01/2, mixedRatios["gpt-6-luna"])
}

func TestParseModelsDevPricingFailsClosedWithoutOfficialProvider(t *testing.T) {
	const resellerOnly = `{
		"reseller-a": {"doc": "https://reseller.example/pricing", "models": {
			"gpt-6-luna": {"cost": {"input": 0.01, "output": 0.02}}
		}}
	}`
	_, _, err := parseModelsDevPricing(strings.NewReader(resellerOnly))
	require.ErrorContains(t, err, "no valid models.dev pricing entries found")
}

func TestParseModelsDevPricingKeepsExtraDimensions(t *testing.T) {
	converted, dimensions, err := parseModelsDevPricing(strings.NewReader(modelsDevFixture))
	require.NoError(t, err)
	assert.Contains(t, converted, "model_ratio")

	// A plain input/output model is fully described by its ratios; keeping it
	// in the dimensions payload would only duplicate several thousand entries.
	assert.NotContains(t, dimensions, "openai/gpt-4o")

	luna, ok := dimensions["openai/gpt-6-luna"]
	require.True(t, ok)
	require.NotNil(t, luna.Base.Reasoning)
	assert.Equal(t, 1.147, *luna.Base.Reasoning)
	require.NotNil(t, luna.ContextOver200K)
	require.NotNil(t, luna.ContextOver200K.Input)
	assert.Equal(t, 0.2, *luna.ContextOver200K.Input)
	require.Len(t, luna.Tiers, 1)
	assert.Equal(t, "context", luna.Tiers[0].Type)
	assert.Equal(t, int64(128000), luna.Tiers[0].Size)
	require.NotNil(t, luna.Tiers[0].Reasoning)
	assert.Equal(t, 3.441, *luna.Tiers[0].Reasoning)

	// Aliases carry the same dimensions so a card can look them up by the
	// station model name rather than the upstream "provider/id" key.
	_, aliasOK := dimensions["gpt-6-luna"]
	assert.True(t, aliasOK)
}

func TestConvertModelsDevToRatioDataPublishesNameAliases(t *testing.T) {
	converted, err := convertModelsDevToRatioData(strings.NewReader(modelsDevFixture))
	require.NoError(t, err)
	ratios, ok := converted["model_ratio"].(map[string]any)
	require.True(t, ok)

	// Original upstream keys are never removed or renamed.
	assert.Contains(t, ratios, "bytedance/seedream-4.0")
	// Dotted version numbers normalize to the site-shaped hyphenated name.
	assert.Contains(t, ratios, "seedream-4-0")
	// Provider prefixes are stripped.
	assert.Contains(t, ratios, "gpt-4o")
}

// TestModelsDevPriceDimensionsJSONShape pins the wire shape the pricing cards
// will consume: the embedded cost struct must flatten into the tier object,
// never appear as a nested "modelsDevDimensionCost" key.
func TestModelsDevPriceDimensionsJSONShape(t *testing.T) {
	_, dimensions, err := parseModelsDevPricing(strings.NewReader(modelsDevFixture))
	require.NoError(t, err)
	raw, err := json.Marshal(dimensions["openai/gpt-6-luna"])
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	assert.Contains(t, decoded, "base")
	assert.Contains(t, decoded, "context_over_200k")
	tiers, ok := decoded["tiers"].([]any)
	require.True(t, ok)
	require.Len(t, tiers, 1)
	first, ok := tiers[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "context", first["type"])
	assert.Contains(t, first, "input")
	assert.Contains(t, first, "reasoning")
	assert.NotContains(t, first, "modelsDevDimensionCost")
}

func TestModelsDevAliasCandidatesNeverOverrideUpstreamKeys(t *testing.T) {
	selected := map[string]modelsDevCandidate{
		"provider/gpt-4o": {Input: 2.5},
		"gpt-4o":          {Input: 9},
	}
	aliases := modelsDevAliasCandidates(selected)
	_, overridden := aliases["gpt-4o"]
	assert.False(t, overridden, "a real upstream key must keep its own candidate")
}
