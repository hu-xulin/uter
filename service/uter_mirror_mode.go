/*
Copyright (C) 2023-2026 Uter.ai

This file is part of Uter, licensed under the GNU Affero General Public License.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"github.com/uter-ai/uter/constant"
)

// 本文件把 Uter-Router 的纯镜像模式语义（设计 §11.2 D1/D2/D3）推广到
// 三个自建上游品牌渠道：Uter-Router(1002) / Uter-Claude(1003) / Uter-GPT(1004)。
//
// 单一判定源：三品牌共用 UterRouteMirrorModeOptionKey 这一份按渠道 id 隔离的
// option，缺省开启、仅显式 false 关闭。不新增第二份开关存储，避免同一渠道
// 出现两份可能漂移的判定。Router 既有实现保持原样，通用入口是薄包装。

// UterMirrorModeEnabled 报告任意品牌渠道是否处于纯镜像模式。
// 与 UterRouteMirrorModeEnabled 共用存储：默认开启，显式 false 才关闭。
func UterMirrorModeEnabled(channelID int) bool {
	return UterRouteMirrorModeEnabled(channelID)
}

// SetUterMirrorMode 由运营手工切换三品牌渠道的纯镜像模式；禁 AI 自动改写。
// 关闭必须显式写入 false（不能删键），否则缺省分支会把渠道重新视为开启。
func SetUterMirrorMode(channelID int, enabled bool) error {
	return SetUterRouteMirrorMode(channelID, enabled)
}

// IsUterMirrorBrandChannelType 判断渠道类型是否属于支持纯镜像模式的自建上游品牌。
func IsUterMirrorBrandChannelType(channelType int) bool {
	switch channelType {
	case constant.ChannelTypeUterRoute,
		constant.ChannelTypeUterClaude,
		constant.ChannelTypeUterGPT:
		return true
	default:
		return false
	}
}

// UterMirrorReviewsForSync 实现 utapi 同步链路（Uter-Claude/Uter-GPT）的 D1：
// 镜像模式下绝对价漂移只告警不转人工复核，返回空复核列表，使 scheduled
// reprice 不因镜像事实变化而停摆。关闭时保持原有人工复核闸门。
//
// reviewEligible 是原有闸门条件（review_mode=manual || threshold_percent>0），
// build 是原本要调用的复核构造器；两者都由调用方传入，保证本函数只做判定，
// 不改变复核内容与阈值语义。
func UterMirrorReviewsForSync(
	channelID int, reviewEligible bool, thresholdPercent float64, build func() []ChannelPricingReviewEntry,
) []ChannelPricingReviewEntry {
	if !UterMirrorModeEnabled(channelID) && reviewEligible {
		return build()
	}
	return nil
}

// UterMirrorRepriceSchedule 实现 utapi 同步链路的 D3：镜像模式且运营未配置
// 自有规则时，缺省规则为「直接镜像不加价」（official × 1）。已有规则一律沿用。
// 复用 Uter-Router 的 D3 判定，保证三品牌行为一致。
func UterMirrorRepriceSchedule(channelID int, schedule ChannelPricingSchedule) (ChannelPricingSchedule, bool) {
	return UterRouteMirrorRepriceSchedule(channelID, schedule)
}
