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
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/relaykit/dto"
	"github.com/uter-ai/uter/service"
)

type channelSettingUterCreateResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		Created  int `json:"created"`
		Channels []struct {
			ChannelID       int    `json:"channel_id"`
			Error           string `json:"error"`
			PricingVerified bool   `json:"pricing_verified"`
		} `json:"channels"`
	} `json:"data"`
}

type channelSettingCreateSettingsContract struct {
	PricingMode        string `json:"pricing_mode"`
	BatchPricingConfig struct {
		Basis         string `json:"basis"`
		BasePriceKind string `json:"base_price_kind"`
		Mode          string `json:"mode"`
		Value         string `json:"value"`
		Scope         string `json:"scope"`
	} `json:"batch_pricing_config"`
}

func resetChannelPricingScheduleOption(t *testing.T) {
	t.Helper()
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	previous, existed := common.OptionMap[service.ChannelPricingScheduleKey]
	delete(common.OptionMap, service.ChannelPricingScheduleKey)
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		if existed {
			common.OptionMap[service.ChannelPricingScheduleKey] = previous
		} else {
			delete(common.OptionMap, service.ChannelPricingScheduleKey)
		}
		common.OptionMapRWMutex.Unlock()
	})
}

func assertChannelSettingCreateContract(
	t *testing.T,
	response *httptest.ResponseRecorder,
	modelName string,
) int {
	t.Helper()
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var parsed channelSettingUterCreateResponse
	require.NoError(t, common.Unmarshal(response.Body.Bytes(), &parsed), response.Body.String())
	require.True(t, parsed.Success, response.Body.String())
	require.Equal(t, 1, parsed.Data.Created, response.Body.String())
	require.Len(t, parsed.Data.Channels, 1, response.Body.String())
	created := parsed.Data.Channels[0]
	require.Empty(t, created.Error, response.Body.String())
	require.True(t, created.PricingVerified, response.Body.String())
	// 2000 itself is now a valid first id (displayed as UD 2000); allocation is
	// monotonic but the base is no longer skipped.
	require.GreaterOrEqual(t, created.ChannelID, model.ChannelSettingIDBase)

	setting, err := model.GetChannelSettingById(created.ChannelID, false)
	require.NoError(t, err)
	require.Equal(t, common.ChannelStatusEnabled, setting.Status)
	require.True(t, strings.Contains(setting.Models, modelName), setting.Models)

	relayChannels, err := model.GetAllChannels(0, 0, true, true)
	require.NoError(t, err)
	require.Empty(t, relayChannels, "settings create must never write a relay channel")

	var persisted channelSettingCreateSettingsContract
	require.NoError(t, common.UnmarshalJsonStr(setting.OtherSettings, &persisted), setting.OtherSettings)
	require.Equal(t, dto.ChannelPricingModeScopedActive, persisted.PricingMode)
	require.Equal(t, "official", persisted.BatchPricingConfig.Basis)
	require.Equal(t, "OFFICIAL_PRICE", persisted.BatchPricingConfig.BasePriceKind)
	require.Equal(t, "multiply", persisted.BatchPricingConfig.Mode)
	require.Equal(t, "0.6", persisted.BatchPricingConfig.Value)
	require.Equal(t, "all", persisted.BatchPricingConfig.Scope)

	require.Empty(t, unbillableChannelModels(created.ChannelID, []string{modelName}),
		"created settings channel must have a billable channel price for every published identity")

	var schedules service.ChannelPricingScheduleSetting
	require.NoError(t, common.UnmarshalJsonStr(common.GetOption(service.ChannelPricingScheduleKey), &schedules))
	schedule, ok := schedules.Channels[fmt.Sprintf("%d", created.ChannelID)]
	require.True(t, ok, "created settings channel must have a persisted pricing schedule")
	require.True(t, schedule.Enabled)
	require.Equal(t, 10, schedule.OfficialSyncIntervalMinutes)
	require.Equal(t, 10, schedule.ChannelSyncIntervalMinutes)
	require.Equal(t, service.ChannelModelListModeUpstream, schedule.ModelListMode)
	return created.ChannelID
}

const channelSettingCreatePricingJSON = `
"pricing_rule":{
  "basis":"official","base_price_kind":"OFFICIAL_PRICE","mode":"multiply",
  "value":0.6,"dimensions":[],"dimension_values":{}
},
"batch_pricing_config":{
  "basis":"official","base_price_kind":"OFFICIAL_PRICE","mode":"multiply",
  "value":"0.6","scope":"all","prefixes":"","category":"text",
  "selected_models":[],"filter_providers":"","filter_regions":"",
  "filter_deployments":"","filter_sources":"","filter_modes":"",
  "dimensions":[],"dimension_values":{},"tier_rules_text":"",
  "overwrite_manual":false,"min_margin_percent":"",
  "protection_mode":"partial","approval_note":""
},
"pricing_schedule":{
  "enabled":true,"basis":"official","base_price_kind":"OFFICIAL_PRICE",
  "mode":"multiply","value":0.6,"apply_on_sync":true,
  "interval_minutes":10,"review_mode":"auto","threshold_percent":0,
  "model_sync_interval_minutes":10,"official_sync_interval_minutes":10,
  "channel_sync_interval_minutes":10,"detection_interval_minutes":10,
  "model_list_mode":"upstream"
}`

// 设置页过去只插入裸 channel_settings 行：价格、定价规则、激活和自动更新
// 节奏全部丢失。这里逐类型锁定同一个共享创建流程的结果，防止某一个品牌
// 分支再次绕过完整门禁。
func TestCreateUterAPIChannelSettingsPersistsWizardPricingForAllFamilies(t *testing.T) {
	cases := []struct {
		name        string
		channelType int
	}{
		{name: "Uter-API", channelType: constant.ChannelTypeUterAPI},
		{name: "Uter-Claude", channelType: constant.ChannelTypeUterClaude},
		{name: "Uter-GPT", channelType: constant.ChannelTypeUterGPT},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupUterAPIRecipeDB(t)
			require.NoError(t, model.DB.AutoMigrate(&model.ChannelSetting{}))
			newUterAPISlotServer(t)
			resetChannelPricingScheduleOption(t)

			body := fmt.Sprintf(`{
%s,
"type":%d,"name":"settings-%s",
"slots":[{"name":"settings-%s","group":"Claude-max","keys":["claude-key"]}],
"group":"default","models":"claude-a"
}`, channelSettingCreatePricingJSON, tc.channelType, tc.name, tc.name)
			recorder := postJSON(
				t, CreateUterAPIChannelSettings,
				"/api/channel-setting/uterapi", body,
			)
			assertChannelSettingCreateContract(t, recorder, "claude-a")
		})
	}
}

// Uter-Router 使用同一共享创建核心，但价格来自 DreamRouter 目录快照，
// 必须单独锁定 bootstrap 同步与 settings 表写入的共同结果。
func TestCreateUterRouteChannelSettingsPersistsWizardPricing(t *testing.T) {
	db := setupUterRouteFlowTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.ChannelSetting{}))
	upstream := newFlowUpstream(t)
	setUterRouteFlowOption(t, upstream)
	resetChannelPricingScheduleOption(t)

	body := fmt.Sprintf(`{
%s,
"type":%d,"name":"settings-router","base_url":%q,
"slots":[{"name":"settings-router","group":"default","keys":["sk-test"]}],
"group":"default","models":"billable-a"
}`, channelSettingCreatePricingJSON, constant.ChannelTypeUterRoute, upstream)
	recorder := postJSON(
		t, CreateUterAPIChannelSettings,
		"/api/channel-setting/uterapi", body,
	)
	assertChannelSettingCreateContract(t, recorder, "billable-a")
}

// TestUterCreatePersistsScheduleBeforeBillabilityGate 锁定 BUG#1 的根因修复：
// 自动更新配置是渠道自身配置，必须在计费门禁之前落库；否则任一待核模型都会
// 连带吞掉运营已提交的 schedule。这里直接锁定两条创建路径的源码调用顺序，
// 避免以后有人再把 SetChannelPricingSchedule 搬回门禁之后。
func TestUterCreatePersistsScheduleBeforeBillabilityGate(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "channel_uterapi.go", nil, 0)
	require.NoError(t, err)

	for _, funcName := range []string{"createUterChannelsCore", "createUterRouteChannelFromWizard"} {
		t.Run(funcName, func(t *testing.T) {
			var fn *ast.FuncDecl
			for _, decl := range file.Decls {
				candidate, ok := decl.(*ast.FuncDecl)
				if ok && candidate.Name.Name == funcName {
					fn = candidate
					break
				}
			}
			require.NotNil(t, fn, "创建路径函数必须存在")

			var schedulePos, gatePos token.Pos
			ast.Inspect(fn, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				selector, ok := call.Fun.(*ast.SelectorExpr)
				if ok && selector.Sel.Name == "SetChannelPricingSchedule" && schedulePos == token.NoPos {
					schedulePos = call.Pos()
				}
				if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "unbillableChannelModels" && gatePos == token.NoPos {
					gatePos = call.Pos()
				}
				return true
			})
			require.NotEqual(t, token.NoPos, schedulePos, "%s 必须落库 schedule", funcName)
			require.NotEqual(t, token.NoPos, gatePos, "%s 必须仍有计费门禁", funcName)
			require.Less(t, int(schedulePos), int(gatePos),
				"%s 的 schedule 必须在计费门禁之前落库", funcName)
		})
	}
}
