package controller

import (
	"net/http"
	"strconv"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"

	"github.com/gin-gonic/gin"
)

// GetAllModelSettingVendors / SearchModelSettingVendors 只操作模型设置页的
// 独立厂商表 model_setting_vendors，与管理-模型的 vendors 表彻底隔离。
func GetAllModelSettingVendors(c *gin.Context) { SearchModelSettingVendors(c) }

func SearchModelSettingVendors(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	vendors, total, err := model.SearchModelSettingVendors(
		c.Query("keyword"), c.Query("association"),
		pageInfo.GetStartIdx(), pageInfo.GetPageSize(),
	)
	if err != nil {
		vendorAPIError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(vendors)
	common.ApiSuccess(c, pageInfo)
}

func GetModelSettingVendor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		vendorAPIError(c, err)
		return
	}
	v, err := model.GetModelSettingVendorByID(id)
	if err != nil {
		vendorAPIError(c, err)
		return
	}
	common.ApiSuccess(c, v)
}

func CreateModelSettingVendor(c *gin.Context) {
	var v model.ModelSettingVendor
	if err := c.ShouldBindJSON(&v); err != nil {
		vendorAPIError(c, err)
		return
	}
	if err := v.Insert(); err != nil {
		vendorAPIError(c, err)
		return
	}
	recordManageAudit(c, "model-setting.vendor.save", map[string]any{"vendor_id": v.Id, "name": v.Name})
	common.ApiSuccess(c, &v)
}

func UpdateModelSettingVendor(c *gin.Context) {
	var v model.ModelSettingVendor
	if err := c.ShouldBindJSON(&v); err != nil {
		vendorAPIError(c, err)
		return
	}
	if v.Id <= 0 {
		common.ApiErrorT(c, "Missing vendor ID")
		return
	}
	if err := v.Update(); err != nil {
		vendorAPIError(c, err)
		return
	}
	recordManageAudit(c, "model-setting.vendor.save", map[string]any{"vendor_id": v.Id, "name": v.Name})
	common.ApiSuccess(c, &v)
}

func DeleteModelSettingVendor(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		vendorAPIError(c, err)
		return
	}
	if err := model.DeleteModelSettingVendors([]int{id}); err != nil {
		vendorAPIError(c, err)
		return
	}
	recordManageAudit(c, "model-setting.vendor.delete", map[string]any{"vendor_id": id})
	common.ApiSuccess(c, nil)
}

// vendorAPIError is defined in vendor_meta.go and shared by both surfaces.

// ModelSettingVendorOperation 复用管理页的操作结构，但只作用于模型设置表。
type ModelSettingVendorOperation struct {
	Action          string `json:"action"`
	VendorIDs       []int  `json:"vendor_ids"`
	ModelIDs        []int  `json:"model_ids"`
	TargetVendorID  int    `json:"target_vendor_id"`
	ExpectedVersion string `json:"expected_version,omitempty"`
}

func PreviewModelSettingVendorOperation(c *gin.Context) {
	var request ModelSettingVendorOperation
	if err := common.DecodeJson(c.Request.Body, &request); err != nil {
		vendorAPIError(c, err)
		return
	}
	preview, err := model.PreviewModelSettingVendorOperation(model.VendorOperation{
		Action: request.Action, VendorIDs: request.VendorIDs, ModelIDs: request.ModelIDs,
		TargetVendorID: request.TargetVendorID, ExpectedVersion: request.ExpectedVersion,
	})
	if err != nil {
		vendorAPIError(c, err)
		return
	}
	common.ApiSuccess(c, preview)
}

func ApplyModelSettingVendorOperation(c *gin.Context) {
	var request ModelSettingVendorOperation
	if err := common.DecodeJson(c.Request.Body, &request); err != nil {
		vendorAPIError(c, err)
		return
	}
	result, err := model.ApplyModelSettingVendorOperation(model.VendorOperation{
		Action: request.Action, VendorIDs: request.VendorIDs, ModelIDs: request.ModelIDs,
		TargetVendorID: request.TargetVendorID, ExpectedVersion: request.ExpectedVersion,
	})
	if err != nil {
		vendorAPIError(c, err)
		return
	}
	recordManageAudit(c, "model-setting.vendor."+request.Action, map[string]any{
		"source_vendor_ids": request.VendorIDs, "target_vendor_id": request.TargetVendorID,
	})
	common.ApiSuccess(c, result)
}

func ListModelSettingVendorMergeRules(c *gin.Context) {
	// 模型设置页使用独立厂商表，合并规则也取自独立表，避免跨页互相影响。
	rules, err := model.ListModelSettingVendorMergeRules()
	if err != nil {
		vendorAPIError(c, err)
		return
	}
	common.ApiSuccess(c, rules)
}

func DeleteModelSettingVendorMergeRule(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		vendorAPIError(c, err)
		return
	}
	if err := model.DeleteModelSettingVendorMergeRule(id); err != nil {
		vendorAPIError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

// 确保 net/http 引用被使用（错误响应状态常量与 vendorAPIError 共享）。
var _ = http.StatusBadRequest
