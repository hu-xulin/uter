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
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
	"github.com/uter-ai/uter/service/authz"
)

// Handlers in this file are the Channel Settings page's own copies of the
// operational actions. Each resolves the channel row from channel_settings so
// a settings channel can never test, diagnose or delete a relay channel.

// TestChannelForSetting is the Channel Settings twin of TestChannel. It resolves the
// channel row against channel_settings only.
func TestChannelForSetting(c *gin.Context) {
	channelId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	channel, err := model.CacheGetChannel(channelId)
	if err != nil {
		channel, err = model.GetChannelSettingAsChannel(channelId, true)
		if err != nil {
			common.ApiError(c, err)
			return
		}
	}
	//defer func() {
	//	if channel.ChannelInfo.IsMultiKey {
	//		go func() { _ = channel.SaveChannelInfo() }()
	//	}
	//}()
	testModel := c.Query("model")
	endpointType := c.Query("endpoint_type")
	isStream, _ := strconv.ParseBool(c.Query("stream"))
	testUserID, err := resolveChannelTestUserID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	tik := time.Now()
	requestCtx := context.Background()
	if c.Request != nil {
		requestCtx = c.Request.Context()
	}
	result := testChannel(requestCtx, channel, testUserID, testModel, endpointType, isStream)
	if result.localErr != nil {
		resp := gin.H{
			"success": false,
			"message": result.localErr.Error(),
			"time":    0.0,
		}
		if result.uterError != nil {
			resp["error_code"] = result.uterError.GetErrorCode()
		}
		c.JSON(http.StatusOK, resp)
		return
	}
	tok := time.Now()
	milliseconds := tok.Sub(tik).Milliseconds()
	go channel.UpdateResponseTime(milliseconds)
	consumedTime := float64(milliseconds) / 1000.0
	if result.uterError != nil {
		c.JSON(http.StatusOK, gin.H{
			"success":    false,
			"message":    result.uterError.Error(),
			"time":       consumedTime,
			"error_code": result.uterError.GetErrorCode(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"time":    consumedTime,
	})
}

// DeleteDisabledChannelSettingForHandler is the Channel Settings twin of DeleteDisabledChannel. It resolves the
// channel row against channel_settings only.
func DeleteDisabledChannelSettingForHandler(c *gin.Context) {
	var ids []int
	if err := model.DB.Model(&model.Channel{}).
		Where("status = ? or status = ?", common.ChannelStatusAutoDisabled, common.ChannelStatusManuallyDisabled).
		Pluck("id", &ids).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	rows, err := model.DeleteDisabledChannelSetting()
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

// FetchChannelSettingUpstreamCatalog is the Channel Settings twin of FetchChannelUpstreamCatalog. It resolves the
// channel row against channel_settings only.
func FetchChannelSettingUpstreamCatalog(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelSettingAsChannel(id, false)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}

	console := consoleFromSettingsString(channel.OtherSettings)
	if !console.HasLogin() {
		// Not configured: return a clean fallback result, not an error.
		common.ApiSuccess(c, gin.H{
			"status":           service.ConsoleStatusNotConfigured,
			"login_succeeded":  false,
			"models":           []string{},
			"prices":           []service.UpstreamConsolePrice{},
			"fallback_primary": true,
		})
		return
	}

	password, err := common.DecryptSecret(console.PasswordEncrypted)
	if err != nil {
		// A rotated/invalid key must fail closed to the primary path.
		common.ApiSuccess(c, gin.H{
			"status":           service.ConsoleStatusLoginFailed,
			"login_succeeded":  false,
			"models":           []string{},
			"prices":           []service.UpstreamConsolePrice{},
			"fallback_primary": true,
		})
		return
	}

	result, fetchErr := service.FetchUpstreamConsoleCatalog(
		c.Request.Context(), channel.Type, console.LoginURL, console.Username, password)
	if fetchErr != nil && result.Status == service.ConsoleStatusNotConfigured {
		result.Status = service.ConsoleStatusLoginFailed
	}
	result.FallbackPrimary = result.Status != service.ConsoleStatusSuccess
	common.ApiSuccess(c, result)
}

// SaveChannelSettingUpstreamConsoleCredentials is the Channel Settings twin of SaveChannelUpstreamConsoleCredentials. It resolves the
// channel row against channel_settings only.
func SaveChannelSettingUpstreamConsoleCredentials(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var req struct {
		LoginURL string `json:"login_url"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	loginURL := strings.TrimSpace(req.LoginURL)
	username := strings.TrimSpace(req.Username)
	if loginURL == "" || username == "" {
		common.ApiErrorMsg(c, "Console login URL and username are required")
		return
	}

	origin, err := model.GetChannelSettingAsChannel(id, true)
	if err != nil || origin == nil {
		common.ApiErrorMsg(c, "Channel not found")
		return
	}

	// Merge only the console block into the stored settings; keep draft,
	// pricing_mode and every other setting untouched (billing fail-closed).
	merged, err := mergeConsoleCredentialsIntoSettings(
		origin.OtherSettings, loginURL, username, req.Password)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	// Update only the settings column so no zero-valued channel field can be
	// written by a partial update.
	if err := model.DB.Model(&model.Channel{}).Where("id = ?", id).
		Update("settings", merged).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	model.InitChannelCache()
	recordManageAudit(c, "channel.upstream_console.save", map[string]any{"id": id})
	common.ApiSuccess(c, gin.H{"id": id, "configured": true})
}

// ChannelSettingSyncDiagnostics is the Channel Settings twin of ChannelSyncDiagnostics. It resolves the
// channel row against channel_settings only.
func ChannelSettingSyncDiagnostics(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelSettingAsChannel(id, true)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	baseURL := ""
	if channel.BaseURL != nil {
		baseURL = strings.TrimSpace(*channel.BaseURL)
	}
	provider := service.UpstreamProviderForChannel(channel.Type, baseURL)
	result := channelSyncDiagnostics{
		ChannelID:   channel.Id,
		ChannelName: channel.Name,
		Provider:    provider,
		CheckedAt:   time.Now().Unix(),
	}

	started := time.Now()
	modelIDs, modelErr := fetchChannelUpstreamModelIDs(channel)
	result.Models = syncDiagnosticCheck{
		Source:     "/v1/models",
		Count:      len(modelIDs),
		DurationMS: time.Since(started).Milliseconds(),
	}
	if modelErr != nil {
		result.Models.Status = "FAILED"
		result.Models.Code = "failed"
		result.Models.Error = sanitizeFetchModelsError(modelErr, channel.Key).Error()
	} else {
		result.Models.Status = "FETCHED"
		result.Models.Code = "discovered"
		result.Models.Message = fmt.Sprintf("Discovered %d upstream model(s)", len(modelIDs))
		sample := modelIDs
		if len(sample) > 20 {
			sample = sample[:20]
		}
		result.Models.Details = map[string]any{"sample": sample}
	}

	// Diagnostics follow the price source, not the channel's capability
	// descriptor: a Uter channel hosted on Uter Route still reads official
	// prices from the Uter Route snapshot.
	switch {
	case service.IsUterRouteHost(baseURL):
		result.Official, result.ChannelPrice = uterRouteDiagnostics()
	case provider.ID == service.UterBailianProviderID:
		result.Official, result.ChannelPrice = bailianDiagnostics(channel.Id)
	default:
		result.Official, result.ChannelPrice = genericPriceDiagnostics(c, channel)
	}
	result.OfficialResolution = officialResolutionCheck(channel.Id)
	if records := channelPricingCheck(channel.Id); records != nil {
		result.ChannelPrice.Details = records
		applyChannelPricingStatus(&result.ChannelPrice, records)
	}

	if result.Models.Status == "FAILED" {
		result.Warnings = append(result.Warnings, "Model discovery failed; check Base URL, key and channel type.")
		result.WarningCodes = append(result.WarningCodes, "model_discovery_failed")
	}
	// 「上游没有声明官方价字段」只有在官方侧真的没有金额时才是问题。倍率换算与
	// 第三方汇编都各自有独立提示，不再共用 official_pricing_unavailable，避免把
	// 已经落库的厂商页面价误报成「官方价格不可用」。
	switch {
	case result.OfficialResolution.Code == "none" &&
		(result.Official.Status == "UNSUPPORTED" || result.Official.Status == "FAILED"):
		result.Warnings = append(result.Warnings, "Official pricing is unavailable; do not treat it as verified.")
		result.WarningCodes = append(result.WarningCodes, "official_pricing_unavailable")
	case result.OfficialResolution.Code == "ratio_only":
		result.Warnings = append(result.Warnings,
			"Official amounts are converted from ratios, not published as a vendor list price; they stay UNVERIFIED.")
		result.WarningCodes = append(result.WarningCodes, "official_pricing_derived")
	case result.OfficialResolution.Code == "aggregate":
		result.Warnings = append(result.Warnings,
			"Official amounts come from a third-party compilation, not the model vendor's own page.")
		result.WarningCodes = append(result.WarningCodes, "official_pricing_third_party")
	}
	if result.ChannelPrice.Status == "FAILED" {
		result.Warnings = append(result.Warnings, "Channel pricing failed; existing prices were not changed.")
		result.WarningCodes = append(result.WarningCodes, "channel_pricing_failed")
	}
	common.ApiSuccess(c, result)
}

// GetChannelSettingSyncCapabilities is the Channel Settings twin of GetChannelSyncCapabilities. It resolves the
// channel row against channel_settings only.
func GetChannelSettingSyncCapabilities(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	channel, err := model.GetChannelSettingAsChannel(id, false)
	if err != nil || channel == nil {
		common.ApiErrorT(c, "Channel not found")
		return
	}
	baseURL := ""
	if channel.BaseURL != nil {
		baseURL = strings.TrimSpace(*channel.BaseURL)
	}
	provider := service.UpstreamProviderForChannel(channel.Type, baseURL)
	common.ApiSuccess(c, gin.H{
		"channel_id": channel.Id,
		"provider":   provider,
		"base_url":   baseURL,
	})
}

// CopyChannelForSetting clones a Channel Settings row. It never calls
// Channel.Insert(), which would create a relay channel; the new row is inserted
// by CreateChannelSetting into the settings id range instead.
func CopyChannelForSetting(c *gin.Context) {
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

	origin, err := model.GetChannelSettingById(id, true)
	if err != nil {
		common.SysError(common.LogText("failed to get channel setting by id: %s", err.Error()))
		common.ApiErrorT(c, "Failed to fetch channel. Please try again later")
		return
	}
	projected := origin.AsChannel()
	if (origin.Type == constant.ChannelTypeTaskPlugin || len(projected.GetSetting().TaskPluginBindings()) > 0) &&
		!authz.Can(c.GetInt("id"), c.GetInt("role"), authz.TaskPluginBind) {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "task plugin channels require the task_plugin.bind permission"})
		return
	}

	clone := *origin
	clone.Id = 0 // CreateChannelSetting assigns the next isolated id
	clone.CreatedTime = common.GetTimestamp()
	clone.Name = origin.Name + suffix
	clone.TestTime = 0
	clone.ResponseTime = 0
	if resetBalance {
		clone.Balance = 0
		clone.UsedQuota = 0
	}

	if err := clone.AsChannel().ValidateSettings(); err != nil {
		common.SysError(common.LogText("failed to validate cloned channel setting: %s", err.Error()))
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "Failed to copy channel: invalid channel settings"})
		return
	}

	if err := model.CreateChannelSetting(&clone); err != nil {
		common.SysError(common.LogText("failed to clone channel setting: %s", err.Error()))
		common.ApiErrorT(c, "Failed to copy channel. Please try again later")
		return
	}
	recordManageAudit(c, "channel_setting.copy", map[string]any{
		"sourceId": id,
		"id":       clone.Id,
		"name":     clone.Name,
	})
	syncUpstreamMonitorForChannels([]int{clone.Id})
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "", "data": gin.H{"id": clone.Id}})
}
