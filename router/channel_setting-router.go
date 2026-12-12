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

	// Plaintext key reveal sits OUTSIDE channelPermissionRoutes in
	// registerChannelRoutes because it needs root auth plus a fresh secure
	// verification, so the inheritance loop above can never reach it and the
	// copied page's "view key" action answered 404. Mirror the exact guard set
	// here with a handler that reads channel_settings only.
	group.POST("/:id/key",
		middleware.RootAuth(),
		middleware.CriticalRateLimit(),
		middleware.DisableCache(),
		middleware.SecureVerificationRequired(),
		controller.GetChannelSettingKey,
	)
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
	// Model discovery must read the isolated channel_settings row. Registering
	// this path here wins over the inherited relay /fetch_models/:id handler,
	// which queried the channels table and returned "record not found" for
	// every channel managed by this page.
	{method: http.MethodGet, path: "/fetch_models/:id", permission: authz.ChannelOperate, handler: controller.FetchChannelSettingUpstreamModels},
	// The preview path (provider changed in the edit drawer) also carries a
	// channel_id. The inherited relay FetchModels would read that id from the
	// channels table and fail with "record not found" for a settings-managed
	// channel, so override it with the isolated-table variant too.
	{method: http.MethodPost, path: "/fetch_models", permission: authz.ChannelSensitiveWrite, handler: controller.FetchChannelSettingModels},
	{method: http.MethodPost, path: "", permission: authz.ChannelSensitiveWrite, handler: controller.AddChannelSetting},
	{method: http.MethodPost, path: "/", permission: authz.ChannelSensitiveWrite, handler: controller.AddChannelSetting},
	{method: http.MethodPost, path: "/uterapi", permission: authz.ChannelSensitiveWrite, handler: controller.CreateUterAPIChannelSettings},
	{method: http.MethodPut, path: "/", permission: authz.ChannelWrite, handler: controller.UpdateChannelSetting},
	{method: http.MethodDelete, path: "/:id", permission: authz.ChannelSensitiveWrite, handler: controller.DeleteChannelSetting},
	{method: http.MethodPost, path: "/batch", permission: authz.ChannelSensitiveWrite, handler: controller.BatchDeleteChannelSettings},
	{method: http.MethodPost, path: "/status/batch", permission: authz.ChannelOperate, handler: controller.BatchUpdateChannelSettingStatus},
	{method: http.MethodPost, path: "/:id/status", permission: authz.ChannelOperate, handler: controller.UpdateChannelSettingStatus},
	{method: http.MethodGet, path: "/test", permission: authz.ChannelOperate, handler: controller.TestAllChannelSettings},
	// Balance refresh. The settings page reads its own table, so these two
	// endpoints resolve channel_settings rows instead of the relay channels
	// the inherited /channel/update_balance handlers would look up.
	{method: http.MethodGet, path: "/update_balance", permission: authz.ChannelOperate, handler: controller.UpdateAllChannelSettingBalances},
	{method: http.MethodGet, path: "/update_balance/:id", permission: authz.ChannelOperate, handler: controller.UpdateChannelSettingBalance},
	// Batch-pricing rule: the settings page keeps its own pair of handlers so
	// the rule lives on channel_settings. Declaring them here also wins over the
	// inherited relay handlers in the loop below.
	{method: http.MethodGet, path: "/:id/model_pricing/batch_config", permission: authz.ChannelRead, handler: controller.GetChannelSettingBatchPricingConfig},
	{method: http.MethodPut, path: "/:id/model_pricing/batch_config", permission: authz.ChannelSensitiveWrite, handler: controller.SaveChannelSettingBatchPricingConfig},
	// Pricing handlers that resolve the channel row: declare the settings-owned
	// twins here so the inherited relay handlers below cannot read the relay
	// table for a settings channel.
	{method: http.MethodPost, path: "/:id/price-preview", permission: authz.ChannelRead, handler: controller.PreviewSavedChannelSettingPrices},
	{method: http.MethodPost, path: "/:id/uterapi/price-preview/seed", permission: authz.ChannelSensitiveWrite, handler: controller.SeedChannelSettingUterAPIPricePreview},
	{method: http.MethodGet, path: "/:id/upstream_parity", permission: authz.ChannelRead, handler: controller.GetChannelSettingUpstreamParity},
	{method: http.MethodPost, path: "/:id/upstream_reconciliation/samples", permission: authz.ChannelOperate, handler: controller.ReconcileChannelSettingBillingSamples},
	{method: http.MethodPost, path: "/:id/upstream_invoices", permission: authz.ChannelOperate, handler: controller.ImportChannelSettingUpstreamInvoice},
	{method: http.MethodPost, path: "/:id/model_pricing/reviews/approve", permission: authz.ChannelSensitiveWrite, handler: controller.ApproveChannelSettingPricingReviews},
	{method: http.MethodPost, path: "/:id/model_pricing/schedule/run", permission: authz.ChannelSensitiveWrite, handler: controller.RunChannelSettingPricingUpdateNow},
	{method: http.MethodPost, path: "/:id/upstream/prices/sync", permission: authz.ChannelOperate, handler: controller.SyncChannelSettingGenericPricing},
	// Credential and Ollama actions resolve the channel row as well.
	{method: http.MethodGet, path: "/:id/plugin_credentials", permission: authz.ChannelRead, handler: controller.GetChannelSettingPluginCredentials},
	{method: http.MethodPost, path: "/ollama/pull", permission: authz.ChannelSensitiveWrite, handler: controller.OllamaPullModelForSetting},
	{method: http.MethodPost, path: "/ollama/pull/stream", permission: authz.ChannelSensitiveWrite, handler: controller.OllamaPullModelStreamForSetting},
	{method: http.MethodDelete, path: "/ollama/delete", permission: authz.ChannelSensitiveWrite, handler: controller.OllamaDeleteModelForSetting},
	{method: http.MethodGet, path: "/ollama/version/:id", permission: authz.ChannelSensitiveWrite, handler: controller.OllamaVersionForSetting},
	{method: http.MethodPost, path: "/multi_key/manage", permission: authz.ChannelOperate, handler: controller.ManageChannelSettingMultiKeys},
	// Operational actions that resolve the channel row.
	{method: http.MethodGet, path: "/test/:id", permission: authz.ChannelOperate, handler: controller.TestChannelForSetting},
	{method: http.MethodDelete, path: "/disabled", permission: authz.ChannelSensitiveWrite, handler: controller.DeleteDisabledChannelSettingForHandler},
	{method: http.MethodPost, path: "/copy/:id", permission: authz.ChannelSensitiveWrite, handler: controller.CopyChannelForSetting},
	{method: http.MethodGet, path: "/:id/upstream_console/catalog", permission: authz.ChannelRead, handler: controller.FetchChannelSettingUpstreamCatalog},
	{method: http.MethodPost, path: "/:id/upstream_console/credentials", permission: authz.ChannelSensitiveWrite, handler: controller.SaveChannelSettingUpstreamConsoleCredentials},
	{method: http.MethodGet, path: "/:id/sync_capabilities", permission: authz.ChannelRead, handler: controller.GetChannelSettingSyncCapabilities},
	{method: http.MethodPost, path: "/:id/sync_diagnostics", permission: authz.ChannelOperate, handler: controller.ChannelSettingSyncDiagnostics},
	// Model discovery and draft actions that resolve the channel row.
	{method: http.MethodPost, path: "/upstream_updates/apply", permission: authz.ChannelWrite, handler: controller.ApplyChannelSettingUpstreamModelUpdates},
	{method: http.MethodPost, path: "/upstream_updates/detect", permission: authz.ChannelOperate, handler: controller.DetectChannelSettingUpstreamModelUpdates},
	{method: http.MethodPost, path: "/model_substitutions/probe", permission: authz.ChannelSensitiveWrite, handler: controller.ProbeChannelSettingModelSubstitutions},
	{method: http.MethodPost, path: "/draft", permission: authz.ChannelSensitiveWrite, handler: controller.CreateChannelSettingDraft},
	{method: http.MethodPost, path: "/draft/:id/publish", permission: authz.ChannelSensitiveWrite, handler: controller.PublishChannelSettingDraft},
}
