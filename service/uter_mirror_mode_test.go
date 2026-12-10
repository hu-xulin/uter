/*
Copyright (C) 2023-2026 Uter.ai

This file is part of Uter, licensed under the GNU Affero General Public License.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
)

func setupUterMirrorModeTest(t *testing.T) {
	t.Helper()
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
}

// 三品牌共享一份镜像模式 option：按渠道 id 隔离，缺省开启，仅显式 false 关闭。
// Uter-Claude / Uter-GPT 与 Uter-Router 使用同一套语义，不得各起一份判定源。
func TestUterMirrorModeDefaultOnMatrix(t *testing.T) {
	setupUterMirrorModeTest(t)
	require.True(t, UterMirrorModeEnabled(42), "未配置渠道默认开启")
	require.True(t, UterMirrorModeEnabled(1003), "Claude 渠道默认开启")
	require.True(t, UterMirrorModeEnabled(1004), "GPT 渠道默认开启")
	require.False(t, UterMirrorModeEnabled(0), "非法 id 恒为关闭")

	require.NoError(t, SetUterMirrorMode(1003, false))
	require.False(t, UterMirrorModeEnabled(1003), "显式关闭生效")
	require.True(t, UterMirrorModeEnabled(1004), "按渠道隔离")
	require.True(t, UterMirrorModeEnabled(42), "Router 既有渠道不受影响")

	require.NoError(t, SetUterMirrorMode(1003, true))
	require.True(t, UterMirrorModeEnabled(1003))
	require.NoError(t, SetUterMirrorMode(1003, false))
	require.False(t, UterMirrorModeEnabled(1003), "关闭可反复切换并保持")
}

// Uter-Router 与通用入口共享同一份 option 存储：一处写入，另一处可读。
// 这样不会对同一渠道形成两份判定源。
func TestUterMirrorModeSharesStorageWithRouter(t *testing.T) {
	setupUterMirrorModeTest(t)
	require.NoError(t, SetUterRouteMirrorMode(77, false))
	require.False(t, UterMirrorModeEnabled(77), "Router 入口写入，通用入口应读到")
	require.NoError(t, SetUterMirrorMode(77, true))
	require.True(t, UterRouteMirrorModeEnabled(77), "通用入口写入，Router 入口应读到")
}

// 品牌渠道类型锁定：只有三个自建上游品牌渠道支持镜像模式，
// 普通 New API / 百炼 / 内部渠道不得被误判为可镜像。
func TestIsUterMirrorBrandChannelType(t *testing.T) {
	require.True(t, IsUterMirrorBrandChannelType(constant.ChannelTypeUterRoute))
	require.True(t, IsUterMirrorBrandChannelType(constant.ChannelTypeUterClaude))
	require.True(t, IsUterMirrorBrandChannelType(constant.ChannelTypeUterGPT))
	require.False(t, IsUterMirrorBrandChannelType(constant.ChannelTypeUterAPI))
	require.False(t, IsUterMirrorBrandChannelType(1))
	require.False(t, IsUterMirrorBrandChannelType(40))
}

// D1：镜像开启后，utapi 链路（Claude/GPT）的绝对价漂移只告警不转人工复核；
// 关闭时保持原有人工复核闸门。与 Uter-Router 的 D1 语义完全一致。
func TestUterMirrorReviewsForSyncAlertOnly(t *testing.T) {
	setupUterMirrorModeTest(t)
	built := false
	build := func() []ChannelPricingReviewEntry {
		built = true
		return []ChannelPricingReviewEntry{{}}
	}

	// 默认开启：即使运营配了 manual/threshold，镜像模式下也不建复核。
	reviews := UterMirrorReviewsForSync(42, true, 20, build)
	require.Empty(t, reviews, "镜像开启时漂移不得转人工复核")
	require.False(t, built, "镜像开启时不应调用复核构造器")

	// 显式关闭：恢复人工复核闸门。
	require.NoError(t, SetUterMirrorMode(42, false))
	reviews = UterMirrorReviewsForSync(42, true, 20, build)
	require.Len(t, reviews, 1, "关闭后应恢复人工复核")
	require.True(t, built)

	// 关闭且未触发复核条件：仍不建复核。
	built = false
	reviews = UterMirrorReviewsForSync(42, false, 0, build)
	require.Empty(t, reviews)
	require.False(t, built)
}

// D3：镜像模式且运营未配置自有规则时，utapi 链路给出「直接镜像不加价」
// 缺省规则；已有规则与镜像关闭一律不覆盖。复用 Uter-Router 的 D3 判定。
func TestUterMirrorRepriceScheduleMatrix(t *testing.T) {
	setupUterMirrorModeTest(t)
	cases := []struct {
		name       string
		mirror     bool
		schedule   ChannelPricingSchedule
		wantApply  bool
		wantMode   string
		wantValue  float64
		wantChange bool
	}{
		{"镜像关闭-原样", false, ChannelPricingSchedule{}, false, "", 0, false},
		{"镜像开启-无规则走直接镜像", true, ChannelPricingSchedule{}, true, BatchPricingModeMultiply, 1, true},
		{"镜像开启-none 规则走直接镜像", true, ChannelPricingSchedule{Mode: BatchPricingModeNone}, true, BatchPricingModeMultiply, 1, true},
		{"镜像开启-已有规则不改", true, ChannelPricingSchedule{Mode: BatchPricingModeDiscount, Value: 0.7}, false, BatchPricingModeDiscount, 0.7, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.mirror {
				require.NoError(t, SetUterMirrorMode(1003, true))
			} else {
				require.NoError(t, SetUterMirrorMode(1003, false))
			}
			got, changed := UterMirrorRepriceSchedule(1003, tc.schedule)
			require.Equal(t, tc.wantChange, changed)
			if tc.wantApply {
				require.True(t, got.ApplyOnSync)
			}
			require.Equal(t, tc.wantMode, got.Mode)
			require.Equal(t, tc.wantValue, got.Value)
		})
	}
}
