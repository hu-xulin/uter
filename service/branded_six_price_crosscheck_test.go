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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// 本文件分别锁定三份独立渠道规范：UTER-API / UTER-CLAUDE / UTER-GPT
// 的 PRICING-SYSTEM-ANALYSIS-20261211.md，禁止跨渠道互套断言。
// §8 金标准与 §9 三渠道交叉验证方法：
//   ②面值原价 = billing_expr 首档系数原值
//   ③优特原价 = ②
//   ④渠道售价 = ② × group_ratio ÷ USD汇率（不含充值成本率）
//   ⑤优特进价 = ④ × 充值成本率（成本率全链路仅此一次）
// 所有断言逐维精确复算，禁止抽样、禁止只看非空。

const xxapiCrosscheckFrozenFX = 6.69

// xxapiBuildCrosscheckRecord 用与同步链路相同的写入顺序构造一行六价记录：
// ② → ③ → ④（FX）→ ⑤（采购成本）→ ⑥（计费契约）。
func xxapiBuildCrosscheckRecord(
	t *testing.T,
	provider, modelName, group string,
	ratio, base float64,
) (model.ChannelOfficialPricingRecord, *GenericPricingPayload) {
	t.Helper()
	expr := tierExprForSixPrice(base)
	officialView := model.ChannelOfficialPricing{
		Currency: "USD", Unit: "per_1m_token", BillingExpr: expr,
	}
	setBrandedCardOriginalPrice(&officialView, expr, provider)
	record := fxTestRecord(t,
		model.ChannelInternalPricing{Mode: model.ChannelPricingModeTieredExpr, BillingExpr: expr},
		officialView,
	)
	record.Provider = provider
	record.ModelName = modelName
	records := []model.ChannelOfficialPricingRecord{record}
	applyGroupRatioToRecord(&records[0], group, ratio)
	require.NoError(t, applyUterAPICreditExchangeRateForProvider(records, provider))
	payload := &GenericPricingPayload{
		Data:       []GenericPricingEntry{{ModelName: modelName, BillingExpr: expr}},
		GroupRatio: map[string]float64{group: ratio},
	}
	require.NoError(t, attachUterAPICreditGroupPurchaseCostForProvider(
		0, group, payload, records, "", provider,
	))
	return records[0], payload
}

// TestXXAPISixPriceGoldStandardThreeChannels 锁定文档 §8 的三渠道金标准子集：
// 优特-API/Claude-企业、优特-Claude/Claude-企业、优特-GPT/Codex Pro。
func TestXXAPISixPriceGoldStandardThreeChannels(t *testing.T) {
	withFXRate(t, xxapiCrosscheckFrozenFX)

	cases := []struct {
		name        string
		provider    string
		model       string
		group       string
		ratio       float64
		base        float64
		costRate    float64
		wantChannel float64
		wantCost    float64
	}{
		{
			name: "优特-API/claude-opus-4-8/Claude-企业 r5", provider: "uterapi",
			model: "claude-opus-4-8", group: "Claude-企业", ratio: 5, base: 5, costRate: 1.0304,
			wantChannel: 5 * 5 / xxapiCrosscheckFrozenFX,
			wantCost:    5 * 5 / xxapiCrosscheckFrozenFX * 1.0304,
		},
		{
			name: "优特-Claude/claude-opus-4-8/Claude-企业 r5", provider: "uterclaude",
			model: "claude-opus-4-8", group: "Claude-企业", ratio: 5, base: 5, costRate: 2.5,
			wantChannel: 5 * 5 / xxapiCrosscheckFrozenFX,
			wantCost:    5 * 5 / xxapiCrosscheckFrozenFX * 2.5,
		},
		{
			name: "优特-GPT/gpt-6-astra/Codex Pro r0.4", provider: "utergpt",
			model: "gpt-6-astra", group: "Codex Pro", ratio: 0.4, base: 10, costRate: 3.5,
			wantChannel: 10 * 0.4 / xxapiCrosscheckFrozenFX,
			wantCost:    10 * 0.4 / xxapiCrosscheckFrozenFX * 3.5,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setSixPriceCostRateForProvider(t, tc.provider, tc.costRate)
			record, payload := xxapiBuildCrosscheckRecord(
				t, tc.provider, tc.model, tc.group, tc.ratio, tc.base,
			)
			official := decodeXXAPIOfficial(t, record)

			// ②面值原价与③优特原价都是首档原值。
			require.NotNil(t, official.CardOriginalPrice)
			assert.InDelta(t, tc.base, official.CardOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)
			require.NotNil(t, official.ChannelOriginalPrice)
			assert.InDelta(t, tc.base, official.ChannelOriginalPrice.InputPerMillionUSD.Float64(), 1e-9)

			// ④ = ② × r ÷ A，不含成本率。
			require.NotNil(t, official.ChannelPrice)
			assert.InDelta(t, tc.wantChannel, official.ChannelPrice.InputPerMillionUSD.Float64(), 1e-9,
				"④渠道售价必须是 面值原价×分组倍率÷汇率")
			assert.InDelta(t, tc.wantChannel*5, official.ChannelPrice.OutputPerMillionUSD.Float64(), 1e-9)

			// ⑤ = ④ × c，成本率只出现一次。
			cost := model.ParseChannelPurchaseCost(record.PurchasePricing)
			require.NotNil(t, cost, "⑤优特进价必须写入")
			require.NotEmpty(t, cost.Pricing.Tiers)
			assert.InDelta(t, tc.wantCost, cost.Pricing.Tiers[0].InputUSDPerMillion.Float64(), 1e-9,
				"⑤优特进价必须是 ④ × 充值成本率")

			check := verifyBrandedRecordSixPrice(record, payload, brandedSixPriceFX{
				USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: tc.costRate,
			})
			assert.Equal(t, brandedSixPriceCorrect, check.Status,
				"reasons=%v warnings=%v", check.Reasons, check.Warnings)
			assert.InDelta(t, tc.ratio, check.Ratio, 1e-12)
			assert.Equal(t, tc.group, check.Group)
		})
	}
}

// TestXXAPISixPriceFailClosed 锁定六价自洽的 fail-closed 分支：
// 任一价格被篡改、任一骨架字段缺失，都必须判 INCORRECT 并给出原因码。
func TestXXAPISixPriceFailClosed(t *testing.T) {
	withFXRate(t, xxapiCrosscheckFrozenFX)
	setSixPriceCostRateForProvider(t, "uterapi", 1.0304)
	fx := brandedSixPriceFX{USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: 1.0304}
	base, payload := xxapiBuildCrosscheckRecord(t, "uterapi", "claude-opus-4-8", "Claude-企业", 5, 5)

	mutateOfficial := func(t *testing.T, mutate func(*model.ChannelOfficialPricing)) model.ChannelOfficialPricingRecord {
		t.Helper()
		record := base
		var official model.ChannelOfficialPricing
		require.NoError(t, common.UnmarshalJsonStr(record.NormalizedPricing, &official))
		mutate(&official)
		raw, err := common.Marshal(official)
		require.NoError(t, err)
		record.NormalizedPricing = string(raw)
		return record
	}

	t.Run("④ 渠道售价被放大", func(t *testing.T) {
		record := mutateOfficial(t, func(official *model.ChannelOfficialPricing) {
			value := official.ChannelPrice.InputPerMillionUSD.Float64() * 1.1
			official.ChannelPrice.InputPerMillionUSD = model.MoneyFromFloatPtr(&value)
		})
		check := verifyBrandedRecordSixPrice(record, payload, fx)
		assert.Equal(t, brandedSixPriceIncorrect, check.Status)
		assert.Contains(t, check.Reasons, "channel_sale_formula_mismatch")
	})

	t.Run("③ 不等于 ②", func(t *testing.T) {
		record := mutateOfficial(t, func(official *model.ChannelOfficialPricing) {
			value := 99.0
			official.ChannelOriginalPrice.InputPerMillionUSD = model.MoneyFromFloatPtr(&value)
		})
		check := verifyBrandedRecordSixPrice(record, payload, fx)
		assert.Equal(t, brandedSixPriceIncorrect, check.Status)
		assert.Contains(t, check.Reasons, "channel_original_not_equal_card_original")
	})

	t.Run("② 不等于上游首档系数", func(t *testing.T) {
		record := mutateOfficial(t, func(official *model.ChannelOfficialPricing) {
			value := 6.0
			official.CardOriginalPrice.InputPerMillionUSD = model.MoneyFromFloatPtr(&value)
			official.ChannelOriginalPrice.InputPerMillionUSD = model.MoneyFromFloatPtr(&value)
		})
		check := verifyBrandedRecordSixPrice(record, payload, fx)
		assert.Equal(t, brandedSixPriceIncorrect, check.Status)
		assert.Contains(t, check.Reasons, "card_original_not_upstream_coefficient")
	})

	t.Run("⑤ 成本率被乘两次", func(t *testing.T) {
		record := base
		cost := model.ParseChannelPurchaseCost(record.PurchasePricing)
		require.NotNil(t, cost)
		value := cost.Pricing.Tiers[0].InputUSDPerMillion.Float64() * 1.0304
		cost.Pricing.Tiers[0].InputUSDPerMillion = model.MoneyFromFloatPtr(&value)
		raw, err := common.Marshal(cost)
		require.NoError(t, err)
		record.PurchasePricing = string(raw)
		check := verifyBrandedRecordSixPrice(record, payload, fx)
		assert.Equal(t, brandedSixPriceIncorrect, check.Status)
		assert.Contains(t, check.Reasons, "purchase_cost_formula_mismatch")
	})

	t.Run("⑤ 缺失", func(t *testing.T) {
		record := base
		record.PurchasePricing = ""
		check := verifyBrandedRecordSixPrice(record, payload, fx)
		assert.Equal(t, brandedSixPriceIncorrect, check.Status)
		assert.Contains(t, check.Reasons, "missing_purchase_pricing")
	})

	t.Run("⑥ 计费契约被清空", func(t *testing.T) {
		record := base
		record.InternalPricing = ""
		check := verifyBrandedRecordSixPrice(record, payload, fx)
		assert.Equal(t, brandedSixPriceIncorrect, check.Status)
		assert.Contains(t, check.Reasons, "missing_uter_sale_contract")
	})

	t.Run("非法汇率", func(t *testing.T) {
		check := verifyBrandedRecordSixPrice(base, payload, brandedSixPriceFX{
			USDExchangeRate: 0, CreditPurchaseCostRate: 1.0304,
		})
		assert.Equal(t, brandedSixPriceIncorrect, check.Status)
		assert.Contains(t, check.Reasons, "invalid_usd_exchange_rate")
	})
}

// TestXXAPISixPriceScopeEnforced 锁定渠道范围裁剪：
// 优特-GPT 不得出现 Claude 模型，优特-Claude 不得出现 Codex 分组。
func TestXXAPISixPriceScopeEnforced(t *testing.T) {
	withFXRate(t, xxapiCrosscheckFrozenFX)
	setSixPriceCostRateForProvider(t, "utergpt", 1.0304)
	setSixPriceCostRateForProvider(t, "uterclaude", 1.0304)

	record, payload := xxapiBuildCrosscheckRecord(t, "utergpt", "claude-opus-4-8", "Codex Pro", 0.4, 10)
	check := verifyBrandedRecordSixPrice(record, payload, brandedSixPriceFX{
		USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: 1.0304,
	})
	assert.Equal(t, brandedSixPriceIncorrect, check.Status)
	assert.Contains(t, check.Reasons, "model_outside_channel_scope")

	record, payload = xxapiBuildCrosscheckRecord(t, "uterclaude", "claude-opus-4-8", "Codex Pro", 0.4, 10)
	check = verifyBrandedRecordSixPrice(record, payload, brandedSixPriceFX{
		USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: 1.0304,
	})
	assert.Equal(t, brandedSixPriceIncorrect, check.Status)
	assert.Contains(t, check.Reasons, "group_outside_channel_scope")
}

// TestXXAPIChannelScopeMatchesDocument 锁定文档 §3 的范围清单规模：
// 优特-API 41 模型/13 分组、优特-Claude 13/5、优特-GPT 10/3，
// 且 Claude 与 GPT 清单互不重叠，18 个 API 专属模型补齐 41。
func TestXXAPIChannelScopeMatchesDocument(t *testing.T) {
	api, ok := brandedChannelScopeFor("uterapi")
	require.True(t, ok)
	claude, ok := brandedChannelScopeFor("uterclaude")
	require.True(t, ok)
	gpt, ok := brandedChannelScopeFor("utergpt")
	require.True(t, ok)

	assert.Len(t, api.Models, 41)
	assert.Len(t, api.Groups, 13)
	assert.Len(t, claude.Models, 13)
	assert.Len(t, claude.Groups, 5)
	assert.Len(t, gpt.Models, 10)
	assert.Len(t, gpt.Groups, 3)
	assert.Equal(t, 1001, api.ChannelType)
	assert.Equal(t, 1003, claude.ChannelType)
	assert.Equal(t, 1004, gpt.ChannelType)

	seen := make(map[string]bool, len(api.Models))
	for _, name := range api.Models {
		require.False(t, seen[name], "优特-API 清单出现重复模型: %s", name)
		seen[name] = true
	}
	for _, name := range claude.Models {
		assert.True(t, seen[name], "优特-Claude 模型 %s 必须在优特-API 全量清单内", name)
	}
	for _, name := range gpt.Models {
		assert.True(t, seen[name], "优特-GPT 模型 %s 必须在优特-API 全量清单内", name)
		assert.False(t, brandedStringInSlice(claude.Models, name),
			"Claude 与 GPT 清单不得重叠: %s", name)
	}
	assert.Equal(t, 18, len(api.Models)-len(claude.Models)-len(gpt.Models),
		"其余 18 个模型只在优特-API 范围")

	_, ok = brandedChannelScopeFor("uterroute")
	assert.False(t, ok, "优特-Router 不属于 xxapi 三渠道范围")
}

// TestXXAPIFiveWayReportBlocksWithoutExternalEvidence 锁定缺外部证据时
// 不得宣称通过：浏览器/截图两路 blocked，needs_review 记录范围缺口。
func TestXXAPIFiveWayReportBlocksWithoutExternalEvidence(t *testing.T) {
	withFXRate(t, xxapiCrosscheckFrozenFX)
	setSixPriceCostRateForProvider(t, "uterapi", 1.0304)
	record, payload := xxapiBuildCrosscheckRecord(t, "uterapi", "claude-opus-4-8", "Claude-企业", 5, 5)

	report := buildBrandedFiveWayReport("uterapi", payload, []model.ChannelOfficialPricingRecord{record},
		brandedSixPriceFX{USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: 1.0304})

	assert.False(t, report.Verified, "缺浏览器/截图证据时禁止宣称交叉验证通过")
	assert.True(t, report.APIPath.Passed)
	assert.True(t, report.DatabasePath.Passed)
	assert.True(t, report.ArithmeticPath.Passed)
	assert.False(t, report.BrowserPath.Passed)
	assert.Equal(t, brandedExternalEvidenceRequired, report.BrowserPath.Reason)
	assert.False(t, report.ScreenshotPath.Passed)
	assert.Equal(t, brandedExternalEvidenceRequired, report.ScreenshotPath.Reason)
	// 只给了 1 个模型，其余 40 个范围模型缺失 → needs_review。
	assert.NotEmpty(t, report.NeedsReview)
}

// xxapiFullScopeFixture 构造一个覆盖渠道全量范围、六价自洽的冻结批次样本，
// 供"证据齐备可判定通过"与"多密钥一致性"两组用例共用。
func xxapiFullScopeFixture(
	t *testing.T,
	provider string,
	ratio float64,
) (*GenericPricingPayload, []model.ChannelOfficialPricingRecord) {
	t.Helper()
	scope, ok := brandedChannelScopeFor(provider)
	require.True(t, ok)
	payload := &GenericPricingPayload{
		PricingVersion: brandedFrozenPricingVersion,
		GroupRatio:     make(map[string]float64, len(scope.Groups)),
	}
	for _, group := range scope.Groups {
		payload.GroupRatio[group] = ratio
	}
	records := make([]model.ChannelOfficialPricingRecord, 0, len(scope.Models))
	for _, name := range scope.Models {
		expr := tierExprForSixPrice(1)
		payload.Data = append(payload.Data, GenericPricingEntry{ModelName: name, BillingExpr: expr})
		officialView := model.ChannelOfficialPricing{Currency: "USD", Unit: "per_1m_token", BillingExpr: expr}
		setBrandedCardOriginalPrice(&officialView, expr, provider)
		record := fxTestRecord(t,
			model.ChannelInternalPricing{Mode: model.ChannelPricingModeTieredExpr, BillingExpr: expr},
			officialView,
		)
		record.Provider = provider
		record.ModelName = name
		records = append(records, record)
	}
	group := scope.Groups[0]
	for i := range records {
		applyGroupRatioToRecord(&records[i], group, ratio)
	}
	require.NoError(t, applyUterAPICreditExchangeRateForProvider(records, provider))
	require.NoError(t, attachUterAPICreditGroupPurchaseCostForProvider(
		0, group, payload, records, "", provider,
	))
	return payload, records
}

// TestXXAPIFiveWayReportWithEvidenceVerifies 锁定证据齐备时可判定通过：
// 41 模型 / 13 分组、六价全对、浏览器与截图证据同批，才允许 Verified=true。
func TestXXAPIFiveWayReportWithEvidenceVerifies(t *testing.T) {
	withFXRate(t, xxapiCrosscheckFrozenFX)
	setSixPriceCostRateForProvider(t, "uterapi", 1.0304)
	payload, records := xxapiFullScopeFixture(t, "uterapi", 0.9)

	// 无外部证据：必须 blocked。
	blocked := buildBrandedFiveWayReport("uterapi", payload, records,
		brandedSixPriceFX{USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: 1.0304})
	assert.False(t, blocked.Verified)
	assert.Empty(t, blocked.NeedsReview, "41 模型全部在范围内且六价自洽")

	// 证据齐备且截图版本同批：允许通过。
	verified := buildBrandedFiveWayReportWithEvidence("uterapi", payload, records,
		brandedSixPriceFX{USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: 1.0304},
		brandedExternalEvidence{
			BrowserChecked: true, BrowserPassed: true,
			ScreenshotChecked: true, ScreenshotPassed: true,
			ScreenshotPricingVersion: brandedFrozenPricingVersion,
		})
	assert.True(t, verified.Verified,
		"api=%+v db=%+v arith=%+v browser=%+v screenshot=%+v needs=%v",
		verified.APIPath, verified.DatabasePath, verified.ArithmeticPath,
		verified.BrowserPath, verified.ScreenshotPath, verified.NeedsReview)

	// 截图版本漂移：证据失效，禁止沿用旧结论。
	drift := buildBrandedFiveWayReportWithEvidence("uterapi", payload, records,
		brandedSixPriceFX{USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: 1.0304},
		brandedExternalEvidence{
			BrowserChecked: true, BrowserPassed: true,
			ScreenshotChecked: true, ScreenshotPassed: true,
			ScreenshotPricingVersion: "drifted-version",
		})
	assert.False(t, drift.Verified)
	assert.Equal(t, "SCREENSHOT_PRICING_VERSION_MISMATCH", drift.ScreenshotPath.Reason)
}

// TestXXAPIFiveWayReportDetectsFrozenDrift 锁定冻结规则：真实 2026-11-25
// 夹具（49 模型）与 2026-12-11 冻结批次（41 模型）不一致，必须判漂移。
func TestXXAPIFiveWayReportDetectsFrozenDrift(t *testing.T) {
	raw := loadXXAPIMirrorFixture(t)
	parsed, err := parseGenericPricingPayload(raw)
	require.NoError(t, err)

	report := buildBrandedFiveWayReport("uterapi", parsed.Payload, nil,
		brandedSixPriceFX{USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: 1.0304})
	assert.True(t, report.SourceDriftDetected, "旧快照与冻结批次规模不同必须判漂移")
	assert.False(t, report.Verified)
	assert.Equal(t, 49, report.Freeze.ModelCount)
	assert.NotEmpty(t, report.Freeze.DocumentFingerprint)
}

// TestXXAPIFiveWayReportRejectsUnknownProvider 锁定 provider 越界 fail-closed。
func TestXXAPIFiveWayReportRejectsUnknownProvider(t *testing.T) {
	report := buildBrandedFiveWayReport("uterroute", nil, nil, brandedSixPriceFX{})
	assert.False(t, report.Verified)
	assert.True(t, report.SourceDriftDetected)
	require.Len(t, report.Blocked, 1)
	assert.Equal(t, "UNKNOWN_PROVIDER", report.Blocked[0].Code)
}

// TestXXAPIFiveWayReportMultiKeyConsistency 锁定多密钥一致：
// 同组倍率必须一致、文档指纹必须一致；任一不一致都不得宣称通过。
func TestXXAPIFiveWayReportMultiKeyConsistency(t *testing.T) {
	withFXRate(t, xxapiCrosscheckFrozenFX)
	setSixPriceCostRateForProvider(t, "uterapi", 1.0304)
	first, records := xxapiFullScopeFixture(t, "uterapi", 0.9)
	first.DocumentFingerprint = "doc-fp-shared"

	evidence := brandedExternalEvidence{
		BrowserChecked: true, BrowserPassed: true,
		ScreenshotChecked: true, ScreenshotPassed: true,
		ScreenshotPricingVersion: brandedFrozenPricingVersion,
	}
	fx := brandedSixPriceFX{USDExchangeRate: xxapiCrosscheckFrozenFX, CreditPurchaseCostRate: 1.0304}

	// 两份相同文档：允许通过。
	second, _ := xxapiFullScopeFixture(t, "uterapi", 0.9)
	second.DocumentFingerprint = "doc-fp-shared"
	same := buildBrandedFiveWayReportMultiKey("uterapi",
		[]*GenericPricingPayload{first, second}, records, fx, evidence)
	assert.True(t, same.Verified, "多密钥文档一致时应通过；needs=%v", same.NeedsReview)

	// 第二把密钥的某个分组倍率不同：API 路 fail-closed。
	mismatch, _ := xxapiFullScopeFixture(t, "uterapi", 0.9)
	mismatch.DocumentFingerprint = "doc-fp-shared"
	mismatch.GroupRatio["Claude-企业"] = 1.6
	report := buildBrandedFiveWayReportMultiKey("uterapi",
		[]*GenericPricingPayload{first, mismatch}, records, fx, evidence)
	assert.False(t, report.Verified)
	assert.False(t, report.APIPath.Passed)
	assert.Contains(t, report.APIPath.Reason, "MULTI_KEY_GROUP_RATIO_MISMATCH")
	require.NotEmpty(t, report.NeedsReview)

	// 指纹分歧：来源漂移，必须人工复核。
	diverged, _ := xxapiFullScopeFixture(t, "uterapi", 0.9)
	diverged.DocumentFingerprint = "doc-fp-other"
	drift := buildBrandedFiveWayReportMultiKey("uterapi",
		[]*GenericPricingPayload{first, diverged}, records, fx, evidence)
	assert.False(t, drift.Verified)
	assert.True(t, drift.SourceDriftDetected)
}

const (
	brandedSixPriceCorrect          = "CORRECT"
	brandedSixPriceIncorrect        = "INCORRECT"
	brandedSixPriceNotApplicable    = "NOT_APPLICABLE"
	brandedFrozenPricingVersion     = "a42d372ccf0b5dd13ecf71203521f9d2"
	brandedExternalEvidenceRequired = "EXTERNAL_EVIDENCE_REQUIRED"
)

type brandedSixPriceFX struct {
	USDExchangeRate        float64
	CreditPurchaseCostRate float64
}

type brandedSixPriceCheck struct {
	Status    string
	Checked   bool
	Provider  string
	ModelName string
	Group     string
	Ratio     float64
	Reasons   []string
	Warnings  []string
}

type brandedReviewItem struct {
	Provider  string
	ModelName string
	Code      string
	Reason    string
}

type brandedPathVerdict struct {
	Checked bool
	Passed  bool
	Reason  string
}

type brandedFreeze struct {
	Provider            string
	ChannelType         int
	PricingVersion      string
	DocumentFingerprint string
	ModelCount          int
	GroupCount          int
}

type brandedFiveWayReport struct {
	Freeze              brandedFreeze
	Verified            bool
	SourceDriftDetected bool
	APIPath             brandedPathVerdict
	DatabasePath        brandedPathVerdict
	ArithmeticPath      brandedPathVerdict
	BrowserPath         brandedPathVerdict
	ScreenshotPath      brandedPathVerdict
	Checks              []brandedSixPriceCheck
	NeedsReview         []brandedReviewItem
	Blocked             []brandedReviewItem
}

type brandedExternalEvidence struct {
	BrowserChecked           bool
	BrowserPassed            bool
	BrowserReason            string
	BrowserEvidenceHash      string
	ScreenshotChecked        bool
	ScreenshotPassed         bool
	ScreenshotReason         string
	ScreenshotEvidenceHash   string
	ScreenshotPricingVersion string
}

type brandedChannelScope struct {
	Provider    string
	ChannelType int
	Models      []string
	Groups      []string
}

func brandedStringInSlice(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func brandedCheckFromUterAPI(check UterAPISixPriceCheck) brandedSixPriceCheck {
	return brandedSixPriceCheck{Status: check.Status, Checked: check.Checked, Provider: check.Provider,
		ModelName: check.ModelName, Group: check.Group, Ratio: check.Ratio, Reasons: check.Reasons, Warnings: check.Warnings}
}

func brandedCheckFromClaude(check UterClaudeSixPriceCheck) brandedSixPriceCheck {
	return brandedSixPriceCheck{Status: check.Status, Checked: check.Checked, Provider: check.Provider,
		ModelName: check.ModelName, Group: check.Group, Ratio: check.Ratio, Reasons: check.Reasons, Warnings: check.Warnings}
}

func brandedCheckFromGPT(check UterGPTSixPriceCheck) brandedSixPriceCheck {
	return brandedSixPriceCheck{Status: check.Status, Checked: check.Checked, Provider: check.Provider,
		ModelName: check.ModelName, Group: check.Group, Ratio: check.Ratio, Reasons: check.Reasons, Warnings: check.Warnings}
}

func verifyBrandedRecordSixPrice(record model.ChannelOfficialPricingRecord, payload *GenericPricingPayload, fx brandedSixPriceFX) brandedSixPriceCheck {
	provider := strings.TrimSpace(record.Provider)
	switch provider {
	case UterAPIProviderID:
		return brandedCheckFromUterAPI(VerifyUterAPIRecordSixPrice(record, payload, UterAPISixPriceFX(fx)))
	case UterClaudeProviderID:
		return brandedCheckFromClaude(VerifyUterClaudeRecordSixPrice(record, payload, UterClaudeSixPriceFX(fx)))
	case UterGPTProviderID:
		return brandedCheckFromGPT(VerifyUterGPTRecordSixPrice(record, payload, UterGPTSixPriceFX(fx)))
	default:
		return brandedSixPriceCheck{
			Status: brandedSixPriceNotApplicable, Checked: false, Provider: provider,
			ModelName: strings.TrimSpace(record.ModelName), Reasons: []string{"provider_not_in_channel_scope"},
		}
	}
}

func brandedChannelScopeFor(provider string) (brandedChannelScope, bool) {
	switch strings.TrimSpace(provider) {
	case UterAPIProviderID:
		scope, ok := UterAPIChannelScopeFor(provider)
		return brandedChannelScope{Provider: scope.Provider, ChannelType: scope.ChannelType, Models: scope.Models, Groups: scope.Groups}, ok
	case UterClaudeProviderID:
		scope, ok := UterClaudeChannelScopeFor(provider)
		return brandedChannelScope{Provider: scope.Provider, ChannelType: scope.ChannelType, Models: scope.Models, Groups: scope.Groups}, ok
	case UterGPTProviderID:
		scope, ok := UterGPTChannelScopeFor(provider)
		return brandedChannelScope{Provider: scope.Provider, ChannelType: scope.ChannelType, Models: scope.Models, Groups: scope.Groups}, ok
	default:
		return brandedChannelScope{}, false
	}
}

func brandedPath(p interface{}) brandedPathVerdict {
	switch v := p.(type) {
	case UterAPIPathVerdict:
		return brandedPathVerdict{Checked: v.Checked, Passed: v.Passed, Reason: v.Reason}
	case UterClaudePathVerdict:
		return brandedPathVerdict{Checked: v.Checked, Passed: v.Passed, Reason: v.Reason}
	case UterGPTPathVerdict:
		return brandedPathVerdict{Checked: v.Checked, Passed: v.Passed, Reason: v.Reason}
	default:
		return brandedPathVerdict{}
	}
}

func brandedReviewItems[T any](items []T) []brandedReviewItem {
	out := make([]brandedReviewItem, 0, len(items))
	for _, item := range items {
		switch v := any(item).(type) {
		case UterAPIReviewItem:
			out = append(out, brandedReviewItem{Provider: v.Provider, ModelName: v.ModelName, Code: v.Code, Reason: v.Reason})
		case UterClaudeReviewItem:
			out = append(out, brandedReviewItem{Provider: v.Provider, ModelName: v.ModelName, Code: v.Code, Reason: v.Reason})
		case UterGPTReviewItem:
			out = append(out, brandedReviewItem{Provider: v.Provider, ModelName: v.ModelName, Code: v.Code, Reason: v.Reason})
		}
	}
	return out
}

func brandedReportFromUterAPI(r UterAPIFiveWayReport) brandedFiveWayReport {
	return brandedFiveWayReport{
		Freeze: brandedFreeze{Provider: r.Freeze.Provider, ChannelType: r.Freeze.ChannelType,
			PricingVersion: r.Freeze.PricingVersion, DocumentFingerprint: r.Freeze.DocumentFingerprint,
			ModelCount: r.Freeze.ModelCount, GroupCount: r.Freeze.GroupCount},
		Verified: r.Verified, SourceDriftDetected: r.SourceDriftDetected,
		APIPath: brandedPath(r.APIPath), DatabasePath: brandedPath(r.DatabasePath),
		ArithmeticPath: brandedPath(r.ArithmeticPath), BrowserPath: brandedPath(r.BrowserPath),
		ScreenshotPath: brandedPath(r.ScreenshotPath), NeedsReview: brandedReviewItems(r.NeedsReview),
		Blocked: brandedReviewItems(r.Blocked),
	}
}

func brandedReportFromClaude(r UterClaudeFiveWayReport) brandedFiveWayReport {
	return brandedFiveWayReport{
		Freeze: brandedFreeze{Provider: r.Freeze.Provider, ChannelType: r.Freeze.ChannelType,
			PricingVersion: r.Freeze.PricingVersion, DocumentFingerprint: r.Freeze.DocumentFingerprint,
			ModelCount: r.Freeze.ModelCount, GroupCount: r.Freeze.GroupCount},
		Verified: r.Verified, SourceDriftDetected: r.SourceDriftDetected,
		APIPath: brandedPath(r.APIPath), DatabasePath: brandedPath(r.DatabasePath),
		ArithmeticPath: brandedPath(r.ArithmeticPath), BrowserPath: brandedPath(r.BrowserPath),
		ScreenshotPath: brandedPath(r.ScreenshotPath), NeedsReview: brandedReviewItems(r.NeedsReview),
		Blocked: brandedReviewItems(r.Blocked),
	}
}

func brandedReportFromGPT(r UterGPTFiveWayReport) brandedFiveWayReport {
	return brandedFiveWayReport{
		Freeze: brandedFreeze{Provider: r.Freeze.Provider, ChannelType: r.Freeze.ChannelType,
			PricingVersion: r.Freeze.PricingVersion, DocumentFingerprint: r.Freeze.DocumentFingerprint,
			ModelCount: r.Freeze.ModelCount, GroupCount: r.Freeze.GroupCount},
		Verified: r.Verified, SourceDriftDetected: r.SourceDriftDetected,
		APIPath: brandedPath(r.APIPath), DatabasePath: brandedPath(r.DatabasePath),
		ArithmeticPath: brandedPath(r.ArithmeticPath), BrowserPath: brandedPath(r.BrowserPath),
		ScreenshotPath: brandedPath(r.ScreenshotPath), NeedsReview: brandedReviewItems(r.NeedsReview),
		Blocked: brandedReviewItems(r.Blocked),
	}
}

func buildBrandedFiveWayReport(provider string, payload *GenericPricingPayload, records []model.ChannelOfficialPricingRecord, fx brandedSixPriceFX) brandedFiveWayReport {
	switch strings.TrimSpace(provider) {
	case UterAPIProviderID:
		return brandedReportFromUterAPI(BuildUterAPIFiveWayReport(provider, payload, records, UterAPISixPriceFX(fx)))
	case UterClaudeProviderID:
		return brandedReportFromClaude(BuildUterClaudeFiveWayReport(provider, payload, records, UterClaudeSixPriceFX(fx)))
	case UterGPTProviderID:
		return brandedReportFromGPT(BuildUterGPTFiveWayReport(provider, payload, records, UterGPTSixPriceFX(fx)))
	default:
		return brandedReportFromUterAPI(BuildUterAPIFiveWayReport(provider, payload, records, UterAPISixPriceFX(fx)))
	}
}

func buildBrandedFiveWayReportWithEvidence(provider string, payload *GenericPricingPayload, records []model.ChannelOfficialPricingRecord, fx brandedSixPriceFX, evidence brandedExternalEvidence) brandedFiveWayReport {
	switch strings.TrimSpace(provider) {
	case UterAPIProviderID:
		return brandedReportFromUterAPI(BuildUterAPIFiveWayReportWithEvidence(provider, payload, records, UterAPISixPriceFX(fx), UterAPIExternalEvidence(evidence)))
	case UterClaudeProviderID:
		return brandedReportFromClaude(BuildUterClaudeFiveWayReportWithEvidence(provider, payload, records, UterClaudeSixPriceFX(fx), UterClaudeExternalEvidence(evidence)))
	case UterGPTProviderID:
		return brandedReportFromGPT(BuildUterGPTFiveWayReportWithEvidence(provider, payload, records, UterGPTSixPriceFX(fx), UterGPTExternalEvidence(evidence)))
	default:
		return brandedReportFromUterAPI(BuildUterAPIFiveWayReportWithEvidence(provider, payload, records, UterAPISixPriceFX(fx), UterAPIExternalEvidence(evidence)))
	}
}

func buildBrandedFiveWayReportMultiKey(provider string, payloads []*GenericPricingPayload, records []model.ChannelOfficialPricingRecord, fx brandedSixPriceFX, evidence brandedExternalEvidence) brandedFiveWayReport {
	switch strings.TrimSpace(provider) {
	case UterAPIProviderID:
		return brandedReportFromUterAPI(BuildUterAPIFiveWayReportMultiKey(provider, payloads, records, UterAPISixPriceFX(fx), UterAPIExternalEvidence(evidence)))
	case UterClaudeProviderID:
		return brandedReportFromClaude(BuildUterClaudeFiveWayReportMultiKey(provider, payloads, records, UterClaudeSixPriceFX(fx), UterClaudeExternalEvidence(evidence)))
	case UterGPTProviderID:
		return brandedReportFromGPT(BuildUterGPTFiveWayReportMultiKey(provider, payloads, records, UterGPTSixPriceFX(fx), UterGPTExternalEvidence(evidence)))
	default:
		return brandedReportFromUterAPI(BuildUterAPIFiveWayReportMultiKey(provider, payloads, records, UterAPISixPriceFX(fx), UterAPIExternalEvidence(evidence)))
	}
}
