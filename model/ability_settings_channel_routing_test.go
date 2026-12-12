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
along with this program. If not, see <https://www.gnu.org/>.

For commercial licensing, please contact support@uter.ai
*/
package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/dto"
)

func seedRoutingSettingsChannel(t *testing.T, id int, name, groups, models string, status int) {
	t.Helper()
	require.NoError(t, DB.Exec(
		`INSERT INTO channel_settings (id, type, key, name, status, "group", models) VALUES (?,?,?,?,?,?,?)`,
		id, constant.ChannelTypeUterRoute, "routing-test-key", name, status, groups, models,
	).Error)
}

func insertRoutingRelayChannel(t *testing.T, id int, name, groups, models string) {
	t.Helper()
	priority := int64(0)
	weight := uint(1)
	channel := Channel{
		Id: id, Type: constant.ChannelTypeOpenAI, Key: "relay-test-key",
		Name: name, Status: common.ChannelStatusEnabled,
		Group: groups, Models: models, Priority: &priority, Weight: &weight,
	}
	require.NoError(t, channel.Insert())
}

// 根因回归：调试台选了 Uter 渠道后必须真能被选中并发起对话。渠道设置页的
// Uter 渠道没有 abilities 行，直接（无内存缓存）选路与缓存选路都必须把它
// 合成进候选池；同时 relay 选路语义与分组隔离保持不变。
func TestSettingsChannelIsRoutable(t *testing.T) {
	t.Run("无缓存路径选中Uter渠道并按分组过滤", func(t *testing.T) {
		resetPricingSettingsTestTables(t)
		original := common.MemoryCacheEnabled
		common.MemoryCacheEnabled = false
		t.Cleanup(func() { common.MemoryCacheEnabled = original })

		seedRoutingSettingsChannel(t, ChannelSettingIDBase, "优特-Router", "default", "uter-only-model", common.ChannelStatusEnabled)
		seedRoutingSettingsChannel(t, ChannelSettingIDBase+1, "优特-禁用", "default", "disabled-model", common.ChannelStatusManuallyDisabled)
		seedRoutingSettingsChannel(t, ChannelSettingIDBase+2, "优特-内部", "internal", "internal-model", common.ChannelStatusEnabled)

		selected, err := GetChannel("default", "uter-only-model", 0, nil)
		require.NoError(t, err)
		require.NotNil(t, selected, "default 分组下 Uter 模型必须能选中 Uter 渠道")
		assert.Equal(t, ChannelSettingIDBase, selected.Id)
		assert.Equal(t, "优特-Router", selected.Name)

		// 禁用渠道与越权分组都选不中。
		disabled, err := GetChannel("default", "disabled-model", 0, nil)
		require.NoError(t, err)
		assert.Nil(t, disabled)
		otherGroup, err := GetChannel("default", "internal-model", 0, nil)
		require.NoError(t, err)
		assert.Nil(t, otherGroup)
	})

	t.Run("无缓存路径relay渠道语义不变且能共存", func(t *testing.T) {
		resetPricingSettingsTestTables(t)
		original := common.MemoryCacheEnabled
		common.MemoryCacheEnabled = false
		t.Cleanup(func() { common.MemoryCacheEnabled = original })

		insertRoutingRelayChannel(t, 61, "Relay-One", "default", "relay-model")
		seedRoutingSettingsChannel(t, ChannelSettingIDBase, "优特-Router", "default", "uter-model", common.ChannelStatusEnabled)

		relay, err := GetChannel("default", "relay-model", 0, nil)
		require.NoError(t, err)
		require.NotNil(t, relay)
		assert.Equal(t, 61, relay.Id)

		uter, err := GetChannel("default", "uter-model", 0, nil)
		require.NoError(t, err)
		require.NotNil(t, uter)
		assert.Equal(t, ChannelSettingIDBase, uter.Id)
	})

	t.Run("缓存路径选中Uter渠道", func(t *testing.T) {
		resetPricingSettingsTestTables(t)
		original := common.MemoryCacheEnabled
		common.MemoryCacheEnabled = true
		t.Cleanup(func() { common.MemoryCacheEnabled = original; InitChannelCache() })

		seedRoutingSettingsChannel(t, ChannelSettingIDBase, "优特-Router", "default", "cached-uter-model", common.ChannelStatusEnabled)
		InitChannelCache()

		selected, err := GetRandomSatisfiedChannel("default", "cached-uter-model", 0, nil)
		require.NoError(t, err)
		require.NotNil(t, selected, "缓存选路也必须能选中 Uter 渠道")
		assert.Equal(t, ChannelSettingIDBase, selected.Id)

		// 选中后按 id 取详情必须成功（调试台真正发请求时的路径）。
		loaded, err := CacheGetChannel(selected.Id)
		require.NoError(t, err)
		require.NotNil(t, loaded)
		assert.Equal(t, "优特-Router", loaded.Name)
	})

	t.Run("调试台path过滤器不误伤Uter渠道", func(t *testing.T) {
		resetPricingSettingsTestTables(t)
		original := common.MemoryCacheEnabled
		common.MemoryCacheEnabled = false
		t.Cleanup(func() { common.MemoryCacheEnabled = original })

		seedRoutingSettingsChannel(t, ChannelSettingIDBase, "优特-Router", "default", "uter-chat-model", common.ChannelStatusEnabled)
		filters := []dto.ChannelFilter{{Kind: dto.FilterRequestPath, RequestPath: "/pg/chat/completions"}}

		selected, err := GetChannel("default", "uter-chat-model", 0, filters)
		require.NoError(t, err)
		require.NotNil(t, selected, "调试台路径过滤不得把 Uter 渠道判成不支持")
		assert.Equal(t, ChannelSettingIDBase, selected.Id)
	})
}
