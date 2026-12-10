/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package controller

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// The Channel Settings pricing handlers must resolve their id against
// channel_settings only. Reading the relay table would either fail with
// "Channel not found" for every settings channel or, once the two id sequences
// meet, return another channel's rule.
func TestChannelSettingBatchPricingConfigStaysOnSettingsTable(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.ChannelSetting{}))

	relay := &model.Channel{
		Name: "relay-channel", Key: "relay-key", Models: "manual-a",
		OtherSettings: `{"batch_pricing_config":{"basis":"official","mode":"multiply","value":"0.5"}}`,
	}
	require.NoError(t, db.Create(relay).Error)

	settingsRow := model.NewChannelSetting()
	settingsRow.Name = "settings-channel"
	settingsRow.Key = "settings-key"
	settingsRow.Type = 1
	settingsRow.OtherSettings = `{"batch_pricing_config":{"basis":"official","mode":"multiply","value":"0.7"}}`
	require.NoError(t, model.CreateChannelSetting(settingsRow))
	require.Greater(t, settingsRow.Id, relay.Id)

	router := gin.New()
	router.GET("/cs/:id/model_pricing/batch_config", GetChannelSettingBatchPricingConfig)

	// A relay id is not a settings channel, so the handler must refuse it
	// instead of leaking that channel's rule.
	relayResp := httptest.NewRecorder()
	router.ServeHTTP(relayResp, httptest.NewRequest(
		http.MethodGet, fmt.Sprintf("/cs/%d/model_pricing/batch_config", relay.Id), nil))
	assert.NotContains(t, relayResp.Body.String(), "0.5",
		"the settings handler must never expose a relay channel's rule")

	// The settings channel returns its own rule.
	settingsResp := httptest.NewRecorder()
	router.ServeHTTP(settingsResp, httptest.NewRequest(
		http.MethodGet, fmt.Sprintf("/cs/%d/model_pricing/batch_config", settingsRow.Id), nil))
	assert.Contains(t, settingsResp.Body.String(), "0.7")
}

// Saving from the settings page must write channel_settings only: the relay row
// that happens to share nothing but a name must stay untouched.
func TestSaveChannelSettingBatchPricingConfigWritesSettingsTableOnly(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.ChannelSetting{}))

	relay := &model.Channel{
		Name: "relay-channel", Key: "relay-key", Models: "manual-a",
		OtherSettings: `{"batch_pricing_config":{"basis":"official","mode":"multiply","value":"0.5"}}`,
	}
	require.NoError(t, db.Create(relay).Error)

	settingsRow := model.NewChannelSetting()
	settingsRow.Name = "settings-channel"
	settingsRow.Key = "settings-key"
	settingsRow.Type = 1
	settingsRow.OtherSettings = `{}`
	require.NoError(t, model.CreateChannelSetting(settingsRow))

	router := gin.New()
	router.PUT("/cs/:id/model_pricing/batch_config", SaveChannelSettingBatchPricingConfig)

	body := []byte(`{"basis":"official","base_price_kind":"UTER_OFFICIAL_PRICE","mode":"multiply","value":"0.7"}`)
	req := httptest.NewRequest(
		http.MethodPut, fmt.Sprintf("/cs/%d/model_pricing/batch_config", settingsRow.Id), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	require.Equal(t, http.StatusOK, resp.Code)

	stored, err := model.GetChannelSettingById(settingsRow.Id, true)
	require.NoError(t, err)
	assert.Contains(t, stored.OtherSettings, "0.7",
		"the rule must be persisted on the settings row")

	reloadedRelay, err := model.GetChannelById(relay.Id, true)
	require.NoError(t, err)
	assert.Contains(t, reloadedRelay.OtherSettings, "0.5",
		"the relay channel's rule must stay untouched")
	assert.NotContains(t, reloadedRelay.OtherSettings, "0.7")
}

// Applying detected models from the Channel Settings page must rewrite
// channel_settings.models. The shared relay helper would instead write the
// channels row, which is a different channel once the id sequences meet.
func TestApplyChannelSettingModelUpdatesWritesSettingsTableOnly(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.ChannelSetting{}))

	relay := &model.Channel{Name: "relay", Key: "relay-key", Models: "manual-a"}
	require.NoError(t, db.Create(relay).Error)

	settingsRow := model.NewChannelSetting()
	settingsRow.Name = "settings"
	settingsRow.Key = "settings-key"
	settingsRow.Type = 1
	settingsRow.Models = "manual-a"
	require.NoError(t, model.CreateChannelSetting(settingsRow))

	channel := settingsRow.AsChannel()
	s := channel.GetOtherSettings()
	s.UpstreamModelUpdateLastDetectedModels = []string{"upstream-x"}
	channel.SetOtherSettings(s)

	added, _, _, _, changed, err := applyChannelSettingUpstreamModelUpdates(
		channel, []string{"upstream-x"}, nil, nil,
	)
	require.NoError(t, err)
	assert.True(t, changed)
	assert.Equal(t, []string{"upstream-x"}, added)

	stored, err := model.GetChannelSettingById(settingsRow.Id, true)
	require.NoError(t, err)
	assert.Contains(t, stored.Models, "upstream-x",
		"the settings row receives the applied model")

	relayAfter, err := model.GetChannelById(relay.Id, true)
	require.NoError(t, err)
	assert.Equal(t, "manual-a", relayAfter.Models,
		"the relay channel must keep its own model list")
}
