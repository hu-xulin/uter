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
package service

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

func TestUnhealthyUterAPIKeyStopsParticipatingInRouting(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.Ability{}, &model.Option{}))
	previousDB := model.DB
	previousCache := common.MemoryCacheEnabled
	model.DB = db
	common.MemoryCacheEnabled = false
	t.Cleanup(func() {
		model.DB = previousDB
		common.MemoryCacheEnabled = previousCache
	})

	channel := model.Channel{
		Name:   "uterapi-multikey-health",
		Type:   constant.ChannelTypeUterAPI,
		Key:    "key-one\nkey-two",
		Models: "demo-model",
	}
	channel.ChannelInfo.IsMultiKey = true
	channel.ChannelInfo.MultiKeySize = 2
	channel.ChannelInfo.MultiKeyMode = constant.MultiKeyModePolling
	require.NoError(t, model.BatchInsertChannelsAsDisabled([]model.Channel{channel}))

	var stored model.Channel
	require.NoError(t, db.First(&stored, "name = ?", channel.Name).Error)
	markUterAPIKeyHealth(stored.Id, "key-two", false, "upstream 401", time.Now())

	require.NoError(t, db.First(&stored, "id = ?", stored.Id).Error)
	assert.Equal(t, common.ChannelStatusAutoDisabled, stored.ChannelInfo.MultiKeyStatusList[1],
		"an unhealthy key must be disabled for actual routing, not only in a health report")
	assert.Equal(t, []string{"key-one"}, enabledUterAPIKeys(&stored))
}
