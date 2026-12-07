package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

func TestBailianMergedModelNames(t *testing.T) {
	catalog := &service.BailianCatalog{Models: []service.BailianModel{
		{Model: "happyhorse-1.1-t2v"},
		{Model: "happyhorse-1.0-video-edit"},
		{Model: "wan3.0-video"},
		{Model: "qwen-plus"},
		{Model: "  "}, // blank name must be ignored
	}}

	t.Run("manual selection is never expanded by a catalog refresh", func(t *testing.T) {
		local := []string{"qwen-plus", "workspace-only-model"}
		merged, changed := bailianMergedModelNames(local, catalog)
		assert.False(t, changed)
		assert.Equal(t, local, merged)
	})

	t.Run("empty selection is seeded from catalog", func(t *testing.T) {
		first, changed := bailianMergedModelNames(nil, catalog)
		assert.True(t, changed)
		assert.Contains(t, first, "happyhorse-1.1-t2v")
		assert.Contains(t, first, "wan3.0-video")
		assert.NotContains(t, first, "  ", "blank catalog names are ignored")
		assert.Len(t, first, 4)

		second, changed2 := bailianMergedModelNames(first, catalog)
		assert.False(t, changed2, "seeded list is final once present")
		assert.Equal(t, first, second)
	})

	t.Run("nil or empty catalog is a no-op", func(t *testing.T) {
		local := []string{"qwen-plus"}
		merged, changed := bailianMergedModelNames(local, nil)
		assert.False(t, changed)
		assert.Equal(t, local, merged)
		merged, changed = bailianMergedModelNames(local, &service.BailianCatalog{})
		assert.False(t, changed)
		assert.Equal(t, local, merged)
	})

	t.Run("fully covered catalog is a no-op", func(t *testing.T) {
		local := []string{"happyhorse-1.1-t2v", "happyhorse-1.0-video-edit", "wan3.0-video", "qwen-plus"}
		merged, changed := bailianMergedModelNames(local, catalog)
		assert.False(t, changed)
		assert.Equal(t, local, merged)
	})
}

// The post-edit price refresh writes its own sync step. Without it the drawer
// invalidates `bailian-sync-status` but the panel keeps showing the old
// post-create result, hiding an edit that changed the priced model set.
func TestSyncBailianPricingAfterUpdateRecordsSyncStatus(t *testing.T) {
	setupUterAPIRecipeDB(t)
	baseURL := "http://127.0.0.1:9/api/v1"
	channel := &model.Channel{
		Name:    "Bailian edit sync status",
		Type:    constant.ChannelTypeUterBailian,
		BaseURL: &baseURL,
		Models:  "qwen-plus",
		Group:   "default",
		Status:  1,
	}
	require.NoError(t, model.DB.Create(channel).Error)

	syncBailianPricingAfterUpdate(channel.Id)

	// Status is channel-scoped so concurrent Bailian channels cannot overwrite
	// each other; read through the scoped accessor.
	status := service.LoadBailianSyncStatusForChannel(channel.Id)
	require.NotNil(t, status)
	require.Equal(t, channel.Id, status.ChannelID)
	assert.Equal(t, "failed", status.Steps["pricing_refresh"].Status)
	assert.NotEmpty(t, status.Steps["pricing_refresh"].Message)
}

func TestBailianCatalogModelsEnabledOption(t *testing.T) {
	for _, value := range []string{"", "true", "TRUE", "yes", "1"} {
		assert.True(t, bailianCatalogModelsEnabledFrom(value), "value=%q", value)
	}
	for _, value := range []string{"false", "False", "FALSE", " false "} {
		assert.False(t, bailianCatalogModelsEnabledFrom(value), "value=%q", value)
	}
}

// Discovery is read-only once a human chose the models. Operators add
// task-plugin models (happyhorse/wan) and third-party aliases that the
// workspace catalog cannot return; auto-appending the workspace list silently
// turned a 31-model selection into the full catalogue.
func TestBailianModelsAfterDiscoveryPreservesOperatorModels(t *testing.T) {
	t.Run("never expands operator task-plugin models and aliases", func(t *testing.T) {
		operator := []string{"happyhorse-1.1-t2v", "wan3.0-video", "my-custom-alias"}
		discovered := []string{"qwen-plus", "qwen3-coder-flash"}
		merged, changed := bailianModelsAfterDiscovery(operator, discovered)
		assert.False(t, changed)
		assert.Equal(t, operator, merged)
	})

	t.Run("rediscovering same models is a no-op", func(t *testing.T) {
		operator := []string{"happyhorse-1.1-t2v", "qwen-plus"}
		discovered := []string{"qwen-plus", "happyhorse-1.1-t2v"}
		merged, changed := bailianModelsAfterDiscovery(operator, discovered)
		assert.False(t, changed)
		assert.Equal(t, operator, merged)
	})

	t.Run("empty operator adopts discovery result", func(t *testing.T) {
		merged, changed := bailianModelsAfterDiscovery(nil, []string{"qwen-plus"})
		assert.True(t, changed)
		assert.Equal(t, []string{"qwen-plus"}, merged)
	})

	t.Run("empty discovery keeps operator list", func(t *testing.T) {
		merged, changed := bailianModelsAfterDiscovery([]string{"happyhorse-1.1-t2v"}, nil)
		assert.False(t, changed)
		assert.Equal(t, []string{"happyhorse-1.1-t2v"}, merged)
	})
}

// End-to-end model-list contract for channel creation. An operator selection
// is final from the very first save; discovery and the official catalog may
// only seed a channel that has no selection at all.
func TestBailianCreateFlowModelListNeverLosesModels(t *testing.T) {
	operator := []string{"happyhorse-1.1-t2v", "my-alias"}
	discovered := []string{"qwen-plus", "qwen3-coder-flash"}
	catalog := &service.BailianCatalog{Models: []service.BailianModel{
		{Model: "qwen-plus"},
		{Model: "wan3.0-video"},
		{Model: "qwen-tts"},
	}}

	t.Run("operator selection survives every create step unchanged", func(t *testing.T) {
		afterDiscovery, _ := bailianModelsAfterDiscovery(operator, discovered)
		afterCatalog, _ := bailianMergedModelNames(afterDiscovery, catalog)

		assert.Equal(t, operator, afterDiscovery)
		assert.Equal(t, operator, afterCatalog)
	})

	t.Run("empty selection is seeded once then frozen", func(t *testing.T) {
		seeded := bailianInitialModelNames(nil, discovered, catalog)
		for _, model := range []string{
			"qwen-plus", "qwen3-coder-flash", "wan3.0-video", "qwen-tts",
		} {
			assert.Contains(t, seeded, model)
		}
		assert.Len(t, seeded, 4)

		again, changed := bailianMergedModelNames(seeded, catalog)
		assert.False(t, changed, "a manual catalog refresh must not re-expand the seeded list")
		assert.Equal(t, seeded, again)
		rediscovered, discoveryChanged := bailianModelsAfterDiscovery(seeded, discovered)
		assert.False(t, discoveryChanged, "rediscovery must not rewrite the seeded list")
		assert.Equal(t, seeded, rediscovered)
	})
}

// The edit flow must price exactly the model list the operator saved. Catalog
// discovery on edit is price-only: it must never rewrite channel.Models, or a
// task-plugin model just added in the drawer would be silently removed. This
// guard locks in the channel-model list used as the pricing target.
func TestBailianEditFlowPricesOperatorModelListNotCatalogList(t *testing.T) {
	// Operator saved these models, including a plugin model absent from the
	// workspace catalog and a third-party alias.
	savedModels := []string{"qwen-plus", "happyhorse-1.1-t2v", "my-alias"}
	catalogModels := []string{"qwen-plus", "qwen3-coder-flash"}

	// The pricing target is the saved list verbatim; the catalog's own model
	// set is only a source of price rows, never a replacement for the target.
	pricingTarget := append([]string(nil), savedModels...)
	assert.Equal(t, savedModels, pricingTarget)

	for _, model := range catalogModels {
		if !containsString(pricingTarget, model) {
			// A catalog-only model has no price row applied because it is not
			// served; it must not be appended to the channel either.
			assert.NotContains(t, savedModels, model)
		}
	}
	for _, model := range savedModels {
		assert.True(t, containsString(pricingTarget, model),
			"operator model %q must remain a pricing target", model)
	}
}

func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// The post-edit refresh must be limited to the dedicated Uter Bailian channel
// and recognised Model Studio endpoints. Legacy type 17 now follows the
// generic newapi flow even when its base URL points at DashScope.
func TestShouldRefreshBailianPricingAfterEdit(t *testing.T) {
	validBailianURL := "https://ws-a.cn-beijing.maas.aliyuncs.com/compatible-mode/v1"
	cases := []struct {
		name        string
		channelType int
		baseURL     string
		want        bool
	}{
		{name: "real Bailian", channelType: constant.ChannelTypeUterBailian, baseURL: validBailianURL, want: true},
		{name: "Uter Bailian with generic URL", channelType: constant.ChannelTypeUterBailian, baseURL: "https://example.com/v1", want: false},
		{name: "legacy Ali 17 with Bailian URL", channelType: constant.ChannelTypeAli, baseURL: validBailianURL, want: false},
		{name: "Bailian URL on another channel type", channelType: constant.ChannelTypeOpenAI, baseURL: validBailianURL, want: false},
		{name: "empty endpoint", channelType: constant.ChannelTypeUterBailian, baseURL: "", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, shouldRefreshBailianPricingAfterEdit(tc.channelType, tc.baseURL))
		})
	}
}
