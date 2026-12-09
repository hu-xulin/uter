package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/uter-ai/uter/i18n"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"

	"github.com/uter-ai/uter/logger"

	"github.com/samber/lo"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/setting/billing_setting"
	"github.com/uter-ai/uter/setting/ratio_setting"

	"github.com/gin-gonic/gin"
)

const (
	defaultTimeoutSeconds = 10
	// presetFetchTimeoutSeconds 只用于内置定价预设（official -100 / models.dev -101）
	// 的整包拉取。models.dev/api.json 约 6.9MB，实测下载 5.6–9.2s；通用的
	// defaultTimeoutSeconds=10s 是整请求（含 body 读取）硬超时，波动时必然
	// context deadline exceeded，导致官网/官方价预设长期为空、STALE。
	// 与厂商官网抓取（vendor_official_pricing.go 的 30s）保持一致。
	presetFetchTimeoutSeconds   = 30
	defaultEndpoint             = "/api/pricing"
	maxConcurrentFetches        = 8
	maxRatioConfigBytes         = 10 << 20 // 10MB
	floatEpsilon                = 1e-9
	officialRatioPresetID       = -100
	officialRatioPresetName     = "官方倍率预设"
	officialRatioPresetBaseURL  = "https://basellm.github.io"
	officialRatioPresetEndpoint = "/llm-metadata/api/newapi/ratio_config-v1-base.json"
	modelsDevPresetID           = -101
	modelsDevPresetName         = "models.dev 定价预设"
	modelsDevPresetBaseURL      = "https://models.dev"
	modelsDevHost               = "models.dev"
	modelsDevPath               = "/api.json"
	modelsDevInputCostRatioBase = 1000.0
)

func nearlyEqual(a, b float64) bool {
	if a > b {
		return a-b < floatEpsilon
	}
	return b-a < floatEpsilon
}

func valuesEqual(a, b any) bool {
	af, aok := a.(float64)
	bf, bok := b.(float64)
	if aok && bok {
		return nearlyEqual(af, bf)
	}
	return a == b
}

var pricingSyncFields = []string{
	"model_ratio",
	"completion_ratio",
	"cache_ratio",
	"create_cache_ratio",
	"image_ratio",
	"audio_ratio",
	"audio_completion_ratio",
	"model_price",
	billing_setting.BillingModeField,
	billing_setting.BillingExprField,
}

var numericPricingSyncFields = map[string]bool{
	"model_ratio":            true,
	"completion_ratio":       true,
	"cache_ratio":            true,
	"create_cache_ratio":     true,
	"image_ratio":            true,
	"audio_ratio":            true,
	"audio_completion_ratio": true,
	"model_price":            true,
}

type upstreamResult struct {
	Name string         `json:"name"`
	Data map[string]any `json:"data,omitempty"`
	Err  string         `json:"err,omitempty"`
}

func valueMap(value any) map[string]any {
	switch typed := value.(type) {
	case map[string]any:
		return typed
	case map[string]float64:
		return lo.MapValues(typed, func(value float64, _ string) any { return value })
	case map[string]string:
		return lo.MapValues(typed, func(value string, _ string) any { return value })
	default:
		return nil
	}
}

func asFloat64(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case json.Number:
		parsed, err := typed.Float64()
		return parsed, err == nil
	default:
		return 0, false
	}
}

func normalizeSyncValue(field string, value any) any {
	if numericPricingSyncFields[field] {
		if parsed, ok := asFloat64(value); ok {
			return parsed
		}
	}
	return value
}

func getLocalPricingSyncData() map[string]any {
	data := billing_setting.GetPricingSyncData(map[string]any(ratio_setting.GetExposedData()))
	data["image_ratio"] = ratio_setting.GetImageRatioCopy()
	data["audio_ratio"] = ratio_setting.GetAudioRatioCopy()
	data["audio_completion_ratio"] = ratio_setting.GetAudioCompletionRatioCopy()
	return data
}

// InvalidPricingValue records a numeric pricing field that was present but
// could not be trusted. F-11: such values used to be silently dropped by
// effectivePricingSyncData, making a corrupted upstream price indistinguishable
// from a model that the upstream simply does not price. They are now surfaced
// explicitly so an operator can tell "missing" apart from "invalid".
type InvalidPricingValue struct {
	Field  string `json:"field"`
	Model  string `json:"model"`
	Raw    any    `json:"raw"`
	Reason string `json:"reason"`
}

// effectivePricingSyncData follows the billing engine's mode precedence. An
// inactive expression and numeric settings covered by an active expression
// are not separate prices and must not appear as synchronization differences.
//
// It returns the cleaned data plus any values it refused to trust. Invalid
// entries (NaN / Inf / negative / non-numeric) are excluded from the result so
// they can never be applied, but they are reported instead of vanished — a
// missing model and a corrupt model must not look identical to a reviewer.
func effectivePricingSyncData(data map[string]any) (map[string]any, []InvalidPricingValue) {
	result := make(map[string]any, len(pricingSyncFields))
	var invalid []InvalidPricingValue
	names := make(map[string]struct{})
	for _, field := range pricingSyncFields {
		entries := make(map[string]any)
		for name, raw := range valueMap(data[field]) {
			value := normalizeSyncValue(field, raw)
			if numericPricingSyncFields[field] {
				number, ok := value.(float64)
				if !ok {
					if raw != nil {
						invalid = append(invalid, InvalidPricingValue{Field: field, Model: name, Raw: raw, Reason: "non-numeric value"})
					}
					continue
				}
				if math.IsNaN(number) || math.IsInf(number, 0) {
					invalid = append(invalid, InvalidPricingValue{Field: field, Model: name, Raw: raw, Reason: "NaN or Inf"})
					continue
				}
				if number < 0 {
					invalid = append(invalid, InvalidPricingValue{Field: field, Model: name, Raw: raw, Reason: "negative value"})
					continue
				}
			}
			entries[name] = value
			names[name] = struct{}{}
		}
		result[field] = entries
	}
	modes := valueMap(result[billing_setting.BillingModeField])
	expressions := valueMap(result[billing_setting.BillingExprField])
	for name := range names {
		expression, _ := expressions[name].(string)
		if modes[name] == billing_setting.BillingModeTieredExpr {
			if strings.TrimSpace(expression) == "" {
				for _, field := range pricingSyncFields {
					delete(valueMap(result[field]), name)
				}
				continue
			}
			expressions[name] = strings.TrimSpace(expression)
			for field := range numericPricingSyncFields {
				delete(valueMap(result[field]), name)
			}
			continue
		}
		delete(expressions, name)
		modes[name] = billing_setting.BillingModeRatio
		_, fixed := valueMap(result["model_price"])[name]
		_, token := valueMap(result["model_ratio"])[name]
		if !fixed && !token {
			for _, field := range pricingSyncFields {
				delete(valueMap(result[field]), name)
			}
			continue
		}
		if fixed {
			for field := range numericPricingSyncFields {
				if field != "model_price" {
					delete(valueMap(result[field]), name)
				}
			}
		}
	}
	return result, invalid
}

func modelPricingSyncValues(data map[string]any, name string) map[string]any {
	values := make(map[string]any)
	for _, field := range pricingSyncFields {
		if value, exists := valueMap(data[field])[name]; exists {
			values[field] = value
		}
	}
	return values
}

// parseUpstreamPricingPayload converts an upstream pricing document into the
// field-keyed map this file compares against local prices.
//
// Two payload shapes are accepted, matching what new-api style gateways serve:
//
//	type1: data is an object carrying the pricing fields directly (/api/ratio_config)
//	type2: data is a list of per-model records (/api/pricing), which is what an
//	       upstream channel exposes
//
// The result is keyed by the relay's snake_case field names, each field mapping
// model name to value, so a caller never has to know which shape it received.
// A payload that parses as neither is rejected instead of being treated as
// empty: an empty map is indistinguishable from a healthy upstream that
// simply prices nothing, and a silent empty result would look like a
// successful sync that changed nothing.
func parseUpstreamPricingPayload(payload []byte) (map[string]any, error) {
	// 兼容两种上游接口格式：
	//  type1: /api/ratio_config -> data 为 map[string]any，包含 model_ratio/completion_ratio/cache_ratio/model_price
	//  type2: /api/pricing      -> data 为 []Pricing 列表，需要转换为与 type1 相同的 map 格式
	var body struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
		Message string          `json:"message"`
	}

	if err := common.DecodeJson(bytes.NewReader(payload), &body); err != nil {
		return nil, err
	}

	if !body.Success {
		return nil, fmt.Errorf("%s", body.Message)
	}

	// 若 Data 为空，将继续按 type1 尝试解析（与多数静态 ratio_config 兼容）
	// 尝试按 type1 解析
	var type1Data map[string]any
	if err := common.Unmarshal(body.Data, &type1Data); err == nil {
		// 如果包含至少一个 ratioTypes 字段，则认为是 type1
		isType1 := false
		for _, rt := range pricingSyncFields {
			if _, ok := type1Data[rt]; ok {
				isType1 = true
				break
			}
		}
		if isType1 {
			return type1Data, nil
		}
	}

	// 如果不是 type1，则尝试按 type2 (/api/pricing) 解析
	var pricingItems []struct {
		ModelName            string   `json:"model_name"`
		QuotaType            int      `json:"quota_type"`
		ModelRatio           *float64 `json:"model_ratio"`
		ModelPrice           *float64 `json:"model_price"`
		CompletionRatio      *float64 `json:"completion_ratio"`
		CacheRatio           *float64 `json:"cache_ratio"`
		CreateCacheRatio     *float64 `json:"create_cache_ratio"`
		ImageRatio           *float64 `json:"image_ratio"`
		AudioRatio           *float64 `json:"audio_ratio"`
		AudioCompletionRatio *float64 `json:"audio_completion_ratio"`
		BillingMode          string   `json:"billing_mode"`
		BillingExpr          string   `json:"billing_expr"`
	}
	if err := common.Unmarshal(body.Data, &pricingItems); err != nil {
		return nil, fmt.Errorf("unrecognized upstream pricing payload")
	}

	modelRatioMap := make(map[string]float64)
	completionRatioMap := make(map[string]float64)
	cacheRatioMap := make(map[string]float64)
	createCacheRatioMap := make(map[string]float64)
	imageRatioMap := make(map[string]float64)
	audioRatioMap := make(map[string]float64)
	audioCompletionRatioMap := make(map[string]float64)
	modelPriceMap := make(map[string]float64)
	billingModeMap := make(map[string]string)
	billingExprMap := make(map[string]string)

	for _, item := range pricingItems {
		if item.ModelName == "" {
			continue
		}
		if item.BillingMode == billing_setting.BillingModeTieredExpr {
			billingModeMap[item.ModelName] = billing_setting.BillingModeTieredExpr
			billingExprMap[item.ModelName] = item.BillingExpr
			continue
		}
		if item.QuotaType == 1 {
			if item.ModelPrice != nil {
				modelPriceMap[item.ModelName] = *item.ModelPrice
			}
		} else {
			if item.ModelRatio != nil {
				modelRatioMap[item.ModelName] = *item.ModelRatio
			}
			if item.CompletionRatio != nil {
				completionRatioMap[item.ModelName] = *item.CompletionRatio
			}
		}
		if item.CacheRatio != nil {
			cacheRatioMap[item.ModelName] = *item.CacheRatio
		}
		if item.CreateCacheRatio != nil {
			createCacheRatioMap[item.ModelName] = *item.CreateCacheRatio
		}
		if item.ImageRatio != nil {
			imageRatioMap[item.ModelName] = *item.ImageRatio
		}
		if item.AudioRatio != nil {
			audioRatioMap[item.ModelName] = *item.AudioRatio
		}
		if item.AudioCompletionRatio != nil {
			audioCompletionRatioMap[item.ModelName] = *item.AudioCompletionRatio
		}
	}

	converted := make(map[string]any)

	if len(modelRatioMap) > 0 {
		ratioAny := make(map[string]any, len(modelRatioMap))
		for k, v := range modelRatioMap {
			ratioAny[k] = v
		}
		converted["model_ratio"] = ratioAny
	}

	if len(completionRatioMap) > 0 {
		compAny := make(map[string]any, len(completionRatioMap))
		for k, v := range completionRatioMap {
			compAny[k] = v
		}
		converted["completion_ratio"] = compAny
	}
	if len(cacheRatioMap) > 0 {
		converted["cache_ratio"] = valueMap(cacheRatioMap)
	}
	if len(createCacheRatioMap) > 0 {
		converted["create_cache_ratio"] = valueMap(createCacheRatioMap)
	}
	if len(imageRatioMap) > 0 {
		converted["image_ratio"] = valueMap(imageRatioMap)
	}
	if len(audioRatioMap) > 0 {
		converted["audio_ratio"] = valueMap(audioRatioMap)
	}
	if len(audioCompletionRatioMap) > 0 {
		converted["audio_completion_ratio"] = valueMap(audioCompletionRatioMap)
	}

	if len(modelPriceMap) > 0 {
		priceAny := make(map[string]any, len(modelPriceMap))
		for k, v := range modelPriceMap {
			priceAny[k] = v
		}
		converted["model_price"] = priceAny
	}
	if len(billingModeMap) > 0 {
		converted[billing_setting.BillingModeField] = valueMap(billingModeMap)
	}
	if len(billingExprMap) > 0 {
		converted[billing_setting.BillingExprField] = valueMap(billingExprMap)
	}

	return converted, nil
}

func FetchUpstreamRatios(c *gin.Context) {
	var req struct {
		dto.UpstreamRequest
		IncludeUnchanged bool `json:"include_unchanged"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.SysError("failed to bind upstream request: " + err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": i18n.T(c, i18n.MsgCommonInvalid_param_format)})
		return
	}

	if req.Timeout <= 0 {
		req.Timeout = defaultTimeoutSeconds
	}

	var upstreams []dto.UpstreamDTO

	if len(req.Upstreams) > 0 {
		for _, u := range req.Upstreams {
			if strings.HasPrefix(u.BaseURL, "http") {
				if u.Endpoint == "" {
					u.Endpoint = defaultEndpoint
				}
				u.BaseURL = strings.TrimRight(u.BaseURL, "/")
				upstreams = append(upstreams, u)
			}
		}
	} else if len(req.ChannelIDs) > 0 {
		intIds := make([]int, 0, len(req.ChannelIDs))
		for _, id64 := range req.ChannelIDs {
			intIds = append(intIds, int(id64))
		}
		dbChannels, err := model.GetChannelsByIds(intIds)
		if err != nil {
			logger.LogError(c.Request.Context(), "failed to query channels: "+err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": i18n.T(c, i18n.MsgRatioQuery_channel_failed)})
			return
		}
		for _, ch := range dbChannels {
			if base := ch.GetBaseURL(); strings.HasPrefix(base, "http") {
				upstreams = append(upstreams, dto.UpstreamDTO{
					ID:       ch.Id,
					Name:     ch.Name,
					BaseURL:  strings.TrimRight(base, "/"),
					Endpoint: "",
				})
			}
		}
	}

	if len(upstreams) == 0 {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": i18n.T(c, i18n.MsgRatioNo_valid_upstream)})
		return
	}

	// Per-channel alias resolvers (built once, shared by the fetch goroutines).
	// A nil resolver per channel is a no-op, so the goroutine may call apply
	// unconditionally.
	aliasResolvers := buildPriceSyncAliasResolvers(upstreams)

	var wg sync.WaitGroup
	ch := make(chan upstreamResult, len(upstreams))

	sem := make(chan struct{}, maxConcurrentFetches)

	// 使用受 SSRF 防护的客户端：在拨号时校验目标 IP，拦截内网/云元数据等私网地址。
	// 原先自建的 http.Transport + 自定义 DialContext 完全绕过了私网过滤，构成 SSRF 漏洞。
	client := service.GetSSRFProtectedHTTPClient()

	for _, chn := range upstreams {
		wg.Add(1)
		go func(chItem dto.UpstreamDTO) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			isOpenRouter := chItem.Endpoint == "openrouter"

			endpoint := chItem.Endpoint
			var fullURL string
			if isOpenRouter {
				fullURL = chItem.BaseURL + "/v1/models"
			} else if strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://") {
				fullURL = endpoint
			} else {
				if endpoint == "" {
					endpoint = defaultEndpoint
				} else if !strings.HasPrefix(endpoint, "/") {
					endpoint = "/" + endpoint
				}
				fullURL = chItem.BaseURL + endpoint
			}
			isModelsDev := isModelsDevAPIEndpoint(fullURL)

			uniqueName := chItem.Name
			if chItem.ID != 0 {
				uniqueName = fmt.Sprintf("%s(%d)", chItem.Name, chItem.ID)
			}

			ctx, cancel := context.WithTimeout(c.Request.Context(), time.Duration(req.Timeout)*time.Second)
			defer cancel()

			httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
			if err != nil {
				logger.LogWarn(c.Request.Context(), "build request failed: "+err.Error())
				ch <- upstreamResult{Name: uniqueName, Err: err.Error()}
				return
			}

			// OpenRouter requires Bearer token auth
			if isOpenRouter && chItem.ID != 0 {
				dbCh, err := model.GetChannelById(chItem.ID, true)
				if err != nil {
					ch <- upstreamResult{Name: uniqueName, Err: "failed to get channel key: " + err.Error()}
					return
				}
				key, _, apiErr := dbCh.GetNextEnabledKey()
				if apiErr != nil {
					ch <- upstreamResult{Name: uniqueName, Err: "failed to get enabled channel key: " + apiErr.Error()}
					return
				}
				if strings.TrimSpace(key) == "" {
					ch <- upstreamResult{Name: uniqueName, Err: "no API key configured for this channel"}
					return
				}
				httpReq.Header.Set("Authorization", "Bearer "+strings.TrimSpace(key))
			} else if isOpenRouter {
				ch <- upstreamResult{Name: uniqueName, Err: "OpenRouter requires a valid channel with API key"}
				return
			}

			// 简单重试：最多 3 次，指数退避
			var resp *http.Response
			var lastErr error
			for attempt := range 3 {
				resp, lastErr = client.Do(httpReq)
				if lastErr == nil {
					break
				}
				// 丢弃的响应必须就地关闭。net/http 约定 error 时 resp 通常为 nil，
				// 但 CheckRedirect 失败等路径会返回「非 nil resp + 非 nil err」，
				// 直接覆盖 resp 会把它的 Body 挂在那里，直到 GC 才有机会回收连接。
				if resp != nil {
					_ = resp.Body.Close()
					resp = nil
				}
				// 退避期间若调用方已断开（同步渠道价格通常耗时数十秒），继续重试
				// 纯属浪费上游配额，直接放弃。
				select {
				case <-c.Request.Context().Done():
					ch <- upstreamResult{Name: uniqueName, Err: c.Request.Context().Err().Error()}
					return
				case <-time.After(time.Duration(200*(1<<attempt)) * time.Millisecond):
				}
			}
			if lastErr != nil {
				logger.LogWarn(c.Request.Context(), "http error on "+chItem.Name+": "+lastErr.Error())
				ch <- upstreamResult{Name: uniqueName, Err: lastErr.Error()}
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				logger.LogWarn(c.Request.Context(), "non-200 from "+chItem.Name+": "+resp.Status)
				ch <- upstreamResult{Name: uniqueName, Err: resp.Status}
				return
			}

			// Content-Type 和响应体大小校验
			if ct := resp.Header.Get("Content-Type"); ct != "" && !strings.Contains(strings.ToLower(ct), "application/json") {
				logger.LogWarn(c.Request.Context(), "unexpected content-type from "+chItem.Name+": "+ct)
			}
			limited := io.LimitReader(resp.Body, maxRatioConfigBytes)
			bodyBytes, err := io.ReadAll(limited)
			if err != nil {
				logger.LogWarn(c.Request.Context(), "read response failed from "+chItem.Name+": "+err.Error())
				ch <- upstreamResult{Name: uniqueName, Err: err.Error()}
				return
			}

			// type3: OpenRouter /v1/models -> convert per-token pricing to ratios
			if isOpenRouter {
				converted, err := convertOpenRouterToRatioData(bytes.NewReader(bodyBytes))
				if err != nil {
					logger.LogWarn(c.Request.Context(), "OpenRouter parse failed from "+chItem.Name+": "+err.Error())
					ch <- upstreamResult{Name: uniqueName, Err: err.Error()}
					return
				}
				converted, _ = aliasResolvers[chItem.ID].apply(converted)
				ch <- upstreamResult{Name: uniqueName, Data: converted}
				return
			}

			// type4: models.dev /api.json -> convert provider model pricing to ratios
			if isModelsDev {
				converted, err := convertModelsDevToRatioData(bytes.NewReader(bodyBytes))
				if err != nil {
					logger.LogWarn(c.Request.Context(), "models.dev parse failed from "+chItem.Name+": "+err.Error())
					ch <- upstreamResult{Name: uniqueName, Err: err.Error()}
					return
				}
				converted, _ = aliasResolvers[chItem.ID].apply(converted)
				ch <- upstreamResult{Name: uniqueName, Data: converted}
				return
			}

			converted, err := parseUpstreamPricingPayload(bodyBytes)
			if err != nil {
				logger.LogWarn(c.Request.Context(), "unrecognized upstream pricing from "+chItem.Name+": "+err.Error())
				ch <- upstreamResult{Name: uniqueName, Err: err.Error()}
				return
			}

			converted, renames := aliasResolvers[chItem.ID].apply(converted)
			for _, r := range renames {
				logger.LogInfo(c.Request.Context(), "price sync alias resolved on "+uniqueName+": "+r)
			}
			ch <- upstreamResult{Name: uniqueName, Data: converted}
		}(chn)
	}

	wg.Wait()
	close(ch)

	localData, localInvalid := effectivePricingSyncData(getLocalPricingSyncData())

	var testResults []dto.TestResult
	var successfulChannels []struct {
		name string
		data map[string]any
	}
	var allInvalid []InvalidPricingValue
	skippedModels := make([]map[string]string, 0)

	for r := range ch {
		if r.Err != "" {
			testResults = append(testResults, dto.TestResult{
				Name:   r.Name,
				Status: "error",
				Error:  r.Err,
			})
		} else {
			testResults = append(testResults, dto.TestResult{
				Name:   r.Name,
				Status: "success",
			})
			// F-11: record (not ignore) any values the upstream returned that
			// cannot be trusted, so a corrupt price is reported alongside the
			// preview instead of silently disappearing.
			normalizedChannelData, channelInvalid := effectivePricingSyncData(r.Data)
			successfulChannels = append(successfulChannels, struct {
				name string
				data map[string]any
			}{name: r.Name, data: normalizedChannelData})

			allInvalid = append(allInvalid, channelInvalid...)
		}
	}

	differences := buildDifferences(localData, successfulChannels)
	type modelSyncPrices struct {
		Current   map[string]any            `json:"current"`
		Upstreams map[string]map[string]any `json:"upstreams"`
	}
	models := make(map[string]struct{}, len(differences))
	for name := range differences {
		models[name] = struct{}{}
	}
	if req.IncludeUnchanged {
		for _, channel := range successfulChannels {
			for _, field := range pricingSyncFields {
				for name := range valueMap(channel.data[field]) {
					models[name] = struct{}{}
				}
			}
		}
	}
	prices := make(map[string]modelSyncPrices, len(models))
	for name := range models {
		row := modelSyncPrices{Current: modelPricingSyncValues(localData, name), Upstreams: make(map[string]map[string]any)}
		expressionPriority := valueMap(localData[billing_setting.BillingModeField])[name] == billing_setting.BillingModeTieredExpr
		for _, channel := range successfulChannels {
			if valueMap(channel.data[billing_setting.BillingModeField])[name] == billing_setting.BillingModeTieredExpr {
				expressionPriority = true
				break
			}
		}
		for _, channel := range successfulChannels {
			candidate := modelPricingSyncValues(channel.data, name)
			if expressionPriority && candidate[billing_setting.BillingModeField] != billing_setting.BillingModeTieredExpr {
				continue
			}
			_, hasRatio := candidate["model_ratio"]
			_, hasPrice := candidate["model_price"]
			_, hasExpression := candidate[billing_setting.BillingExprField]
			if hasRatio || hasPrice || hasExpression {
				row.Upstreams[channel.name] = candidate
			}
		}
		if len(row.Upstreams) > 0 {
			prices[name] = row
		}
	}

	// F-11: surface any untrusted values explicitly so an operator can tell a
	// deliberately-unpriced model from a corrupted one. These are never applied
	// (they were dropped before reaching differences), only reported.
	invalidPrices := make([]InvalidPricingValue, 0, len(localInvalid)+len(allInvalid))
	invalidPrices = append(invalidPrices, localInvalid...)
	invalidPrices = append(invalidPrices, allInvalid...)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"differences":  differences,
			"prices":       prices,
			"test_results": testResults,
			"invalid_prices": gin.H{
				"count": len(invalidPrices),
				"items": invalidPrices,
			},
			"skipped_models": skippedModels,
		},
	})
}

func buildDifferences(localData map[string]any, successfulChannels []struct {
	name string
	data map[string]any
}) map[string]map[string]dto.DifferenceItem {
	differences := make(map[string]map[string]dto.DifferenceItem)
	localData, _ = effectivePricingSyncData(localData)
	normalizedChannels := make([]struct {
		name string
		data map[string]any
	}, 0, len(successfulChannels))
	for _, channel := range successfulChannels {
		channel.data, _ = effectivePricingSyncData(channel.data)
		normalizedChannels = append(normalizedChannels, channel)
	}
	successfulChannels = normalizedChannels

	allModels := make(map[string]struct{})

	for _, field := range pricingSyncFields {
		for modelName := range valueMap(localData[field]) {
			allModels[modelName] = struct{}{}
		}
	}

	for _, channel := range successfulChannels {
		for _, field := range pricingSyncFields {
			for modelName := range valueMap(channel.data[field]) {
				allModels[modelName] = struct{}{}
			}
		}
	}

	confidenceMap := make(map[string]map[string]bool)

	// 预处理阶段：检查pricing接口的可信度
	for _, channel := range successfulChannels {
		confidenceMap[channel.name] = make(map[string]bool)

		modelRatios := valueMap(channel.data["model_ratio"])
		completionRatios := valueMap(channel.data["completion_ratio"])

		if len(modelRatios) > 0 && len(completionRatios) > 0 {
			// 遍历所有模型，检查是否满足不可信条件
			for modelName := range allModels {
				// 默认为可信
				confidenceMap[channel.name][modelName] = true

				// 检查是否满足不可信条件：model_ratio为37.5且completion_ratio为1
				if modelRatioVal, ok := modelRatios[modelName]; ok {
					if completionRatioVal, ok := completionRatios[modelName]; ok {
						// 转换为float64进行比较
						modelRatioFloat, modelRatioOK := asFloat64(modelRatioVal)
						completionRatioFloat, completionRatioOK := asFloat64(completionRatioVal)
						if modelRatioOK && completionRatioOK && nearlyEqual(modelRatioFloat, 37.5) && nearlyEqual(completionRatioFloat, 1.0) {
							confidenceMap[channel.name][modelName] = false
						}
					}
				}
			}
		} else {
			// 如果不是从pricing接口获取的数据，则全部标记为可信
			for modelName := range allModels {
				confidenceMap[channel.name][modelName] = true
			}
		}
	}

	for modelName := range allModels {
		expressionPriority := valueMap(localData[billing_setting.BillingModeField])[modelName] == billing_setting.BillingModeTieredExpr
		for _, channel := range successfulChannels {
			if valueMap(channel.data[billing_setting.BillingModeField])[modelName] == billing_setting.BillingModeTieredExpr {
				expressionPriority = true
			}
		}
		for _, ratioType := range pricingSyncFields {
			if expressionPriority && numericPricingSyncFields[ratioType] {
				continue
			}
			var localValue any = nil
			if val, exists := valueMap(localData[ratioType])[modelName]; exists {
				localValue = normalizeSyncValue(ratioType, val)
			}

			upstreamValues := make(map[string]any)
			confidenceValues := make(map[string]bool)
			hasUpstreamValue := false
			hasDifference := false

			for _, channel := range successfulChannels {
				if expressionPriority && valueMap(channel.data[billing_setting.BillingModeField])[modelName] != billing_setting.BillingModeTieredExpr {
					continue
				}
				var upstreamValue any = nil

				if val, exists := valueMap(channel.data[ratioType])[modelName]; exists {
					upstreamValue = normalizeSyncValue(ratioType, val)
					hasUpstreamValue = true

					if localValue != nil && !valuesEqual(localValue, upstreamValue) {
						hasDifference = true
					} else if valuesEqual(localValue, upstreamValue) {
						upstreamValue = "same"
					}
				}
				if upstreamValue == nil && localValue == nil {
					upstreamValue = "same"
				}

				if localValue == nil && upstreamValue != nil && upstreamValue != "same" {
					hasDifference = true
				}

				upstreamValues[channel.name] = upstreamValue

				confidenceValues[channel.name] = confidenceMap[channel.name][modelName]
			}

			shouldInclude := false

			if localValue != nil {
				if hasDifference {
					shouldInclude = true
				}
			} else {
				if hasUpstreamValue {
					shouldInclude = true
				}
			}

			if shouldInclude {
				if differences[modelName] == nil {
					differences[modelName] = make(map[string]dto.DifferenceItem)
				}
				differences[modelName][ratioType] = dto.DifferenceItem{
					Current:    localValue,
					Upstreams:  upstreamValues,
					Confidence: confidenceValues,
				}
			}
		}
	}

	channelHasDiff := make(map[string]bool)
	for _, ratioMap := range differences {
		for _, item := range ratioMap {
			for chName, val := range item.Upstreams {
				if val != nil && val != "same" {
					channelHasDiff[chName] = true
				}
			}
		}
	}

	for modelName, ratioMap := range differences {
		for ratioType, item := range ratioMap {
			for chName := range item.Upstreams {
				if !channelHasDiff[chName] {
					delete(item.Upstreams, chName)
					delete(item.Confidence, chName)
				}
			}

			allSame := true
			for _, v := range item.Upstreams {
				if v != "same" {
					allSame = false
					break
				}
			}
			if len(item.Upstreams) == 0 || allSame {
				delete(ratioMap, ratioType)
			} else {
				differences[modelName][ratioType] = item
			}
		}

		if len(ratioMap) == 0 {
			delete(differences, modelName)
		}
	}

	return differences
}

func roundRatioValue(value float64) float64 {
	return math.Round(value*1e6) / 1e6
}

func isModelsDevAPIEndpoint(rawURL string) bool {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	if strings.ToLower(parsedURL.Hostname()) != modelsDevHost {
		return false
	}
	path := strings.TrimSuffix(parsedURL.Path, "/")
	if path == "" {
		path = "/"
	}
	return path == modelsDevPath
}

// convertOpenRouterToRatioData parses OpenRouter's /v1/models response and converts
// per-token USD pricing into the local ratio format.
// model_ratio = prompt_price_per_token * 1_000_000 * (USD / 1000)
//
//	since 1 ratio unit = $0.002/1K tokens and USD=500, the factor is 500_000
//
// completion_ratio = completion_price / prompt_price (output/input multiplier)
func convertOpenRouterToRatioData(reader io.Reader) (map[string]any, error) {
	var orResp struct {
		Data []struct {
			ID      string `json:"id"`
			Pricing struct {
				Prompt         string `json:"prompt"`
				Completion     string `json:"completion"`
				InputCacheRead string `json:"input_cache_read"`
			} `json:"pricing"`
		} `json:"data"`
	}

	if err := common.DecodeJson(reader, &orResp); err != nil {
		return nil, fmt.Errorf("failed to decode OpenRouter response: %w", err)
	}

	modelRatioMap := make(map[string]any)
	completionRatioMap := make(map[string]any)
	cacheRatioMap := make(map[string]any)

	for _, m := range orResp.Data {
		promptPrice, promptErr := strconv.ParseFloat(m.Pricing.Prompt, 64)
		completionPrice, compErr := strconv.ParseFloat(m.Pricing.Completion, 64)

		if promptErr != nil && compErr != nil {
			// Both unparseable — skip this model
			continue
		}

		// Treat parse errors as 0
		if promptErr != nil {
			promptPrice = 0
		}
		if compErr != nil {
			completionPrice = 0
		}

		// Negative values are sentinel values (e.g., -1 for dynamic/variable pricing) — skip
		if promptPrice < 0 || completionPrice < 0 {
			continue
		}

		if promptPrice == 0 && completionPrice == 0 {
			// Free model
			modelRatioMap[m.ID] = 0.0
			continue
		}
		if promptPrice <= 0 {
			// No meaningful prompt baseline, cannot derive ratios safely.
			continue
		}

		// Normal case: promptPrice > 0
		ratio := promptPrice * 1000 * ratio_setting.USD
		ratio = roundRatioValue(ratio)
		modelRatioMap[m.ID] = ratio

		compRatio := completionPrice / promptPrice
		compRatio = roundRatioValue(compRatio)
		completionRatioMap[m.ID] = compRatio

		// Convert input_cache_read to cache_ratio (= cache_read_price / prompt_price)
		if m.Pricing.InputCacheRead != "" {
			if cachePrice, err := strconv.ParseFloat(m.Pricing.InputCacheRead, 64); err == nil && cachePrice >= 0 {
				cacheRatio := cachePrice / promptPrice
				cacheRatio = roundRatioValue(cacheRatio)
				cacheRatioMap[m.ID] = cacheRatio
			}
		}
	}

	converted := make(map[string]any)
	if len(modelRatioMap) > 0 {
		converted["model_ratio"] = modelRatioMap
	}
	if len(completionRatioMap) > 0 {
		converted["completion_ratio"] = completionRatioMap
	}
	if len(cacheRatioMap) > 0 {
		converted["cache_ratio"] = cacheRatioMap
	}

	return converted, nil
}

type modelsDevProvider struct {
	// Doc 是 provider 官方文档地址，是官方身份准入的证据之一。
	Doc    string                    `json:"doc"`
	Models map[string]modelsDevModel `json:"models"`
}

type modelsDevModel struct {
	Cost modelsDevCost `json:"cost"`
}

type modelsDevCost struct {
	Input       *float64 `json:"input"`
	Output      *float64 `json:"output"`
	CacheRead   *float64 `json:"cache_read"`
	CacheWrite  *float64 `json:"cache_write"`
	InputAudio  *float64 `json:"input_audio"`
	OutputAudio *float64 `json:"output_audio"`
	// The three fields below have no counterpart among the six local ratio
	// fields, so they are not mapped into the ratio engine. They are kept as
	// raw catalogue facts for the pricing cards instead (see
	// ModelsDevPriceDimensions).
	Reasoning       *float64                `json:"reasoning"`
	ContextOver200K *modelsDevDimensionCost `json:"context_over_200k"`
	Tiers           []modelsDevTierEntry    `json:"tiers"`
}

// modelsDevDimensionCost is one models.dev price point, in USD per 1M tokens.
// Pointers keep "absent" distinct from a real zero price.
type modelsDevDimensionCost struct {
	Input       *float64 `json:"input,omitempty"`
	Output      *float64 `json:"output,omitempty"`
	CacheRead   *float64 `json:"cache_read,omitempty"`
	CacheWrite  *float64 `json:"cache_write,omitempty"`
	Reasoning   *float64 `json:"reasoning,omitempty"`
	InputAudio  *float64 `json:"input_audio,omitempty"`
	OutputAudio *float64 `json:"output_audio,omitempty"`
}

type modelsDevTierEntry struct {
	modelsDevDimensionCost
	Tier struct {
		Type string `json:"type"`
		Size int64  `json:"size"`
	} `json:"tier"`
}

type modelsDevTierDimension struct {
	Type string `json:"type,omitempty"`
	Size int64  `json:"size,omitempty"`
	modelsDevDimensionCost
}

// ModelsDevPriceDimensions keeps every price dimension models.dev publishes for
// one model. These are display facts only: tiered pricing, >200K context and
// reasoning-token prices cannot be expressed by the local ratio fields, so
// feeding them into the billing engine would silently misprice requests.
type ModelsDevPriceDimensions struct {
	Base            modelsDevDimensionCost   `json:"base"`
	ContextOver200K *modelsDevDimensionCost  `json:"context_over_200k,omitempty"`
	Tiers           []modelsDevTierDimension `json:"tiers,omitempty"`
}

type modelsDevCandidate struct {
	Provider    string
	Input       float64
	Output      *float64
	CacheRead   *float64
	CacheWrite  *float64
	InputAudio  *float64
	OutputAudio *float64
	// Cost is kept so the winning provider's full price dimensions (tiers,
	// long-context, reasoning) travel with the selected candidate. Deriving
	// them from a different provider would mix two vendors' prices in one card.
	Cost modelsDevCost
}

func cloneFloatPtr(v *float64) *float64 {
	if v == nil {
		return nil
	}
	out := *v
	return &out
}

func isValidNonNegativeCost(v float64) bool {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return false
	}
	return v >= 0
}

func buildModelsDevCandidate(provider string, cost modelsDevCost) (modelsDevCandidate, bool) {
	if cost.Input == nil {
		return modelsDevCandidate{}, false
	}

	input := *cost.Input
	if !isValidNonNegativeCost(input) {
		return modelsDevCandidate{}, false
	}

	var output *float64
	if cost.Output != nil {
		if !isValidNonNegativeCost(*cost.Output) {
			return modelsDevCandidate{}, false
		}
		output = cloneFloatPtr(cost.Output)
	}

	// input=0/output>0 cannot be transformed into local ratio.
	if input == 0 && output != nil && *output > 0 {
		return modelsDevCandidate{}, false
	}

	var cacheRead *float64
	if cost.CacheRead != nil && isValidNonNegativeCost(*cost.CacheRead) {
		cacheRead = cloneFloatPtr(cost.CacheRead)
	}

	var cacheWrite *float64
	if cost.CacheWrite != nil && isValidNonNegativeCost(*cost.CacheWrite) {
		cacheWrite = cloneFloatPtr(cost.CacheWrite)
	}

	var inputAudio *float64
	if cost.InputAudio != nil && isValidNonNegativeCost(*cost.InputAudio) {
		inputAudio = cloneFloatPtr(cost.InputAudio)
	}

	var outputAudio *float64
	if cost.OutputAudio != nil && isValidNonNegativeCost(*cost.OutputAudio) {
		outputAudio = cloneFloatPtr(cost.OutputAudio)
	}

	return modelsDevCandidate{
		Provider:    provider,
		Input:       input,
		Output:      output,
		CacheRead:   cacheRead,
		CacheWrite:  cacheWrite,
		InputAudio:  inputAudio,
		OutputAudio: outputAudio,
		Cost:        cost,
	}, true
}

func shouldReplaceModelsDevCandidate(current, next modelsDevCandidate) bool {
	// 价格高低、维度完整度和更新时间都不参与官方价来源选择。调用方已按 provider
	// 名称排序并先做官方身份准入，因此首个合格原厂来源稳定胜出；这里只保留
	// 一个与价格无关的全序兜底，避免未来调用顺序变化时破坏确定性。
	if next.Provider == current.Provider {
		return false
	}
	return next.Provider < current.Provider
}

// convertModelsDevToRatioData parses models.dev /api.json and converts
// provider pricing metadata into local ratio format.
// models.dev costs are USD per 1M tokens:
//
//	model_ratio             = input_cost_per_1M / 2
//	completion_ratio        = output_cost / input_cost
//	cache_ratio             = cache_read_cost / input_cost
//	create_cache_ratio      = cache_write_cost / input_cost
//	audio_ratio             = input_audio_cost / input_cost
//	audio_completion_ratio  = output_audio_cost / input_audio_cost
//
// reasoning, context_over_200k and tiers have no local ratio field and are
// dropped. Duplicate model keys across providers are resolved only among
// official providers of that model family: the first qualified source wins in
// deterministic provider order. Price is never a tie-breaker and a reseller's
// cheaper quote cannot enter the official preset. If only zero-priced official
// candidates exist, a zero ratio is kept.
func convertModelsDevToRatioData(reader io.Reader) (map[string]any, error) {
	converted, _, err := parseModelsDevPricing(reader)
	return converted, err
}

// parseModelsDevPricing decodes models.dev /api.json once and returns both the
// local ratio map and the complete price dimensions. A single decode matters:
// the catalogue is several MB and both the admin preset editor and the plaza
// reference prices refresh it in the background.
func parseModelsDevPricing(reader io.Reader) (map[string]any, map[string]ModelsDevPriceDimensions, error) {
	var upstreamData map[string]modelsDevProvider
	if err := common.DecodeJson(reader, &upstreamData); err != nil {
		return nil, nil, fmt.Errorf("failed to decode models.dev response: %w", err)
	}
	if len(upstreamData) == 0 {
		return nil, nil, fmt.Errorf("empty models.dev response")
	}
	dimensions := make(map[string]ModelsDevPriceDimensions)

	providers := make([]string, 0, len(upstreamData))
	for provider := range upstreamData {
		providers = append(providers, provider)
	}
	sort.Strings(providers)

	selectedCandidates := make(map[string]modelsDevCandidate)
	for _, provider := range providers {
		providerData := upstreamData[provider]
		if len(providerData.Models) == 0 {
			continue
		}

		modelNames := make([]string, 0, len(providerData.Models))
		for modelName := range providerData.Models {
			modelNames = append(modelNames, modelName)
		}
		sort.Strings(modelNames)

		for _, modelName := range modelNames {
			// 与 service 层 P1 准入完全一致：provider 必须是官方 Provider，
			// 且必须是该模型家族的原厂。经销商/云托管/聚合商即使价格更低、
			// 维度更全，也没有资格进入官方倍率预设。
			if !service.OfficialPriceEligible(provider, providerData.Doc, modelName) {
				continue
			}
			candidate, ok := buildModelsDevCandidate(provider, providerData.Models[modelName].Cost)
			if !ok {
				continue
			}
			current, exists := selectedCandidates[modelName]
			if !exists || shouldReplaceModelsDevCandidate(current, candidate) {
				selectedCandidates[modelName] = candidate
			}
		}
	}

	if len(selectedCandidates) == 0 {
		return nil, nil, fmt.Errorf("no valid models.dev pricing entries found")
	}

	// models.dev keys are "provider/model" and use dots for version numbers
	// (bytedance/seedream-4.0), while site models use channel-shaped names.
	// Publish normalized aliases alongside the original keys so a station name
	// can hit its catalogue price. Real upstream keys always win over aliases.
	for alias, candidate := range modelsDevAliasCandidates(selectedCandidates) {
		selectedCandidates[alias] = candidate
	}

	modelRatioMap := make(map[string]any)
	completionRatioMap := make(map[string]any)
	cacheRatioMap := make(map[string]any)
	createCacheRatioMap := make(map[string]any)
	audioRatioMap := make(map[string]any)
	audioCompletionRatioMap := make(map[string]any)

	for modelName, candidate := range selectedCandidates {
		if dims, ok := dimensionsFromModelsDevCost(candidate.Cost); ok {
			dimensions[modelName] = dims
		}
		if candidate.Input == 0 {
			modelRatioMap[modelName] = 0.0
			continue
		}

		modelRatio := candidate.Input * float64(ratio_setting.USD) / modelsDevInputCostRatioBase
		modelRatioMap[modelName] = roundRatioValue(modelRatio)

		if candidate.Output != nil {
			completionRatio := *candidate.Output / candidate.Input
			completionRatioMap[modelName] = roundRatioValue(completionRatio)
		}

		if candidate.CacheRead != nil {
			cacheRatio := *candidate.CacheRead / candidate.Input
			cacheRatioMap[modelName] = roundRatioValue(cacheRatio)
		}

		if candidate.CacheWrite != nil {
			createCacheRatio := *candidate.CacheWrite / candidate.Input
			createCacheRatioMap[modelName] = roundRatioValue(createCacheRatio)
		}

		// Audio prices are USD per 1M tokens like the text dimensions. The
		// local model relates audio output to audio input, so
		// audio_completion_ratio is derived from output_audio/input_audio.
		if candidate.InputAudio != nil {
			audioRatio := *candidate.InputAudio / candidate.Input
			audioRatioMap[modelName] = roundRatioValue(audioRatio)
			if candidate.OutputAudio != nil && *candidate.InputAudio > 0 {
				audioCompletionRatio := *candidate.OutputAudio / *candidate.InputAudio
				audioCompletionRatioMap[modelName] = roundRatioValue(audioCompletionRatio)
			}
		}
	}

	converted := make(map[string]any)
	if len(modelRatioMap) > 0 {
		converted["model_ratio"] = modelRatioMap
	}
	if len(completionRatioMap) > 0 {
		converted["completion_ratio"] = completionRatioMap
	}
	if len(cacheRatioMap) > 0 {
		converted["cache_ratio"] = cacheRatioMap
	}
	if len(createCacheRatioMap) > 0 {
		converted["create_cache_ratio"] = createCacheRatioMap
	}
	if len(audioRatioMap) > 0 {
		converted["audio_ratio"] = audioRatioMap
	}
	if len(audioCompletionRatioMap) > 0 {
		converted["audio_completion_ratio"] = audioCompletionRatioMap
	}
	return converted, dimensions, nil
}

// dimensionsFromModelsDevCost keeps the full price card for models that expose
// a dimension the six local ratio fields cannot express. Plain input/output
// models are already fully described by their ratios, so they are omitted to
// keep the dimension payload small.
func dimensionsFromModelsDevCost(cost modelsDevCost) (ModelsDevPriceDimensions, bool) {
	base := modelsDevDimensionCost{
		Input:       cost.Input,
		Output:      cost.Output,
		CacheRead:   cost.CacheRead,
		CacheWrite:  cost.CacheWrite,
		Reasoning:   cost.Reasoning,
		InputAudio:  cost.InputAudio,
		OutputAudio: cost.OutputAudio,
	}
	dims := ModelsDevPriceDimensions{Base: base, ContextOver200K: cost.ContextOver200K}
	for _, tier := range cost.Tiers {
		dims.Tiers = append(dims.Tiers, modelsDevTierDimension{
			Type:                   tier.Tier.Type,
			Size:                   tier.Tier.Size,
			modelsDevDimensionCost: tier.modelsDevDimensionCost,
		})
	}
	hasExtra := base.Reasoning != nil || cost.ContextOver200K != nil || len(dims.Tiers) > 0
	return dims, hasExtra
}

// modelsDevAliasCandidates derives site-shaped aliases for the winning keys.
// Aliases are collected into a separate map first: inserting into a map while
// ranging over it has unspecified iteration behavior, and an alias that is
// itself an upstream key must never replace that key's own candidate.
func modelsDevAliasCandidates(selected map[string]modelsDevCandidate) map[string]modelsDevCandidate {
	aliases := make(map[string]modelsDevCandidate)
	names := make([]string, 0, len(selected))
	for name := range selected {
		names = append(names, name)
	}
	// Deterministic order: two providers may produce the same alias, and a map
	// range would make the winner depend on Go's randomized iteration order.
	sort.Strings(names)
	for _, name := range names {
		candidate := selected[name]
		base := name
		if slash := strings.LastIndex(name, "/"); slash >= 0 && slash < len(name)-1 {
			base = name[slash+1:]
		}
		for _, alias := range []string{
			base,
			strings.ReplaceAll(base, ".", "-"),
			strings.ToLower(base),
			strings.ToLower(strings.ReplaceAll(base, ".", "-")),
		} {
			if alias == "" || alias == name {
				continue
			}
			if _, isUpstreamKey := selected[alias]; isUpstreamKey {
				continue
			}
			if _, taken := aliases[alias]; taken {
				continue
			}
			aliases[alias] = candidate
		}
	}
	return aliases
}

// ---------------------------------------------------------------------------
// Plaza official-price reference
//
// The model plaza shows a "pricing source" (official preset / models.dev
// preset / custom channel). To render the discount badge it needs the
// official reference price next to the platform price. These helpers fetch
// a built-in preset's per-model ratio map once and cache it, so /api/pricing
// can attach the official reference without hitting upstream on every call.
// ---------------------------------------------------------------------------

type presetRatioCacheEntry struct {
	data      map[string]map[string]float64
	fetchedAt time.Time
}

var (
	presetRatioCacheMu  sync.Mutex
	presetRatioCache    = map[int]*presetRatioCacheEntry{}
	presetRatioCacheTTL = 10 * time.Minute

	// presetRefreshMu guards presetRefreshing and serializes the in-flight
	// refresh of a single preset so concurrent callers coalesce into one fetch.
	presetRefreshMu sync.Mutex
	// presetRefreshing maps a presetID to a channel that is closed once its
	// background refresh completes. A present key means a refresh is in flight.
	presetRefreshing = map[int]chan struct{}{}

	// presetDimensions holds the full models.dev price dimensions (tiered,
	// >200K context, reasoning) captured by the last preset fetch. They are
	// read-only display facts and never enter the ratio/billing engine.
	presetDimensionsMu sync.RWMutex
	presetDimensions   = map[int]map[string]ModelsDevPriceDimensions{}
)

func setPresetDimensions(presetID int, dimensions map[string]ModelsDevPriceDimensions) {
	presetDimensionsMu.Lock()
	presetDimensions[presetID] = dimensions
	presetDimensionsMu.Unlock()
}

// GetPresetPriceDimensions returns a snapshot of the per-model price
// dimensions captured from a built-in preset. Non-models.dev presets have no
// such data and return an empty map.
func GetPresetPriceDimensions(presetID int) map[string]ModelsDevPriceDimensions {
	presetDimensionsMu.RLock()
	defer presetDimensionsMu.RUnlock()
	source := presetDimensions[presetID]
	result := make(map[string]ModelsDevPriceDimensions, len(source))
	for name, dimensions := range source {
		result[name] = dimensions
	}
	return result
}

// GetPresetModelRatios returns normalized per-model ratio maps for a built-in
// pricing preset (official -100 or models.dev -101): model -> field -> ratio.
// Results are cached for presetRatioCacheTTL. A failed fetch returns an empty
// map (fail-soft) so the plaza still renders platform prices.
//
// The returned map is always a fresh copy, never the cached instance itself.
// Several callers merge a second preset's entries into the result to fill gaps
// (the plaza's resolveOfficialPrices and the post-channel-sync official price
// auto-fill); handing out the cached map let them graft entries into it, which
// corrupted the admin preset editor, made the two presets converge, and raced
// on a map shared by every concurrent request. Copying on the way out makes the
// cache structurally read-only, so a caller cannot corrupt it no matter what it
// does with the result.
//
// The per-model inner maps are shared rather than deep-copied: they are treated
// as immutable values, and copying them would allocate a full preset per call on
// the pricing hot path.
//
// Caching is stale-while-revalidate so the /api/pricing response never blocks on
// the upstream fetch. The upstream presets (models.dev / basellm.github.io) can
// take several seconds to respond, and the cache starts empty on every process
// start — without SWR, the first visitor after a restart (or after the 10-minute
// TTL lapses) pays that latency and the pricing page appears to hang. When the
// entry is merely stale we hand back the cached copy immediately and refresh it
// in the background; only a truly absent entry blocks, and even then just once
// (subsequent callers find the now-warm cache). WarmPresetRatios() pre-fetches
// both presets at process start so the very first request is never cold.
func GetPresetModelRatios(presetID int) map[string]map[string]float64 {
	presetRatioCacheMu.Lock()
	entry, ok := presetRatioCache[presetID]
	if ok && time.Since(entry.fetchedAt) < presetRatioCacheTTL {
		data := clonePresetModelRatios(entry.data)
		presetRatioCacheMu.Unlock()
		return data
	}
	if ok {
		// Stale but present: serve it now, refresh asynchronously.
		data := clonePresetModelRatios(entry.data)
		presetRatioCacheMu.Unlock()
		ensurePresetFreshAsync(presetID)
		return data
	}
	presetRatioCacheMu.Unlock()

	// Truly cold entry: fetch it now, coalescing with any in-flight prewarm so
	// we never issue two simultaneous fetches for the same preset. After this
	// returns the cache is warm and every later call is instant.
	doRefreshPreset(presetID)

	presetRatioCacheMu.Lock()
	entry = presetRatioCache[presetID]
	presetRatioCacheMu.Unlock()
	if entry == nil {
		// fetchPresetModelRatios failed; fail-soft with an empty map.
		return map[string]map[string]float64{}
	}

	// Warm the sibling preset too, so resolveOfficialPrices' gap-fill lookup is
	// never the cold (blocking) one.
	ensurePresetFreshAsync(siblingPresetID(presetID))
	return clonePresetModelRatios(entry.data)
}

// getPresetModelRatiosNonBlocking returns the cached preset for a caller that
// must never block on the upstream fetch — currently only the /api/pricing hot
// path (resolveOfficialPrices).
//
// Behavior:
//   - fresh or stale entry: return the cached copy; a stale one also triggers a
//     background refresh (stale-while-revalidate).
//   - no entry (cold, e.g. seconds after a process start): kick off a
//     background refresh and return an empty map immediately. The plaza treats
//     missing official prices as "show the platform price" (its documented
//     fail-soft behavior, identical to a failed upstream fetch), so the pricing
//     page renders fast instead of hanging on a slow models.dev response. The
//     background refresh (plus the startup prewarm) fills the cache in, so
//     subsequent loads carry the official reference/discount again.
func getPresetModelRatiosNonBlocking(presetID int) map[string]map[string]float64 {
	presetRatioCacheMu.Lock()
	entry, ok := presetRatioCache[presetID]
	if !ok {
		presetRatioCacheMu.Unlock()
		ensurePresetFreshAsync(presetID)
		return map[string]map[string]float64{}
	}
	data := clonePresetModelRatios(entry.data)
	stale := time.Since(entry.fetchedAt) >= presetRatioCacheTTL
	empty := len(entry.data) == 0
	presetRatioCacheMu.Unlock()
	if stale || empty {
		ensurePresetFreshAsync(presetID)
	}
	return data
}

// siblingPresetID returns the other built-in preset: official <-> models.dev.
func siblingPresetID(presetID int) int {
	if presetID == officialRatioPresetID {
		return modelsDevPresetID
	}
	return officialRatioPresetID
}

// ensurePresetFreshAsync triggers a background refresh of presetID without
// blocking the caller. It coalesces concurrent refreshes of the same preset:
// if one is already in flight, the goroutine simply waits for it to finish.
func ensurePresetFreshAsync(presetID int) {
	go doRefreshPreset(presetID)
}

func doRefreshPreset(presetID int) {
	presetRefreshMu.Lock()
	if ch, inFlight := presetRefreshing[presetID]; inFlight {
		// A refresh is already running; reuse its result and avoid a second fetch.
		presetRefreshMu.Unlock()
		<-ch
		return
	}
	done := make(chan struct{})
	presetRefreshing[presetID] = done
	presetRefreshMu.Unlock()

	data := fetchPresetModelRatios(presetID)
	storePresetRatioRefresh(presetID, data, time.Now())

	// Always release the in-flight marker, including when the fetch returns
	// an empty result. Waiters must not remain blocked forever.
	presetRefreshMu.Lock()
	delete(presetRefreshing, presetID)
	close(done)
	presetRefreshMu.Unlock()
}

// storePresetRatioRefresh publishes only a successful, non-empty preset fetch.
// A failed refresh must preserve both the last-known-good data AND its original
// fetchedAt: advancing fetchedAt on failure renews the TTL of stale prices and
// can make an obsolete official price appear fresh indefinitely.
func storePresetRatioRefresh(presetID int, data map[string]map[string]float64, fetchedAt time.Time) {
	if len(data) == 0 {
		return
	}
	presetRatioCacheMu.Lock()
	defer presetRatioCacheMu.Unlock()
	presetRatioCache[presetID] = &presetRatioCacheEntry{
		data:      clonePresetModelRatios(data),
		fetchedAt: fetchedAt,
	}
}

// WarmPresetRatios proactively refreshes both built-in pricing presets in the
// background so the first /api/pricing request after a process start does not
// block on an external fetch. It is fire-and-forget and safe to call once at
// startup.
func WarmPresetRatios() {
	ensurePresetFreshAsync(officialRatioPresetID)
	ensurePresetFreshAsync(modelsDevPresetID)
}

// clonePresetModelRatios copies the outer map so callers may mutate the result
// without writing into the process-wide preset cache.
func clonePresetModelRatios(source map[string]map[string]float64) map[string]map[string]float64 {
	clone := make(map[string]map[string]float64, len(source))
	for modelName, ratios := range source {
		clone[modelName] = ratios
	}
	return clone
}

// RefreshPresetModelRatios forces a re-fetch on the next call (used by the
// admin "sync" action so the plaza reflects the latest upstream prices). The
// next GetPresetModelRatios call will perform that blocking re-fetch, and we
// also kick a background refresh so subsequent loads are warm.
func RefreshPresetModelRatios(presetID int) {
	presetRatioCacheMu.Lock()
	delete(presetRatioCache, presetID)
	presetRatioCacheMu.Unlock()
	ensurePresetFreshAsync(presetID)
}

// GetPresetPrices returns a built-in pricing preset's per-model reference
// ratios for the admin pricing editor: `preset=official` (官方定价预设, -100)
// or `preset=models.dev` (models.dev 定价预设, -101). Pass `refresh=1` to
// force a re-fetch from upstream instead of serving the cached copy.
// GET /api/ratio_sync/preset_prices?preset=official|models.dev[&refresh=1]
func GetPresetPrices(c *gin.Context) {
	presetID := officialRatioPresetID
	presetName := "official"
	if c.Query("preset") == "models.dev" {
		presetID = modelsDevPresetID
		presetName = "models.dev"
	}
	if c.Query("refresh") == "1" {
		RefreshPresetModelRatios(presetID)
	}
	c.JSON(200, gin.H{
		"success": true,
		"data": gin.H{
			"preset": presetName,
			"prices": GetPresetModelRatios(presetID),
			// Extra price dimensions the ratio model cannot express. Empty for
			// the basellm preset; additive so older clients ignore it.
			"dimensions": GetPresetPriceDimensions(presetID),
		},
	})
}

func fetchPresetModelRatios(presetID int) map[string]map[string]float64 {
	raw, err := fetchPresetRaw(presetID)
	if err != nil {
		logger.LogWarn(context.Background(),
			fmt.Sprintf("fetch preset %d failed: %v", presetID, err))
		return map[string]map[string]float64{}
	}
	result := normalizePresetRatios(raw)
	mergeExprDerivedRatios(raw, result)
	return result
}

// exprPriceVars lists billing-expression variables that have an official
// price counterpart in ratio space. Variables without a ratio field
// (img_cr, img_o) are not collected.
var exprPriceVars = map[string]bool{
	"p": true, "c": true, "cr": true, "cc": true, "cc1h": true,
	"img": true, "ai": true, "ao": true,
}

// firstTierCostExpression returns the cost expression of the first tier(...)
// call in a billing expression. Ternary branches are evaluated in order, so
// the first branch (typically the short-context tier) provides the reference
// coefficients.
func firstTierCostExpression(expr string) (string, bool) {
	start := strings.Index(expr, "tier(")
	if start < 0 {
		return "", false
	}
	open := start + len("tier(")
	depth := 1
	for i := open; i < len(expr); i++ {
		switch expr[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return expr[open:i], true
			}
		}
	}
	return "", false
}

// splitTopLevel splits s on sep at parenthesis depth zero.
func splitTopLevel(s string, sep byte) []string {
	parts := []string{}
	depth := 0
	last := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case sep:
			if depth == 0 {
				parts = append(parts, s[last:i])
				last = i + 1
			}
		}
	}
	return append(parts, s[last:])
}

// termCoefficient extracts the variable coefficient from one additive term
// of a tier cost expression ("p * 0.57", "0.57 * p", or a bare variable).
func termCoefficient(term string) (string, float64, bool) {
	term = strings.TrimSpace(term)
	if term == "" {
		return "", 0, false
	}
	factor, rest, found := strings.Cut(term, "*")
	if !found {
		if exprPriceVars[term] {
			return term, 1, true
		}
		return "", 0, false
	}
	factor = strings.TrimSpace(factor)
	rest = strings.TrimSpace(rest)
	if v, err := strconv.ParseFloat(factor, 64); err == nil && exprPriceVars[rest] {
		return rest, v, true
	}
	if v, err := strconv.ParseFloat(rest, 64); err == nil && exprPriceVars[factor] {
		return factor, v, true
	}
	return "", 0, false
}

// deriveExprPriceRatios converts a tiered billing expression (coefficients
// are USD per 1M tokens) into new-api ratio-space fields so expression-based
// presets still expose per-dimension official prices. Following the
// $2-per-1M baseline: model_ratio = p/2 and each dimension ratio is the
// dimension coefficient divided by the input coefficient, so that
// base×dimension_ratio reproduces the coefficient. Claude's separate 1-hour
// cache-write coefficient (cc1h) is kept as create_cache_1h_ratio so it can be
// shown alongside the 5-minute write (cc). A fixed(amount) expression maps
// directly to model_price.
func deriveExprPriceRatios(expr string) map[string]float64 {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "" {
		return nil
	}
	if _, rest, found := strings.Cut(trimmed, "fixed("); found {
		arg, _, found := strings.Cut(rest, ")")
		if found {
			if v, err := strconv.ParseFloat(strings.TrimSpace(arg), 64); err == nil && v > 0 {
				return map[string]float64{"model_price": v}
			}
		}
	}
	tierArg, ok := firstTierCostExpression(trimmed)
	if !ok {
		return nil
	}
	parts := splitTopLevel(tierArg, ',')
	if len(parts) < 2 {
		return nil
	}
	costExpr := strings.Join(parts[1:], ",")
	coefficients := map[string]float64{}
	for _, term := range splitTopLevel(costExpr, '+') {
		name, value, ok := termCoefficient(term)
		if ok && value > 0 {
			coefficients[name] = value
		}
	}
	input := coefficients["p"]
	if input <= 0 {
		return nil
	}
	derived := map[string]float64{"model_ratio": input / 2}
	for _, pair := range []struct{ variable, field string }{
		{"c", "completion_ratio"},
		{"cr", "cache_ratio"},
		{"cc", "create_cache_ratio"},
		{"cc1h", "create_cache_1h_ratio"},
		{"img", "image_ratio"},
		{"ai", "audio_ratio"},
	} {
		if v := coefficients[pair.variable]; v > 0 {
			derived[pair.field] = v / input
		}
	}
	// The billing engine prices audio output as
	// base × audio_ratio × audio_completion_ratio, so the ratio must make
	// that product reproduce the ao coefficient.
	if ai := coefficients["ai"]; ai > 0 {
		if ao := coefficients["ao"]; ao > 0 {
			derived["audio_completion_ratio"] = ao / ai
		}
	}
	return derived
}

// mergeExprDerivedRatios fills in ratio fields derived from billing_expr for
// models without a numeric model_ratio in the raw preset (the official
// preset ships expression-based pricing only). Numeric fields already
// present in the normalized preset always win.
func mergeExprDerivedRatios(raw map[string]any, result map[string]map[string]float64) {
	exprMap, ok := raw["billing_expr"].(map[string]any)
	if !ok {
		return
	}
	for name, value := range exprMap {
		expr, ok := value.(string)
		if !ok {
			continue
		}
		entry := result[name]
		if entry != nil && entry["model_ratio"] != 0 {
			continue
		}
		derived := deriveExprPriceRatios(expr)
		if len(derived) == 0 {
			continue
		}
		if entry == nil {
			entry = map[string]float64{}
		}
		for field, v := range derived {
			if _, exists := entry[field]; !exists {
				entry[field] = v
			}
		}
		result[name] = entry
	}
}

func fetchPresetRaw(presetID int) (map[string]any, error) {
	var endpoint string
	if presetID == modelsDevPresetID {
		endpoint = modelsDevPresetBaseURL + modelsDevPath
	} else {
		endpoint = officialRatioPresetBaseURL + officialRatioPresetEndpoint
	}

	client := &http.Client{Timeout: presetFetchTimeoutSeconds * time.Second}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		// The server process may inherit a stale proxy configuration
		// (proxyconnect refused / handshake timeout). Retry once with a
		// direct connection — these preset endpoints are public URLs.
		// 先关闭首次响应（R1：被覆盖丢弃的 resp 必须就地关闭，否则连接泄漏）。
		// 注意 client.Do 在少数情况下会同时返回非 nil 的 resp 与 err。
		if resp != nil {
			resp.Body.Close()
		}
		direct := &http.Client{
			Timeout:   presetFetchTimeoutSeconds * time.Second,
			Transport: &http.Transport{Proxy: nil},
		}
		resp, err = direct.Do(req)
		if err != nil {
			return nil, err
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("preset %d returned %s", presetID, resp.Status)
	}
	limited := io.LimitReader(resp.Body, maxRatioConfigBytes)
	bodyBytes, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}

	if presetID == modelsDevPresetID {
		converted, dimensions, err := parseModelsDevPricing(bytes.NewReader(bodyBytes))
		if err == nil {
			setPresetDimensions(presetID, dimensions)
		}
		return converted, err
	}
	return parseOfficialRatioConfig(bodyBytes)
}

func parseOfficialRatioConfig(bodyBytes []byte) (map[string]any, error) {
	var type1Data map[string]any
	if err := common.Unmarshal(bodyBytes, &type1Data); err == nil && isRatioFieldMap(type1Data) {
		return type1Data, nil
	}
	// Some endpoints wrap the ratio map in { success, data }.
	var wrapped struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
		Message string          `json:"message"`
	}
	if err := common.DecodeJson(bytes.NewReader(bodyBytes), &wrapped); err != nil {
		return nil, err
	}
	if err := common.Unmarshal(wrapped.Data, &type1Data); err != nil {
		return nil, err
	}
	if !isRatioFieldMap(type1Data) {
		return nil, fmt.Errorf("official preset has no ratio fields")
	}
	return type1Data, nil
}

func isRatioFieldMap(data map[string]any) bool {
	for _, field := range pricingSyncFields {
		if _, ok := data[field]; ok {
			return true
		}
	}
	return false
}

func normalizePresetRatios(raw map[string]any) map[string]map[string]float64 {
	result := map[string]map[string]float64{}
	for field, value := range raw {
		modelMap, ok := value.(map[string]any)
		if !ok {
			if mm, ok2 := value.(map[string]float64); ok2 {
				for model, ratio := range mm {
					if _, exists := result[model]; !exists {
						result[model] = map[string]float64{}
					}
					result[model][field] = ratio
				}
			}
			continue
		}
		for model, ratioVal := range modelMap {
			ratio, ok := asFloat64(ratioVal)
			if !ok {
				continue
			}
			if _, exists := result[model]; !exists {
				result[model] = map[string]float64{}
			}
			result[model][field] = ratio
		}
	}
	return result
}

func GetSyncableChannels(c *gin.Context) {
	channels, err := model.GetAllChannels(0, 0, true, false)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	var syncableChannels []dto.SyncableChannel
	for _, channel := range channels {
		if channel.GetBaseURL() != "" {
			syncableChannels = append(syncableChannels, dto.SyncableChannel{
				ID:      channel.Id,
				Name:    channel.Name,
				BaseURL: channel.GetBaseURL(),
				Status:  channel.Status,
				Type:    channel.Type,
			})
		}
	}

	syncableChannels = append(syncableChannels, dto.SyncableChannel{
		ID:      officialRatioPresetID,
		Name:    officialRatioPresetName,
		BaseURL: officialRatioPresetBaseURL,
		Status:  1,
	})

	syncableChannels = append(syncableChannels, dto.SyncableChannel{
		ID:      modelsDevPresetID,
		Name:    modelsDevPresetName,
		BaseURL: modelsDevPresetBaseURL,
		Status:  1,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    syncableChannels,
	})
}
