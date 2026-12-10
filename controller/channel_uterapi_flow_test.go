/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT WARRANTY OF ANY KIND, either expressed or implied, including
but not limited to the warranties of merchantability, fitness for a
particular purpose and noninfringement. In no event shall the authors or
copyright holders be liable for any claim, damages or other liability,
whether in an action of contract, tort or otherwise, arising from, out of
or in connection with the software or the use or other dealings in the
software.

For commercial licensing, please contact support@uter.ai
*/
package controller

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
)

// TestAddChannelUterAPIServerFillsManagedCredentials covers the generic
// POST /api/channel path for a type-64 channel: when the form leaves Base URL
// and Key empty, the server must inject the managed subscription credentials so
// validateChannel's New API base-URL rule is satisfied and the channel persists.
func TestAddChannelUterAPIServerFillsManagedCredentials(t *testing.T) {
	setupUterAPIRecipeDB(t)
	setChannelProviderOptionsForTest(t, map[string]string{
		service.ChannelProviderSubscriptionAPIURLOption: "https://uter.api.example/v1",
		service.ChannelProviderSubscriptionAPIKeyOption: "saved-subscription-key",
	})

	recorder := postAddChannel(t, 1, common.RoleRootUser, `{
		"mode": "single",
		"channel": {
			"name": "Uter-API via generic add",
			"type": 1001,
			"models": "model-a,model-b",
			"group": "default"
		}
	}`)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Contains(t, recorder.Body.String(), `"success":true`)

	all, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	var created *model.Channel
	for _, channel := range all {
		if channel.Name == "Uter-API via generic add" {
			created = channel
			break
		}
	}
	require.NotNil(t, created, "type-64 channel must be persisted via generic add")
	assert.Equal(t, constant.ChannelTypeUterAPI, created.Type)
	require.NotNil(t, created.BaseURL)
	assert.Equal(t, "https://uter.api.example/v1", *created.BaseURL)
	assert.Equal(t, "saved-subscription-key", created.Key)
	assert.Equal(t, 0, created.Status, "generic type-64 create must start disabled until prices are verified")
	assert.Equal(
		t, dto.ChannelPricingModeScopedPending, created.GetOtherSettings().PricingMode,
		"generic type-64 create must not fall back to global pricing",
	)
}

// TestAddChannelUterAPIUsesSlotBillingGroupNotDownstreamGroup pins the
// authorization-3 fix end to end: a generic type-64 create whose key comes from
// a System Settings credential slot must record the SLOT's upstream billing
// group, not the form's downstream user group. The dedicated wizard already
// distinguishes the two; this closes the generic path.
func TestAddChannelUterAPIUsesSlotBillingGroupNotDownstreamGroup(t *testing.T) {
	setupUterAPIRecipeDB(t)
	server := newUterAPISlotServer(t)
	setChannelProviderOptionsForTest(t, map[string]string{
		service.ChannelProviderSubscriptionAPIURLOption:                                            server.URL,
		service.ChannelProviderCredentialSlotsOptionKey(service.ChannelProviderSubscriptionPrefix): `[{"id":"slot-claude","group":"Claude-稳定","mode":"single"}]`,
		"channel_provider.subscription.slot_slot-claude_api_key":                                   "claude-key-1234",
	})

	// The form's downstream group is "default"; the slot's upstream billing
	// group is "Claude-稳定". They must not be conflated.
	recorder := postAddChannel(t, 1, common.RoleRootUser, `{
		"mode": "single",
		"channel": {
			"name": "Uter-API generic slot group",
			"type": 1001,
			"models": "claude-a",
			"group": "default"
		}
	}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Contains(t, recorder.Body.String(), `"success":true`)

	var createdID int
	all, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	for _, channel := range all {
		if channel.Name == "Uter-API generic slot group" {
			createdID = channel.Id
			break
		}
	}
	require.Positive(t, createdID, "type-64 channel must be persisted")

	waitForControllerBackgroundTasks(t)
	assert.Equal(t, "Claude-稳定", service.GetGenericUpstreamBillingGroup(createdID),
		"recorded upstream billing group must come from the slot, not the downstream form group")
}

// TestAddChannelUterAPIWithoutConfiguredBaseURLFails covers the failure branch:
// a type-64 channel cannot be created when neither the form nor system settings
// provide an upstream API address. No channel may be persisted.
func TestAddChannelUterAPIWithoutConfiguredBaseURLFails(t *testing.T) {
	setupUterAPIRecipeDB(t)
	setChannelProviderOptionsForTest(t, map[string]string{
		service.ChannelProviderSubscriptionAPIURLOption: "",
		service.ChannelProviderSubscriptionAPIKeyOption: "saved-subscription-key",
	})
	previousOption := common.OptionMap[service.UterAPIUpstreamURLOption]
	delete(common.OptionMap, service.UterAPIUpstreamURLOption)
	t.Cleanup(func() {
		if previousOption != "" {
			common.OptionMap[service.UterAPIUpstreamURLOption] = previousOption
		}
	})

	recorder := postAddChannel(t, 1, common.RoleRootUser, `{
		"mode": "single",
		"channel": {
			"name": "Uter-API missing base URL",
			"type": 1001,
			"models": "model-a",
			"group": "default"
		}
	}`)

	assert.Contains(t, recorder.Body.String(), `"success":false`)
	all, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	for _, channel := range all {
		assert.NotEqual(t, "Uter-API missing base URL", channel.Name,
			"no channel may be persisted when the upstream URL is missing")
	}
}

// TestCreateUterAPIChannelsRejectsUnconfiguredUpstream covers the dedicated
// creation endpoint's explicit guard: with no upstream URL configured it must
// return the dedicated error and create nothing.
func TestCreateUterAPIChannelsRejectsUnconfiguredUpstream(t *testing.T) {
	setupUterAPIRecipeDB(t)
	previousTest := uterapiBaseURLForTest
	uterapiBaseURLForTest = ""
	t.Cleanup(func() { uterapiBaseURLForTest = previousTest })
	setChannelProviderOptionsForTest(t, map[string]string{
		service.ChannelProviderSubscriptionAPIURLOption: "",
		service.ChannelProviderSubscriptionAPIKeyOption: "saved-key",
	})
	previousOption := common.OptionMap[service.UterAPIUpstreamURLOption]
	delete(common.OptionMap, service.UterAPIUpstreamURLOption)
	t.Cleanup(func() {
		if previousOption != "" {
			common.OptionMap[service.UterAPIUpstreamURLOption] = previousOption
		}
	})

	recorder := runUterAPICreate(t, `{"slots":[{"group":"Claude-max","keys":["claude-key"]}],"group":"default"}`)

	assert.Contains(t, recorder.Body.String(), `"success":false`)
	assert.Contains(t, recorder.Body.String(), "not configured")
	all, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	assert.Empty(t, all, "no channel may be created when upstream is unconfigured")
}

// A multi-key slot can still create one channel from its healthy subset. The
// response must expose the dropped key count instead of silently reporting a
// fully healthy channel with reduced failover capacity.
func TestCreateUterAPIChannelsReportsPartiallyUsableKeys(t *testing.T) {
	setupUterAPIRecipeDB(t)
	newUterAPISlotServer(t)

	recorder := runUterAPICreate(t, `{
		"slots":[{"name":"mixed","group":"Claude-max","keys":["claude-key","bad-key"]}],
		"group":"default",
		"models":"claude-a"
	}`)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Contains(t, recorder.Body.String(), `"success":true`)
	assert.Contains(t, recorder.Body.String(), `"keys_total":2`)
	assert.Contains(t, recorder.Body.String(), `"keys_usable":1`)
	assert.Contains(t, recorder.Body.String(), `"key_warning"`)
}

// TestUpdateChannelUterAPIPreservesManagedFields covers the full edit path of a
// type-64 channel: a PUT that changes the name and models must preserve the
// stored Base URL and must not be blocked by the New API base-URL rule even
// though the request body omits base_url.
func TestUpdateChannelUterAPIPreservesManagedFields(t *testing.T) {
	setupUterAPIRecipeDB(t)
	baseURL := "https://uter.api.example/v1"
	channel := &model.Channel{
		Name:    "Uter-API to edit",
		Type:    constant.ChannelTypeUterAPI,
		BaseURL: &baseURL,
		Key:     "claude-key",
		Models:  "model-a,model-b",
		Group:   "default",
		Status:  common.ChannelStatusEnabled,
	}
	require.NoError(t, model.DB.Create(channel).Error)

	// The drawer always sends base_url on edit (transformFormDataToUpdatePayload),
	// prefilled from the stored channel. Mirror that contract here.
	recorder := putUpdateChannel(t, 1, common.RoleRootUser, `{
		"id": `+strconv.Itoa(channel.Id)+`,
		"name": "Uter-API renamed",
		"type": 1001,
		"base_url": "`+baseURL+`",
		"models": "model-a",
		"group": "default"
	}`)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	updated, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "Uter-API renamed", updated.Name)
	assert.Equal(t, "model-a", updated.Models)
	require.NotNil(t, updated.BaseURL)
	assert.Equal(t, baseURL, *updated.BaseURL, "edit must not erase the stored managed Base URL")
	assert.Equal(t, "claude-key", updated.Key, "edit must preserve the stored key when none is supplied")
}

// A real key change invalidates the price rows authorized by the old key. The
// edit must park the channel in the pending, disabled state until the async
// re-verification proves the new key still prices every served model.
func TestUpdateChannelUterAPIKeyChangeWaitsForRepricing(t *testing.T) {
	setupUterAPIRecipeDB(t)
	baseURL := "https://uter.api.example/v1"
	channel := &model.Channel{
		Name:    "Uter-API rekey",
		Type:    constant.ChannelTypeUterAPI,
		BaseURL: &baseURL,
		Key:     "claude-key",
		Models:  "claude-a",
		Group:   "default",
		Status:  common.ChannelStatusEnabled,
	}
	settings := dto.ChannelOtherSettings{PricingMode: dto.ChannelPricingModeScopedActive}
	channel.SetOtherSettings(settings)
	require.NoError(t, model.DB.Create(channel).Error)

	recorder := putUpdateChannel(t, 1, common.RoleRootUser, `{
		"id": `+strconv.Itoa(channel.Id)+`,
		"name": "Uter-API rekey",
		"type": 1001,
		"base_url": "`+baseURL+`",
		"key": "replacement-key",
		"models": "claude-a",
		"group": "default"
	}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	updated, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, 0, updated.Status, "rekeyed channel must stay disabled until prices are re-verified")
	assert.Equal(t, dto.ChannelPricingModeScopedPending, updated.GetOtherSettings().PricingMode)
	assert.Equal(t, "replacement-key", updated.Key)
}

func TestChannelKeyCredentialChangedIgnoresMaskedResubmission(t *testing.T) {
	masked := common.MaskSecretValue("claude-key")
	assert.False(t, channelKeyCredentialChanged(masked, "claude-key"))
	assert.False(t, channelKeyCredentialChanged("old-key\n"+masked, "old-key"))
	assert.True(t, channelKeyCredentialChanged("new-key", "old-key"))
	assert.True(t, channelKeyCredentialChanged(masked+"\nnew-key", "old-key"))
}

// TestUterAPIModelMappingCycleIsRejected covers a negative branch of the
// dedicated creation flow: a cyclic model_mapping must not create a channel.
// The endpoint reports per-slot errors in its results and returns a generic
// top-level message, so the contract asserted here is success:false plus an
// empty channel table.
func TestUterAPIModelMappingCycleIsRejected(t *testing.T) {
	setupUterAPIRecipeDB(t)
	newUterAPISlotServer(t)

	recorder := runUterAPICreate(t, `{
		"slots":[{"group":"Claude-max","keys":["claude-key"]}],
		"group":"default",
		"models":"a",
		"model_mapping":"{\"a\":\"b\",\"b\":\"a\"}"
	}`)

	assert.Contains(t, recorder.Body.String(), `"success":false`)
	all, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	assert.Empty(t, all, "a cyclic model mapping must not create a channel")
}

// 编辑换 key 后会触发异步重新定价。分组倍率非 1 时售价来源被改写为
// "uterapi:/api/pricing#group=<name>"，它必须仍被识别为 AUTO 派生价，并以
// 重新派生（而非清空）的方式验证。否则 Upsert 会清掉 AUTO 售价，使渠道在
// 有效新 key 下永久停在 pending/disabled。
func TestUterAPIEditRepricingKeepsAutoPriceAndRestoresEnabled(t *testing.T) {
	setupUterAPIRecipeDB(t)
	newUterAPISlotServer(t)

	recorder := runUterAPICreate(t, `{"slots":[{"name":"reprice-claude","group":"Claude-max","keys":["claude-key"]}],"group":"default"}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Contains(t, recorder.Body.String(), `"created":1`)

	all, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	var ch *model.Channel
	for _, candidate := range all {
		if candidate.Name == "reprice-claude" {
			ch = candidate
			break
		}
	}
	require.NotNil(t, ch)

	created, err := model.GetChannelModelPricingFor(model.ChannelPricingIdentity{ChannelId: ch.Id, ModelName: "claude-a"})
	require.NoError(t, err)
	require.NotEmpty(t, created.InternalPricing)
	assert.Equal(t, model.ChannelPricingOwnerAuto, created.PricingOwner,
		"分组倍率改写后的 Uter-API 售价仍是自动派生价")

	base := ""
	if ch.BaseURL != nil {
		base = *ch.BaseURL
	}
	body := `{"id":` + strconv.Itoa(ch.Id) + `,"name":"reprice-claude","type":1001,"base_url":"` + base +
		`","key":"claude-key-new","models":"claude-a","group":"default"}`
	updated := putUpdateChannel(t, 1, common.RoleRootUser, body)
	require.Equal(t, http.StatusOK, updated.Code, updated.Body.String())
	waitForControllerBackgroundTasks(t)

	after, err := model.GetChannelById(ch.Id, true)
	require.NoError(t, err)
	assert.Equal(t, common.ChannelStatusEnabled, after.Status, "有效 key 改后应恢复启用")
	assert.Equal(t, dto.ChannelPricingModeScopedActive, after.GetOtherSettings().PricingMode)

	row, err := model.GetChannelModelPricingFor(model.ChannelPricingIdentity{ChannelId: ch.Id, ModelName: "claude-a"})
	require.NoError(t, err)
	assert.NotEmpty(t, row.InternalPricing, "编辑重定价不应清除可计费售价")
	assert.Equal(t, model.ChannelPricingOwnerAuto, row.PricingOwner)
}

// A group change is a pricing identity change even when the channel row itself
// is untouched. The new group must be committed before re-verification starts;
// keeping the old claude-key while moving to Codex Pro must therefore fail
// closed instead of silently reusing the old group's prices. "Nonexistent" is
// deliberately absent from the catalog: under the old group it would pass.
func TestUpdateChannelUterAPIGroupChangeRepricesWithNewGroup(t *testing.T) {
	setupUterAPIRecipeDB(t)
	newUterAPISlotServer(t)

	created := runUterAPICreate(t, `{"slots":[{"name":"group-change","group":"Claude-max","keys":["claude-key"]}],"group":"default","models":"claude-a"}`)
	require.Contains(t, created.Body.String(), `"created":1`)

	all, err := model.GetAllChannels(0, 100, true, true)
	require.NoError(t, err)
	var ch *model.Channel
	for _, candidate := range all {
		if candidate.Name == "group-change" {
			ch = candidate
			break
		}
	}
	require.NotNil(t, ch)
	assert.Equal(t, "Claude-max", service.GetGenericUpstreamBillingGroup(ch.Id))

	base := ""
	if ch.BaseURL != nil {
		base = *ch.BaseURL
	}
	recorder := putUpdateChannel(t, 1, common.RoleRootUser, `{"id":`+strconv.Itoa(ch.Id)+
		`,"name":"group-change","type":1001,"base_url":"`+base+
		`","models":"claude-a","group":"default","upstream_billing_group":"Nonexistent"}`)
	var response struct {
		Success                    bool `json:"success"`
		PricingVerificationPending bool `json:"pricing_verification_pending"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	assert.True(t, response.Success, recorder.Body.String())
	assert.True(t, response.PricingVerificationPending,
		"group-only edit must report that price verification is pending")

	waitForControllerBackgroundTasks(t)
	assert.Equal(t, "Nonexistent", service.GetGenericUpstreamBillingGroup(ch.Id),
		"the new group must be committed before re-verification reads it")

	after, err := model.GetChannelById(ch.Id, true)
	require.NoError(t, err)
	assert.Equal(t, 0, after.Status,
		"old key is not authorized for the new group; channel must stay disabled")
	assert.Equal(t, dto.ChannelPricingModeScopedPending, after.GetOtherSettings().PricingMode)
}

// Editing a channel-scoped channel to serve an unpriced model must fail the
// same billable-price gate used by draft publishing, and must park the channel
// instead of returning success with a model the relay cannot bill.
func TestUpdateChannelModelAdditionRequiresBillablePrice(t *testing.T) {
	setupUterAPIRecipeDB(t)
	baseURL := "https://api.example.com/v1"
	channel := &model.Channel{
		Name:    "scoped edit",
		Type:    constant.ChannelTypeOpenAI,
		BaseURL: &baseURL,
		Key:     "api-key",
		Models:  "priced",
		Group:   "default",
		Status:  common.ChannelStatusEnabled,
	}
	settings := dto.ChannelOtherSettings{PricingMode: dto.ChannelPricingModeScopedActive}
	channel.SetOtherSettings(settings)
	require.NoError(t, model.DB.Create(channel).Error)

	row := billableDraftPricingRow(t, "priced")
	row.ChannelId = channel.Id
	require.NoError(t, model.DB.Create(&row).Error)

	body, err := json.Marshal(map[string]any{
		"id":       channel.Id,
		"name":     "scoped edit",
		"type":     constant.ChannelTypeOpenAI,
		"base_url": baseURL,
		"key":      "api-key",
		"models":   "priced,unpriced",
		"group":    "default",
		"settings": `{"pricing_mode":"CHANNEL_SCOPED_ACTIVE"}`,
	})
	require.NoError(t, err)

	recorder := putUpdateChannel(t, 1, common.RoleRootUser, string(body))
	var response struct {
		Success bool   `json:"success"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	assert.False(t, response.Success, recorder.Body.String())
	assert.Equal(t, "CHANNEL_EDIT_PRICING_NOT_BILLABLE", response.Code)
	assert.Contains(t, response.Message, "unpriced")

	after, err := model.GetChannelById(channel.Id, true)
	require.NoError(t, err)
	assert.Equal(t, 0, after.Status, "a failed pricing edit must fail closed")
	assert.Equal(t, dto.ChannelPricingModeScopedPending, after.GetOtherSettings().PricingMode)
}

// The final editor form resends models and model_mapping on every save. The
// pricing gate must compare persisted identities, not field presence, and must
// treat model order and duplicate whitespace as the same billable name set.
func TestChannelEditPricingIdentityChangedComparesPersistedValues(t *testing.T) {
	mapping := func(value string) *string { return &value }
	tests := []struct {
		name          string
		request       map[string]any
		savedModels   string
		originModels  string
		savedMapping  *string
		originMapping *string
		want          bool
	}{
		{
			name:         "modelsresentunchanged",
			request:      map[string]any{"models": "model-a,model-b"},
			savedModels:  "model-a,model-b",
			originModels: " model-a , model-b ",
		},
		{
			name:         "modelsreorderedwithoutidentitychange",
			request:      map[string]any{"models": "model-b,model-a"},
			savedModels:  "model-b,model-a",
			originModels: "model-a,model-b",
		},
		{
			name:         "modeladded",
			request:      map[string]any{"models": "model-a,model-b"},
			savedModels:  "model-a,model-b",
			originModels: "model-a",
			want:         true,
		},
		{
			name:          "mappingresentunchanged",
			request:       map[string]any{"model_mapping": `{"alias":"upstream"}`},
			savedMapping:  mapping(`{"alias":"upstream"}`),
			originMapping: mapping(`{"alias":"upstream"}`),
		},
		{
			name:          "mappingchanged",
			request:       map[string]any{"model_mapping": `{"alias":"upstream-v2"}`},
			savedMapping:  mapping(`{"alias":"upstream-v2"}`),
			originMapping: mapping(`{"alias":"upstream"}`),
			want:          true,
		},
		{
			name:         "operationalfieldsonly",
			request:      map[string]any{"priority": 5},
			savedModels:  "model-b",
			originModels: "model-a",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			saved := &model.Channel{Models: test.savedModels, ModelMapping: test.savedMapping}
			origin := &model.Channel{Models: test.originModels, ModelMapping: test.originMapping}
			assert.Equal(t, test.want, channelEditPricingIdentityChanged(test.request, saved, origin))
		})
	}
}
