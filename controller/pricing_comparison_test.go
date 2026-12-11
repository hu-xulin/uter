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
package controller

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

func comparisonContext(query string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/pricing/comparison?"+query, nil)
	return c, w
}

// TestGetPricingComparisonValidatesInput 锁定 handler 级参数门禁：model 必填、
// at 必须是 RFC3339，避免前端影子比对把非法时刻当成当前时刻。
func TestGetPricingComparisonValidatesInput(t *testing.T) {
	c, w := comparisonContext("at=not-a-time")
	GetPricingComparison(c)
	assert.Equal(t, 400, w.Code)

	c, w = comparisonContext("")
	GetPricingComparison(c)
	assert.Equal(t, 400, w.Code)
}

// TestGetPricingComparisonEchoesShadowContract 验证 dimension/at 已进入响应，
// 且未知模型返回 NOT_COMPARABLE 而不是伪造一个角标。
func TestGetPricingComparisonEchoesShadowContract(t *testing.T) {
	previousPricing := comparisonPricingProvider
	previousOfficial := comparisonOfficialPricesProvider
	comparisonPricingProvider = func() []model.Pricing { return nil }
	comparisonOfficialPricesProvider = func(string) (map[string]map[string]float64, error) { return nil, nil }
	t.Cleanup(func() {
		comparisonPricingProvider = previousPricing
		comparisonOfficialPricesProvider = previousOfficial
	})

	at := time.Date(2026, 12, 4, 10, 30, 0, 0, time.UTC)
	c, w := comparisonContext("model=definitely-not-a-pricing-model&dimension=input&at=" + at.Format(time.RFC3339))
	GetPricingComparison(c)
	require.Equal(t, 200, w.Code)

	var response struct {
		Success bool                            `json:"success"`
		Data    service.PricingComparisonResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.True(t, response.Success)
	assert.Equal(t, "input", response.Data.Dimension)
	assert.Equal(t, at.UTC().Format(time.RFC3339), response.Data.At)
	assert.False(t, response.Data.Badge.Visible)
	assert.Equal(t, "NOT_COMPARABLE", response.Data.Badge.Basis)
}

// TestComputePricingComparisonUsesCatalogBasisForBothViews 锁定截图类角标缺失：
// 官方价来自全局 catalog 时，无论全渠道视图还是指定渠道视图，都不能用所选
// 渠道行的 NEEDS_REVIEW/STALE 证据状态否决角标；渠道行只决定售价载体。
func TestComputePricingComparisonUsesCatalogBasisForBothViews(t *testing.T) {
	c, _ := comparisonContext("")
	channelRow := model.PricingChannelPrice{
		ChannelID:                  1464,
		Name:                       "GPT-Pro",
		Status:                     "configured",
		ModelRatio:                 0.2,
		CompletionRatio:            5,
		OfficialVerificationStatus: string(model.PriceVerificationNeedsReview),
		OfficialFreshnessState:     string(model.PriceFreshnessStale),
	}
	view := model.Pricing{
		ModelName:                         "gpt-6.1-terra",
		ChannelPriceName:                  "GPT-Pro",
		ChannelIDs:                        []int{1464},
		ModelRatio:                        0.2,
		CompletionRatio:                   5,
		ChannelOfficialVerificationStatus: string(model.PriceVerificationNeedsReview),
		ChannelOfficialFreshnessState:     string(model.PriceFreshnessStale),
		ChannelPricesByID:                 map[string]model.PricingChannelPrice{"1464": channelRow},
	}
	data := pricingComparisonDataset{
		Pricing:                  []model.Pricing{view},
		OfficialPrices:           map[string]map[string]float64{"gpt-6.1-terra": {"model_ratio": 0.5, "completion_ratio": 5}},
		OfficialBasisFromCatalog: map[string]bool{"gpt-6.1-terra": true},
	}
	for _, channelID := range []int{0, 1464} {
		got := computePricingComparison(c, pricingComparisonInput{
			ModelName: "gpt-6.1-terra",
			ChannelID: channelID,
			Group:     "missing-group",
			At:        time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
		}, data)
		require.True(t, got.Badge.Visible, "channel_id=%d", channelID)
		assert.Equal(t, "0.4000", got.Badge.Ratio, "channel_id=%d", channelID)
		assert.Equal(t, string(model.PriceVerificationVerified), got.VerificationStatus)
		assert.Equal(t, string(model.PriceFreshnessCurrentVerified), got.FreshnessStatus)
	}
}

// TestComputePricingComparisonUsesRealUSDCardOriginalBasis 锁定 Uter-Router
// 角标币种口径：②卡片原价在显示契约里已由原始 credit dollars 统一换算成
// 真实美元，比较 API 只能消费该显示值，拿 $4/6.69 做分母得到 x0.7；不得
// 再回到 normalized_pricing 的原始系数 $4 自行换算或二次计算折扣。
func TestComputePricingComparisonUsesRealUSDCardOriginalBasis(t *testing.T) {
	c, _ := comparisonContext("")
	cardInput := 4.0 / 6.69
	saleInput := 0.418535127
	channelRow := model.PricingChannelPrice{
		ChannelID: 2001,
		Name:      "优特-Router",
		Status:    string(model.ChannelPricingStatusConfigured),
		CardOriginalPrice: &model.ChannelPricingTier{
			RangeName:          "card_original",
			Unit:               "per_1m_token",
			InputPerMillionUSD: model.MoneyFromFloatPtr(&cardInput),
		},
		BillingExpr: `tier("base", p * 0.418535127 + c * 2.0926756353)`,
	}
	view := model.Pricing{
		ModelName:         "claude-opus-5-5",
		ChannelIDs:        []int{2001},
		BillingExpr:       channelRow.BillingExpr,
		CardOriginalPrice: channelRow.CardOriginalPrice,
		ChannelPricesByID: map[string]model.PricingChannelPrice{
			"2001": channelRow,
		},
	}
	data := pricingComparisonDataset{
		Pricing:        []model.Pricing{view},
		OfficialPrices: map[string]map[string]float64{},
	}
	got := computePricingComparison(c, pricingComparisonInput{
		ModelName: "claude-opus-5-5",
		ChannelID: 2001,
		Group:     "missing-group",
		At:        time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC),
	}, data)
	require.True(t, got.Badge.Visible)
	assert.Equal(t, "0.7000", got.Badge.Ratio)
	assert.Equal(t, "card_original", got.Dimensions["input"].SourceType)
	assert.Equal(t, "VERIFIED", got.Dimensions["input"].Status)
	assert.InDelta(t, saleInput/cardInput, 0.7, 1e-9)
}

// TestUterRouteBadgeRatioIsOnlyUterSaleOverUterOriginal 锁定优特-Router
// 角标唯一公式：⑥优特售价 ÷ ③优特原价。官网价、②渠道价都不能参与；
// ③缺失时必须隐藏角标，禁止回落到其它基准。
func TestUterRouteBadgeRatioIsOnlyUterSaleOverUterOriginal(t *testing.T) {
	c, _ := comparisonContext("")
	const modelName = "claude-opus-5.5"
	cardInput := 4.0 / 6.69
	saleInput := 0.418535127

	tier := func(input float64) *model.ChannelPricingTier {
		value := input
		return &model.ChannelPricingTier{
			RangeName:          "card_original",
			Unit:               "per_1m_token",
			InputPerMillionUSD: model.MoneyFromFloatPtr(&value),
		}
	}
	compute := func(row model.PricingChannelPrice) service.PricingComparisonResult {
		view := model.Pricing{
			ModelName:         modelName,
			ChannelIDs:        []int{2001},
			BillingExpr:       row.BillingExpr,
			CardOriginalPrice: row.CardOriginalPrice,
			ChannelPricesByID: map[string]model.PricingChannelPrice{
				"2001": row,
			},
		}
		data := pricingComparisonDataset{
			Pricing: []model.Pricing{view},
			// 故意给出与③完全不同的官网价，若有任何回落都会被断言捕获。
			OfficialPrices: map[string]map[string]float64{
				modelName: {"model_ratio": 123, "completion_ratio": 456},
			},
			OfficialBasisFromCatalog: map[string]bool{modelName: true},
		}
		return computePricingComparison(c, pricingComparisonInput{
			ModelName: modelName,
			ChannelID: 2001,
			Group:     "default",
			At:        time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC),
		}, data)
	}
	newRow := func(sale float64, card *model.ChannelPricingTier) model.PricingChannelPrice {
		return model.PricingChannelPrice{
			ChannelID:       2001,
			Name:            "优特-Router",
			ChannelProvider: "uterroute",
			Status:          "configured",
			// ②渠道原价也故意不同，证明它不参与角标。
			ChannelOriginalPrice: tier(99),
			CardOriginalPrice:    card,
			BillingExpr: fmt.Sprintf(
				`tier("base", p * %s + c * %s)`,
				strconv.FormatFloat(sale, 'f', -1, 64),
				strconv.FormatFloat(sale*5, 'f', -1, 64),
			),
		}
	}

	baseline := compute(newRow(saleInput, tier(cardInput)))
	require.True(t, baseline.Badge.Visible)
	assert.Equal(t, "0.7000", baseline.Badge.Ratio)
	assert.Equal(t, "card_original", baseline.Dimensions["input"].SourceType)

	raisedSale := compute(newRow(cardInput, tier(cardInput)))
	require.True(t, raisedSale.Badge.Visible)
	assert.Equal(t, "1.0000", raisedSale.Badge.Ratio)

	raisedOriginal := compute(newRow(saleInput, tier(saleInput/0.5)))
	require.True(t, raisedOriginal.Badge.Visible)
	assert.Equal(t, "0.5000", raisedOriginal.Badge.Ratio)

	missingOriginal := compute(newRow(saleInput, nil))
	assert.False(t, missingOriginal.Badge.Visible)
	assert.Equal(t, "CARD_ORIGINAL_PRICE_MISSING", missingOriginal.Badge.Basis)
}

// TestComputePricingComparisonCardOriginalIgnoresExternalTimeMultiplier
// 锁定用户截图缺陷：上游 7 折 + 折扣加点 0.1 后应为 8 折；周日低谷表达式
// 外层的 0.5 乘子只能影响结算，不能再把角标和逐维折扣压成 4 折。
func TestComputePricingComparisonCardOriginalIgnoresExternalTimeMultiplier(t *testing.T) {
	c, _ := comparisonContext("")
	cardInput := 0.3 / 6.69
	cardOutput := 1.5 / 6.69
	channelRow := model.PricingChannelPrice{
		ChannelID: 2001,
		Name:      "优特-Router",
		Status:    string(model.ChannelPricingStatusConfigured),
		CardOriginalPrice: &model.ChannelPricingTier{
			RangeName:           "base",
			Unit:                "per_1m_token",
			InputPerMillionUSD:  model.MoneyFromFloatPtr(float64PtrForTest(cardInput)),
			OutputPerMillionUSD: model.MoneyFromFloatPtr(float64PtrForTest(cardOutput)),
		},
		CardOriginalTiers: []model.PricingOfficialTier{{Label: "base", USD: cardInput}},
		BillingExpr: `(tier("base", p * 0.0358739542 + c * 0.179369771)) * ` +
			`(weekday("Asia/Shanghai") == 0 ? 0.5 : 1)`,
	}
	view := model.Pricing{
		ModelName:         "deepseek-v4-pro",
		ChannelIDs:        []int{2001},
		BillingExpr:       channelRow.BillingExpr,
		CardOriginalPrice: channelRow.CardOriginalPrice,
		ChannelPricesByID: map[string]model.PricingChannelPrice{"2001": channelRow},
	}
	data := pricingComparisonDataset{
		Pricing:        []model.Pricing{view},
		OfficialPrices: map[string]map[string]float64{},
	}
	got := computePricingComparison(c, pricingComparisonInput{
		ModelName: "deepseek-v4-pro",
		ChannelID: 2001,
		Group:     "missing-group",
		At:        time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC),
	}, data)
	require.True(t, got.Badge.Visible)
	assert.Equal(t, "0.8000", got.Badge.Ratio)
	assert.Equal(t, "TOKEN_TIER", got.Badge.Basis)
	require.NotEmpty(t, got.Dimensions["input"].Uter)
	assert.Equal(t, "0.8000", got.Dimensions["input"].Ratio)
	assert.Equal(t, "0.8000", got.Dimensions["output"].Ratio)
}

// TestApplyComparisonChannelPriceSwitchesCardOriginalTiers 锁定②档位跟随
// 当前渠道行，不能把上一渠道的首档官方价带入另一渠道角标。
func TestApplyComparisonChannelPriceSwitchesCardOriginalTiers(t *testing.T) {
	view := &model.Pricing{}
	applyComparisonChannelPrice(view, model.PricingChannelPrice{
		ChannelID:         2001,
		CardOriginalTiers: []model.PricingOfficialTier{{Label: "base", USD: 4}},
	}, "test-model")
	require.Len(t, view.CardOriginalTiers, 1)
	assert.Equal(t, 4.0, view.CardOriginalTiers[0].USD)

	applyComparisonChannelPrice(view, model.PricingChannelPrice{
		ChannelID: 2002,
	}, "test-model")
	assert.Empty(t, view.CardOriginalTiers, "下一渠道无②档位时必须清空残留")
}

func float64PtrForTest(value float64) *float64 { return &value }

// TestOfficialEntryContractsMatch 锁定主接口与比较 API 共用同一份官方价映射，
// 防止影子比对因为第二套字段翻译产生系统性差异。
func TestOfficialEntryContractsMatch(t *testing.T) {
	base := model.Pricing{
		ChannelOfficialModelRatio:      1.5,
		ChannelOfficialCompletionRatio: 3,
		ChannelOfficialVerified:        true,
		ChannelOfficialPerSecondUSD:    0.09,
		ChannelOfficialModelPrice:      0.2,
		ChannelOfficialUnit:            "per_image",
		ChannelOfficialTiers:           []model.PricingOfficialTier{{Label: "720P", USD: 0.09}},
	}
	row := model.PricingChannelPrice{
		OfficialModelRatio:      base.ChannelOfficialModelRatio,
		OfficialCompletionRatio: base.ChannelOfficialCompletionRatio,
		OfficialVerified:        base.ChannelOfficialVerified,
		OfficialPerSecondUSD:    base.ChannelOfficialPerSecondUSD,
		OfficialModelPrice:      base.ChannelOfficialModelPrice,
		OfficialUnit:            base.ChannelOfficialUnit,
		OfficialTiers:           base.ChannelOfficialTiers,
	}
	assert.Equal(t, officialEntryFromChannelDisplay(base), officialEntryFromChannelPrice(row, nil))
}

// TestComparisonDisplayRatioHonorsExplicitGroup 显式分组优先于启用分组最低倍率，
// 与前端 getDisplayGroupRatio 保持一致。
func TestComparisonDisplayRatioHonorsExplicitGroup(t *testing.T) {
	c, _ := comparisonContext("")
	view := &model.Pricing{EnableGroup: []string{"default", "vip"}}
	assert.Equal(t, 1.0, comparisonDisplayRatio(c, view, "missing-group"))
}

// TestGuardedOfficialEntryGlobalWins 锁定审计 P0：切换渠道不得改变同一模型
// 的官方比较基准。全局官方价存在时，渠道行（即便是 Uter Route 携带的
// OfficialModelRatio）绝不能覆盖它；只补同基准下确实缺失的维度。
func TestGuardedOfficialEntryGlobalWins(t *testing.T) {
	global := map[string]float64{
		"model_ratio":      2.0, // 厂商官网 $2.00
		"completion_ratio": 2.0,
	}
	cases := []struct {
		name        string
		row         model.PricingChannelPrice
		wantBase    float64
		wantCache   float64
		description string
	}{
		{
			name: "异基准渠道价不得覆盖全局",
			row: model.PricingChannelPrice{
				OfficialModelRatio:         1.0, // 渠道行 $1.00，与全局 $2.00 不同源
				OfficialVerified:           true,
				OfficialVerificationStatus: string(model.PriceVerificationVerified),
				OfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
				OfficialCacheRatio:         0.5,
			},
			wantBase:    2.0,
			wantCache:   0, // 基准不一致，连缺失维度也不补
			description: "角标分母必须保持全局 $2.00，而非渠道 $1.00",
		},
		{
			name: "同基准只补缺失维度不覆盖已有",
			row: model.PricingChannelPrice{
				OfficialModelRatio:         2.0, // 与全局同基准
				OfficialCompletionRatio:    9.9, // 试图覆盖全局已有维度
				OfficialCacheRatio:         0.5, // 全局缺失的维度
				OfficialVerified:           true,
				OfficialVerificationStatus: string(model.PriceVerificationVerified),
				OfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
			},
			wantBase:    2.0,
			wantCache:   0.5,
			description: "全局 completion_ratio 保持 2.0；只补 cache_ratio",
		},
		{
			name: "STALE 历史可信行不得补全局缺失维度",
			row: model.PricingChannelPrice{
				OfficialModelRatio:         2.0,
				OfficialCacheRatio:         0.5,
				OfficialVerified:           true,
				OfficialVerificationStatus: string(model.PriceVerificationStale),
				OfficialFreshnessState:     string(model.PriceFreshnessLastKnownGood),
			},
			wantBase:    2.0,
			wantCache:   0,
			description: "历史可信价格不能作为当前官方价补缺",
		},
		{
			name: "未验证同基准行不得补缺失维度",
			row: model.PricingChannelPrice{
				OfficialModelRatio: 2.0,
				OfficialCacheRatio: 0.5,
				OfficialVerified:   false,
			},
			wantBase:    2.0,
			wantCache:   0,
			description: "未验证渠道行即使同基准也不能给全局官方价补维度",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := guardedOfficialEntryFromChannelPrice("test-model", tc.row, global)
			assert.Equal(t, tc.wantBase, got["model_ratio"], tc.description)
			if tc.wantCache > 0 {
				assert.Equal(t, tc.wantCache, got["cache_ratio"])
			} else {
				assert.NotContains(t, got, "cache_ratio")
			}
		})
	}
	// 全局 map 不得被就地修改（preset 存在共享缓存）。
	assert.Equal(t, 2.0, global["model_ratio"])
	assert.NotContains(t, global, "cache_ratio")
}

// TestGuardedOfficialEntryGlobalMissingGate 锁定：全局无官方价时，只有第一手
// 验证快照可建官方基准；普通渠道报价不得冒充官方价产生角标分母。
func TestGuardedOfficialEntryGlobalMissingGate(t *testing.T) {
	verified := guardedOfficialEntryFromChannelPrice("test-model", model.PricingChannelPrice{
		OfficialModelRatio:         0.5,
		OfficialVerified:           true,
		OfficialSource:             "vendor://official",
		OfficialVerificationStatus: string(model.PriceVerificationVerified),
		OfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
	}, nil)
	assert.Equal(t, 0.5, verified["model_ratio"], "验证过的第一手快照可建基")

	unverified := guardedOfficialEntryFromChannelPrice("test-model", model.PricingChannelPrice{
		OfficialModelRatio: 0.5, OfficialVerified: false, OfficialSource: "uterroute-upstream",
	}, nil)
	assert.Empty(t, unverified, "未验证的渠道报价不得建官方基准，角标应隐藏")

	thirdParty := guardedOfficialEntryFromChannelPrice("gpt-4o", model.PricingChannelPrice{
		OfficialModelRatio:         0.5,
		OfficialVerified:           true,
		OfficialSource:             "https://help.aliyun.com/zh/model-studio/model-pricing",
		OfficialVerificationStatus: string(model.PriceVerificationVerified),
		OfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
	}, nil)
	assert.Empty(t, thirdParty, "百炼帮助中心对第三方模型只是渠道报价，不得建官方基准")

	alibabaOwned := guardedOfficialEntryFromChannelPrice("qwen-plus", model.PricingChannelPrice{
		ModelProvider:              "qwen",
		OfficialModelRatio:         0.5,
		OfficialVerified:           true,
		OfficialSource:             "https://help.aliyun.com/zh/model-studio/model-pricing",
		OfficialVerificationStatus: string(model.PriceVerificationVerified),
		OfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
	}, nil)
	assert.Equal(t, 0.5, alibabaOwned["model_ratio"],
		"阿里自有模型的帮助中心快照带可信 Provider 身份，可以建基")

	stale := guardedOfficialEntryFromChannelPrice(
		"test-model",
		model.PricingChannelPrice{
			OfficialModelRatio:         0.5,
			OfficialVerified:           true,
			OfficialSource:             "vendor://official",
			OfficialVerificationStatus: string(model.PriceVerificationStale),
			OfficialFreshnessState:     string(model.PriceFreshnessLastKnownGood),
		},
		nil,
	)

	assert.Empty(
		t,
		stale,
		"LAST_KNOWN_GOOD 不得成为当前官方比较基准",
	)
}

// TestGuardedOfficialEntryRejectsEveryNonCurrentState 覆盖缺失状态、未知状态、
// NEEDS_REVIEW 与 UNVERIFIED：它们都不能在无全局官方价时建立比较基准。
func TestGuardedOfficialEntryRejectsEveryNonCurrentState(t *testing.T) {
	cases := []struct {
		name               string
		verificationStatus string
		freshnessState     string
	}{
		{"缺失验证状态", "", string(model.PriceFreshnessCurrentVerified)},
		{"缺失新鲜度", string(model.PriceVerificationVerified), ""},
		{"缺失两者", "", ""},
		{"未知验证状态", "VALIDATED", string(model.PriceFreshnessCurrentVerified)},
		{"未知新鲜度", string(model.PriceVerificationVerified), "FRESH"},
		{"需要复核", string(model.PriceVerificationNeedsReview), string(model.PriceFreshnessStale)},
		{"未验证", string(model.PriceVerificationUnverifiedValue), string(model.PriceFreshnessStale)},
		{"VERIFIED 但新鲜度 STALE", string(model.PriceVerificationVerified), string(model.PriceFreshnessStale)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := guardedOfficialEntryFromChannelPrice("test-model", model.PricingChannelPrice{
				OfficialModelRatio:         0.5,
				OfficialVerified:           true,
				OfficialSource:             "vendor://official",
				OfficialVerificationStatus: tc.verificationStatus,
				OfficialFreshnessState:     tc.freshnessState,
			}, nil)
			assert.Empty(t, entry, "非 CURRENT_VERIFIED 证据不得建立官方比较基准")
		})
	}
}

// TestApplyComparisonChannelPriceClearsUnverifiedOfficialBasis 锁定第二项 P0：
// 任务档位/按秒角标会直接读取 view.ChannelOfficialTiers /
// ChannelOfficialPerSecondUSD。未验证渠道行必须清空这些字段，不能沿用上一渠道
// 或顶层视图的官方分母。
func TestApplyComparisonChannelPriceClearsUnverifiedOfficialBasis(t *testing.T) {
	stale := []model.PricingOfficialTier{{Label: "720P", USD: 0.5}}
	view := &model.Pricing{
		ChannelOfficialVerified:     true,
		ChannelOfficialTiers:        stale,
		ChannelOfficialPerSecondUSD: 0.5,
	}
	applyComparisonChannelPrice(view, model.PricingChannelPrice{
		Name:                 "优特-精选",
		QuotaType:            0,
		ModelRatio:           1,
		OfficialVerified:     false,
		OfficialTiers:        []model.PricingOfficialTier{{Label: "720P", USD: 0.25}},
		OfficialPerSecondUSD: 0.25,
	}, "test-model")

	assert.False(t, view.ChannelOfficialVerified)
	assert.Empty(t, view.ChannelOfficialTiers)
	assert.Zero(t, view.ChannelOfficialPerSecondUSD)
	assert.Equal(t, 1.0, view.ModelRatio, "销售价仍按渠道行切换，只隔离未验证官方基准")

	verifiedView := &model.Pricing{}
	applyComparisonChannelPrice(verifiedView, model.PricingChannelPrice{
		Name:                       "优特-百炼",
		QuotaType:                  0,
		ModelRatio:                 1,
		OfficialVerified:           true,
		OfficialVerificationStatus: string(model.PriceVerificationVerified),
		OfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
		OfficialTiers:              stale,
		OfficialPerSecondUSD:       0.5,
	}, "test-model")
	assert.True(t, verifiedView.ChannelOfficialVerified)
	assert.Equal(t, stale, verifiedView.ChannelOfficialTiers)
	assert.Equal(t, 0.5, verifiedView.ChannelOfficialPerSecondUSD)

	staleView := &model.Pricing{
		ChannelOfficialVerified: true,
		ChannelOfficialTiers: []model.PricingOfficialTier{
			{Label: "720P", USD: 0.5},
		},
		ChannelOfficialPerSecondUSD: 0.5,
	}
	applyComparisonChannelPrice(
		staleView,
		model.PricingChannelPrice{
			Name:                       "优特-精选",
			QuotaType:                  0,
			ModelRatio:                 1,
			OfficialVerified:           true,
			OfficialVerificationStatus: string(model.PriceVerificationStale),
			OfficialFreshnessState:     string(model.PriceFreshnessLastKnownGood),
			OfficialTiers: []model.PricingOfficialTier{
				{Label: "720P", USD: 0.25},
			},
			OfficialPerSecondUSD: 0.25,
		},
		"test-model",
	)

	assert.False(t, staleView.ChannelOfficialVerified)
	assert.Empty(t, staleView.ChannelOfficialTiers)
	assert.Zero(t, staleView.ChannelOfficialPerSecondUSD)
	assert.Equal(
		t,
		string(model.PriceVerificationStale),
		staleView.ChannelOfficialVerificationStatus,
	)
	assert.Equal(
		t,
		string(model.PriceFreshnessLastKnownGood),
		staleView.ChannelOfficialFreshnessState,
	)
}

// TestApplyComparisonChannelPriceSwitchesStateMetadata 锁定渠道切换时状态元数据
// 必须与价格行同源：A 渠道的 VERIFIED/URL/生效时间不得残留到 B 渠道。
func TestApplyComparisonChannelPriceSwitchesStateMetadata(t *testing.T) {
	view := &model.Pricing{}
	applyComparisonChannelPrice(view, model.PricingChannelPrice{
		Name:                       "渠道A",
		QuotaType:                  0,
		ModelRatio:                 1,
		OfficialVerified:           true,
		OfficialVerificationStatus: string(model.PriceVerificationVerified),
		OfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
		OfficialEffectiveFrom:      1000,
		OfficialSourceURL:          "https://vendor-a.example/pricing",
		OfficialModelRatio:         2,
		OfficialTiers:              []model.PricingOfficialTier{{Label: "A", USD: 2}},
	}, "test-model")
	require.True(t, view.ChannelOfficialVerified)
	assert.Equal(t, int64(1000), view.ChannelOfficialEffectiveFrom)

	applyComparisonChannelPrice(view, model.PricingChannelPrice{
		Name:                       "渠道B",
		QuotaType:                  0,
		ModelRatio:                 1.5,
		OfficialVerified:           true,
		OfficialVerificationStatus: string(model.PriceVerificationStale),
		OfficialFreshnessState:     string(model.PriceFreshnessLastKnownGood),
		OfficialEffectiveFrom:      2000,
		OfficialSourceURL:          "https://vendor-b.example/pricing",
		OfficialModelRatio:         3,
		OfficialTiers:              []model.PricingOfficialTier{{Label: "B", USD: 3}},
	}, "test-model")

	assert.False(t, view.ChannelOfficialVerified, "过期行必须关闭官方比较资格")
	assert.Empty(t, view.ChannelOfficialTiers, "不得沿用渠道 A 的档位")
	assert.Zero(t, view.ChannelOfficialModelRatio, "不得沿用渠道 A 的比较基准")
	assert.Equal(t, string(model.PriceVerificationStale), view.ChannelOfficialVerificationStatus)
	assert.Equal(t, string(model.PriceFreshnessLastKnownGood), view.ChannelOfficialFreshnessState)
	assert.Equal(t, int64(2000), view.ChannelOfficialEffectiveFrom)
	assert.Equal(t, "https://vendor-b.example/pricing", view.ChannelOfficialSourceURL)
	assert.Equal(t, 1.5, view.ModelRatio, "销售价仍按渠道 B 切换")
}

// TestComparisonNeverBorrowsTiersFromAnotherChannel 锁定渠道隔离：
// 同名模型在不同渠道有不同（甚至没有）官方档位时，比较只使用当前
// channel_id 对应行携带的档位，绝不借用其他渠道的档位混在一起比较。
func TestComparisonNeverBorrowsTiersFromAnotherChannel(t *testing.T) {
	verified := model.PricingChannelPrice{
		ChannelID:                  1380,
		OfficialVerified:           true,
		OfficialVerificationStatus: string(model.PriceVerificationVerified),
		OfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
		OfficialModelRatio:         1,
		OfficialTiers: []model.PricingOfficialTier{
			{Label: "720P", USD: 0.14},
		},
	}

	// 当前行就是 1380：保留自己的档位。
	view := model.Pricing{ModelName: "tiered"}
	applyComparisonChannelPrice(&view, verified, "tiered")
	require.Len(t, view.ChannelOfficialTiers, 1)
	assert.Equal(t, "720P", view.ChannelOfficialTiers[0].Label)

	// 当前行是 1381（无档位）：即便 1380 有已验证档位也不得继承。
	other := verified
	other.ChannelID = 1381
	other.OfficialTiers = nil
	view = model.Pricing{ModelName: "tiered"}
	applyComparisonChannelPrice(&view, other, "tiered")
	assert.Empty(t, view.ChannelOfficialTiers)

	// 当前行是未验证的 1381：即使携带档位也不得进入比较视图。
	unverified := verified
	unverified.ChannelID = 1381
	unverified.OfficialVerified = false
	unverified.OfficialVerificationStatus = string(model.PriceVerificationUnverifiedValue)
	view = model.Pricing{ModelName: "tiered"}
	applyComparisonChannelPrice(&view, unverified, "tiered")
	assert.Empty(t, view.ChannelOfficialTiers)
	assert.Empty(t, view.ChannelOfficialModelRatio)
}
