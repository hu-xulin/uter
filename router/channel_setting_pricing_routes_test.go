package router

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/controller"
)

// The Channel Settings group inherits the relay permission routes for panels
// that still share the pricing tables. A handler that resolves the channel row
// must be declared in channelSettingPermissionRoutes so it wins over the
// inherited relay handler; otherwise a settings channel is looked up in the
// channels table and either fails or edits a relay channel.
func TestChannelSettingPricingRoutesUseSettingsHandlers(t *testing.T) {
	cases := []struct {
		method  string
		path    string
		handler any
	}{
		{http.MethodGet, "/:id/model_pricing/batch_config", controller.GetChannelSettingBatchPricingConfig},
		{http.MethodPut, "/:id/model_pricing/batch_config", controller.SaveChannelSettingBatchPricingConfig},
		{http.MethodPost, "/:id/price-preview", controller.PreviewSavedChannelSettingPrices},
		{http.MethodPost, "/:id/uterapi/price-preview/seed", controller.SeedChannelSettingUterAPIPricePreview},
		{http.MethodGet, "/:id/upstream_parity", controller.GetChannelSettingUpstreamParity},
		{http.MethodPost, "/:id/upstream_reconciliation/samples", controller.ReconcileChannelSettingBillingSamples},
		{http.MethodPost, "/:id/upstream_invoices", controller.ImportChannelSettingUpstreamInvoice},
		{http.MethodPost, "/:id/model_pricing/reviews/approve", controller.ApproveChannelSettingPricingReviews},
		{http.MethodPost, "/:id/model_pricing/schedule/run", controller.RunChannelSettingPricingUpdateNow},
		{http.MethodPost, "/:id/upstream/prices/sync", controller.SyncChannelSettingGenericPricing},
		{http.MethodGet, "/:id/plugin_credentials", controller.GetChannelSettingPluginCredentials},
		{http.MethodPost, "/ollama/pull", controller.OllamaPullModelForSetting},
		{http.MethodPost, "/ollama/pull/stream", controller.OllamaPullModelStreamForSetting},
		{http.MethodDelete, "/ollama/delete", controller.OllamaDeleteModelForSetting},
		{http.MethodGet, "/ollama/version/:id", controller.OllamaVersionForSetting},
		{http.MethodPost, "/multi_key/manage", controller.ManageChannelSettingMultiKeys},
		{http.MethodGet, "/test/:id", controller.TestChannelForSetting},
		// The Channel Settings page queries balances against its own table.
		// Without these two handlers the UI's "update balance" buttons hit a
		// route the group never registered.
		{http.MethodGet, "/update_balance", controller.UpdateAllChannelSettingBalances},
		{http.MethodGet, "/update_balance/:id", controller.UpdateChannelSettingBalance},
		{http.MethodDelete, "/disabled", controller.DeleteDisabledChannelSettingForHandler},
		{http.MethodPost, "/copy/:id", controller.CopyChannelForSetting},
		{http.MethodGet, "/:id/upstream_console/catalog", controller.FetchChannelSettingUpstreamCatalog},
		{http.MethodPost, "/:id/upstream_console/credentials", controller.SaveChannelSettingUpstreamConsoleCredentials},
		{http.MethodGet, "/:id/sync_capabilities", controller.GetChannelSettingSyncCapabilities},
		{http.MethodPost, "/:id/sync_diagnostics", controller.ChannelSettingSyncDiagnostics},
		{http.MethodPost, "/upstream_updates/apply", controller.ApplyChannelSettingUpstreamModelUpdates},
		{http.MethodPost, "/upstream_updates/detect", controller.DetectChannelSettingUpstreamModelUpdates},
		{http.MethodPost, "/model_substitutions/probe", controller.ProbeChannelSettingModelSubstitutions},
		{http.MethodPost, "/draft", controller.CreateChannelSettingDraft},
		{http.MethodPost, "/draft/:id/publish", controller.PublishChannelSettingDraft},
	}

	for _, tc := range cases {
		found := false
		for _, route := range channelSettingPermissionRoutes {
			if route.method != tc.method || route.path != tc.path {
				continue
			}
			found = true
			assert.Equal(t,
				reflect.ValueOf(tc.handler).Pointer(),
				reflect.ValueOf(route.handler).Pointer(),
				"%s %s must use the settings-owned handler", tc.method, tc.path)
			break
		}
		require.True(t, found, "%s %s is not declared in the settings route table", tc.method, tc.path)
	}
}
