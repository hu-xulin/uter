package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/uter-ai/uter/controller"
	"github.com/uter-ai/uter/middleware"
	"github.com/uter-ai/uter/service/authz"
)

// registerChannelSettingRoutes exposes the isolated Channel Settings data
// surface. It intentionally does not reuse registerChannelRoutes: that group
// reads and writes the relay-backed channels table, while this one only
// touches channel_settings.
func registerChannelSettingRoutes(apiRouter *gin.RouterGroup) {
	group := apiRouter.Group("/channel-setting")
	group.Use(middleware.AdminAuth())

	registered := make(map[string]bool, len(channelSettingPermissionRoutes))
	for _, route := range channelSettingPermissionRoutes {
		handlePermissionRoute(group, route.method, route.path, route.permission, route.handler)
		registered[route.method+" "+route.path] = true
	}

	// The isolated page deliberately keeps its own list/write handlers above,
	// but pricing, model discovery, plugin credentials and tag operations all
	// work against the shared catalog and price tables by channel id. Register
	// the relay handlers that are not already covered so the copied UI does not
	// issue 404s for those panels. A route already declared above always wins.
	for _, route := range channelPermissionRoutes {
		key := route.method + " " + route.path
		if registered[key] {
			continue
		}
		handlePermissionRoute(group, route.method, route.path, route.permission, route.handler)
		registered[key] = true
	}
}

var channelSettingPermissionRoutes = []permissionRoute{
	// Keep the no-slash form explicit: the full engine's relay routes prevent
	// Gin from redirecting /api/channel-setting to the trailing-slash variant.
	{method: http.MethodGet, path: "", permission: authz.ChannelRead, handler: controller.GetAllChannelSettings},
	{method: http.MethodGet, path: "/", permission: authz.ChannelRead, handler: controller.GetAllChannelSettings},
	{method: http.MethodGet, path: "/search", permission: authz.ChannelRead, handler: controller.SearchChannelSettings},
	{method: http.MethodGet, path: "/ops", permission: authz.ChannelRead, handler: controller.GetChannelSettingOps},
	{method: http.MethodGet, path: "/models", permission: authz.ChannelRead, handler: controller.GetChannelSettingModels},
	{method: http.MethodGet, path: "/models_enabled", permission: authz.ChannelRead, handler: controller.GetChannelSettingEnabledModels},
	{method: http.MethodGet, path: "/:id", permission: authz.ChannelRead, handler: controller.GetChannelSetting},
	{method: http.MethodPost, path: "", permission: authz.ChannelSensitiveWrite, handler: controller.AddChannelSetting},
	{method: http.MethodPost, path: "/", permission: authz.ChannelSensitiveWrite, handler: controller.AddChannelSetting},
	{method: http.MethodPost, path: "/uterapi", permission: authz.ChannelSensitiveWrite, handler: controller.CreateUterAPIChannelSettings},
	{method: http.MethodPut, path: "/", permission: authz.ChannelWrite, handler: controller.UpdateChannelSetting},
	{method: http.MethodDelete, path: "/:id", permission: authz.ChannelSensitiveWrite, handler: controller.DeleteChannelSetting},
	{method: http.MethodPost, path: "/batch", permission: authz.ChannelSensitiveWrite, handler: controller.BatchDeleteChannelSettings},
	{method: http.MethodPost, path: "/status/batch", permission: authz.ChannelOperate, handler: controller.BatchUpdateChannelSettingStatus},
	{method: http.MethodPost, path: "/:id/status", permission: authz.ChannelOperate, handler: controller.UpdateChannelSettingStatus},
	{method: http.MethodGet, path: "/test", permission: authz.ChannelOperate, handler: controller.TestAllChannelSettings},
}
