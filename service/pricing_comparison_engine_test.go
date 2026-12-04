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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// TestResolveSalePriceBaseKindMatrix 覆盖基准类型 × 值形态 × 未知 fail-closed。
func TestResolveSalePriceBaseKindMatrix(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want SalePriceBaseKind
	}{
		{"官方价", "OFFICIAL_PRICE", SalePriceBaseOfficial},
		{"渠道报价", "UPSTREAM_QUOTE", SalePriceBaseUpstreamQuote},
		{"采购成本", "PURCHASE_COST", SalePriceBasePurchaseCost},
		{"人工基准", "MANUAL_BASE_PRICE", SalePriceBaseManual},
		{"小写", "official_price", SalePriceBaseOfficial},
		{"空格", "  PURCHASE_COST  ", SalePriceBasePurchaseCost},
		{"未知", "MYSTERY", SalePriceBaseUnspecified},
		{"空", "", SalePriceBaseUnspecified},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ResolveSalePriceBaseKind(tc.raw))
		})
	}
}

// TestLegacyBasisToBaseKind 锁定历史 basis 到四类基准的兼容映射。
func TestLegacyBasisToBaseKind(t *testing.T) {
	assert.Equal(t, SalePriceBaseOfficial, LegacyBasisToBaseKind("official"))
	assert.Equal(t, SalePriceBaseUpstreamQuote, LegacyBasisToBaseKind("channel"))
	assert.Equal(t, SalePriceBaseManual, LegacyBasisToBaseKind("current"))
	assert.Equal(t, SalePriceBaseManual, LegacyBasisToBaseKind("manual"))
	assert.Equal(t, SalePriceBaseUnspecified, LegacyBasisToBaseKind("bogus"))
	assert.Equal(t, SalePriceBaseUnspecified, LegacyBasisToBaseKind(""))
}

// TestValidateBaseDeclarationMatrix 覆盖基准声明的状态流：
// 规则指定基准但基准缺失时不得自动切换（方案 §6.2）。
func TestValidateBaseDeclarationMatrix(t *testing.T) {
	cases := []struct {
		name      string
		decl      SalePriceRuleDeclaration
		available bool
		status    model.PriceVerificationStatus
		wantValid bool
	}{
		{"官方基准可用", SalePriceRuleDeclaration{BaseKind: SalePriceBaseOfficial}, true, model.PriceVerificationVerified, true},
		{"未声明基准", SalePriceRuleDeclaration{BaseKind: SalePriceBaseUnspecified}, true, model.PriceVerificationVerified, false},
		{"基准缺失", SalePriceRuleDeclaration{BaseKind: SalePriceBaseOfficial}, false, model.PriceVerificationVerified, false},
		{"采购成本未验证", SalePriceRuleDeclaration{BaseKind: SalePriceBasePurchaseCost}, true, model.PriceVerificationUnverifiedValue, false},
		{"采购成本已验证", SalePriceRuleDeclaration{BaseKind: SalePriceBasePurchaseCost}, true, model.PriceVerificationVerified, true},
		{"官方基准STALE", SalePriceRuleDeclaration{BaseKind: SalePriceBaseOfficial}, true, model.PriceVerificationStale, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ValidateBaseDeclaration(tc.decl, tc.available, tc.status)
			assert.Equal(t, tc.wantValid, got.Valid, "原因=%s", got.Reason)
			if !tc.wantValid {
				assert.NotEmpty(t, got.Reason, "拒绝时必须给出原因")
			}
		})
	}
}

// TestComparisonEngineMatrix 覆盖统一比较结果：有官方价/无官方价/不可解析/未验证。
func TestComparisonEngineMatrix(t *testing.T) {
	engine := PricingComparisonEngine{}
	cases := []struct {
		name           string
		official       map[string]string
		utter          map[string]string
		verified       bool
		wantBadge      bool
		wantBadgeRatio string
		wantStatus     string
	}{
		{
			"已验证官方价打角标",
			map[string]string{"input": "1.0", "output": "5.0"},
			map[string]string{"input": "0.8", "output": "4.5"},
			true, true, "0.8000", string(model.PriceVerificationVerified),
		},
		{
			"无官方价不显示角标",
			map[string]string{},
			map[string]string{"input": "0.8"},
			true, false, "", string(model.PriceVerificationUnverifiedValue),
		},
		{
			"官方价未验证不打角标",
			map[string]string{"input": "1.0"},
			map[string]string{"input": "0.8"},
			false, false, "", string(model.PriceVerificationUnverifiedValue),
		},
		{
			"官方价不可解析标NEEDS_REVIEW",
			map[string]string{"input": "NaN"},
			map[string]string{"input": "0.8"},
			true, false, "", string(model.PriceVerificationNeedsReview),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := engine.CompareFromDisplayContract("test-model", tc.official, tc.utter, tc.verified)
			assert.Equal(t, tc.wantBadge, got.Badge.Visible)
			assert.Equal(t, tc.wantBadgeRatio, got.Badge.Ratio)
			assert.Equal(t, "test-model", got.Model)
			if input, ok := got.Dimensions["input"]; ok {
				assert.Equal(t, tc.wantStatus, input.Status)
			}
		})
	}
}

// TestCompareDecimal 锁定影子比对的 fail-closed：解析失败不得视为一致。
func TestCompareDecimal(t *testing.T) {
	assert.True(t, CompareDecimal("0.8", "0.80"))
	assert.False(t, CompareDecimal("0.8", "0.9"))
	assert.False(t, CompareDecimal("NaN", "NaN"))
	assert.False(t, CompareDecimal("", "1"))
}

// TestCompareFromPricingViewBadgeMatrix 覆盖影子比对所需的关键角标路径：
// 按秒、任务首档同档匹配、按请求、无官方价静默、维度过滤与 at 回显。
func TestCompareFromPricingViewBadgeMatrix(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 4, 10, 30, 0, 0, time.UTC)
	cases := []struct {
		name        string
		view        model.Pricing
		official    map[string]float64
		ratio       float64
		dimension   string
		wantRatio   string
		wantBasis   string
		wantVisible bool
		wantDims    []string
	}{
		{
			name: "per_second",
			view: model.Pricing{
				ModelName: "wan-video", BillingExpr: `tier("base", duration * 0.07)`,
				ModelRatio: 26.25, ChannelOfficialPerSecondUSD: 0.1,
			},
			official:    map[string]float64{"official_price_per_second": 0.1},
			ratio:       1,
			wantRatio:   "0.7000",
			wantBasis:   "PER_SECOND",
			wantVisible: true,
		},
		{
			name: "task_first_tier_matches_same_label_not_array_index",
			view: model.Pricing{
				ModelName:   "happyhorse-i2v",
				BillingExpr: `u("resolution") == "720P" ? tier("720p", u("seconds") * 0.07) : tier("480p", u("seconds") * 0.05)`,
				ChannelOfficialTiers: []model.PricingOfficialTier{
					{Label: "480P", USD: 0.1},
					{Label: "720P", USD: 0.14},
				},
			},
			ratio:       1,
			wantRatio:   "0.5000",
			wantBasis:   "FIRST_TIER:720P",
			wantVisible: true,
		},
		{
			name:        "request",
			view:        model.Pricing{ModelName: "image", QuotaType: 1, ModelPrice: 2.1},
			official:    map[string]float64{"model_price": 2},
			ratio:       1,
			wantRatio:   "1.0500",
			wantBasis:   "REQUEST",
			wantVisible: true,
		},
		{
			name:        "no_official_is_silent",
			view:        model.Pricing{ModelName: "plain", ModelRatio: 1},
			official:    map[string]float64{},
			ratio:       1,
			wantBasis:   "NOT_COMPARABLE",
			wantVisible: false,
		},
		{
			name: "non_billable_channel_row_is_silent",
			view: model.Pricing{
				ModelName: "needs-review", ModelRatio: 1,
				ChannelPricingStatus: "needs_review",
			},
			official:    map[string]float64{"model_ratio": 1},
			ratio:       1,
			wantBasis:   "NOT_COMPARABLE",
			wantVisible: false,
		},
		{
			name: "dimension_filter",
			view: model.Pricing{
				ModelName: "token", ModelRatio: 1, CompletionRatio: 2,
			},
			official:    map[string]float64{"model_ratio": 1, "completion_ratio": 2},
			ratio:       1,
			dimension:   "output",
			wantRatio:   "1.0000",
			wantBasis:   "TOKEN_RATIO",
			wantVisible: true,
			wantDims:    []string{"output"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := engine.CompareFromPricingView(&tc.view, tc.official, tc.ratio, tc.dimension, at)
			assert.Equal(t, tc.wantVisible, got.Badge.Visible)
			assert.Equal(t, tc.wantBasis, got.Badge.Basis)
			if tc.wantVisible {
				assert.Equal(t, tc.wantRatio, got.Badge.Ratio)
			}
			assert.Equal(t, tc.dimension, got.Dimension)
			assert.Equal(t, at.UTC().Format(time.RFC3339), got.At)
			assert.Equal(t, at.UTC().Format(time.RFC3339), got.Basis.EffectiveAt)
			if tc.wantDims != nil {
				require.Len(t, got.Dimensions, len(tc.wantDims))
				for _, key := range tc.wantDims {
					assert.Contains(t, got.Dimensions, key)
				}
			}
		})
	}
}

// TestCompareFromPricingViewUsesDecimalStrings 锁定比较 API 不再用裸 float64
// 序列化价格；展示值必须是可解析的十进制字符串。
func TestCompareFromPricingViewUsesDecimalStrings(t *testing.T) {
	result := PricingComparisonEngine{}.CompareFromPricingView(
		&model.Pricing{ModelName: "decimal", ModelRatio: 1 / 3.0, CompletionRatio: 3},
		map[string]float64{"model_ratio": 1 / 3.0, "completion_ratio": 3},
		1, "", time.Now().UTC(),
	)
	input, ok := result.Dimensions["input"]
	require.True(t, ok)
	assert.True(t, CompareDecimal(input.Official, "0.666667"), input.Official)
	assert.True(t, CompareDecimal(input.Utter, "0.666667"), input.Utter)
}

// TestComparisonTierSemanticsAndNotApplicable 锁定 §3.6：首档比较必须显式
// 声明基准档/生效档/条件域/单位/时区；不存在的维度必须标 NOT_APPLICABLE。
func TestComparisonTierSemanticsAndNotApplicable(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 4, 10, 30, 0, 0, time.UTC)
	view := model.Pricing{
		ModelName:   "happyhorse-i2v",
		BillingExpr: `u("resolution") == "720P" ? tier("720p", u("seconds") * 0.07) : tier("480p", u("seconds") * 0.05)`,
		ChannelOfficialTiers: []model.PricingOfficialTier{
			{Label: "480P", USD: 0.1},
			{Label: "720P", USD: 0.14},
		},
	}
	result := engine.CompareFromPricingView(&view, nil, 1, "", at)
	assert.Equal(t, "720P", result.Basis.TierSemantics.BaselineTier)
	assert.Equal(t, "720P", result.Basis.TierSemantics.ActiveTier)
	assert.Equal(t, "tier_condition", result.Basis.TierSemantics.ConditionScope)
	assert.Equal(t, TierSelectionFirstMatching, result.Basis.TierSemantics.TierSelectionStrategy,
		"档位选择策略必须显式声明，禁止按数组下标或猜测最低价")
	assert.Equal(t, "UTC", result.Basis.TierSemantics.Timezone)
	assert.Equal(t, at.UTC().Format(time.RFC3339), result.Basis.TierSemantics.EffectiveFrom)

	notApplicable := engine.CompareFromPricingView(
		&model.Pricing{ModelName: "token-only", ModelRatio: 1, CompletionRatio: 3},
		map[string]float64{"model_ratio": 1, "completion_ratio": 3},
		1, "cache_read", at,
	)
	dimension, ok := notApplicable.Dimensions["cache_read"]
	require.True(t, ok)
	assert.Equal(t, ComparisonStatusNotApplicable, dimension.Status)
	assert.Empty(t, dimension.Official)
	assert.Empty(t, dimension.Utter)
}

// TestValidateDeclaredBasePriceKindWiring 锁定 §6.2 基准声明已进入批量定价生产
// 路径（审计 R2 §6-P1-6）。现网前端零引用 base_price_kind，声明恒为空，三种
// legacy basis 必须全部放行（行为等价）；显式声明与 basis 冲突必须 fail-closed。
func TestValidateDeclaredBasePriceKindWiring(t *testing.T) {
	cases := []struct {
		name     string
		declared string
		basis    string
		wantPass bool
	}{
		// 历史配置（声明为空）→ legacy 映射，行为等价
		{"空声明-official", "", BatchPricingBasisOfficial, true},
		{"空声明-channel", "", BatchPricingBasisChannel, true},
		{"空声明-current", "", BatchPricingBasisCurrent, true},
		{"未知声明回退-old", "OLD_UNKNOWN", BatchPricingBasisOfficial, true},
		// 显式声明一致 → 放行
		{"官方声明-official", "OFFICIAL_PRICE", BatchPricingBasisOfficial, true},
		{"报价声明-channel", "UPSTREAM_QUOTE", BatchPricingBasisChannel, true},
		{"人工声明-current", "MANUAL_BASE_PRICE", BatchPricingBasisCurrent, true},
		// 冲突 → fail-closed
		{"官方声明配 channel 基准", "OFFICIAL_PRICE", BatchPricingBasisChannel, false},
		{"报价声明配 official 基准", "UPSTREAM_QUOTE", BatchPricingBasisOfficial, false},
		// 采购成本基准未验证 → fail-closed（即便将来 basis 映射可达）
		{"成本声明未验证", "PURCHASE_COST", BatchPricingBasisCurrent, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reason := validateDeclaredBasePriceKind(tc.declared, tc.basis)
			if tc.wantPass {
				assert.Empty(t, reason, "%s/%s 应放行", tc.declared, tc.basis)
			} else {
				assert.NotEmpty(t, reason, "%s/%s 必须 fail-closed", tc.declared, tc.basis)
			}
		})
	}
}

// TestCompareFromPricingViewReportsRealEvidenceStatus 锁定比较结果的状态字段
// 必须来自同一条证据链，禁止在引擎中硬编码 VERIFIED/CURRENT_VERIFIED。
func TestCompareFromPricingViewReportsRealEvidenceStatus(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Now().UTC()
	cases := []struct {
		name       string
		view       model.Pricing
		wantStatus string
		wantFresh  string
	}{
		{
			name: "当前有效官方价",
			view: model.Pricing{
				ModelName:                         "test-model",
				ChannelOfficialVerified:           true,
				ChannelOfficialVerificationStatus: string(model.PriceVerificationVerified),
				ChannelOfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
			},
			wantStatus: string(model.PriceVerificationVerified),
			wantFresh:  string(model.PriceFreshnessCurrentVerified),
		},
		{
			name: "过期历史可信价如实回报",
			view: model.Pricing{
				ModelName:                         "test-model",
				ChannelOfficialVerificationStatus: string(model.PriceVerificationStale),
				ChannelOfficialFreshnessState:     string(model.PriceFreshnessLastKnownGood),
			},
			wantStatus: string(model.PriceVerificationStale),
			wantFresh:  string(model.PriceFreshnessLastKnownGood),
		},
		{
			name: "待复核如实回报",
			view: model.Pricing{
				ModelName:                         "test-model",
				ChannelOfficialVerificationStatus: string(model.PriceVerificationNeedsReview),
				ChannelOfficialFreshnessState:     string(model.PriceFreshnessStale),
			},
			wantStatus: string(model.PriceVerificationNeedsReview),
			wantFresh:  string(model.PriceFreshnessStale),
		},
		{
			name: "缺失状态保持 fail-closed 默认值",
			view: model.Pricing{
				ModelName:               "test-model",
				ChannelOfficialVerified: true,
			},
			wantStatus: string(model.PriceVerificationUnverifiedValue),
			wantFresh:  string(model.PriceFreshnessStale),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := engine.CompareFromPricingView(&tc.view, nil, 1, "", at)
			assert.Equal(t, tc.wantStatus, got.VerificationStatus)
			assert.Equal(t, tc.wantFresh, got.FreshnessStatus)
		})
	}
}
