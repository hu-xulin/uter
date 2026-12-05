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
	"os"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"

	"github.com/uter-ai/uter/model"
)

// TestClassifyProviderFieldMatrix 覆盖字段名 × 值形态 × 允许类型 × 官方身份门控矩阵。
func TestClassifyProviderFieldMatrix(t *testing.T) {
	cases := []struct {
		name           string
		field          string
		wantSemantic   ProviderFieldSemantic
		wantKind       model.PriceKindClass
		wantOfficialID bool
	}{
		{"账户成本", "account_cost", FieldSemanticAccountCost, model.PriceKindClassPurchaseCost, false},
		{"成本别名", "cost_usd", FieldSemanticAccountCost, model.PriceKindClassPurchaseCost, false},
		{"账户报价", "account_quote", FieldSemanticAccountQuote, model.PriceKindClassUpstreamQuote, false},
		{"渠道价别名", "channel_price", FieldSemanticAccountQuote, model.PriceKindClassUpstreamQuote, false},
		{"上游模型价", "model_price", FieldSemanticAccountQuote, model.PriceKindClassUpstreamQuote, false},
		{"官方倍率不是官方绝对价", "official_ratio", FieldSemanticAccountQuote, model.PriceKindClassUpstreamQuote, false},
		{"零售价", "retail_price", FieldSemanticRetailPrice, model.PriceKindClassUpstreamQuote, false},
		{"官方价需门控", "official_price", FieldSemanticOfficialPrice, model.PriceKindClassOfficialPrice, true},
		{"分组倍率", "group_ratio", FieldSemanticGroupRatio, model.PriceKindClassUnclassified, false},
		{"计费表达式", "billing_expr", FieldSemanticBillingExpr, model.PriceKindClassUpstreamQuote, false},
		{"未知字段-fail-closed", "mystery_field", FieldSemanticUnknown, model.PriceKindClassUnclassified, true},
		{"空字段-fail-closed", "", FieldSemanticUnknown, model.PriceKindClassUnclassified, true},
		{"大小写变体", "  OFFICIAL_PRICE  ", FieldSemanticOfficialPrice, model.PriceKindClassOfficialPrice, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyProviderField(tc.field)
			assert.Equal(t, tc.wantSemantic, got.Semantic)
			assert.Equal(t, tc.wantKind, got.AllowedKind)
			assert.Equal(t, tc.wantOfficialID, got.NeedOfficialID)
			assert.False(t, got.CanWriteVerifiedPrice(), "字段语义本身不得赋予 VERIFIED 资格")
		})
	}
}

// TestGroupRatioFieldHasUpstreamScope 锁定 group_ratio 字段语义为上游 scope（D2）。
func TestGroupRatioFieldHasUpstreamScope(t *testing.T) {
	assert.Equal(t, model.RatioScopeUpstreamGroup, ClassifyProviderField("group_ratio").RatioScope)
}

// 通用解析器必须调用字段语义分类，并把结果随价格行落库，便于事后复现
// “这个字段为什么被当成官方价/渠道报价”的判定。
func TestGenericParserRecordsProviderFieldSemantics(t *testing.T) {
	officialPrice := 0.08
	view, needsReview, _ := genericOfficialPricing(GenericPricingEntry{
		ModelName: "semantic-model", QuotaType: 1, ModelPrice: 0.11, OfficialPrice: &officialPrice,
	}, time.Unix(1000, 0).Unix(), 500000)
	assert.False(t, needsReview)
	assert.Equal(t, string(FieldSemanticOfficialPrice), view.FieldSemantics["official_price"])
	assert.Equal(t, string(FieldSemanticAccountQuote), view.FieldSemantics["model_price"])
	assert.False(t, genericPricingFieldAllows("official_price", model.PriceKindClassOfficialPrice),
		"the generic upstream parser has no provider identity evidence")
	assert.False(t, genericPricingFieldAllows("mystery_field", model.PriceKindClassOfficialPrice))
}

// 静态守卫：生产解析器文件路径必须出现字段语义分类与落库赋值，防止契约
// 再次停在测试文件里。
func TestGenericParserHasProviderFieldSemanticsWiring(t *testing.T) {
	source, err := os.ReadFile("generic_upstream_pricing.go")
	assert.NoError(t, err)
	assert.Contains(t, string(source), "genericPricingFieldSemantics(entry)")
	assert.Contains(t, string(source), "genericPricingFieldAllows(")
	assert.Contains(t, string(source), "FieldSemantics: genericPricingFieldSemantics(entry)")
}

// TestCostVerificationAuthorityGate 是没有真实凭据必须 BLOCKED 的硬门禁。
func TestCostVerificationAuthorityGate(t *testing.T) {
	engine := ChannelCostVerificationEngine{}
	// 即使所有数字完美吻合，无凭据也必须 BLOCKED，绝不 VERIFIED（H7）。
	result := engine.Verify(CostVerificationInput{
		HasAuthority:       false,
		TheoreticalCostUSD: "1", BillAmountUSD: "1", BalanceDeltaUSD: "1",
		SystemUsage: "100", BillUsage: "100", Tolerance: decimal.NewFromFloat(0.05),
	})
	assert.Equal(t, CostVerificationBlocked, result.Outcome)
	assert.Contains(t, result.Reason, "AUTHORIZATION_REQUIRED")
	assert.False(t, result.IsVerified(), "无凭据时 IsVerified 必须为 false")
}

// TestCostVerificationReconciliationMatrix 覆盖三条对账关系的状态流矩阵。
func TestCostVerificationReconciliationMatrix(t *testing.T) {
	engine := ChannelCostVerificationEngine{}
	tol := decimal.NewFromFloat(0.05)
	cases := []struct {
		name        string
		in          CostVerificationInput
		wantOutcome CostVerificationOutcome
		wantTheory  bool
		wantBalance bool
		wantUsage   bool
	}{
		{
			"三条全通过",
			CostVerificationInput{true, "1.00", "1.02", "1.01", "100", "101", tol},
			CostVerificationVerified, true, true, true,
		},
		{
			"理论对账单不符",
			CostVerificationInput{true, "1.00", "1.50", "1.01", "100", "101", tol},
			CostVerificationMismatch, false, false, true,
		},
		{
			"账单对余额不符",
			CostVerificationInput{true, "1.00", "1.02", "1.80", "100", "101", tol},
			CostVerificationMismatch, true, false, true,
		},
		{
			"系统用量对账单不符",
			CostVerificationInput{true, "1.00", "1.02", "1.01", "100", "500", tol},
			CostVerificationMismatch, true, true, false,
		},
		{
			"输入缺失",
			CostVerificationInput{true, "", "1.02", "1.01", "100", "101", tol},
			CostVerificationUnverified, false, false, false,
		},
		{
			"非法十进制",
			CostVerificationInput{true, "NaN", "1.02", "1.01", "100", "101", tol},
			CostVerificationUnverified, false, false, false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := engine.Verify(tc.in)
			assert.Equal(t, tc.wantOutcome, got.Outcome)
			assert.Equal(t, tc.wantTheory, got.TheoreticalVsBill)
			assert.Equal(t, tc.wantBalance, got.BillVsBalance)
			assert.Equal(t, tc.wantUsage, got.UsageVsBill)
			assert.Equal(t, tc.wantOutcome == CostVerificationVerified, got.IsVerified())
		})
	}
}
