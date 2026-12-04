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
	"math"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestResolveRatioScopeMatrix 覆盖使用场景 × 值形态 × 层级 × 方向，
// 精确断言 scope/layer/direction，禁止仅断言非 nil。
func TestResolveRatioScopeMatrix(t *testing.T) {
	cases := []struct {
		name      string
		useCase   string
		wantScope RatioScope
		wantLayer string
	}{
		{"上游分组", "upstream_group", RatioScopeUpstreamGroup, "upstream"},
		{"上游别名", "provider_group", RatioScopeUpstreamGroup, "upstream"},
		{"折扣分组", "discount_group", RatioScopeUpstreamGroup, "upstream"},
		{"用户分组", "user_group", RatioScopeUserGroup, "sale"},
		{"用户别名", "token_group", RatioScopeUserGroup, "sale"},
		{"账户折扣", "account_discount", RatioScopeAccountDiscount, "upstream"},
		{"充值折扣", "recharge_discount", RatioScopeAccountDiscount, "upstream"},
		{"销售倍率", "utter_sale", RatioScopeUterSale, "sale"},
		{"大小写变体", "  USER_GROUP  ", RatioScopeUserGroup, "sale"},
		{"未知场景", "mystery_ratio", RatioScopeUnknown, "unknown"},
		{"空场景", "", RatioScopeUnknown, "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveRatioScope(tc.useCase)
			assert.Equal(t, tc.wantScope, got.Scope)
			assert.Equal(t, tc.wantLayer, got.Layer)
			if tc.wantScope == RatioScopeUnknown {
				assert.Equal(t, "unknown", got.Direction)
			} else {
				assert.Equal(t, "multiply", got.Direction)
			}
			assert.False(t, got.Repeatable, "任何倍率都不得重复应用（方案 14 章）")
		})
	}
}

// TestRatioScopesCannotCrossLayers 锁定 D2：上游倍率与用户倍率不得跨层混用。
func TestRatioScopesCannotCrossLayers(t *testing.T) {
	assert.True(t, RatioScopesCompatible(RatioScopeUpstreamGroup, RatioScopeAccountDiscount),
		"两个上游层倍率同层兼容")
	assert.True(t, RatioScopesCompatible(RatioScopeUserGroup, RatioScopeUterSale),
		"两个销售层倍率同层兼容")
	assert.False(t, RatioScopesCompatible(RatioScopeUpstreamGroup, RatioScopeUserGroup),
		"上游倍率不得用于销售层（D2）")
	assert.False(t, RatioScopesCompatible(RatioScopeUserGroup, RatioScopeAccountDiscount),
		"用户倍率不得用于采购成本（D2）")
	assert.False(t, RatioScopesCompatible(RatioScopeUpstreamGroup, RatioScopeUnknown),
		"未知 scope fail-closed")
}

// TestRatioScopeValuesAreDistinct 锁定四个 scope 常量值互不相同，防止重构时被合并。
func TestRatioScopeValuesAreDistinct(t *testing.T) {
	values := map[RatioScope]bool{
		RatioScopeUpstreamGroup: false, RatioScopeUserGroup: false,
		RatioScopeAccountDiscount: false, RatioScopeUterSale: false,
	}
	requireAllDistinct := map[string]RatioScope{
		"upstream_group_ratio":   RatioScopeUpstreamGroup,
		"user_group_ratio":       RatioScopeUserGroup,
		"account_discount_ratio": RatioScopeAccountDiscount,
		"uter_sale_multiplier":   RatioScopeUterSale,
	}
	seen := make(map[RatioScope]string, len(requireAllDistinct))
	for name, scope := range requireAllDistinct {
		if prev, dup := seen[scope]; dup {
			t.Fatalf("scope %s 与 %s 重复，倍率语义拆分失效", prev, name)
		}
		seen[scope] = name
		values[scope] = true
	}
	assert.Len(t, values, 4)
}

// TestComposeSaleQuotaRatioMatrix 覆盖输入来源 × 值形态 × 作用域合法性，
// 锁定 §4.3 唯一组合入口：销售层用户倍率与上游层折扣可以相乘，
// 同层重复应用与非法数值必须拒绝。
func TestComposeSaleQuotaRatioMatrix(t *testing.T) {
	type tc struct {
		name          string
		userRatio     float64
		discountRatio float64
		wantRatio     float64
		wantErr       bool
	}
	cases := []tc{
		{"无折扣恒等", 1.2, 1, 1.2, false},
		{"八折渠道折扣", 1.2, 0.8, 0.96, false},
		{"低于一折仍合法", 0.5, 0.05, 0.025, false},
		{"用户倍率为零拒绝", 0, 0.8, 1, true},
		{"用户倍率为负拒绝", -1, 0.8, 1, true},
		{"折扣为零拒绝", 1.2, 0, 1, true},
		{"折扣为负拒绝", 1.2, -0.5, 1, true},
		{"用户倍率 NaN 拒绝", math.NaN(), 0.8, 1, true},
		{"折扣 Inf 拒绝", 1.2, math.Inf(1), 1, true},
		{"乘积溢出拒绝", math.MaxFloat64, 2, 1, true},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			got, err := ComposeSaleQuotaRatio(item.userRatio, item.discountRatio)
			if item.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrRatioScopeInvalid)
				assert.Equal(t, 1.0, got, "拒绝时必须返回安全倍率 1，不得返回 0")
				return
			}
			require.NoError(t, err)
			assert.InDelta(t, item.wantRatio, got, 1e-9)
		})
	}
}

// TestComposeSaleQuotaRatioKeepsLegacyProduct 锁定新入口与旧裸乘法的数值完全一致，
// 证明作用域校验没有改变任何既有计费金额。
func TestComposeSaleQuotaRatioKeepsLegacyProduct(t *testing.T) {
	for _, pair := range [][2]float64{{1, 1}, {1.5, 0.9}, {0.75, 0.33}, {2.4, 0.05}} {
		got, err := ComposeSaleQuotaRatio(pair[0], pair[1])
		require.NoError(t, err)
		assert.Equal(t, pair[0]*pair[1], got, "组合结果必须与旧 groupRatio*discount 完全一致")
	}
}

// TestTaskBillingUsesScopedRatioComposition 是静态守卫：任务计费路径必须经
// ComposeSaleQuotaRatio 组合两类倍率，不得回退为裸乘法。
func TestTaskBillingUsesScopedRatioComposition(t *testing.T) {
	raw, err := os.ReadFile("../relay/relay_task.go")
	require.NoError(t, err)
	text := string(raw)
	assert.Contains(t, text, "model.ComposeLayeredSaleRatio(",
		"任务计费必须经真实分层数据 + 作用域校验的倍率组合入口")
	assert.NotContains(t, text, "model.ComposeSaleQuotaRatio(",
		"任务计费不得绕过 RatioLayers 直接调用裸浮点组合入口")
	assert.NotContains(t, text, "groupRatioInfo.GroupRatio * model.ResolveChannelUsageDiscountFor",
		"禁止裸乘用户分组倍率与渠道折扣，绕过作用域声明")
	assert.NotContains(t, text, "falling back to group ratio only",
		"分层倍率被拒后禁止静默回退到裸 group ratio；必须 fail-closed 拒绝计费")
	assert.NotContains(t, text, "effectiveGroupRatio = groupRatioInfo.GroupRatio",
		"分层倍率组合失败后禁止用未校验的裸倍率覆盖有效倍率")
}

// TestChannelPricePathsUseScopedRatioEntry 锁定审计 §3.3：三条渠道售价预估
// 路径必须经 ComposeChannelPriceQuotaRatio，不得再裸乘 groupRatioInfo.GroupRatio。
func TestChannelPricePathsUseScopedRatioEntry(t *testing.T) {
	raw, err := os.ReadFile("../relay/relay_task.go")
	require.NoError(t, err)
	text := string(raw)
	assert.Contains(t, text, "model.ComposeLayeredChannelPriceRatio(",
		"渠道售价路径必须经真实分层数据 + 作用域校验的唯一倍率入口")
	assert.NotContains(t, text, "model.ComposeChannelPriceQuotaRatio(",
		"渠道售价路径不得绕过 RatioLayers 直接传裸浮点倍率")
	assert.NotContains(t, text, "cost * common.QuotaPerUnit * groupRatioInfo.GroupRatio",
		"渠道售价路径不得裸乘原始分组倍率绕过作用域校验")
	assert.NotContains(t, text, "unitPrice * count * common.QuotaPerUnit * groupRatioInfo.GroupRatio",
		"按次渠道售价路径不得裸乘原始分组倍率")
}

// TestComposeChannelPriceQuotaRatioMatrix 覆盖渠道售价路径的作用域入口：
// 数值必须与旧裸乘 groupRatio 完全一致（折扣已含在渠道售价中，不得重复乘），
// 并输出明确的作用域声明；非法值一律 fail-closed。
func TestComposeChannelPriceQuotaRatioMatrix(t *testing.T) {
	for _, ratio := range []float64{1, 1.5, 0.75, 2.4, 0.33} {
		got, scope, err := ComposeChannelPriceQuotaRatio(ratio)
		require.NoError(t, err)
		assert.Equal(t, ratio, got, "渠道售价已含折扣，组合入口不得改变金额")
		assert.Equal(t, RatioScopeUserGroup, scope.Scope)
		assert.Equal(t, "sale", scope.Layer)
		assert.False(t, scope.Repeatable, "倍率恒不可重复应用")
	}
	for _, bad := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		_, scope, err := ComposeChannelPriceQuotaRatio(bad)
		require.Error(t, err)
		assert.Equal(t, RatioScopeUnknown, scope.Scope, "非法值必须 fail-closed 为未知作用域")
	}
}

func ratioLayerFloatPtr(value float64) *float64 { return &value }

// TestResolveRatioLayersMatrix 覆盖字段来源 × 值形态 × fail-closed。nil 与
// 显式 1 必须都能解析，但显式 0/负数/NaN/Inf 不能借缺省规则洗白。
func TestResolveRatioLayersMatrix(t *testing.T) {
	cases := []struct {
		name    string
		layers  RatioLayers
		want    RatioLayerValues
		wantErr bool
	}{
		{
			name: "历史配置未声明",
			want: RatioLayerValues{
				UpstreamGroupRatio: 1, UserGroupRatio: 1,
				AccountDiscountRatio: 1, UterSaleMultiplier: 1,
			},
		},
		{
			name: "四层显式声明",
			layers: RatioLayers{
				UpstreamGroupRatio:   ratioLayerFloatPtr(0.6),
				UserGroupRatio:       ratioLayerFloatPtr(1.2),
				AccountDiscountRatio: ratioLayerFloatPtr(0.8),
				UterSaleMultiplier:   ratioLayerFloatPtr(1.1),
			},
			want: RatioLayerValues{
				UpstreamGroupRatio: 0.6, UserGroupRatio: 1.2,
				AccountDiscountRatio: 0.8, UterSaleMultiplier: 1.1,
			},
		},
		{
			name:    "上游层为零拒绝",
			layers:  RatioLayers{UpstreamGroupRatio: ratioLayerFloatPtr(0)},
			wantErr: true,
		},
		{
			name:    "账户层为负拒绝",
			layers:  RatioLayers{AccountDiscountRatio: ratioLayerFloatPtr(-1)},
			wantErr: true,
		},
		{
			name:    "销售层 NaN 拒绝",
			layers:  RatioLayers{UterSaleMultiplier: ratioLayerFloatPtr(math.NaN())},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveRatioLayers(tc.layers)
			if tc.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrRatioScopeInvalid)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want.UpstreamGroupRatio, got.UpstreamGroupRatio)
			assert.Equal(t, tc.want.UserGroupRatio, got.UserGroupRatio)
			assert.Equal(t, tc.want.AccountDiscountRatio, got.AccountDiscountRatio)
			assert.Equal(t, tc.want.UterSaleMultiplier, got.UterSaleMultiplier)
		})
	}
}

// TestLayeredCompositionEquivalentAndNoDoubleApply 锁定三件事：新旧计费
// 数值等价；旧 DiscountRatio 回填到正确层；渠道售价不重复乘已含折扣的上游层。
func TestLayeredCompositionEquivalentAndNoDoubleApply(t *testing.T) {
	user, discount := 1.2, 0.8
	legacyWant, err := ComposeSaleQuotaRatio(user, discount)
	require.NoError(t, err)
	got, err := ComposeLayeredSaleRatio(RatioLayers{
		UserGroupRatio:       &user,
		AccountDiscountRatio: &discount,
	})
	require.NoError(t, err)
	assert.Equal(t, legacyWant, got)

	officialDiscount := 0.6
	official := ChannelOfficialPricing{DiscountRatio: &officialDiscount}
	internal := ChannelInternalPricing{DiscountRatio: discount}
	layers := NormalizePricingRatioLayers(&official, &internal)
	require.NotNil(t, layers.UpstreamGroupRatio)
	require.NotNil(t, layers.AccountDiscountRatio)
	assert.Equal(t, officialDiscount, *layers.UpstreamGroupRatio)
	assert.Equal(t, discount, *layers.AccountDiscountRatio)
	assert.Equal(t, officialDiscount, *official.UpstreamGroupRatio)
	assert.Equal(t, discount, *internal.AccountDiscountRatio)

	backfilled, err := ComposeLayeredSaleRatio(RatioLayers{
		UserGroupRatio:       &user,
		AccountDiscountRatio: layers.AccountDiscountRatio,
	})
	require.NoError(t, err)
	assert.Equal(t, legacyWant, backfilled)

	sale := 1.1
	channel, scope, err := ComposeLayeredChannelPriceRatio(RatioLayers{
		UserGroupRatio:       &user,
		UpstreamGroupRatio:   layers.UpstreamGroupRatio,
		AccountDiscountRatio: layers.AccountDiscountRatio,
		UterSaleMultiplier:   &sale,
	})
	require.NoError(t, err)
	assert.Equal(t, user, channel, "渠道售价已含上游折扣，不得重复应用")
	assert.Equal(t, RatioScopeUserGroup, scope.Scope)
	assert.False(t, scope.Repeatable)
}
