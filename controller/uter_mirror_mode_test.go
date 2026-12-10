/*
Copyright (C) 2023-2026 Uter.ai

This file is part of Uter, licensed under the GNU Affero General Public License.

For commercial licensing, please contact support@uter.ai
*/
package controller

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// 通用镜像写入口：只接受三个自建上游品牌渠道，普通 New API 渠道必须被拒绝。
// 关闭显式落库 false，读回与缺省开启语义一致。
func TestSetUterMirrorModeControllerMatrix(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.Option{}))
	previousDB, previousOpts := model.DB, common.OptionMap
	model.DB = db
	common.OptionMap = map[string]string{}
	t.Cleanup(func() {
		model.DB = previousDB
		common.OptionMap = previousOpts
	})

	for _, tc := range []struct {
		name        string
		channelType int
		wantSuccess bool
	}{
		{"router", constant.ChannelTypeUterRoute, true},
		{"claude", constant.ChannelTypeUterClaude, true},
		{"gpt", constant.ChannelTypeUterGPT, true},
		{"plain newapi", constant.ChannelTypeUterAPI, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			channel := &model.Channel{Id: 100, Type: tc.channelType, Name: tc.name}
			require.NoError(t, db.Create(channel).Error)
			out := postMirrorConfig(t, SetUterMirrorMode, map[string]any{
				"channel_id": 100, "enabled": false,
			})
			require.Equal(t, tc.wantSuccess, out["success"], tc.name)
			if tc.wantSuccess {
				require.Equal(t, false, out["mirror_mode"])
			}
			require.NoError(t, db.Where("id = ?", channel.Id).Delete(&model.Channel{}).Error)
		})
	}
}
