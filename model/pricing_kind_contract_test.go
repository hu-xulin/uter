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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// priceKindCase 是 PriceKind 分类的输入来源 × 值形态 × 边界矩阵。
type priceKindCase struct {
	name                 string
	raw                  string
	wantClass            PriceKindClass
	wantDerived          bool
	wantOfficialEligible bool
}

// TestClassifyPriceKindMatrix 覆盖全仓所有实际写入的 PriceKind 取值，
// 加未知值/空值/大小写/空格形态，断言精确分类结果而非仅断言"没报错"。
func TestClassifyPriceKindMatrix(t *testing.T) {
	cases := []priceKindCase{
		// 官方价类：厂商官方来源，可作为官方价候选
		{"官方列表价", "OFFICIAL_LIST", PriceKindClassOfficialPrice, false, true},
		{"官方绝对价", "OFFICIAL_ABSOLUTE", PriceKindClassOfficialPrice, false, true},
		// 审计 F1：OFFICIAL_RATIO 是倍率换算值，不是厂商发布的绝对标价，
		// 不得获得官方价候选资格（H1），但仍带官方派生标记。
		{"官方倍率价", "OFFICIAL_RATIO", PriceKindClassUpstreamQuote, true, false},
		{"小写官方价", "official_list", PriceKindClassOfficialPrice, false, true},
		{"带空格官方价", "  OFFICIAL_LIST  ", PriceKindClassOfficialPrice, false, true},

		// 上游报价类：渠道/网关报价，不得作为官方价候选
		{"渠道报价", "CHANNEL_QUOTE", PriceKindClassUpstreamQuote, false, false},
		{"渠道倍率", "CHANNEL_RATIO", PriceKindClassUpstreamQuote, false, false},
		{"计费表达式", "BILLING_EXPRESSION", PriceKindClassUpstreamQuote, false, false},

		// 派生价：归渠道报价 + 派生标记，绝不可晋升官方价（H1）
		{"仅倍率", "RATIO_ONLY", PriceKindClassUpstreamQuote, true, false},
		{"倍率派生", "DERIVED_FROM_RATIOS", PriceKindClassUpstreamQuote, true, false},
		{"历史快照", "HISTORICAL_SNAPSHOT", PriceKindClassUpstreamQuote, true, false},

		// fail-closed：未知/空/占位一律 UNCLASSIFIED
		{"未知", "UNKNOWN", PriceKindClassUnclassified, false, false},
		{"空串", "", PriceKindClassUnclassified, false, false},
		{"纯空格", "   ", PriceKindClassUnclassified, false, false},
		{"从未见过的取值", "VENDOR_MYSTERY_PRICE", PriceKindClassUnclassified, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyPriceKind(tc.raw)
			assert.Equal(t, tc.wantClass, got.Class, "分类必须为精确值")
			assert.Equal(t, tc.wantDerived, got.DerivedFromOfficial, "派生标记必须精确")
			assert.Equal(t, tc.wantOfficialEligible, got.OfficialEligible, "官方价候选资格必须精确")
		})
	}
}

// TestPriceKindClassesCannotBePromoted 是硬约束 H1 的回归锁：
// 任何非官方价类别都不得被分类为 OFFICIAL_PRICE 或获得官方价候选资格。
func TestPriceKindClassesCannotBePromoted(t *testing.T) {
	nonOfficial := []string{
		"CHANNEL_QUOTE", "CHANNEL_RATIO", "BILLING_EXPRESSION",
		"RATIO_ONLY", "DERIVED_FROM_RATIOS", "HISTORICAL_SNAPSHOT",
		"OFFICIAL_RATIO", // 审计 F1：倍率换算值不得冒充官方标价
		"PURCHASE_COST", "UTER_SALE_PRICE", "UNKNOWN", "",
	}
	for _, raw := range nonOfficial {
		t.Run(raw, func(t *testing.T) {
			got := ClassifyPriceKind(raw)
			assert.NotEqual(t, PriceKindClassOfficialPrice, got.Class, "%s 不得晋升为官方价", raw)
			assert.False(t, got.OfficialEligible, "%s 不得获得官方价候选资格", raw)
		})
	}
}

// TestPriceFieldClassMatrix 覆盖字段名的形态（Go 字段 / JSON / 路径前缀）与未知字段。
func TestPriceFieldClassMatrix(t *testing.T) {
	cases := []struct {
		name  string
		field string
		want  PriceKindClass
	}{
		{"官方字段", "official_pricing", PriceKindClassOfficialPrice},
		{"官方 tiers 路径", "normalized_pricing.tiers", PriceKindClassOfficialPrice},
		{"渠道报价字段", "channel_price", PriceKindClassUpstreamQuote},
		{"渠道报价路径", "normalized_pricing.channel_price_tiers", PriceKindClassUpstreamQuote},
		{"采购成本字段", "purchase_pricing", PriceKindClassPurchaseCost},
		{"采购成本路径", "purchase_pricing.purchase_cost", PriceKindClassPurchaseCost},
		{"销售价字段", "internal_pricing", PriceKindClassUterSalePrice},
		{"销售价路径", "internal_pricing.sale_price", PriceKindClassUterSalePrice},
		{"未知字段", "some_new_field", PriceKindClassUnclassified},
		{"空字段", "", PriceKindClassUnclassified},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, PriceFieldClass(tc.field))
		})
	}
}

// TestPriceWriteGuardMatrix 覆盖写入主权的输入来源 × 值形态 × 状态流：
// 同类放行、跨类拒绝、兼容路径放行、未知 fail-closed。
func TestPriceWriteGuardMatrix(t *testing.T) {
	guard := PriceWriteGuard{}
	cases := []struct {
		name       string
		intent     PriceWriteIntent
		wantCross  bool
		wantReason string
	}{
		{
			name:      "官方价写官方字段",
			intent:    PriceWriteIntent{Field: "tiers", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "vendor-official"},
			wantCross: false,
		},
		{
			name:      "渠道报价写渠道字段",
			intent:    PriceWriteIntent{Field: "channel_price", Class: PriceKindClassUpstreamQuote, Owner: ChannelPricingOwnerAuto, Source: "newapi:/api/pricing"},
			wantCross: false,
		},
		{
			name:      "官方价引擎写采购成本-拒绝",
			intent:    PriceWriteIntent{Field: "purchase_pricing", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "vendor-official"},
			wantCross: true,
		},
		{
			name:      "监测写销售价-拒绝",
			intent:    PriceWriteIntent{Field: "internal_pricing", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "upstream_monitor"},
			wantCross: true,
		},
		{
			name:      "人工价格被自动跨类写-拒绝",
			intent:    PriceWriteIntent{Field: "internal_pricing", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerOperator, Source: "batch"},
			wantCross: true,
		},
		{
			name:      "官方价直接写销售价-拒绝（无AUTO跨类例外）",
			intent:    PriceWriteIntent{Field: "internal_pricing", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "newapi-expression"},
			wantCross: true,
		},
		{
			name:      "规则引擎销售价写销售价-放行",
			intent:    PriceWriteIntent{Field: "internal_pricing", Class: PriceKindClassUterSalePrice, Owner: ChannelPricingOwnerAuto, Source: "newapi-expression"},
			wantCross: false,
		},
		{
			name:      "未知字段-fail-closed",
			intent:    PriceWriteIntent{Field: "mystery_field", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "vendor-official"},
			wantCross: true,
		},
		{
			name:      "未分类价格类型-fail-closed",
			intent:    PriceWriteIntent{Field: "tiers", Class: PriceKindClassUnclassified, Owner: ChannelPricingOwnerAuto, Source: "vendor-official"},
			wantCross: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cross, reason := guard.DetectCrossClassWrite(tc.intent)
			assert.Equal(t, tc.wantCross, cross, "跨类判定必须精确")
			if tc.wantCross {
				assert.NotEmpty(t, reason, "拒绝时必须给出原因，便于审计")
			} else {
				assert.Empty(t, reason, "放行时原因必须为空")
			}
			assert.Equal(t, !tc.wantCross, guard.StrictAllows(tc.intent), "布尔封装必须与判定一致")
		})
	}
}

// TestPriceWriteGuardSourceScope 锁定兼容例外的来源范围，防止白名单被无意扩大。
// 审计 F18：来源判定已委托生产真源 IsAutoDerivedPricingSource（带分隔符前缀），
// 裸前缀伪造来源不得通过，避免跨类写入例外被伪造来源绕过。
func TestPriceWriteGuardSourceScope(t *testing.T) {
	for _, source := range []string{
		"newapi-expression", "newapi:/api/pricing", "bailian-catalog",
		"uterroute-official", "generic-upstream", "generic:/api", "uterapi-pricing",
		"apiko-catalog", "NewAPI-Expression", "  Bailian-Catalog  ",
	} {
		assert.True(t, autoDerivedPriceSource(source), "%s 应为自动派生来源", source)
	}
	for _, source := range []string{
		"upstream_monitor", "manual", "review-approved", "", "operator-ui",
		"batch", "auto-value", "automl-x", "batchfile-x", "newapiX", "bailianfoo",
	} {
		assert.False(t, autoDerivedPriceSource(source), "%s 不得被视为自动派生来源", source)
	}
	// 生产真源一致性：守卫判定必须与 pricingReplaceableByOwner 实际使用的
	// IsAutoDerivedPricingSource 完全相同，杜绝双真源漂移。
	for _, source := range []string{
		"newapi-expression", "bailian-catalog", "automl-x", "batchfile-x", "manual", "",
	} {
		assert.Equal(t, IsAutoDerivedPricingSource(source), autoDerivedPriceSource(source),
			"守卫来源判定必须与生产真源一致: %s", source)
	}
}

// TestPriceWriteGuardWiredIntoSyncOverwrite 锁定 PriceWriteGuard 已接入生产覆盖
// 判定 pricingReplaceableByOwner：AUTO owner 且来源为自动派生的 UTER_SALE_PRICE
// 销售价可被同步刷新，人工/批次 owner 一律不可被自动同步覆盖；OFFICIAL_PRICE
// 身份不得借 AUTO 例外写入销售价字段。
func TestPriceWriteGuardWiredIntoSyncOverwrite(t *testing.T) {
	autoRaw := `{"source":"newapi-expression","billing_expr":"1"}`
	manualRaw := `{"source":"manual","billing_expr":"1"}`
	assert.True(t, pricingReplaceableByOwner(ChannelPricingOwnerAuto, autoRaw),
		"AUTO + 自动来源的销售价必须可被同步刷新")
	assert.False(t, pricingReplaceableByOwner(ChannelPricingOwnerOperator, autoRaw),
		"显式人工 owner 不得被自动同步覆盖")
	assert.False(t, pricingReplaceableByOwner(ChannelPricingOwnerAuto, manualRaw),
		"人工来源即使标了 AUTO owner 也不得被覆盖")
	guard := PriceWriteGuard{}
	assert.True(t, guard.StrictAllows(PriceWriteIntent{
		Field: "internal_pricing", Class: PriceKindClassUterSalePrice,
		Owner: ChannelPricingOwnerAuto, Source: "newapi-expression",
	}))
	assert.False(t, guard.StrictAllows(PriceWriteIntent{
		Field: "internal_pricing", Class: PriceKindClassOfficialPrice,
		Owner: ChannelPricingOwnerAuto, Source: "newapi-expression",
	}), "官方价身份无跨类例外，不得写入销售价字段")
	assert.False(t, guard.StrictAllows(PriceWriteIntent{
		Field: "internal_pricing", Class: PriceKindClassOfficialPrice,
		Owner: ChannelPricingOwnerOperator, Source: "manual",
	}))
}

// TestPriceContractIsAdditive 锁定本契约是新增分类层：历史 PriceKind 原值不受影响。
// 防止后续有人误把 PriceKind 字段替换成四类常量，破坏已落库数据。
func TestPriceContractIsAdditive(t *testing.T) {
	raw := `{"currency":"USD","unit":"per_1m_token","price_kind":"CHANNEL_QUOTE","tiers":[]}`
	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(raw), &view))
	assert.Equal(t, "CHANNEL_QUOTE", view.PriceKind, "历史 PriceKind 原值必须保持可读")
	assert.Equal(t, PriceKindClassUpstreamQuote, ClassifyPriceKind(view.PriceKind).Class)
}

// TestGuardPriceWriteBySourceMatrix 锁定写入主权守卫在真实写入口的独立否决权
// （审计 P0-1）。此前守卫与 bySource 同源恒等、从不拒绝；本守卫只依赖
// field+source，与 owner 自报无关。厂商官方标价源写成本/销售字段必须拒绝，
// 所有现网合法来源必须放行（零行为回归）。
func TestGuardPriceWriteBySourceMatrix(t *testing.T) {
	cases := []struct {
		name       string
		field      string
		source     string
		owner      string
		wantReject bool
	}{
		// 官方标价源写跨类字段 → 拒绝
		{"官方源写采购成本", "purchase_pricing", "uter-official-reference", ChannelPricingOwnerAuto, true},
		{"官方源写销售价-AUTO", "internal_pricing", "official_api", ChannelPricingOwnerAuto, true},
		{"官方源写销售价-人工", "internal_pricing", "vendor-official", ChannelPricingOwnerOperator, true},
		{"百炼官方标价源写销售价", "internal_pricing", "bailian-official", ChannelPricingOwnerAuto, true},
		{"官方源大写归一", "internal_pricing", "  OFFICIAL_LIST  ", ChannelPricingOwnerOperator, true},
		// 现网合法来源写成本/销售字段 → 放行（零回归）
		{"合同成本写成本字段", "purchase_pricing", "contract-2026", ChannelPricingOwnerOperator, false},
		{"manual 写成本字段", "purchase_pricing", "manual", ChannelPricingOwnerOperator, false},
		{"generic 自动成本", "purchase_pricing", "generic-upstream", ChannelPricingOwnerAuto, false},
		{"manual 写销售价", "internal_pricing", "manual", ChannelPricingOwnerOperator, false},
		{"bailian 派生写销售价", "internal_pricing", "bailian-catalog", ChannelPricingOwnerAuto, false},
		{"newapi 派生写销售价", "internal_pricing", "newapi-expression", ChannelPricingOwnerAuto, false},
		{"空来源写销售价", "internal_pricing", "", ChannelPricingOwnerOperator, false},
		// 官方价字段由既有写入链负责，本守卫不介入（避免阻断合法官方价同步）
		{"官方源写官方字段-不介入", "tiers", "uter-official-reference", ChannelPricingOwnerAuto, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := GuardPriceWriteBySource(tc.field, tc.source, tc.owner)
			if tc.wantReject {
				require.Error(t, err, "%s/%s 必须被独立否决", tc.field, tc.source)
				assert.Contains(t, err.Error(), "cross-class price write rejected")
			} else {
				require.NoError(t, err, "%s/%s 不应被误拒", tc.field, tc.source)
			}
		})
	}
}

// TestIsAlibabaOwnedBailianModelMatrix 锁定方案 §5.3：百炼帮助中心价只对
// 阿里自有模型是官方价依据；第三方模型一律是百炼渠道报价。Provider 为真值，
// 缺失时才用模型名前缀兜底。
func TestIsAlibabaOwnedBailianModelMatrix(t *testing.T) {
	cases := []struct {
		name         string
		modelName    string
		provider     string
		wantOwned    bool
		wantHelpPage bool
	}{
		{"自有模型-目录provider", "qwen-plus", "qwen", true, true},
		{"自有模型-历史前缀兜底", "wan2.2-s2v", "", true, true},
		{"自有模型-happyhorse", "happyhorse-1.0", "happyhorse", true, true},
		{"第三方-明确provider", "qwen-lookalike", "deepseek", false, true},
		{"第三方-glm", "glm-5.3-prime", "zhipu", false, true},
		{"第三方-历史前缀兜底", "MiniMax-M2.5", "", false, true},
		{"百炼推理provider不是自有身份", "qwen-plus", "aliyun-bailian", false, true},
		{"非百炼来源", "claude-sonnet-5", "anthropic", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantOwned, IsAlibabaOwnedBailianModel(tc.modelName, tc.provider))
			if tc.wantHelpPage {
				assert.True(t, IsBailianHelpCenterOfficialSource("https://help.aliyun.com/zh/model-studio/model-pricing"))
			}
		})
	}
}

// TestIsOfficialListingSourceSemantics 锁定 A3：官方标价源由封闭词表做语义判定，
// 不再依赖会随新来源漏放的手工精确集，也不能退化成包含 official 子串的裸前缀。
func TestIsOfficialListingSourceSemantics(t *testing.T) {
	cases := []struct {
		source string
		want   bool
	}{
		{"official", true},
		{"official_api", true},
		{" OFFICIAL_LIST ", true},
		{"official-absolute", true},
		{"vendor-official", true},
		{"uter-official-reference", true},
		{"uterroute-official", true},
		{"UTERROUTE-OFFICIAL-API", true},
		{"bailian-official", true},
		{"generic-upstream", false},
		{"generic-official-upstream", false},
		{"bailian-catalog", false},
		{"newapi-expression", false},
		{"contract", false},
		{"manual", false},
		{"officialish-source", false},
		{"my-official_api-copy", false},
		{"not-official-list", false},
		{"https://help.aliyun.com/zh/model-studio/model-pricing", false},
		{"", false},
	}
	for _, tc := range cases {
		t.Run(tc.source, func(t *testing.T) {
			assert.Equal(t, tc.want, IsOfficialListingSource(tc.source))
		})
	}
	// 语义变体必须真正影响写入守卫，而不是只在分类器里通过。
	verdict, _ := PriceWriteGuardVerdict("internal_pricing", "uterroute-official-api", ChannelPricingOwnerAuto)
	assert.Equal(t, "REJECT", verdict)
	verdict, _ = PriceWriteGuardVerdict("internal_pricing", "my-official_api-copy", ChannelPricingOwnerAuto)
	assert.Equal(t, "ALLOW", verdict)
}

// TestGuardOfficialFieldWriteIsIdentityOnly 锁定 P1-6 守卫的职责边界。
//
// 守卫只判定「写入金额有没有可审计的价格身份」，不判定「够不够格算官方标价」：
// 后者是 §3.3 证据层 OfficialEligible 的职责。曾经的实现把两者混在一起，对
// UPSTREAM_QUOTE（Uter Route 的 BILLING_EXPRESSION / RATIO_ONLY）一律返回
// 错误，导致官方同步写入的每一条价格行都被降为 needs_review，发布门禁
// CHANNEL_DRAFT_PRICING_NOT_BILLABLE 全渠道误杀（controller
// TestUterRouteCreateFlow_StepByStep 暴露该回归）。
func TestGuardOfficialFieldWriteIsIdentityOnly(t *testing.T) {
	view := func(kind string) ChannelOfficialPricing {
		price := MoneyFromFloat(3)
		return ChannelOfficialPricing{
			PriceKind: kind,
			Tiers:     []ChannelPricingTier{{InputPerMillionUSD: &price}},
		}
	}
	cases := []struct {
		name    string
		kind    string
		wantErr bool
	}{
		{"official absolute", "OFFICIAL_ABSOLUTE", false},
		{"official list", "OFFICIAL_LIST", false},
		// 上游报价：Uter Route / 通用上游的目录价与表达式价，是 basis=channel
		// 的合法基准，允许写入参考价视图（但不可标 VERIFIED）。
		{"official ratio", "OFFICIAL_RATIO", false},
		{"ratio only", "RATIO_ONLY", false},
		{"billing expression", "BILLING_EXPRESSION", false},
		{"channel quote", "CHANNEL_QUOTE", false},
		{"historical snapshot", "HISTORICAL_SNAPSHOT", false},
		// 空身份是历史合法形态，由 cross-check 决定能否展示。
		{"empty kind", "", false},
		// 采购成本 / 销售价写进官方字段即跨类晋升（H1），必须拒绝。
		{"unclassified", "SOMETHING_NEW", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := GuardOfficialFieldWrite(view(tc.kind))
			if tc.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrOfficialFieldIdentity)
				return
			}
			require.NoError(t, err)
		})
	}

	// 没有官方字段内容时守卫不参与判定（纯销售价/纯成本写入不归它管）。
	require.NoError(t, GuardOfficialFieldWrite(ChannelOfficialPricing{PriceKind: "SOMETHING_NEW"}))
}
