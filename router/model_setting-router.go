package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/uter-ai/uter/controller"
	"github.com/uter-ai/uter/middleware"
	"github.com/uter-ai/uter/service/authz"
)

// registerModelSettingRoutes exposes the isolated Model Settings data surface.
// It deliberately does not share handlers with the relay-facing Models page.
func registerModelSettingRoutes(apiRouter *gin.RouterGroup) {
	group := apiRouter.Group("/model-setting")
	group.Use(middleware.AdminAuth())

	for _, route := range modelSettingPermissionRoutes {
		handlePermissionRoute(group, route.method, route.path, route.permission, route.handler)
	}

	// Model Settings vendors are backed by their own table (model_setting_vendors),
	// physically isolated from the /api/vendors surface used by the Models page.
	vendorRoute := group.Group("/vendors")
	for _, route := range []permissionRoute{
		{http.MethodPost, "/operations/preview", authz.ChannelRead, controller.PreviewModelSettingVendorOperation},
		{http.MethodPost, "/operations", authz.ChannelWrite, controller.ApplyModelSettingVendorOperation},
		{http.MethodGet, "", authz.ChannelRead, controller.GetAllModelSettingVendors},
		{http.MethodGet, "/", authz.ChannelRead, controller.GetAllModelSettingVendors},
		{http.MethodGet, "/search", authz.ChannelRead, controller.SearchModelSettingVendors},
		{http.MethodGet, "/merge-rules", authz.ChannelRead, controller.ListModelSettingVendorMergeRules},
		{http.MethodDelete, "/merge-rules/:id", authz.ChannelWrite, controller.DeleteModelSettingVendorMergeRule},
		{http.MethodGet, "/:id", authz.ChannelRead, controller.GetModelSettingVendor},
		{http.MethodPost, "", authz.ChannelWrite, controller.CreateModelSettingVendor},
		{http.MethodPost, "/", authz.ChannelWrite, controller.CreateModelSettingVendor},
		{http.MethodPut, "", authz.ChannelWrite, controller.UpdateModelSettingVendor},
		{http.MethodPut, "/", authz.ChannelWrite, controller.UpdateModelSettingVendor},
		{http.MethodDelete, "/:id", authz.ChannelWrite, controller.DeleteModelSettingVendor},
	} {
		handlePermissionRoute(vendorRoute, route.method, route.path, route.permission, route.handler)
	}

	// Model prefill groups live in model_prefill_groups, separate from the
	// shared /api/prefill_group the Channels page uses.
	prefillRoute := group.Group("/prefill_group")
	for _, route := range []permissionRoute{
		{http.MethodGet, "/", authz.ChannelRead, controller.GetModelPrefillGroups},
		{http.MethodPost, "/", authz.ChannelWrite, controller.CreateModelPrefillGroup},
		{http.MethodPut, "/", authz.ChannelWrite, controller.UpdateModelPrefillGroup},
		{http.MethodDelete, "/:id", authz.ChannelWrite, controller.DeleteModelPrefillGroup},
	} {
		handlePermissionRoute(prefillRoute, route.method, route.path, route.permission, route.handler)
	}
}

var modelSettingPermissionRoutes = []permissionRoute{
	// 模型管理页「渠道」标签：与 /model-setting/vendors/search 同构，
	// 只读渠道设置页的 channel_settings，不碰管理-渠道的 channels。
	{method: http.MethodGet, path: "/channels/search", permission: authz.ChannelRead, handler: controller.SearchModelSettingChannels},
	{method: http.MethodGet, path: "/models/", permission: authz.ChannelRead, handler: controller.GetAllModelSettings},
	{method: http.MethodGet, path: "/models/search", permission: authz.ChannelRead, handler: controller.SearchModelSettings},
	{method: http.MethodGet, path: "/models/missing", permission: authz.ChannelRead, handler: controller.GetMissingModelSettings},
	{method: http.MethodGet, path: "/models/sync_upstream/preview", permission: authz.ChannelRead, handler: controller.ModelSettingUpstreamSyncPreview},
	{method: http.MethodPost, path: "/models/sync_upstream", permission: authz.ChannelWrite, handler: controller.ModelSettingUpstreamSync},
	{method: http.MethodGet, path: "/models/:id", permission: authz.ChannelRead, handler: controller.GetModelSetting},
	{method: http.MethodPost, path: "/models/", permission: authz.ChannelWrite, handler: controller.CreateModelSetting},
	{method: http.MethodPut, path: "/models/", permission: authz.ChannelWrite, handler: controller.UpdateModelSetting},
	{method: http.MethodPost, path: "/models/delete", permission: authz.ChannelWrite, handler: controller.BatchDeleteModelSettings},
	{method: http.MethodDelete, path: "/models/:id", permission: authz.ChannelWrite, handler: controller.DeleteModelSetting},
}
