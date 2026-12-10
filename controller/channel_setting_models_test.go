/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS for a particular purpose. See the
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
	"github.com/stretchr/testify/require"
)

// Root-cause regression: GetChannelSettingModels used to wrap its payload as
// gin.H{"data": []string{}} inside common.ApiSuccess, which already adds a
// `data` envelope. The response became {"data":{"data":[]}}, so the create
// channel drawer crashed on render with "?.data?.map is not a function".
func TestGetChannelSettingModelsReturnsBareArray(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/channel-setting/models", GetChannelSettingModels)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/channel-setting/models", nil)
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	var body struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
	}
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
	require.True(t, body.Success)
	require.NotEmpty(t, body.Data)
	require.Equal(t, byte('['), body.Data[0], "data must be a JSON array, got %s", string(body.Data))
	var models []map[string]any
	require.NoError(t, json.Unmarshal(body.Data, &models))
	require.Empty(t, models)
}
