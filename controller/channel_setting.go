package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// AddChannelSettingRequest is the write contract of the Channel Settings page.
// It intentionally mirrors the shape used by the Channels page so the copied
// UI can post the same payload while persisting to the isolated table.
type AddChannelSettingRequest struct {
	Channel      *model.ChannelSetting `json:"channel"`
	Mode         string                `json:"mode"`
	MultiKeyMode string                `json:"multi_key_mode"`
}

type channelSettingPatch struct {
	Id      int                   `json:"id"`
	Channel *model.ChannelSetting `json:"channel"`
	Mode    string                `json:"mode"`
	Raw     map[string]any        `json:"-"`
}

// allowedChannelSettingTypes is the complete channel catalogue exposed by the
// Channel Settings page. Every other upstream provider belongs to the
// Channels page and is rejected here even for direct API calls.
var allowedChannelSettingTypes = map[int]bool{
	constant.ChannelTypeUterAPI:     true,
	constant.ChannelTypeUterRoute:   true,
	constant.ChannelTypeUterClaude:  true,
	constant.ChannelTypeUterGPT:     true,
	constant.ChannelTypeUterBailian: true,
}

func parseChannelSettingStatus(value string) int {
	switch value {
	case "1", "enabled":
		return 1
	case "0", "disabled":
		return 0
	default:
		return -1
	}
}

func GetAllChannelSettings(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	groupFilter := model.NormalizeChannelGroupFilter(c.Query("group"))
	statusFilter := parseChannelSettingStatus(c.Query("status"))
	typeFilter := -1
	if raw := c.Query("type"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			typeFilter = parsed
		}
	}

	items, total, typeCounts, err := model.GetAllChannelSettings(pageInfo, groupFilter, statusFilter, typeFilter)
	if err != nil {
		common.ApiErrorT(c, "Failed to fetch channels. Please try again later")
		return
	}
	for _, item := range items {
		item.MaskedKey = model.MaskChannelSettingKey(item.Key)
		item.Key = ""
	}

	common.ApiSuccess(c, gin.H{
		"items":       items,
		"total":       total,
		"page":        pageInfo.GetPage(),
		"page_size":   pageInfo.GetPageSize(),
		"type_counts": typeCounts,
	})
}

func SearchChannelSettings(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	pageInfo := common.GetPageQuery(c)
	groupFilter := model.NormalizeChannelGroupFilter(c.Query("group"))

	query := model.DB.Model(&model.ChannelSetting{})
	if groupFilter != "" {
		query = query.Where("`group` = ?", groupFilter)
	}
	if keyword != "" {
		pattern := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR models LIKE ? OR `group` LIKE ?", pattern, pattern, pattern)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		common.ApiErrorT(c, "Failed to fetch channels. Please try again later")
		return
	}
	items := make([]*model.ChannelSetting, 0)
	if err := query.Omit("key").Order("id desc").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&items).Error; err != nil {
		common.ApiErrorT(c, "Failed to fetch channels. Please try again later")
		return
	}
	for _, item := range items {
		item.MaskedKey = model.MaskChannelSettingKey(item.Key)
	}
	common.ApiSuccess(c, gin.H{
		"items":     items,
		"total":     total,
		"page":      pageInfo.GetPage(),
		"page_size": pageInfo.GetPageSize(),
	})
}

func GetChannelSetting(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "invalid channel id")
		return
	}
	row, err := model.GetChannelSettingById(id, false)
	if err != nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	row.MaskedKey = model.MaskChannelSettingKey(row.Key)
	common.ApiSuccess(c, row)
}

func AddChannelSetting(c *gin.Context) {
	request := AddChannelSettingRequest{}
	if err := c.ShouldBindJSON(&request); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	if request.Channel == nil {
		common.ApiErrorMsg(c, "channel is required")
		return
	}
	if strings.TrimSpace(request.Channel.Name) == "" {
		common.ApiErrorMsg(c, "channel name is required")
		return
	}
	if !allowedChannelSettingTypes[request.Channel.Type] {
		common.ApiErrorMsg(c, "channel type is not available in Channel Settings")
		return
	}
	if strings.TrimSpace(request.Channel.Key) == "" {
		common.ApiErrorMsg(c, "channel cannot be empty")
		return
	}

	row := model.NewChannelSetting()
	row.Type = request.Channel.Type
	row.Key = request.Channel.Key
	row.Name = strings.TrimSpace(request.Channel.Name)
	row.BaseURL = request.Channel.BaseURL
	row.Models = request.Channel.Models
	row.Group = request.Channel.Group
	row.Other = request.Channel.Other
	row.Setting = request.Channel.Setting
	row.OtherSettings = request.Channel.OtherSettings
	row.ParamOverride = request.Channel.ParamOverride
	row.HeaderOverride = request.Channel.HeaderOverride
	row.Status = request.Channel.Status
	row.Priority = request.Channel.Priority
	row.Weight = request.Channel.Weight
	row.TestModel = request.Channel.TestModel
	row.Remark = request.Channel.Remark
	row.Tag = request.Channel.Tag
	row.ModelMapping = request.Channel.ModelMapping
	row.OpenAIOrganization = request.Channel.OpenAIOrganization
	row.ChannelInfo = request.Channel.ChannelInfo
	if row.Group == "" {
		row.Group = "default"
	}
	if row.OtherSettings == "" {
		row.OtherSettings = "{}"
	}
	if row.Status == 0 {
		row.Status = 1
	}

	if err := model.CreateChannelSetting(row); err != nil {
		common.ApiError(c, err)
		return
	}
	row.MaskedKey = model.MaskChannelSettingKey(row.Key)
	row.Key = ""
	common.ApiSuccess(c, row)
}

func UpdateChannelSetting(c *gin.Context) {
	var payload channelSettingPatch
	if err := c.ShouldBindJSON(&payload); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	if payload.Id <= 0 {
		common.ApiErrorMsg(c, "invalid channel id")
		return
	}
	row, err := model.GetChannelSettingById(payload.Id, true)
	if err != nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	if payload.Channel != nil {
		incoming := payload.Channel
		if !allowedChannelSettingTypes[incoming.Type] {
			common.ApiErrorMsg(c, "channel type is not available in Channel Settings")
			return
		}
		if strings.TrimSpace(incoming.Name) != "" {
			row.Name = strings.TrimSpace(incoming.Name)
		}
		if strings.TrimSpace(incoming.Key) != "" {
			row.Key = strings.TrimSpace(incoming.Key)
		}
		row.Type = incoming.Type
		row.BaseURL = incoming.BaseURL
		row.Models = incoming.Models
		row.Group = incoming.Group
		row.Other = incoming.Other
		row.Setting = incoming.Setting
		row.OtherSettings = incoming.OtherSettings
		row.ParamOverride = incoming.ParamOverride
		row.HeaderOverride = incoming.HeaderOverride
		row.Status = incoming.Status
		row.Priority = incoming.Priority
		row.Weight = incoming.Weight
		row.TestModel = incoming.TestModel
		row.Remark = incoming.Remark
		row.Tag = incoming.Tag
		row.ModelMapping = incoming.ModelMapping
		row.OpenAIOrganization = incoming.OpenAIOrganization
		row.ChannelInfo = incoming.ChannelInfo
	}
	if row.Group == "" {
		row.Group = "default"
	}
	if row.OtherSettings == "" {
		row.OtherSettings = "{}"
	}

	if err := model.UpdateChannelSetting(row); err != nil {
		common.ApiError(c, err)
		return
	}
	row.MaskedKey = model.MaskChannelSettingKey(row.Key)
	row.Key = ""
	common.ApiSuccess(c, row)
}

func DeleteChannelSetting(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "invalid channel id")
		return
	}
	if err := model.DeleteChannelSettingById(id); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, true)
}

func BatchDeleteChannelSettings(c *gin.Context) {
	var request struct {
		Ids []int `json:"ids"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	if len(request.Ids) == 0 {
		common.ApiSuccess(c, 0)
		return
	}
	result := model.DB.Where("id IN ?", request.Ids).Delete(&model.ChannelSetting{})
	if result.Error != nil {
		common.ApiError(c, result.Error)
		return
	}
	common.ApiSuccess(c, result.RowsAffected)
}

func UpdateChannelSettingStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "invalid channel id")
		return
	}
	var request struct {
		Status int `json:"status"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	result := model.DB.Model(&model.ChannelSetting{}).Where("id = ?", id).Update("status", request.Status)
	if result.Error != nil {
		common.ApiError(c, result.Error)
		return
	}
	common.ApiSuccess(c, result.RowsAffected > 0)
}

func BatchUpdateChannelSettingStatus(c *gin.Context) {
	var request struct {
		Ids    []int `json:"ids"`
		Status int   `json:"status"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	if len(request.Ids) == 0 {
		common.ApiSuccess(c, 0)
		return
	}
	result := model.DB.Model(&model.ChannelSetting{}).Where("id IN ?", request.Ids).Update("status", request.Status)
	if result.Error != nil {
		common.ApiError(c, result.Error)
		return
	}
	common.ApiSuccess(c, result.RowsAffected)
}

func GetChannelSettingOps(c *gin.Context) {
	var enabled, disabled int64
	if err := model.DB.Model(&model.ChannelSetting{}).Where("status = ?", 1).Count(&enabled).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.DB.Model(&model.ChannelSetting{}).Where("status = ?", 0).Count(&disabled).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{
		"enabled":          enabled,
		"disabled":         disabled,
		"total":            enabled + disabled,
		"retry_times":      0,
		"auto_ban_enabled": false,
	})
}

// GetChannelSettingModels is intentionally empty: the settings page does not
// own any upstream relay behaviour, so it must not claim routable models.
//
// The payload must be a bare array under `data`: callers consume
// `response.data.map((model) => model.id)`. Wrapping it again in
// `gin.H{"data": ...}` made `data` an object, so opening the create-channel
// drawer crashed with "?.data?.map is not a function".
func GetChannelSettingModels(c *gin.Context) {
	common.ApiSuccess(c, []gin.H{})
}

// GetChannelSettingEnabledModels mirrors the system-wide enabled model list
// under the isolated Channel Settings API prefix. Consumers that were copied
// together with the settings UI (for example the model ratio form) call this
// path instead of /api/channel/models_enabled; serving the same read-only
// catalogue here keeps them functional without reaching back into the relay
// channels surface.
func GetChannelSettingEnabledModels(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    model.GetEnabledModels(),
	})
}

// TestAllChannelSettings reports that relay testing belongs to the Channels
// page. Keeping the endpoint prevents the copied table from issuing a test
// against a channel that the gateway will never route through.
func TestAllChannelSettings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": false,
		"message": "testing is available on the Channels page only",
	})
}

// CreateUterAPIChannelSettings is the isolated-page counterpart of
// CreateUterAPIChannels. That relay handler writes the channels table and runs
// a price bootstrap, so it cannot be reused here: the Channel Settings page
// owns channel_settings rows and configures pricing later in Model Settings.
func CreateUterAPIChannelSettings(c *gin.Context) {
	var req uterapiCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	channelType, validType := resolveUterAPICreateChannelType(req.Type)
	if !validType {
		common.ApiErrorMsg(c, "unsupported Uter-API channel type")
		return
	}
	group := strings.TrimSpace(req.Group)
	if group == "" {
		group = "default"
	}
	baseURL := strings.TrimSpace(req.BaseURL)
	mapping := strings.TrimSpace(req.ModelMapping)

	// The browser only sees masked keys. Reuse the shared resolver so an empty
	// API key field falls back to the saved group credentials (or the generic
	// Uter key), and batch/single/multi-key modes stay identical to the relay
	// create path.
	credentials := service.UterAPIFamilyChannelProviderCredentials(channelType)
	if channelType == constant.ChannelTypeUterRoute {
		credentials = service.FeaturedChannelProviderCredentials()
	}
	resolved, skipped := resolveUterAPICreateSlotsWithSkipped(req.Slots, credentials)

	results := make([]gin.H, 0, len(resolved))
	for _, slot := range resolved {
		slotGroup := strings.TrimSpace(slot.Group)
		if slotGroup == "" {
			slotGroup = group
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = strings.TrimSpace(slot.Name)
		}
		if name == "" {
			name = "Uter channel"
		}
		joinedKey := strings.Join(slot.Keys, "\n")
		var existing model.ChannelSetting
		if err := model.DB.Where("type = ? AND name = ? AND `key` = ?", channelType, name, joinedKey).First(&existing).Error; err == nil {
			results = append(results, gin.H{
				"channel_id": existing.Id,
				"id":         existing.Id,
				"name":       existing.Name,
				"reused":     true,
			})
			continue
		}
		row := model.NewChannelSetting()
		row.Type = channelType
		row.Name = name
		row.Key = joinedKey
		row.Group = slotGroup
		row.Models = req.Models
		row.Status = 1
		if baseURL != "" {
			row.BaseURL = &baseURL
		}
		if mapping != "" {
			row.ModelMapping = &mapping
		}
		if len(slot.Keys) > 1 {
			row.ChannelInfo.IsMultiKey = true
			row.ChannelInfo.MultiKeySize = len(slot.Keys)
			row.ChannelInfo.MultiKeyMode = slot.Strategy
		}
		if err := model.CreateChannelSetting(row); err != nil {
			common.ApiError(c, err)
			return
		}
		results = append(results, gin.H{
			"channel_id": row.Id,
			"id":         row.Id,
			"name":       row.Name,
		})
	}
	if len(skipped) > 0 && len(results) == 0 {
		common.ApiErrorMsg(c, "no API key available for this channel")
		return
	}
	common.ApiSuccess(c, gin.H{"channels": results, "created": len(results)})
}
