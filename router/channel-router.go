package router

import (
	"net/http"
	"path"

	"github.com/gin-gonic/gin"
	"github.com/uter-ai/uter/controller"
	"github.com/uter-ai/uter/middleware"
	"github.com/uter-ai/uter/service/authz"
)

type permissionRoute struct {
	method     string
	path       string
	permission authz.Permission
	handler    gin.HandlerFunc
}

// handlePermissionRoute registers a Casbin-guarded route and declares the same
// permission as the access token scope that route requires.
func handlePermissionRoute(group *gin.RouterGroup, method, relativePath string, permission authz.Permission, handlers ...gin.HandlerFunc) {
	middleware.DeclareAccessTokenPermissionRoute(method, joinPaths(group.BasePath(), relativePath), permission)
	group.Handle(method, relativePath, append([]gin.HandlerFunc{middleware.RequirePermission(permission)}, handlers...)...)
}

// joinPaths matches gin's route path joining, which keeps a trailing slash
// from the relative path, so declared keys equal c.FullPath().
func joinPaths(absolutePath, relativePath string) string {
	if relativePath == "" {
		return absolutePath
	}
	finalPath := path.Join(absolutePath, relativePath)
	if relativePath[len(relativePath)-1] == '/' && finalPath[len(finalPath)-1] != '/' {
		return finalPath + "/"
	}
	return finalPath
}

func registerChannelRoutes(apiRouter *gin.RouterGroup) {
	channelRoute := apiRouter.Group("/channel")
	channelRoute.Use(middleware.AdminAuth())

	channelRoute.POST("/:id/key",
		middleware.RootAuth(),
		middleware.CriticalRateLimit(),
		middleware.DisableCache(),
		middleware.SecureVerificationRequired(),
		controller.GetChannelKey,
	)

	for _, route := range channelPermissionRoutes {
		handlePermissionRoute(channelRoute, route.method, route.path, route.permission, route.handler)
	}
}

var channelPermissionRoutes = []permissionRoute{
	{method: http.MethodPost, path: "/draft", permission: authz.ChannelSensitiveWrite, handler: controller.CreateChannelDraft},
	{method: http.MethodPost, path: "/draft/:id/publish", permission: authz.ChannelSensitiveWrite, handler: controller.PublishChannelDraft},
	{method: http.MethodGet, path: "/priority/order", permission: authz.ChannelRead, handler: controller.GetChannelPriorityOrder},
	{method: http.MethodPost, path: "/priority/reorder", permission: authz.ChannelWrite, handler: controller.ReorderChannelPriority},
	// Gin's trailing-slash redirect is shadowed by relay routes in the full
	// engine, so register the no-slash form used by the frontend explicitly.
	{method: http.MethodGet, path: "", permission: authz.ChannelRead, handler: controller.GetAllChannels},
	{method: http.MethodGet, path: "/", permission: authz.ChannelRead, handler: controller.GetAllChannels},
	{method: http.MethodGet, path: "/search", permission: authz.ChannelRead, handler: controller.SearchChannels},
	{method: http.MethodGet, path: "/models", permission: authz.ChannelRead, handler: controller.ChannelListModels},
	{method: http.MethodGet, path: "/default_base_urls", permission: authz.ChannelRead, handler: controller.GetChannelDefaultBaseURLs},
	{method: http.MethodGet, path: "/models_enabled", permission: authz.ChannelRead, handler: controller.EnabledListModels},
	{method: http.MethodGet, path: "/ops", permission: authz.ChannelRead, handler: controller.GetChannelOps},
	{method: http.MethodPost, path: "/:id/plugin_login", permission: authz.ChannelSensitiveWrite, handler: controller.StartPluginLogin},
	{method: http.MethodPost, path: "/:id/plugin_login/continue", permission: authz.ChannelSensitiveWrite, handler: controller.ContinuePluginLogin},
	{method: http.MethodPost, path: "/plugin_login/callback", permission: authz.ChannelSensitiveWrite, handler: controller.CompletePluginLoginCallback},
	{method: http.MethodGet, path: "/:id/plugin_credentials", permission: authz.ChannelRead, handler: controller.GetPluginCredentials},
	{method: http.MethodGet, path: "/:id", permission: authz.ChannelRead, handler: controller.GetChannel},
	{method: http.MethodGet, path: "/test", permission: authz.ChannelOperate, handler: controller.TestAllChannels},
	{method: http.MethodGet, path: "/test/:id", permission: authz.ChannelOperate, handler: controller.TestChannel},
	{method: http.MethodGet, path: "/update_balance", permission: authz.ChannelOperate, handler: controller.UpdateAllChannelsBalance},
	{method: http.MethodGet, path: "/update_balance/:id", permission: authz.ChannelOperate, handler: controller.UpdateChannelBalance},
	// Progress of the queued bulk balance refresh. The Channels page polls this
	// with the task_id that /update_balance now returns.
	{method: http.MethodGet, path: "/update_balance/task/:task_id", permission: authz.ChannelOperate, handler: controller.GetChannelBalanceTask},
	{method: http.MethodPost, path: "", permission: authz.ChannelSensitiveWrite, handler: controller.AddChannel},
	{method: http.MethodPost, path: "/", permission: authz.ChannelSensitiveWrite, handler: controller.AddChannel},
	// Read-only price preview for an unsaved channel. The create wizard needs
	// official/channel prices before it can configure pricing, and it must not
	// persist a draft row just to read them.
	{method: http.MethodPost, path: "/price-preview", permission: authz.ChannelRead, handler: controller.PreviewChannelPrices},
	// Edit-mode read-only price preview: fetches live official/channel prices for
	// a saved channel using its server-side credentials. Never writes a row or
	// returns the key; the edit drawer only holds a masked key.
	{method: http.MethodPost, path: "/:id/price-preview", permission: authz.ChannelRead, handler: controller.PreviewSavedChannelPrices},
	{method: http.MethodPost, path: "/uterapi", permission: authz.ChannelSensitiveWrite, handler: controller.CreateUterAPIChannels},
	{method: http.MethodGet, path: "/uterapi/groups", permission: authz.ChannelRead, handler: controller.GetUterAPIPricingGroups},
	{method: http.MethodGet, path: "/uterapi/price-preview", permission: authz.ChannelRead, handler: controller.GetUterAPIPricePreview},
	{method: http.MethodPost, path: "/:id/uterapi/price-preview/seed", permission: authz.ChannelSensitiveWrite, handler: controller.SeedUterAPIPricePreview},
	{method: http.MethodPut, path: "/", permission: authz.ChannelWrite, handler: controller.UpdateChannel},
	{method: http.MethodPost, path: "/status/batch", permission: authz.ChannelOperate, handler: controller.BatchUpdateChannelStatus},
	{method: http.MethodPost, path: "/:id/status", permission: authz.ChannelOperate, handler: controller.UpdateChannelStatus},
	{method: http.MethodDelete, path: "/disabled", permission: authz.ChannelSensitiveWrite, handler: controller.DeleteDisabledChannel},
	{method: http.MethodPost, path: "/tag/disabled", permission: authz.ChannelOperate, handler: controller.DisableTagChannels},
	{method: http.MethodPost, path: "/tag/enabled", permission: authz.ChannelOperate, handler: controller.EnableTagChannels},
	{method: http.MethodPut, path: "/tag", permission: authz.ChannelWrite, handler: controller.EditTagChannels},
	{method: http.MethodDelete, path: "/:id", permission: authz.ChannelSensitiveWrite, handler: controller.DeleteChannel},
	{method: http.MethodPost, path: "/batch", permission: authz.ChannelSensitiveWrite, handler: controller.DeleteChannelBatch},
	{method: http.MethodPost, path: "/fix", permission: authz.ChannelOperate, handler: controller.FixChannelsAbilities},
	{method: http.MethodGet, path: "/fetch_models/:id", permission: authz.ChannelOperate, handler: controller.FetchUpstreamModels},
	{method: http.MethodGet, path: "/:id/model_substitutions", permission: authz.ChannelRead, handler: controller.GetChannelModelSubstitutions},
	{method: http.MethodPost, path: "/model_substitutions/probe", permission: authz.ChannelSensitiveWrite, handler: controller.ProbeChannelModelSubstitutions},
	{method: http.MethodGet, path: "/:id/vllm/status", permission: authz.ChannelRead, handler: controller.GetVLLMChannelStatus},
	{method: http.MethodGet, path: "/:id/sglang/status", permission: authz.ChannelRead, handler: controller.GetSGLangChannelStatus},
	{method: http.MethodPost, path: "/fetch_models", permission: authz.ChannelSensitiveWrite, handler: controller.FetchModels},
	{method: http.MethodPost, path: "/:id/codex/refresh", permission: authz.ChannelSensitiveWrite, handler: controller.RefreshCodexChannelCredential},
	{method: http.MethodGet, path: "/:id/codex/usage", permission: authz.ChannelRead, handler: controller.GetCodexChannelUsage},
	{method: http.MethodGet, path: "/:id/codex/usage/reset-credits", permission: authz.ChannelRead, handler: controller.GetCodexChannelRateLimitResetCredits},
	{method: http.MethodPost, path: "/:id/codex/usage/reset", permission: authz.ChannelOperate, handler: controller.ResetCodexChannelUsage},
	{method: http.MethodPost, path: "/ollama/pull", permission: authz.ChannelSensitiveWrite, handler: controller.OllamaPullModel},
	{method: http.MethodPost, path: "/ollama/pull/stream", permission: authz.ChannelSensitiveWrite, handler: controller.OllamaPullModelStream},
	{method: http.MethodDelete, path: "/ollama/delete", permission: authz.ChannelSensitiveWrite, handler: controller.OllamaDeleteModel},
	{method: http.MethodGet, path: "/ollama/version/:id", permission: authz.ChannelSensitiveWrite, handler: controller.OllamaVersion},
	{method: http.MethodPost, path: "/batch/tag", permission: authz.ChannelWrite, handler: controller.BatchSetChannelTag},
	{method: http.MethodGet, path: "/tag/models", permission: authz.ChannelRead, handler: controller.GetTagModels},
	{method: http.MethodPost, path: "/copy/:id", permission: authz.ChannelSensitiveWrite, handler: controller.CopyChannel},
	{method: http.MethodPost, path: "/multi_key/manage", permission: authz.ChannelOperate, handler: controller.ManageMultiKeys},
	{method: http.MethodGet, path: "/pricing_audit", permission: authz.ChannelRead, handler: controller.GetAllChannelPricingAudits},
	{method: http.MethodGet, path: "/pricing_audit/orphans", permission: authz.ChannelRead, handler: controller.ExportOrphanChannelPricing},
	{method: http.MethodGet, path: "/:id/pricing_audit", permission: authz.ChannelRead, handler: controller.GetChannelPricingAudit},
	{method: http.MethodGet, path: "/:id/upstream_parity", permission: authz.ChannelRead, handler: controller.GetChannelUpstreamParity},
	{method: http.MethodGet, path: "/:id/upstream_console/catalog", permission: authz.ChannelRead, handler: controller.FetchChannelUpstreamCatalog},
	{method: http.MethodPost, path: "/:id/upstream_console/credentials", permission: authz.ChannelSensitiveWrite, handler: controller.SaveChannelUpstreamConsoleCredentials},
	{method: http.MethodGet, path: "/:id/upstream_reconciliation", permission: authz.ChannelRead, handler: controller.GetChannelUpstreamReconciliation},
	{method: http.MethodGet, path: "/:id/bailian/coverage", permission: authz.ChannelRead, handler: controller.GetBailianCatalogCoverage},
	{method: http.MethodPost, path: "/:id/upstream_reconciliation/samples", permission: authz.ChannelOperate, handler: controller.ReconcileChannelBillingSamples},
	{method: http.MethodGet, path: "/:id/sync_states", permission: authz.ChannelRead, handler: controller.GetChannelSyncStates},
	{method: http.MethodGet, path: "/:id/upstream_invoices", permission: authz.ChannelRead, handler: controller.GetChannelUpstreamInvoices},
	{method: http.MethodGet, path: "/:id/upstream_invoices/:invoice_id", permission: authz.ChannelRead, handler: controller.GetChannelUpstreamInvoice},
	{method: http.MethodPost, path: "/:id/upstream_invoices", permission: authz.ChannelOperate, handler: controller.ImportChannelUpstreamInvoice},
	{method: http.MethodGet, path: "/:id/sync_capabilities", permission: authz.ChannelRead, handler: controller.GetChannelSyncCapabilities},
	{method: http.MethodPost, path: "/:id/sync_diagnostics", permission: authz.ChannelOperate, handler: controller.ChannelSyncDiagnostics},
	{method: http.MethodGet, path: "/:id/model_pricing", permission: authz.ChannelRead, handler: controller.GetChannelModelPricing},
	{method: http.MethodPut, path: "/:id/model_pricing", permission: authz.ChannelSensitiveWrite, handler: controller.SetChannelModelPricing},
	{method: http.MethodPost, path: "/:id/purchase_cost/confirm", permission: authz.ChannelSensitiveWrite, handler: controller.ConfirmChannelPurchaseCost},
	{method: http.MethodPost, path: "/:id/model_pricing/seed", permission: authz.ChannelSensitiveWrite, handler: controller.SeedChannelModelPricing},
	{method: http.MethodPost, path: "/:id/model_pricing/import", permission: authz.ChannelSensitiveWrite, handler: controller.ImportChannelModelPricing},
	{method: http.MethodPost, path: "/:id/model_pricing/batch", permission: authz.ChannelSensitiveWrite, handler: controller.BatchChannelModelPricing},
	{method: http.MethodGet, path: "/:id/model_pricing/batch_config", permission: authz.ChannelRead, handler: controller.GetChannelBatchPricingConfig},
	{method: http.MethodPut, path: "/:id/model_pricing/batch_config", permission: authz.ChannelSensitiveWrite, handler: controller.SaveChannelBatchPricingConfig},
	{method: http.MethodGet, path: "/:id/model_pricing/history", permission: authz.ChannelRead, handler: controller.GetChannelPricingHistory},
	{method: http.MethodGet, path: "/price_update/overview", permission: authz.ChannelRead, handler: controller.GetPriceUpdateOverview},
	{method: http.MethodGet, path: "/price_update/runs/:run_id", permission: authz.ChannelRead, handler: controller.GetPriceUpdateRunDetail},
	{method: http.MethodGet, path: "/:id/model_pricing/runs", permission: authz.ChannelRead, handler: controller.ListPriceUpdateRuns},
	{method: http.MethodGet, path: "/:id/model_pricing/releases", permission: authz.ChannelRead, handler: controller.GetChannelPricingReleases},
	{method: http.MethodGet, path: "/:id/model_pricing/releases/diff", permission: authz.ChannelRead, handler: controller.DiffChannelPricingReleases},
	{method: http.MethodPost, path: "/:id/model_pricing/releases/:release_id/rollback", permission: authz.ChannelSensitiveWrite, handler: controller.RollbackChannelPricingRelease},
	{method: http.MethodGet, path: "/:id/billing_snapshots", permission: authz.ChannelRead, handler: controller.GetChannelBillingSnapshots},
	{method: http.MethodPost, path: "/:id/model_pricing/history/:history_id/rollback", permission: authz.ChannelSensitiveWrite, handler: controller.RollbackChannelPricingHistory},
	{method: http.MethodGet, path: "/:id/model_pricing/reviews", permission: authz.ChannelRead, handler: controller.GetChannelPricingReviews},
	{method: http.MethodPost, path: "/:id/model_pricing/reviews/approve", permission: authz.ChannelSensitiveWrite, handler: controller.ApproveChannelPricingReviews},
	{method: http.MethodPost, path: "/:id/model_pricing/reviews/reject", permission: authz.ChannelSensitiveWrite, handler: controller.RejectChannelPricingReviews},
	{method: http.MethodGet, path: "/:id/model_pricing/schedule", permission: authz.ChannelRead, handler: controller.GetChannelPricingSchedule},
	{method: http.MethodGet, path: "/:id/model_pricing/sync-summary", permission: authz.ChannelRead, handler: controller.GetChannelPricingSyncSummary},
	{method: http.MethodPut, path: "/:id/model_pricing/schedule", permission: authz.ChannelSensitiveWrite, handler: controller.SetChannelPricingSchedule},
	{method: http.MethodPost, path: "/:id/model_pricing/schedule/run", permission: authz.ChannelSensitiveWrite, handler: controller.RunChannelPricingUpdateNow},
	{method: http.MethodPost, path: "/:id/upstream/prices/sync", permission: authz.ChannelOperate, handler: controller.SyncGenericChannelPricing},
	{method: http.MethodGet, path: "/:id/upstream_billing_group", permission: authz.ChannelRead, handler: controller.GetGenericUpstreamBillingGroup},
	{method: http.MethodPut, path: "/:id/upstream_billing_group", permission: authz.ChannelOperate, handler: controller.SetGenericUpstreamBillingGroup},
	{method: http.MethodPost, path: "/upstream_updates/apply", permission: authz.ChannelWrite, handler: controller.ApplyChannelUpstreamModelUpdates},
	{method: http.MethodPost, path: "/upstream_updates/apply_all", permission: authz.ChannelWrite, handler: controller.ApplyAllChannelUpstreamModelUpdates},
	{method: http.MethodPost, path: "/upstream_updates/detect", permission: authz.ChannelOperate, handler: controller.DetectChannelUpstreamModelUpdates},
	{method: http.MethodPost, path: "/upstream_updates/detect_all", permission: authz.ChannelOperate, handler: controller.DetectAllChannelUpstreamModelUpdates},
}
