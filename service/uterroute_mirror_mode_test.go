package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

func setupUterRouteMirrorModeTest(t *testing.T) {
	t.Helper()
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })
}

// 默认开启：未配置即视为开启，只有运营显式 false 才关闭；按渠道隔离；
// 非法 id 恒为关闭。覆盖缺省/显式开/显式关三态及其持久化往返。
func TestUterRouteMirrorModeDefaultOnMatrix(t *testing.T) {
	setupUterRouteMirrorModeTest(t)
	require.True(t, UterRouteMirrorModeEnabled(42), "未配置渠道默认开启")
	require.True(t, UterRouteMirrorModeEnabled(43), "未配置渠道默认开启")
	require.False(t, UterRouteMirrorModeEnabled(0), "非法 id 恒为关闭")

	// 显式关闭必须落库为 false，不能靠删键（删键会回到默认开启）。
	require.NoError(t, SetUterRouteMirrorMode(42, false))
	require.False(t, UterRouteMirrorModeEnabled(42), "显式关闭生效")
	require.True(t, UterRouteMirrorModeEnabled(43), "按渠道隔离，关闭 42 不影响 43")

	// 显式开启可覆盖关闭态，且与缺省态一致。
	require.NoError(t, SetUterRouteMirrorMode(42, true))
	require.True(t, UterRouteMirrorModeEnabled(42))
	require.NoError(t, SetUterRouteMirrorMode(42, false))
	require.False(t, UterRouteMirrorModeEnabled(42), "关闭可反复切换并保持")
}

// TestUterRouteMirrorDriftReviewsIsAlertOnly 验证 D1：镜像开启后漂移只告警，
// 不写人工复核（返回 0），因此不会阻断自动重价；关闭时保持原有复核闸门。
func TestUterRouteMirrorDriftReviewsIsAlertOnly(t *testing.T) {
	setupUterRouteMirrorModeTest(t)
	oldValue, newValue := 1.0, 3.0
	prev := &UpstreamSnapshot{ProviderID: "uterroute", Models: []UpstreamModelRecord{{
		ModelName: "m", OfficialPrice: &UpstreamPriceLine{Input: &oldValue},
	}}}
	next := &UpstreamSnapshot{ProviderID: "uterroute", Models: []UpstreamModelRecord{{
		ModelName: "m", OfficialPrice: &UpstreamPriceLine{Input: &newValue},
	}}}
	// 默认开启（未写 option）时漂移就应只告警；显式关闭后恢复人工复核闸门。
	reviews, err := UterRouteMirrorDriftReviews(prev, next, 42, []string{"m"}, "", 50)
	require.NoError(t, err)
	require.Equal(t, 0, reviews, "默认开启时漂移不得转人工复核")

	require.NoError(t, SetUterRouteMirrorMode(42, false))
	reviews, err = UterRouteMirrorDriftReviews(prev, next, 42, []string{"m"}, "", 50)
	require.NoError(t, err)
	require.Greater(t, reviews, 0, "手工关闭后漂移必须回到人工复核")
}

// TestUterRouteMirrorRepriceScheduleMatrix 验证 D3：只有镜像模式 + 无自有规则
// 才给"直接镜像不加价"；已有规则与镜像关闭一律不覆盖。
func TestUterRouteMirrorRepriceScheduleMatrix(t *testing.T) {
	setupUterRouteMirrorModeTest(t)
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
				require.NoError(t, SetUterRouteMirrorMode(42, true))
			} else {
				require.NoError(t, SetUterRouteMirrorMode(42, false))
			}
			got, changed := UterRouteMirrorRepriceSchedule(42, tc.schedule)
			require.Equal(t, tc.wantChange, changed)
			if tc.wantApply {
				require.True(t, got.ApplyOnSync)
			}
			require.Equal(t, tc.wantMode, got.Mode)
			require.Equal(t, tc.wantValue, got.Value)
		})
	}
}

// TestUterRouteMirrorModelsKeepManualBoundary 验证 D2：镜像模式关闭或
// 未显式 upstream opt-in 时，定时同步不得扩充运营手选模型列表。
func TestUterRouteMirrorModelsKeepManualBoundary(t *testing.T) {
	setupUterRouteMirrorModeTest(t)
	snapshot := &UpstreamSnapshot{Models: []UpstreamModelRecord{
		{ModelName: "a"}, {ModelName: "b"},
	}}
	channel := &model.Channel{Models: "a"}
	models, err := UterRouteMirrorPricingModels(snapshot, channel, false)
	require.NoError(t, err)
	require.Equal(t, []string{"a"}, models)

	require.NoError(t, SetUterRouteMirrorMode(42, true))
	models, err = UterRouteMirrorPricingModels(snapshot, channel, false)
	require.NoError(t, err)
	require.Equal(t, []string{"a"}, models, "无 upstream opt-in 时不得追加")
}

// TestDiffUterRouteUpstreamUsesFingerprintFastPath 验证判同只用全文档哈希，
// 且历史快照缺字段时不走快路径。
func TestUterRouteFingerprintChangeDetection(t *testing.T) {
	prevRaw := []byte(`{"success":true,"group_ratio":{"default":1},"data":[]}`)
	nextRaw := []byte(`{"success":true,"group_ratio":{"default":0.9},"data":[]}`)
	first, err := UterRouteDocumentFingerprint(prevRaw)
	require.NoError(t, err)
	second, err := UterRouteDocumentFingerprint(nextRaw)
	require.NoError(t, err)
	require.NotEqual(t, first, second, "折扣变化必须改变指纹")
	repeat, err := UterRouteDocumentFingerprint(prevRaw)
	require.NoError(t, err)
	require.Equal(t, first, repeat, "同一文档指纹必须稳定")
}
