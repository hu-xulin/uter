package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// fetchMultiGroupSnapshot 使用 2026-12-11 捕获的快照，而不是更早的 live 夹具：
// 旧夹具里 claude-fable-5 只启用 claude/claude-aws/claude_or，无法覆盖用户
// 截图中 ccmax/claude-aws-bai 两个真实结算组。这里仍走真实 HTTP fetch 链路，
// 保证解析、择组与镜像逻辑都和线上同一实现。
func fetchMultiGroupSnapshot(t *testing.T) *UpstreamSnapshot {
	t.Helper()
	raw, err := os.ReadFile("testdata/uterroute-pricing-20261211.json")
	require.NoError(t, err, "multi-group pricing fixture must exist")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	t.Cleanup(server.Close)
	snapshot, err := FetchUterRouteUpstream(context.Background(), server.URL)
	require.NoError(t, err)
	return snapshot
}

// withUterRouteSnapshotOption 只替换进程内选项表，不触碰数据库。运行期分组
// 解析只读取该表，因此测试无需引入持久化依赖即可验证 fail-closed 契约。
func withUterRouteSnapshotOption(t *testing.T, snapshot *UpstreamSnapshot) {
	t.Helper()
	raw, err := common.Marshal(snapshot)
	require.NoError(t, err)

	common.OptionMapRWMutex.Lock()
	previous := common.OptionMap
	clone := make(map[string]string, len(previous)+1)
	for key, value := range previous {
		clone[key] = value
	}
	clone[UterRouteUpstreamSnapshotKey] = string(raw)
	common.OptionMap = clone
	common.OptionMapRWMutex.Unlock()

	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		common.OptionMap = previous
		common.OptionMapRWMutex.Unlock()
	})
}

// TestUterRouteDreamrouterIsRealUSD_NoFXDivision 锁定 2026-12-11 用户裁决的
// 优特-Router 六价权威定义（每个渠道价格定义不同，禁止共用一套公式）：
//
//	①官网原价   = 大模型官网直接获取的官方价      → official.Tiers（全局参考链）
//	②渠道原价   = 上游 Dreamrouter 基础价格        → CardOriginalPrice（billing_expr 首档 $10）
//	③优特原价   = 等于②                           → ChannelOriginalPrice（恒等复制②）
//	④渠道售价   = ② × group_ratio                 → ChannelPrice（$6，不除汇率）
//	⑤优特进价   = ④ × 充值成本率 ÷ USD汇率         → PurchasePricing（$6×6.886÷6.69）
//	⑥优特售价   = 基于定价规则计算                 → InternalPricing（discount_plus 产物）
//
// 关键：Dreamrouter 上游本身就是真实美元标价，④⑥ 不得再除 USD 汇率；⑤ 按用户
// 最新裁决仍保留「充值成本率 ÷ USD汇率」的采购成本换算。
// 此前误套 Uter-API 的「credit dollars ÷ 汇率」公式，把 ④ 从 $6 缩成 $0.89686，
// 再经 discount_plus 反算生成 ⑥=$1.0463378176（截图中 Uter 基础定价 $1.046），
// 导致 relay 每笔少收约 6.69 倍。本测试用真实上游快照端到端验证六价全部正确。
func TestUterRouteDreamrouterIsRealUSD_NoFXDivision(t *testing.T) {
	withReferenceBillingAuthorization(t, "true")
	previousRate := operation_setting.USDExchangeRate
	previousCost := operation_setting.GetUterRouteCreditPurchaseCostRate()
	operation_setting.USDExchangeRate = 6.69 // 故意设成截图中的汇率
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)
	t.Cleanup(func() {
		operation_setting.USDExchangeRate = previousRate
		operation_setting.SetUterRouteCreditPurchaseCostRate(previousCost)
	})

	snapshot := fetchLiveSnapshot(t)
	records, err := UterRouteChannelPricingRecordsWithMapping(
		snapshot, 2000, []string{"claude-fable-5"}, "default", "",
	)
	require.NoError(t, err)
	require.Len(t, records, 1)
	row := records[0]

	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(row.NormalizedPricing, &official))

	// ②渠道原价 = billing_expr 首档系数原值 $10（真实美元，未除汇率）。
	require.NotNil(t, official.CardOriginalPrice)
	require.NotNil(t, official.CardOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 10, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9,
		"②渠道原价必须是首档系数 $10，不除汇率")

	// ③优特原价 = ②（恒等复制，不含成本率/汇率）。
	require.NotNil(t, official.ChannelOriginalPrice)
	require.NotNil(t, official.ChannelOriginalPrice.InputPerMillionUSD)
	assert.InDelta(t, 10, official.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9,
		"③优特原价必须恒等于②的 $10")

	// ④渠道售价 = $10 × claude 分组 0.6 = $6（真实美元，不除汇率）。
	require.NotNil(t, official.ChannelPrice)
	require.NotNil(t, official.ChannelPrice.InputPerMillionUSD)
	assert.InDelta(t, 6, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9,
		"④渠道售价必须是 $6（=10×0.6），绝不能再除 6.69 得 $0.89686")
	require.InDelta(t, 0.6, *official.DiscountRatio, 1e-9)

	// ⑥优特售价：计费表达式首档系数应为 $6（=10×0.6），不得带 1/6.69 因子。
	require.NotEmpty(t, row.InternalPricing, "真实美元标价应有可计费的⑥表达式")
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &internal))
	require.Equal(t, model.ChannelPricingModeTieredExpr, internal.Mode)
	assert.Contains(t, internal.BillingExpr, "p * 6",
		"⑥表达式首档必须是真实美元系数 p*6，不得是除过汇率的 p*0.89686")
	assert.NotContains(t, internal.BillingExpr, "0.896",
		"⑥表达式不得残留 credit dollars ÷ 汇率因子")

	// ⑤优特进价 = ④ × 充值成本率 6.886 ÷ USD汇率 6.69。
	cost := model.ParseChannelPurchaseCost(row.PurchasePricing)
	require.NotNil(t, cost)
	// tiered_expr 模式下金额承载在 Tiers[0]，顶层 Input 为 nil 是正常结构。
	require.NotEmpty(t, cost.Pricing.Tiers)
	require.NotNil(t, cost.Pricing.Tiers[0].InputUSDPerMillion)
	assert.InDelta(t, 6*6.886/6.69, cost.Pricing.Tiers[0].InputUSDPerMillion.Float64(), 1e-6,
		"⑤优特进价 = ④($6) × 充值成本率(6.886) ÷ USD汇率(6.69)")
}

// TestUterRouteMultiGroupMirrorWritesEveryPublishedGroup 锁定用户 2026-12-09
// 确认的全量镜像口径：Dreamrouter 在 claude-fable-5 上发布的所有有效分组都
// 必须落成独立价格行；禁止只取自动分组链命中的 claude=0.6 而丢掉
// ccmax/claude-aws/claude-aws-bai。
func TestUterRouteMultiGroupMirrorWritesEveryPublishedGroup(t *testing.T) {
	withReferenceBillingAuthorization(t, "true")
	previousRate := operation_setting.USDExchangeRate
	previousCost := operation_setting.GetUterRouteCreditPurchaseCostRate()
	operation_setting.USDExchangeRate = 6.69
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)
	t.Cleanup(func() {
		operation_setting.USDExchangeRate = previousRate
		operation_setting.SetUterRouteCreditPurchaseCostRate(previousCost)
	})

	snapshot := fetchMultiGroupSnapshot(t)
	records, err := UterRouteChannelPricingRecordsForAllGroupsWithMapping(
		snapshot, 2000, []string{"claude-fable-5"}, "default", "",
	)
	require.NoError(t, err)

	// 镜像该模型 enable_groups 中全部有折扣值的分组；claude_or 在两张
	// 折扣表中均无值，失败关闭，不能被当成可结算组写入。
	expected := map[string]float64{
		"ccmax":          0.55,
		"claude":         0.6,
		"claude-aws":     0.9,
		"claude-aws-bai": 1,
	}
	require.Len(t, records, len(expected))

	seen := make(map[string]bool, len(records))
	for _, row := range records {
		var official model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(row.NormalizedPricing, &official))
		group := official.DiscountModelGroup
		ratio, ok := expected[group]
		require.True(t, ok, "unexpected mirrored group %q", group)
		require.False(t, seen[group], "group %q must be mirrored exactly once", group)
		seen[group] = true

		assert.Equal(t, model.UpstreamGroupConditionKey(group), row.ConditionKey)
		require.NotNil(t, official.ChannelPrice)
		require.NotNil(t, official.ChannelPrice.InputPerMillionUSD)
		assert.InDelta(t, 10*ratio, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9,
			"④渠道售价必须按 %s=%v 生成，不能沿用单一 claude 分组", group, ratio)
		// ②渠道原价在所有分组行中保持同一上游基准，不能被分组折扣污染。
		require.NotNil(t, official.CardOriginalPrice)
		require.NotNil(t, official.CardOriginalPrice.InputPerMillionUSD)
		assert.InDelta(t, 10, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
	}
	assert.Len(t, seen, len(expected))
}

func TestUterRouteSettlementUpstreamGroupUsesAuthoritativeChain(t *testing.T) {
	snapshot := fetchMultiGroupSnapshot(t)
	withUterRouteSnapshotOption(t, snapshot)

	group, ok := UterRouteSettlementUpstreamGroup("claude-fable-5", "default", "")
	require.True(t, ok)
	assert.Equal(t, "claude", group)

	_, ok = UterRouteSettlementUpstreamGroup("model-not-in-catalogue", "default", "")
	assert.False(t, ok, "无法证明分组时必须 fail-closed")
}
