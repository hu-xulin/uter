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
		{"官方列表价", "OFFICIAL_LIST", PriceKindClassOfficialPrice, false, true},
		{"官方绝对价", "OFFICIAL_ABSOLUTE", PriceKindClassOfficialPrice, false, true},
		{"官方倍率价", "OFFICIAL_RATIO", PriceKindClassUpstreamQuote, true, false},
		{"小写官方价", "official_list", PriceKindClassOfficialPrice, false, true},
		{"带空格官方价", "  OFFICIAL_LIST  ", PriceKindClassOfficialPrice, false, true},
		{"渠道报价", "CHANNEL_QUOTE", PriceKindClassUpstreamQuote, false, false},
		{"渠道倍率", "CHANNEL_RATIO", PriceKindClassUpstreamQuote, false, false},
		{"计费表达式", "BILLING_EXPRESSION", PriceKindClassUpstreamQuote, false, false},
		{"仅倍率", "RATIO_ONLY", PriceKindClassUpstreamQuote, true, false},
		{"倍率派生", "DERIVED_FROM_RATIOS", PriceKindClassUpstreamQuote, true, false},
		{"历史快照", "HISTORICAL_SNAPSHOT", PriceKindClassUpstreamQuote, true, false},
		{"未知", "UNKNOWN", PriceKindClassUnclassified, false, false},
		{"空串", "", PriceKindClassUnclassified, false, false},
		{"纯空格", "   ", PriceKindClassUnclassified, false, false},
		{"从未见过的取值", "VENDOR_MYSTERY_PRICE", PriceKindClassUnclassified, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyPriceKind(tc.raw)
			assert.Equal(t, tc.wantClass, got.Class)
			assert.Equal(t, tc.wantDerived, got.DerivedFromOfficial)
			assert.Equal(t, tc.wantOfficialEligible, got.OfficialEligible)
		})
	}
}

func TestPriceKindClassesCannotBePromoted(t *testing.T) {
	nonOfficial := []string{
		"CHANNEL_QUOTE", "CHANNEL_RATIO", "BILLING_EXPRESSION",
		"RATIO_ONLY", "DERIVED_FROM_RATIOS", "HISTORICAL_SNAPSHOT",
		"OFFICIAL_RATIO", "PURCHASE_COST", "UTER_SALE_PRICE", "UNKNOWN", "",
	}
	for _, raw := range nonOfficial {
		t.Run(raw, func(t *testing.T) {
			got := ClassifyPriceKind(raw)
			assert.NotEqual(t, PriceKindClassOfficialPrice, got.Class)
			assert.False(t, got.OfficialEligible)
		})
	}
}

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

func TestPriceWriteGuardMatrix(t *testing.T) {
	guard := PriceWriteGuard{}
	cases := []struct {
		name       string
		intent     PriceWriteIntent
		wantCross  bool
		wantReason string
	}{
		{"官方价写官方字段", PriceWriteIntent{Field: "tiers", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "vendor-official"}, false, ""},
		{"渠道报价写渠道字段", PriceWriteIntent{Field: "channel_price", Class: PriceKindClassUpstreamQuote, Owner: ChannelPricingOwnerAuto, Source: "newapi:/api/pricing"}, false, ""},
		{"官方价引擎写采购成本-拒绝", PriceWriteIntent{Field: "purchase_pricing", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "vendor-official"}, true, ""},
		{"监测写销售价-拒绝", PriceWriteIntent{Field: "internal_pricing", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "upstream_monitor"}, true, ""},
		{"人工价格被自动跨类写-拒绝", PriceWriteIntent{Field: "internal_pricing", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerOperator, Source: "batch"}, true, ""},
		{"官方价直接写销售价-拒绝（无AUTO跨类例外）", PriceWriteIntent{Field: "internal_pricing", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "newapi-expression"}, true, ""},
		{"规则引擎销售价写销售价-放行", PriceWriteIntent{Field: "internal_pricing", Class: PriceKindClassUterSalePrice, Owner: ChannelPricingOwnerAuto, Source: "newapi-expression"}, false, ""},
		{"未知字段-fail-closed", PriceWriteIntent{Field: "mystery_field", Class: PriceKindClassOfficialPrice, Owner: ChannelPricingOwnerAuto, Source: "vendor-official"}, true, ""},
		{"未分类价格类型-fail-closed", PriceWriteIntent{Field: "tiers", Class: PriceKindClassUnclassified, Owner: ChannelPricingOwnerAuto, Source: "vendor-official"}, true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cross, reason := guard.DetectCrossClassWrite(tc.intent)
			assert.Equal(t, tc.wantCross, cross)
			if tc.wantCross {
				assert.NotEmpty(t, reason)
			} else {
				assert.Empty(t, reason)
			}
			assert.Equal(t, !tc.wantCross, guard.StrictAllows(tc.intent))
		})
	}
}

func TestPriceWriteGuardSourceScope(t *testing.T) {
	for _, source := range []string{
		"newapi-expression", "newapi:/api/pricing", "bailian-catalog",
		"uterroute-official", "generic-upstream", "generic:/api", "uterapi-pricing",
		"apiko-catalog", "NewAPI-Expression", "  Bailian-Catalog  ",
	} {
		assert.True(t, autoDerivedPriceSource(source))
	}
	for _, source := range []string{
		"upstream_monitor", "manual", "review-approved", "", "batch",
		"auto-value", "automl-x", "batchfile-x", "newapiX", "bailianfoo",
	} {
		assert.False(t, autoDerivedPriceSource(source))
	}
	for _, source := range []string{
		"newapi-expression", "bailian-catalog", "automl-x", "batchfile-x", "manual", "",
	} {
		assert.Equal(t, IsAutoDerivedPricingSource(source), autoDerivedPriceSource(source))
	}
}

func TestPriceWriteGuardWiredIntoSyncOverwrite(t *testing.T) {
	autoRaw := `{"source":"newapi-expression","billing_expr":"1"}`
	manualRaw := `{"source":"manual","billing_expr":"1"}`
	assert.True(t, pricingReplaceableByOwner(ChannelPricingOwnerAuto, autoRaw))
	assert.False(t, pricingReplaceableByOwner(ChannelPricingOwnerOperator, autoRaw))
	assert.False(t, pricingReplaceableByOwner(ChannelPricingOwnerAuto, manualRaw))
	guard := PriceWriteGuard{}
	assert.True(t, guard.StrictAllows(PriceWriteIntent{
		Field: "internal_pricing", Class: PriceKindClassUterSalePrice,
		Owner: ChannelPricingOwnerAuto, Source: "newapi-expression",
	}))
	assert.False(t, guard.StrictAllows(PriceWriteIntent{
		Field: "internal_pricing", Class: PriceKindClassOfficialPrice,
		Owner: ChannelPricingOwnerAuto, Source: "newapi-expression",
	}))
	assert.False(t, guard.StrictAllows(PriceWriteIntent{
		Field: "internal_pricing", Class: PriceKindClassOfficialPrice,
		Owner: ChannelPricingOwnerOperator, Source: "manual",
	}))
}

func TestPriceContractIsAdditive(t *testing.T) {
	raw := `{"currency":"USD","unit":"per_1m_token","price_kind":"CHANNEL_QUOTE","tiers":[]}`
	var view ChannelOfficialPricing
	require.NoError(t, json.Unmarshal([]byte(raw), &view))
	assert.Equal(t, "CHANNEL_QUOTE", view.PriceKind)
	assert.Equal(t, PriceKindClassUpstreamQuote, ClassifyPriceKind(view.PriceKind).Class)
}

func TestGuardPriceWriteBySourceMatrix(t *testing.T) {
	cases := []struct {
		name       string
		field      string
		source     string
		owner      string
		wantReject bool
	}{
		{"官方源写采购成本", "purchase_pricing", "uter-official-reference", ChannelPricingOwnerAuto, true},
		{"官方源写销售价-AUTO", "internal_pricing", "official_api", ChannelPricingOwnerAuto, true},
		{"官方源写销售价-人工", "internal_pricing", "vendor-official", ChannelPricingOwnerOperator, true},
		{"百炼官方标价源写销售价", "internal_pricing", "bailian-official", ChannelPricingOwnerAuto, true},
		{"官方源大写归一", "internal_pricing", "  OFFICIAL_LIST  ", ChannelPricingOwnerOperator, true},
		{"合同成本写成本字段", "purchase_pricing", "contract-2026", ChannelPricingOwnerOperator, false},
		{"manual 写成本字段", "purchase_pricing", "manual", ChannelPricingOwnerOperator, false},
		{"generic 自动成本", "purchase_pricing", "generic-upstream", ChannelPricingOwnerAuto, false},
		{"manual 写销售价", "internal_pricing", "manual", ChannelPricingOwnerOperator, false},
		{"bailian 派生写销售价", "internal_pricing", "bailian-catalog", ChannelPricingOwnerAuto, false},
		{"newapi 派生写销售价", "internal_pricing", "newapi-expression", ChannelPricingOwnerAuto, false},
		{"空来源写销售价", "internal_pricing", "", ChannelPricingOwnerOperator, false},
		{"官方源写官方字段-不介入", "tiers", "uter-official-reference", ChannelPricingOwnerAuto, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := GuardPriceWriteBySource(tc.field, tc.source, tc.owner)
			if tc.wantReject {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "cross-class price write rejected")
			} else {
				require.NoError(t, err)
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
		{"自有模型-历史前缀兜底", "wan2.2-s2v", "", false, true},
		{"自有模型-happyhorse", "happyhorse-1.0", "happyhorse", true, true},
		{"第三方-明确provider", "qwen-lookalike", "deepseek", false, true},
		{"第三方-glm", "glm-5.3-prime", "zhipu", false, true},
		{"第三方-历史前缀伪装", "qwen-lookalike", "", false, true},
		{"百炼推理provider不是自有身份", "qwen-plus", "aliyun-bailian", false, true},
		{"未知provider fail-closed", "wan2.2-s2v", "unknown-provider", false, true},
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
		assert.Equal(t, tc.want, IsOfficialListingSource(tc.source), tc.source)
	}
}
