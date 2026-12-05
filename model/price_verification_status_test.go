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
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestParsePriceVerificationStatusMatrix 覆盖四状态 + 别名 + 大小写/空格 + 未知 fail-closed。
func TestParsePriceVerificationStatusMatrix(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want PriceVerificationStatus
	}{
		{"已验证", "VERIFIED", PriceVerificationVerified},
		{"已验证小写", "verified", PriceVerificationVerified},
		{"过期", "STALE", PriceVerificationStale},
		{"过期别名", "EXPIRED", PriceVerificationStale},
		{"待复核", "NEEDS_REVIEW", PriceVerificationNeedsReview},
		{"待复核别名", "REVIEW", PriceVerificationNeedsReview},
		{"未验证", "UNVERIFIED", PriceVerificationUnverifiedValue},
		{"未知", "SOMETHING", PriceVerificationUnverifiedValue},
		{"空", "", PriceVerificationUnverifiedValue},
		{"带空格", "  VERIFIED  ", PriceVerificationVerified},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ParsePriceVerificationStatus(tc.raw))
		})
	}
}

// TestUnverifiedConstantsStayInSync 锁定 Phase 1 字符串常量与 Phase 2 类型常量值恒等，
// 防止两套 UNVERIFIED 漂移造成状态判定分叉。
func TestUnverifiedConstantsStayInSync(t *testing.T) {
	// 审计 P2-4：不存在第二个 UNVERIFIED 常量，枚举是唯一真源。
	assert.Equal(t, "UNVERIFIED", string(PriceVerificationUnverifiedValue))
}

// TestOnlyVerifiedCanPublish 锁定方案 §9.1：只有 VERIFIED 可发布，其余 fail-closed。
func TestOnlyVerifiedCanPublish(t *testing.T) {
	assert.True(t, PriceVerificationVerified.CanPublish())
	for _, s := range []PriceVerificationStatus{
		PriceVerificationStale, PriceVerificationNeedsReview, PriceVerificationUnverifiedValue, "",
	} {
		assert.False(t, s.CanPublish(), "%s 不得作为已验证价格发布", s)
	}
}

func publishableEvidence() OfficialPriceEvidence {
	ev := OfficialPriceEvidence{
		ModelKey: "gpt-6-luna", Dimension: DimensionInput,
		TierKey: "default", BillingUnit: "per_1m_token",
		SourceType: "official_vendor_page", SourceURL: "https://example.com/pricing",
		SourceDocumentHash: ComputeRawHash(`{"page":"pricing"}`),
		FetchedAt:          1, RawHash: ComputeRawHash(`{"input":2}`),
		RawCurrency: "USD", RawUnit: "per_1m_token", RawValue: "2",
		NormalizedUSD: "2", Status: PriceVerificationVerified,
	}
	ev.EvidenceKey = OfficialEvidenceKeyFromEvidence(ev)
	return ev
}

// TestEvidenceIsPublishableMatrix 覆盖证据可发布的输入来源 × 值形态 × 状态流。
func TestEvidenceIsPublishableMatrix(t *testing.T) {
	base := publishableEvidence()
	cases := []struct {
		name       string
		mutate     func(*OfficialPriceEvidence)
		wantPublic bool
	}{
		{"完整已验证", func(e *OfficialPriceEvidence) {}, true},
		{"生效时间在未来", func(e *OfficialPriceEvidence) { e.EffectiveFrom = time.Now().Add(time.Hour).Unix() }, false},
		{"有效期已过", func(e *OfficialPriceEvidence) { e.EffectiveUntil = time.Now().Add(-time.Minute).Unix() }, false},
		{"有效期区间无效", func(e *OfficialPriceEvidence) {
			now := time.Now().Unix()
			e.EffectiveFrom, e.EffectiveUntil = now+3600, now+1800
		}, false},
		{"状态STALE", func(e *OfficialPriceEvidence) { e.Status = PriceVerificationStale }, false},
		{"状态UNVERIFIED", func(e *OfficialPriceEvidence) { e.Status = PriceVerificationUnverifiedValue }, false},
		{"状态NEEDS_REVIEW", func(e *OfficialPriceEvidence) { e.Status = PriceVerificationNeedsReview }, false},
		{"维度未知", func(e *OfficialPriceEvidence) { e.Dimension = DimensionUnknown }, false},
		{"维度空", func(e *OfficialPriceEvidence) { e.Dimension = "" }, false},
		{"来源缺失", func(e *OfficialPriceEvidence) { e.SourceType = "" }, false},
		{"标准化值缺失", func(e *OfficialPriceEvidence) { e.NormalizedUSD = "" }, false},
		{"标准化值非法", func(e *OfficialPriceEvidence) { e.NormalizedUSD = "NaN" }, false},
		{"标准化值为零", func(e *OfficialPriceEvidence) { e.NormalizedUSD = "0" }, false},
		{"哈希缺失", func(e *OfficialPriceEvidence) { e.RawHash = "" }, false},
		{"原始金额缺失", func(e *OfficialPriceEvidence) { e.RawValue = "" }, false},
		{"原始金额为零", func(e *OfficialPriceEvidence) { e.RawValue = "0" }, false},
		{"原始币种缺失", func(e *OfficialPriceEvidence) { e.RawCurrency = "" }, false},
		{"原始单位缺失", func(e *OfficialPriceEvidence) { e.RawUnit = "" }, false},
		{"发布页文档哈希缺失", func(e *OfficialPriceEvidence) { e.SourceDocumentHash = "" }, false},
		{"非USD缺少汇率", func(e *OfficialPriceEvidence) { e.RawCurrency = "CNY" }, false},
		{"非USD缺少汇率来源", func(e *OfficialPriceEvidence) {
			e.RawCurrency = "CNY"
			e.FXRate = 7.2
			e.FXTimestamp = 1
		}, false},
		{"非USD完整汇率证据", func(e *OfficialPriceEvidence) {
			e.RawCurrency = "CNY"
			e.FXRate = 7.2
			e.FXSource = "system:USDExchangeRate"
			e.FXTimestamp = 1
		}, true},
		{"非USD无效汇率", func(e *OfficialPriceEvidence) {
			e.RawCurrency = "CNY"
			e.FXRate = math.NaN()
			e.FXSource = "system:USDExchangeRate"
			e.FXTimestamp = 1
		}, false},
		{"币种推断", func(e *OfficialPriceEvidence) { e.CurrencyInferred = true }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := base
			tc.mutate(&ev)
			assert.Equal(t, tc.wantPublic, ev.IsPublishable())
		})
	}
}

// TestComputeRawHash 验证哈希可复现且空内容不伪造。
func TestComputeRawHash(t *testing.T) {
	h1 := ComputeRawHash(`{"input":2}`)
	h2 := ComputeRawHash(`{"input":2}`)
	assert.NotEmpty(t, h1)
	assert.Equal(t, h1, h2, "相同内容必须产生相同哈希")
	assert.NotEqual(t, h1, ComputeRawHash(`{"input":3}`))
	assert.Empty(t, ComputeRawHash(""))
	assert.Empty(t, ComputeRawHash("   "))
}

// TestEvidenceSetPublishableDimensions 验证逐维发布判定，不因一个维度验证就放行全部。
func TestEvidenceSetPublishableDimensions(t *testing.T) {
	set := NewEvidenceSet("gpt-6-luna")
	input := publishableEvidence()
	set.Evidence[input.EvidenceKey] = input
	output := publishableEvidence()
	output.Dimension = DimensionOutput
	output.EvidenceKey = OfficialEvidenceKeyFromEvidence(output)
	output.Status = PriceVerificationStale
	set.Evidence[output.EvidenceKey] = output

	dims := set.PublishableDimensions()
	require.Len(t, dims, 1)
	assert.Equal(t, DimensionInput, dims[0], "只有 input 维度可发布，output 为 STALE 不得放行")
	keys := set.PublishableEvidenceKeys()
	require.Len(t, keys, 1)
	assert.Equal(t, input.EvidenceKey, keys[0])
}

// TestPriceConsistencyGuardMatrix 覆盖跨来源一致性校验的身份/维度/来源/单位/价格矩阵。
func TestPriceConsistencyGuardMatrix(t *testing.T) {
	guard := PriceConsistencyGuard{}
	base := publishableEvidence()

	cases := []struct {
		name   string
		mutate func(*OfficialPriceEvidence)
		want   ConsistencyOutcome
	}{
		{"完全匹配", func(e *OfficialPriceEvidence) {}, ConsistencyMatch},
		{"模型身份不匹配", func(e *OfficialPriceEvidence) { e.ModelKey = "other-model" }, ConsistencyRejectIdentity},
		{"模型身份为空", func(e *OfficialPriceEvidence) { e.ModelKey = "" }, ConsistencyNeedsReview},
		{"维度不匹配", func(e *OfficialPriceEvidence) { e.Dimension = DimensionOutput }, ConsistencyRejectDimension},
		{"来源身份缺失", func(e *OfficialPriceEvidence) { e.SourceType = "" }, ConsistencyNeedsReview},
		{"地区不匹配", func(e *OfficialPriceEvidence) { e.Region = "cn" }, ConsistencyNeedsReview},
		{"服务等级不匹配", func(e *OfficialPriceEvidence) { e.ServiceTier = "priority" }, ConsistencyNeedsReview},
		{"价格差异", func(e *OfficialPriceEvidence) { e.NormalizedUSD = "3" }, ConsistencyDifference},
		{"计费单位不同禁止直接比较", func(e *OfficialPriceEvidence) { e.BillingUnit = "per_1k_token" }, ConsistencyRejectUnit},
		{"标准化值非法", func(e *OfficialPriceEvidence) { e.NormalizedUSD = "NaN" }, ConsistencyNeedsReview},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			other := base
			tc.mutate(&other)
			result := guard.Compare(base, other)
			assert.Equal(t, tc.want, result.Outcome, "一致性结论必须精确，原因=%s", result.Reason)
			assert.Equal(t, tc.want != ConsistencyMatch && tc.want != ConsistencyNormalizedMatch, IsBlocking(result))
		})
	}
}

// TestFormatRatio 验证比例格式化的分母为0与非法输入 fail-closed。
func TestFormatRatio(t *testing.T) {
	assert.Equal(t, "0.8000", FormatRatio("0.8", "1.0"))
	assert.Equal(t, "1.5000", FormatRatio("3", "2"))
	assert.Empty(t, FormatRatio("1", "0"), "分母为0不得产生 Inf")
	assert.Empty(t, FormatRatio("NaN", "1"))
	assert.Empty(t, FormatRatio("", "1"))
	// §8.1 Decimal 纪律：比例必须全程用 decimal 计算，不得退回 float64。
	// 这组值经 InexactFloat64 会产生二进制近似，Round(4) 后结果不同。
	assert.Equal(t, "0.3333", FormatRatio("1", "3"))
	assert.Equal(t, "1.1000", FormatRatio("1.1", "1"))
	assert.Equal(t, "0.0000", FormatRatio("0.00004", "1"))
}

// TestConsistencyGuardChecksEffectiveTimeAndCondition 锁定 §3.4 补上的两项校验：
// 生效区间无交集、或缓存/长上下文/批处理条件不同的两条价格，不得被当成
// 互相印证的同一价格。
func TestConsistencyGuardChecksEffectiveTimeAndCondition(t *testing.T) {
	base := OfficialPriceEvidence{
		ModelKey: "qwen/plus", Dimension: DimensionInput, SourceType: "official",
		TierKey: "default", BillingUnit: "per_1m_token",
		RawCurrency: "USD", RawUnit: "per_1m_token", NormalizedUSD: "1",
		EffectiveFrom: 1000, EffectiveUntil: 2000,
	}
	cases := []struct {
		name    string
		mutate  func(*OfficialPriceEvidence)
		outcome ConsistencyOutcome
		reason  string
	}{
		{
			name:    "生效区间重叠可比较",
			mutate:  func(e *OfficialPriceEvidence) { e.EffectiveFrom, e.EffectiveUntil = 1500, 3000 },
			outcome: ConsistencyMatch,
		},
		{
			name:    "生效区间完全错开",
			mutate:  func(e *OfficialPriceEvidence) { e.EffectiveFrom, e.EffectiveUntil = 3000, 4000 },
			outcome: ConsistencyNeedsReview,
			reason:  "effective time ranges do not overlap",
		},
		{
			name:    "只有一方声明时间",
			mutate:  func(e *OfficialPriceEvidence) { e.EffectiveFrom, e.EffectiveUntil = 0, 0 },
			outcome: ConsistencyNeedsReview,
			reason:  "effective time ranges do not overlap",
		},
		{
			name: "缓存 TTL 条件不同",
			mutate: func(e *OfficialPriceEvidence) {
				e.ConditionKey = "cache_ttl=1h"
			},
			outcome: ConsistencyRejectCondition,
			reason:  "price condition mismatch",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			other := base
			tc.mutate(&other)
			result := (PriceConsistencyGuard{}).Compare(base, other)
			assert.Equal(t, tc.outcome, result.Outcome, result.Reason)
			if tc.reason != "" {
				assert.Contains(t, result.Reason, tc.reason)
			}
		})
	}
}

// TestOfficialPriceConvertersDeclareMeta 要求每个转换器显式声明 §3.5 的
// 八项元数据，禁止靠转换器名字让调用方猜计费单位与条件。
func TestOfficialPriceConvertersDeclareMeta(t *testing.T) {
	view := ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		Tiers: []ChannelPricingTier{{RangeName: "default", InputPerMillionUSD: MoneyFromFloatPtr(floatPtrForMeta(1))}},
	}
	for _, converter := range officialPriceConverters {
		conversion := converter.Convert(view)
		meta := conversion.Meta
		assert.NotEmpty(t, meta.BillingUnit, "%s 必须声明计费单位", converter.ID())
		assert.False(t, meta.Repeatable, "%s 不得允许重复应用同一倍率", converter.ID())
		if converter.ID() != OfficialConverterRatio {
			assert.True(t, meta.AbsoluteAmount, "%s 必须声明金额是绝对价", converter.ID())
			assert.True(t, meta.RequiresOfficialSource, "%s 必须声明需要官方来源身份", converter.ID())
		}
	}
}

// TestLongContextConverterWinsOverPlainToken 证明长上下文档位不会被普通
// token 转换器吞掉，从而丢失长上下文溢价。
func TestLongContextConverterWinsOverPlainToken(t *testing.T) {
	view := ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		Tiers: []ChannelPricingTier{
			{RangeName: "standard", InputPerMillionUSD: MoneyFromFloatPtr(floatPtrForMeta(1))},
			{RangeName: "long_context", MinInputTokens: 200000, InputPerMillionUSD: MoneyFromFloatPtr(floatPtrForMeta(2))},
		},
	}
	conversion, err := ConvertOfficialPriceView(view)
	require.NoError(t, err)
	assert.Equal(t, OfficialConverterLongContext, conversion.Converter)
	assert.True(t, conversion.Meta.ConditionScoped)
	assert.Contains(t, conversion.Dimensions, DimensionLongContext)

	plain := ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token",
		Tiers: []ChannelPricingTier{{RangeName: "default", InputPerMillionUSD: MoneyFromFloatPtr(floatPtrForMeta(1))}},
	}
	conversion, err = ConvertOfficialPriceView(plain)
	require.NoError(t, err)
	assert.Equal(t, OfficialConverterToken, conversion.Converter, "普通 token 价仍由 token 转换器处理")
}

// TestOfficialPriceCurrentVerified 锁定当前有效官方价的唯一状态门禁：
// OfficialVerified 不能独立授予资格，VERIFIED + CURRENT_VERIFIED 缺一不可。
func TestOfficialPriceCurrentVerified(t *testing.T) {
	tests := []struct {
		name               string
		officialVerified   bool
		verificationStatus string
		freshnessState     string
		want               bool
	}{
		{
			name:               "当前已验证",
			officialVerified:   true,
			verificationStatus: "VERIFIED",
			freshnessState:     "CURRENT_VERIFIED",
			want:               true,
		},
		{
			name:               "验证状态过期",
			officialVerified:   true,
			verificationStatus: "STALE",
			freshnessState:     "STALE",
			want:               false,
		},
		{
			name:               "历史可信价格",
			officialVerified:   true,
			verificationStatus: "STALE",
			freshnessState:     "LAST_KNOWN_GOOD",
			want:               false,
		},
		{
			name:               "验证需要复核",
			officialVerified:   true,
			verificationStatus: "NEEDS_REVIEW",
			freshnessState:     "STALE",
			want:               false,
		},
		{
			name:               "未验证",
			officialVerified:   true,
			verificationStatus: "UNVERIFIED",
			freshnessState:     "STALE",
			want:               false,
		},
		{
			name:               "缺少验证状态",
			officialVerified:   true,
			verificationStatus: "",
			freshnessState:     "CURRENT_VERIFIED",
			want:               false,
		},
		{
			name:               "缺少新鲜度",
			officialVerified:   true,
			verificationStatus: "VERIFIED",
			freshnessState:     "",
			want:               false,
		},
		{
			name:               "未知验证状态",
			officialVerified:   true,
			verificationStatus: "SOMETHING_NEW",
			freshnessState:     "CURRENT_VERIFIED",
			want:               false,
		},
		{
			name:               "未知新鲜度",
			officialVerified:   true,
			verificationStatus: "VERIFIED",
			freshnessState:     "UNKNOWN",
			want:               false,
		},
		{
			name:               "布尔值未验证",
			officialVerified:   false,
			verificationStatus: "VERIFIED",
			freshnessState:     "CURRENT_VERIFIED",
			want:               false,
		},
		{
			name:               "大小写与空格归一化",
			officialVerified:   true,
			verificationStatus: "  verified ",
			freshnessState:     "current_verified",
			want:               true,
		},
		{
			name:               "VALIDATED 别名不得冒充 VERIFIED",
			officialVerified:   true,
			verificationStatus: "VALIDATED",
			freshnessState:     "CURRENT_VERIFIED",
			want:               false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := OfficialPriceCurrentVerified(
				tc.officialVerified,
				tc.verificationStatus,
				tc.freshnessState,
			)
			assert.Equal(t, tc.want, got)
		})
	}
}

func floatPtrForMeta(value float64) *float64 { return &value }

// TestFormatRatioStaysDecimal 是 §8.1 静态守卫：比较侧比例格式化必须全程
// Decimal，禁止退回 float64（InexactFloat64/FormatFloat）造成二进制近似。
func TestFormatRatioStaysDecimal(t *testing.T) {
	raw, err := os.ReadFile("price_consistency_guard.go")
	require.NoError(t, err)
	start := strings.Index(string(raw), "func FormatRatio(")
	require.GreaterOrEqual(t, start, 0)
	body := string(raw)[start:]
	if next := strings.Index(body, "\nfunc "); next > 0 {
		body = body[:next]
	}
	assert.NotContains(t, body, "InexactFloat64()", "FormatRatio 不得退回 float64")
	assert.NotContains(t, body, "FormatFloat(", "FormatRatio 必须用 decimal 字符串输出")
	assert.Contains(t, body, ".Round(4).StringFixed(4)", "必须显式十进制四舍五入")
}
