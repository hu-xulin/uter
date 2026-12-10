package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func GetAllModelSettings(c *gin.Context) {
	listModelSettings(c)
}

func SearchModelSettings(c *gin.Context) {
	listModelSettings(c)
}

// listModelSettings 是模型配置页列表/搜索的统一入口。它把前端传来的
// include_channel_models、厂商、状态、同步策略与展示状态全部落到模型设置
// 独立数据源：model_settings + channel_settings + model_setting_vendors。
func listModelSettings(c *gin.Context) {
	squareState := model.ModelSquareState(strings.TrimSpace(c.Query("square_state")))
	switch squareState {
	case "", model.ModelSquareVisible, model.ModelSquareUnavailable, model.ModelSquareHidden, model.ModelSquarePartial:
	default:
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid model square state"})
		return
	}

	pageInfo := common.GetPageQuery(c)
	offset, limit := pageInfo.GetStartIdx(), pageInfo.GetPageSize()
	if squareState != "" {
		// 展示状态由渠道绑定与元数据策略共同推导，必须先富化全部候选再分页。
		offset, limit = 0, -1
	}
	includeChannelModels := strings.EqualFold(strings.TrimSpace(c.Query("include_channel_models")), "true")
	items, total, err := model.SearchModelSettings(
		strings.TrimSpace(c.Query("keyword")),
		strings.TrimSpace(c.Query("vendor")),
		strings.TrimSpace(c.Query("status")),
		strings.TrimSpace(c.Query("sync_official")),
		includeChannelModels,
		offset,
		limit,
	)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.EnrichModelSettings(items); err != nil {
		common.ApiError(c, err)
		return
	}
	if squareState != "" {
		filtered := make([]*model.ModelSetting, 0, len(items))
		for _, item := range items {
			if item.SquareState == squareState {
				filtered = append(filtered, item)
			}
		}
		total = int64(len(filtered))
		start := min((pageInfo.GetPage()-1)*pageInfo.GetPageSize(), len(filtered))
		end := min(start+pageInfo.GetPageSize(), len(filtered))
		items = filtered[start:end]
	}

	vendorCounts, err := model.GetModelSettingVendorModelCounts()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	counts := make(map[string]int64, len(vendorCounts))
	for vendorID, count := range vendorCounts {
		counts[strconv.Itoa(vendorID)] = count
	}
	common.ApiSuccess(c, gin.H{
		"items":         items,
		"total":         total,
		"page":          pageInfo.GetPage(),
		"page_size":     pageInfo.GetPageSize(),
		"vendor_counts": counts,
	})
}

// SearchModelSettingChannels 为模型管理页「渠道」标签提供与厂商标签同构的
// 搜索接口：数据源严格为渠道设置页的 channel_settings，前端传 type 即按渠道类型过滤。
func SearchModelSettingChannels(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	keyword := strings.TrimSpace(c.Query("keyword"))
	typeFilter := 0
	if raw := strings.TrimSpace(c.Query("type")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			typeFilter = parsed
		}
	}
	items, total, err := model.SearchModelSettingChannels(
		keyword, typeFilter, pageInfo.GetStartIdx(), pageInfo.GetPageSize(),
	)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(items)
	common.ApiSuccess(c, pageInfo)
}

func GetModelSetting(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "invalid model id")
		return
	}
	row, err := model.GetModelSettingById(id)
	if err != nil {
		common.ApiErrorT(c, "Model not found")
		return
	}
	common.ApiSuccess(c, row)
}

func CreateModelSetting(c *gin.Context) {
	row := &model.ModelSetting{}
	if err := c.ShouldBindJSON(row); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	row.ModelName = strings.TrimSpace(row.ModelName)
	if row.ModelName == "" {
		common.ApiErrorMsg(c, "model name is required")
		return
	}
	if err := model.CreateModelSetting(row); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, row)
}

func UpdateModelSetting(c *gin.Context) {
	row := &model.ModelSetting{}
	if err := c.ShouldBindJSON(row); err != nil {
		common.ApiErrorBind(c, err)
		return
	}
	if row.Id <= 0 {
		common.ApiErrorMsg(c, "invalid model id")
		return
	}
	if err := model.UpdateModelSetting(row); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, row)
}

func DeleteModelSetting(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "invalid model id")
		return
	}
	if err := model.DeleteModelSettingById(id); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, true)
}

func BatchDeleteModelSettings(c *gin.Context) {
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
	result := model.DB.Where("id IN ?", request.Ids).Delete(&model.ModelSetting{})
	if result.Error != nil {
		common.ApiError(c, result.Error)
		return
	}
	common.ApiSuccess(c, result.RowsAffected)
}

func GetMissingModelSettings(c *gin.Context) {
	missing, err := model.GetMissingModels()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, missing)
}

// Model Settings and the relay-facing Models page operate on the same
// metadata catalog. Both surfaces must consume the one sync implementation;
// a local copy would let the two pages produce different previews or apply
// conflicting writes to the same rows.
func ModelSettingUpstreamSync(c *gin.Context) {
	SyncUpstreamModels(c)
	// 共享同步链路在 vendors 表新建的厂商镜像到模型设置独立表，
	// 使模型设置页能看到新同步来的品牌。SyncUpstreamModels 已写出响应，
	// 这里不能再次 ApiError（会污染响应体），故如实记录日志而非静默吞掉。
	if err := model.MirrorSyncedVendorsToModelSetting(); err != nil {
		common.SysError(common.LogText("mirror synced vendors to model settings failed: %v", err))
	}
}

func ModelSettingUpstreamSyncPreview(c *gin.Context) {
	SyncUpstreamPreview(c)
}
