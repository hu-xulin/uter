package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/i18n"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/jsplugin"
	relaychannel "github.com/uter-ai/uter/relay/channel"
	"github.com/uter-ai/uter/relay/channel/ollama"
	relaycommon "github.com/uter-ai/uter/relay/common"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/service/authz"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// controllerBackgroundTasks tracks the short-lived goroutines started by
// channel CRUD. Tests replace the global database between cases; without a
// way to join these tasks, an async price refresh from the previous case can
// keep writing to a database that the next case has already closed. The
// tracker preserves production behaviour (the work remains asynchronous)
// while making the lifecycle observable to tests.
type controllerBackgroundTaskTracker struct {
	inFlight atomic.Int64
}

var controllerBackgroundTasks controllerBackgroundTaskTracker

func goControllerTask(fn func()) {
	controllerBackgroundTasks.inFlight.Add(1)
	go func() {
		defer controllerBackgroundTasks.inFlight.Add(-1)
		fn()
	}()
}

func (t *controllerBackgroundTaskTracker) active() int {
	return int(t.inFlight.Load())
}

// wait drains in-flight controller tasks. It exists so tests that trigger
// background re-verification can join those tasks before tearing down their
// isolated database; production callers never block on it.
func (t *controllerBackgroundTaskTracker) wait() {
	deadline := time.Now().Add(10 * time.Second)
	for t.inFlight.Load() > 0 && time.Now().Before(deadline) {
		runtime.Gosched()
	}
}

type OpenAIModel struct {
	ID         string         `json:"id"`
	Object     string         `json:"object"`
	Created    int64          `json:"created"`
	OwnedBy    string         `json:"owned_by"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	Permission []struct {
		ID                 string `json:"id"`
		Object             string `json:"object"`
		Created            int64  `json:"created"`
		AllowCreateEngine  bool   `json:"allow_create_engine"`
		AllowSampling      bool   `json:"allow_sampling"`
		AllowLogprobs      bool   `json:"allow_logprobs"`
		AllowSearchIndices bool   `json:"allow_search_indices"`
		AllowView          bool   `json:"allow_view"`
		AllowFineTuning    bool   `json:"allow_fine_tuning"`
		Organization       string `json:"organization"`
		Group              string `json:"group"`
		IsBlocking         bool   `json:"is_blocking"`
	} `json:"permission"`
	Root   string `json:"root"`
	Parent string `json:"parent"`
}

type OpenAIModelsResponse struct {
	Data    []OpenAIModel `json:"data"`
	Success bool          `json:"success"`
}

func parseStatusFilter(statusParam string) int {
	switch strings.ToLower(statusParam) {
	case "enabled", "1":
		return common.ChannelStatusEnabled
	case "disabled", "0":
		return 0
	default:
		return -1
	}
}

func clearChannelInfo(channel *model.Channel) {
	channel.BalanceDetail = channel.GetBalanceDetail()
	// Never echo console-login secrets (password / encrypted envelope) to clients.
	redactUpstreamConsole(channel)
	if channel.ChannelInfo.IsMultiKey {
		channel.ChannelInfo.MultiKeyDisabledReason = nil
		channel.ChannelInfo.MultiKeyDisabledTime = nil
	}
}

func channelIDsFromChannels(channels []*model.Channel) []int {
	ids := make([]int, 0, len(channels))
	for _, channel := range channels {
		if channel != nil && channel.Id > 0 {
			ids = append(ids, channel.Id)
		}
	}
	return ids
}

func closeActiveChannelWebSockets(channelIDs []int) {
	service.CloseActiveWebSocketsForChannels(channelIDs, service.ChannelDisabledCloseReason)
}

// syncUpstreamMonitorForChannels best-effort reconciles automatic monitor
// tasks after channel CRUD. Monitoring is an observability sidecar: a sync
// failure is logged but never fails the channel operation itself.
func syncUpstreamMonitorForChannels(channelIDs []int) {
	for _, id := range channelIDs {
		if id <= 0 {
			continue
		}
		channel, err := model.GetChannelById(id, true)
		if err != nil || channel == nil {
			continue
		}
		if _, err := service.SyncChannelMonitor(channel); err != nil {
			common.SysError(common.LogText("upstream monitor sync for channel %d: %v", id, err))
		}
	}
}

// removeUpstreamMonitorForChannels best-effort removes channel-backed monitor
// tasks after channel deletion. Manual monitors (channel_id = 0) are untouched.
func removeUpstreamMonitorForChannels(channelIDs []int) {
	if len(channelIDs) == 0 {
		return
	}
	if err := service.RemoveChannelMonitors(channelIDs); err != nil {
		common.SysError(common.LogText("upstream monitor removal for channels %v: %v", channelIDs, err))
	}
}

func hasEnabledMultiKey(channel *model.Channel) bool {
	if channel == nil || !channel.ChannelInfo.IsMultiKey {
		return true
	}
	keys := channel.GetKeys()
	if len(keys) == 0 {
		return false
	}
	for i := range keys {
		if channel.ChannelInfo.MultiKeyStatusList == nil {
			return true
		}
		if status, ok := channel.ChannelInfo.MultiKeyStatusList[i]; !ok || status == common.ChannelStatusEnabled {
			return true
		}
	}
	return false
}

func disableMultiKeyChannelIfUnavailable(channel *model.Channel) bool {
	if channel == nil || !channel.ChannelInfo.IsMultiKey || hasEnabledMultiKey(channel) {
		return false
	}
	if channel.Status != common.ChannelStatusEnabled {
		return true
	}
	channel.Status = common.ChannelStatusManuallyDisabled
	info := channel.GetOtherInfo()
	info["status_reason"] = model.ChannelStatusReasonAllKeysDisabled
	info["status_time"] = common.GetTimestamp()
	channel.SetOtherInfo(info)
	return true
}

func restoreMultiKeyChannelIfAvailable(channel *model.Channel) {
	// Manual key disables and request-driven key failures both record the
	// all-keys reason; any later manual channel disable replaces it.
	disabled := channel.Status == common.ChannelStatusManuallyDisabled || channel.Status == common.ChannelStatusAutoDisabled
	if !disabled || !hasEnabledMultiKey(channel) {
		return
	}
	info := channel.GetOtherInfo()
	if info["status_reason"] != model.ChannelStatusReasonAllKeysDisabled {
		return
	}
	channel.Status = common.ChannelStatusEnabled
	info["status_reason"] = ""
	info["status_time"] = common.GetTimestamp()
	channel.SetOtherInfo(info)
}

func applyChannelStatusFilter(query *gorm.DB, statusFilter int) *gorm.DB {
	if statusFilter == common.ChannelStatusEnabled {
		return query.Where("status = ?", common.ChannelStatusEnabled)
	}
	if statusFilter == 0 {
		return query.Where("status != ?", common.ChannelStatusEnabled)
	}
	return query
}

func buildChannelListQuery(group string, statusFilter int, typeFilter int) *gorm.DB {
	query := model.DB.Model(&model.Channel{})
	// Draft channels (status=0, settings.draft=true) are the persisted first
	// step of the create wizard. If the wizard is abandoned before publish,
	// the draft row lingers. Hiding it from the management list made abandoned
	// drafts unmanageable "ghost" channels: operators saw a deleted channel
	// "turn into a disabled one" yet could not find or delete it. Show drafts
	// as ordinary disabled channels so they stay visible and removable. They
	// never route traffic: the channel cache only loads status=Enabled rows.
	query = model.ApplyChannelGroupFilter(query, group)
	query = applyChannelStatusFilter(query, statusFilter)
	if typeFilter >= 0 {
		query = query.Where("type = ?", typeFilter)
	}
	return query
}

func GetChannelOps(c *gin.Context) {
	snapshot := model.CurrentRequestPolicy()
	automaticDisable, source := snapshot.AutoDisable, "global"
	if value, present := c.GetQuery("auto_ban"); present {
		autoBan, err := strconv.ParseBool(value)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		automaticDisable = snapshot.AutoDisable && autoBan
		if snapshot.AutoDisable {
			source = "global_and_channel"
			if !autoBan {
				source = "channel"
			}
		}
	}
	common.ApiSuccess(c, gin.H{
		"retry_times":    snapshot.RetryTimes,
		"request_policy": gin.H{"automatic_disable": automaticDisable, "source": source},
	})
}

func GetChannelDefaultBaseURLs(c *gin.Context) {
	baseURLs := make(map[int]string)
	for channelType, baseURL := range constant.ChannelBaseURLs {
		if baseURL != "" {
			baseURLs[channelType] = baseURL
		}
	}
	common.ApiSuccess(c, baseURLs)
}

func GetAllChannels(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	channelData := make([]*model.Channel, 0)
	idSort, _ := strconv.ParseBool(c.Query("id_sort"))
	sortOptions := model.NewChannelSortOptions(c.Query("sort_by"), c.Query("sort_order"), idSort)
	enableTagMode, _ := strconv.ParseBool(c.Query("tag_mode"))
	groupFilter := model.NormalizeChannelGroupFilter(c.Query("group"))
	statusParam := c.Query("status")
	// statusFilter: -1 all, 1 enabled, 0 disabled (include auto & manual)
	statusFilter := parseStatusFilter(statusParam)
	// type filter
	typeStr := c.Query("type")
	typeFilter := -1
	if typeStr != "" {
		if t, err := strconv.Atoi(typeStr); err == nil {
			typeFilter = t
		}
	}

	var total int64

	if enableTagMode {
		tags, err := model.GetPaginatedChannelTags(buildChannelListQuery(groupFilter, statusFilter, typeFilter), pageInfo.GetStartIdx(), pageInfo.GetPageSize())
		if err != nil {
			common.SysError(common.LogText("failed to get paginated tags: %s", err.Error()))
			common.ApiErrorT(c, "Failed to fetch tags. Please try again later")
			return
		}
		total, err = model.CountChannelTags(buildChannelListQuery(groupFilter, statusFilter, typeFilter))
		if err != nil {
			common.SysError(common.LogText("failed to count tags: %s", err.Error()))
			common.ApiErrorT(c, "Failed to count tags. Please try again later")
			return
		}
		for _, tag := range tags {
			if tag == nil || *tag == "" {
				continue
			}
			var tagChannels []*model.Channel
			err := sortOptions.Apply(buildChannelListQuery(groupFilter, statusFilter, typeFilter).Where("tag = ?", *tag)).
				Omit("key").
				Find(&tagChannels).Error
			if err != nil {
				common.SysError(common.LogText("failed to get channels by tag: %s", err.Error()))
				common.ApiErrorT(c, "Failed to fetch channels with this tag. Please try again later")
				return
			}
			channelData = append(channelData, tagChannels...)
		}
	} else {
		if err := buildChannelListQuery(groupFilter, statusFilter, typeFilter).Count(&total).Error; err != nil {
			common.SysError(common.LogText("failed to count channels: %s", err.Error()))
			common.ApiErrorT(c, "Failed to count channels. Please try again later")
			return
		}

		err := sortOptions.Apply(buildChannelListQuery(groupFilter, statusFilter, typeFilter)).
			Limit(pageInfo.GetPageSize()).
			Offset(pageInfo.GetStartIdx()).
			Omit("key").
			Find(&channelData).Error
		if err != nil {
			common.SysError(common.LogText("failed to get channels: %s", err.Error()))
			common.ApiErrorT(c, "Failed to fetch channels. Please try again later")
			return
		}
	}

	for _, datum := range channelData {
		clearChannelInfo(datum)
	}

	countQuery := buildChannelListQuery(groupFilter, statusFilter, -1)
	var results []struct {
		Type  int64
		Count int64
	}
	if err := countQuery.Select("type, count(*) as count").Group("type").Find(&results).Error; err != nil {
		common.SysError(common.LogText("failed to count channel types: %s", err.Error()))
		common.ApiErrorT(c, "Failed to count channel types. Please try again later")
		return
	}
	typeCounts := make(map[int64]int64)
	for _, r := range results {
		typeCounts[r.Type] = r.Count
	}
	common.ApiSuccess(c, gin.H{
		"items":       channelData,
		"total":       total,
		"page":        pageInfo.GetPage(),
		"page_size":   pageInfo.GetPageSize(),
		"type_counts": typeCounts,
	})
	return
}

func buildFetchModelsHeaders(channel *model.Channel, key string) (http.Header, error) {
	var headers http.Header
	switch channel.Type {
	case constant.ChannelTypeAnthropic:
		headers = GetClaudeAuthHeader(key)
	default:
		headers = GetAuthHeader(key)
	}

	if err := applyFetchModelsHeaderOverrides(channel, key, headers); err != nil {
		return nil, err
	}
	return headers, nil
}

func applyFetchModelsHeaderOverrides(channel *model.Channel, key string, headers http.Header) error {
	info := &relaycommon.RelayInfo{
		IsChannelTest: true,
		ChannelMeta: &relaycommon.ChannelMeta{
			ApiKey:          key,
			HeadersOverride: channel.GetHeaderOverride(),
		},
	}
	overrides, err := relaychannel.ResolveHeaderOverride(info, nil)
	if err != nil {
		return err
	}
	for name, value := range overrides {
		headers.Set(name, value)
	}

	return nil
}

func FetchUpstreamModels(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}

	channel, err := model.GetChannelById(id, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	ids, err := fetchChannelUpstreamModelIDs(channel)
	if err != nil {
		common.ApiErrorT(c, "Failed to fetch models: {{error}}", map[string]any{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    ids,
	})
}

func FixChannelsAbilities(c *gin.Context) {
	success, fails, err := model.FixAbility()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"success": success,
			"fails":   fails,
		},
	})
}

func SearchChannels(c *gin.Context) {
	keyword := c.Query("keyword")
	group := c.Query("group")
	modelKeyword := c.Query("model")
	statusParam := c.Query("status")
	statusFilter := parseStatusFilter(statusParam)
	idSort, _ := strconv.ParseBool(c.Query("id_sort"))
	sortOptions := model.NewChannelSortOptions(c.Query("sort_by"), c.Query("sort_order"), idSort)
	enableTagMode, _ := strconv.ParseBool(c.Query("tag_mode"))
	channelData := make([]*model.Channel, 0)
	if enableTagMode {
		tags, err := model.SearchTags(keyword, group, modelKeyword, idSort)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		for _, tag := range tags {
			if tag != nil && *tag != "" {
				var tagChannels []*model.Channel
				err := sortOptions.Apply(buildChannelListQuery(group, -1, -1).Where("tag = ?", *tag)).
					Omit("key").
					Find(&tagChannels).Error
				if err != nil {
					common.ApiError(c, err)
					return
				}
				channelData = append(channelData, tagChannels...)
			}
		}
	} else {
		channels, err := model.SearchChannels(keyword, group, modelKeyword, idSort, sortOptions)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		channelData = channels
	}

	if statusFilter == common.ChannelStatusEnabled || statusFilter == 0 {
		filtered := make([]*model.Channel, 0, len(channelData))
		for _, ch := range channelData {
			if statusFilter == common.ChannelStatusEnabled && ch.Status != common.ChannelStatusEnabled {
				continue
			}
			if statusFilter == 0 && ch.Status == common.ChannelStatusEnabled {
				continue
			}
			filtered = append(filtered, ch)
		}
		channelData = filtered
	}

	// calculate type counts for search results
	typeCounts := make(map[int64]int64)
	for _, channel := range channelData {
		typeCounts[int64(channel.Type)]++
	}

	typeParam := c.Query("type")
	typeFilter := -1
	if typeParam != "" {
		if tp, err := strconv.Atoi(typeParam); err == nil {
			typeFilter = tp
		}
	}

	if typeFilter >= 0 {
		filtered := make([]*model.Channel, 0, len(channelData))
		for _, ch := range channelData {
			if ch.Type == typeFilter {
				filtered = append(filtered, ch)
			}
		}
		channelData = filtered
	}

	page, _ := strconv.Atoi(c.DefaultQuery("p", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	total := len(channelData)
	startIdx := min((page-1)*pageSize, total)
	endIdx := min(startIdx+pageSize, total)

	pagedData := channelData[startIdx:endIdx]

	for _, datum := range pagedData {
		clearChannelInfo(datum)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"items":       pagedData,
			"total":       total,
			"type_counts": typeCounts,
		},
	})
	return
}

// maskedChannelKey builds a display-only redacted view of a channel key, one
// line per credential. Plugin credential lines are summarized first so their
// embedded secrets never reach the browser. The result is safe to hand to the
// edit drawer for a starred placeholder; revealing plaintext still requires
// GetChannelKey's security verification.
func maskedChannelKey(key string) string {
	if key == "" {
		return ""
	}
	lines := strings.Split(strings.Trim(key, "\n"), "\n")
	masked := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		masked = append(masked, common.MaskSecretValue(jsplugin.RedactCredentialLines(line)))
	}
	return strings.Join(masked, "\n")
}

func GetChannel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	channel, err := model.GetChannelById(id, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if channel != nil {
		clearChannelInfo(channel)
	}
	// Return a masked key for the edit drawer so it can show a starred
	// placeholder by default, exactly like the API-key listing. Fetch the
	// plaintext key in a separate, narrow query and never put it in the
	// response — revealing it still goes through GetChannelKey + verification.
	if channel != nil {
		if full, keyErr := model.GetChannelById(id, true); keyErr == nil && full != nil {
			channel.MaskedKey = maskedChannelKey(full.Key)
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    channel,
	})
	return
}

// GetChannelKey 获取渠道密钥（需要通过安全验证中间件）
// 此函数依赖 SecureVerificationRequired 中间件，确保用户已通过安全验证
func GetChannelKey(c *gin.Context) {
	channelId, err := strconv.Atoi(c.Param("id"))
	if err != nil || channelId <= 0 {
		common.ApiErrorT(c, "Invalid channel ID")
		return
	}

	// 获取渠道信息（包含密钥）
	channel, err := model.GetChannelById(channelId, true)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		common.ApiErrorT(c, "Channel does not exist")
		return
	}
	if err != nil {
		writeSecurityOperationError(c, err)
		return
	}

	// 记录操作审计日志（高危：查看渠道密钥）
	recordManageAudit(c, "channel.key_view", map[string]any{
		"id":   channelId,
		"name": channel.Name,
	})

	// 返回渠道密钥；插件凭证只显示摘要，绝不回显密钥。
	common.ApiSuccessT(c, "Fetched successfully", map[string]any{
		"key": jsplugin.RedactCredentialLines(channel.Key),
	})
}

// maxTaskExtendPluginKeys bounds the plugins one New API channel can be
// extended with; it comfortably covers every built-in and installed plugin.
const maxTaskExtendPluginKeys = 32

// validateChannel 通用的渠道校验函数
// checkPluginChannelKeys runs the checkKey of a task plugin channel's plugin
// on the key lines an administrator typed in: those of key that storedKey
// does not hold.
func checkPluginChannelKeys(c *gin.Context, channel *model.Channel, key, storedKey string) error {
	if channel == nil || channel.Type != constant.ChannelTypeTaskPlugin {
		return nil
	}
	plugin, ok := jsplugin.DefaultRegistry.Get(channel.GetSetting().TaskPluginKey)
	if !ok {
		return nil
	}
	config := plugin.ChannelConfigFor(channel.GetOtherSettings().PluginConfig)
	return service.CheckPluginKeys(c.Request.Context(), plugin, channel.GetBaseURL(), config, key, storedKey, i18n.StatedLang(c))
}

// normalizePluginConfig validates the plugin config in the channel's settings
// and stores it as the schema reads it: declared properties only, defaults
// left to the read.
func normalizePluginConfig(channel *model.Channel, plugin *jsplugin.LoadedPlugin) error {
	otherSettings := channel.GetOtherSettings()
	config, err := plugin.ValidateChannelConfig(otherSettings.PluginConfig)
	if err != nil {
		return common.NewMessage("Invalid plugin config: {{error}}", map[string]any{"error": err.Error()})
	}
	if plugin.Meta.ChannelConfig == nil || string(config) == "{}" {
		config = nil
	}
	if !bytes.Equal(config, otherSettings.PluginConfig) {
		otherSettings.PluginConfig = config
		channel.SetOtherSettings(otherSettings)
	}
	return nil
}

// validateChannelNameLength enforces the web wizard's 100-character ceiling on
// every API path (add, update, Uter-API and draft creation) so a direct caller
// cannot persist a name that breaks channel lists and pricing cards. Count
// runes, not bytes, to match the frontend zod max(100). An empty name is left
// untouched because the creation flow auto-names it.
func validateChannelNameLength(name string) error {
	if utf8.RuneCountInString(name) > 100 {
		return common.NewMessage("Channel name must not exceed 100 characters")
	}
	return nil
}

func validateChannel(channel *model.Channel, isAdd bool) error {
	if channel == nil {
		return fmt.Errorf("channel cannot be empty")
	}
	if err := validateChannelNameLength(channel.Name); err != nil {
		return err
	}
	// A bare host is accepted from the form but every relay path concatenates a
	// path onto it, which fails with `unsupported protocol scheme ""`. Persist a
	// normalised absolute URL instead.
	if channel.BaseURL != nil {
		if base := strings.TrimSpace(*channel.BaseURL); base != "" && !strings.Contains(base, "://") {
			base = "https://" + base
			channel.BaseURL = &base
		}
	}
	// Bailian paths are appended to the host root, so a pasted
	// `/compatible-mode/v1` suffix or the bare Alibaba Cloud host must not be
	// persisted as the destination.
	if constant.IsBailianCustomWizardChannelType(channel.Type) && channel.BaseURL != nil {
		if base := normalizeBailianChannelBaseURL(*channel.BaseURL); base != "" {
			channel.BaseURL = &base
		}
		if service.IsBailianConsoleURL(*channel.BaseURL) {
			return fmt.Errorf(
				"invalid Alibaba Bailian console login URL cannot be used as the API Base URL; use the workspace endpoint built from region and workspace ID",
			)
		}
	}
	if constant.IsBailianCustomWizardChannelType(channel.Type) &&
		(channel.BaseURL == nil || strings.TrimSpace(*channel.BaseURL) == "") {
		// GetBaseURL() transparently falls back to the built-in Ali endpoint,
		// so it cannot distinguish "omitted" from "explicitly cleared". Bailian
		// needs a real workspace endpoint: the fallback resolves to an
		// Unspecified region and silently produces zero price rows.
		return fmt.Errorf("Alibaba Bailian base URL cannot be empty")
	}

	// 校验 channel settings
	if err := channel.ValidateSettings(); err != nil {
		return common.NewMessage("Invalid channel settings format: {{error}}", map[string]any{"error": err.Error()})
	}
	if channel.Type == constant.ChannelTypeTaskPlugin {
		pluginKey := strings.TrimSpace(channel.GetSetting().TaskPluginKey)
		if pluginKey == "" {
			return fmt.Errorf("task plugin key is required")
		}
		if len(pluginKey) > 30 {
			return fmt.Errorf("task plugin key must not exceed 30 characters")
		}
		plugin, ok := jsplugin.DefaultRegistry.Get(pluginKey)
		if !ok {
			return fmt.Errorf("task plugin %q is not registered", pluginKey)
		}
		if !plugin.Engine.HasExport("buildSubmitRequest") && !plugin.Meta.HasProviderPart() {
			return common.NewMessage("Plugin {{plugin}} only processes requests and cannot be a channel type", map[string]any{"plugin": pluginKey})
		}
		if channel.BaseURL == nil || strings.TrimSpace(*channel.BaseURL) == "" {
			// The plugin default is persisted onto the channel instead of being
			// resolved per request, so the destination host stays an auditable
			// channel property that only an administrator edit can change.
			if plugin.Meta.BaseURL == "" {
				return fmt.Errorf("base URL is required for task plugin channels")
			}
			defaultBaseURL := plugin.Meta.BaseURL
			channel.BaseURL = &defaultBaseURL
		}
		if err := normalizePluginConfig(channel, plugin); err != nil {
			return err
		}
	}

	setting := channel.GetSetting()
	if !constant.IsUterRelayProtocolChannelType(channel.Type) && len(setting.TaskExtendPluginKeys) > 0 {
		return fmt.Errorf("task_extend_plugin_keys is only supported on Uter relay channels")
	}
	if constant.IsUterRelayProtocolChannelType(channel.Type) {
		if len(setting.TaskExtendPluginKeys) > maxTaskExtendPluginKeys {
			return fmt.Errorf("task_extend_plugin_keys must not exceed %d plugins", maxTaskExtendPluginKeys)
		}
		// The single key stays valid on a Uter relay channel, so both bindings are
		// checked as one set.
		keys := setting.TaskExtendPluginKeys
		if setting.TaskPluginKey != "" {
			keys = append([]string{setting.TaskPluginKey}, keys...)
		}
		bound := make(map[string]struct{}, len(keys))
		for _, key := range keys {
			if key == "" || key != strings.TrimSpace(key) {
				return fmt.Errorf("task plugin key %q is invalid", key)
			}
			if len(key) > 30 {
				return fmt.Errorf("task plugin key must not exceed 30 characters")
			}
			if _, duplicate := bound[key]; duplicate {
				return fmt.Errorf("task plugin %q is bound more than once", key)
			}
			plugin, ok := jsplugin.DefaultRegistry.Get(key)
			if !ok {
				return fmt.Errorf("task plugin %q is not registered", key)
			}
			if !plugin.Meta.SupportsUpstream(jsplugin.UpstreamKindNewAPI) {
				return fmt.Errorf("task plugin %q does not support a Uter relay upstream and cannot be bound to a Uter relay channel", key)
			}
			bound[key] = struct{}{}
		}
	}

	if constant.IsUterRelayProtocolChannelType(channel.Type) && strings.TrimSpace(channel.GetBaseURL()) == "" {
		return fmt.Errorf("Uter relay channel base URL cannot be empty")
	}
	if channel.Type == constant.ChannelTypeVLLM && strings.TrimSpace(channel.GetBaseURL()) == "" {
		return fmt.Errorf("vLLM channel base URL cannot be empty")
	}
	if channel.Type == constant.ChannelTypeSGLang && strings.TrimSpace(channel.GetBaseURL()) == "" {
		return fmt.Errorf("SGLang channel base URL cannot be empty")
	}

	// 如果是添加操作，检查 channel 和 key 是否为空
	if isAdd {
		// A channel of a plugin that logs in may start without a key and wait
		// for a login; batch mode makes one channel per key, so it still
		// needs keys.
		if channel.Key == "" && !service.ChannelSupportsPluginLogin(channel) {
			return fmt.Errorf("channel cannot be empty")
		}

		// 检查模型名称长度是否超过 255
		for _, m := range channel.GetModels() {
			if len(m) > 255 {
				return common.NewMessage("Model name is too long: {{model}}", map[string]any{"model": m})
			}
		}
	}

	// VertexAI 特殊校验
	if channel.Type == constant.ChannelTypeVertexAi {
		if channel.Other == "" {
			return common.NewMessage("Deployment region cannot be empty")
		}

		regionMap, err := common.StrToMap(channel.Other)
		if err != nil {
			return common.NewMessage("Deployment region must be valid JSON, for example {{example}}", map[string]any{"example": `{"default": "us-central1", "region2": "us-east1"}`})
		}

		if regionMap["default"] == nil {
			return common.NewMessage("Deployment region must include a default field")
		}

		switch channel.GetOtherSettings().VertexAPIVersion {
		case "", "v1", "v1beta1":
		default:
			return common.NewMessage("Vertex AI API version must be v1 or v1beta1")
		}
	}

	// Codex OAuth key validation (optional, only when JSON object is provided)
	if channel.Type == constant.ChannelTypeCodex {
		trimmedKey := strings.TrimSpace(channel.Key)
		if isAdd || trimmedKey != "" {
			if !strings.HasPrefix(trimmedKey, "{") {
				return fmt.Errorf("Codex key must be a valid JSON object")
			}
			var keyMap map[string]any
			if err := common.Unmarshal([]byte(trimmedKey), &keyMap); err != nil {
				return fmt.Errorf("Codex key must be a valid JSON object")
			}
			if v, ok := keyMap["access_token"]; !ok || v == nil || strings.TrimSpace(fmt.Sprintf("%v", v)) == "" {
				return fmt.Errorf("Codex key JSON must include access_token")
			}
			if v, ok := keyMap["account_id"]; !ok || v == nil || strings.TrimSpace(fmt.Sprintf("%v", v)) == "" {
				return fmt.Errorf("Codex key JSON must include account_id")
			}
		}
	}

	return nil
}

func RefreshCodexChannelCredential(c *gin.Context) {
	channelId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, fmt.Errorf("invalid channel id: %w", err))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	oauthKey, ch, err := service.RefreshCodexChannelCredential(ctx, channelId, service.CodexCredentialRefreshOptions{ResetCaches: true})
	if err != nil {
		common.SysError(common.LogText("failed to refresh codex channel credential: %s", err.Error()))
		common.ApiErrorT(c, "Failed to refresh credentials. Please try again later")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "refreshed",
		"data": gin.H{
			"expires_at":   oauthKey.Expired,
			"last_refresh": oauthKey.LastRefresh,
			"account_id":   oauthKey.AccountID,
			"email":        oauthKey.Email,
			"channel_id":   ch.Id,
			"channel_type": ch.Type,
			"channel_name": ch.Name,
		},
	})
}

type AddChannelRequest struct {
	Mode                      string                `json:"mode"`
	MultiKeyMode              constant.MultiKeyMode `json:"multi_key_mode"`
	BatchAddSetKeyPrefix2Name bool                  `json:"batch_add_set_key_prefix_2_name"`
	Channel                   *model.Channel        `json:"channel"`
}

func getVertexArrayKeys(keys string) ([]string, []int, error) {
	if keys == "" {
		return nil, nil, nil
	}
	var keyArray []any
	err := common.Unmarshal([]byte(keys), &keyArray)
	if err != nil {
		return nil, nil, common.NewMessage("Batch-adding Vertex AI keys requires a JSON array, for example {{example}}. Check the input: {{error}}", map[string]any{"example": "[{key1}, {key2}...]", "error": err.Error()})
	}
	cleanKeys := make([]string, 0, len(keyArray))
	inputIndices := make([]int, 0, len(keyArray))
	for i, key := range keyArray {
		var keyStr string
		switch v := key.(type) {
		case string:
			keyStr = strings.TrimSpace(v)
		default:
			bytes, err := common.Marshal(v)
			if err != nil {
				return nil, nil, common.NewMessage("Failed to encode Vertex AI key JSON: {{error}}", map[string]any{"error": err.Error()})
			}
			keyStr = string(bytes)
		}
		if keyStr != "" {
			cleanKeys = append(cleanKeys, keyStr)
			inputIndices = append(inputIndices, i)
		}
	}
	if len(cleanKeys) == 0 {
		return nil, nil, common.NewMessage("Vertex AI keys for batch adding cannot be empty")
	}
	return cleanKeys, inputIndices, nil
}

func AddChannel(c *gin.Context) {
	addChannelRequest := AddChannelRequest{}
	err := c.ShouldBindJSON(&addChannelRequest)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	// Binding a plugin needs the same permission on a New API channel as the
	// type-61 channel dedicated to it.
	if addChannelRequest.Channel != nil &&
		(addChannelRequest.Channel.Type == constant.ChannelTypeTaskPlugin || len(addChannelRequest.Channel.GetSetting().TaskPluginBindings()) > 0) &&
		!authz.Can(c.GetInt("id"), c.GetInt("role"), authz.TaskPluginBind) {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "task plugin channels require the task_plugin.bind permission",
		})
		return
	}

	baseURLFromPluginDefault := addChannelRequest.Channel != nil &&
		addChannelRequest.Channel.Type == constant.ChannelTypeTaskPlugin &&
		(addChannelRequest.Channel.BaseURL == nil || strings.TrimSpace(*addChannelRequest.Channel.BaseURL) == "")
	// 优特精选/优特百炼/优特-API 的连接信息由系统设置在服务端补齐；浏览器提交不携带明文，
	// 也不需要经过页面验证展开。必须先于校验和落库执行，确保补全后的值参与校验。
	// 如果 key 来自某个按「密钥种类」保存的槽位，则该槽位的添加模式一并生效。
	credentialFill, err := applyChannelProviderCredentialsDetailed(addChannelRequest.Channel)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if credentialFill.UsedSavedKey && credentialFill.Mode != "" {
		addChannelRequest.Mode = credentialFill.Mode
		addChannelRequest.MultiKeyMode = credentialFill.MultiKeyMode
	}
	// 使用统一的校验函数
	if err := validateChannel(addChannelRequest.Channel, true); err != nil {
		common.ApiError(c, err)
		return
	}
	// The accessible user group always defaults to "default". The frontend
	// seeds this value, but API clients and drafts may omit it; fill it before
	// persistence so every newly created channel is reachable by the default
	// group regardless of the caller.
	if strings.TrimSpace(addChannelRequest.Channel.Group) == "" {
		addChannelRequest.Channel.Group = "default"
	}
	// Encrypt the optional console-login password before any persistence.
	if err := normalizeUpstreamConsoleOnSave(addChannelRequest.Channel, nil); err != nil {
		common.ApiError(c, err)
		return
	}
	if err := checkPluginChannelKeys(c, addChannelRequest.Channel, addChannelRequest.Channel.Key, ""); err != nil {
		common.ApiError(c, err)
		return
	}
	if strings.TrimSpace(addChannelRequest.Channel.Key) == "" &&
		service.ChannelSupportsPluginLogin(addChannelRequest.Channel) &&
		addChannelRequest.Mode == "batch" {
		common.ApiError(c, fmt.Errorf("channel cannot be empty"))
		return
	}

	// Uter-API channels created through the generic endpoint must start in the
	// same pending, disabled state as the dedicated wizard. Without this they
	// are inserted with GORM's enabled default and can be routed before any
	// channel-scoped price exists.
	// Bailian uses the same gate: a channel is never routable until endpoint,
	// keys, catalogue, prices and per-model billing have all been verified.
	// Only accurately recognised Bailian endpoints are affected; other
	// ChannelTypeAli channels keep their existing creation behaviour.
	bailianPending := constant.IsBailianCustomWizardChannelType(addChannelRequest.Channel.Type) &&
		service.IsBailianBaseURL(addChannelRequest.Channel.GetBaseURL())
	if constant.IsUterAPIChannelType(addChannelRequest.Channel.Type) ||
		constant.IsUterClaudeChannelType(addChannelRequest.Channel.Type) ||
		constant.IsUterGPTChannelType(addChannelRequest.Channel.Type) || bailianPending {
		settings := addChannelRequest.Channel.GetOtherSettings()
		settings.PricingMode = dto.ChannelPricingModeScopedPending
		addChannelRequest.Channel.SetOtherSettings(settings)
	}
	addChannelRequest.Channel.CreatedTime = common.GetTimestamp()
	keys := make([]string, 0)
	inputIndices := make([]int, 0)
	switch addChannelRequest.Mode {
	case "multi_to_single":
		addChannelRequest.Channel.ChannelInfo.IsMultiKey = true
		addChannelRequest.Channel.ChannelInfo.MultiKeyMode = addChannelRequest.MultiKeyMode
		if addChannelRequest.Channel.Type == constant.ChannelTypeVertexAi && addChannelRequest.Channel.GetOtherSettings().VertexKeyType != dto.VertexKeyTypeAPIKey {
			array, indices, err := getVertexArrayKeys(addChannelRequest.Channel.Key)
			if err != nil {
				common.ApiError(c, err)
				return
			}
			addChannelRequest.Channel.ChannelInfo.MultiKeySize = len(array)
			addChannelRequest.Channel.Key = strings.Join(array, "\n")
			inputIndices = indices
		} else {
			cleanKeys := make([]string, 0)
			for i, key := range strings.Split(addChannelRequest.Channel.Key, "\n") {
				if key == "" {
					continue
				}
				key = strings.TrimSpace(key)
				cleanKeys = append(cleanKeys, key)
				inputIndices = append(inputIndices, i)
			}
			addChannelRequest.Channel.ChannelInfo.MultiKeySize = len(cleanKeys)
			addChannelRequest.Channel.Key = strings.Join(cleanKeys, "\n")
		}
		keys = []string{addChannelRequest.Channel.Key}
	case "batch":
		if addChannelRequest.Channel.Type == constant.ChannelTypeVertexAi && addChannelRequest.Channel.GetOtherSettings().VertexKeyType != dto.VertexKeyTypeAPIKey {
			// multi json
			keys, inputIndices, err = getVertexArrayKeys(addChannelRequest.Channel.Key)
			if err != nil {
				common.ApiError(c, err)
				return
			}
		} else {
			keys = strings.Split(addChannelRequest.Channel.Key, "\n")
			for i := range keys {
				inputIndices = append(inputIndices, i)
			}
		}
	case "single":
		keys = []string{addChannelRequest.Channel.Key}
		inputIndices = []int{0}
	default:
		common.ApiErrorT(c, "Unsupported add mode")
		return
	}

	channels := make([]model.Channel, 0, len(keys))
	channelInputIndices := make([][]int, 0, len(keys))
	for i, key := range keys {
		if key == "" {
			continue
		}
		localChannel := addChannelRequest.Channel
		localChannel.Key = key
		if addChannelRequest.BatchAddSetKeyPrefix2Name && len(keys) > 1 {
			keyPrefix := localChannel.Key
			if len(localChannel.Key) > 8 {
				keyPrefix = localChannel.Key[:8]
			}
			localChannel.Name = fmt.Sprintf("%s %s", localChannel.Name, keyPrefix)
		}
		channels = append(channels, *localChannel)
		if addChannelRequest.Mode == "multi_to_single" {
			channelInputIndices = append(channelInputIndices, inputIndices)
		} else {
			channelInputIndices = append(channelInputIndices, []int{inputIndices[i]})
		}
	}
	ids := make([]int, len(channels))
	for i := range channels {
		if constant.IsBailianCustomWizardChannelType(channels[i].Type) && service.IsBailianBaseURL(channels[i].GetBaseURL()) {
			// Bind the first verification attempt to the exact submitted config.
			// The async task re-checks this generation/fingerprint before every
			// write and again inside the atomic activation transaction.
			settings := channels[i].GetOtherSettings()
			settings.PricingMode = dto.ChannelPricingModeScopedPending
			settings.BailianVerification = &dto.ChannelVerificationState{
				Generation:  1,
				Fingerprint: model.ChannelConfigFingerprint(&channels[i]),
				Status:      dto.ChannelVerificationPending,
			}
			channels[i].SetOtherSettings(settings)
		}
		batch := []model.Channel{channels[i]}
		var err error
		if constant.IsUterAPIChannelType(channels[i].Type) ||
			constant.IsUterClaudeChannelType(channels[i].Type) ||
			constant.IsUterGPTChannelType(channels[i].Type) ||
			(constant.IsBailianCustomWizardChannelType(channels[i].Type) && service.IsBailianBaseURL(channels[i].GetBaseURL())) {
			// A Bailian or type-64 channel must never be visible as enabled
			// before its channel-scoped price has been verified. This insert is
			// transactional: status=0 and disabled abilities commit together.
			err = model.BatchInsertChannelsAsDisabled(batch)
		} else {
			err = model.BatchInsertChannels(batch)
		}
		if err != nil {
			common.ApiError(c, err)
			return
		}
		channels[i] = batch[0]
		ids[i] = channels[i].Id
	}
	createAudit := map[string]any{
		"name":  addChannelRequest.Channel.Name,
		"type":  addChannelRequest.Channel.Type,
		"count": len(channels),
	}
	if baseURLFromPluginDefault {
		createAudit["base_url_source"] = "plugin_default"
	}
	recordManageAudit(c, "channel.create", createAudit)
	results := make([]gin.H, 0, len(inputIndices))
	for i, channel := range channels {
		for _, inputIndex := range channelInputIndices[i] {
			results = append(results, gin.H{"input_index": inputIndex, "channel_id": channel.Id})
		}
	}
	uterAPIIDs := make([]int, 0, len(ids))
	for i, created := range channels {
		if (constant.IsUterAPIChannelType(created.Type) ||
			constant.IsUterClaudeChannelType(created.Type) ||
			constant.IsUterGPTChannelType(created.Type)) && ids[i] > 0 {
			uterAPIIDs = append(uterAPIIDs, ids[i])
		}
	}
	if len(uterAPIIDs) > 0 {
		// The upstream billing group must come from the System Settings
		// credential slot that supplied the key, never from Channel.Group.
		upstreamGroup, groupErr := resolveGenericUterAPIUpstreamGroup(credentialFill, addChannelRequest.Channel.Group)
		if groupErr != nil {
			common.SysError(common.LogText("Uter-API generic create skipped pricing verification: %v", groupErr))
			for _, id := range uterAPIIDs {
				common.SysError(common.LogText("Uter-API channel stays disabled: channel_id=%d, reason=%s", id, groupErr.Error()))
			}
		} else {
			goControllerTask(func() {
				syncUterAPIPricingAfterGenericCreate(c.Request.Context(), uterAPIIDs, upstreamGroup)
			})
		}
	}
	data := gin.H{"ids": ids, "results": results}
	if len(ids) == 1 {
		data["id"] = ids[0]
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    data,
	})
	// Auto-enrol non-internal channels into upstream monitoring. Draft channels
	// are skipped by SyncChannelMonitor and enrolled once published.
	syncUpstreamMonitorForChannels(ids)
	for i, channel := range channels {
		if constant.IsBailianCustomWizardChannelType(channel.Type) && ids[i] > 0 {
			channelID := ids[i]
			goControllerTask(func() {
				syncBailianAfterCreate(channelID)
			})
		}
	}
	return
}

func DeleteChannel(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	channelName := ""
	channelProxy := ""
	channelLookupFailed := false
	if existing, err := model.GetChannelById(id, false); err == nil && existing != nil {
		channelName = existing.Name
		channelProxy = existing.GetSetting().Proxy
	} else {
		channelLookupFailed = true
	}
	channel := model.Channel{Id: id}
	err := channel.Delete()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	if channelLookupFailed {
		service.ResetProxyClientCache()
	} else {
		service.InvalidateProxyClient(channelProxy)
	}
	recordManageAudit(c, "channel.delete", map[string]any{
		"id":   id,
		"name": channelName,
	})
	closeActiveChannelWebSockets([]int{id})
	removeUpstreamMonitorForChannels([]int{id})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
	return
}

func DeleteDisabledChannel(c *gin.Context) {
	var ids []int
	if err := model.DB.Model(&model.Channel{}).
		Where("status = ? or status = ?", common.ChannelStatusAutoDisabled, common.ChannelStatusManuallyDisabled).
		Pluck("id", &ids).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	rows, err := model.DeleteDisabledChannel()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	if rows > 0 {
		service.ResetProxyClientCache()
	}
	recordManageAudit(c, "channel.delete_disabled", map[string]any{
		"count": rows,
	})
	closeActiveChannelWebSockets(ids)
	removeUpstreamMonitorForChannels(ids)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    rows,
	})
	return
}

type ChannelTag struct {
	Tag            string  `json:"tag"`
	NewTag         *string `json:"new_tag"`
	Priority       *int64  `json:"priority"`
	Weight         *uint   `json:"weight"`
	ModelMapping   *string `json:"model_mapping"`
	Models         *string `json:"models"`
	Groups         *string `json:"groups"`
	ParamOverride  *string `json:"param_override"`
	HeaderOverride *string `json:"header_override"`
}

func DisableTagChannels(c *gin.Context) {
	channelTag := ChannelTag{}
	err := c.ShouldBindJSON(&channelTag)
	if err != nil || channelTag.Tag == "" {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channels, err := model.GetChannelsByTag(channelTag.Tag, false, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	ids := channelIDsFromChannels(channels)
	err = model.DisableChannelByTag(channelTag.Tag)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	recordManageAudit(c, "channel.tag_disable", map[string]any{
		"tag": channelTag.Tag,
	})
	closeActiveChannelWebSockets(ids)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
	return
}

func EnableTagChannels(c *gin.Context) {
	channelTag := ChannelTag{}
	err := c.ShouldBindJSON(&channelTag)
	if err != nil || channelTag.Tag == "" {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	err = model.EnableChannelByTag(channelTag.Tag)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	recordManageAudit(c, "channel.tag_enable", map[string]any{
		"tag": channelTag.Tag,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
	return
}

func EditTagChannels(c *gin.Context) {
	channelTag := ChannelTag{}
	err := c.ShouldBindJSON(&channelTag)
	if err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if channelTag.Tag == "" {
		common.ApiErrorT(c, "Tag cannot be empty")
		return
	}
	if (channelTag.ParamOverride != nil || channelTag.HeaderOverride != nil) &&
		!authz.Can(c.GetInt("id"), c.GetInt("role"), authz.ChannelSensitiveWrite) {
		common.ApiErrorT(c, "Unauthorized, insufficient privileges")
		return
	}
	if channelTag.ParamOverride != nil {
		trimmed := strings.TrimSpace(*channelTag.ParamOverride)
		if trimmed != "" && !json.Valid([]byte(trimmed)) {
			common.ApiErrorT(c, "Parameter override must be valid JSON format")
			return
		}
		channelTag.ParamOverride = common.GetPointer[string](trimmed)
	}
	if channelTag.HeaderOverride != nil {
		trimmed := strings.TrimSpace(*channelTag.HeaderOverride)
		if trimmed != "" && !json.Valid([]byte(trimmed)) {
			common.ApiErrorT(c, "Header override must be valid JSON format")
			return
		}
		channelTag.HeaderOverride = common.GetPointer[string](trimmed)
	}
	// Capture affected ids before the edit: a tag rename changes which channels
	// carry the tag, so the original set is the authoritative one to re-sync.
	taggedChannels, err := model.GetChannelsByTag(channelTag.Tag, false, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	taggedIDs := channelIDsFromChannels(taggedChannels)
	err = model.EditChannelByTag(channelTag.Tag, channelTag.NewTag, channelTag.ModelMapping, channelTag.Models, channelTag.Groups, channelTag.Priority, channelTag.Weight, channelTag.ParamOverride, channelTag.HeaderOverride)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	recordManageAudit(c, "channel.tag_edit", map[string]any{
		"tag": channelTag.Tag,
	})
	// A tag edit can change group/models; re-sync each affected channel so the
	// monitor enrolment and snapshot stay consistent with channel management.
	syncUpstreamMonitorForChannels(taggedIDs)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
	return
}

type ChannelBatch struct {
	Ids []int   `json:"ids"`
	Tag *string `json:"tag"`
}

func DeleteChannelBatch(c *gin.Context) {
	channelBatch := ChannelBatch{}
	err := c.ShouldBindJSON(&channelBatch)
	if err != nil || len(channelBatch.Ids) == 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	deletedCount, err := model.BatchDeleteChannels(channelBatch.Ids)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	if deletedCount > 0 {
		service.ResetProxyClientCache()
	}
	recordManageAudit(c, "channel.delete_batch", map[string]any{
		"count": deletedCount,
	})
	closeActiveChannelWebSockets(channelBatch.Ids)
	removeUpstreamMonitorForChannels(channelBatch.Ids)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    deletedCount,
	})
	return
}

type PatchChannel struct {
	model.Channel
	Mode                 string  `json:"mode"`
	MultiKeyMode         *string `json:"multi_key_mode"`
	KeyMode              *string `json:"key_mode"` // 多key模式下密钥覆盖或者追加
	UpstreamBillingGroup *string `json:"upstream_billing_group"`
}

type ChannelStatusRequest struct {
	Status int `json:"status"`
}

type ChannelStatusBatchRequest struct {
	Ids    []int `json:"ids"`
	Status int   `json:"status"`
}

func pricingModelNameSet(models []string) map[string]struct{} {
	set := make(map[string]struct{})
	for _, name := range normalizeModelNames(models) {
		set[name] = struct{}{}
	}
	return set
}

// channelEditPricingIdentityChanged reports whether a saved edit really changed
// the names a request can bill against. The final form resends models and
// model_mapping on every save, so field presence alone must not suspend a
// channel; only the persisted values are authoritative for the pricing gate.
func channelEditPricingIdentityChanged(requestData map[string]any, saved, origin *model.Channel) bool {
	if saved == nil || origin == nil {
		return false
	}
	if _, provided := requestData["models"]; provided &&
		!maps.Equal(pricingModelNameSet(saved.GetModels()), pricingModelNameSet(origin.GetModels())) {
		return true
	}
	if _, provided := requestData["model_mapping"]; provided &&
		!maps.Equal(normalizeChannelModelMapping(saved), normalizeChannelModelMapping(origin)) {
		return true
	}
	return false
}

// publishedChannelEditPricingBlockers reuses the draft publish gate for edits
// that change the served models of a channel-scoped channel. Managed upstreams
// are excluded by the caller because their own re-verification derives prices
// from the authoritative catalogue after the edit.
func publishedChannelEditPricingBlockers(channelID int, models []string, settings dto.ChannelOtherSettings) []string {
	if settings.Draft || !model.ChannelScopedPricingRequired(channelID, settings.PricingMode) {
		return nil
	}
	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		return []string{"PRICE_CHECK_UNAVAILABLE"}
	}
	return draftPublishBlockers(rows, models)
}

// parkChannelForPricingEdit makes a failed edit fail closed: the new model
// list is kept for audit but the channel and its abilities are disabled until
// an operator supplies a billable channel-scoped price.
func parkChannelForPricingEdit(channelID int, settings dto.ChannelOtherSettings) {
	settings.PricingMode = dto.ChannelPricingModeScopedPending
	raw, err := common.Marshal(settings)
	if err == nil {
		if updateErr := model.DB.Model(&model.Channel{}).Where("id = ?", channelID).
			Updates(map[string]any{"status": 0, "settings": string(raw)}).Error; updateErr != nil {
			common.SysError(common.LogText("park channel after failed pricing edit failed: channel_id=%d, error=%v", channelID, updateErr))
		}
	} else {
		common.SysError(common.LogText("encode parked pricing settings failed: channel_id=%d, error=%v", channelID, err))
	}
	if err := model.UpdateAbilityStatus(channelID, false); err != nil {
		common.SysError(common.LogText("disable abilities after failed pricing edit failed: channel_id=%d, error=%v", channelID, err))
	}
	model.InitChannelCache()
}

// inheritOmittedChannelFields makes partial channel updates validate against
// the persisted provider configuration. Explicitly present empty values are
// preserved so callers cannot bypass required-field validation by omitting
// only the type while attempting to clear a provider endpoint.
func inheritOmittedChannelFields(channel *PatchChannel, origin *model.Channel, requestData map[string]any) {
	if channel == nil || origin == nil {
		return
	}
	if channel.Type == 0 {
		channel.Type = origin.Type
	}
	if _, ok := requestData["name"]; !ok {
		channel.Name = origin.Name
	}
	if _, ok := requestData["base_url"]; !ok {
		channel.BaseURL = origin.BaseURL
	}
	if _, ok := requestData["key"]; !ok {
		channel.Key = origin.Key
	}
	if _, ok := requestData["models"]; !ok {
		channel.Models = origin.Models
	}
	if _, ok := requestData["group"]; !ok {
		channel.Group = origin.Group
	}
	if _, ok := requestData["other"]; !ok {
		channel.Other = origin.Other
	}
	if _, ok := requestData["setting"]; !ok {
		channel.Setting = origin.Setting
	}
	if _, ok := requestData["settings"]; !ok {
		channel.OtherSettings = origin.OtherSettings
	}
}

// preserveVerifiedPricingModeOnEdit keeps a verified channel-scoped pricing
// mode from being rolled back by a stale editor snapshot. The batch-pricing
// "Apply" path can activate a PENDING channel immediately before the channel
// PUT; the form still carries the old PENDING mode. When the edit itself did
// not invalidate pricing, the persisted ACTIVE mode is authoritative.
func preserveVerifiedPricingModeOnEdit(
	channel *PatchChannel,
	origin *model.Channel,
	settingsProvided bool,
	pricingIdentityChanged bool,
	reVerificationPending bool,
) bool {
	if channel == nil || origin == nil || !settingsProvided ||
		pricingIdentityChanged || reVerificationPending {
		return false
	}
	originSettings := origin.GetOtherSettings()
	if originSettings.Draft || originSettings.PricingMode != dto.ChannelPricingModeScopedActive {
		return false
	}
	nextSettings := channel.GetOtherSettings()
	if nextSettings.PricingMode == originSettings.PricingMode {
		return false
	}
	nextSettings.PricingMode = originSettings.PricingMode
	channel.SetOtherSettings(nextSettings)
	return true
}

func UpdateChannel(c *gin.Context) {
	channel := PatchChannel{}
	rawBody, err := c.GetRawData()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if err := common.Unmarshal(rawBody, &channel); err != nil {
		common.ApiError(c, err)
		return
	}
	var requestData map[string]any
	if err := common.Unmarshal(rawBody, &requestData); err != nil {
		common.ApiError(c, err)
		return
	}
	if _, ok := requestData["status"]; ok {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	clearChannelReadOnlyFields(&channel, requestData)

	// Load the persisted channel before validation. UpdateChannel accepts partial
	// payloads, so validating the zero-value request alone can skip provider-
	// specific checks when "type" or base_url is omitted.
	originChannel, err := model.GetChannelById(channel.Id, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if originChannel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	if _, typeProvided := requestData["type"]; typeProvided && channel.Type == 0 {
		common.ApiErrorT(c, "Invalid channel type")
		return
	}
	inheritOmittedChannelFields(&channel, originChannel, requestData)

	if channel.Type == constant.ChannelTypeTaskPlugin &&
		!authz.Can(c.GetInt("id"), c.GetInt("role"), authz.TaskPluginBind) {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "task plugin channels require the task_plugin.bind permission",
		})
		return
	}

	baseURLFromPluginDefault := channel.Type == constant.ChannelTypeTaskPlugin &&
		(channel.BaseURL == nil || strings.TrimSpace(*channel.BaseURL) == "")
	// Validate the effective channel, not a zero-value partial request.
	if err := validateChannel(&channel.Channel, false); err != nil {
		common.ApiError(c, err)
		return
	}
	// A draft is published through its own endpoint. Keep the marker when the
	// wizard's final save sends a settings payload that omits it.
	_, settingsProvided := requestData["settings"]
	channel.PreserveDraftSetting(originChannel, settingsProvided)
	keptType := channel.Type
	if keptType == 0 {
		keptType = originChannel.Type
	}
	// Uter-API stores the procurement group outside the channel row. Accepting
	// it on the channel PUT makes "edit group + edit model/key" one submission
	// and lets the pricing re-verification use the final group instead of
	// racing a later option write.
	upstreamBillingGroupProvided := channel.UpstreamBillingGroup != nil
	requestedUpstreamBillingGroup := ""
	if upstreamBillingGroupProvided {
		requestedUpstreamBillingGroup = strings.TrimSpace(*channel.UpstreamBillingGroup)
	}
	currentUpstreamBillingGroup := strings.TrimSpace(service.GetGenericUpstreamBillingGroup(channel.Id))
	upstreamBillingGroupChanged := upstreamBillingGroupProvided &&
		requestedUpstreamBillingGroup != currentUpstreamBillingGroup
	effectiveUterAPIGroup := currentUpstreamBillingGroup
	if upstreamBillingGroupProvided {
		effectiveUterAPIGroup = requestedUpstreamBillingGroup
	}
	if keptType == constant.ChannelTypeTaskPlugin {
		checked := channel.Channel
		checked.Type = keptType
		if checked.OtherSettings == "" {
			checked.OtherSettings = originChannel.OtherSettings
		}
		if checked.BaseURL == nil {
			checked.BaseURL = originChannel.BaseURL
		}
		if strings.TrimSpace(checked.GetSetting().TaskPluginKey) == "" {
			settings := checked.GetSetting()
			settings.TaskPluginKey = originChannel.GetSetting().TaskPluginKey
			checked.SetSetting(settings)
		}
		newKey := channel.Key
		if newKey == "" {
			newKey = originChannel.Key
		}
		if err := checkPluginChannelKeys(c, &checked, newKey, originChannel.Key); err != nil {
			common.ApiError(c, err)
			return
		}
	}
	// Do not trust the request's Type field for authorization: partial updates
	// may omit it, while GORM ignores zero-valued fields and keeps the stored
	// channel type. Existing task-plugin channels still require the bind permission.
	if originChannel.Type == constant.ChannelTypeTaskPlugin &&
		!authz.Can(c.GetInt("id"), c.GetInt("role"), authz.TaskPluginBind) {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "task plugin channels require the task_plugin.bind permission",
		})
		return
	}
	originProxy := originChannel.GetSetting().Proxy
	proxyChanged := false
	_, settingProvided := requestData["setting"]
	if settingProvided {
		newProxy, _ := service.NormalizeProxyURL(channel.GetSetting().Proxy)
		normalizedOriginProxy, originProxyErr := service.NormalizeProxyURL(originProxy)
		proxyChanged = originProxyErr != nil || normalizedOriginProxy != newProxy
	}
	// Changing which plugins a channel binds needs the bind permission on any
	// channel type; resubmitting an unchanged New API binding list does not, so
	// administrators without it can still edit the rest of a gateway channel.
	if settingProvided &&
		!slices.Equal(channel.GetSetting().TaskPluginBindings(), originChannel.GetSetting().TaskPluginBindings()) &&
		!authz.Can(c.GetInt("id"), c.GetInt("role"), authz.TaskPluginBind) {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "task plugin channels require the task_plugin.bind permission",
		})
		return
	}

	// Always copy the original ChannelInfo so that fields like IsMultiKey and MultiKeySize are retained.
	channel.ChannelInfo = originChannel.ChannelInfo

	// The create wizard creates its draft before the operator has finished
	// choosing credentials, then keeps updating the same row. Re-apply the
	// selected Add Mode on every update that states one so switching from single
	// key to multi-key (or back) is persisted — before PublishChannelDraft for a
	// draft, and afterwards for a published channel whose extra upstream keys
	// arrive later. Channel.Update only recomputes MultiKeySize when IsMultiKey
	// is already set, so a stored multi-key channel without this normalization
	// would send every key joined by newline as one Authorization header.
	// Callers that omit mode keep the previous behaviour untouched.
	if channel.Mode != "" {
		rawKey := channel.Key
		if strings.TrimSpace(rawKey) == "" {
			rawKey = originChannel.Key
		}
		var strategy constant.MultiKeyMode
		if channel.MultiKeyMode != nil {
			strategy = constant.MultiKeyMode(*channel.MultiKeyMode)
		}
		if err := normalizeDraftCredentialMode(
			&channel.ChannelInfo,
			&rawKey,
			channel.Mode,
			strategy,
		); err != nil {
			common.ApiErrorMsg(c, err.Error())
			return
		}
		channel.Key = rawKey
	}

	if channelHasSensitiveChanges(&channel, originChannel, requestData) &&
		!authz.Can(c.GetInt("id"), c.GetInt("role"), authz.ChannelSensitiveWrite) {
		common.ApiErrorT(c, "Unauthorized, insufficient privileges")
		return
	}

	// If the request explicitly specifies a new MultiKeyMode, apply it on top of the original info.
	if channel.MultiKeyMode != nil && *channel.MultiKeyMode != "" {
		channel.ChannelInfo.MultiKeyMode = constant.MultiKeyMode(*channel.MultiKeyMode)
	}

	// 处理多key模式下的密钥追加/覆盖逻辑
	if channel.KeyMode != nil && channel.ChannelInfo.IsMultiKey {
		switch *channel.KeyMode {
		case "append":
			// 追加模式：将新密钥添加到现有密钥列表
			if originChannel.Key != "" {
				var newKeys []string
				var existingKeys []string

				// 解析现有密钥
				if strings.HasPrefix(strings.TrimSpace(originChannel.Key), "[") {
					// JSON数组格式
					var arr []json.RawMessage
					if err := json.Unmarshal([]byte(strings.TrimSpace(originChannel.Key)), &arr); err == nil {
						existingKeys = make([]string, len(arr))
						for i, v := range arr {
							existingKeys[i] = string(v)
						}
					}
				} else {
					// 换行分隔格式
					existingKeys = strings.Split(strings.Trim(originChannel.Key, "\n"), "\n")
				}

				// 处理 Vertex AI 的特殊情况
				if channel.Type == constant.ChannelTypeVertexAi && channel.GetOtherSettings().VertexKeyType != dto.VertexKeyTypeAPIKey {
					// 尝试解析新密钥为JSON数组
					if strings.HasPrefix(strings.TrimSpace(channel.Key), "[") {
						array, _, err := getVertexArrayKeys(channel.Key)
						if err != nil {
							common.ApiErrorT(c, "Failed to parse appended keys: {{error}}", map[string]any{"error": err.Error()})
							return
						}
						newKeys = array
					} else {
						// 单个JSON密钥
						newKeys = []string{channel.Key}
					}
				} else {
					// 普通渠道的处理
					inputKeys := strings.SplitSeq(channel.Key, "\n")
					for key := range inputKeys {
						key = strings.TrimSpace(key)
						if key != "" {
							newKeys = append(newKeys, key)
						}
					}
				}

				seen := make(map[string]struct{}, len(existingKeys)+len(newKeys))
				for _, key := range existingKeys {
					normalized := strings.TrimSpace(key)
					if normalized == "" {
						continue
					}
					seen[normalized] = struct{}{}
				}
				dedupedNewKeys := make([]string, 0, len(newKeys))
				for _, key := range newKeys {
					normalized := strings.TrimSpace(key)
					if normalized == "" {
						continue
					}
					if _, ok := seen[normalized]; ok {
						continue
					}
					seen[normalized] = struct{}{}
					dedupedNewKeys = append(dedupedNewKeys, normalized)
				}

				allKeys := append(existingKeys, dedupedNewKeys...)
				channel.Key = strings.Join(allKeys, "\n")
			}
		case "replace":
			// 覆盖模式：直接使用新密钥（默认行为，不需要特殊处理）
		}
	}
	// Encrypt the console password only when this request actually carries
	// settings; otherwise the zero-valued OtherSettings is ignored by GORM and
	// the stored credentials stay untouched.
	if settingsProvided {
		if err := normalizeUpstreamConsoleOnSave(&channel.Channel, originChannel); err != nil {
			common.ApiError(c, err)
			return
		}
	}
	// Uter-API keys belong to the managed upstream endpoint. An edit payload
	// cannot point a saved subscription key at an arbitrary host.
	switch keptType {
	case constant.ChannelTypeUterAPI:
		if base := service.UterAPIUpstreamBaseURLForChannel(); base != "" {
			channel.BaseURL = &base
		}
	case constant.ChannelTypeUterClaude:
		if base := service.UterClaudeUpstreamBaseURLForChannel(); base != "" {
			channel.BaseURL = &base
		}
	case constant.ChannelTypeUterGPT:
		if base := service.UterGPTUpstreamBaseURLForChannel(); base != "" {
			channel.BaseURL = &base
		}
	}
	// A verified Uter-API channel is bound to the key, endpoint and alias set
	// that produced its price rows. Changing any of them invalidates that
	// verification: park the channel in the pending state until the edit path
	// has re-fetched and re-checked every served model.
	var uterAPIEditPending bool
	var uterAPIEditRestoreStatus int
	if (constant.IsUterAPIChannelType(keptType) ||
		constant.IsUterClaudeChannelType(keptType) ||
		constant.IsUterGPTChannelType(keptType)) && channel.Id > 0 &&
		!originChannel.GetOtherSettings().Draft &&
		(upstreamBillingGroupChanged || uterAPIPricingInputsChanged(&channel, originChannel, requestData)) {
		uterAPIEditPending = true
		uterAPIEditRestoreStatus = originChannel.Status
		settings := originChannel.GetOtherSettings()
		if settingsProvided {
			settings = channel.GetOtherSettings()
		}
		settings.PricingMode = dto.ChannelPricingModeScopedPending
		channel.SetOtherSettings(settings)
	}
	// A verified Bailian channel is bound to the key and workspace that
	// produced its price rows. Changing either invalidates the snapshot: park
	// the channel disabled and PENDING until the edit sync re-verifies it.
	var bailianEditPending bool
	var bailianEditRestoreStatus int
	var pricingVerificationPending bool
	if constant.IsBailianCustomWizardChannelType(keptType) && channel.Id > 0 && service.IsBailianBaseURL(channel.GetBaseURL()) &&
		bailianPricingInputsChanged(&channel.Channel, originChannel, requestData) {
		bailianEditPending = true
		bailianEditRestoreStatus = originChannel.Status
		// The edit payload often carries no settings block: starting from the
		// stored settings keeps the draft marker that publish requires.
		settings := originChannel.GetOtherSettings()
		if settingsProvided {
			settings = channel.GetOtherSettings()
		}
		settings.PricingMode = dto.ChannelPricingModeScopedPending
		previous := model.ChannelVerificationStateOf(originChannel)
		generation := time.Now().UnixMilli()
		if generation <= previous.Generation {
			generation = previous.Generation + 1
		}
		settings.BailianVerification = &dto.ChannelVerificationState{
			Generation:  generation,
			Fingerprint: model.ChannelConfigFingerprint(&channel.Channel),
			Status:      dto.ChannelVerificationPending,
		}
		channel.SetOtherSettings(settings)
	}
	// Uter Route treats an upstream address change as a supplier change, but a
	// key rotation on the same supplier as an authorization re-check. Only the
	// former invalidates the previous supplier's purchase prices; model names
	// are request aliases and carry no cross-provider price authority.
	var uterRouteEditImpactValue uterRouteEditImpact
	var uterRouteEditRestoreStatus int
	if keptType == constant.ChannelTypeUterRoute && channel.Id > 0 &&
		!originChannel.GetOtherSettings().Draft {
		uterRouteEditImpactValue = classifyUterRouteEdit(&channel, originChannel, requestData)
		if uterRouteEditImpactValue != uterRouteEditNone {
			uterRouteEditRestoreStatus = originChannel.Status
		}
	}
	// The batch-pricing rule has its own save endpoint. A generic channel save
	// carries a settings snapshot taken before that rule was edited, so never
	// let the snapshot rewrite the stored rule.
	preserveBatchPricingConfigOnUpdate(&channel.Channel, originChannel, settingsProvided)
	preserveVerifiedPricingModeOnEdit(
		&channel,
		originChannel,
		settingsProvided,
		channelEditPricingIdentityChanged(requestData, &channel.Channel, originChannel),
		uterAPIEditPending || bailianEditPending || uterRouteEditImpactValue != uterRouteEditNone,
	)
	// Park the old route BEFORE persisting any new supplier/credential
	// identity. Otherwise requests can still be routed with the new key or
	// workspace while the old purchase-price snapshot remains billable.
	if uterAPIEditPending || bailianEditPending {
		if err := parkChannelForPricingReverification(channel.Id); err != nil {
			common.ApiError(c, err)
			return
		}
		channel.Status = common.ChannelStatusUnknown
	}
	// Only a supplier identity change invalidates the previous supplier's
	// purchase prices and suspends billing. A key rotation on the same upstream
	// is an authorization re-check: the async syncUterRoutePricingAfterEdit path
	// handles it without parking. Parking here would set status=Unknown, which
	// makes the shared catalog sync unable to find the channel
	// (it only selects enabled channels), so the re-verification fails closed
	// and leaves a valid operator price marked needs_review forever.
	if uterRouteEditImpactValue == uterRouteEditIdentityChanged {
		if err := applyUterRouteEditPriceGuard(channel.Id, uterRouteIdentityChangeReason); err != nil {
			common.ApiError(c, err)
			return
		}
		channel.Status = common.ChannelStatusUnknown
	}
	// Keep the draft heartbeat fresh while the operator is still editing it.
	touchDraftLastActive(&channel.Channel, originChannel)
	err = channel.Update()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	// Persist the group option before any re-verification starts. A failed
	// write must not leave a channel enabled with prices derived from another
	// group, so the pending state written above remains authoritative.
	if upstreamBillingGroupProvided && (constant.IsUterAPIChannelType(keptType) ||
		constant.IsUterClaudeChannelType(keptType) ||
		constant.IsUterGPTChannelType(keptType)) {
		if groupErr := service.SetGenericUpstreamBillingGroup(channel.Id, requestedUpstreamBillingGroup); groupErr != nil {
			common.ApiError(c, groupErr)
			return
		}
	}
	// The editor resends models and model_mapping even when neither value
	// changed. Read back the persisted row so the gate compares identities,
	// not the presence of a submitted field.
	savedChannel, savedErr := model.GetChannelById(channel.Id, true)
	if savedErr != nil {
		common.ApiError(c, savedErr)
		return
	}
	pricingIdentityChanged := channelEditPricingIdentityChanged(requestData, savedChannel, originChannel)
	model.InitChannelCache()
	if !originChannel.GetOtherSettings().Draft && !uterAPIEditPending && !bailianEditPending &&
		keptType != constant.ChannelTypeUterRoute &&
		pricingIdentityChanged {
		if blockers := publishedChannelEditPricingBlockers(channel.Id, channel.GetModels(), channel.GetOtherSettings()); len(blockers) > 0 {
			parkChannelForPricingEdit(channel.Id, channel.GetOtherSettings())
			common.ApiErrorStatus(
				c,
				http.StatusOK,
				common.NewMessage(
					"Set a billable sale price for {{models}} before saving",
					map[string]any{"models": strings.Join(blockers, "; ")},
				),
				gin.H{
					"code": "CHANNEL_EDIT_PRICING_NOT_BILLABLE",
					"data": gin.H{"models": blockers},
				},
			)
			return
		}
	}
	if uterRouteEditImpactValue == uterRouteEditIdentityChanged {
		pricingVerificationPending = true
		goControllerTask(func() {
			syncUterRoutePricingAfterEdit(c.Request.Context(), channel.Id,
				uterRouteEditRestoreStatus, uterRouteIdentityChangeReason)
		})
	} else if uterRouteEditImpactValue == uterRouteEditCredentialOnly {
		pricingVerificationPending = true
		goControllerTask(func() {
			syncUterRoutePricingAfterEdit(c.Request.Context(), channel.Id,
				uterRouteEditRestoreStatus, uterRouteCredentialReviewReason)
		})
	}
	if uterAPIEditPending {
		pricingVerificationPending = true
		goControllerTask(func() {
			syncUterAPIPricingAfterEdit(c.Request.Context(), channel.Id,
				uterAPIEditRestoreStatus, effectiveUterAPIGroup)
		})
	}
	if bailianEditPending {
		invalidateBailianVerification(channel.Id, "key or workspace changed")
		pricingVerificationPending = true
		goControllerTask(func() {
			syncBailianAfterCreate(channel.Id, bailianEditRestoreStatus)
		})
	}
	if proxyChanged {
		service.InvalidateProxyClient(originProxy)
	}
	// Re-read the persisted channel (the request object has its key cleared)
	// so the monitor snapshot mirrors the exact stored parameters.
	syncUpstreamMonitorForChannels([]int{channel.Id})
	// Editing a Bailian channel can add task-plugin models that are absent from
	// the workspace model list. Re-price the saved model list without changing
	// it, so plugin extensions get official/channel prices immediately.
	if channel.Id > 0 && !bailianEditPending &&
		shouldRefreshBailianPricingAfterEdit(keptType, channel.GetBaseURL()) {
		pricingVerificationPending = true
		goControllerTask(func() {
			syncBailianPricingAfterUpdate(channel.Id)
		})
	}
	// Editing a Uter Route channel can change its batch model_mapping. Price
	// rows are keyed by the request alias the relay bills against, so a new
	// alias must inherit the upstream price before the edit becomes effective.
	// PublishChannelDraft does the same for drafts, but edits never pass through
	// that gate and used to leave every renamed model unpriced.
	if keptType == constant.ChannelTypeUterRoute && channel.Id > 0 {
		created, unresolved, aliasErr := service.EnsureRedirectAliasPricing(channel.Id)
		if aliasErr != nil {
			common.SysError(common.LogText("Uter Route alias pricing after edit failed: channel_id=%d, error=%v", channel.Id, aliasErr))
		} else if len(unresolved) > 0 {
			common.SysError(common.LogText("Uter Route alias pricing after edit unresolved: channel_id=%d, aliases=%s", channel.Id, strings.Join(unresolved, ",")))
		} else if created > 0 {
			model.InitChannelCache()
		}
		if !originChannel.GetOtherSettings().Draft && pricingIdentityChanged {
			if blockers := publishedChannelEditPricingBlockers(channel.Id, channel.GetModels(), channel.GetOtherSettings()); len(blockers) > 0 {
				parkChannelForPricingEdit(channel.Id, channel.GetOtherSettings())
				common.ApiErrorStatus(
					c,
					http.StatusOK,
					common.NewMessage(
						"Set a billable sale price for {{models}} before saving",
						map[string]any{"models": strings.Join(blockers, "; ")},
					),
					gin.H{
						"code": "CHANNEL_EDIT_PRICING_NOT_BILLABLE",
						"data": gin.H{"models": blockers},
					},
				)
				return
			}
		}
	}
	// 记录变更的字段名（语言无关的字段标识），密钥仅记录"已更换"绝不记录内容。
	changedFields := make([]string, 0)
	if channel.Models != originChannel.Models {
		changedFields = append(changedFields, "models")
	}
	if channel.Group != originChannel.Group {
		changedFields = append(changedFields, "group")
	}
	if channel.Type != originChannel.Type {
		changedFields = append(changedFields, "type")
	}
	if !equalStringPtr(channel.BaseURL, originChannel.BaseURL) {
		changedFields = append(changedFields, "base_url")
	}
	if channel.Key != "" && channel.Key != originChannel.Key {
		changedFields = append(changedFields, "key")
	}
	updateAudit := map[string]any{
		"id":             channel.Id,
		"name":           channel.Name,
		"changed_fields": changedFields,
	}
	if baseURLFromPluginDefault {
		updateAudit["base_url_source"] = "plugin_default"
	}
	recordManageAudit(c, "channel.update", updateAudit)
	channel.Key = ""
	clearChannelInfo(&channel.Channel)
	response := gin.H{
		"success": true,
		"message": "",
		"data":    channel,
	}
	if pricingVerificationPending {
		response["pricing_verification_pending"] = true
		response["pricing_verification_status"] = dto.ChannelVerificationPending
	}
	c.JSON(http.StatusOK, response)
	return
}

func UpdateChannelStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	req := ChannelStatusRequest{}
	if err := c.ShouldBindJSON(&req); err != nil || !isManageableChannelStatus(req.Status) {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	changed := model.UpdateChannelStatus(id, "", req.Status, "manual operation")
	if changed {
		model.InitChannelCache()
		if req.Status != common.ChannelStatusEnabled {
			closeActiveChannelWebSockets([]int{id})
		}
	}
	recordManageAudit(c, "channel.status_update", map[string]any{
		"id":      id,
		"status":  req.Status,
		"changed": changed,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    changed,
	})
}

func BatchUpdateChannelStatus(c *gin.Context) {
	req := ChannelStatusBatchRequest{}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Ids) == 0 || !isManageableChannelStatus(req.Status) {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	changedCount := 0
	var disabledIDs []int
	for _, id := range req.Ids {
		if model.UpdateChannelStatus(id, "", req.Status, "manual batch operation") {
			changedCount++
			if req.Status != common.ChannelStatusEnabled {
				disabledIDs = append(disabledIDs, id)
			}
		}
	}
	if changedCount > 0 {
		model.InitChannelCache()
	}
	if len(disabledIDs) > 0 {
		closeActiveChannelWebSockets(disabledIDs)
	}
	recordManageAudit(c, "channel.status_update_batch", map[string]any{
		"count":  changedCount,
		"total":  len(req.Ids),
		"status": req.Status,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    changedCount,
	})
}

func isManageableChannelStatus(status int) bool {
	return status == common.ChannelStatusEnabled || status == common.ChannelStatusManuallyDisabled
}

// equalStringPtr 比较两个 *string 是否相等（均为 nil 视为相等）。
func equalStringPtr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

type fetchModelsRequest struct {
	ChannelID int     `json:"channel_id"`
	Name      string  `json:"name"`
	BaseURL   *string `json:"base_url"`
	Type      int     `json:"type"`
	Key       string  `json:"key"`
	// UpstreamGroup is the selected billing-group key for the managed Uter
	// channels. Only the channel-specific discovery branches consume it; other
	// channel types keep their existing preview contract.
	UpstreamGroup  string  `json:"upstream_group,omitempty"`
	AdvancedCustom *string `json:"advanced_custom"`
	HeaderOverride *string `json:"header_override"`
	Proxy          *string `json:"proxy"`
}

func buildAdvancedCustomModelPreviewChannel(req fetchModelsRequest) (*model.Channel, error) {
	var channel *model.Channel
	if req.ChannelID > 0 {
		savedChannel, err := model.GetChannelById(req.ChannelID, true)
		if err != nil {
			return nil, err
		}
		if savedChannel.Type != constant.ChannelTypeAdvancedCustom {
			return nil, fmt.Errorf("channel %d is not an advanced custom channel", req.ChannelID)
		}
		channel = savedChannel
	} else {
		key := strings.TrimSpace(req.Key)
		if key != "" {
			key = strings.Split(key, "\n")[0]
		}
		channel = &model.Channel{
			Type: req.Type,
			Key:  key,
		}
	}

	if channel.Type != constant.ChannelTypeAdvancedCustom {
		return nil, fmt.Errorf("channel type must be advanced custom")
	}
	if req.BaseURL != nil {
		baseURL := strings.TrimSpace(*req.BaseURL)
		channel.BaseURL = &baseURL
	}

	settings := channel.GetOtherSettings()
	if req.AdvancedCustom != nil {
		rawConfig := strings.TrimSpace(*req.AdvancedCustom)
		if rawConfig == "" {
			return nil, fmt.Errorf("advanced_custom is required")
		}
		var config dto.AdvancedCustomConfig
		if err := common.UnmarshalJsonStr(rawConfig, &config); err != nil {
			return nil, err
		}
		settings.AdvancedCustom = &config
	} else if req.ChannelID <= 0 {
		return nil, fmt.Errorf("advanced_custom is required")
	}
	channel.SetOtherSettings(settings)

	if req.HeaderOverride != nil {
		rawHeaderOverride := strings.TrimSpace(*req.HeaderOverride)
		if rawHeaderOverride != "" {
			var headerOverride map[string]any
			if err := common.UnmarshalJsonStr(rawHeaderOverride, &headerOverride); err != nil {
				return nil, fmt.Errorf("header_override must be a JSON object: %w", err)
			}
		}
		channel.HeaderOverride = &rawHeaderOverride
	}
	if req.Proxy != nil {
		channelSettings := channel.GetSetting()
		channelSettings.Proxy = strings.TrimSpace(*req.Proxy)
		channel.SetSetting(channelSettings)
	}

	if err := validateChannel(channel, false); err != nil {
		return nil, err
	}
	return channel, nil
}

func FetchModels(c *gin.Context) {
	var req fetchModelsRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request",
		})
		return
	}

	var channel *model.Channel
	if req.Type == constant.ChannelTypeAdvancedCustom || req.ChannelID > 0 {
		var err error
		channel, err = buildAdvancedCustomModelPreviewChannel(req)
		if err != nil {
			common.ApiError(c, err)
			return
		}
	} else {
		baseURL := ""
		if req.BaseURL != nil {
			baseURL = strings.TrimSpace(*req.BaseURL)
		}
		if baseURL == "" {
			baseURL = constant.GetChannelBaseURL(req.Type)
		}

		key := strings.TrimSpace(req.Key)
		if req.Type != constant.ChannelTypeCodex {
			key = strings.Split(key, "\n")[0]
		}
		channel = &model.Channel{
			Name:    req.Name,
			Type:    req.Type,
			Key:     key,
			BaseURL: &baseURL,
		}
	}

	models, err := fetchChannelUpstreamModelIDs(channel)
	if err != nil {
		common.ApiErrorT(c, "Failed to fetch models: {{error}}", map[string]any{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    models,
	})
}

func BatchSetChannelTag(c *gin.Context) {
	channelBatch := ChannelBatch{}
	err := c.ShouldBindJSON(&channelBatch)
	if err != nil || len(channelBatch.Ids) == 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	err = model.BatchSetChannelTag(channelBatch.Ids, channelBatch.Tag)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	recordManageAudit(c, "channel.tag_batch_set", map[string]any{
		"count": len(channelBatch.Ids),
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    len(channelBatch.Ids),
	})
	return
}

func GetTagModels(c *gin.Context) {
	tag := c.Query("tag")
	if tag == "" {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage("Tag cannot be empty"))
		return
	}

	channels, err := model.GetChannelsByTag(tag, false, false) // idSort=false, selectAll=false
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	var longestModels string
	maxLength := 0

	// Find the longest models string among all channels with the given tag
	for _, channel := range channels {
		if channel.Models != "" {
			currentModels := strings.Split(channel.Models, ",")
			if len(currentModels) > maxLength {
				maxLength = len(currentModels)
				longestModels = channel.Models
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    longestModels,
	})
	return
}

// CopyChannel handles cloning an existing channel with its key.
// POST /api/channel/copy/:id
// Optional query params:
//
//	suffix         - string appended to the original name (default "_copy")
//	reset_balance  - bool, when true will reset balance & used_quota to 0 (default true)
func CopyChannel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "invalid id"})
		return
	}

	suffix := c.DefaultQuery("suffix", "_copy")
	resetBalance := true
	if rbStr := c.DefaultQuery("reset_balance", "true"); rbStr != "" {
		if v, err := strconv.ParseBool(rbStr); err == nil {
			resetBalance = v
		}
	}

	// fetch original channel with key
	origin, err := model.GetChannelById(id, true)
	if err != nil {
		common.SysError(common.LogText("failed to get channel by id: %s", err.Error()))
		common.ApiErrorT(c, "Failed to fetch channel. Please try again later")
		return
	}
	if (origin.Type == constant.ChannelTypeTaskPlugin || len(origin.GetSetting().TaskPluginBindings()) > 0) &&
		!authz.Can(c.GetInt("id"), c.GetInt("role"), authz.TaskPluginBind) {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "task plugin channels require the task_plugin.bind permission"})
		return
	}

	// clone channel
	clone := *origin // shallow copy is sufficient as we will overwrite primitives
	clone.Id = 0     // let DB auto-generate
	clone.CreatedTime = common.GetTimestamp()
	clone.Name = origin.Name + suffix
	clone.TestTime = 0
	clone.ResponseTime = 0
	if resetBalance {
		clone.Balance = 0
		clone.UsedQuota = 0
	}

	if err := clone.ValidateSettings(); err != nil {
		common.SysError(common.LogText("failed to validate cloned channel: %s", err.Error()))
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "Failed to copy channel: invalid channel settings"})
		return
	}

	// insert
	if err := clone.Insert(); err != nil {
		common.SysError(common.LogText("failed to clone channel: %s", err.Error()))
		common.ApiErrorT(c, "Failed to copy channel. Please try again later")
		return
	}
	model.InitChannelCache()
	recordManageAudit(c, "channel.copy", map[string]any{
		"sourceId": id,
		"id":       clone.Id,
		"name":     clone.Name,
	})
	syncUpstreamMonitorForChannels([]int{clone.Id})
	// success
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "", "data": gin.H{"id": clone.Id}})
}

// MultiKeyManageRequest represents the request for multi-key management operations
type MultiKeyManageRequest struct {
	ChannelId int    `json:"channel_id"`
	Action    string `json:"action"`              // "disable_key", "enable_key", "delete_key", "delete_disabled_keys", "get_key_status"
	KeyIndex  *int   `json:"key_index,omitempty"` // for disable_key, enable_key, and delete_key actions
	Page      int    `json:"page,omitempty"`      // for get_key_status pagination
	PageSize  int    `json:"page_size,omitempty"` // for get_key_status pagination
	Status    *int   `json:"status,omitempty"`    // for get_key_status filtering: 1=enabled, 2=manual_disabled, 3=auto_disabled, nil=all
}

// MultiKeyStatusResponse represents the response for key status query
type MultiKeyStatusResponse struct {
	Keys       []KeyStatus `json:"keys"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
	// Statistics
	EnabledCount        int `json:"enabled_count"`
	ManualDisabledCount int `json:"manual_disabled_count"`
	AutoDisabledCount   int `json:"auto_disabled_count"`
}

type KeyStatus struct {
	Index        int    `json:"index"`
	Status       int    `json:"status"` // 1: enabled, 2: disabled
	DisabledTime int64  `json:"disabled_time,omitempty"`
	Reason       string `json:"reason,omitempty"`
	KeyPreview   string `json:"key_preview"` // first 10 chars of key for identification
}

// ManageMultiKeys handles multi-key management operations
func ManageMultiKeys(c *gin.Context) {
	request := MultiKeyManageRequest{}
	err := c.ShouldBindJSON(&request)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	channel, err := model.GetChannelById(request.ChannelId, true)
	if err != nil {
		common.ApiErrorT(c, "Channel does not exist")
		return
	}

	if !channel.ChannelInfo.IsMultiKey {
		common.ApiErrorT(c, "This channel is not in multi-key mode")
		return
	}
	if multiKeyActionRequiresSensitiveWrite(request.Action) &&
		!authz.Can(c.GetInt("id"), c.GetInt("role"), authz.ChannelSensitiveWrite) {
		common.ApiErrorT(c, "Unauthorized, insufficient privileges")
		return
	}

	// get_key_status 为只读查询，不记录审计；其余为修改操作，记录审计并跳过中间件兜底。
	if request.Action == "get_key_status" {
		markAuditLogged(c)
	} else {
		recordManageAudit(c, "channel.multi_key_manage", map[string]any{
			"action": request.Action,
			"id":     channel.Id,
		})
	}

	lock := model.GetChannelPollingLock(channel.Id)
	lock.Lock()
	defer lock.Unlock()

	switch request.Action {
	case "get_key_status":
		keys := channel.GetKeys()

		// Default pagination parameters
		page := request.Page
		pageSize := request.PageSize
		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 50 // Default page size
		}

		// Statistics for all keys (unchanged by filtering)
		var enabledCount, manualDisabledCount, autoDisabledCount int

		// Build all key status data first
		var allKeyStatusList []KeyStatus
		for i, key := range keys {
			status := 1 // default enabled
			var disabledTime int64
			var reason string

			if channel.ChannelInfo.MultiKeyStatusList != nil {
				if s, exists := channel.ChannelInfo.MultiKeyStatusList[i]; exists {
					status = s
				}
			}

			// Count for statistics (all keys)
			switch status {
			case 1:
				enabledCount++
			case 2:
				manualDisabledCount++
			case 3:
				autoDisabledCount++
			}

			if status != 1 {
				if channel.ChannelInfo.MultiKeyDisabledTime != nil {
					disabledTime = channel.ChannelInfo.MultiKeyDisabledTime[i]
				}
				if channel.ChannelInfo.MultiKeyDisabledReason != nil {
					reason = channel.ChannelInfo.MultiKeyDisabledReason[i]
				}
			}

			// Create key preview (first 10 chars)
			keyPreview := key
			if len(key) > 10 {
				keyPreview = key[:10] + "..."
			}

			allKeyStatusList = append(allKeyStatusList, KeyStatus{
				Index:        i,
				Status:       status,
				DisabledTime: disabledTime,
				Reason:       reason,
				KeyPreview:   keyPreview,
			})
		}

		// Apply status filter if specified
		var filteredKeyStatusList []KeyStatus
		if request.Status != nil {
			for _, keyStatus := range allKeyStatusList {
				if keyStatus.Status == *request.Status {
					filteredKeyStatusList = append(filteredKeyStatusList, keyStatus)
				}
			}
		} else {
			filteredKeyStatusList = allKeyStatusList
		}

		// Calculate pagination based on filtered results
		filteredTotal := len(filteredKeyStatusList)
		totalPages := (filteredTotal + pageSize - 1) / pageSize
		if totalPages == 0 {
			totalPages = 1
		}
		if page > totalPages {
			page = totalPages
		}

		// Calculate range for current page
		start := (page - 1) * pageSize
		end := min(start+pageSize, filteredTotal)

		// Get the page data
		var pageKeyStatusList []KeyStatus
		if start < filteredTotal {
			pageKeyStatusList = filteredKeyStatusList[start:end]
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "",
			"data": MultiKeyStatusResponse{
				Keys:                pageKeyStatusList,
				Total:               filteredTotal, // Total of filtered results
				Page:                page,
				PageSize:            pageSize,
				TotalPages:          totalPages,
				EnabledCount:        enabledCount,        // Overall statistics
				ManualDisabledCount: manualDisabledCount, // Overall statistics
				AutoDisabledCount:   autoDisabledCount,   // Overall statistics
			},
		})
		return

	case "disable_key":
		if request.KeyIndex == nil {
			common.ApiErrorT(c, "No key index specified to disable")
			return
		}

		keyIndex := *request.KeyIndex
		if keyIndex < 0 || keyIndex >= channel.ChannelInfo.MultiKeySize {
			common.ApiErrorT(c, "Key index out of range")
			return
		}

		if channel.ChannelInfo.MultiKeyStatusList == nil {
			channel.ChannelInfo.MultiKeyStatusList = make(map[int]int)
		}
		if channel.ChannelInfo.MultiKeyDisabledTime == nil {
			channel.ChannelInfo.MultiKeyDisabledTime = make(map[int]int64)
		}
		if channel.ChannelInfo.MultiKeyDisabledReason == nil {
			channel.ChannelInfo.MultiKeyDisabledReason = make(map[int]string)
		}

		channel.ChannelInfo.MultiKeyStatusList[keyIndex] = 2 // disabled

		shouldCloseWebSocket := disableMultiKeyChannelIfUnavailable(channel)
		err = channel.Update()
		if err != nil {
			common.ApiError(c, err)
			return
		}
		model.InitChannelCache()
		if shouldCloseWebSocket {
			closeActiveChannelWebSockets([]int{channel.Id})
		}
		common.ApiSuccessT(c, "Key disabled", nil)
		return

	case "enable_key":
		if request.KeyIndex == nil {
			common.ApiErrorT(c, "No key index specified to enable")
			return
		}

		keyIndex := *request.KeyIndex
		if keyIndex < 0 || keyIndex >= channel.ChannelInfo.MultiKeySize {
			common.ApiErrorT(c, "Key index out of range")
			return
		}

		// 从状态列表中删除该密钥的记录，使其回到默认启用状态
		if channel.ChannelInfo.MultiKeyStatusList != nil {
			delete(channel.ChannelInfo.MultiKeyStatusList, keyIndex)
		}
		if channel.ChannelInfo.MultiKeyDisabledTime != nil {
			delete(channel.ChannelInfo.MultiKeyDisabledTime, keyIndex)
		}
		if channel.ChannelInfo.MultiKeyDisabledReason != nil {
			delete(channel.ChannelInfo.MultiKeyDisabledReason, keyIndex)
		}
		restoreMultiKeyChannelIfAvailable(channel)

		err = channel.Update()
		if err != nil {
			common.ApiError(c, err)
			return
		}

		model.InitChannelCache()
		common.ApiSuccessT(c, "Key enabled", nil)
		return

	case "enable_all_keys":
		// 清空所有禁用状态，使所有密钥回到默认启用状态
		var enabledCount int
		if channel.ChannelInfo.MultiKeyStatusList != nil {
			enabledCount = len(channel.ChannelInfo.MultiKeyStatusList)
		}

		channel.ChannelInfo.MultiKeyStatusList = make(map[int]int)
		channel.ChannelInfo.MultiKeyDisabledTime = make(map[int]int64)
		channel.ChannelInfo.MultiKeyDisabledReason = make(map[int]string)
		restoreMultiKeyChannelIfAvailable(channel)

		err = channel.Update()
		if err != nil {
			common.ApiError(c, err)
			return
		}

		model.InitChannelCache()
		common.ApiSuccessT(c, "Enabled {{count}} keys", nil, map[string]any{"count": enabledCount})
		return

	case "disable_all_keys":
		// 禁用所有启用的密钥
		if channel.ChannelInfo.MultiKeyStatusList == nil {
			channel.ChannelInfo.MultiKeyStatusList = make(map[int]int)
		}
		if channel.ChannelInfo.MultiKeyDisabledTime == nil {
			channel.ChannelInfo.MultiKeyDisabledTime = make(map[int]int64)
		}
		if channel.ChannelInfo.MultiKeyDisabledReason == nil {
			channel.ChannelInfo.MultiKeyDisabledReason = make(map[int]string)
		}

		var disabledCount int
		for i := 0; i < channel.ChannelInfo.MultiKeySize; i++ {
			status := 1 // default enabled
			if s, exists := channel.ChannelInfo.MultiKeyStatusList[i]; exists {
				status = s
			}

			// 只禁用当前启用的密钥
			if status == 1 {
				channel.ChannelInfo.MultiKeyStatusList[i] = 2 // disabled
				disabledCount++
			}
		}

		if disabledCount == 0 {
			common.ApiErrorT(c, "No keys to disable")
			return
		}

		shouldCloseWebSocket := disableMultiKeyChannelIfUnavailable(channel)
		err = channel.Update()
		if err != nil {
			common.ApiError(c, err)
			return
		}
		model.InitChannelCache()
		if shouldCloseWebSocket {
			closeActiveChannelWebSockets([]int{channel.Id})
		}
		common.ApiSuccessT(c, "Disabled {{count}} keys", nil, map[string]any{"count": disabledCount})
		return

	case "delete_key":
		if request.KeyIndex == nil {
			common.ApiErrorT(c, "No key index specified to delete")
			return
		}

		keyIndex := *request.KeyIndex
		if keyIndex < 0 || keyIndex >= channel.ChannelInfo.MultiKeySize {
			common.ApiErrorT(c, "Key index out of range")
			return
		}

		keys := channel.GetKeys()
		var remainingKeys []string
		var newStatusList = make(map[int]int)
		var newDisabledTime = make(map[int]int64)
		var newDisabledReason = make(map[int]string)

		newIndex := 0
		for i, key := range keys {
			// 跳过要删除的密钥
			if i == keyIndex {
				continue
			}

			remainingKeys = append(remainingKeys, key)

			// 保留其他密钥的状态信息，重新索引
			if channel.ChannelInfo.MultiKeyStatusList != nil {
				if status, exists := channel.ChannelInfo.MultiKeyStatusList[i]; exists && status != 1 {
					newStatusList[newIndex] = status
				}
			}
			if channel.ChannelInfo.MultiKeyDisabledTime != nil {
				if t, exists := channel.ChannelInfo.MultiKeyDisabledTime[i]; exists {
					newDisabledTime[newIndex] = t
				}
			}
			if channel.ChannelInfo.MultiKeyDisabledReason != nil {
				if r, exists := channel.ChannelInfo.MultiKeyDisabledReason[i]; exists {
					newDisabledReason[newIndex] = r
				}
			}
			newIndex++
		}

		if len(remainingKeys) == 0 {
			common.ApiErrorT(c, "Cannot delete the last key")
			return
		}

		// Update channel with remaining keys
		channel.Key = strings.Join(remainingKeys, "\n")
		channel.ChannelInfo.MultiKeySize = len(remainingKeys)
		channel.ChannelInfo.MultiKeyStatusList = newStatusList
		channel.ChannelInfo.MultiKeyDisabledTime = newDisabledTime
		channel.ChannelInfo.MultiKeyDisabledReason = newDisabledReason

		shouldCloseWebSocket := disableMultiKeyChannelIfUnavailable(channel)
		err = channel.Update()
		if err != nil {
			common.ApiError(c, err)
			return
		}
		model.InitChannelCache()
		if shouldCloseWebSocket {
			closeActiveChannelWebSockets([]int{channel.Id})
		}
		common.ApiSuccessT(c, "Key deleted", nil)
		return

	case "delete_disabled_keys":
		keys := channel.GetKeys()
		var remainingKeys []string
		var deletedCount int
		var newStatusList = make(map[int]int)
		var newDisabledTime = make(map[int]int64)
		var newDisabledReason = make(map[int]string)

		newIndex := 0
		for i, key := range keys {
			status := 1 // default enabled
			if channel.ChannelInfo.MultiKeyStatusList != nil {
				if s, exists := channel.ChannelInfo.MultiKeyStatusList[i]; exists {
					status = s
				}
			}

			// 只删除自动禁用（status == 3）的密钥，保留启用（status == 1）和手动禁用（status == 2）的密钥
			if status == 3 {
				deletedCount++
			} else {
				remainingKeys = append(remainingKeys, key)
				// 保留非自动禁用密钥的状态信息，重新索引
				if status != 1 {
					newStatusList[newIndex] = status
					if channel.ChannelInfo.MultiKeyDisabledTime != nil {
						if t, exists := channel.ChannelInfo.MultiKeyDisabledTime[i]; exists {
							newDisabledTime[newIndex] = t
						}
					}
					if channel.ChannelInfo.MultiKeyDisabledReason != nil {
						if r, exists := channel.ChannelInfo.MultiKeyDisabledReason[i]; exists {
							newDisabledReason[newIndex] = r
						}
					}
				}
				newIndex++
			}
		}

		if deletedCount == 0 {
			common.ApiErrorT(c, "No auto-disabled keys to delete")
			return
		}

		// Update channel with remaining keys
		channel.Key = strings.Join(remainingKeys, "\n")
		channel.ChannelInfo.MultiKeySize = len(remainingKeys)
		channel.ChannelInfo.MultiKeyStatusList = newStatusList
		channel.ChannelInfo.MultiKeyDisabledTime = newDisabledTime
		channel.ChannelInfo.MultiKeyDisabledReason = newDisabledReason

		shouldCloseWebSocket := disableMultiKeyChannelIfUnavailable(channel)
		err = channel.Update()
		if err != nil {
			common.ApiError(c, err)
			return
		}
		model.InitChannelCache()
		if shouldCloseWebSocket {
			closeActiveChannelWebSockets([]int{channel.Id})
		}
		common.ApiSuccessT(c, "Deleted {{count}} auto-disabled keys", deletedCount, map[string]any{"count": deletedCount})
		return

	default:
		common.ApiErrorT(c, "Unsupported operation")
		return
	}
}

func multiKeyActionRequiresSensitiveWrite(action string) bool {
	return action == "delete_key" || action == "delete_disabled_keys"
}

// OllamaPullModel 拉取 Ollama 模型
func OllamaPullModel(c *gin.Context) {
	var req struct {
		ChannelID int    `json:"channel_id"`
		ModelName string `json:"model_name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request parameters",
		})
		return
	}

	if req.ChannelID == 0 || req.ModelName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Channel ID and model name are required",
		})
		return
	}

	// 获取渠道信息
	channel, err := model.GetChannelById(req.ChannelID, true)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Channel not found",
		})
		return
	}

	// 检查是否是 Ollama 渠道
	if channel.Type != constant.ChannelTypeOllama {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "This operation is only supported for Ollama channels",
		})
		return
	}

	baseURL := constant.GetChannelBaseURL(channel.Type)
	if channel.GetBaseURL() != "" {
		baseURL = channel.GetBaseURL()
	}

	key := strings.Split(channel.Key, "\n")[0]
	err = ollama.PullOllamaModel(baseURL, key, req.ModelName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": fmt.Sprintf("Failed to pull model: %s", err.Error()),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("Model %s pulled successfully", req.ModelName),
	})
}

// OllamaPullModelStream 流式拉取 Ollama 模型
func OllamaPullModelStream(c *gin.Context) {
	var req struct {
		ChannelID int    `json:"channel_id"`
		ModelName string `json:"model_name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request parameters",
		})
		return
	}

	if req.ChannelID == 0 || req.ModelName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Channel ID and model name are required",
		})
		return
	}

	// 获取渠道信息
	channel, err := model.GetChannelById(req.ChannelID, true)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Channel not found",
		})
		return
	}

	// 检查是否是 Ollama 渠道
	if channel.Type != constant.ChannelTypeOllama {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "This operation is only supported for Ollama channels",
		})
		return
	}

	baseURL := constant.GetChannelBaseURL(channel.Type)
	if channel.GetBaseURL() != "" {
		baseURL = channel.GetBaseURL()
	}

	// 设置 SSE 头部
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	key := strings.Split(channel.Key, "\n")[0]

	// 创建进度回调函数
	progressCallback := func(progress ollama.OllamaPullResponse) {
		data, _ := json.Marshal(progress)
		fmt.Fprintf(c.Writer, "data: %s\n\n", string(data))
		c.Writer.Flush()
	}

	// 执行拉取
	err = ollama.PullOllamaModelStream(baseURL, key, req.ModelName, progressCallback)

	if err != nil {
		errorData, _ := json.Marshal(gin.H{
			"error": err.Error(),
		})
		fmt.Fprintf(c.Writer, "data: %s\n\n", string(errorData))
	} else {
		successData, _ := json.Marshal(gin.H{
			"message": fmt.Sprintf("Model %s pulled successfully", req.ModelName),
		})
		fmt.Fprintf(c.Writer, "data: %s\n\n", string(successData))
	}

	// 发送结束标志
	fmt.Fprintf(c.Writer, "data: [DONE]\n\n")
	c.Writer.Flush()
}

// OllamaDeleteModel 删除 Ollama 模型
func OllamaDeleteModel(c *gin.Context) {
	var req struct {
		ChannelID int    `json:"channel_id"`
		ModelName string `json:"model_name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request parameters",
		})
		return
	}

	if req.ChannelID == 0 || req.ModelName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Channel ID and model name are required",
		})
		return
	}

	// 获取渠道信息
	channel, err := model.GetChannelById(req.ChannelID, true)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Channel not found",
		})
		return
	}

	// 检查是否是 Ollama 渠道
	if channel.Type != constant.ChannelTypeOllama {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "This operation is only supported for Ollama channels",
		})
		return
	}

	baseURL := constant.GetChannelBaseURL(channel.Type)
	if channel.GetBaseURL() != "" {
		baseURL = channel.GetBaseURL()
	}

	key := strings.Split(channel.Key, "\n")[0]
	err = ollama.DeleteOllamaModel(baseURL, key, req.ModelName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": fmt.Sprintf("Failed to delete model: %s", err.Error()),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("Model %s deleted successfully", req.ModelName),
	})
}

// OllamaVersion 获取 Ollama 服务版本信息
func OllamaVersion(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid channel id",
		})
		return
	}

	channel, err := model.GetChannelById(id, true)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Channel not found",
		})
		return
	}

	if channel.Type != constant.ChannelTypeOllama {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "This operation is only supported for Ollama channels",
		})
		return
	}

	baseURL := constant.GetChannelBaseURL(channel.Type)
	if channel.GetBaseURL() != "" {
		baseURL = channel.GetBaseURL()
	}

	key := strings.Split(channel.Key, "\n")[0]
	version, err := ollama.FetchOllamaVersion(baseURL, key)
	if err != nil {
		common.ApiErrorT(c, "Failed to fetch Ollama version: {{error}}", map[string]any{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"version": version,
		},
	})
}

func parkChannelForPricingReverification(channelID int) error {
	if channelID <= 0 {
		return errors.New("channel ID is required to park pricing verification")
	}
	if model.DB == nil {
		return errors.New("database is unavailable while parking channel pricing verification")
	}
	if err := model.DB.Model(&model.Channel{}).Where("id = ?", channelID).
		Update("status", common.ChannelStatusUnknown).Error; err != nil {
		return fmt.Errorf("disable channel before pricing re-verification: %w", err)
	}
	if err := model.UpdateAbilityStatus(channelID, false); err != nil {
		return fmt.Errorf("disable channel abilities before pricing re-verification: %w", err)
	}
	model.InitChannelCache()
	return nil
}
