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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
)

// monitorChannelVisibilityResponse is the minimal shape of
// GET /api/upstream-monitor/channels needed to assert which channels are shown.
type monitorChannelVisibilityResponse struct {
	Success bool `json:"success"`
	Data    []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"data"`
}

func insertVisibilityChannel(t *testing.T, name string, status int, draft bool, group string) int {
	t.Helper()
	settings, err := common.Marshal(dto.ChannelOtherSettings{Draft: draft})
	require.NoError(t, err)
	baseURL := "https://channel.example.invalid/v1"
	channel := model.Channel{
		Type:          constant.ChannelTypeOpenAI,
		Name:          name,
		BaseURL:       &baseURL,
		Key:           "sk-visibility-key",
		Models:        "model-a",
		Group:         group,
		Status:        status,
		OtherSettings: string(settings),
	}
	require.NoError(t, channel.Insert())
	// Channel.Status has gorm:"default:1", so a zero value is replaced on insert.
	// Force the intended status afterwards to mirror real draft disablement.
	require.NoError(t,
		model.DB.Model(&model.Channel{}).Where("id = ?", channel.Id).Update("status", status).Error)
	return channel.Id
}

// TestGetUpstreamMonitorChannelsHidesDraftsAndInternal verifies that the single
// channel-picker endpoint backing both the billing-probe token card and the
// monitor task form never exposes unpublished drafts or internal channels.
// Root cause guarded: previously GetAllChannels was returned unfiltered, so
// drafts/internal channels attracted probe tokens and paid probes.
func TestGetUpstreamMonitorChannelsHidesDraftsAndInternal(t *testing.T) {
	setupModelListControllerTestDB(t)

	publishedID := insertVisibilityChannel(t, "published-normal", common.ChannelStatusEnabled, false, "default")
	draftID := insertVisibilityChannel(t, "unpublished-draft", 0, true, "default")
	// Stale draft flag on a live (status=1) channel must stay visible; the
	// publish path only flips status and can leave settings.draft behind.
	publishedStaleDraftID := insertVisibilityChannel(t, "published-stale-draft", common.ChannelStatusEnabled, true, "default")
	internalID := insertVisibilityChannel(t, "internal-channel", common.ChannelStatusEnabled, false, "internal")
	internalMixedCaseID := insertVisibilityChannel(t, "internal-mixed-case", common.ChannelStatusEnabled, false, " Default, INTERNAL ")

	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/upstream-monitor/channels", nil)

	GetUpstreamMonitorChannels(context)

	require.Equal(t, http.StatusOK, response.Code)
	var body monitorChannelVisibilityResponse
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
	require.True(t, body.Success)

	got := make(map[int]bool, len(body.Data))
	for _, item := range body.Data {
		got[item.ID] = true
	}
	assert.True(t, got[publishedID], "a published normal channel must be listed")
	assert.True(t, got[publishedStaleDraftID], "a live channel with a stale draft flag must stay listed")
	assert.False(t, got[draftID], "an unpublished draft must be hidden")
	assert.False(t, got[internalID], "an internal channel must be hidden")
	assert.False(t, got[internalMixedCaseID], "an internal group (mixed case / comma list) must be hidden")
	assert.Len(t, body.Data, 2, "exactly the two probe-eligible channels are listed")
}
