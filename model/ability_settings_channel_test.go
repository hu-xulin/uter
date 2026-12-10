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
package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
)

// resetPricingSettingsTestTables extends the pricing table reset with the
// isolated channel_settings table so each matrix case starts from empty state.
func resetPricingSettingsTestTables(t *testing.T) {
	t.Helper()
	resetPricingEndpointTestTables(t)
	require.NoError(t, DB.AutoMigrate(&ChannelSetting{}))
	require.NoError(t, DB.Exec("DELETE FROM channel_settings").Error)
	t.Cleanup(func() {
		require.NoError(t, DB.Exec("DELETE FROM channel_settings").Error)
	})
}

// settingsChannelCase drives the matrix for one Channel Settings row.
type settingsChannelCase struct {
	name           string
	id             int
	channelType    int
	status         int
	channelName    string
	groups         string
	models         string
	wantModelCount int // number of synthetic abilities expected for this channel
}

// 根因回归：渠道设置页创建的 Uter 渠道（id >= ChannelSettingIDBase、无 abilities
// 行）必须进入定价目录的 ability 视图，否则定价页侧栏没有该渠道、卡片拿不到
// 该渠道价格行。逐个状态/字段形态矩阵锁定虚拟 ability 的展开规则与边界。
func TestPricingAbilitiesIncludeSettingsChannels(t *testing.T) {
	cases := []settingsChannelCase{
		{
			name: "启用的优特Router按模型全量展开", id: 100000002,
			channelType: constant.ChannelTypeUterRoute, status: common.ChannelStatusEnabled,
			channelName: "优特-Router", groups: "default",
			models: "gpt-6.2-astra,gpt-6.1-sol,claude-opus-5-5", wantModelCount: 3,
		},
		{
			name: "禁用渠道不进入定价目录", id: 100000003,
			channelType: constant.ChannelTypeUterRoute, status: common.ChannelStatusManuallyDisabled,
			channelName: "优特-Router禁用", groups: "default",
			models: "gpt-6.2-astra", wantModelCount: 0,
		},
		{
			name: "空名渠道不进入定价目录", id: 100000004,
			channelType: constant.ChannelTypeUterRoute, status: common.ChannelStatusEnabled,
			channelName: "   ", groups: "default",
			models: "gpt-6.2-astra", wantModelCount: 0,
		},
		{
			name: "空模型渠道不进入定价目录", id: 100000005,
			channelType: constant.ChannelTypeUterRoute, status: common.ChannelStatusEnabled,
			channelName: "优特-Router空模型", groups: "default",
			models: "", wantModelCount: 0,
		},
		{
			name: "多分组与模型笛卡尔展开", id: 100000006,
			channelType: constant.ChannelTypeUterRoute, status: common.ChannelStatusEnabled,
			channelName: "优特-Router多分组", groups: "default,vip",
			models: "m-a,m-b", wantModelCount: 4,
		},
		{
			name: "空分组被跳过", id: 100000007,
			channelType: constant.ChannelTypeUterRoute, status: common.ChannelStatusEnabled,
			channelName: "优特-Router空分组", groups: "  ",
			models: "m-a", wantModelCount: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetPricingSettingsTestTables(t)
			row := NewChannelSetting()
			row.Id = tc.id
			row.Type = tc.channelType
			row.Status = tc.status
			row.Name = tc.channelName
			row.Group = tc.groups
			row.Models = tc.models
			require.NoError(t, DB.Create(row).Error)

			abilities, err := GetPricingAbilitiesWithChannels()
			require.NoError(t, err)

			got := make([]AbilityWithChannel, 0)
			for _, ability := range abilities {
				if ability.ChannelId == tc.id {
					got = append(got, ability)
				}
			}
			require.Len(t, got, tc.wantModelCount, "虚拟 ability 数量必须精确匹配展开结果")

			for _, ability := range got {
				assert.Equal(t, tc.channelType, ability.ChannelType)
				assert.Equal(t, tc.status, ability.ChannelStatus)
				assert.Equal(t, tc.channelName, ability.ChannelName)
				assert.True(t, ability.Enabled)
				assert.Contains(t, []string{"default", "vip"}, ability.Group)
				assert.Contains(t, []string{"gpt-6.2-astra", "gpt-6.1-sol", "claude-opus-5-5", "m-a", "m-b"}, ability.Model)
			}
		})
	}
}

// 根因变体：channel_settings 表缺失/短暂不可用时，定价目录必须降级到 relay
// 视图，绝不能因为读不到设置渠道而把整个定价页清空。
func TestPricingAbilitiesSurviveMissingSettingsTable(t *testing.T) {
	resetPricingEndpointTestTables(t) // 注意：此辅助不迁移 channel_settings

	relay := &Channel{
		Id: 209, Type: constant.ChannelTypeUter, Key: "key-209",
		Status: common.ChannelStatusEnabled, Name: "relay-only", Group: "default",
	}
	require.NoError(t, DB.Create(relay).Error)
	insertPricingEndpointAbility(t, relay.Id, "relay-model")

	dropped := false
	if DB.Migrator().HasTable(&ChannelSetting{}) {
		require.NoError(t, DB.Migrator().DropTable(&ChannelSetting{}))
		dropped = true
	}
	t.Cleanup(func() {
		if dropped {
			require.NoError(t, DB.AutoMigrate(&ChannelSetting{}))
		}
	})

	abilities, err := GetPricingAbilitiesWithChannels()
	require.NoError(t, err, "settings 表缺失不得返回错误")
	found := false
	for _, ability := range abilities {
		if ability.ChannelId == relay.Id && ability.Model == "relay-model" {
			found = true
		}
	}
	assert.True(t, found, "settings 表缺失时 relay 渠道能力必须保留")
}

// relay 渠道与 settings 渠道必须并存：修复不能牺牲原有 relay channels 的能力
// 视图，否则会让管理-渠道创建的渠道从定价页消失（回归保护）。
func TestPricingAbilitiesKeepRelayAndSettingsChannels(t *testing.T) {
	resetPricingSettingsTestTables(t)

	// relay 渠道：走 abilities + channels 表。
	relay := &Channel{
		Id: 208, Type: constant.ChannelTypeUter, Key: "key-208",
		Status: common.ChannelStatusEnabled, Name: "relay-channel", Group: "default",
	}
	require.NoError(t, DB.Create(relay).Error)
	insertPricingEndpointAbility(t, relay.Id, "shared-model")

	// settings 渠道：无 abilities 行，仅 channel_settings + 价格行。
	settings := NewChannelSetting()
	settings.Id = 100000009
	settings.Type = constant.ChannelTypeUterRoute
	settings.Status = common.ChannelStatusEnabled
	settings.Name = "优特-Router"
	settings.Group = "default"
	settings.Models = "shared-model,router-only-model"
	require.NoError(t, DB.Create(settings).Error)

	abilities, err := GetPricingAbilitiesWithChannels()
	require.NoError(t, err)

	byChannel := map[int][]string{}
	for _, ability := range abilities {
		if ability.Model == "shared-model" || ability.Model == "router-only-model" {
			byChannel[ability.ChannelId] = append(byChannel[ability.ChannelId], ability.Model)
		}
	}
	assert.Equal(t, []string{"shared-model"}, byChannel[relay.Id], "relay 渠道能力必须保留")
	assert.ElementsMatch(t, []string{"shared-model", "router-only-model"}, byChannel[settings.Id], "settings 渠道能力必须补齐")
}

// 端到端锁定根因：一个只存在于 channel_settings 的 Uter-Router 渠道必须出现在
// GetPricingChannels（侧栏筛选）与对应模型的 Pricing.Channels 中；同名但无关的
// relay 渠道仍按各自 ID 独立暴露，不互相覆盖。
func TestPricingDirectoryExposesSettingsChannel(t *testing.T) {
	resetPricingSettingsTestTables(t)

	settings := NewChannelSetting()
	settings.Id = 100000010
	settings.Type = constant.ChannelTypeUterRoute
	settings.Status = common.ChannelStatusEnabled
	settings.Name = "优特-Router-E2E"
	settings.Group = "default"
	settings.Models = "e2e-router-model"
	require.NoError(t, DB.Create(settings).Error)
	require.NoError(t, DB.Create(&ChannelModelPricing{
		ChannelId: settings.Id, ModelName: "e2e-router-model",
		PricingStatus:   ChannelPricingStatusConfigured,
		InternalPricing: `{"mode":"per_1m_token","input_per_million_usd":1,"output_per_million_usd":2}`,
	}).Error)

	InvalidatePricingCache()

	// 侧栏渠道元数据必须包含该 settings 渠道，且 ID 为隔离空间的高位 ID。
	found := false
	for _, channel := range GetPricingChannels() {
		if channel.ID == settings.Id {
			found = true
			assert.Equal(t, "优特-Router-E2E", channel.Name)
			assert.Equal(t, constant.ChannelTypeUterRoute, channel.Type)
		}
	}
	assert.True(t, found, "settings 渠道必须出现在定价页渠道筛选列表")

	// 模型的承载渠道列表也必须包含它。
	modelFound := false
	for _, pricing := range GetPricing() {
		if pricing.ModelName == "e2e-router-model" {
			modelFound = true
			assert.Contains(t, pricing.Channels, "优特-Router-E2E")
			assert.Contains(t, pricing.ChannelIDs, settings.Id)
		}
	}
	assert.True(t, modelFound, "settings 渠道承载的模型必须出现在定价目录")

	// 幂等：连续两次读取结果一致，不因缓存刷新丢失 settings 渠道。
	first := len(GetPricingChannels())
	InvalidatePricingCache()
	assert.Equal(t, first, len(GetPricingChannels()), "缓存刷新后渠道数量必须稳定")
}
