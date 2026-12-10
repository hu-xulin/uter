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
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// 本文件实现设计 §9.4 / §11.2 的三处决策开关 D1/D2/D3。
// 纯镜像模式默认开启：未显式关闭的渠道都走纯镜像规则，运营可手工关闭。
// 关闭必须显式落入 option（记为 false），缺省/未配置一律视为开启；这样既有
// 渠道自动获得"完全镜像"行为，而手工关闭的渠道保留原有人工复核与模型边界。
// channelID<=0 恒为关闭，避免无效 id 误命中默认分支。

const UterRouteMirrorModeOptionKey = "UterRouteMirrorMode"

type UterRouteMirrorModeSetting struct {
	Channels map[string]bool `json:"channels"`
}

var uterRouteMirrorModeMu sync.Mutex

func loadUterRouteMirrorModeSetting() UterRouteMirrorModeSetting {
	setting := UterRouteMirrorModeSetting{Channels: map[string]bool{}}
	raw := strings.TrimSpace(common.GetOption(UterRouteMirrorModeOptionKey))
	if raw == "" {
		return setting
	}
	_ = common.UnmarshalJsonStr(raw, &setting)
	if setting.Channels == nil {
		setting.Channels = map[string]bool{}
	}
	return setting
}

// UterRouteMirrorModeEnabled 报告渠道是否处于纯镜像模式。
// 默认开启：option 中缺该渠道或显式 true 都视为开启，仅显式 false 为关闭。
func UterRouteMirrorModeEnabled(channelID int) bool {
	if channelID <= 0 {
		return false
	}
	value, explicitlySet := loadUterRouteMirrorModeSetting().Channels[fmt.Sprintf("%d", channelID)]
	if !explicitlySet {
		return true
	}
	return value
}

// SetUterRouteMirrorMode 由运营手工切换；禁 AI 自动改变此开关。
// 关闭必须显式写入 false（不能删键），否则缺省分支会把渠道重新视为开启。
func SetUterRouteMirrorMode(channelID int, enabled bool) error {
	if channelID <= 0 {
		return fmt.Errorf("channel id is required")
	}
	uterRouteMirrorModeMu.Lock()
	defer uterRouteMirrorModeMu.Unlock()
	setting := loadUterRouteMirrorModeSetting()
	setting.Channels[fmt.Sprintf("%d", channelID)] = enabled
	raw, err := common.Marshal(setting)
	if err != nil {
		return err
	}
	return model.UpdateOption(UterRouteMirrorModeOptionKey, string(raw))
}

// UterRouteMirrorDriftReviews 实现 D1：镜像模式下绝对价漂移只告警不拦截，
// 返回 0 条人工复核，使 scheduled reprice 不因镜像事实变化而停摆。
// 门禁失败 / 二次抓取不一致仍由同步链路 fail-closed，不受本开关影响。
func UterRouteMirrorDriftReviews(
	prev, next *UpstreamSnapshot, channelID int, channelModels []string,
	modelMapping string, thresholdPercent float64,
) (int, error) {
	if !UterRouteMirrorModeEnabled(channelID) {
		return RecordUterRouteDriftReviews(prev, next, channelID, channelModels, modelMapping, thresholdPercent)
	}
	changes := expandUterRouteDriftToServedNames(
		UterRouteOfficialPriceDriftChanges(prev, next), channelModels, modelMapping,
	)
	for _, change := range changes {
		detail := ""
		if change.Old != nil && change.New != nil && *change.Old > 0 &&
			!math.IsInf(*change.New, 0) && !math.IsNaN(*change.New) {
			detail = fmt.Sprintf(" %.2f%%", (*change.New-*change.Old)/(*change.Old)*100)
		}
		common.SysError(common.LogText(
			"uterroute mirror drift alert only: channel=%d model=%s field=%s%s",
			channelID, change.ModelID, change.Field, detail,
		))
	}
	return 0, nil
}

// UterRouteMirrorPricingModels 实现 D2：仅对已显式 upstream opt-in 的镜像渠道
// 追加上游新增模型；手动模式仍以运营选择为绝对边界。
func UterRouteMirrorPricingModels(
	snapshot *UpstreamSnapshot, channel *model.Channel, allowBootstrap bool,
) ([]string, error) {
	models, err := scheduledUterRoutePricingModels(channel, allowBootstrap)
	if err != nil {
		return nil, err
	}
	if channel == nil || !UterRouteMirrorModeEnabled(channel.Id) ||
		!ChannelAutoModelListSyncEnabled(channel.Id) {
		return models, nil
	}
	return mergeChannelModelNames(models, UterRouteCatalogModelNames(snapshot)), nil
}

// UterRouteMirrorRepriceSchedule 实现 D3：镜像模式且运营未配置自有规则时，
// 缺省规则为"直接镜像不加价"（official × 1）。已有规则一律沿用，不覆盖。
func UterRouteMirrorRepriceSchedule(channelID int, schedule ChannelPricingSchedule) (ChannelPricingSchedule, bool) {
	if !UterRouteMirrorModeEnabled(channelID) {
		return schedule, false
	}
	if strings.TrimSpace(schedule.Mode) != "" && schedule.Mode != BatchPricingModeNone {
		return schedule, false
	}
	mirrored := schedule
	mirrored.Enabled = true
	mirrored.ApplyOnSync = true
	mirrored.Basis = BatchPricingBasisOfficial
	mirrored.Mode = BatchPricingModeMultiply
	mirrored.Value = 1
	return mirrored, true
}
