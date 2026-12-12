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
		uter           map[string]string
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
			got := engine.CompareFromDisplayContract("test-model", tc.official, tc.uter, tc.verified)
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
			// 这些用例验证比价算法本身；显式声明已验证证据以满足单一权威
			// 状态契约，缺失状态字段的角标一律 fail-closed。
			if tc.wantVisible {
				tc.view.ChannelOfficialVerificationStatus = string(model.PriceVerificationVerified)
				tc.view.ChannelOfficialFreshnessState = string(model.PriceFreshnessCurrentVerified)
			}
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
	assert.True(t, CompareDecimal(input.Uter, "0.666667"), input.Uter)
}

// TestComparisonTierSemanticsAndNotApplicable 锁定 §3.6：首档比较必须显式
// 声明基准档/生效档/条件域/单位/时区；不存在的维度必须标 NOT_APPLICABLE。
func TestComparisonTierSemanticsAndNotApplicable(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 4, 10, 30, 0, 0, time.UTC)
	view := model.Pricing{
		ModelName:                         "happyhorse-i2v",
		BillingExpr:                       `u("resolution") == "720P" ? tier("720p", u("seconds") * 0.07) : tier("480p", u("seconds") * 0.05)`,
		ChannelOfficialVerificationStatus: string(model.PriceVerificationVerified),
		ChannelOfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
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
	assert.Empty(t, dimension.Uter)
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

// TestTokenExpressionBadgeUsesUSDPerMillionScale 锁定 token 表达式角标的唯一
// 换算口径。表达式系数是 USD/1M token：以 P=1_000_000 求值时必须除以 1e6，
// 以 P=1 求值时不得再乘 1e6。修复前 gemini-4-carbon 会算出 x700000。
func TestTokenExpressionBadgeUsesUSDPerMillionScale(t *testing.T) {
	engine := PricingComparisonEngine{}
	peakAt := time.Date(2026, 12, 5, 8, 0, 0, 0, time.UTC)
	discountAt := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	cases := []struct {
		name            string
		view            model.Pricing
		official        map[string]float64
		at              time.Time
		wantRatio       string
		wantBasis       string
		wantInputUSD    string
		wantOfficialUSD string
		wantHidden      bool
	}{
		{
			name: "time_tier_peak",
			view: model.Pricing{
				ModelName: "gemini-4-carbon",
				BillingExpr: `((month("UTC") == 10 && day("UTC") >= 14) || month("UTC") == 11) ` +
					`? tier("discount", p * 1.4 + c * 7 + cr * 0.07) ` +
					`: tier("peak", p * 2.8 + c * 14 + cr * 0.14)`,
			},
			official:        map[string]float64{"model_ratio": 2, "completion_ratio": 5},
			at:              peakAt,
			wantRatio:       "0.7000",
			wantBasis:       "TOKEN_TIER",
			wantInputUSD:    "2.800000",
			wantOfficialUSD: "4.000000",
		},
		{
			name: "time_tier_discount",
			view: model.Pricing{
				ModelName: "gemini-4-carbon",
				BillingExpr: `((month("UTC") == 10 && day("UTC") >= 14) || month("UTC") == 11) ` +
					`? tier("discount", p * 1.4 + c * 7 + cr * 0.07) ` +
					`: tier("peak", p * 2.8 + c * 14 + cr * 0.14)`,
			},
			official:        map[string]float64{"model_ratio": 2, "completion_ratio": 5},
			at:              discountAt,
			wantRatio:       "0.3500",
			wantBasis:       "TOKEN_TIER",
			wantInputUSD:    "1.400000",
			wantOfficialUSD: "4.000000",
		},
		{
			name: "long_context_uses_display_first_tier",
			view: model.Pricing{
				ModelName: "gpt-5.5",
				BillingExpr: `len <= 272000 ? tier("standard", p * 3.5 + c * 21 + cr * 0.35) ` +
					`: tier("long_context", p * 7 + c * 31.5 + cr * 0.7)`,
			},
			official:        map[string]float64{"model_ratio": 2.5},
			at:              peakAt,
			wantRatio:       "0.7000",
			wantBasis:       "TOKEN_TIER",
			wantInputUSD:    "3.500000",
			wantOfficialUSD: "5.000000",
		},
		{
			name: "qwen3.6_flash_display_first_tier",
			view: model.Pricing{
				ModelName: "qwen3.6-flash",
				BillingExpr: `len <= 32768 ? tier("standard", p * 3 + c * 15 + cr * 0.3) ` +
					`: tier("long_context", p * 12.02 + c * 60.1 + cr * 1.202)`,
			},
			official:        map[string]float64{"model_ratio": 1},
			at:              peakAt,
			wantRatio:       "1.5000",
			wantBasis:       "TOKEN_TIER",
			wantInputUSD:    "3.000000",
			wantOfficialUSD: "2.000000",
		},
		{
			name: "gemini_3_1_pro_preview_display_first_tier",
			view: model.Pricing{
				ModelName: "gemini-3.1-pro-preview",
				BillingExpr: `len <= 128000 ? tier("standard", p * 1.4 + c * 7 + cr * 0.14) ` +
					`: tier("long_context", p * 2.8 + c * 14 + cr * 0.28)`,
			},
			official:        map[string]float64{"model_ratio": 1},
			at:              peakAt,
			wantRatio:       "0.7000",
			wantBasis:       "TOKEN_TIER",
			wantInputUSD:    "1.400000",
			wantOfficialUSD: "2.000000",
		},
		{
			name: "claude_haiku_5_5_display_first_tier",
			view: model.Pricing{
				ModelName: "claude-haiku-5-5",
				BillingExpr: `len <= 200000 ? tier("standard", p * 1.4 + c * 7 + cr * 0.14) ` +
					`: tier("long_context", p * 7 + c * 35 + cr * 0.7)`,
			},
			official:        map[string]float64{"model_ratio": 1},
			at:              peakAt,
			wantRatio:       "0.7000",
			wantBasis:       "TOKEN_TIER",
			wantInputUSD:    "1.400000",
			wantOfficialUSD: "2.000000",
		},
		{
			name: "first_tier_parser_fallback",
			view: model.Pricing{
				ModelName:   "token-fallback",
				BillingExpr: `tier("base", p * (2.8))`,
				ChannelOfficialTiers: []model.PricingOfficialTier{
					{Label: "base", USD: 4},
				},
			},
			official:        map[string]float64{"model_ratio": 2},
			at:              peakAt,
			wantRatio:       "0.7000",
			wantBasis:       "FIRST_TIER:base",
			wantInputUSD:    "2.800000",
			wantOfficialUSD: "4.000000",
		},
		{
			name: "task_expression_is_fail_closed",
			view: model.Pricing{
				ModelName:   "task-token-mix",
				BillingExpr: `u("resolution") == "720P" ? tier("720p", p * 3) : tier("480p", p * 6)`,
			},
			official:   map[string]float64{"model_ratio": 1},
			at:         peakAt,
			wantBasis:  "NOT_COMPARABLE",
			wantHidden: true,
		},
		{
			name: "per_image_path_unchanged",
			view: model.Pricing{
				ModelName:   "gpt-image-2",
				BillingExpr: `u("size") == "1K" ? tier("1k", u("image_count") * 0.04) : tier("2k", u("image_count") * 0.08)`,
			},
			official:  map[string]float64{"official_price_per_image": 0.05},
			at:        peakAt,
			wantRatio: "1.6000",
			wantBasis: "PER_IMAGE",
		},
		{
			name: "per_second_path_unchanged",
			view: model.Pricing{
				ModelName:                   "wan-video",
				BillingExpr:                 `tier("base", duration * 0.07)`,
				ModelRatio:                  26.25,
				ChannelOfficialPerSecondUSD: 0.1,
			},
			official:  map[string]float64{"official_price_per_second": 0.1},
			at:        peakAt,
			wantRatio: "0.7000",
			wantBasis: "PER_SECOND",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 角标可见性有单一状态门禁：可见必须同时是 VERIFIED + CURRENT_VERIFIED。
			// 本用例验证的是 USD/1M 换算法则，因此按契约补齐已验证证据；
			// task_expression_is_fail_closed 仍会因表达式不可归因而隐藏。
			tc.view.ChannelOfficialVerificationStatus = string(model.PriceVerificationVerified)
			tc.view.ChannelOfficialFreshnessState = string(model.PriceFreshnessCurrentVerified)

			got := engine.CompareFromPricingView(&tc.view, tc.official, 1, "", tc.at)
			if tc.wantHidden {
				assert.False(t, got.Badge.Visible)
				assert.Empty(t, got.Badge.Ratio)
				assert.Equal(t, tc.wantBasis, got.Badge.Basis)
				return
			}
			require.True(t, got.Badge.Visible)
			assert.Equal(t, string(model.PriceVerificationVerified), got.VerificationStatus)
			assert.Equal(t, string(model.PriceFreshnessCurrentVerified), got.FreshnessStatus)
			assert.Equal(t, tc.wantRatio, got.Badge.Ratio)
			assert.Equal(t, tc.wantBasis, got.Badge.Basis)
			if tc.wantInputUSD == "" && tc.wantOfficialUSD == "" {
				return
			}
			input, ok := got.Dimensions["input"]
			require.True(t, ok)
			assert.Equal(t, tc.wantInputUSD, input.Uter)
			assert.Equal(t, tc.wantOfficialUSD, input.Official)
		})
	}
}

// TestComparisonBadgeOfficialEvidenceGate 锁定审计 P0-1：角标必须和逐维
// Ratio 走同一套官方价证据门禁。未验证/过期/待复核/历史可信价一律不显示，
// 且 basis 给出可诊断原因；全局有效证据则允许显示。
func TestComparisonBadgeOfficialEvidenceGate(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	newView := func(status, freshness string) model.Pricing {
		return model.Pricing{
			ModelName:                         "gate-model",
			ModelRatio:                        0.6,
			ChannelOfficialModelRatio:         1,
			ChannelOfficialVerified:           true,
			ChannelOfficialVerificationStatus: status,
			ChannelOfficialFreshnessState:     freshness,
		}
	}
	cases := []struct {
		name        string
		status      string
		freshness   string
		evidence    ComparisonEvidence
		wantVisible bool
		wantBasis   string
	}{
		{
			name:        "verified_current_shows_badge",
			status:      string(model.PriceVerificationVerified),
			freshness:   string(model.PriceFreshnessCurrentVerified),
			evidence:    ComparisonEvidence{OfficialBasisVerified: true},
			wantVisible: true,
			wantBasis:   "TOKEN_RATIO",
		},
		{
			name:      "unverified_hides_badge",
			status:    string(model.PriceVerificationUnverifiedValue),
			freshness: string(model.PriceFreshnessStale),
			evidence:  ComparisonEvidence{OfficialBasisVerified: true, HideReason: "OFFICIAL_UNVERIFIED"},
			wantBasis: "OFFICIAL_UNVERIFIED",
		},
		{
			name:      "needs_review_hides_badge",
			status:    string(model.PriceVerificationNeedsReview),
			freshness: string(model.PriceFreshnessStale),
			evidence:  ComparisonEvidence{OfficialBasisVerified: true, HideReason: "OFFICIAL_UNVERIFIED"},
			wantBasis: "OFFICIAL_UNVERIFIED",
		},
		{
			name:      "stale_hides_badge",
			status:    string(model.PriceVerificationVerified),
			freshness: string(model.PriceFreshnessStale),
			evidence:  ComparisonEvidence{OfficialBasisVerified: true, HideReason: "OFFICIAL_STALE"},
			wantBasis: "OFFICIAL_STALE",
		},
		{
			name:      "last_known_good_hides_badge",
			status:    string(model.PriceVerificationVerified),
			freshness: string(model.PriceFreshnessLastKnownGood),
			evidence:  ComparisonEvidence{OfficialBasisVerified: true, HideReason: "OFFICIAL_STALE"},
			wantBasis: "OFFICIAL_STALE",
		},
		{
			name:      "missing_official_basis_hides_badge",
			status:    string(model.PriceVerificationVerified),
			freshness: string(model.PriceFreshnessCurrentVerified),
			evidence:  ComparisonEvidence{HideReason: "OFFICIAL_PRICE_MISSING"},
			wantBasis: "OFFICIAL_PRICE_MISSING",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := newView(tc.status, tc.freshness)
			got := engine.CompareFromPricingViewWithEvidence(
				&view, map[string]float64{"model_ratio": 1}, 1, "", at, tc.evidence,
			)
			assert.Equal(t, tc.wantVisible, got.Badge.Visible)
			assert.Equal(t, tc.wantBasis, got.Badge.Basis)
			if !tc.wantVisible {
				assert.Empty(t, got.Badge.Ratio)
			}
		})
	}
}

// TestComparisonBadgeUsesGlobalOfficialTiers 锁定审计 P0-2：渠道行只带
// 销售表达式、不带官方档位时，全局已验证档位仍须参与同条件比较；
// 档位顺序不同不得按下标对齐，条件不匹配则 fail-closed。
func TestComparisonBadgeUsesGlobalOfficialTiers(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name      string
		expr      string
		tiers     []model.PricingOfficialTier
		wantRatio string
		wantBasis string
	}{
		{
			name: "global_tier_when_channel_row_has_none",
			expr: `u("resolution") == "720P" ? tier("720p", u("seconds") * 0.07) : tier("480p", u("seconds") * 0.05)`,
			tiers: []model.PricingOfficialTier{
				{Label: "480P", USD: 0.1},
				{Label: "720P", USD: 0.14},
			},
			wantRatio: "0.5000",
			wantBasis: "FIRST_TIER:720P",
		},
		{
			name: "reordered_tiers_match_by_condition",
			expr: `u("resolution") == "720P" ? tier("720p", u("seconds") * 0.07) : tier("480p", u("seconds") * 0.05)`,
			tiers: []model.PricingOfficialTier{
				{Label: "720P", USD: 0.14},
				{Label: "480P", USD: 0.1},
			},
			wantRatio: "0.5000",
			wantBasis: "FIRST_TIER:720P",
		},
		{
			name: "unmatched_tier_is_silent",
			expr: `u("resolution") == "4K" ? tier("4k", u("seconds") * 0.07) : tier("480p", u("seconds") * 0.05)`,
			tiers: []model.PricingOfficialTier{
				{Label: "720P", USD: 0.14},
				{Label: "480P", USD: 0.1},
			},
			wantBasis: "NOT_COMPARABLE",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := model.Pricing{
				ModelName:                         "tiered-model",
				BillingExpr:                       tc.expr,
				ChannelOfficialVerificationStatus: string(model.PriceVerificationVerified),
				ChannelOfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
			}
			got := engine.CompareFromPricingViewWithEvidence(
				&view, map[string]float64{}, 1, "", at,
				ComparisonEvidence{
					OfficialBasisVerified: true,
					OfficialTiers:         tc.tiers,
				},
			)
			assert.Equal(t, tc.wantBasis == "NOT_COMPARABLE", !got.Badge.Visible)
			assert.Equal(t, tc.wantBasis, got.Badge.Basis)
			if tc.wantRatio != "" {
				assert.Equal(t, tc.wantRatio, got.Badge.Ratio)
			}
		})
	}
}

// TestComparisonBadgeAppliesGroupRatioOnce 锁定审计 P0-3：分组倍率只在
// 售价/官方价上应用一次；discount_plus 已体现在售价表达式里，比较引擎
// 不得再次加点，也不得把渠道采购价直接当售价。
func TestComparisonBadgeAppliesGroupRatioOnce(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	view := model.Pricing{
		ModelName:                         "discount-plus",
		ModelRatio:                        0.7,
		ChannelOfficialVerificationStatus: string(model.PriceVerificationVerified),
		ChannelOfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
	}
	// 采购价 0.6 + 官方 1 × 0.1 = 售价 0.7；分组倍率 0.8 后应为 x0.56。
	got := engine.CompareFromPricingViewWithEvidence(
		&view, map[string]float64{"model_ratio": 1}, 0.8, "", at,
		ComparisonEvidence{OfficialBasisVerified: true},
	)
	assert.True(t, got.Badge.Visible)
	assert.Equal(t, "0.5600", got.Badge.Ratio)
}

// TestComparisonDimensionsAreIndependent 锁定审计 P0-4：cache_write / image /
// audio 等维度必须独立计算，缺维度不得借用 input 倍率，且全部受同一证据门禁。
func TestComparisonDimensionsAreIndependent(t *testing.T) {
	ptr := func(v float64) *float64 { return &v }
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	view := model.Pricing{
		ModelName:                         "multi-dim",
		ModelRatio:                        0.6,
		CompletionRatio:                   2,
		CacheRatio:                        ptr(0.1),
		CreateCacheRatio:                  ptr(1.25),
		ImageRatio:                        ptr(2),
		AudioRatio:                        ptr(3),
		AudioCompletionRatio:              ptr(4),
		ChannelOfficialVerified:           true,
		ChannelOfficialVerificationStatus: string(model.PriceVerificationVerified),
		ChannelOfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
	}
	official := map[string]float64{
		"model_ratio":            1,
		"completion_ratio":       2,
		"cache_ratio":            0.1,
		"create_cache_ratio":     1,
		"image_ratio":            2,
		"image_output_ratio":     3,
		"audio_ratio":            3,
		"audio_completion_ratio": 4,
	}
	got := engine.CompareFromPricingViewWithEvidence(
		&view, official, 1, "", at, ComparisonEvidence{OfficialBasisVerified: true},
	)
	cases := []struct {
		dim  string
		want string
	}{
		{"input", "0.6000"},
		{"output", "0.6000"},
		{"cache_read", "0.6000"},
		{"cache_write", "0.7500"},
		{"image", "0.6000"},
		{"audio_input", "0.6000"},
		{"audio_output", "0.6000"},
	}
	for _, tc := range cases {
		dim, ok := got.Dimensions[tc.dim]
		require.True(t, ok, "dimension %s must be produced", tc.dim)
		assert.Equal(t, string(model.PriceVerificationVerified), dim.Status)
		assert.Equal(t, tc.want, dim.Ratio, "dimension %s", tc.dim)
	}
	// 官方图像输出有价但没有独立渠道售价：只记录官方价，绝不借用 image 输入倍率。
	imageOutput := got.Dimensions["image_output"]
	assert.NotEmpty(t, imageOutput.Official)
	assert.Empty(t, imageOutput.Ratio)
	assert.Equal(t, string(model.PriceVerificationUnverifiedValue), imageOutput.Status)

	// 未验证证据下所有维度都不产出 Ratio。
	view.ChannelOfficialVerificationStatus = string(model.PriceVerificationUnverifiedValue)
	unverified := engine.CompareFromPricingViewWithEvidence(
		&view, official, 1, "", at,
		ComparisonEvidence{OfficialBasisVerified: true, HideReason: "OFFICIAL_UNVERIFIED"},
	)
	for _, tc := range cases {
		assert.Empty(t, unverified.Dimensions[tc.dim].Ratio, "dimension %s", tc.dim)
	}
}

// TestCardOriginalFlatRatioComparisonKeepsCacheDimensions 锁定两张浏览器截图
// 的共同缺陷：Uter-Router 的 flat per_1m_token 行没有 billing_expr，③优特原价
// 比价走 preferStaticFirstTier=true。旧实现把平面 cache_ratio 的回退分支也
// 一并关掉，于是 input/output 有 -15%/-62%，缓存读/写却因优特价为空而
// fail-closed 留空。cache_ratio / create_cache_ratio 本身就是已落库的静态
// 首档系数，必须在③基准下同样参与逐维比较。
func TestCardOriginalFlatRatioComparisonKeepsCacheDimensions(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	cases := []struct {
		name            string
		modelRatio      float64
		completionRatio float64
		cacheRatio      *float64
		createCache     *float64
		cardInput       float64
		cardOutput      float64
		cardCache       float64
		cardCacheWrite  float64
		want            map[string]string
	}{
		{
			name:            "gemini-3.1-flash-lite 平面倍率行",
			modelRatio:      0.09375 / 2,
			completionRatio: 6,
			cacheRatio:      ptrFloat64ForTest(0.1),
			cardInput:       0.25,
			cardOutput:      1.5,
			cardCache:       0.025,
			want: map[string]string{
				"input":      "0.3750",
				"output":     "0.3750",
				"cache_read": "0.3750",
			},
		},
		{
			name:            "gemini-4-neon 平面倍率行含缓存写",
			modelRatio:      2.55 / 2,
			completionRatio: 5,
			cacheRatio:      ptrFloat64ForTest(0.05),
			createCache:     ptrFloat64ForTest(1.25),
			cardInput:       3,
			cardOutput:      15,
			cardCache:       0.15,
			cardCacheWrite:  3.75,
			want: map[string]string{
				"input":       "0.8500",
				"output":      "0.8500",
				"cache_read":  "0.8500",
				"cache_write": "0.8500",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := model.Pricing{
				ModelName:        tc.name,
				ModelRatio:       tc.modelRatio,
				CompletionRatio:  tc.completionRatio,
				CacheRatio:       tc.cacheRatio,
				CreateCacheRatio: tc.createCache,
				CardOriginalPrice: &model.ChannelPricingTier{
					Unit:                     "per_1m_token",
					InputPerMillionUSD:       model.MoneyFromFloatPtr(ptrFloat64ForTest(tc.cardInput)),
					OutputPerMillionUSD:      model.MoneyFromFloatPtr(ptrFloat64ForTest(tc.cardOutput)),
					CachePerMillionUSD:       model.MoneyFromFloatPtr(ptrFloat64ForTest(tc.cardCache)),
					CreateCachePerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(tc.cardCacheWrite)),
				},
			}
			got := engine.CompareFromPricingViewWithEvidence(
				&view, nil, 1, "", at,
				ComparisonEvidence{OfficialBasisVerified: true, CardOriginalBasis: true},
			)
			for key, want := range tc.want {
				dim, ok := got.Dimensions[key]
				require.True(t, ok, "%s must be produced", key)
				assert.Equal(t, string(model.PriceVerificationVerified), dim.Status, key)
				assert.Equal(t, want, dim.Ratio, "%s ratio", key)
				assert.NotEmpty(t, dim.Uter, "%s must have a sale price", key)
			}
		})
	}
}

// TestTieredExprComparisonKeepsEveryTokenDimension 锁定 tiered_expr 行必须逐维
// 回到表达式求值。
//
// 这类行的 model_ratio / completion_ratio / cache_ratio / create_cache_ratio
// 全为 0 或 nil（价格由 billing_expr 承载）。历史实现按平面倍率相乘，于是
// output 与 cache_read / cache_write 的优特价恒为 0，被 decimalString 变成
// 空串并标成 UNVERIFIED —— 卡片只剩输入一列，角标也只剩一个维度。
func TestTieredExprComparisonKeepsEveryTokenDimension(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 8, 1, 0, 0, 0, time.UTC)
	// 真实品牌渠道售价：②优特官方价 2/10 的表达式 × 0.3 倍率。
	view := model.Pricing{
		ModelName:                         "claude-sonnet-5",
		BillingExpr:                       `tier("standard", p * 0.6 + cr * 0.06 + cc * 0.75 + cc1h * 1.2 + c * 3)`,
		ModelRatio:                        0,
		CompletionRatio:                   0,
		ChannelOfficialModelRatio:         1,
		ChannelOfficialCompletionRatio:    5,
		ChannelOfficialCacheRatio:         0.1,
		ChannelOfficialCreateCacheRatio:   1.25,
		ChannelOfficialVerificationStatus: string(model.PriceVerificationVerified),
		ChannelOfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
		CardOriginalPrice: &model.ChannelPricingTier{
			Unit:                     "per_1m_token",
			InputPerMillionUSD:       model.MoneyFromFloatPtr(ptrFloat64ForTest(2)),
			OutputPerMillionUSD:      model.MoneyFromFloatPtr(ptrFloat64ForTest(10)),
			CachePerMillionUSD:       model.MoneyFromFloatPtr(ptrFloat64ForTest(0.2)),
			CreateCachePerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(2.5)),
		},
	}
	result := engine.CompareFromPricingView(&view, nil, 1, "", at)
	cases := map[string]string{
		"input":       "0.600000",
		"output":      "3.000000",
		"cache_read":  "0.060000",
		"cache_write": "0.750000",
	}
	for key, want := range cases {
		dim, ok := result.Dimensions[key]
		require.True(t, ok, "%s must exist", key)
		assert.True(t, CompareDecimal(dim.Uter, want),
			"%s uter=%q want=%q", key, dim.Uter, want)
		assert.NotEmpty(t, dim.Official, "%s official must exist", key)
	}
}

// TestCardOriginalBadgeUsesStaticFirstTierNotCurrentTimeMultiplier 锁定截图缺陷：
// Uter-Router 上游已降价 30%（7 折），折扣加点 0.1 后应为 8 折。表达式外层的
// weekday 低谷乘子只能影响当前计费，不能进入②卡片原价的角标比较；否则
// 8 折会被再次折半成 4 折。普通官方价渠道的动态时间档契约保持不变。
func TestCardOriginalBadgeUsesStaticFirstTierNotCurrentTimeMultiplier(t *testing.T) {
	engine := PricingComparisonEngine{}
	// 2026-12-06 18:00 Asia/Shanghai 为周日低谷，外部乘子实际取 0.5。
	at := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	cardInput := 0.3 / 6.69
	cardOutput := 1.5 / 6.69
	view := model.Pricing{
		ModelName: "deepseek-v4-pro",
		BillingExpr: `(tier("base", p * 0.0358739542 + c * 0.179369771)) * ` +
			`(weekday("Asia/Shanghai") == 0 ? 0.5 : 1)`,
		CardOriginalPrice: &model.ChannelPricingTier{
			Unit:                "per_1m_token",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(cardInput)),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(cardOutput)),
		},
	}
	result := engine.CompareFromPricingViewWithEvidence(
		&view, nil, 1, "", at,
		ComparisonEvidence{OfficialBasisVerified: true, CardOriginalBasis: true},
	)
	require.True(t, result.Badge.Visible)
	assert.Equal(t, "0.8000", result.Badge.Ratio)
	assert.Equal(t, "TOKEN_TIER", result.Badge.Basis)
	assert.True(t, result.VerificationStatus == string(model.PriceVerificationVerified))

	input := result.Dimensions["input"]
	require.NotEmpty(t, input.Official)
	require.NotEmpty(t, input.Uter)
	assert.Equal(t, "0.8000", input.Ratio)
	assert.True(t, CompareDecimal(input.Uter, "0.035874"), "角标不得使用 Sunday 0.5 乘子后的 0.017937")
	output := result.Dimensions["output"]
	require.NotEmpty(t, output.Official)
	require.NotEmpty(t, output.Uter)
	assert.Equal(t, "0.8000", output.Ratio)
}

// TestExternalTimeMultiplierUsesStaticFirstTierForAllProviders 锁定同类渠道：
// 只要表达式是单一首档 + 外层时段乘子，任何 provider 的角标都不能把当前
// 低谷乘子二次计入首档比较；真正的多档时间条件仍走按 at 选档的既有契约。
func TestExternalTimeMultiplierUsesStaticFirstTierForAllProviders(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	officialInput := 0.3 / 6.69
	view := model.Pricing{
		ModelName: "other-provider-time-multiplier",
		BillingExpr: `(tier("base", p * 0.0358739542 + c * 0.179369771)) * ` +
			`(weekday("Asia/Shanghai") == 0 ? 0.5 : 1)`,
		ChannelOfficialVerificationStatus: string(model.PriceVerificationVerified),
		ChannelOfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
	}
	result := engine.CompareFromPricingView(
		&view, map[string]float64{"model_ratio": officialInput / 2}, 1, "", at,
	)
	require.True(t, result.Badge.Visible)
	assert.Equal(t, "0.8000", result.Badge.Ratio)
	assert.Equal(t, "0.8000", result.Dimensions["input"].Ratio)
}

// TestComparisonCacheWriteLongTTLDimensions 锁定 cc1h / cc12h 两个长缓存写
// 维度必须像 5m 缓存写一样参与逐维角标比较。历史实现只在表达式求值映射里
// 认识 cache_write_1h，却从未在比较主流程里 put 出来，导致定价卡片明明有
// 「缓存写 (1h)」一列且官方价齐全，该列却没有角标。
func TestComparisonCacheWriteLongTTLDimensions(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 8, 1, 0, 0, 0, time.UTC)
	view := model.Pricing{
		ModelName:                         "claude-long-cache",
		BillingExpr:                       `tier("standard", p * 0.6 + cr * 0.06 + cc * 0.75 + cc1h * 1.2 + cc12h * 2 + c * 3)`,
		ModelRatio:                        0,
		CompletionRatio:                   0,
		ChannelOfficialVerificationStatus: string(model.PriceVerificationVerified),
		ChannelOfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
	}
	official := map[string]float64{
		"model_ratio":            1,
		"completion_ratio":       5,
		"cache_ratio":            0.1,
		"create_cache_ratio":     1.25,
		"create_cache_1h_ratio":  2,
		"create_cache_12h_ratio": 3,
	}
	result := engine.CompareFromPricingViewWithEvidence(
		&view, official, 1, "", at,
		ComparisonEvidence{OfficialBasisVerified: true},
	)
	cases := []struct {
		key      string
		uter     string
		official string
		ratio    string
	}{
		{"cache_write_1h", "1.200000", "4.000000", "0.3000"},
		{"cache_write_12h", "2.000000", "6.000000", "0.3333"},
	}
	for _, tc := range cases {
		dim, ok := result.Dimensions[tc.key]
		require.True(t, ok, "%s must be produced", tc.key)
		assert.True(t, CompareDecimal(dim.Uter, tc.uter), "%s uter=%q want=%q", tc.key, dim.Uter, tc.uter)
		assert.True(t, CompareDecimal(dim.Official, tc.official), "%s official=%q want=%q", tc.key, dim.Official, tc.official)
		assert.Equal(t, string(model.PriceVerificationVerified), dim.Status, "%s status", tc.key)
		assert.True(t, CompareDecimal(dim.Ratio, tc.ratio), "%s ratio=%q want=%q", tc.key, dim.Ratio, tc.ratio)
	}
}

// TestTimeGatedMultiTierBadgeUsesCurrentTier 锁定 gemini-4-carbon / gemini-4-argon
// 的定价卡片角标缺陷：表达式是按 month() 切换的多档结构，首档 discount 只在
// 10-11 月生效，当前（12 月）应取 peak 档。②卡片原价比价(preferStaticFirstTier)
// 此前无条件走 FirstTierDimensionPrices 正则取文本首档 discount 静态系数 2，
// 与②分母 peak 档 4 错配，角标被算成 0.35（x0.35 / -65%），而卡片售价是
// 当前档 4×组倍率 0.7 = 2.8，正确角标应为 2.8/4 = 0.7。
//
// 单档+外层时段乘子（tier("base",...) * weekday(...)）仍必须走静态首档，
// 由 TestCardOriginalBadgeUsesStaticFirstTierNotCurrentTimeMultiplier 守卫；
// 分辨率/长度分档的多 tier 首档是正确展示档，也不受本修复影响。
func TestTimeGatedMultiTierBadgeUsesCurrentTier(t *testing.T) {
	engine := PricingComparisonEngine{}
	// 2026-12-11：peak 档生效（discount 档仅在 10/14-11 月）。
	at := time.Date(2026, 12, 11, 5, 0, 0, 0, time.UTC)
	// 真实 pricing API 下发的表达式已把组倍率 0.7 烘焙进系数：peak=p*2.8/c*14/cr*0.14，
	// discount=p*1.4/c*7/cr*0.07。②卡片原价(分母)仍是未乘倍率的 4/20/0.2。
	const carbonExpr = `((month("UTC") == 10 && day("UTC") >= 14) || month("UTC") == 11) ? tier("discount", p * 1.4 + c * 7 + cr * 0.07) : tier("peak", p * 2.8 + c * 14 + cr * 0.14)`
	// ②卡片原价 = peak 档静态值 4/20/0.2 → official model_ratio=2, completion=10, cache=0.05。
	view := model.Pricing{
		ModelName:   "gemini-4-carbon",
		BillingExpr: carbonExpr,
		CardOriginalPrice: &model.ChannelPricingTier{
			Unit:                "per_1m_token",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(4)),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(20)),
			CachePerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(0.2)),
		},
	}
	official := map[string]float64{
		"model_ratio":      2,
		"completion_ratio": 10,
		"cache_ratio":      0.05,
	}
	// displayRatio=1：组倍率已烘焙进表达式系数，比较 API 不再二次乘倍率。
	// 角标 = 当前档 2.8 / ②原价 4 = 0.7。
	result := engine.CompareFromPricingViewWithEvidence(
		&view, official, 1, "", at,
		ComparisonEvidence{OfficialBasisVerified: true, CardOriginalBasis: true},
	)
	require.True(t, result.Badge.Visible)
	assert.Equal(t, "0.7000", result.Badge.Ratio, "角标必须是当前档 2.8/4=0.7，而非促销首档 1.4/4=0.35")

	input := result.Dimensions["input"]
	require.NotEmpty(t, input.Uter)
	assert.True(t, CompareDecimal(input.Uter, "2.800000"), "uter 必须是当前 peak 档含倍率 2.8，而非 discount 首档 1.4")
	assert.True(t, CompareDecimal(input.Ratio, "0.7000"))
	output := result.Dimensions["output"]
	require.NotEmpty(t, output.Uter)
	assert.True(t, CompareDecimal(output.Uter, "14.000000"))
	cache := result.Dimensions["cache_read"]
	require.NotEmpty(t, cache.Uter)
	assert.True(t, CompareDecimal(cache.Uter, "0.140000"))
}

// TestComparisonDimensionsCoverVisibleDiscountRows 锁定展示层交叉验证：
// 卡片上每个有③原价与⑥售价的维度，后端统一比较结果都必须给出同口径
// VERIFIED ratio。此前 image_output 的售价侧被硬编码为空，按秒多档模型
// 完全没有 tier:* 维度，导致角标与逐维折扣来自同一价格却表现不一致。
func TestComparisonDimensionsCoverVisibleDiscountRows(t *testing.T) {
	engine := PricingComparisonEngine{}
	at := time.Date(2026, 12, 12, 3, 0, 0, 0, time.UTC)
	evidence := ComparisonEvidence{
		OfficialBasisVerified: true,
		CardOriginalBasis:     true,
	}

	t.Run("gemini image output and cache", func(t *testing.T) {
		view := model.Pricing{
			ModelName:   "gemini-3.1-flash-image",
			BillingExpr: `tier("base", p * 0.25 + c * 0.375 + cr * 0.25 + cc * 0.375 + img_o * 60 + img_cr * 10)`,
			CardOriginalPrice: &model.ChannelPricingTier{
				Unit:                     "per_1m_token",
				InputPerMillionUSD:       model.MoneyFromFloatPtr(ptrFloat64ForTest(0.5)),
				OutputPerMillionUSD:      model.MoneyFromFloatPtr(ptrFloat64ForTest(0.75)),
				CachePerMillionUSD:       model.MoneyFromFloatPtr(ptrFloat64ForTest(0.5)),
				CreateCachePerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(0.75)),
				ImageOutputPerMillionUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(120)),
				ImageCachePerMillionUSD:  model.MoneyFromFloatPtr(ptrFloat64ForTest(20)),
			},
		}
		result := engine.CompareFromPricingViewWithEvidence(
			&view, nil, 1, "", at, evidence,
		)
		require.True(t, result.Badge.Visible)
		assert.Equal(t, "0.5000", result.Badge.Ratio)

		imageOutput := result.Dimensions["image_output"]
		require.Equal(t, string(model.PriceVerificationVerified), imageOutput.Status)
		assert.True(t, CompareDecimal(imageOutput.Official, "120.000000"), imageOutput.Official)
		assert.True(t, CompareDecimal(imageOutput.Uter, "60.000000"), imageOutput.Uter)
		assert.Equal(t, "0.5000", imageOutput.Ratio, "角标与图像输出折扣必须同口径")

		imageCache := result.Dimensions["image_cache"]
		require.Equal(t, string(model.PriceVerificationVerified), imageCache.Status)
		assert.True(t, CompareDecimal(imageCache.Official, "20.000000"), imageCache.Official)
		assert.True(t, CompareDecimal(imageCache.Uter, "10.000000"), imageCache.Uter)
		assert.Equal(t, "0.5000", imageCache.Ratio)
	})

	t.Run("minimax per second tiers", func(t *testing.T) {
		view := model.Pricing{
			ModelName:   "MiniMax-H3-Max",
			BillingExpr: `has(lower(param("size")), "480") ? tier("480p", duration * 0.0295522388) : tier("768p", duration * 0.0447761195)`,
			CardOriginalPrice: &model.ChannelPricingTier{
				Unit:       "per_second",
				PerUnitUSD: model.MoneyFromFloatPtr(ptrFloat64ForTest(0.0746268657)),
			},
			CardOriginalTiers: []model.PricingOfficialTier{
				{Label: "480p", USD: 0.0492537313, Dimension: "per_second"},
				{Label: "768p", USD: 0.0746268657, Dimension: "per_second"},
			},
		}
		result := engine.CompareFromPricingViewWithEvidence(
			&view, nil, 1, "", at, evidence,
		)
		require.True(t, result.Badge.Visible)
		assert.Equal(t, "0.6000", result.Badge.Ratio)

		for _, tc := range []struct {
			label string
			key   string
		}{
			{label: "480p", key: "tier:480p"},
			{label: "768p", key: "tier:768p"},
		} {
			dimension := result.Dimensions[tc.key]
			require.Equal(t, string(model.PriceVerificationVerified), dimension.Status, tc.label)
			assert.Equal(t, "0.6000", dimension.Ratio, tc.label)
		}
	})
}
