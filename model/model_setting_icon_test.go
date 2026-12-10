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

	"github.com/stretchr/testify/require"
)

// 模型设置页的「缺元数据」行来自渠道设置投影。这些行没有落库 icon，
// 但必须与管理-模型页一样显示模型自己的产品 logo；推不出来时留空交给
// 前端首字母占位。逐模型精确断言，避免用「非空」这类弱断言放过错品牌。
func TestSearchModelSettingsChannelProjectionProductIconMatrix(t *testing.T) {
	cases := []struct {
		name      string
		modelName string
		wantIcon  string
	}{
		{name: "MiniMax 视频模型", modelName: "MiniMax-H3", wantIcon: "Minimax"},
		{name: "MiniMax 文本模型", modelName: "MiniMax-M2.5", wantIcon: "Minimax"},
		{name: "Claude 模型", modelName: "claude-fable-5", wantIcon: "Claude"},
		{name: "GPT 模型", modelName: "gpt-6.2-astra", wantIcon: "OpenAI"},
		{name: "GLM 模型", modelName: "glm-5.3", wantIcon: "ChatGLM"},
		{name: "未知模型留空走首字母", modelName: "totally-unknown-model-x7", wantIcon: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupModelSettingListTestDB(t)
			require.NoError(t, DB.Create(&ChannelSetting{
				Id: 7, Name: "设置页渠道", Type: 1002, Group: "default", Status: 1,
				Models: tc.modelName,
			}).Error)

			items, total, err := SearchModelSettings("", "", "", "", true, 0, 10)
			require.NoError(t, err)
			require.Equal(t, int64(1), total)
			require.Len(t, items, 1)
			require.Equal(t, tc.modelName, items[0].ModelName)
			require.Equal(t, tc.wantIcon, items[0].Icon)
			require.Equal(t, 0, items[0].Id, "渠道模型只做展示，不能伪造成已落库元数据")
			require.False(t, items[0].HasMetadata)

			// 富化只补渠道/展示状态，不得改写投影行的产品 logo。
			require.NoError(t, EnrichModelSettings(items))
			require.Equal(t, tc.wantIcon, items[0].Icon)
		})
	}
}

// 已落库元数据行必须保留运营配置的 icon，投影逻辑不得覆盖任何显式值。
func TestSearchModelSettingsMetadataIconIsNeverOverwritten(t *testing.T) {
	setupModelSettingListTestDB(t)
	require.NoError(t, DB.Create(&ModelSetting{
		ModelName: "custom-model", Icon: "OperatorPicked.Color", Status: 1,
		NameRule: NameRuleExact,
	}).Error)

	items, total, err := SearchModelSettings("", "", "", "", false, 0, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, items, 1)
	require.NoError(t, EnrichModelSettings(items))
	require.Equal(t, "OperatorPicked.Color", items[0].Icon)
	require.True(t, items[0].HasMetadata)
}
