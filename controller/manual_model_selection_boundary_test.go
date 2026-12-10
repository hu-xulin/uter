package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
)

// TestBailianDiscoveryRespectsManualModelSelection locks the operator rule:
// once models are manually selected, background discovery may update their
// prices but must never expand the selectable set.
func TestBailianDiscoveryRespectsManualModelSelection(t *testing.T) {
	manual := []string{"manual-a", "manual-b"}
	discovered := []string{"manual-a", "upstream-x", "upstream-y"}

	merged, changed := bailianModelsAfterDiscovery(manual, discovered)

	assert.False(t, changed, "discovery must not rewrite a manual selection")
	assert.Equal(t, manual, merged)
}

// TestBailianCatalogMergeRespectsManualModelSelection locks the exact 31→278
// regression: refreshing the official catalog must not append every catalog
// model to a channel whose models were chosen by the operator.
func TestBailianCatalogMergeRespectsManualModelSelection(t *testing.T) {
	manual := []string{"manual-a", "manual-b"}
	catalog := &service.BailianCatalog{Models: []service.BailianModel{
		{Model: "manual-a"},
		{Model: "catalog-x"},
		{Model: "catalog-y"},
	}}

	merged, changed := bailianMergedModelNames(manual, catalog)

	assert.False(t, changed)
	assert.Equal(t, manual, merged)
}

// TestBailianEmptySelectionCanBeInitialized keeps new channels usable: when
// the operator has not chosen anything, discovery/catalog may seed an initial
// list. This is the only automatic write to a channel model list that is legal.
func TestBailianEmptySelectionCanBeInitialized(t *testing.T) {
	discovered, changed := bailianModelsAfterDiscovery(nil, []string{"qwen-plus"})
	assert.True(t, changed)
	assert.Equal(t, []string{"qwen-plus"}, discovered)

	catalog := &service.BailianCatalog{Models: []service.BailianModel{
		{Model: "qwen-plus"},
		{Model: "wan3.0-video"},
	}}
	fromCatalog, changed := bailianMergedModelNames([]string{}, catalog)
	assert.True(t, changed)
	assert.Equal(t, []string{"qwen-plus", "wan3.0-video"}, fromCatalog)
}

// TestUpstreamAutoSyncRespectsManualModelSelection locks the scheduled
// auto-sync path: even with auto-sync enabled it records newly seen models for
// review, but never writes them into the operator's channel model list.
func TestUpstreamAutoSyncRespectsManualModelSelection(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	previousOptions := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previousOptions })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"manual-a"},{"id":"upstream-x"},{"id":"upstream-y"}]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "secret-key", "/v1/models", nil)
	channel.Name = "manual selection boundary"
	channel.Models = "manual-a,stale-model"
	settings := channel.GetOtherSettings()
	settings.UpstreamModelUpdateCheckEnabled = true
	settings.UpstreamModelUpdateAutoSyncEnabled = false
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(channel).Error)
	rawSchedule, err := common.Marshal(service.ChannelPricingScheduleSetting{
		Channels: map[string]service.ChannelPricingSchedule{
			fmt.Sprintf("%d", channel.Id): {
				Enabled: true, ApplyOnSync: true,
				Basis: service.BatchPricingBasisOfficial,
				Mode:  service.BatchPricingModeMultiply, Value: 0.6,
				ModelListMode: service.ChannelModelListModeManual,
			},
		},
	})
	require.NoError(t, err)
	common.OptionMap = map[string]string{service.ChannelPricingScheduleKey: string(rawSchedule)}

	modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdates(channel, &settings, true, true)
	require.NoError(t, err)
	assert.True(t, modelsChanged, "a selected model absent from the authoritative catalogue must be removed")
	assert.Zero(t, autoAdded, "manual mode must never auto-add newly discovered models")
	assert.ElementsMatch(t, []string{"upstream-x", "upstream-y"},
		settings.UpstreamModelUpdateLastDetectedModels,
		"new upstream models remain staged for explicit review")

	reloaded, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	assert.Equal(t, "manual-a", reloaded.Models, "only the vanished selected model is removed")
}

// TestMirrorUpstreamModelListModeAppliesDetectedChanges locks the explicit
// opt-in added to the Automatic updates panel. Once an operator chooses
// "mirror upstream", scheduled updates may add and remove models; the default
// manual mode above must still stage them for human approval.
func TestMirrorUpstreamModelListModeAppliesDetectedChanges(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	previousOptions := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previousOptions })
	common.OptionMap = map[string]string{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"manual-a"},{"id":"upstream-x"}]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "secret-key", "/v1/models", nil)
	channel.Name = "mirror upstream model list"
	channel.Models = "manual-a,stale-model"
	settings := channel.GetOtherSettings()
	settings.UpstreamModelUpdateCheckEnabled = true
	settings.UpstreamModelUpdateAutoSyncEnabled = true
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(channel).Error)
	// Seed the schedule through the option map: this controller test fixture
	// intentionally has no options table, and schedule persistence is covered
	// by the service-layer test.
	rawSchedule, err := common.Marshal(service.ChannelPricingScheduleSetting{
		Channels: map[string]service.ChannelPricingSchedule{
			fmt.Sprintf("%d", channel.Id): {
				Enabled: true, ApplyOnSync: true,
				Basis: service.BatchPricingBasisOfficial,
				Mode:  service.BatchPricingModeMultiply, Value: 0.6,
				ModelListMode: service.ChannelModelListModeUpstream,
			},
		},
	})
	require.NoError(t, err)
	common.OptionMap = map[string]string{service.ChannelPricingScheduleKey: string(rawSchedule)}

	modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdates(channel, &settings, true, true)
	require.NoError(t, err)
	assert.True(t, modelsChanged, "explicit upstream mode must apply model changes")
	assert.Equal(t, 1, autoAdded)
	assert.Empty(t, settings.UpstreamModelUpdateLastDetectedModels, "applied models must not stay staged")

	reloaded, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"manual-a", "upstream-x"}, reloaded.GetModels())
}

// TestPricingScheduleOwnedChannelIgnoresLegacyAutoSyncSwitch locks the panel
// boundary. A channel carrying an explicit pricing-schedule entry is owned by
// the system-settings channel panel, whose sync strategy is the single
// authority there; the legacy "Auto Sync Upstream Models" switch that only the
// /channels panel renders must not silently veto it.
func TestPricingScheduleOwnedChannelIgnoresLegacyAutoSyncSwitch(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	previousOptions := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previousOptions })
	common.OptionMap = map[string]string{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"manual-a"},{"id":"upstream-x"}]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "secret-key", "/v1/models", nil)
	channel.Name = "schedule owned ignores legacy switch"
	channel.Models = "manual-a,stale-model"
	settings := channel.GetOtherSettings()
	settings.UpstreamModelUpdateCheckEnabled = true
	settings.UpstreamModelUpdateAutoSyncEnabled = false
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(channel).Error)

	rawSchedule, err := common.Marshal(service.ChannelPricingScheduleSetting{
		Channels: map[string]service.ChannelPricingSchedule{
			fmt.Sprintf("%d", channel.Id): {
				Enabled: true, ApplyOnSync: true,
				Basis: service.BatchPricingBasisOfficial,
				Mode:  service.BatchPricingModeMultiply, Value: 0.6,
				ModelListMode: service.ChannelModelListModeUpstream,
			},
		},
	})
	require.NoError(t, err)
	common.OptionMap = map[string]string{service.ChannelPricingScheduleKey: string(rawSchedule)}

	modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdates(channel, &settings, true, true)
	require.NoError(t, err)
	assert.True(t, modelsChanged, "the schedule-owned panel still applies its sync strategy")
	assert.Equal(t, 1, autoAdded,
		"the legacy switch must not veto a channel the pricing schedule owns")
	assert.Empty(t, settings.UpstreamModelUpdateLastDetectedModels,
		"applied models must not stay staged")

	reloaded, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"manual-a", "upstream-x"}, reloaded.GetModels())
}

// TestChannelsPanelAutoSyncOffKeepsAdditionsStaged locks the other side of the
// boundary. Channels edited in the /channels panel never write a pricing
// schedule entry, so their own opt-ins stay authoritative: with detection on
// and "Auto Sync Upstream Models" off, a scheduled run records what it saw but
// changes nothing, exactly as before the two panels were split.
func TestChannelsPanelAutoSyncOffKeepsAdditionsStaged(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	previousOptions := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previousOptions })
	common.OptionMap = map[string]string{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"manual-a"},{"id":"upstream-x"}]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "secret-key", "/v1/models", nil)
	channel.Name = "channels panel auto sync off"
	channel.Models = "manual-a,stale-model"
	settings := channel.GetOtherSettings()
	settings.UpstreamModelUpdateCheckEnabled = true
	settings.UpstreamModelUpdateAutoSyncEnabled = false
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(channel).Error)

	modelsChanged, autoAdded, err := checkAndPersistChannelUpstreamModelUpdates(channel, &settings, true, true)
	require.NoError(t, err)
	assert.False(t, modelsChanged,
		"without a schedule entry the panel only detects, it never rewrites the list")
	assert.Zero(t, autoAdded, "auto-sync off must not add newly discovered models")
	assert.ElementsMatch(t, []string{"upstream-x"},
		settings.UpstreamModelUpdateLastDetectedModels,
		"detected additions stay staged for explicit approval")

	reloaded, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	assert.Equal(t, "manual-a,stale-model", reloaded.Models,
		"neither additions nor removals may be applied without an enabled schedule")
}

// TestUserInitiatedApplyStillExpandsSelection guards the allowed path: only an
// explicit operator approval of detected models may change the model list.
func TestUserInitiatedApplyStillExpandsSelection(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"manual-a"},{"id":"upstream-x"}]}`))
	}))
	defer server.Close()

	channel := newAdvancedCustomModelListChannel(server.URL, "secret-key", "/v1/models", nil)
	channel.Name = "operator approved expansion"
	channel.Models = "manual-a"
	settings := channel.GetOtherSettings()
	settings.UpstreamModelUpdateCheckEnabled = true
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(channel).Error)

	_, _, err := checkAndPersistChannelUpstreamModelUpdates(channel, &settings, true, false)
	require.NoError(t, err)
	require.Contains(t, settings.UpstreamModelUpdateLastDetectedModels, "upstream-x")

	// The detection helper reloads its own channel copy before staging results.
	// A real operator approval is a later request and must load that persisted
	// copy instead of applying against the stale in-memory fixture.
	channel, err = model.GetChannelById(channel.Id, true)
	require.NoError(t, err)

	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	added, _, _, _, changed, err := applyChannelUpstreamModelUpdates(
		channel, []string{"upstream-x"}, nil, nil,
	)
	require.NoError(t, err)
	assert.True(t, changed)
	assert.Equal(t, []string{"upstream-x"}, added)
	reloaded, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	assert.Equal(t, "manual-a,upstream-x", reloaded.Models)
}

// A scoped channel may not activate a newly discovered model merely because
// the operator approved the model-list change. Its channel-specific sale price
// must already be billable; otherwise the model remains pending and unsold.
func TestScopedChannelModelApplyRequiresBillableChannelPrice(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.ChannelModelPricing{}))

	channel := newAdvancedCustomModelListChannel("https://api.example.com", "secret-key", "/v1/models", nil)
	channel.Name = "scoped model price gate"
	channel.Models = "manual-a"
	settings := channel.GetOtherSettings()
	settings.PricingMode = dto.ChannelPricingModeScopedActive
	settings.UpstreamModelUpdateLastDetectedModels = []string{"upstream-x"}
	channel.SetOtherSettings(settings)
	require.NoError(t, db.Create(channel).Error)

	added, removed, remaining, remainingRemoved, changed, err := applyChannelUpstreamModelUpdates(
		channel, []string{"upstream-x"}, nil, nil,
	)
	require.NoError(t, err)
	assert.Empty(t, added, "an unpriced model must not be activated")
	assert.Empty(t, removed)
	assert.Equal(t, []string{"upstream-x"}, remaining,
		"the model remains pending until a channel-scoped billable price exists")
	assert.Empty(t, remainingRemoved)
	assert.False(t, changed)

	reloaded, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	assert.Equal(t, "manual-a", reloaded.Models)
}
