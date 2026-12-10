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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/constant"
)

// The Channel Settings catalogue moved to the branded 1001-1005 block together
// with constant/channel.go. Keeping the retired 64-68 ids would reject every
// generic create/update from this page.
func TestChannelSettingTypesUseBrandedBlock(t *testing.T) {
	branded := []int{
		constant.ChannelTypeUterAPI,
		constant.ChannelTypeUterRoute,
		constant.ChannelTypeUterClaude,
		constant.ChannelTypeUterGPT,
		constant.ChannelTypeUterBailian,
	}
	for _, channelType := range branded {
		require.True(t, allowedChannelSettingTypes[channelType], "type %d must be available in Channel Settings", channelType)
	}
	for _, retired := range []int{64, 65, 66, 67, 68} {
		require.False(t, allowedChannelSettingTypes[retired], "retired type %d must not be accepted", retired)
	}
}

// Guard the isolated create endpoint: it must reject an unsupported branded
// type before touching the database, instead of silently creating a channel
// with the wrong provider identity.
func TestCreateUterAPIChannelSettingsRejectsUnsupportedType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/channel-setting/uterapi", CreateUterAPIChannelSettings)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/channel-setting/uterapi",
		strings.NewReader(`{"type":9999,"slots":[{"name":"bad","group":"default","keys":["sk-test"]}]}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.Contains(t, response.Body.String(), "unsupported Uter-API channel type")
}
