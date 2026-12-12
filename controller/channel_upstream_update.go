package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/i18n"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/jsplugin"
	"github.com/uter-ai/uter/relay/channel/advancedcustom"
	"github.com/uter-ai/uter/relay/channel/gemini"
	"github.com/uter-ai/uter/relay/channel/ollama"
	"github.com/uter-ai/uter/relay/channel/providerplugin"
	relaycommon "github.com/uter-ai/uter/relay/common"
	relayconstant "github.com/uter-ai/uter/relay/constant"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/relaykit/types"
	"github.com/uter-ai/uter/service"

	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
)

const (
	channelUpstreamModelUpdateTaskDefaultIntervalMinutes  = 30
	channelUpstreamModelUpdateTaskBatchSize               = 100
	channelUpstreamModelUpdateMinCheckIntervalSeconds     = 300
	channelUpstreamModelUpdateNotifySuppressWindowSeconds = 86400
	channelUpstreamModelUpdateNotifyMaxChannelDetails     = 8
	channelUpstreamModelUpdateNotifyMaxModelDetails       = 12
	channelUpstreamModelUpdateNotifyMaxFailedChannelIDs   = 10
)

// ErrBailianWorkspaceEndpointRequired is returned when a Bailian channel still
// points at the web console instead of the workspace-scoped Model Studio API.
var ErrBailianWorkspaceEndpointRequired = errors.New("bailian workspace endpoint is required")

var channelUpstreamModelUpdateSelectFields = []string{
	"id",
	"name",
	"type",
	"key",
	"status",
	"base_url",
	"models",
	"model_mapping",
	"settings",
	"setting",
	"other",
	"group",
	"priority",
	"weight",
	"tag",
	"channel_info",
	"header_override",
}

var channelUpstreamModelUpdateNotifyState = struct {
	sync.Mutex
	lastNotifiedAt      int64
	lastChangedChannels int
	lastFailedChannels  int
}{}

type applyChannelUpstreamModelUpdatesRequest struct {
	ID           int      `json:"id"`
	AddModels    []string `json:"add_models"`
	RemoveModels []string `json:"remove_models"`
	IgnoreModels []string `json:"ignore_models"`
}

type applyAllChannelUpstreamModelUpdatesResult struct {
	ChannelID             int      `json:"channel_id"`
	ChannelName           string   `json:"channel_name"`
	AddedModels           []string `json:"added_models"`
	RemovedModels         []string `json:"removed_models"`
	RemainingModels       []string `json:"remaining_models"`
	RemainingRemoveModels []string `json:"remaining_remove_models"`
}

type detectChannelUpstreamModelUpdatesResult struct {
	ChannelID       int      `json:"channel_id"`
	ChannelName     string   `json:"channel_name"`
	AddModels       []string `json:"add_models"`
	RemoveModels    []string `json:"remove_models"`
	LastCheckTime   int64    `json:"last_check_time"`
	AutoAddedModels int      `json:"auto_added_models"`
}

type upstreamModelUpdateChannelSummary struct {
	ChannelName string
	AddCount    int
	RemoveCount int
}

func normalizeModelNames(models []string) []string {
	return lo.Uniq(lo.FilterMap(models, func(model string, _ int) (string, bool) {
		trimmed := strings.TrimSpace(model)
		return trimmed, trimmed != ""
	}))
}

func mergeModelNames(base []string, appended []string) []string {
	merged := normalizeModelNames(base)
	seen := make(map[string]struct{}, len(merged))
	for _, model := range merged {
		seen[model] = struct{}{}
	}
	for _, model := range normalizeModelNames(appended) {
		if _, ok := seen[model]; ok {
			continue
		}
		seen[model] = struct{}{}
		merged = append(merged, model)
	}
	return merged
}

func subtractModelNames(base []string, removed []string) []string {
	removeSet := make(map[string]struct{}, len(removed))
	for _, model := range normalizeModelNames(removed) {
		removeSet[model] = struct{}{}
	}
	return lo.Filter(normalizeModelNames(base), func(model string, _ int) bool {
		_, ok := removeSet[model]
		return !ok
	})
}

func intersectModelNames(base []string, allowed []string) []string {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, model := range normalizeModelNames(allowed) {
		allowedSet[model] = struct{}{}
	}
	return lo.Filter(normalizeModelNames(base), func(model string, _ int) bool {
		_, ok := allowedSet[model]
		return ok
	})
}

func applySelectedModelChanges(originModels []string, addModels []string, removeModels []string) []string {
	// Add wins when the same model appears in both selected lists.
	normalizedAdd := normalizeModelNames(addModels)
	normalizedRemove := subtractModelNames(normalizeModelNames(removeModels), normalizedAdd)
	return subtractModelNames(mergeModelNames(originModels, normalizedAdd), normalizedRemove)
}

func normalizeChannelModelMapping(channel *model.Channel) map[string]string {
	if channel == nil || channel.ModelMapping == nil {
		return nil
	}
	rawMapping := strings.TrimSpace(*channel.ModelMapping)
	if rawMapping == "" || rawMapping == "{}" {
		return nil
	}
	parsed := make(map[string]string)
	if err := common.UnmarshalJsonStr(rawMapping, &parsed); err != nil {
		return nil
	}
	normalized := make(map[string]string, len(parsed))
	for source, target := range parsed {
		normalizedSource := strings.TrimSpace(source)
		normalizedTarget := strings.TrimSpace(target)
		if normalizedSource == "" || normalizedTarget == "" {
			continue
		}
		normalized[normalizedSource] = normalizedTarget
	}
	if len(normalized) == 0 {
		return nil
	}
	return normalized
}

func collectPendingUpstreamModelChangesFromModels(
	localModels []string,
	upstreamModels []string,
	ignoredModels []string,
	modelMapping map[string]string,
) (pendingAddModels []string, pendingRemoveModels []string) {
	localSet := make(map[string]struct{})
	localModels = normalizeModelNames(localModels)
	upstreamModels = normalizeModelNames(upstreamModels)
	for _, modelName := range localModels {
		localSet[modelName] = struct{}{}
	}
	upstreamSet := make(map[string]struct{}, len(upstreamModels))
	for _, modelName := range upstreamModels {
		upstreamSet[modelName] = struct{}{}
	}

	normalizedIgnoredModels := normalizeModelNames(ignoredModels)

	redirectSourceSet := make(map[string]struct{}, len(modelMapping))
	redirectTargetSet := make(map[string]struct{}, len(modelMapping))
	for source, target := range modelMapping {
		redirectSourceSet[source] = struct{}{}
		redirectTargetSet[target] = struct{}{}
	}

	coveredUpstreamSet := make(map[string]struct{}, len(localSet)+len(redirectTargetSet))
	for modelName := range localSet {
		coveredUpstreamSet[modelName] = struct{}{}
	}
	for modelName := range redirectTargetSet {
		coveredUpstreamSet[modelName] = struct{}{}
	}

	pendingAdd := lo.Filter(upstreamModels, func(modelName string, _ int) bool {
		if _, ok := coveredUpstreamSet[modelName]; ok {
			return false
		}
		if lo.ContainsBy(normalizedIgnoredModels, func(ignoredModel string) bool {
			if regexBody, ok := strings.CutPrefix(ignoredModel, "regex:"); ok {
				matched, err := regexp.MatchString(strings.TrimSpace(regexBody), modelName)
				return err == nil && matched
			}
			return ignoredModel == modelName
		}) {
			return false
		}
		return true
	})
	pendingRemove := lo.Filter(localModels, func(modelName string, _ int) bool {
		// Redirect source models are virtual aliases and should not be removed
		// only because they are absent from upstream model list.
		if _, ok := redirectSourceSet[modelName]; ok {
			return false
		}
		_, ok := upstreamSet[modelName]
		return !ok
	})
	return normalizeModelNames(pendingAdd), normalizeModelNames(pendingRemove)
}

// annotatedModelNamesFrom collects the normalized names that carry any of the
// three operator-facing annotations auto-update must exclude:
//   - 被替换：真实网关计费证明上游返回了不同的 model ID；
//   - 无官方价：价格同步已确认官网没有标价；
//   - 无渠道价：价格同步已确认渠道没有可用报价。
//
// It is a pure helper so the exclusion contract is testable without live DB or
// log state. Names are trimmed and de-duplicated; a broken price payload never
// manufactures an annotation.
func annotatedModelNamesFrom(
	substitutions []model.ModelSubstitution,
	pricingRows []model.ChannelModelPricing,
) []string {
	annotated := make([]string, 0)
	seen := make(map[string]struct{})
	add := func(raw string) {
		name := strings.TrimSpace(raw)
		if name == "" {
			return
		}
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		annotated = append(annotated, name)
	}
	for _, sub := range substitutions {
		add(sub.RequestedModel)
	}
	for _, row := range pricingRows {
		if strings.TrimSpace(row.NormalizedPricing) == "" {
			continue
		}
		var official model.ChannelOfficialPricing
		if err := common.UnmarshalJsonStr(row.NormalizedPricing, &official); err != nil {
			continue
		}
		if len(channelPricingAnomalies(row, &official)) > 0 {
			add(row.ModelName)
		}
	}
	return annotated
}

// annotatedModelNames reads the annotation sources for a saved channel.
// Storage failures are returned to the caller: auto-add must fail closed when
// it cannot prove that no substitution or pricing anomaly is attached.
func annotatedModelNames(channelID int) ([]string, error) {
	if channelID <= 0 {
		return nil, errors.New("channel ID is required to load model safety annotations")
	}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return nil, fmt.Errorf("load channel pricing annotations: %w", err)
	}
	substitutions, err := model.ListChannelModelSubstitutionsChecked(channelID, 500)
	if err != nil {
		return nil, fmt.Errorf("load channel substitution annotations: %w", err)
	}
	return annotatedModelNamesFrom(substitutions, rows), nil
}

// channelModelUpdateFingerprint binds a discovery result to every channel
// input that can change the upstream model set. The background scan may spend
// seconds fetching /models; if an operator edits the endpoint, credentials,
// model mapping, headers, provider settings or billing group meanwhile, the
// stale result must not overwrite the newer channel configuration.
func channelModelUpdateFingerprint(channel *model.Channel) string {
	if channel == nil {
		return ""
	}
	payload, err := common.Marshal(struct {
		ID                   int    `json:"id"`
		Type                 int    `json:"type"`
		Name                 string `json:"name"`
		Group                string `json:"group"`
		Key                  string `json:"key"`
		BaseURL              string `json:"base_url"`
		Models               string `json:"models"`
		ModelMapping         string `json:"model_mapping"`
		Setting              string `json:"setting"`
		OtherSettings        string `json:"other_settings"`
		ChannelInfo          any    `json:"channel_info"`
		HeaderOverride       string `json:"header_override"`
		UpstreamBillingGroup string `json:"upstream_billing_group"`
	}{
		ID: channel.Id, Type: channel.Type, Name: channel.Name, Group: channel.Group,
		Key: channel.Key, BaseURL: channel.GetBaseURL(), Models: channel.Models,
		ModelMapping: channel.GetModelMapping(), Setting: valueOrEmpty(channel.Setting),
		OtherSettings: channel.OtherSettings, ChannelInfo: channel.ChannelInfo,
		HeaderOverride:       valueOrEmpty(channel.HeaderOverride),
		UpstreamBillingGroup: service.GetGenericUpstreamBillingGroup(channel.Id),
	})
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func collectPendingUpstreamModelChanges(channel *model.Channel, settings dto.ChannelOtherSettings) (pendingAddModels []string, pendingRemoveModels []string, err error) {
	return collectPendingUpstreamModelChangesWithContext(context.Background(), channel, settings)
}

// requireAuthoritativeUpstreamModelIDs prevents an empty or malformed catalogue
// from being interpreted as proof that every local model was removed. Provider
// outages, empty pages and group-filter mismatches must never mass-prune a channel.
// fetchAuthoritativeChannelUpstreamModelIDs bypasses the UI/catalog fallback
// used by channel creation. Auto-removal is allowed only from a successful live
// upstream response; a stale built-in snapshot is never proof of model removal.
func fetchAuthoritativeChannelUpstreamModelIDs(ctx context.Context, channel *model.Channel) ([]string, error) {
	if channel == nil {
		return nil, errors.New("channel is required for authoritative model discovery")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if channel.Type == constant.ChannelTypeUterRoute {
		requestCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		snapshot, err := service.FetchUterRouteUpstream(requestCtx, channel.GetBaseURL())
		if err != nil {
			return nil, err
		}
		if snapshot == nil {
			return nil, errors.New("Uter Route upstream catalogue is unavailable")
		}
		names := make([]string, 0, len(snapshot.Models))
		for _, record := range snapshot.Models {
			names = append(names, record.UpstreamModelID)
		}
		return normalizeModelNames(names), nil
	}
	return fetchChannelUpstreamModelIDsFromUpstreamWithContext(ctx, channel)
}

func requireAuthoritativeUpstreamModelIDs(models []string) ([]string, error) {
	normalized := normalizeModelNames(models)
	if len(normalized) == 0 {
		return nil, errors.New("upstream model discovery returned no valid model IDs; refusing model removals")
	}
	return normalized, nil
}

func collectPendingUpstreamModelChangesWithContext(ctx context.Context, channel *model.Channel, settings dto.ChannelOtherSettings) (pendingAddModels []string, pendingRemoveModels []string, err error) {
	var upstreamModels []string
	// Auto-update must use each channel's own authorization contract: every
	// enabled key's model list intersected with that channel's enable_groups.
	switch channel.Type {
	case constant.ChannelTypeUterAPI:
		upstreamModels, err = fetchAuthorizedUterAPIUpdateModelIDsWithContext(ctx, channel)
	case constant.ChannelTypeUterClaude:
		upstreamModels, err = fetchAuthorizedUterClaudeUpdateModelIDsWithContext(ctx, channel)
	case constant.ChannelTypeUterGPT:
		upstreamModels, err = fetchAuthorizedUterGPTUpdateModelIDsWithContext(ctx, channel)
	default:
		// Creation may use a built-in catalog when an upstream is unreachable;
		// destructive auto-removal must use a live source response only.
		upstreamModels, err = fetchAuthoritativeChannelUpstreamModelIDs(ctx, channel)
	}
	if err != nil {
		return nil, nil, err
	}
	// A group-bound channel serves one model family; upstream occasionally
	// answers /v1/models with the whole account catalogue, so never merge
	// models the group key cannot call. fetchChannelUpstreamModelIDs already
	// applies the same guard; keep this as a defensive second pass for callers
	// that inject a custom upstream list in tests.
	// Uter-API discovery already intersects every enabled key's /v1/models
	// with the pricing document's enable_groups. The name-prefix heuristic is
	// both redundant and wrong for custom group names, so skip it here.
	if !constant.IsUterAPIChannelType(channel.Type) &&
		!constant.IsUterClaudeChannelType(channel.Type) &&
		!constant.IsUterGPTChannelType(channel.Type) {
		if group := service.GetGenericUpstreamBillingGroup(channel.Id); group != "" {
			upstreamModels = service.FilterModelNamesByUpstreamGroup(group, upstreamModels)
		} else {
			upstreamModels = service.FilterModelNamesByChannelName(channel.Name, upstreamModels)
		}
	}
	upstreamModels, err = requireAuthoritativeUpstreamModelIDs(upstreamModels)
	if err != nil {
		return nil, nil, err
	}
	pendingAddModels, pendingRemoveModels = collectPendingUpstreamModelChangesFromModels(
		channel.GetModels(),
		upstreamModels,
		settings.UpstreamModelUpdateIgnoredModels,
		normalizeChannelModelMapping(channel),
	)
	// 自动排除三类标注模型（被替换/无官方价/无渠道价）：它们仍可展示，
	// 但绝不能被自动更新加入渠道。这里只收窄待新增列表，不动待移除列表，
	// 也不写回 settings 的用户显式忽略列表（标注是动态的，不固化）。
	// 所有自动更新入口（单渠道 detect、detect_all、定时任务、apply_all）
	// 都经过此函数，因此一处收窄即覆盖全部路径。
	if len(pendingAddModels) > 0 {
		annotated, annotationErr := annotatedModelNames(channel.Id)
		if annotationErr != nil {
			return nil, nil, fmt.Errorf("refuse upstream model auto-add without complete safety annotations: %w", annotationErr)
		}
		pendingAddModels = subtractModelNames(pendingAddModels, annotated)
	}
	return pendingAddModels, pendingRemoveModels, nil
}

func getUpstreamModelUpdateMinCheckIntervalSeconds() int64 {
	interval := int64(common.GetEnvOrDefault(
		"CHANNEL_UPSTREAM_MODEL_UPDATE_MIN_CHECK_INTERVAL_SECONDS",
		channelUpstreamModelUpdateMinCheckIntervalSeconds,
	))
	if interval < 0 {
		return channelUpstreamModelUpdateMinCheckIntervalSeconds
	}
	return interval
}

func parseOpenAIModelIDs(body []byte) ([]string, error) {
	var result struct {
		Data *[]OpenAIModel `json:"data"`
	}
	if err := common.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("invalid OpenAI Models response: %w", err)
	}
	if result.Data == nil {
		return nil, fmt.Errorf("invalid OpenAI Models response: data is required")
	}
	ids := normalizeModelNames(lo.Map(*result.Data, func(item OpenAIModel, _ int) string {
		return item.ID
	}))
	if len(ids) == 0 {
		return nil, fmt.Errorf("OpenAI Models response contains no valid model IDs")
	}
	return ids, nil
}

func sanitizeFetchModelsError(err error, key string) error {
	if err == nil {
		return nil
	}

	// net/http includes the complete request URL in url.Error. Discovery routes
	// may put the API key in a custom query name or value, so never return that
	// wrapper to an API client.
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		err = urlErr.Err
	}

	message := err.Error()
	key = strings.TrimSpace(key)
	if key != "" {
		message = strings.ReplaceAll(message, key, "[REDACTED]")
		message = strings.ReplaceAll(message, url.QueryEscape(key), "[REDACTED]")
		message = strings.ReplaceAll(message, url.PathEscape(key), "[REDACTED]")
	}
	return errors.New(message)
}

func sanitizeAdvancedCustomRequestError(err error, key string, requestURL string) error {
	err = sanitizeFetchModelsError(err, key)
	if err == nil {
		return nil
	}
	parsedURL, parseErr := url.Parse(requestURL)
	if parseErr != nil {
		return err
	}
	message := err.Error()
	for _, value := range parsedURL.Query() {
		for _, secret := range value {
			if secret == "" {
				continue
			}
			message = strings.ReplaceAll(message, secret, "[REDACTED]")
			message = strings.ReplaceAll(message, url.QueryEscape(secret), "[REDACTED]")
			message = strings.ReplaceAll(message, url.PathEscape(secret), "[REDACTED]")
		}
	}
	if key != "" {
		message = strings.ReplaceAll(message, key, "[REDACTED]")
		message = strings.ReplaceAll(message, url.QueryEscape(key), "[REDACTED]")
		message = strings.ReplaceAll(message, url.PathEscape(key), "[REDACTED]")
	}
	return errors.New(message)
}

func getFetchModelsResponseBody(ctx context.Context, method string, requestURL string, channel *model.Channel, headers http.Header) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	request, err := http.NewRequestWithContext(ctx, method, requestURL, nil)
	if err != nil {
		return nil, err
	}
	for name, values := range headers {
		for _, value := range values {
			request.Header.Add(name, value)
		}
		if strings.EqualFold(name, "Host") {
			request.Host = headers.Get(name)
		}
	}
	setting := channel.GetSetting()
	client, err := service.GetHttpClientWithProxySettings(setting.Proxy, setting)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", response.StatusCode)
	}
	return common.ReadUpstreamBody(response.Body)
}

// normalizeBailianChannelBaseURL keeps a Bailian base URL at the host root that
// Uter appends DashScope paths to. The Bailian documentation tells users to
// enter the whole OpenAI-compatible base (`.../compatible-mode/v1`), and the
// bare Alibaba Cloud host is a common copy/paste mistake; both produce 404s on
// every request because the path is appended a second time or points at a host
// that serves no model API.
func normalizeBailianChannelBaseURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return trimmed
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "aliyuncs.com", "www.aliyuncs.com":
		parsed.Host = "dashscope.aliyuncs.com"
	}
	path := strings.TrimRight(parsed.Path, "/")
	path = strings.TrimSuffix(path, "/compatible-mode/v1")
	path = strings.TrimSuffix(path, "/compatible-mode")
	if path == "/v1" {
		path = ""
	}
	parsed.Path = path
	parsed.RawPath = ""
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/")
}

// resolveUterRouteModelFallback returns the built-in synchronized catalogue
// when the live Uter Route fetch failed or came back empty. It is a pure helper
// so the fallback contract is testable without network or global option state.
// When no fallback exists, the original live error is preserved (or a clear
// "empty" error when the live fetch technically succeeded with no models).
func resolveUterRouteModelFallback(liveErr error, snapshot *service.UpstreamSnapshot) ([]string, error) {
	builtIn := normalizeModelNames(service.UterRouteCatalogModelNames(snapshot))
	if len(builtIn) > 0 {
		return builtIn, nil
	}
	if liveErr != nil {
		return nil, liveErr
	}
	return nil, fmt.Errorf("Uter Route upstream catalogue is empty")
}

// fetchChannelUpstreamModelIDs discovers models from the channel's upstream.
// When the upstream is unreachable or returns nothing, every channel type falls
// back to Uter's built-in catalog so operators can still configure the channel
// with models Uter already knows. The live result always wins when present.
func fetchChannelUpstreamModelIDs(channel *model.Channel) ([]string, error) {
	return fetchChannelUpstreamModelIDsWithContext(context.Background(), channel)
}

func fetchChannelUpstreamModelIDsWithContext(ctx context.Context, channel *model.Channel) ([]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	names, err := fetchChannelUpstreamModelIDsFromUpstreamWithContext(ctx, channel)
	// UterRoute owns a dedicated built-in snapshot fallback. The generic
	// fallback below spans every vendor and would both mask a real routing
	// error and leak unrelated families into this channel's selection list.
	if channel != nil && channel.Type == constant.ChannelTypeUterRoute {
		return names, err
	}
	// Bailian is workspace-scoped: the built-in Uter catalogue spans every
	// vendor/region and produced the misleading 294-model list when a console
	// URL or a throttled workspace endpoint was used. Surface the real result
	// (including its error) so operators can correct the workspace endpoint.
	if channel != nil && constant.IsBailianCustomWizardChannelType(channel.Type) {
		// Bailian has one model source: the workspace-scoped /api/v1/models
		// catalog. No RAM OpenAPI or built-in catalogue fallback is allowed,
		// because a second source would reintroduce conflicting model lists.
		if err != nil {
			return nil, err
		}
		if len(names) == 0 {
			return nil, errors.New("bailian catalog returned no models")
		}
		return names, nil
	}
	resolved, resolveErr := resolveCatalogModelFallback(names, err, model.BuiltinCatalogModelNames())
	// A shared upstream key may answer /v1/models with the whole account
	// catalogue, and the built-in fallback spans every family. Guard at the
	// single discovery exit so creation preview, saved-channel refresh, edit
	// preview and auto-sync all stay on the same model family. Branded channels
	// are identified by type first so a localized or missing display name can
	// never disable the guard.
	filtered, filterErr := filterModelNamesForChannel(channel, resolved)
	if filterErr != nil {
		return nil, filterErr
	}
	return filtered, resolveErr
}

// brandedChannelModelFamily returns the authoritative model family for a
// branded channel. Types 1003/1004 are self-describing: the display name may
// be localized ("优特-Claude") or absent entirely in a creation preview, so
// neither the name nor a billing group can be trusted as the primary identity.
func brandedChannelModelFamily(channel *model.Channel) string {
	if channel == nil {
		return ""
	}
	switch channel.Type {
	case constant.ChannelTypeUterClaude:
		return "claude"
	case constant.ChannelTypeUterGPT:
		return "gpt"
	default:
		return ""
	}
}

// modelFamilyFromLabel recognizes English tier names and localized brand
// names ("优特-Claude" / "优特-GPT") alike. The previous HasPrefix-only rule
// silently skipped localized names and let the full upstream catalogue into
// one family's channel.
func modelFamilyFromLabel(label string) string {
	lower := strings.ToLower(strings.TrimSpace(label))
	switch {
	case strings.HasPrefix(lower, "claude"), strings.Contains(lower, "-claude"):
		return "claude"
	case strings.HasPrefix(lower, "codex"), strings.HasPrefix(lower, "gpt"), strings.Contains(lower, "-gpt"):
		return "gpt"
	default:
		return ""
	}
}

// filterModelNamesForChannel applies the channel's family guard at the single
// discovery exit point. Branded channels fail closed when the upstream answer
// contains no model of their family; other channels keep the legacy
// zero-match tolerance so an upstream rename cannot silently empty the list.
func filterModelNamesForChannel(channel *model.Channel, names []string) ([]string, error) {
	if channel == nil {
		return names, nil
	}
	// Type is authoritative; a descriptive display name is next because it
	// needs no database lookup; the billing group is the last resort for
	// channels whose name carries no family hint.
	family := brandedChannelModelFamily(channel)
	if family == "" {
		family = modelFamilyFromLabel(channel.Name)
	}
	if family == "" {
		if group := service.GetGenericUpstreamBillingGroup(channel.Id); group != "" {
			family = modelFamilyFromLabel(group)
		}
	}
	if family == "" {
		return names, nil
	}
	kept := make([]string, 0, len(names))
	for _, name := range names {
		if strings.Contains(strings.ToLower(name), family) {
			kept = append(kept, name)
		}
	}
	if len(kept) > 0 {
		return kept, nil
	}
	if brandedChannelModelFamily(channel) != "" {
		return nil, fmt.Errorf("upstream catalogue contains no %s model for this channel", family)
	}
	return names, nil
}

// resolveCatalogModelFallback keeps the live discovery result when it exists,
// and otherwise uses Uter's built-in catalog. It is a pure helper so the
// channel-agnostic fallback contract is testable without a live database.
func resolveCatalogModelFallback(live []string, liveErr error, builtIn []string) ([]string, error) {
	if liveErr == nil && len(live) > 0 {
		return live, nil
	}
	fallback := service.NormalizeCatalogModelNames(builtIn)
	if len(fallback) > 0 {
		return fallback, nil
	}
	return live, liveErr
}

// fetchChannelUpstreamModelIDsFromUpstream performs the channel-type-specific
// live discovery. It is wrapped by fetchChannelUpstreamModelIDs, which adds the
// channel-agnostic built-in catalog fallback.
func fetchChannelUpstreamModelIDsFromUpstream(channel *model.Channel) ([]string, error) {
	return fetchChannelUpstreamModelIDsFromUpstreamWithContext(context.Background(), channel)
}

func fetchChannelUpstreamModelIDsFromUpstreamWithContext(ctx context.Context, channel *model.Channel) ([]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if channel.Type == constant.ChannelTypeTaskPlugin {
		plugin, ok := jsplugin.DefaultRegistry.Get(channel.GetSetting().TaskPluginKey)
		if !ok {
			return nil, fmt.Errorf("task plugin %q is not registered", channel.GetSetting().TaskPluginKey)
		}
		if _, ok := plugin.Meta.ModelListRoute(); ok {
			return fetchProviderPluginUpstreamModelIDs(channel, plugin)
		}
		return normalizeModelNames(plugin.Meta.Models), nil
	}
	// Uter-API is a managed gateway: its catalogue comes from the configured
	// upstream endpoint, never from a base URL typed into the drawer. The
	// create flow and the "Sync model information" button must resolve models
	// through the same key-scoped /v1/models endpoint, so this branch has to
	// run before the generic empty-baseURL guard below.
	switch channel.Type {
	case constant.ChannelTypeUterAPI:
		return fetchUterAPIModelIDs(channel)
	case constant.ChannelTypeUterClaude:
		return fetchUterClaudeModelIDs(channel)
	case constant.ChannelTypeUterGPT:
		return fetchUterGPTModelIDs(channel)
	}
	// The public control-plane catalogue is the full model list; the
	// key-scoped /v1/models only exposes the subset enabled for one key.
	baseURL := constant.GetChannelBaseURL(channel.Type)
	if channel.GetBaseURL() != "" {
		baseURL = channel.GetBaseURL()
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("channel base URL is empty")
	}
	// Administrators routinely paste a bare host (`ws-xxx.aliyuncs.com`). Joined
	// with a path it parses as a relative URL and every request fails with the
	// opaque `unsupported protocol scheme ""`, so default the scheme here.
	if !strings.Contains(baseURL, "://") {
		baseURL = "https://" + baseURL
	}
	if constant.IsBailianCustomWizardChannelType(channel.Type) {
		baseURL = normalizeBailianChannelBaseURL(baseURL)
		if service.IsBailianConsoleURL(baseURL) {
			return nil, fmt.Errorf(
				"%w: use the workspace endpoint built from region and workspace ID (https://<workspace>.<region>.maas.aliyuncs.com)",
				ErrBailianWorkspaceEndpointRequired,
			)
		}
		// One source for Bailian model identities: the workspace-scoped
		// catalog. It is the same response used for metadata and prices, so
		// discovery can never disagree with sync.
		key, _, apiErr := channel.GetNextEnabledKey()
		if apiErr != nil {
			return nil, fmt.Errorf("failed to get channel key: %w", apiErr)
		}
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		catalog, catalogErr := service.FetchBailianCatalog(ctx, baseURL, strings.TrimSpace(key))
		if catalogErr != nil {
			return nil, catalogErr
		}
		names := make([]string, 0, len(catalog.Models))
		for _, item := range catalog.Models {
			names = append(names, item.Model)
		}
		return normalizeModelNames(names), nil
	}

	if channel.Type == constant.ChannelTypeOllama {
		key := strings.TrimSpace(strings.Split(channel.Key, "\n")[0])
		models, err := ollama.FetchOllamaModels(baseURL, key)
		if err != nil {
			return nil, err
		}
		return normalizeModelNames(lo.Map(models, func(item ollama.OllamaModel, _ int) string {
			return item.Name
		})), nil
	}

	if channel.Type == constant.ChannelTypeGemini {
		key, _, apiErr := channel.GetNextEnabledKey()
		if apiErr != nil {
			return nil, fmt.Errorf("failed to get channel key: %w", apiErr)
		}
		key = strings.TrimSpace(key)
		models, err := gemini.FetchGeminiModels(baseURL, key, channel.GetSetting())
		if err != nil {
			return nil, err
		}
		return normalizeModelNames(models), nil
	}

	// Uter Route hides vendor-less entries on its own pricing page while the
	// raw /v1/models list still returns them. Treat the pricing catalogue as
	// the authoritative model list so unpriced and hidden models never reach
	// the selection step or get synced.
	if channel.Type == constant.ChannelTypeUterRoute {
		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		snapshot, err := service.FetchUterRouteUpstream(ctx, channel.GetBaseURL())
		if err == nil && snapshot != nil {
			names := make([]string, 0, len(snapshot.Models))
			for _, record := range snapshot.Models {
				names = append(names, record.UpstreamModelID)
			}
			names = normalizeModelNames(names)
			if len(names) > 0 {
				return names, nil
			}
		}
		// The live catalogue is unreachable or empty. Fall back to the built-in
		// synchronized snapshot so operators can still discover the models Uter
		// already knows. Never leak the live error when a usable fallback exists.
		return resolveUterRouteModelFallback(err, service.LoadUterRouteUpstreamSnapshot())
	}

	if constant.IsAdvancedCustomChannel(channel.Type) {
		return fetchAdvancedCustomUpstreamModelIDsWithContext(ctx, channel, baseURL)
	}

	if channel.Type == constant.ChannelTypeCodex {
		return service.FetchCodexChannelModels(channel)
	}

	var url string
	switch channel.Type {
	case constant.ChannelTypeZhipu_v4:
		if plan, ok := constant.ChannelSpecialBases[baseURL]; ok && plan.OpenAIBaseURL != "" {
			url = fmt.Sprintf("%s/models", plan.OpenAIBaseURL)
		} else {
			url = fmt.Sprintf("%s/api/paas/v4/models", baseURL)
		}
	case constant.ChannelTypeVolcEngine:
		// 火山方舟 OpenAI 兼容 API 根路径是 /api/v3（chat/embeddings 均为
		// {base}/api/v3/...，见 relay/channel/volcengine 的 GetRequestURL），
		// 不存在 /v1/models 端点。原拼接会导致「获取模型列表」固定 404 失败。
		if plan, ok := constant.ChannelSpecialBases[baseURL]; ok && plan.OpenAIBaseURL != "" {
			url = fmt.Sprintf("%s/v1/models", plan.OpenAIBaseURL)
		} else {
			url = fmt.Sprintf("%s/api/v3/models", baseURL)
		}
	case constant.ChannelTypeMoonshot:
		if plan, ok := constant.ChannelSpecialBases[baseURL]; ok && plan.OpenAIBaseURL != "" {
			url = fmt.Sprintf("%s/models", plan.OpenAIBaseURL)
		} else {
			url = fmt.Sprintf("%s/v1/models", baseURL)
		}
	default:
		url = fmt.Sprintf("%s/v1/models", baseURL)
	}

	key, _, apiErr := channel.GetNextEnabledKey()
	if apiErr != nil {
		return nil, fmt.Errorf("failed to get channel key: %w", apiErr)
	}
	key = strings.TrimSpace(key)

	headers, err := buildFetchModelsHeaders(channel, key)
	if err != nil {
		return nil, sanitizeFetchModelsError(err, key)
	}

	body, err := getFetchModelsResponseBody(ctx, http.MethodGet, url, channel, headers)
	if err != nil {
		return nil, sanitizeAdvancedCustomRequestError(err, key, url)
	}

	var result OpenAIModelsResponse
	if err := common.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	ids := lo.Map(result.Data, func(item OpenAIModel, _ int) string {
		if channel.Type == constant.ChannelTypeGemini {
			return strings.TrimPrefix(item.ID, "models/")
		}
		return item.ID
	})
	return normalizeModelNames(ids), nil
}

// fetchUterAPIModelIDs always discovers Uter-API models at the operational
// upstream configured for this deployment. A stale form value must not be able
// to send the key to an obsolete or attacker-supplied host. Existing channels
// remain usable when the option is unset by falling back to their saved base.
func fetchUterAPIModelIDs(channel *model.Channel) ([]string, error) {
	return fetchUterAPIModelIDsWithContext(context.Background(), channel)
}

func fetchUterAPIModelIDsWithContext(ctx context.Context, channel *model.Channel) ([]string, error) {
	if channel == nil {
		return nil, errors.New("Uter-API channel is required")
	}
	base := strings.TrimSpace(uterapiBaseURLForChannelType(channel.Type))
	if base == "" {
		base = strings.TrimSpace(channel.GetBaseURL())
	}
	if base == "" {
		return nil, errors.New("Uter-API upstream endpoint is not configured")
	}
	key, _, apiErr := channel.GetNextEnabledKey()
	if apiErr != nil {
		return nil, fmt.Errorf("failed to get channel key: %w", apiErr)
	}
	key = strings.TrimSpace(key)
	models, err := service.OpenAIModelIDsWithUterAPICache(ctx, base, key)
	if err != nil {
		return nil, sanitizeFetchModelsError(err, key)
	}
	return normalizeModelNames(models), nil
}

// fetchAuthorizedUterAPIUpdateModelIDs is the auto-update-only discovery path.
// Unlike the manual "fetch models" dialog it requires group authorization from
// every enabled key, so automatic model additions cannot outrun the pricing
// contract verified at channel creation.
func fetchAuthorizedUterAPIUpdateModelIDs(channel *model.Channel) ([]string, error) {
	return fetchAuthorizedUterAPIUpdateModelIDsWithContext(context.Background(), channel)
}

func fetchAuthorizedUterAPIUpdateModelIDsWithContext(ctx context.Context, channel *model.Channel) ([]string, error) {
	if channel == nil {
		return nil, errors.New("Uter-API channel is required")
	}
	base := strings.TrimSpace(uterapiBaseURLForChannelType(channel.Type))
	if base == "" {
		base = strings.TrimSpace(channel.GetBaseURL())
	}
	if base == "" {
		return nil, errors.New("Uter-API upstream endpoint is not configured")
	}
	group := strings.TrimSpace(service.GetGenericUpstreamBillingGroup(channel.Id))
	if group == "" {
		return nil, errors.New("Uter-API upstream billing group is not configured")
	}
	models, err := service.DiscoverAuthorizedUterAPIModels(ctx, base, group, service.EnabledUterAPIKeys(channel))
	if err != nil {
		return nil, err
	}
	// The group authorizes billing, not the model family. A shared upstream key
	// can still answer with the whole account catalogue, so auto-sync must pass
	// through the same family guard as manual discovery.
	filtered, err := filterModelNamesForChannel(channel, normalizeModelNames(models))
	if err != nil {
		return nil, err
	}
	return filtered, nil
}

// fetchUterClaudeModelIDs uses only Uter-Claude's own endpoint and provider.
func fetchUterClaudeModelIDs(channel *model.Channel) ([]string, error) {
	if channel == nil {
		return nil, errors.New("Uter-Claude channel is required")
	}
	base := strings.TrimSpace(uterapiBaseURLForChannelType(channel.Type))
	if base == "" {
		base = strings.TrimSpace(channel.GetBaseURL())
	}
	if base == "" {
		return nil, errors.New("Uter-Claude upstream endpoint is not configured")
	}
	key, _, apiErr := channel.GetNextEnabledKey()
	if apiErr != nil {
		return nil, fmt.Errorf("failed to get channel key: %w", apiErr)
	}
	key = strings.TrimSpace(key)
	models, err := service.OpenAIModelIDsWithUterAPICache(context.Background(), base, key)
	if err != nil {
		return nil, sanitizeFetchModelsError(err, key)
	}
	return normalizeModelNames(models), nil
}

// fetchUterGPTModelIDs uses only Uter-GPT's own endpoint and provider.
func fetchUterGPTModelIDs(channel *model.Channel) ([]string, error) {
	if channel == nil {
		return nil, errors.New("Uter-GPT channel is required")
	}
	base := strings.TrimSpace(uterapiBaseURLForChannelType(channel.Type))
	if base == "" {
		base = strings.TrimSpace(channel.GetBaseURL())
	}
	if base == "" {
		return nil, errors.New("Uter-GPT upstream endpoint is not configured")
	}
	key, _, apiErr := channel.GetNextEnabledKey()
	if apiErr != nil {
		return nil, fmt.Errorf("failed to get channel key: %w", apiErr)
	}
	key = strings.TrimSpace(key)
	models, err := service.OpenAIModelIDsWithUterAPICache(context.Background(), base, key)
	if err != nil {
		return nil, sanitizeFetchModelsError(err, key)
	}
	return normalizeModelNames(models), nil
}

// fetchAuthorizedUterClaudeUpdateModelIDsWithContext is Claude's own auto-update
// discovery path; it must not mutate or read Uter-API/GPT state.
func fetchAuthorizedUterClaudeUpdateModelIDsWithContext(ctx context.Context, channel *model.Channel) ([]string, error) {
	if channel == nil {
		return nil, errors.New("Uter-Claude channel is required")
	}
	base := strings.TrimSpace(uterapiBaseURLForChannelType(channel.Type))
	if base == "" {
		base = strings.TrimSpace(channel.GetBaseURL())
	}
	if base == "" {
		return nil, errors.New("Uter-Claude upstream endpoint is not configured")
	}
	group := strings.TrimSpace(service.GetGenericUpstreamBillingGroup(channel.Id))
	if group == "" {
		return nil, errors.New("Uter-Claude upstream billing group is not configured")
	}
	models, err := service.DiscoverAuthorizedUterAPIModels(ctx, base, group, service.EnabledUterAPIKeys(channel))
	if err != nil {
		return nil, err
	}
	filtered, err := filterModelNamesForChannel(channel, normalizeModelNames(models))
	if err != nil {
		return nil, err
	}
	return filtered, nil
}

// fetchAuthorizedUterGPTUpdateModelIDsWithContext is GPT's own auto-update
// discovery path; it must not mutate or read Uter-API/Claude state.
func fetchAuthorizedUterGPTUpdateModelIDsWithContext(ctx context.Context, channel *model.Channel) ([]string, error) {
	if channel == nil {
		return nil, errors.New("Uter-GPT channel is required")
	}
	base := strings.TrimSpace(uterapiBaseURLForChannelType(channel.Type))
	if base == "" {
		base = strings.TrimSpace(channel.GetBaseURL())
	}
	if base == "" {
		return nil, errors.New("Uter-GPT upstream endpoint is not configured")
	}
	group := strings.TrimSpace(service.GetGenericUpstreamBillingGroup(channel.Id))
	if group == "" {
		return nil, errors.New("Uter-GPT upstream billing group is not configured")
	}
	models, err := service.DiscoverAuthorizedUterAPIModels(ctx, base, group, service.EnabledUterAPIKeys(channel))
	if err != nil {
		return nil, err
	}
	filtered, err := filterModelNamesForChannel(channel, normalizeModelNames(models))
	if err != nil {
		return nil, err
	}
	return filtered, nil
}

func fetchAdvancedCustomUpstreamModelIDs(channel *model.Channel, baseURL string) ([]string, error) {
	return fetchAdvancedCustomUpstreamModelIDsWithContext(context.Background(), channel, baseURL)
}

func fetchAdvancedCustomUpstreamModelIDsWithContext(ctx context.Context, channel *model.Channel, baseURL string) ([]string, error) {
	key, _, apiErr := channel.GetNextEnabledKey()
	if apiErr != nil {
		return nil, fmt.Errorf("failed to get channel key: %w", apiErr)
	}
	key = strings.TrimSpace(key)

	info := &relaycommon.RelayInfo{
		RelayFormat:    types.RelayFormatOpenAI,
		RelayMode:      relayconstant.RelayModeUnknown,
		RequestURLPath: dto.AdvancedCustomModelListPath,
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelType:          channel.Type,
			ChannelBaseUrl:       baseURL,
			ApiKey:               key,
			ChannelOtherSettings: channel.GetOtherSettings(),
		},
	}

	adaptor := &advancedcustom.Adaptor{}
	url, headers, err := adaptor.BuildModelListRequest(info)
	if err != nil {
		return nil, sanitizeFetchModelsError(err, key)
	}
	if err := applyFetchModelsHeaderOverrides(channel, key, headers); err != nil {
		return nil, sanitizeFetchModelsError(err, key)
	}

	body, err := getFetchModelsResponseBody(ctx, http.MethodGet, url, channel, headers)
	if err != nil {
		return nil, sanitizeFetchModelsError(err, key)
	}
	return parseOpenAIModelIDs(body)
}

func updateChannelUpstreamModelSettings(channel *model.Channel, settings dto.ChannelOtherSettings, updateModels bool) error {
	channel.SetOtherSettings(settings)
	updates := map[string]any{
		"settings": channel.OtherSettings,
	}
	if updateModels {
		updates["models"] = channel.Models
	}
	// Write to the table that owns this id: a settings channel has no relay
	// channels row, so a bare channels update would report success while the
	// detected models and ignore list stay unchanged.
	return model.UpdateChannelColumnsForPricing(channel.Id, updates)
}

func checkAndPersistChannelUpstreamModelUpdates(
	channel *model.Channel,
	settings *dto.ChannelOtherSettings,
	force bool,
	allowAutoApply bool,
) (modelsChanged bool, autoAdded int, err error) {
	return checkAndPersistChannelUpstreamModelUpdatesWithContext(context.Background(), channel, settings, force, allowAutoApply)
}

// resolveChannelUpstreamSyncPolicy resolves the single wizard contract. Legacy
// channels that never saved a pricing schedule fall back to detect-only
// behaviour when their old check switch is still on, so an upgrade never
// silently stops their model detection.
func resolveChannelUpstreamSyncPolicy(
	channelID int,
	settings *dto.ChannelOtherSettings,
) service.UpstreamSyncPolicy {
	policy := service.ResolveUpstreamSyncPolicy(channelID)
	if !policy.Enabled && settings != nil && settings.UpstreamModelUpdateCheckEnabled {
		return service.UpstreamSyncPolicy{
			Enabled: true,
			Mode:    service.ChannelModelListModeManual,
		}
	}
	return policy
}

// channelManagedByPricingSchedule reports whether the channel carries an
// explicit entry in the pricing schedule. Only the system-settings channel
// panel writes that entry, so its presence is the boundary between the two
// independent channel panels: channels owned by the schedule follow the single
// sync-strategy policy, while channels edited in the /channels panel keep their
// own "Auto Sync Upstream Models" switch.
func channelManagedByPricingSchedule(channelID int) bool {
	_, explicit := service.GetChannelPricingSchedule(channelID)
	return explicit
}

func checkAndPersistChannelUpstreamModelUpdatesWithContext(
	ctx context.Context,
	channel *model.Channel,
	settings *dto.ChannelOtherSettings,
	force bool,
	allowAutoApply bool,
) (modelsChanged bool, autoAdded int, err error) {
	ctx, _ = service.WithUterAPIUpstreamCache(ctx)
	now := common.GetTimestamp()
	policy := resolveChannelUpstreamSyncPolicy(channel.Id, settings)
	if !force {
		// The global task interval remains a floor; a channel may only slow its
		// own detection down, never bypass the configured minimum.
		minInterval := getUpstreamModelUpdateMinCheckIntervalSeconds()
		if policy.DetectionIntervalMinutes > 0 {
			configured := int64(policy.DetectionIntervalMinutes) * 60
			if configured > minInterval {
				minInterval = configured
			}
		}
		if settings.UpstreamModelUpdateLastCheckTime > 0 &&
			now-settings.UpstreamModelUpdateLastCheckTime < minInterval {
			return false, 0, nil
		}
	}

	beforeFingerprint := channelModelUpdateFingerprint(channel)
	pendingAddModels, pendingRemoveModels, fetchErr := collectPendingUpstreamModelChangesWithContext(ctx, channel, *settings)
	if ctx != nil && ctx.Err() != nil {
		return false, 0, ctx.Err()
	}
	// Re-read after network I/O. The channel may have been edited while the
	// upstream request was in flight; never persist its stale model list or
	// stale settings over the operator's newer save. This helper is shared by
	// the relay and Channel Settings entry points, so the reload must resolve
	// the id space exactly like the caller did; a bare GetChannelById would
	// look up a settings id in the relay channels table and fail with
	// "record not found".
	currentChannel, reloadErr := model.GetChannelByIDForPricing(channel.Id, true)
	if reloadErr != nil {
		return false, 0, reloadErr
	}
	if currentChannel == nil || channelModelUpdateFingerprint(currentChannel) != beforeFingerprint {
		return false, 0, errors.New("channel configuration changed during upstream model discovery; stale result discarded")
	}
	channel = currentChannel
	*settings = channel.GetOtherSettings()
	settings.UpstreamModelUpdateLastCheckTime = now
	// The detection half is shared, but persistence is not: settings channels
	// must write channel_settings even when an upstream id happens to match a
	// relay channel. Selecting the twin once here keeps every later write in
	// the caller's id space, including auto-apply and staged review state.
	persistUpstreamModelSettings := updateChannelUpstreamModelSettings
	applyUpstreamModelUpdates := applyChannelUpstreamModelUpdates
	if model.IsChannelSettingID(channel.Id) {
		persistUpstreamModelSettings = updateChannelSettingUpstreamModelSettings
		applyUpstreamModelUpdates = applyChannelSettingUpstreamModelUpdates
	}
	if fetchErr != nil {
		if err = persistUpstreamModelSettings(channel, *settings, false); err != nil {
			return false, 0, err
		}
		return false, 0, fetchErr
	}

	// The wizard's single policy owns both directions now. Manual mode never
	// adds models outside the operator's selection but does remove selections
	// the upstream catalogue no longer offers; upstream mode mirrors both ways;
	// review mode stages everything and applies nothing.
	settings.UpstreamModelUpdateLastDetectedModels = pendingAddModels
	settings.UpstreamModelUpdateLastRemovedModels = pendingRemoveModels

	if err = persistUpstreamModelSettings(channel, *settings, false); err != nil {
		return false, autoAdded, err
	}

	// The wizard's single policy owns both directions for channels that the
	// pricing schedule owns. Channels edited in the /channels panel never write
	// a schedule entry, so they keep their own opt-ins instead: additions need
	// the "Auto Sync Upstream Models" switch and removals need an explicit
	// enabled schedule, exactly as before the two panels were split.
	scheduleOwned := channelManagedByPricingSchedule(channel.Id)

	additions := pendingAddModels
	if !policy.AddNewUpstreamModels() {
		additions = nil
	}
	if len(additions) > 0 && !scheduleOwned && !settings.UpstreamModelUpdateAutoSyncEnabled {
		additions = nil
	}
	removals := pendingRemoveModels
	if !policy.RemoveStaleSelectedModels() || !scheduleOwned {
		removals = nil
	}
	if allowAutoApply && (len(additions) > 0 || len(removals) > 0) {
		added, _, _, _, changed, applyErr := applyUpstreamModelUpdates(
			channel, additions, nil, removals,
		)
		if applyErr != nil {
			return false, autoAdded, applyErr
		}
		modelsChanged = changed
		autoAdded = len(added)
		// applyChannelUpstreamModelUpdates cleared the staged changes in the
		// database; keep the caller's settings view in sync so the task report
		// does not count the same models twice.
		*settings = channel.GetOtherSettings()
	}

	if modelsChanged {
		// Settings channels synthesise their routing entries from
		// channel_settings at read time. Materialising them into abilities here
		// would duplicate every entry the synthesis already produces.
		if !model.IsChannelSettingID(channel.Id) {
			if err = channel.UpdateAbilities(nil); err != nil {
				return true, autoAdded, err
			}
		}
		// The changed channel abilities bump the channel topic, so every node
		// reloads the channel cache within seconds.
		model.BumpSyncTopic(model.SyncTopicChannels)
	}
	return modelsChanged, autoAdded, nil
}

func refreshChannelRuntimeCache() {
	if common.MemoryCacheEnabled {
		func() {
			defer func() {
				if r := recover(); r != nil {
					common.SysLog(common.LogText("InitChannelCache panic: %v", r))
				}
			}()
			model.InitChannelCache()
		}()
	}
}

func shouldSendUpstreamModelUpdateNotification(now int64, changedChannels int, failedChannels int) bool {
	if changedChannels <= 0 && failedChannels <= 0 {
		return true
	}

	channelUpstreamModelUpdateNotifyState.Lock()
	defer channelUpstreamModelUpdateNotifyState.Unlock()

	if channelUpstreamModelUpdateNotifyState.lastNotifiedAt > 0 &&
		now-channelUpstreamModelUpdateNotifyState.lastNotifiedAt < channelUpstreamModelUpdateNotifySuppressWindowSeconds &&
		channelUpstreamModelUpdateNotifyState.lastChangedChannels == changedChannels &&
		channelUpstreamModelUpdateNotifyState.lastFailedChannels == failedChannels {
		return false
	}

	channelUpstreamModelUpdateNotifyState.lastNotifiedAt = now
	channelUpstreamModelUpdateNotifyState.lastChangedChannels = changedChannels
	channelUpstreamModelUpdateNotifyState.lastFailedChannels = failedChannels
	return true
}

func buildUpstreamModelUpdateTaskNotificationContent(
	lang string,
	checkedChannels int,
	changedChannels int,
	detectedAddModels int,
	detectedRemoveModels int,
	autoAddedModels int,
	failedChannelIDs []int,
	channelSummaries []upstreamModelUpdateChannelSummary,
	addModelSamples []string,
	removeModelSamples []string,
) string {
	var builder strings.Builder
	failedChannels := len(failedChannelIDs)
	builder.WriteString(i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateSummary, map[string]any{
		"Checked":   checkedChannels,
		"Changed":   changedChannels,
		"Added":     detectedAddModels,
		"Removed":   detectedRemoveModels,
		"AutoAdded": autoAddedModels,
		"Failed":    failedChannels,
	}))

	if len(channelSummaries) > 0 {
		displayCount := min(len(channelSummaries), channelUpstreamModelUpdateNotifyMaxChannelDetails)
		builder.WriteString("\n\n")
		builder.WriteString(i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateChangedChannels, map[string]any{
			"Shown": displayCount,
			"Total": len(channelSummaries),
		}))
		for _, summary := range channelSummaries[:displayCount] {
			builder.WriteString(fmt.Sprintf("\n- %s (+%d / -%d)", summary.ChannelName, summary.AddCount, summary.RemoveCount))
		}
		if len(channelSummaries) > displayCount {
			builder.WriteString("\n- ")
			builder.WriteString(i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateMoreChannels, map[string]any{
				"Count": len(channelSummaries) - displayCount,
			}))
		}
	}

	normalizedAddModelSamples := normalizeModelNames(addModelSamples)
	if len(normalizedAddModelSamples) > 0 {
		displayCount := min(len(normalizedAddModelSamples), channelUpstreamModelUpdateNotifyMaxModelDetails)
		builder.WriteString("\n\n")
		builder.WriteString(i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateAddedModels, map[string]any{
			"Shown":  displayCount,
			"Total":  len(normalizedAddModelSamples),
			"Models": strings.Join(normalizedAddModelSamples[:displayCount], ", "),
		}))
		if len(normalizedAddModelSamples) > displayCount {
			builder.WriteString(i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateMoreOmitted, map[string]any{
				"Count": len(normalizedAddModelSamples) - displayCount,
			}))
		}
	}

	normalizedRemoveModelSamples := normalizeModelNames(removeModelSamples)
	if len(normalizedRemoveModelSamples) > 0 {
		displayCount := min(len(normalizedRemoveModelSamples), channelUpstreamModelUpdateNotifyMaxModelDetails)
		builder.WriteString("\n\n")
		builder.WriteString(i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateRemovedModels, map[string]any{
			"Shown":  displayCount,
			"Total":  len(normalizedRemoveModelSamples),
			"Models": strings.Join(normalizedRemoveModelSamples[:displayCount], ", "),
		}))
		if len(normalizedRemoveModelSamples) > displayCount {
			builder.WriteString(i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateMoreOmitted, map[string]any{
				"Count": len(normalizedRemoveModelSamples) - displayCount,
			}))
		}
	}

	if failedChannels > 0 {
		displayCount := min(failedChannels, channelUpstreamModelUpdateNotifyMaxFailedChannelIDs)
		displayIDs := lo.Map(failedChannelIDs[:displayCount], func(channelID int, _ int) string {
			return fmt.Sprintf("%d", channelID)
		})
		builder.WriteString("\n\n")
		builder.WriteString(i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateFailedChannels, map[string]any{
			"Shown": displayCount,
			"Total": failedChannels,
			"Ids":   strings.Join(displayIDs, ", "),
		}))
		if failedChannels > displayCount {
			builder.WriteString(i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateMoreOmitted, map[string]any{
				"Count": failedChannels - displayCount,
			}))
		}
	}
	return builder.String()
}

type upstreamModelUpdateSummary struct {
	CheckedChannels      int    `json:"checked_channels"`
	ChangedChannels      int    `json:"changed_channels"`
	DetectedAddModels    int    `json:"detected_add_models"`
	DetectedRemoveModels int    `json:"detected_remove_models"`
	FailedChannels       int    `json:"failed_channels"`
	AutoAddedModels      int    `json:"auto_added_models"`
	Interrupted          bool   `json:"interrupted,omitempty"`
	FatalError           string `json:"fatal_error,omitempty"`
}

// modelUpdateTaskError prevents the scheduler from recording a partial or
// interrupted model scan as a successful run. Per-channel failures remain in
// the result payload, while the task history also gets a truthful failed state.
func modelUpdateTaskError(summary upstreamModelUpdateSummary) error {
	if summary.Interrupted {
		return context.Canceled
	}
	if message := strings.TrimSpace(summary.FatalError); message != "" {
		return errors.New(message)
	}
	if summary.FailedChannels > 0 {
		return fmt.Errorf("upstream model update failed for %d channel(s)", summary.FailedChannels)
	}
	return nil
}

// runChannelUpstreamModelUpdateTaskOnce runs one synchronous upstream model
// detection cycle and returns a summary for system task history. It honors ctx
// cancellation between batches so a runner that loses its lease stops promptly.
// force bypasses the per-channel minimum check interval and allowAutoApply lets
// channels with auto-sync enabled adopt detected models automatically. The
// scheduled job calls (force=false, allowAutoApply=true); the manual "detect
// all" trigger calls (force=true, allowAutoApply=false) so it always re-checks
// and only stages changes for explicit review.
func runChannelUpstreamModelUpdateTaskOnce(ctx context.Context, force bool, allowAutoApply bool, report func(processed, total int)) upstreamModelUpdateSummary {
	checkedChannels := 0
	failedChannels := 0
	failedChannelIDs := make([]int, 0)
	changedChannels := 0
	detectedAddModels := 0
	detectedRemoveModels := 0
	autoAddedModels := 0
	channelSummaries := make([]upstreamModelUpdateChannelSummary, 0)
	addModelSamples := make([]string, 0)
	removeModelSamples := make([]string, 0)
	refreshNeeded := false
	fatalError := ""

	// Count the enabled channels up front so progress can be reported as a
	// percentage; a count error is non-fatal (progress just won't show a %).
	var totalChannels int64
	if err := model.DB.Model(&model.Channel{}).Where("status = ?", common.ChannelStatusEnabled).Count(&totalChannels).Error; err != nil {
		totalChannels = 0
	}
	processed := 0

	lastID := 0
scanLoop:
	for {
		if ctx != nil && ctx.Err() != nil {
			break
		}
		var channels []*model.Channel
		query := model.DB.
			Select(channelUpstreamModelUpdateSelectFields).
			Where("status = ?", common.ChannelStatusEnabled).
			Order("id asc").
			Limit(channelUpstreamModelUpdateTaskBatchSize)
		if lastID > 0 {
			query = query.Where("id > ?", lastID)
		}
		err := query.Find(&channels).Error
		if err != nil {
			fatalError = err.Error()
			common.SysLog(common.LogText("upstream model update task query failed: %v", err))
			break
		}
		if len(channels) == 0 {
			break
		}
		lastID = channels[len(channels)-1].Id

		for _, channel := range channels {
			if channel == nil {
				continue
			}
			if ctx != nil && ctx.Err() != nil {
				break scanLoop
			}

			processed++
			if report != nil {
				report(processed, int(totalChannels))
			}

			settings := channel.GetOtherSettings()
			// The wizard's enable switch is now the single gate for detection.
			// Legacy channels without a saved schedule still run when their old
			// check switch is on; resolveChannelUpstreamSyncPolicy owns that bridge.
			policy := resolveChannelUpstreamSyncPolicy(channel.Id, &settings)
			if !policy.Enabled {
				continue
			}

			checkedChannels++
			modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdatesWithContext(ctx, channel, &settings, force, allowAutoApply)
			if err != nil {
				failedChannels++
				failedChannelIDs = append(failedChannelIDs, channel.Id)
				common.SysLog(common.LogText("upstream model update check failed: channel_id=%d channel_name=%s err=%v", channel.Id, channel.Name, err))
				continue
			}
			currentAddModels := normalizeModelNames(settings.UpstreamModelUpdateLastDetectedModels)
			currentRemoveModels := normalizeModelNames(settings.UpstreamModelUpdateLastRemovedModels)
			currentAddCount := len(currentAddModels) + autoAdded
			currentRemoveCount := len(currentRemoveModels)
			detectedAddModels += currentAddCount
			detectedRemoveModels += currentRemoveCount
			if currentAddCount > 0 || currentRemoveCount > 0 {
				changedChannels++
				channelSummaries = append(channelSummaries, upstreamModelUpdateChannelSummary{
					ChannelName: channel.Name,
					AddCount:    currentAddCount,
					RemoveCount: currentRemoveCount,
				})
			}
			addModelSamples = mergeModelNames(addModelSamples, currentAddModels)
			removeModelSamples = mergeModelNames(removeModelSamples, currentRemoveModels)
			if modelsChanged {
				refreshNeeded = true
			}
			autoAddedModels += autoAdded

			if common.RequestInterval > 0 {
				if ctx == nil {
					time.Sleep(common.RequestInterval)
				} else {
					select {
					case <-ctx.Done():
						break scanLoop
					case <-time.After(common.RequestInterval):
					}
				}
			}
		}

		if len(channels) < channelUpstreamModelUpdateTaskBatchSize {
			break
		}
	}

	if report != nil && (ctx == nil || ctx.Err() == nil) && fatalError == "" {
		report(int(totalChannels), int(totalChannels)) // mark complete only when the full scan finished
	}

	if refreshNeeded {
		refreshChannelRuntimeCache()
	}

	summary := upstreamModelUpdateSummary{
		CheckedChannels:      checkedChannels,
		ChangedChannels:      changedChannels,
		DetectedAddModels:    detectedAddModels,
		DetectedRemoveModels: detectedRemoveModels,
		FailedChannels:       failedChannels,
		AutoAddedModels:      autoAddedModels,
		Interrupted:          ctx != nil && ctx.Err() != nil,
		FatalError:           fatalError,
	}

	if checkedChannels > 0 || common.DebugEnabled {
		common.SysLog(common.LogText(
			"upstream model update task done: checked_channels=%d changed_channels=%d detected_add_models=%d detected_remove_models=%d failed_channels=%d auto_added_models=%d",
			checkedChannels,
			changedChannels,
			detectedAddModels,
			detectedRemoveModels,
			failedChannels,
			autoAddedModels,
		))
	}
	if changedChannels > 0 || failedChannels > 0 {
		now := common.GetTimestamp()
		if !shouldSendUpstreamModelUpdateNotification(now, changedChannels, failedChannels) {
			common.SysLog(common.LogText(
				"upstream model update notification skipped in 24h window: changed_channels=%d failed_channels=%d",
				changedChannels,
				failedChannels,
			))
			return summary
		}
		service.NotifyUpstreamModelUpdateWatchers(func(lang string) (string, string) {
			return i18n.Translate(lang, i18n.MsgChannelUpstreamUpdateNotifySubject),
				buildUpstreamModelUpdateTaskNotificationContent(
					lang,
					checkedChannels,
					changedChannels,
					detectedAddModels,
					detectedRemoveModels,
					autoAddedModels,
					failedChannelIDs,
					channelSummaries,
					addModelSamples,
					removeModelSamples,
				)
		})
	}
	return summary
}

func ApplyChannelUpstreamModelUpdates(c *gin.Context) {
	var req applyChannelUpstreamModelUpdatesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	if req.ID <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "invalid channel id",
		})
		return
	}

	channel, err := model.GetChannelById(req.ID, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	beforeSettings := channel.GetOtherSettings()
	ignoredModels := intersectModelNames(req.IgnoreModels, beforeSettings.UpstreamModelUpdateLastDetectedModels)

	addedModels, removedModels, remainingModels, remainingRemoveModels, modelsChanged, err := applyChannelUpstreamModelUpdates(
		channel,
		req.AddModels,
		req.IgnoreModels,
		req.RemoveModels,
	)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	if modelsChanged {
		refreshChannelRuntimeCache()
		// The applied channel models bump the channel topic, so every node
		// reloads the channel cache within seconds.
		model.BumpSyncTopic(model.SyncTopicChannels)
	}

	recordManageAudit(c, "channel.upstream_apply", map[string]any{
		"id": channel.Id,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"id":                      channel.Id,
			"added_models":            addedModels,
			"removed_models":          removedModels,
			"ignored_models":          ignoredModels,
			"remaining_models":        remainingModels,
			"remaining_remove_models": remainingRemoveModels,
			"models":                  channel.Models,
			"settings":                channel.OtherSettings,
		},
	})
}

func DetectChannelUpstreamModelUpdates(c *gin.Context) {
	var req applyChannelUpstreamModelUpdatesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	if req.ID <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "invalid channel id",
		})
		return
	}

	channel, err := model.GetChannelById(req.ID, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	settings := channel.GetOtherSettings()
	modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdatesWithContext(c.Request.Context(), channel, &settings, true, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if modelsChanged {
		refreshChannelRuntimeCache()
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": detectChannelUpstreamModelUpdatesResult{
			ChannelID:       channel.Id,
			ChannelName:     channel.Name,
			AddModels:       normalizeModelNames(settings.UpstreamModelUpdateLastDetectedModels),
			RemoveModels:    normalizeModelNames(settings.UpstreamModelUpdateLastRemovedModels),
			LastCheckTime:   settings.UpstreamModelUpdateLastCheckTime,
			AutoAddedModels: autoAdded,
		},
	})
}

func applyChannelUpstreamModelUpdates(
	channel *model.Channel,
	addModelsInput []string,
	ignoreModelsInput []string,
	removeModelsInput []string,
) (
	addedModels []string,
	removedModels []string,
	remainingModels []string,
	remainingRemoveModels []string,
	modelsChanged bool,
	err error,
) {
	settings := channel.GetOtherSettings()
	pendingAddModels := normalizeModelNames(settings.UpstreamModelUpdateLastDetectedModels)
	pendingRemoveModels := normalizeModelNames(settings.UpstreamModelUpdateLastRemovedModels)
	requestedAddModels := intersectModelNames(addModelsInput, pendingAddModels)
	// A channel already using isolated pricing must never start selling a newly
	// discovered model before that exact channel has a billable sale-price row.
	// Keep blocked names in the pending list so the operator can configure their
	// prices and retry; legacy GLOBAL pricing channels retain their old flow.
	addModels := requestedAddModels
	if model.ChannelScopedPricingRequired(channel.Id, settings.PricingMode) {
		addModels = subtractModelNames(requestedAddModels, unbillableChannelModels(channel.Id, requestedAddModels))
	}
	ignoreModels := intersectModelNames(ignoreModelsInput, pendingAddModels)
	removeModels := intersectModelNames(removeModelsInput, pendingRemoveModels)
	removeModels = subtractModelNames(removeModels, addModels)

	originModels := normalizeModelNames(channel.GetModels())
	nextModels := applySelectedModelChanges(originModels, addModels, removeModels)
	modelsChanged = !slices.Equal(originModels, nextModels)
	if modelsChanged {
		channel.Models = strings.Join(nextModels, ",")
	}

	settings.UpstreamModelUpdateIgnoredModels = mergeModelNames(settings.UpstreamModelUpdateIgnoredModels, ignoreModels)
	if len(addModels) > 0 {
		settings.UpstreamModelUpdateIgnoredModels = subtractModelNames(settings.UpstreamModelUpdateIgnoredModels, addModels)
	}
	remainingModels = subtractModelNames(pendingAddModels, append(addModels, ignoreModels...))
	remainingRemoveModels = subtractModelNames(pendingRemoveModels, removeModels)
	settings.UpstreamModelUpdateLastDetectedModels = remainingModels
	settings.UpstreamModelUpdateLastRemovedModels = remainingRemoveModels
	settings.UpstreamModelUpdateLastCheckTime = common.GetTimestamp()

	if err := updateChannelUpstreamModelSettings(channel, settings, modelsChanged); err != nil {
		return nil, nil, nil, nil, false, err
	}

	if modelsChanged {
		// Same rule as checkAndPersistChannelUpstreamModelUpdates: never
		// materialise abilities for a settings channel.
		if !model.IsChannelSettingID(channel.Id) {
			if err := channel.UpdateAbilities(nil); err != nil {
				return addModels, removeModels, remainingModels, remainingRemoveModels, true, err
			}
		}
	}
	return addModels, removeModels, remainingModels, remainingRemoveModels, modelsChanged, nil
}

func collectPendingApplyUpstreamModelChanges(settings dto.ChannelOtherSettings) (pendingAddModels []string, pendingRemoveModels []string) {
	return normalizeModelNames(settings.UpstreamModelUpdateLastDetectedModels), normalizeModelNames(settings.UpstreamModelUpdateLastRemovedModels)
}

func findEnabledChannelsAfterID(lastID int, batchSize int) ([]*model.Channel, error) {
	// Both administration pages feed this sweep. Relay ids stay below
	// ChannelSettingIDBase, so the union can be walked in one id-ordered pass
	// without duplicates: drain the relay table first, then channel_settings.
	channels := make([]*model.Channel, 0, batchSize)
	if lastID < model.ChannelSettingIDBase {
		relayQuery := model.DB.
			Select(channelUpstreamModelUpdateSelectFields).
			Where("status = ?", common.ChannelStatusEnabled).
			Order("id asc").
			Limit(batchSize)
		if lastID > 0 {
			relayQuery = relayQuery.Where("id > ?", lastID)
		}
		var relay []*model.Channel
		if err := relayQuery.Find(&relay).Error; err != nil {
			return nil, err
		}
		channels = append(channels, relay...)
	}
	if len(channels) < batchSize && model.DB.Migrator().HasTable(&model.ChannelSetting{}) {
		settingsQuery := model.DB.
			Model(&model.ChannelSetting{}).
			Select(channelUpstreamModelUpdateSelectFields).
			Where("status = ?", common.ChannelStatusEnabled).
			Order("id asc").
			Limit(batchSize - len(channels))
		if lastID >= model.ChannelSettingIDBase {
			settingsQuery = settingsQuery.Where("id > ?", lastID)
		}
		var rows []model.ChannelSetting
		if err := settingsQuery.Find(&rows).Error; err != nil {
			return nil, err
		}
		for i := range rows {
			channels = append(channels, rows[i].AsChannel())
		}
	}
	return channels, nil
}

func ApplyAllChannelUpstreamModelUpdates(c *gin.Context) {
	results := make([]applyAllChannelUpstreamModelUpdatesResult, 0)
	failed := make([]int, 0)
	refreshNeeded := false
	addedModelCount := 0
	removedModelCount := 0

	lastID := 0
	for {
		channels, err := findEnabledChannelsAfterID(lastID, channelUpstreamModelUpdateTaskBatchSize)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		if len(channels) == 0 {
			break
		}
		lastID = channels[len(channels)-1].Id

		for _, channel := range channels {
			if channel == nil {
				continue
			}

			settings := channel.GetOtherSettings()
			if !settings.UpstreamModelUpdateCheckEnabled {
				continue
			}

			pendingAddModels, pendingRemoveModels := collectPendingApplyUpstreamModelChanges(settings)
			if len(pendingAddModels) == 0 && len(pendingRemoveModels) == 0 {
				continue
			}

			addedModels, removedModels, remainingModels, remainingRemoveModels, modelsChanged, err := applyChannelUpstreamModelUpdates(
				channel,
				pendingAddModels,
				nil,
				pendingRemoveModels,
			)
			if err != nil {
				failed = append(failed, channel.Id)
				continue
			}
			if modelsChanged {
				refreshNeeded = true
			}
			addedModelCount += len(addedModels)
			removedModelCount += len(removedModels)
			results = append(results, applyAllChannelUpstreamModelUpdatesResult{
				ChannelID:             channel.Id,
				ChannelName:           channel.Name,
				AddedModels:           addedModels,
				RemovedModels:         removedModels,
				RemainingModels:       remainingModels,
				RemainingRemoveModels: remainingRemoveModels,
			})
		}

		if len(channels) < channelUpstreamModelUpdateTaskBatchSize {
			break
		}
	}

	if refreshNeeded {
		refreshChannelRuntimeCache()
	}

	recordManageAudit(c, "channel.upstream_apply_all", map[string]any{
		"count": len(results),
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"processed_channels": len(results),
			"added_models":       addedModelCount,
			"removed_models":     removedModelCount,
			"failed_channel_ids": failed,
			"results":            results,
		},
	})
}

// DetectAllChannelUpstreamModelUpdates enqueues a model_update system task
// (manual variant) instead of scanning inline. Routing the manual trigger
// through the framework gives it the same cross-instance lease dedup and run
// history as the scheduled scan. If any model_update task is already active, the
// manual run is rejected so the caller does not mistake a scheduled run for this
// manual one.
func DetectAllChannelUpstreamModelUpdates(c *gin.Context) {
	task, created, err := service.EnqueueSystemTask(model.SystemTaskTypeModelUpdate, modelUpdateTaskPayload{Manual: true})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if !created {
		msg := common.NewMessage("A model update task is already running or queued. Cannot start this manual task")
		common.ApiErrorStatus(c, http.StatusConflict, msg, gin.H{"data": gin.H{
			"task_id": task.TaskID,
			"status":  task.Status,
			"type":    task.Type,
		}})
		return
	}

	recordManageAudit(c, "channel.upstream_detect_all", map[string]any{
		"task_id": task.TaskID,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"task_id": task.TaskID,
			"status":  task.Status,
		},
	})
}

// pluginKeyIndex is the index of the key line key among the channel's keys,
// 0 when it is not one of them.
func pluginKeyIndex(channel *model.Channel, key string) int {
	for index, line := range channel.GetKeys() {
		if line == key {
			return index
		}
	}
	return 0
}

// fetchProviderPluginUpstreamModelIDs lists the models of a channel through
// its plugin's /v1/models relay route, as on an Advanced Custom channel. A
// route with the plugin converter answers in the vendor's format and
// convertResponse turns the reply into an OpenAI model list, chaining more
// pages when the vendor pages it.
func fetchProviderPluginUpstreamModelIDs(channel *model.Channel, plugin *jsplugin.LoadedPlugin) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	key, err := service.PluginModelListKey(ctx, channel, plugin)
	if err != nil {
		return nil, err
	}
	settings := channel.GetOtherSettings()
	settings.AdvancedCustom = plugin.Meta.ChannelRelayConfig(plugin.ChannelConfigFor(settings.PluginConfig))
	info := &relaycommon.RelayInfo{
		RelayFormat:    types.RelayFormatOpenAI,
		RelayMode:      relayconstant.RelayModeUnknown,
		RequestURLPath: dto.AdvancedCustomModelListPath,
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelType:          channel.Type,
			ChannelId:            channel.Id,
			ChannelIsMultiKey:    channel.ChannelInfo.IsMultiKey,
			ChannelMultiKeyIndex: pluginKeyIndex(channel, key),
			ChannelBaseUrl:       channel.GetBaseURL(),
			ApiKey:               key,
			ChannelSetting:       channel.GetSetting(),
			ChannelOtherSettings: settings,
		},
	}
	body, err := providerplugin.FetchModelList(ctx, plugin, info, providerplugin.ManagementClient{
		Override: func(headers http.Header, apiKey string) error {
			return applyFetchModelsHeaderOverrides(channel, apiKey, headers)
		},
		Send: func(request *http.Request) (*http.Response, error) {
			return sendChannelRequest(channel, request)
		},
	})
	if err != nil {
		return nil, sanitizeFetchModelsError(err, key)
	}
	return parseOpenAIModelIDs(body)
}
