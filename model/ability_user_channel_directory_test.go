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
)

// 根因回归：调试台的渠道/模型下拉此前只联表 channels + abilities，渠道设置页
// 创建的 Uter 渠道（id >= ChannelSettingIDBase、无 abilities 行）永远看不到。
// 逐状态 / 分组 / 值形态矩阵锁定用户可见目录同时覆盖两张渠道表，且不越权。
func TestUserChannelDirectoryIncludesSettingsChannels(t *testing.T) {
	resetPricingSettingsTestTables(t)

	// relay 渠道：default 分组一个，internal 分组一个。
	require.NoError(t, DB.Exec(
		`INSERT INTO channels (id, type, key, name, status, "group", models) VALUES (?,?,?,?,?,?,?)`,
		31, constant.ChannelTypeOpenAI, "relay-key", "Relay-Default", common.ChannelStatusEnabled, "default", "relay-model-a",
	).Error)
	require.NoError(t, DB.Exec(
		`INSERT INTO channels (id, type, key, name, status, "group", models) VALUES (?,?,?,?,?,?,?)`,
		32, constant.ChannelTypeOpenAI, "relay-key-2", "Relay-Internal", common.ChannelStatusEnabled, "internal", "relay-secret-model",
	).Error)
	require.NoError(t, DB.Exec(
		`INSERT INTO abilities ("group", model, channel_id, enabled) VALUES (?,?,?,?)`,
		"default", "relay-model-a", 31, true,
	).Error)
	require.NoError(t, DB.Exec(
		`INSERT INTO abilities ("group", model, channel_id, enabled) VALUES (?,?,?,?)`,
		"internal", "relay-secret-model", 32, true,
	).Error)

	// Uter 渠道：default 分组，两个模型；另有禁用 / 他分组 / 空名 / 空模型边界行。
	require.NoError(t, DB.Exec(
		`INSERT INTO channel_settings (id, type, key, name, status, "group", models) VALUES (?,?,?,?,?,?,?)`,
		ChannelSettingIDBase, constant.ChannelTypeUterRoute, "uter-key", "优特-Router", common.ChannelStatusEnabled, "default", "uter-model-a,uter-model-b",
	).Error)
	require.NoError(t, DB.Exec(
		`INSERT INTO channel_settings (id, type, key, name, status, "group", models) VALUES (?,?,?,?,?,?,?)`,
		ChannelSettingIDBase+1, constant.ChannelTypeUterRoute, "uter-key-2", "优特-禁用", common.ChannelStatusManuallyDisabled, "default", "uter-disabled-model",
	).Error)
	require.NoError(t, DB.Exec(
		`INSERT INTO channel_settings (id, type, key, name, status, "group", models) VALUES (?,?,?,?,?,?,?)`,
		ChannelSettingIDBase+2, constant.ChannelTypeUterRoute, "uter-key-3", "优特-内部", common.ChannelStatusEnabled, "internal", "uter-secret-model",
	).Error)
	require.NoError(t, DB.Exec(
		`INSERT INTO channel_settings (id, type, key, name, status, "group", models) VALUES (?,?,?,?,?,?,?)`,
		ChannelSettingIDBase+3, constant.ChannelTypeUterRoute, "uter-key-4", "  ", common.ChannelStatusEnabled, "default", "uter-nameless-model",
	).Error)
	require.NoError(t, DB.Exec(
		`INSERT INTO channel_settings (id, type, key, name, status, "group", models) VALUES (?,?,?,?,?,?,?)`,
		ChannelSettingIDBase+4, constant.ChannelTypeUterRoute, "uter-key-5", "优特-空模型", common.ChannelStatusEnabled, "default", "",
	).Error)

	t.Run("default 分组同时看到 relay 与 Uter 渠道", func(t *testing.T) {
		names := GetEnabledChannelNamesForGroups([]string{"default"})
		assert.Contains(t, names, "Relay-Default")
		assert.Contains(t, names, "优特-Router")
		// 越权与边界行全部不可见。
		assert.NotContains(t, names, "Relay-Internal")
		assert.NotContains(t, names, "优特-内部")
		assert.NotContains(t, names, "优特-禁用")
		assert.NotContains(t, names, "优特-空模型")
	})

	t.Run("Uter 渠道按展示名过滤出新模型列表", func(t *testing.T) {
		models := GetChannelEnabledModels("优特-Router", []string{"default"})
		assert.Equal(t, []string{"uter-model-a", "uter-model-b"}, models)
	})

	t.Run("relay 渠道模型列表语义不变", func(t *testing.T) {
		models := GetChannelEnabledModels("Relay-Default", []string{"default"})
		assert.Equal(t, []string{"relay-model-a"}, models)
	})

	t.Run("internal 分组只看到 internal 渠道，不串 default", func(t *testing.T) {
		names := GetEnabledChannelNamesForGroups([]string{"internal"})
		assert.Contains(t, names, "Relay-Internal")
		assert.Contains(t, names, "优特-内部")
		assert.NotContains(t, names, "Relay-Default")
		assert.NotContains(t, names, "优特-Router")
	})

	t.Run("空分组与未知渠道 fail-closed 返回空", func(t *testing.T) {
		assert.Empty(t, GetEnabledChannelNamesForGroups(nil))
		assert.Empty(t, GetEnabledChannelNamesForGroups([]string{"  "}))
		assert.Empty(t, GetChannelEnabledModels("不存在的渠道", []string{"default"}))
		assert.Empty(t, GetChannelEnabledModels("", []string{"default"}))
	})

	t.Run("分组名按 trim 后口径匹配", func(t *testing.T) {
		names := GetEnabledChannelNamesForGroups([]string{" ", " default "})
		assert.Contains(t, names, "优特-Router")
		assert.NotContains(t, names, "Relay-Internal")
	})
}
