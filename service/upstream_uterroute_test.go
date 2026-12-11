package service

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
	"github.com/uter-ai/uter/setting/operation_setting"
)

// upstreamSaleUSD 返回 Dreamrouter 上游的真实美元面值（即 ②首档系数 × group_ratio）。
// 2026-12-11 用户裁决：Dreamrouter 本身就是真实美元标价，不是 credit dollars 面值，
// 因此 ④渠道售价绝不能再除 USD 汇率。此函数保留为恒等映射，用于明确断言
// 「④ = 上游面值，不做任何汇率缩放」；保留函数名以最小化既有断言改动面。
func channelSaleUSD(upstreamUSD float64) float64 {
	return upstreamUSD
}

const uterRoutePricingFixture = `{
  "success": true,
  "pricing_version": "fixture-v1",
  "data": [
    {
      "model_name": "gpt-a",
      "vendor_id": 1,
      "quota_type": 0,
      "model_ratio": 2.5,
      "model_price": 0,
      "completion_ratio": 5,
      "cache_ratio": 0.1,
      "create_cache_ratio": 1.25,
      "enable_groups": ["default", "vip"],
      "supported_endpoint_types": ["openai", "anthropic"],
      "pricing_version": "fixture-v1"
    },
    {
      "model_name": "image-a",
      "vendor_id": 2,
      "quota_type": 1,
      "model_ratio": 0,
      "model_price": 0.04,
      "completion_ratio": 1,
      "enable_groups": ["default"],
      "supported_endpoint_types": ["openai-image"]
    }
  ],
  "vendors": [
    {"id": 1, "name": "OpenAI"},
    {"id": 2, "name": "Image Vendor"}
  ],
  "group_ratio": {"default": 1, "vip": 0.8},
  "group_group_ratio": {"default": {"vip": 0.9}},
  "auto_groups": ["default"],
  "usable_group": {"default": "", "vip": "VIP"}
}`

func TestFetchUterRouteUpstreamKeepsRatiosIsolated(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/pricing", r.URL.Path)
		require.Equal(t, "application/json", r.Header.Get("Accept"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(uterRoutePricingFixture))
	}))
	defer server.Close()

	snapshot, err := FetchUterRouteUpstream(context.Background(), server.URL)
	require.NoError(t, err)
	require.Equal(t, "uterroute", snapshot.ProviderID)
	require.Equal(t, "fixture-v1", snapshot.PricingVersion)
	require.Equal(t, UpstreamPriceBasisRatioOnly, snapshot.PriceBasis)
	require.Len(t, snapshot.Models, 2)
	require.Equal(t, 1.0, snapshot.GroupRatio["default"])
	require.Equal(t, 0.8, snapshot.GroupRatio["vip"])
	require.Equal(t, 0.9, snapshot.GroupGroupRatio["default"]["vip"])

	byName := map[string]UpstreamModelRecord{}
	for _, item := range snapshot.Models {
		byName[item.ModelName] = item
	}
	gpt := byName["gpt-a"]
	require.Equal(t, "OpenAI", gpt.VendorName)
	require.NotNil(t, gpt.ModelRatio)
	require.Equal(t, 2.5, *gpt.ModelRatio)
	require.NotNil(t, gpt.CompletionRatio)
	require.Equal(t, 5.0, *gpt.CompletionRatio)
	require.Equal(t, UpstreamPriceBasisRatioOnly, gpt.PriceBasis)
	// Ratios are converted into the documented absolute space: model_ratio 2.5
	// means $5 / 1M input tokens, with output/cache derived from the ratios.
	require.NotNil(t, gpt.OfficialPrice)
	require.Equal(t, 5.0, *gpt.OfficialPrice.Input)
	require.Equal(t, 25.0, *gpt.OfficialPrice.Output)
	require.Equal(t, 0.5, *gpt.OfficialPrice.CacheRead)
	require.Equal(t, 6.25, *gpt.OfficialPrice.CacheWrite)
	require.Equal(t, "per_1m_token", gpt.OfficialPrice.Unit)
	require.Equal(t, "DERIVED_FROM_RATIOS", gpt.PriceStatus)

	image := byName["image-a"]
	require.Equal(t, 1, image.QuotaType)
	require.NotNil(t, image.ModelPrice)
	require.Equal(t, 0.04, *image.ModelPrice)
	require.NotNil(t, image.OfficialPrice)
	require.Equal(t, 0.04, *image.OfficialPrice.Input)
	require.Equal(t, "per_call", image.OfficialPrice.Unit)
}

func TestFetchUterRouteUpstreamRejectsFailedPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":false,"data":[]}`))
	}))
	defer server.Close()

	_, err := FetchUterRouteUpstream(context.Background(), server.URL)
	require.ErrorContains(t, err, "success=false")
}

func TestFetchUterRouteUpstreamRejectsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
	}))
	defer server.Close()

	_, err := FetchUterRouteUpstream(context.Background(), server.URL)
	require.ErrorContains(t, err, "HTTP 502")
}

func TestDiffUterRouteUpstreamDetectsPriceAndModelChanges(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	prev := &UpstreamSnapshot{
		ProviderID: "uterroute",
		Models: []UpstreamModelRecord{
			{ModelName: "gpt-a", ModelRatio: ratio(2.5), CompletionRatio: ratio(5)},
			{ModelName: "removed-a", ModelRatio: ratio(1)},
		},
	}
	next := &UpstreamSnapshot{
		ProviderID: "uterroute",
		Models: []UpstreamModelRecord{
			{ModelName: "gpt-a", ModelRatio: ratio(3), CompletionRatio: ratio(5)},
			{ModelName: "added-a", ModelPrice: ratio(0.04)},
		},
	}
	changes := DiffUterRouteUpstream(prev, next)
	require.Len(t, changes, 3)
	byKey := map[string]UpstreamPriceChange{}
	for _, change := range changes {
		key := change.ModelID + ":" + change.Kind + ":" + change.Field
		byKey[key] = change
	}
	price := byKey["gpt-a:price_changed:model_ratio"]
	require.NotNil(t, price.Old)
	require.NotNil(t, price.New)
	require.Equal(t, 2.5, *price.Old)
	require.Equal(t, 3.0, *price.New)
	require.Contains(t, byKey, "added-a:model_added:")
	require.Contains(t, byKey, "removed-a:model_removed:")
}

func TestDiffUterRouteUpstreamIgnoresEqualRatios(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	prev := &UpstreamSnapshot{Models: []UpstreamModelRecord{{ModelName: "gpt-a", ModelRatio: ratio(2.5)}}}
	next := &UpstreamSnapshot{Models: []UpstreamModelRecord{{ModelName: "gpt-a", ModelRatio: ratio(2.5)}}}
	require.Empty(t, DiffUterRouteUpstream(prev, next))
}

func TestUterRouteChannelPricingRecordsDeriveChannelPriceFromDiscount(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute",
		PriceBasis: UpstreamPriceBasisRatioOnly,
		GroupRatio: map[string]float64{"default": 1, "openai": 0.9},
		GroupGroupRatio: map[string]map[string]float64{
			"default": {"openai": 0.6},
			"svip":    {"openai": 0.5},
		},
		Models: []UpstreamModelRecord{
			{
				ModelName: "gpt-a", ModelRatio: ratio(2.5), EnableGroups: []string{"openai"},
				CompletionRatio: ratio(5), PriceStatus: "OFFICIAL_API",
				OfficialPrice: &UpstreamPriceLine{
					Input: ratio(5), Output: ratio(25), Currency: "USD",
					Unit: "per_1m_token",
				},
			},
			{
				ModelName: "no-group", ModelRatio: ratio(1), PriceStatus: "OFFICIAL_API",
				OfficialPrice: &UpstreamPriceLine{Input: ratio(2), Output: ratio(4), Currency: "USD", Unit: "per_1m_token"},
			},
			{ModelName: "not-served", ModelRatio: ratio(1), PriceStatus: "RATIO_ONLY_NO_ABSOLUTE_PRICE"},
		},
	}
	records, err := UterRouteChannelPricingRecords(snapshot, 42, []string{"gpt-a", "no-group"}, "default")
	require.NoError(t, err)
	require.Len(t, records, 2)
	record := records[0]
	require.Equal(t, 42, record.ChannelId)
	require.Equal(t, "uterroute", record.Provider)
	require.Equal(t, "gpt-a", record.ModelName)
	// 官方价全局唯一：网关金额不得占用 official tiers，官方价由全局参考链提供。
	require.Contains(t, record.NormalizedPricing, `"tiers":null`)
	require.Contains(t, record.NormalizedPricing, `"unit":"per_1m_token"`)
	require.NotContains(t, record.NormalizedPricing, `"OFFICIAL_API"`)

	// ④渠道售价 = ②渠道原价 × 上游分组折扣（Dreamrouter 上游即真实美元），
	// 不含充值成本率，也不再除 USD汇率。channelSaleUSD 保留恒等映射用于锁定口径。
	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &official))
	require.NotNil(t, official.ChannelPrice)
	require.NotNil(t, official.ChannelPrice.InputPerMillionUSD)
	require.NotNil(t, official.ChannelPrice.OutputPerMillionUSD)
	assert.InDelta(t, channelSaleUSD(3), official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, channelSaleUSD(15), official.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9)
	require.Contains(t, record.NormalizedPricing, `"discount_ratio":0.6`)
	require.Contains(t, record.NormalizedPricing, `"discount_model_group":"openai"`)
	require.NotEmpty(t, record.InternalPricing)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(record.InternalPricing, &internal))
	require.NotNil(t, internal.InputUSDPerMillion)
	require.NotNil(t, internal.OutputUSDPerMillion)
	// 默认 1.10 加价已移除：优特价 = 渠道折扣价（0.6 × 官方价）。
	assert.InDelta(t, 3, internal.InputUSDPerMillion.Float64(), 1e-9)
	assert.InDelta(t, 15, internal.OutputUSDPerMillion.Float64(), 1e-9)
	require.Contains(t, record.InternalPricing, `"source":"uterroute-discount"`)

	// A model without an upstream discount group never guesses a channel price.
	noGroup := records[1]
	require.Empty(t, noGroup.InternalPricing)
	require.Contains(t, noGroup.NormalizedPricing, `"NO_UPSTREAM_DISCOUNT"`)
}

// ②优特官方价在优特-Router 的记录生成点写入，因此创建前预览（channelID=0）
// 与保存/定时同步（channelID>0）走同一个函数，两个界面不会出现一个有一个空。
func TestUterRoutePricingRecordsWriteUterOfficialPrice(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	const expr = `tier("standard", p * 2 + c * 10 + cc1h * 4)`
	snapshot := &UpstreamSnapshot{
		ProviderID:      "uterroute",
		PriceBasis:      UpstreamPriceBasisRatioOnly,
		FetchedAt:       time.Unix(1700000000, 0).UTC(),
		GroupRatio:      map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{"default": {"openai": 0.6}},
		Models: []UpstreamModelRecord{
			{
				ModelName:       "expr-model",
				BillingExpr:     expr,
				PriceStatus:     "BILLING_EXPR",
				EnableGroups:    []string{"openai"},
				ModelRatio:      ratio(2),
				CompletionRatio: ratio(10),
			},
			{
				ModelName:       "no-group-model",
				BillingExpr:     expr,
				PriceStatus:     "BILLING_EXPR",
				EnableGroups:    []string{"other"},
				ModelRatio:      ratio(2),
				CompletionRatio: ratio(10),
			},
			{
				ModelName:   "absolute-model",
				PriceStatus: "OFFICIAL_API",
				ModelRatio:  ratio(2),
				OfficialPrice: &UpstreamPriceLine{
					Input: ratio(5), Output: ratio(25), Currency: "USD", Unit: "per_1m_token",
				},
			},
		},
	}

	cases := []struct {
		name       string
		channelID  int
		modelNames []string
	}{
		{name: "创建前预览", channelID: 0, modelNames: []string{"expr-model", "no-group-model", "absolute-model"}},
		{name: "保存渠道", channelID: 42, modelNames: []string{"expr-model", "no-group-model", "absolute-model"}},
	}
	// 优特-Router 的③ Dreamrouter目录价与②同源首档，不乘充值成本率与汇率
	// （《优特-Router 价格名字与规则重定义 2026-12-09》§2：③ 数值 = ②）。
	// 换算因子只作用于⑤ Router采购价，因此这里必须断言 ③ 等于首档原值。
	channelFactor, err := currentUterAPICreditChannelFactorForProvider("uterroute")
	require.NoError(t, err)
	require.Positive(t, channelFactor.InexactFloat64())
	wantChannelOriginalInput := 2.0
	wantAbsoluteOriginalInput := 5.0

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			records, err := UterRouteChannelPricingRecordsWithMapping(
				snapshot, tc.channelID, tc.modelNames, "default", "",
			)
			require.NoError(t, err)
			require.Len(t, records, len(tc.modelNames))
			byName := make(map[string]model.ChannelOfficialPricingRecord, len(records))
			for _, record := range records {
				byName[record.ModelName] = record
			}

			for _, name := range []string{"expr-model", "no-group-model"} {
				record := byName[name]
				var official model.ChannelOfficialPricing
				require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &official))
				require.NotNil(t, official.CardOriginalPrice, "%s: ②优特官方价必须落库", name)
				require.NotNil(t, official.CardOriginalPrice.InputPerMillionUSD)
				assert.InDelta(t, 2, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
				require.NotNil(t, official.CardOriginalPrice.CreateCache1hPerMillionUSD)
				assert.InDelta(t, 4, official.CardOriginalPrice.CreateCache1hPerMillionUSD.Float64(), 1e-9)
				require.NotNil(t, official.ChannelOriginalPrice, "%s: ③渠道原价必须落库", name)
				require.NotNil(t, official.ChannelOriginalPrice.InputPerMillionUSD)
				assert.InDelta(t, wantChannelOriginalInput,
					official.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
				// L1 保真镜像必须随行落库：模式、稀疏维度与 JSONPath 来源缺一
				// 不可，展示层与审计都只读这份原语镜像。
				require.NotEmpty(t, official.MirrorSpec, "%s: L1 镜像规范必须落库", name)
				var mirrorSpec UterRouteMirrorModelSpec
				require.NoError(t, common.UnmarshalJsonStr(string(official.MirrorSpec), &mirrorSpec))
				require.Equal(t, name, mirrorSpec.ModelName)
				require.NotEmpty(t, mirrorSpec.Mode)
				require.NotEmpty(t, mirrorSpec.Dimensions)
				for _, dimension := range mirrorSpec.Dimensions {
					require.True(t, dimension.Present, "%s/%s", name, dimension.Key)
					require.NotEmpty(t, dimension.Source, "%s/%s 缺 JSONPath 来源", name, dimension.Key)
				}
			}
			// 无折扣组会进 NEEDS_REVIEW，但②属官方参考，不能被审核状态隐藏。
			var review model.ChannelOfficialPricing
			require.NoError(t, common.UnmarshalJsonStr(byName["no-group-model"].NormalizedPricing, &review))
			assert.True(t, review.NeedsReview)
			require.NotNil(t, review.CardOriginalPrice)

			// 绝对价行没有 billing_expr，但同一行有合法 official_price：
			// ②必须取该同源首档，③也必须一起生成；①官网官方价仍留空。
			var absolute model.ChannelOfficialPricing
			require.NoError(t, common.UnmarshalJsonStr(byName["absolute-model"].NormalizedPricing, &absolute))
			require.NotNil(t, absolute.CardOriginalPrice)
			require.NotNil(t, absolute.CardOriginalPrice.InputPerMillionUSD)
			assert.InDelta(t, 5, absolute.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			require.NotNil(t, absolute.ChannelOriginalPrice)
			require.NotNil(t, absolute.ChannelOriginalPrice.InputPerMillionUSD)
			assert.InDelta(t, wantAbsoluteOriginalInput,
				absolute.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			assert.Empty(t, absolute.Tiers)
		})
	}
}

func TestUterRouteDiscountForModelFallsBackToGroupRatio(t *testing.T) {
	snapshot := &UpstreamSnapshot{
		GroupRatio:      map[string]float64{"claude": 0.75},
		GroupGroupRatio: map[string]map[string]float64{"default": {}},
	}
	discount, group, ok := UterRouteDiscountForModel(snapshot, UpstreamModelRecord{EnableGroups: []string{"claude"}}, "default")
	require.True(t, ok)
	require.Equal(t, 0.75, discount)
	require.Equal(t, "claude", group)

	discount, _, ok = UterRouteDiscountForModel(snapshot, UpstreamModelRecord{EnableGroups: []string{"claude"}}, "svip")
	require.True(t, ok)
	require.Equal(t, 0.75, discount)
}

func TestUterRouteMultipleEnableGroupsAmbiguous(t *testing.T) {
	// Two enabled groups resolve to different settlement ratios for this
	// channel. The catalog gives no evidence which one is the real settlement
	// group, so the discount must NOT be guessed (e.g. by taking the lowest):
	// doing so would misstate purchase cost and margin. Order must not matter.
	snapshot := &UpstreamSnapshot{
		GroupRatio: map[string]float64{},
		GroupGroupRatio: map[string]map[string]float64{
			"default": {"claude": 0.6, "claude-aws": 0.9},
		},
	}
	for _, groups := range [][]string{
		{"claude-aws", "claude"},
		{"claude", "claude-aws"},
	} {
		_, _, ok := UterRouteDiscountForModel(snapshot, UpstreamModelRecord{EnableGroups: groups}, "default")
		require.False(t, ok, "ambiguous settlement group must require review, not be guessed")
	}

	// A flat fallback table with one clean ratio must not rescue an ambiguous
	// group-group result: the authoritative table is unusable, so the real
	// settlement group remains unproven.
	snapshot.GroupRatio = map[string]float64{"claude": 0.6, "claude-aws": 0.6}
	_, _, ok := UterRouteDiscountForModel(snapshot, UpstreamModelRecord{EnableGroups: []string{"claude", "claude-aws"}}, "default")
	require.False(t, ok, "flat fallback must not override an ambiguous group-group table")
}

func TestUterRouteAutoGroupChainIsAuthoritative(t *testing.T) {
	// The pricing card resolves a model through the auto-group chain in a
	// fixed order. Even when the model enables several groups with different
	// ratios, the first chain hit wins regardless of upstream enable_groups
	// order; this is the Uter default-group settlement identity.
	snapshot := &UpstreamSnapshot{
		AutoGroups: []string{"openai-image", "openai"},
		GroupRatio: map[string]float64{},
		GroupGroupRatio: map[string]map[string]float64{
			"default": {"openai-image": 0.75, "openai": 0.6},
		},
	}
	for _, groups := range [][]string{
		{"openai", "openai-image"},
		{"openai-image", "openai"},
	} {
		discount, modelGroup, ok := UterRouteDiscountForModel(snapshot, UpstreamModelRecord{EnableGroups: groups}, "default")
		require.True(t, ok, "auto-group chain must resolve the discount deterministically")
		require.Equal(t, 0.75, discount, "first auto-group hit wins, not the cheapest enabled group")
		require.Equal(t, "openai-image", modelGroup)
	}
}

func TestUterRouteAutoGroupChainFallsBackWithoutSearchingLaterGroups(t *testing.T) {
	// 首个交集分组在 group_group_ratio 缺项时允许回退到 group_ratio，但不得
	// 继续向后寻找更便宜的分组。
	snapshot := &UpstreamSnapshot{
		AutoGroups:      []string{"vip", "default"},
		GroupRatio:      map[string]float64{"vip": 0.5, "default": 0.8},
		GroupGroupRatio: map[string]map[string]float64{"default": {"default": 0.8}},
	}
	for _, groups := range [][]string{
		{"default", "vip"},
		{"vip", "default"},
	} {
		discount, modelGroup, ok := UterRouteDiscountForModel(
			snapshot, UpstreamModelRecord{EnableGroups: groups}, "default",
		)
		require.True(t, ok)
		require.Equal(t, 0.5, discount)
		require.Equal(t, "vip", modelGroup)
	}
}

func TestUterRouteAutoGroupChainFailsClosedOnUnusableFirstHit(t *testing.T) {
	snapshot := &UpstreamSnapshot{
		AutoGroups:      []string{"bad", "fallback"},
		GroupRatio:      map[string]float64{"fallback": 0.6},
		GroupGroupRatio: map[string]map[string]float64{"default": {"bad": 0}},
	}
	_, _, ok := UterRouteDiscountForModel(
		snapshot, UpstreamModelRecord{EnableGroups: []string{"fallback", "bad"}}, "default",
	)
	require.False(t, ok, "an unusable first chain hit must not fall through to a cheaper group")
}

func TestUterRouteAutoGroupChainFailsClosedWhenFirstHitHasNoRatioEntry(t *testing.T) {
	// The first auto-group hit is authoritative even when BOTH ratio tables
	// omit it. A later enabled group with a published ratio must never be used
	// as a substitute: that would be the forbidden "guess a cheaper group".
	snapshot := &UpstreamSnapshot{
		AutoGroups:      []string{"primary", "fallback"},
		GroupRatio:      map[string]float64{"fallback": 0.6},
		GroupGroupRatio: map[string]map[string]float64{"default": {"fallback": 0.5}},
	}
	_, _, ok := UterRouteDiscountForModel(
		snapshot, UpstreamModelRecord{EnableGroups: []string{"fallback", "primary"}}, "default",
	)
	require.False(t, ok, "a first chain hit without any ratio entry must fail closed, not fall through")
}

func TestUterRouteSyncUsesAutoGroupChainAfterDataLayerFixIsOverwritten(t *testing.T) {
	// A data-layer-only fix collapses enable_groups to one group, but the next
	// upstream sync restores the upstream's multi-group list. Production sync
	// must still resolve through the auto-group chain, so a repeated sync can
	// never reintroduce the ambiguous/cheaper-group price. This is the exact
	// regression behind channel 1247 → 1248.
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute",
		PriceBasis: UpstreamPriceBasisRatioOnly,
		AutoGroups: []string{"openai-image", "openai"},
		GroupRatio: map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{
			"default": {"openai-image": 0.75, "openai": 0.6},
		},
		Models: []UpstreamModelRecord{
			{
				ModelName:    "gpt-image-2.5-flare",
				ModelRatio:   ratio(1),
				EnableGroups: []string{"openai", "openai-image"},
				PriceStatus:  "OFFICIAL_API",
				OfficialPrice: &UpstreamPriceLine{
					Input: ratio(5), Output: ratio(25), Currency: "USD", Unit: "per_1m_token",
				},
			},
		},
	}
	records, err := UterRouteChannelPricingRecords(
		snapshot, 1248, []string{"gpt-image-2.5-flare"}, "default",
	)
	require.NoError(t, err)
	require.Len(t, records, 1)
	record := records[0]
	require.NotContains(t, record.NormalizedPricing, `"needs_review":true`)
	require.Contains(t, record.NormalizedPricing, `"discount_ratio":0.75`)
	require.Contains(t, record.NormalizedPricing, `"discount_model_group":"openai-image"`)
	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &official))
	require.NotNil(t, official.ChannelPrice)
	require.NotNil(t, official.ChannelPrice.InputPerMillionUSD)
	assert.InDelta(t, channelSaleUSD(3.75), official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
}

func TestUterRouteDiscountSelectionIgnoresEnableGroupOrder(t *testing.T) {
	// Equal ratios across enabled groups are unambiguous: every candidate
	// resolves to the same price, so ordering still cannot change the result.
	snapshot := &UpstreamSnapshot{
		GroupRatio: map[string]float64{},
		GroupGroupRatio: map[string]map[string]float64{
			"default": {"claude": 0.6, "claude-aws": 0.6},
		},
	}
	for _, groups := range [][]string{
		{"claude-aws", "claude"},
		{"claude", "claude-aws"},
	} {
		discount, modelGroup, ok := UterRouteDiscountForModel(snapshot, UpstreamModelRecord{EnableGroups: groups}, "default")
		require.True(t, ok)
		assert.Equal(t, 0.6, discount)
		assert.Equal(t, "claude", modelGroup)
	}
}

// TestUterRouteDiscountGroupChangeIsChannelIsolated verifies that changing
// one channel's upstream billing group never changes another channel's
// discount. Discounts are stored as a per-channel map; a shared/global value
// would leak one channel's purchase cost into every other channel.
func TestUterRouteDiscountGroupChangeIsChannelIsolated(t *testing.T) {
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })

	common.OptionMap[UterRouteDiscountGroupOptionKey] = `{"7":"vip","8":"default"}`
	require.Equal(t, "vip", GetUterRouteDiscountGroup(7))
	require.Equal(t, "default", GetUterRouteDiscountGroup(8))

	// Simulate an operator changing only channel 7.
	var groups map[string]string
	require.NoError(t, common.UnmarshalJsonStr(common.OptionMap[UterRouteDiscountGroupOptionKey], &groups))
	groups["7"] = "svip"
	encoded, err := common.Marshal(groups)
	require.NoError(t, err)
	common.OptionMap[UterRouteDiscountGroupOptionKey] = string(encoded)

	require.Equal(t, "svip", GetUterRouteDiscountGroup(7))
	require.Equal(t, "default", GetUterRouteDiscountGroup(8), "channel 8 must be unaffected")
	require.Equal(t, UterRouteDiscountGroupDefault, GetUterRouteDiscountGroup(99), "unset channel keeps the default")
}

func TestUterRouteDiscountRejectsInvalidRatios(t *testing.T) {
	snapshot := &UpstreamSnapshot{
		GroupRatio:      map[string]float64{},
		GroupGroupRatio: map[string]map[string]float64{"default": {"bad": 0}},
	}
	_, _, ok := UterRouteDiscountForModel(snapshot, UpstreamModelRecord{EnableGroups: []string{"bad"}}, "default")
	require.False(t, ok, "zero ratio must not enter the pricing path")
}

func TestFetchUterRouteUpstreamStripsCompatibleVersionPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/pricing", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(uterRoutePricingFixture))
	}))
	defer server.Close()

	snapshot, err := FetchUterRouteUpstream(context.Background(), server.URL+"/v1")
	require.NoError(t, err)
	require.Len(t, snapshot.Models, 2)
	require.Equal(t, server.URL+"/api/pricing", snapshot.SourceEndpoint)
}

func TestUterRouteExprPriceLineDerivesStandardTier(t *testing.T) {
	line, status := uterRouteExprPriceLine(
		`len <= 272000 ? tier("standard", p * 2 + c * 10 + cr * 0.1 + cc * 2.5) : tier("long_context", p * 4 + c * 15)`,
	)
	require.Equal(t, "DERIVED_FROM_EXPR", status)
	require.NotNil(t, line)
	require.NotNil(t, line.Input)
	require.InDelta(t, 2, *line.Input, 0.0001)
	require.InDelta(t, 10, *line.Output, 0.0001)
	require.InDelta(t, 0.1, *line.CacheRead, 0.0001)
	require.InDelta(t, 2.5, *line.CacheWrite, 0.0001)

	media, status := uterRouteExprPriceLine(`(duration > 0 ? duration : 5) * 0.116417925`)
	require.Equal(t, "DERIVED_FROM_EXPR", status)
	require.NotNil(t, media)
	require.True(t, media.PerSecond)
	require.InDelta(t, 0.116417925, *media.Input, 0.0000001)
}

func TestUterRouteOfficialLinePrefersExpressionThenPriceThenRatio(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	item := UpstreamModelRecord{
		ModelName: "gpt-a", ModelRatio: ratio(2.5), ModelPrice: ratio(0.04), QuotaType: 0,
		BillingExpr: `tier("base", p * 3 + c * 6)`,
	}
	line, status := uterRouteOfficialLine(item, nil)
	require.Equal(t, "DERIVED_FROM_EXPR", status)
	require.NotNil(t, line)
	require.Equal(t, 3.0, *line.Input)
	require.Equal(t, 6.0, *line.Output)

	item.BillingExpr = ""
	item.QuotaType = 1
	line, status = uterRouteOfficialLine(item, nil)
	require.Equal(t, "OFFICIAL_API", status)
	require.Equal(t, "per_call", line.Unit)
	require.Equal(t, 0.04, *line.Input)
}

func TestUterRouteOfficialLineMarksHistoricalSnapshot(t *testing.T) {
	legacy := map[string]UterRouteModelRow{
		"legacy-a": {UpstreamName: "legacy-a", Official: UterRoutePriceLine{Input: 2, Output: 4}},
	}
	line, status := uterRouteOfficialLine(UpstreamModelRecord{ModelName: "legacy-a"}, legacy)
	require.Equal(t, "HISTORICAL_SNAPSHOT", status)
	require.NotNil(t, line)
	require.Equal(t, 2.0, *line.Input)
}

// withReferenceBillingAuthorization pins the global option for a single test
// and restores the whole map afterwards. It clones under the same mutex the
// production reader uses, so it is safe even when OptionMap starts nil.
// Tests using it must not call t.Parallel.
// value == "" removes the key (the default-authorized state).
func withReferenceBillingAuthorization(t *testing.T, value string) {
	t.Helper()
	key := UterRouteReferencePriceBillingOption
	common.OptionMapRWMutex.Lock()
	previous := common.OptionMap
	clone := make(map[string]string, len(previous)+1)
	for k, v := range previous {
		clone[k] = v
	}
	if value == "" {
		delete(clone, key)
	} else {
		clone[key] = value
	}
	common.OptionMap = clone
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		common.OptionMap = previous
		common.OptionMapRWMutex.Unlock()
	})
}

func TestUterRouteRatioDerivedPriceStaysReviewOnly(t *testing.T) {
	withReferenceBillingAuthorization(t, "false")
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		GroupRatio:      map[string]float64{"openai": 0.6},
		GroupGroupRatio: map[string]map[string]float64{},
	}
	item := UpstreamModelRecord{
		ModelName: "ratio-only", EnableGroups: []string{"openai"},
		PriceStatus: "DERIVED_FROM_RATIOS",
		OfficialPrice: &UpstreamPriceLine{
			Input: ratio(5), Output: ratio(25), Currency: "USD", Unit: "per_1m_token",
		},
	}
	view, internal := uterRouteChannelOfficialPricing(snapshot, item, 100, "default")
	// 官方价全局唯一：网关倍率不得占用 official tiers，官方价由全局参考链提供。
	require.Empty(t, view.Tiers, "gateway ratio quote must not occupy the official tier")
	require.Equal(t, "RATIO_ONLY", view.PriceKind)
	require.NotNil(t, view.ChannelPrice)
	require.Equal(t, 3.0, view.ChannelPrice.InputPerMillionUSD.Float64())
	require.True(t, view.NeedsReview, "ratio-derived prices must not auto-enable billing")
	require.Contains(t, view.ReviewReasons, "DERIVED_FROM_RATIOS")
	require.Contains(t, view.ReviewReasons, "REFERENCE_PRICE_BILLING_NOT_AUTHORIZED")
	require.Equal(t, "uterroute-ratio-reference", view.Source)
	require.NotEmpty(t, internal, "待核行仍须保留⑥定价契约；自动计费由 pricing_status 阻断")
}

func TestUterRouteReferencePriceAuthorizationRejectsInvalidValue(t *testing.T) {
	// A typo in the option must never silently authorize reconstructed prices.
	// Only an explicitly recognized value may override the documented default.
	withReferenceBillingAuthorization(t, "yes-please")
	ratio := 5.0
	snapshot := &UpstreamSnapshot{
		GroupRatio:      map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{"default": {"gemini": 0.6}},
	}
	item := UpstreamModelRecord{
		ModelName: "ratio-typo", EnableGroups: []string{"gemini"},
		PriceStatus: "DERIVED_FROM_RATIOS",
		OfficialPrice: &UpstreamPriceLine{
			Input: &ratio, Currency: "USD", Unit: "per_1m_token",
		},
	}
	view, internal := uterRouteChannelOfficialPricing(snapshot, item, 100, "default")
	require.True(t, view.NeedsReview, "unrecognized authorization value must fail closed")
	require.Contains(t, view.ReviewReasons, "REFERENCE_PRICE_BILLING_NOT_AUTHORIZED")
	require.NotEmpty(t, internal, "非法授权值只阻断计费，不能抹掉⑥定价契约")
}

func TestDiffUterRouteUpstreamDetectsDiscountGroupChanges(t *testing.T) {
	prev := &UpstreamSnapshot{
		ProviderID: "uterroute", PricingVersion: "v1",
		GroupRatio:      map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{"default": {"claude": 0.6}},
		AutoGroups:      []string{"default"},
		Models: []UpstreamModelRecord{{
			ModelName: "claude-a", EnableGroups: []string{"claude"},
		}},
	}
	next := &UpstreamSnapshot{
		ProviderID: "uterroute", PricingVersion: "v2",
		GroupRatio:      map[string]float64{"default": 1, "vip": 0.5},
		GroupGroupRatio: map[string]map[string]float64{"default": {"claude": 0.7}},
		AutoGroups:      []string{"vip"},
		Models: []UpstreamModelRecord{{
			ModelName: "claude-a", EnableGroups: []string{"claude", "vip"},
		}},
	}
	changes := DiffUterRouteUpstream(prev, next)
	fields := map[string]bool{}
	for _, change := range changes {
		fields[change.Field] = true
	}
	require.True(t, fields["group_ratio"], "group ratio change must be auditable")
	require.True(t, fields["group_group_ratio"], "group override change must be auditable")
	require.True(t, fields["auto_groups"], "auto group chain change must be auditable")
	require.True(t, fields["enable_groups"], "model group change must be auditable")
}

func TestAppendUterRouteUpstreamHistoryIsIdempotent(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })

	change := UpstreamPriceChange{
		ProviderID: "uterroute", ModelID: "model-a", Kind: "price_changed",
		Field: "input", PricingVersion: "v1", DetectedAt: time.Now(),
	}
	require.NoError(t, AppendUterRouteUpstreamHistory("uterroute", []UpstreamPriceChange{change}))
	change.DetectedAt = time.Now().Add(time.Hour)
	require.NoError(t, AppendUterRouteUpstreamHistory("uterroute", []UpstreamPriceChange{change}))

	history := LoadUterRouteUpstreamHistory()
	require.NotNil(t, history)
	require.Len(t, history.Entries, 1, "a retried sync must not duplicate a logical change")
}

func TestUterRouteChannelExpressionPricingAdaptsTaskProbes(t *testing.T) {
	// 任务插件模型结算时不带请求 Body；生产落库路径必须把探测条件从
	// param()/header() 改写成用量事实，否则 1080P 会静默按 720P 收费。
	encoded, ok := uterRouteChannelExpressionPricing(
		wan3VideoProbeExpr, "wan3.0-video", "default", "wan", 0.5,
	)
	require.True(t, ok)
	var pricing model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(encoded, &pricing))
	require.NotContains(t, pricing.BillingExpr, "param(")
	require.Contains(t, pricing.BillingExpr, `u("resolution")`)
	_, err := billingexpr.CompileFromCache(pricing.BillingExpr)
	require.NoError(t, err)
}

func TestPruneHiddenUterRouteModelNamesResolvesMappingAliases(t *testing.T) {
	kept, dropped := pruneHiddenUterRouteModelNames(
		[]string{"hidden-direct", "hidden-alias", "kept-alias", "kept-direct"},
		[]string{"hidden-direct", "hidden-upstream"},
		`{"hidden-alias":"hidden-upstream","kept-alias":"kept-upstream"}`,
	)
	require.Equal(t, []string{"kept-alias", "kept-direct"}, kept)
	require.Equal(t, []string{"hidden-direct", "hidden-alias"}, dropped)
}

func TestSetUterRouteDiscountGroupIsConcurrencySafe(t *testing.T) {
	setupBatchPricingDB(t)
	previous := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previous })

	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 1; i <= 20; i++ {
		wg.Add(1)
		go func(channelID int) {
			defer wg.Done()
			errs <- SetUterRouteDiscountGroup(channelID, "vip")
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}

	groups := map[string]string{}
	require.NoError(t, common.UnmarshalJsonStr(common.GetOption(UterRouteDiscountGroupOptionKey), &groups))
	require.Len(t, groups, 20, "concurrent writes must not lose another channel's group")
	for i := 1; i <= 20; i++ {
		require.Equal(t, "vip", groups[fmt.Sprintf("%d", i)])
	}
}

func TestNormalizeParityRowsForUterRouteMapping(t *testing.T) {
	rows := []model.ChannelModelPricing{
		{ModelName: "alias-a"},
		{ModelName: "raw-b"},
	}
	normalized := normalizeParityRowsForModelMapping(rows, `{"alias-a":"upstream-a"}`)
	require.Equal(t, "upstream-a", normalized[0].ModelName)
	require.Equal(t, "raw-b", normalized[1].ModelName)
	require.Equal(t, "alias-a", rows[0].ModelName, "the source rows must stay untouched")
}

func TestDiffUterRouteUpstreamDetectsBillingExpressionChange(t *testing.T) {
	prev := &UpstreamSnapshot{Models: []UpstreamModelRecord{{
		ModelName: "gpt-a", BillingMode: "tiered_expr", BillingExpr: `tier("base", p * 1)`,
	}}}
	next := &UpstreamSnapshot{Models: []UpstreamModelRecord{{
		ModelName: "gpt-a", BillingMode: "tiered_expr", BillingExpr: `tier("base", p * 2)`,
	}}}
	changes := DiffUterRouteUpstream(prev, next)
	require.Len(t, changes, 1)
	require.Equal(t, "rule_changed", changes[0].Kind)
	require.Equal(t, "billing_expr", changes[0].Field)
	require.Contains(t, changes[0].OldText, "p * 1")
	require.Contains(t, changes[0].NewText, "p * 2")
}

func TestUterRouteHistoricalSnapshotStaysReviewOnly(t *testing.T) {
	withReferenceBillingAuthorization(t, "false")
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		GroupRatio:      map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{"default": {"openai": 0.6}},
	}
	item := UpstreamModelRecord{
		ModelName: "seedance", EnableGroups: []string{"openai"},
		PriceStatus: "HISTORICAL_SNAPSHOT",
		OfficialPrice: &UpstreamPriceLine{
			Input: ratio(2), Output: ratio(4), Currency: "USD", Unit: "per_1m_token",
		},
	}
	view, internal := uterRouteChannelOfficialPricing(snapshot, item, 100, "default")
	require.Empty(t, view.Tiers, "historical snapshot must not occupy the official tier")
	require.Equal(t, 1.2, view.ChannelPrice.InputPerMillionUSD.Float64())
	require.True(t, view.NeedsReview, "historical prices must not auto-enable billing")
	require.Contains(t, view.ReviewReasons, "HISTORICAL_SNAPSHOT")
	require.Contains(t, view.ReviewReasons, "REFERENCE_PRICE_BILLING_NOT_AUTHORIZED")
	require.Contains(t, view.Source, "historical")
	require.NotEmpty(t, internal, "历史快照待核行也要保留⑥定价契约")
}

// 2026-11-28 起参考价计费默认 fail-closed：只有显式 truthy 配置才授权
// ratio 推导 / 历史快照参考价计费（ratio * $2/1M 是网关自身计费基准）。
// 授权后这些行可计费，但来源原因仍保留供审计。
func TestUterRouteReferencePricesBillWhenAuthorized(t *testing.T) {
	for _, optionValue := range []string{"true", "1", "yes", "on"} {
		t.Run("option="+optionValue, func(t *testing.T) {
			withReferenceBillingAuthorization(t, optionValue)

			ratio := func(v float64) *float64 { return &v }
			snapshot := &UpstreamSnapshot{
				GroupRatio:      map[string]float64{"default": 1},
				GroupGroupRatio: map[string]map[string]float64{"default": {"gemini": 0.6}},
			}
			for _, status := range []string{"DERIVED_FROM_RATIOS", "HISTORICAL_SNAPSHOT"} {
				item := UpstreamModelRecord{
					ModelName: "ref-" + status, EnableGroups: []string{"gemini"},
					PriceStatus: status,
					OfficialPrice: &UpstreamPriceLine{
						Input: ratio(5), Output: ratio(25), Currency: "USD", Unit: "per_1m_token",
					},
				}
				view, internal := uterRouteChannelOfficialPricing(snapshot, item, 100, "default")
				require.False(t, view.NeedsReview, "%s must be billable once authorized", status)
				require.NotEmpty(t, internal, "%s must carry an auto sale price once authorized", status)
				require.NotContains(t, view.ReviewReasons, "REFERENCE_PRICE_BILLING_NOT_AUTHORIZED")
				require.Contains(t, view.ReviewReasons, status, "provenance must stay visible for audit")
				require.Equal(t, 3.0, view.ChannelPrice.InputPerMillionUSD.Float64())
			}
		})
	}
}

// 参考价默认 fail-closed（2026-11-28 业务授权反转）：未显式授权时，ratio 推导
// 与历史快照参考价必须保持待审，不得自动计费。只有显式 truthy 配置才授权。
func TestUterRouteSyncRequiresExplicitReferencePriceAuthorization(t *testing.T) {
	withReferenceBillingAuthorization(t, "")

	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute", PriceBasis: UpstreamPriceBasisRatioOnly,
		GroupRatio:      map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{"default": {"gemini": 0.6}},
		Models: []UpstreamModelRecord{
			{
				ModelName: "gemini-3.5-flash", EnableGroups: []string{"gemini"},
				PriceStatus: "DERIVED_FROM_RATIOS", ModelRatio: ratio(0.75),
				OfficialPrice: &UpstreamPriceLine{Input: ratio(1.5), Output: ratio(9), Currency: "USD", Unit: "per_1m_token"},
			},
			{
				ModelName: "seedance-2.0", EnableGroups: []string{"gemini"},
				PriceStatus:   "HISTORICAL_SNAPSHOT",
				OfficialPrice: &UpstreamPriceLine{Input: ratio(6.9), Output: ratio(6.9), Currency: "USD", Unit: "per_1m_token"},
			},
		},
	}
	records, err := UterRouteChannelPricingRecords(snapshot, 1249, []string{"gemini-3.5-flash", "seedance-2.0"}, "default")
	require.NoError(t, err)
	require.Len(t, records, 2)
	for _, rec := range records {
		require.Contains(t, rec.NormalizedPricing, "REFERENCE_PRICE_BILLING_NOT_AUTHORIZED",
			"%s 未授权参考价必须保持待审", rec.ModelName)
		require.NotEmpty(t, rec.InternalPricing, "%s 未授权时仍需保留⑥定价契约", rec.ModelName)
		require.Equal(t, model.ChannelPricingStatusNeedsReview,
			model.IncomingChannelPricingStatus(rec), "%s 未授权参考价必须保持 needs_review", rec.ModelName)
	}
}

// 显式 truthy 配置仍可授权参考价计费（反转只改缺省，不改显式授权能力）。
func TestUterRouteSyncHonorsExplicitReferencePriceAuthorization(t *testing.T) {
	withReferenceBillingAuthorization(t, "true")

	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute", PriceBasis: UpstreamPriceBasisRatioOnly,
		GroupRatio:      map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{"default": {"gemini": 0.6}},
		Models: []UpstreamModelRecord{
			{
				ModelName: "gemini-3.5-flash", EnableGroups: []string{"gemini"},
				PriceStatus: "DERIVED_FROM_RATIOS", ModelRatio: ratio(0.75),
				OfficialPrice: &UpstreamPriceLine{Input: ratio(1.5), Output: ratio(9), Currency: "USD", Unit: "per_1m_token"},
			},
		},
	}
	records, err := UterRouteChannelPricingRecords(snapshot, 1249, []string{"gemini-3.5-flash"}, "default")
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.NotEmpty(t, records[0].InternalPricing, "显式授权后参考价应可计费")
	require.NotContains(t, records[0].NormalizedPricing, "REFERENCE_PRICE_BILLING_NOT_AUTHORIZED")
}

func TestUterRouteExpressionKeepsAllTiersAndParksRatioReference(t *testing.T) {
	withReferenceBillingAuthorization(t, "false")
	ratio := func(v float64) *float64 { return &v }
	expr := `len <= 200000 ? tier("standard", p * 1.25 + c * 10 + cr * 0.13) : tier("long", p * 2.5 + c * 15 + cr * 0.25)`
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute", PriceBasis: UpstreamPriceBasisRatioOnly,
		GroupRatio:      map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{"default": {"openai": 0.6}},
		Models: []UpstreamModelRecord{
			{
				ModelName: "tiered", EnableGroups: []string{"openai"}, PriceStatus: "BILLING_EXPR",
				BillingExpr: expr,
				OfficialPrice: &UpstreamPriceLine{
					Input: ratio(1.25), Output: ratio(10), CacheRead: ratio(0.13),
					Currency: "USD", Unit: "per_1m_token",
				},
			},
			{
				ModelName: "ratio-only", EnableGroups: []string{"openai"}, PriceStatus: "DERIVED_FROM_RATIOS",
				ModelRatio: ratio(2), OfficialPrice: &UpstreamPriceLine{Input: ratio(4), Output: ratio(8), Currency: "USD", Unit: "per_1m_token"},
			},
		},
	}
	records, err := UterRouteChannelPricingRecords(snapshot, 7, []string{"tiered", "ratio-only"}, "default")
	require.NoError(t, err)
	require.Len(t, records, 2)

	require.Contains(t, records[0].InternalPricing, `"mode":"tiered_expr"`)
	require.Contains(t, records[0].InternalPricing, `tier(\"standard\"`)
	require.Contains(t, records[0].InternalPricing, `tier(\"long\"`)
	// The discount must scale every coefficient in every tier, not wrap the
	// whole expression in a multiplier (which would be non-executable for
	// fixed-charge rules and could leave a branch unscaled). Verify the real
	// computed result instead of asserting an implementation-specific string.
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].InternalPricing, &internal))
	// 默认加价已移除：优特价 = 上游折扣 0.6（不再 ×1.1）。
	assertExprScaledBy(t, expr, internal.BillingExpr, 0.6,
		billingexpr.TokenParams{P: 1000, C: 500, Len: 1000},
		billingexpr.TokenParams{P: 1000, C: 500, Len: 300000})
	require.NotContains(t, records[0].NormalizedPricing, `"needs_review":true`)
	// 官方价全局唯一：表达式系数只保留在 billing_expr，官方价字段留给全局参考链。
	require.Contains(t, records[0].NormalizedPricing, `"tiers":null`)

	require.NotEmpty(t, records[1].InternalPricing, "ratio-derived rows keep the ⑥ contract")
	require.Equal(t, model.ChannelPricingStatusNeedsReview, model.IncomingChannelPricingStatus(records[1]))
	require.Contains(t, records[1].NormalizedPricing, `"needs_review":true`)
	require.Contains(t, records[1].NormalizedPricing, `"REFERENCE_PRICE_BILLING_NOT_AUTHORIZED"`)
	require.Contains(t, records[1].NormalizedPricing, `"price_kind":"RATIO_ONLY"`)
	require.Contains(t, records[1].NormalizedPricing, `"tiers":null`)
	require.Contains(t, records[1].NormalizedPricing, `"channel_price"`)
}

// assertExprScaledBy proves that `scaled` computes `base * factor` for every
// supplied usage probe. This is a semantic assertion: it catches a discount
// applied to only one tier/branch, which a string-contains check cannot.
func assertExprScaledBy(t *testing.T, baseExpr, scaledExpr string, factor float64, probes ...billingexpr.TokenParams) {
	t.Helper()
	require.NotEmpty(t, scaledExpr)
	require.True(t, NormalizeUpstreamExpression(scaledExpr).Executable,
		"scaled expression must be executable: %s", NormalizeUpstreamExpression(scaledExpr).Error)
	for _, params := range probes {
		base, _, baseErr := billingexpr.RunExprWithRequest(baseExpr, params, billingexpr.RequestInput{})
		got, _, gotErr := billingexpr.RunExprWithRequest(scaledExpr, params, billingexpr.RequestInput{})
		require.NoError(t, baseErr)
		require.NoError(t, gotErr)
		require.InDelta(t, base*factor, got, math.Max(1e-6, math.Abs(base*factor)*1e-9),
			"usage %+v: base=%v scaled=%v factor=%v", params, base, got, factor)
	}
}

// TestUterRouteMixedFixedExpressionDiscountPreservesAllTerms is a regression
// test for a production defect: a billing rule that mixes a token tier with a
// fixed-charge tier had its discount applied only inside fixed(), leaving the
// token tier unscaled (overcharging short-context requests). A plain
// "(expr) * factor" wrap is not a fix — the billing engine rejects an ordinary
// multiplier on fixed expressions. Every coefficient must be scaled in place.
func TestUterRouteMixedFixedExpressionDiscountPreservesAllTerms(t *testing.T) {
	const raw = `len <= 100 ? tier("short", p * 1) : tier("long", fixed(0.05))`
	scaled, ok := scaleBillingExprByFactor(raw, 0.6)
	require.True(t, ok)
	assertExprScaledBy(t, raw, scaled, 0.6,
		billingexpr.TokenParams{P: 50, Len: 50},
		billingexpr.TokenParams{P: 300, Len: 300},
	)
	// A fixed-charge task rule multiplied by image_count must scale only the
	// fixed amount, never the request quantity.
	const taskRaw = `tier("image", fixed(0.04)) * image_count`
	taskScaled, ok := scaleBillingExprByFactor(taskRaw, 0.5)
	require.True(t, ok)
	require.Contains(t, taskScaled, "fixed(0.02)")
	require.Contains(t, taskScaled, "* image_count")
	imageCount := 2
	base, _, baseErr := billingexpr.RunExprWithRequest(taskRaw, billingexpr.TokenParams{},
		billingexpr.RequestInput{ImageCount: &imageCount})
	got, _, gotErr := billingexpr.RunExprWithRequest(taskScaled, billingexpr.TokenParams{},
		billingexpr.RequestInput{ImageCount: &imageCount})
	require.NoError(t, baseErr)
	require.NoError(t, gotErr)
	require.InDelta(t, base*0.5, got, 1e-6)
}

// TestScaleBillingExprByFactorCoverageMatrix proves every coefficient shape
// Uter Route can publish is scaled by the same factor, while thresholds and
// request quantities are left alone. It is a semantic check: each scaled rule
// must evaluate to base × factor for real request probes.
func TestScaleBillingExprByFactorCoverageMatrix(t *testing.T) {
	imageCount := 2
	duration := 8.0
	cases := []struct {
		name   string
		expr   string
		factor float64
		params billingexpr.TokenParams
		input  billingexpr.RequestInput
	}{
		{
			name: "fixed only", expr: `tier("image", fixed(0.04))`, factor: 0.5,
			input: billingexpr.RequestInput{ImageCount: &imageCount},
		},
		{
			name: "token coefficient with digit in identifier",
			expr: `cc1h * 0.2 + p * 1.25`, factor: 0.6,
			params: billingexpr.TokenParams{P: 1000, CC1h: 500},
		},
		{
			name: "bare duration coefficient", expr: `duration * 0.0746268657`, factor: 1.1,
			input: billingexpr.RequestInput{Duration: &duration},
		},
		{
			name: "parenthesized duration coefficient",
			expr: `tier("720p", (duration > 0 ? duration : 5) * 0.0895522)`, factor: 1.1,
			input: billingexpr.RequestInput{Duration: &duration},
		},
		{
			name: "per image price coefficient",
			expr: `tier("image", image_count * 3)`, factor: 0.5,
			input: billingexpr.RequestInput{ImageCount: &imageCount},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scaled, ok := scaleBillingExprByFactor(tc.expr, tc.factor)
			require.True(t, ok)
			base, _, baseErr := billingexpr.RunExprWithRequest(tc.expr, tc.params, tc.input)
			got, _, gotErr := billingexpr.RunExprWithRequest(scaled, tc.params, tc.input)
			require.NoError(t, baseErr)
			require.NoError(t, gotErr)
			require.InDelta(t, base*tc.factor, got, 1e-8, "scaled=%s", scaled)
		})
	}

	thresholdExpr := `len <= 100 ? tier("short", p * 1) : tier("long", fixed(0.05))`
	thresholdScaled, ok := scaleBillingExprByFactor(thresholdExpr, 0.6)
	require.True(t, ok)
	require.Contains(t, thresholdScaled, "len <= 100", "thresholds are not price coefficients")

	_, ok = scaleBillingExprByFactor(`len > 100 ? 1 : 0`, 0.6)
	require.False(t, ok, "an expression with no price coefficient must fail closed")
	_, ok = scaleBillingExprByFactor(`p * 1e-5`, 0.6)
	require.False(t, ok, "unsupported exponent notation must fail closed")
}

func TestUterRouteExpressionWithoutAbsoluteLineShowsDiscountedChannelPrice(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute", PriceBasis: UpstreamPriceBasisRatioOnly,
		GroupRatio:      map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{"default": {"openai": 0.6}},
		Models: []UpstreamModelRecord{{
			ModelName: "expr-only", EnableGroups: []string{"openai"}, PriceStatus: "BILLING_EXPR",
			BillingExpr: `tier("base", p * 10 + c * 50 + cr * 1)`,
			ModelRatio:  ratio(5),
		}},
	}
	records, err := UterRouteChannelPricingRecords(snapshot, 7, []string{"expr-only"}, "default")
	require.NoError(t, err)
	require.Len(t, records, 1)
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &view))
	require.NotNil(t, view.ChannelPrice)
	assert.InDelta(t, channelSaleUSD(6), view.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
	assert.InDelta(t, channelSaleUSD(30), view.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9)
	var internal model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].InternalPricing, &internal))
	assertExprScaledBy(t, `tier("base", p * 10 + c * 50 + cr * 1)`, internal.BillingExpr,
		0.6,
		billingexpr.TokenParams{P: 1000, C: 500, Len: 1000},
		billingexpr.TokenParams{P: 2000, C: 100, Len: 2000, CR: 50})
}

// Only an EXPLICIT vendor_id: 0 marks a model hidden from the upstream pricing
// page. A missing vendor_id key means the vendor is not in the upstream's
// vendors catalogue (e.g. MiniMax) — those models carry complete pricing and
// must be kept. Regression: treating a missing key as hidden dropped three
// MiniMax models and deleted their channel pricing rows on every sync.
func TestFetchUterRouteUpstreamVendorSemantics(t *testing.T) {
	payload := `{
	  "success": true,
	  "pricing_version": "fixture-v2",
	  "data": [
	    {"model_name": "visible-a", "vendor_id": 7, "quota_type": 0, "model_ratio": 1, "model_price": 0, "completion_ratio": 2},
	    {"model_name": "hidden-a", "vendor_id": 0, "quota_type": 0, "model_ratio": 37.5, "model_price": 0, "completion_ratio": 1},
	    {"model_name": "unlabelled-b", "quota_type": 0, "model_ratio": 0.15, "model_price": 0, "completion_ratio": 4,
	     "cache_storage_price": 0.5, "image_ratio": 1, "audio_ratio": 2, "icon": "Meta"}
	  ],
	  "vendors": [{"id": 7, "name": "Vendor"}],
	  "group_ratio": {"default": 1},
	  "group_group_ratio": {},
	  "auto_groups": ["default"],
	  "usable_group": {"default": ""}
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer server.Close()

	snapshot, err := FetchUterRouteUpstream(context.Background(), server.URL)
	require.NoError(t, err)
	// visible-a and unlabelled-b are kept; only explicit vendor_id: 0 is hidden.
	require.Len(t, snapshot.Models, 2)
	require.Equal(t, []string{"hidden-a"}, snapshot.ExcludedModels)

	byName := make(map[string]UpstreamModelRecord, len(snapshot.Models))
	for _, model := range snapshot.Models {
		byName[model.ModelName] = model
	}
	require.Contains(t, byName, "unlabelled-b")
	unlabelled := byName["unlabelled-b"]
	require.Zero(t, unlabelled.VendorID, "a missing vendor_id is normalized to 0, not excluded")
	require.Empty(t, unlabelled.VendorName)
	require.NotNil(t, unlabelled.CacheStoragePriceUSD)
	require.Equal(t, 0.5, *unlabelled.CacheStoragePriceUSD)
	require.NotNil(t, unlabelled.ImageRatio)
	require.Equal(t, 1.0, *unlabelled.ImageRatio)
	require.NotNil(t, unlabelled.AudioRatio)
	require.Equal(t, 2.0, *unlabelled.AudioRatio)
	require.Equal(t, "Meta", unlabelled.Icon)
}

// Regression: after a batch redirect the channel model list holds request
// names, while the upstream catalogue holds raw names. Pricing rows must be
// keyed by the request name the channel actually serves, otherwise the billing
// readiness panel reports every redirected model as "(missing)".
func TestUterRouteChannelPricingRecordsAppliesModelMapping(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute",
		PriceBasis: UpstreamPriceBasisRatioOnly,
		GroupRatio: map[string]float64{"default": 1},
		Models: []UpstreamModelRecord{
			{
				ModelName: "gpt-upstream", ModelRatio: ratio(2.5), PriceStatus: "OFFICIAL_API",
				EnableGroups: []string{"default"},
				OfficialPrice: &UpstreamPriceLine{
					Input: ratio(5), Output: ratio(25), Currency: "USD", Unit: "per_1m_token",
				},
			},
			{
				ModelName: "plain-model", ModelRatio: ratio(1), PriceStatus: "OFFICIAL_API",
				EnableGroups:  []string{"default"},
				OfficialPrice: &UpstreamPriceLine{Input: ratio(2), Output: ratio(4), Currency: "USD", Unit: "per_1m_token"},
			},
		},
	}
	mapping := `{"gpt-alias": "gpt-upstream"}`

	records, err := UterRouteChannelPricingRecordsWithMapping(
		snapshot, 42, []string{"gpt-alias", "plain-model"}, "default", mapping,
	)
	require.NoError(t, err)
	require.Len(t, records, 2, "每个渠道请求名都必须有价格行，否则计费就绪度会误报 (missing)")

	byName := map[string]model.ChannelOfficialPricingRecord{}
	for _, record := range records {
		byName[record.ModelName] = record
	}
	alias, ok := byName["gpt-alias"]
	require.True(t, ok, "重定向后的请求名应当拿到上游模型的价格行")
	require.Equal(t, 42, alias.ChannelId)
	require.Contains(t, alias.NormalizedPricing, `"input_per_million_usd":5`)
	require.Contains(t, alias.NormalizedPricing, `"output_per_million_usd":25`)
	require.NotContains(t, byName, "gpt-upstream", "原始上游名不应再作为独立价格行暴露给渠道")

	plain, ok := byName["plain-model"]
	require.True(t, ok, "没有映射的模型必须保持原名匹配")
	require.Contains(t, plain.NormalizedPricing, `"input_per_million_usd":2`)
}

func TestUterRouteChannelPricingRecordsMappingChainAndCycle(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute",
		PriceBasis: UpstreamPriceBasisRatioOnly,
		GroupRatio: map[string]float64{"default": 1},
		Models: []UpstreamModelRecord{
			{
				ModelName: "final-upstream", ModelRatio: ratio(1), PriceStatus: "OFFICIAL_API",
				EnableGroups:  []string{"default"},
				OfficialPrice: &UpstreamPriceLine{Input: ratio(7), Output: ratio(9), Currency: "USD", Unit: "per_1m_token"},
			},
		},
	}
	// A -> B -> final follows the same chain as the relay's mapping walk.
	// A cycle must not mint a bogus price row.
	mapping := `{"alias-a": "alias-b", "alias-b": "final-upstream", "loop-a": "loop-b", "loop-b": "loop-a"}`

	records, err := UterRouteChannelPricingRecordsWithMapping(
		snapshot, 7, []string{"alias-a", "loop-a"}, "default", mapping,
	)
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, "alias-a", records[0].ModelName)
	require.Contains(t, records[0].NormalizedPricing, `"input_per_million_usd":7`)
}

// Regression: an upstream tiered model whose enable_groups are absent from the
// channel's discount tables resolves to NO_UPSTREAM_DISCOUNT. The row must stay
// review-only (no auto-billing) BUT the upstream-published official price MUST
// remain visible in normalized_pricing.tiers — otherwise the channel wizard's
// "Official price" column wrongly shows "Not available" even though the
// snapshot carries a complete official_price. This repeatedly regressed because
// the NO_UPSTREAM_DISCOUNT early return skipped tier construction entirely.
func TestUterRouteNoDiscountStillKeepsOfficialTierVisible(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	// Exact shape from the reported claude-fable-5 catalogue row: a tiered
	// expression with real official coefficients and enable_groups that the
	// selected billing group's table does not contain.
	expr := `tier("base", p * 10 + c * 50 + cr * 1 + cc * 12.5)`
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute", PriceBasis: UpstreamPriceBasisRatioOnly,
		// "vip" group table exists but does not contain the claude groups.
		GroupGroupRatio: map[string]map[string]float64{"vip": {"openai": 0.6}},
		GroupRatio:      map[string]float64{"openai": 0.9},
		Models: []UpstreamModelRecord{
			{
				ModelName: "claude-fable-5",
				// Groups absent from every discount table -> NO_UPSTREAM_DISCOUNT.
				EnableGroups: []string{"claude", "claude-aws", "claude_or"},
				PriceStatus:  "DERIVED_FROM_EXPR",
				BillingExpr:  expr,
				OfficialPrice: &UpstreamPriceLine{
					Input: ratio(10), Output: ratio(50), CacheRead: ratio(1),
					CacheWrite: ratio(12.5), Currency: "USD", Unit: "per_1m_token",
				},
			},
		},
	}

	records, err := UterRouteChannelPricingRecords(snapshot, 1240, []string{"claude-fable-5"}, "vip")
	require.NoError(t, err)
	require.Len(t, records, 1)
	rec := records[0]

	// fail-closed still holds: no discount group -> no auto-billing price.
	require.Empty(t, rec.InternalPricing, "NO_UPSTREAM_DISCOUNT must never auto-enable billing")
	require.Contains(t, rec.NormalizedPricing, `"NO_UPSTREAM_DISCOUNT"`)
	require.Contains(t, rec.NormalizedPricing, `"needs_review":true`)

	// 官方价全局唯一：官方价字段不再由上游网关填充，由全局参考链提供。
	var view model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(rec.NormalizedPricing, &view))
	require.Empty(t, view.Tiers, "gateway quote must not occupy the official tier; the global official chain owns it")
	require.Nil(t, view.ChannelPrice, "no discount group means no channel price to show")

	// 同一构造路径在有折扣时必须产出渠道价，且官方价字段仍为空。
	resolvable := snapshot
	resolvable.GroupGroupRatio = map[string]map[string]float64{"vip": {"claude": 0.5}}
	normal, err := UterRouteChannelPricingRecords(resolvable, 1240, []string{"claude-fable-5"}, "vip")
	require.NoError(t, err)
	require.Len(t, normal, 1)
	var normalView model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(normal[0].NormalizedPricing, &normalView))
	require.Empty(t, normalView.Tiers, "official tier stays empty regardless of discount resolution")
	require.NotNil(t, normalView.ChannelPrice, "resolvable group still produces a channel price")
}

func TestUterRouteCatalogModelNames(t *testing.T) {
	snapshot := &UpstreamSnapshot{
		Models: []UpstreamModelRecord{
			{UpstreamModelID: "claude-fable-5.1"},
			{UpstreamModelID: "claude-fable-5-1"}, // separator alias of the row above
			{UpstreamModelID: "claude-fable-5"},
			{UpstreamModelID: "  "},
			{UpstreamModelID: "hidden-model"},
		},
		ExcludedModels: []string{"hidden-model"},
	}
	got := UterRouteCatalogModelNames(snapshot)
	require.Equal(t, []string{"claude-fable-5.1", "claude-fable-5"}, got,
		"separator variants collapse to one canonical spelling and excluded models stay out")
}

// 图片/视频模型由 model_price 生成按次绝对价，同样没有 billing_expr。
// ②/③必须与按 token 模型一样从同一行 official_price 首档生成，避免
// 六价表只剩渠道售价而优特官方价/渠道原价显示不可用。
func TestUterRouteOfficialAPIPerCallRecordsKeepBrandPriceFields(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID:      "uterroute",
		PriceBasis:      UpstreamPriceBasisRatioOnly,
		FetchedAt:       time.Unix(1700000000, 0).UTC(),
		GroupRatio:      map[string]float64{"default": 1, "minimax": 0.95},
		GroupGroupRatio: map[string]map[string]float64{"default": {}},
		Models: []UpstreamModelRecord{{
			ModelName:    "wan2.7-image-pro",
			QuotaType:    1,
			PriceStatus:  "OFFICIAL_API",
			EnableGroups: []string{"minimax"},
			OfficialPrice: &UpstreamPriceLine{
				Input: ratio(0.029), Currency: "USD", Unit: "per_call", PerCall: true,
			},
		}},
	}
	factor, err := currentUterAPICreditChannelFactorForProvider("uterroute")
	require.NoError(t, err)
	require.Positive(t, factor.InexactFloat64())
	// ③ 与②同源首档，不乘成本率与汇率。
	wantOriginal := 0.029

	records, err := UterRouteChannelPricingRecords(
		snapshot, 0, []string{"wan2.7-image-pro"}, "default",
	)
	require.NoError(t, err)
	require.Len(t, records, 1)
	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
	assert.Empty(t, official.Tiers, "①官网官方价不能由渠道绝对价占用")
	require.NotNil(t, official.CardOriginalPrice)
	require.NotNil(t, official.CardOriginalPrice.PerUnitUSD)
	assert.InDelta(t, 0.029, official.CardOriginalPrice.PerUnitUSD.Float64(), 1e-9)
	require.NotNil(t, official.ChannelOriginalPrice)
	require.NotNil(t, official.ChannelOriginalPrice.PerUnitUSD)
	assert.InDelta(t, wantOriginal, official.ChannelOriginalPrice.PerUnitUSD.Float64(), 1e-9)
	require.NotNil(t, official.ChannelPrice)
	require.NotNil(t, official.ChannelPrice.PerUnitUSD)
	assert.InDelta(t, channelSaleUSD(0.02755), official.ChannelPrice.PerUnitUSD.Float64(), 1e-9)
}

func TestUterRouteCatalogModelNamesNilSnapshot(t *testing.T) {
	require.Empty(t, UterRouteCatalogModelNames(nil))
}

func TestNormalizeUterRouteModelKey(t *testing.T) {
	require.Equal(t, "claude:fable:5:1", normalizeUterRouteModelKey("claude-fable-5.1"))
	require.Equal(t, normalizeUterRouteModelKey("claude-fable-5.1"), normalizeUterRouteModelKey("claude-fable-5-1"))
	require.Equal(t, normalizeUterRouteModelKey("GPT-4o"), normalizeUterRouteModelKey("gpt_4o"))
}

func TestScheduledUterRoutePricingModelsFailClosedOnEmptyManualList(t *testing.T) {
	models, err := scheduledUterRoutePricingModels(&model.Channel{Models: ""}, false)
	require.ErrorContains(t, err, "no manually selected models")
	require.Empty(t, models)

	models, err = scheduledUterRoutePricingModels(&model.Channel{Models: "gpt-a,gpt-b"}, false)
	require.NoError(t, err)
	require.Equal(t, []string{"gpt-a", "gpt-b"}, models)
}

func TestUterRouteBootstrapModelScopeBoundary(t *testing.T) {
	models, err := scheduledUterRoutePricingModels(&model.Channel{Models: ""}, true)
	require.NoError(t, err, "create-wizard bootstrap may adopt the authorized catalogue once")
	require.Empty(t, models)

	_, err = scheduledUterRoutePricingModels(nil, true)
	require.ErrorContains(t, err, "channel is required")
}

// 上游只发布倍率的模型（MiniMax-M2.5 等）没有 billing_expr，但同一行确实带
// official_price 首档参考价。②优特官方价与③渠道原价必须从这一同源档位建立，
// 否则六价表会同时缺两块；①官网官方价仍必须留给全局权威参考链。
func TestUterRouteRatioReferenceRecordsKeepBrandPriceFields(t *testing.T) {
	withReferenceBillingAuthorization(t, "false")
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID:      "uterroute",
		PriceBasis:      UpstreamPriceBasisRatioOnly,
		FetchedAt:       time.Unix(1700000000, 0).UTC(),
		GroupRatio:      map[string]float64{"default": 1, "minimax": 0.95},
		GroupGroupRatio: map[string]map[string]float64{"default": {}},
		Models: []UpstreamModelRecord{{
			ModelName:    "MiniMax-M2.5",
			PriceStatus:  "DERIVED_FROM_RATIOS",
			EnableGroups: []string{"minimax"},
			ModelRatio:   ratio(1),
			OfficialPrice: &UpstreamPriceLine{
				Input: ratio(0.3), Output: ratio(1.2), Currency: "USD", Unit: "per_1m_token",
			},
		}},
	}
	factor, err := currentUterAPICreditChannelFactorForProvider("uterroute")
	require.NoError(t, err)
	require.Positive(t, factor.InexactFloat64())
	// ③ 与②同源首档，不乘成本率与汇率。
	wantOriginalInput := 0.3

	// 创建前预览（channelID=0）与保存/定时同步（channelID>0）必须同构。
	for _, channelID := range []int{0, 42} {
		records, err := UterRouteChannelPricingRecords(
			snapshot, channelID, []string{"MiniMax-M2.5"}, "default",
		)
		require.NoError(t, err)
		require.Len(t, records, 1)
		require.NotEmpty(t, records[0].InternalPricing, "参考价未授权时仍保留⑥契约")
		require.Equal(t, model.ChannelPricingStatusNeedsReview,
			model.IncomingChannelPricingStatus(records[0]), "参考价未授权时必须保持待核")

		var official model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
		assert.Empty(t, official.Tiers, "①官网官方价不能由上游目录倍率参考价占用")
		require.NotNil(t, official.CardOriginalPrice, "②优特官方价必须来自同一行 official_price 首档")
		require.NotNil(t, official.CardOriginalPrice.InputPerMillionUSD)
		require.NotNil(t, official.CardOriginalPrice.OutputPerMillionUSD)
		assert.InDelta(t, 0.3, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
		assert.InDelta(t, 1.2, official.CardOriginalPrice.OutputPerMillionUSD.Float64(), 1e-9)
		require.NotNil(t, official.ChannelOriginalPrice, "③渠道原价必须随②一起生成")
		require.NotNil(t, official.ChannelOriginalPrice.InputPerMillionUSD)
		assert.InDelta(t, wantOriginalInput,
			official.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
		require.NotNil(t, official.ChannelPrice, "④渠道销售价必须使用分组折扣")
		require.NotNil(t, official.ChannelPrice.InputPerMillionUSD)
		assert.InDelta(t, channelSaleUSD(0.285), official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9)
		assert.InDelta(t, channelSaleUSD(1.14), official.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9)
	}
}

func TestFetchUterRouteUpstreamPreservesRawUpstreamRows(t *testing.T) {
	const payload = `{
  "success": true,
  "pricing_version": "raw-v1",
  "data": [
    {
      "model_name": "gpt-a",
      "vendor_id": 1,
      "owner_by": "OpenAI",
      "quota_type": 0,
      "model_ratio": 2.5,
      "model_price": 0,
      "completion_ratio": 5,
      "enable_groups": ["default"],
      "supported_endpoint_types": ["openai"],
      "upstream_only_dimension": {"audio_usd_per_minute": 0.07}
    },
    {
      "model_name": "image-a",
      "vendor_id": 2,
      "quota_type": 1,
      "model_price": 0.04,
      "enable_groups": ["default"],
      "supported_endpoint_types": ["openai-image"]
    }
  ],
  "group_ratio": {"default": 1},
  "group_group_ratio": {"default": {}},
  "auto_groups": ["default"],
  "supported_endpoint": {"openai": {"path": "/v1/chat/completions", "method": "POST"}},
  "usable_group": {"default": ""}
}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer server.Close()

	snapshot, err := FetchUterRouteUpstream(context.Background(), server.URL)
	require.NoError(t, err)
	require.Len(t, snapshot.Models, 2)
	require.Equal(t, "/v1/chat/completions", snapshot.SupportedEndpoints["openai"].Path, "顶层端点元数据必须镜像")
	require.NotEmpty(t, snapshot.RawPayload, "顶层原始响应必须保留")
	var rawTop map[string]any
	require.NoError(t, common.Unmarshal(snapshot.RawPayload, &rawTop))
	require.Contains(t, rawTop, "supported_endpoint")

	byName := make(map[string]UpstreamModelRecord, len(snapshot.Models))
	for _, item := range snapshot.Models {
		byName[item.ModelName] = item
	}

	gpt := byName["gpt-a"]
	require.Equal(t, "OpenAI", gpt.OwnerBy, "owner_by 必须进入结构化镜像")
	require.NotEmpty(t, gpt.RawUpstream, "每一行上游目录都必须保留原始 JSON")
	var rawRow map[string]any
	require.NoError(t, common.Unmarshal(gpt.RawUpstream, &rawRow))
	require.Equal(t, "gpt-a", rawRow["model_name"])
	require.Contains(t, rawRow, "upstream_only_dimension", "上游新增字段不能被类型解析吞掉")

	image := byName["image-a"]
	require.NotEmpty(t, image.RawUpstream)
	require.NoError(t, common.Unmarshal(image.RawUpstream, &rawRow))
	require.Equal(t, "image-a", rawRow["model_name"])
}

func TestUterRouteChannelPricingRecordsPreserveRawUpstream(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID:      "uterroute",
		PriceBasis:      UpstreamPriceBasisRatioOnly,
		FetchedAt:       time.Unix(1700000000, 0).UTC(),
		GroupRatio:      map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{"default": {}},
		Models: []UpstreamModelRecord{{
			ModelName:   "raw-model",
			PriceStatus: "OFFICIAL_API",
			OfficialPrice: &UpstreamPriceLine{
				Input: ratio(5), Currency: "USD", Unit: "per_1m_token",
			},
			RawUpstream: common.RawMessage(`{"model_name":"raw-model","upstream_only_dimension":{"nested":true}}`),
		}},
	}

	records, err := UterRouteChannelPricingRecords(snapshot, 0, []string{"raw-model"}, "default")
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Contains(t, records[0].OfficialPricing, "upstream_only_dimension")

	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(records[0].NormalizedPricing, &official))
	require.NotEmpty(t, official.RawUpstream, "normalized_pricing 必须保存原始行")
	var rawRow map[string]any
	require.NoError(t, common.Unmarshal(official.RawUpstream, &rawRow))
	require.Equal(t, "raw-model", rawRow["model_name"])
	require.Contains(t, rawRow, "upstream_only_dimension")
}

func TestFetchUterRouteUpstreamMirrorsAllLiveFixtureRows(t *testing.T) {
	payload, err := os.ReadFile("testdata/uterroute-pricing-live.json")
	require.NoError(t, err)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	snapshot, err := FetchUterRouteUpstream(context.Background(), server.URL)
	require.NoError(t, err)
	require.Len(t, snapshot.Models, 85, "现有真实目录 fixture 的 85 行必须全部保留")
	require.NotEmpty(t, snapshot.RawPayload, "顶层原始响应必须保留")
	require.NotEmpty(t, snapshot.SupportedEndpoints, "supported_endpoint 顶层元数据必须镜像")
	var rawTop map[string]any
	require.NoError(t, common.Unmarshal(snapshot.RawPayload, &rawTop))
	require.Contains(t, rawTop, "supported_endpoint")
	for _, item := range snapshot.Models {
		require.NotEmpty(t, item.RawUpstream, "%s: 上游原始行不能丢失", item.ModelName)
		var rawRow map[string]any
		require.NoError(t, common.Unmarshal(item.RawUpstream, &rawRow))
		require.Equal(t, item.ModelName, rawRow["model_name"], "%s: 原始行必须属于同一模型", item.ModelName)
		require.Contains(t, rawRow, "owner_by", "%s: owner_by 是上游每行的固定字段", item.ModelName)
	}

	records, err := UterRouteChannelPricingRecords(snapshot, 0, nil, "default")
	require.NoError(t, err)
	require.Len(t, records, 85)
	for _, record := range records {
		var official model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &official))
		require.NotEmpty(t, official.RawUpstream, "%s: normalized_pricing 必须携带原始行", record.ModelName)
	}
}

// ⑤优特进价必须在同一记录生成点写入，且与 ④渠道售价逐维同构：④ 已含上游
// 分组折扣且为真实美元（不再除汇率），⑤ 再乘「充值成本率 ÷ USD汇率」。
// 缺 ④（needs_review / 无价）时不写采购价，前端按「未配置」展示，绝不用 ③渠道原价冒充进价。
func TestUterRouteChannelPricingRecordsWritePurchaseCost(t *testing.T) {
	ratio := func(v float64) *float64 { return &v }
	previousRate := operation_setting.USDExchangeRate
	previousCost := operation_setting.GetUterRouteCreditPurchaseCostRate()
	const exchangeRate = 7.3
	const costRate = 6.886
	operation_setting.USDExchangeRate = exchangeRate
	operation_setting.SetUterRouteCreditPurchaseCostRate(costRate)
	t.Cleanup(func() {
		operation_setting.USDExchangeRate = previousRate
		operation_setting.SetUterRouteCreditPurchaseCostRate(previousCost)
	})

	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute",
		PriceBasis: UpstreamPriceBasisRatioOnly,
		GroupRatio: map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{
			"default": {"openai": 0.6},
		},
		Models: []UpstreamModelRecord{
			{
				ModelName: "gpt-a", ModelRatio: ratio(2.5), EnableGroups: []string{"openai"},
				CompletionRatio: ratio(5), PriceStatus: "OFFICIAL_API",
				OfficialPrice: &UpstreamPriceLine{
					Input: ratio(5), Output: ratio(25), Currency: "USD", Unit: "per_1m_token",
				},
			},
			{
				ModelName: "no-group", ModelRatio: ratio(1), PriceStatus: "OFFICIAL_API",
				OfficialPrice: &UpstreamPriceLine{Input: ratio(2), Output: ratio(4), Currency: "USD", Unit: "per_1m_token"},
			},
		},
	}
	records, err := UterRouteChannelPricingRecords(snapshot, 42, []string{"gpt-a", "no-group"}, "default")
	require.NoError(t, err)
	require.Len(t, records, 2)

	// ⑤ = ④ × 充值成本率 ÷ USD汇率（Dreamrouter 上游即真实美元，只有④不除汇率）。
	factor := costRate / exchangeRate
	record := records[0]
	require.NotEmpty(t, record.PurchasePricing, "优特-Router 必须写入 ⑤优特进价")

	cost := model.ParseChannelPurchaseCost(record.PurchasePricing)
	require.NotNil(t, cost)
	require.False(t, cost.Verified, "上游分组估算是待核成本，不得自称已验证")
	require.Contains(t, cost.Source, "uterroute")
	require.Contains(t, cost.Source, "purchase")
	require.NotContains(t, cost.Source, "official",
		"采购价来源不得被写入守卫误判成厂商官方标价源")

	var sale model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(record.InternalPricing, &sale))
	require.NotNil(t, sale.InputUSDPerMillion)
	require.NotNil(t, sale.OutputUSDPerMillion)
	require.NotNil(t, cost.Pricing.InputUSDPerMillion)
	require.NotNil(t, cost.Pricing.OutputUSDPerMillion)
	// ⑤ = ④ × 充值成本率 ÷ USD汇率：逐维精确断言，禁止只比「非空」。
	assert.InDelta(t, sale.InputUSDPerMillion.Float64()*factor, cost.Pricing.InputUSDPerMillion.Float64(), 1e-9)
	assert.InDelta(t, sale.OutputUSDPerMillion.Float64()*factor, cost.Pricing.OutputUSDPerMillion.Float64(), 1e-9)
	assert.InDelta(t, 3*factor, cost.Pricing.InputUSDPerMillion.Float64(), 1e-9)
	assert.InDelta(t, 15*factor, cost.Pricing.OutputUSDPerMillion.Float64(), 1e-9)

	// ④ 缺失（无上游分组折扣 → needs_review）时绝不凭空写进价。
	require.Empty(t, records[1].PurchasePricing)
}

// 用户重申的六价唯一口径（2026-12-11 修正）：官网原价来自官网；②渠道原价是
// billing_expr 首档系数原值（factor=1、不含分组倍率）；③=②；④=②×group_ratio
// （Dreamrouter 上游即真实美元，不再除汇率）；⑤=④×充值成本率÷USD汇率；⑥由定价规则计算。
// RATIO_ONLY / DERIVED_FROM_RATIOS 模型待核时⑥不能自动启用计费，但⑤仍必须从
// ④同源生成，不能缺字段。
func TestUterRouteRatioOnlyReviewRowStillMirrorsPurchaseCost(t *testing.T) {
	withReferenceBillingAuthorization(t, "false")
	ratio := func(v float64) *float64 { return &v }
	previousRate := operation_setting.USDExchangeRate
	previousCost := operation_setting.GetUterRouteCreditPurchaseCostRate()
	operation_setting.USDExchangeRate = 7.3
	operation_setting.SetUterRouteCreditPurchaseCostRate(6.886)
	t.Cleanup(func() {
		operation_setting.USDExchangeRate = previousRate
		operation_setting.SetUterRouteCreditPurchaseCostRate(previousCost)
	})

	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute",
		PriceBasis: UpstreamPriceBasisRatioOnly,
		GroupRatio: map[string]float64{"default": 1},
		GroupGroupRatio: map[string]map[string]float64{
			"default": {"openai": 0.6},
		},
		Models: []UpstreamModelRecord{{
			ModelName:       "ratio-only",
			ModelRatio:      ratio(1),
			CompletionRatio: ratio(2),
			EnableGroups:    []string{"openai"},
			PriceStatus:     "DERIVED_FROM_RATIOS",
			OfficialPrice: &UpstreamPriceLine{
				Input: ratio(0.3), Output: ratio(1.2), Currency: "USD", Unit: "per_1m_token",
			},
		}},
	}
	records, err := UterRouteChannelPricingRecords(snapshot, 42, []string{"ratio-only"}, "default")
	require.NoError(t, err)
	require.Len(t, records, 1)
	row := records[0]
	require.Contains(t, row.NormalizedPricing, `"needs_review":true`)
	require.NotEmpty(t, row.InternalPricing, "待核行仍须有⑥定价契约，不能靠清空价格字段实现门禁")
	require.Equal(t, model.ChannelPricingStatusNeedsReview, model.IncomingChannelPricingStatus(row))
	require.NotEmpty(t, row.PurchasePricing, "⑤优特进价必须从④渠道售价镜像生成")

	var official model.ChannelOfficialPricing
	require.NoError(t, common.UnmarshalJsonStr(row.NormalizedPricing, &official))
	require.NotNil(t, official.ChannelPrice)
	require.NotNil(t, official.ChannelPrice.InputPerMillionUSD)
	require.NotNil(t, official.ChannelPrice.OutputPerMillionUSD)

	cost := model.ParseChannelPurchaseCost(row.PurchasePricing)
	require.NotNil(t, cost)
	require.NotNil(t, cost.Pricing.InputUSDPerMillion)
	require.NotNil(t, cost.Pricing.OutputUSDPerMillion)
	const costRate = 6.886
	const exchangeRate = 7.3
	factor := costRate / exchangeRate
	assert.InDelta(t, official.ChannelPrice.InputPerMillionUSD.Float64()*factor,
		cost.Pricing.InputUSDPerMillion.Float64(), 1e-9, "⑤ = ④ × 充值成本率 ÷ USD汇率")
	assert.InDelta(t, official.ChannelPrice.OutputPerMillionUSD.Float64()*factor,
		cost.Pricing.OutputUSDPerMillion.Float64(), 1e-9, "⑤ = ④ × 充值成本率 ÷ USD汇率")
}

// gemini-3.1-flash-lite 的真实故障变体：RATIO_ONLY + 未授权参考价 + 上游分组行。
// ⑥必须有完整定价契约，同时 pricing_status 必须为 needs_review，计费门禁拒绝。
func TestUterRouteGemini31FlashLiteReviewGroupKeepsSaleContract(t *testing.T) {
	withReferenceBillingAuthorization(t, "false")
	ratio := func(v float64) *float64 { return &v }
	snapshot := &UpstreamSnapshot{
		ProviderID: "uterroute",
		PriceBasis: UpstreamPriceBasisRatioOnly,
		FetchedAt:  time.Unix(1700000000, 0).UTC(),
		GroupRatio: map[string]float64{"default": 1, "gemini-uc": 0.6},
		GroupGroupRatio: map[string]map[string]float64{
			"default": {"gemini-uc": 0.6},
		},
		Models: []UpstreamModelRecord{{
			ModelName:       "gemini-3.1-flash-lite",
			ModelRatio:      ratio(1),
			CompletionRatio: ratio(2),
			EnableGroups:    []string{"gemini-uc"},
			PriceStatus:     "DERIVED_FROM_RATIOS",
			OfficialPrice: &UpstreamPriceLine{
				Input: ratio(0.3), Output: ratio(1.2), Currency: "USD", Unit: "per_1m_token",
			},
		}},
	}
	records, err := UterRouteChannelPricingRecordsForAllGroupsWithMapping(
		snapshot, 2001, []string{"gemini-3.1-flash-lite"}, "default", "")
	require.NoError(t, err)
	require.Len(t, records, 1)
	row := records[0]
	require.Equal(t, "gemini-3.1-flash-lite", row.ModelName)
	require.Equal(t, model.UpstreamGroupConditionKey("gemini-uc"), row.ConditionKey)
	require.Contains(t, row.NormalizedPricing, `"needs_review":true`)
	require.Contains(t, row.NormalizedPricing, "REFERENCE_PRICE_BILLING_NOT_AUTHORIZED")
	require.NotEmpty(t, row.InternalPricing, "⑥不能因待核而计算失败")

	var sale model.ChannelInternalPricing
	require.NoError(t, common.UnmarshalJsonStr(row.InternalPricing, &sale))
	require.NotNil(t, sale.InputUSDPerMillion)
	require.NotNil(t, sale.OutputUSDPerMillion)
	assert.InDelta(t, 0.18, sale.InputUSDPerMillion.Float64(), 1e-9)
	assert.InDelta(t, 0.72, sale.OutputUSDPerMillion.Float64(), 1e-9)
	require.NotEmpty(t, row.PurchasePricing, "⑤优特进价必须从④镜像生成")

	status := model.IncomingChannelPricingStatus(row)
	require.Equal(t, model.ChannelPricingStatusNeedsReview, status)
	stored := model.ChannelModelPricing{
		ChannelId:         row.ChannelId,
		Provider:          row.Provider,
		ModelName:         row.ModelName,
		ConditionKey:      row.ConditionKey,
		NormalizedPricing: row.NormalizedPricing,
		InternalPricing:   row.InternalPricing,
		PurchasePricing:   row.PurchasePricing,
		PricingSource:     row.Source,
		PricingOwner:      model.ChannelPricingOwnerAuto,
		PricingStatus:     status,
		LifecycleStatus:   model.ChannelModelLifecycleActive,
		FetchedAt:         row.FetchedAt,
	}
	require.Equal(t, "STATUS_NOT_CONFIGURED",
		model.ChannelPricingBillableReason(stored, "", time.Now()),
		"⑥存在也不得让待核行自动计费")
}

// tiered_expr 采购价契约只带规则不带金额，运营在「优特进价」列需要看到钱，
// 因此构造点必须把 ④ 渠道售价的首档乘同一因子写成可显示的档位金额。
func TestUterRoutePurchasePricingWritesDisplayTierForExpressionMode(t *testing.T) {
	salePricing := model.ChannelInternalPricing{
		Mode:        model.ChannelPricingModeTieredExpr,
		BillingExpr: `tier("channel", p * 3 + c * 15)`,
		Source:      "uterroute-discount",
		UpdatedAt:   1,
	}
	encoded, err := common.Marshal(salePricing)
	require.NoError(t, err)

	factor := decimal.RequireFromString("0.9432876712")
	saleInput, saleOutput := 3.0, 15.0
	channelPrice := &model.ChannelPricingTier{
		RangeName:           "channel",
		Unit:                "per_1m_token",
		InputPerMillionUSD:  floatMoneyPtr(&saleInput),
		OutputPerMillionUSD: floatMoneyPtr(&saleOutput),
	}

	raw, ok := uterRoutePurchasePricing(string(encoded), channelPrice, factor)
	require.True(t, ok)

	cost := model.ParseChannelPurchaseCost(raw)
	require.NotNil(t, cost)
	require.Equal(t, model.ChannelPricingModeTieredExpr, cost.Pricing.Mode)
	require.NotEqual(t, salePricing.BillingExpr, cost.Pricing.BillingExpr,
		"采购价表达式必须逐系数缩放，不能原样搬运渠道售价表达式")
	require.Len(t, cost.Pricing.Tiers, 1, "表达式模式必须同时写入可显示的档位金额")

	tier := cost.Pricing.Tiers[0]
	require.NotNil(t, tier.InputUSDPerMillion)
	require.NotNil(t, tier.OutputUSDPerMillion)
	require.Equal(t, "per_1m_token", tier.Unit)
	factorFloat := factor.InexactFloat64()
	assert.InDelta(t, 3*factorFloat, tier.InputUSDPerMillion.Float64(), 1e-9)
	assert.InDelta(t, 15*factorFloat, tier.OutputUSDPerMillion.Float64(), 1e-9)
}

// 契约缺失或因子非法时必须 fail-closed，不能写出零价或凭空价。
func TestUterRoutePurchasePricingFailsClosed(t *testing.T) {
	factor := decimal.RequireFromString("0.9432876712")
	_, ok := uterRoutePurchasePricing("", nil, factor)
	require.False(t, ok)

	encoded, err := common.Marshal(model.ChannelInternalPricing{
		Mode:      model.ChannelPricingModePerMillionTokens,
		Source:    "uterroute-discount",
		UpdatedAt: 1,
	})
	require.NoError(t, err)
	_, ok = uterRoutePurchasePricing(string(encoded), nil, decimal.Zero)
	require.False(t, ok, "非正因子必须 fail-closed")
}
