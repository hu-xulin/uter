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
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// UpdateChannelSettingBalance queries the balance of one channel_settings row.
// This page owns its own table, so the row is read from channel_settings and
// never through CacheGetChannel, which resolves ids in the relay channels
// table (where an isolated settings id does not exist).
func UpdateChannelSettingBalance(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid channel id")
		return
	}
	channel, err := model.GetChannelSettingAsChannel(id, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if channel.ChannelInfo.IsMultiKey {
		common.ApiErrorT(c, "Multi-key channels do not support balance queries")
		return
	}
	result, err := updateChannelBalance(channel)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	response := gin.H{"success": true, "message": ""}
	if result.RawResponse == "" {
		response["balance"] = result.Balance
		response["balance_detail"] = result.Detail
	} else {
		response["raw_response"] = result.RawResponse
	}
	c.JSON(http.StatusOK, response)
}

// UpdateAllChannelSettingBalances refreshes every enabled row on this page.
// It answers the same shape the Channel Settings UI already reads from the
// relay endpoint; the two tables stay independent, so it never touches the
// relay channels table.
func UpdateAllChannelSettingBalances(c *gin.Context) {
	var ids []int
	if err := model.DB.Model(&model.ChannelSetting{}).
		Where("status = ?", common.ChannelStatusEnabled).
		Pluck("id", &ids).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	for _, id := range ids {
		channel, err := model.GetChannelSettingAsChannel(id, true)
		if err != nil || channel.ChannelInfo.IsMultiKey {
			continue
		}
		_, _ = updateChannelBalance(channel)
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}
