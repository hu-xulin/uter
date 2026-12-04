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
	"net/http/httptest"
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
	comparisonOfficialPricesProvider = func(string) map[string]map[string]float64 { return nil }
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
				OfficialModelRatio: 1.0, // 渠道行 $1.00，与全局 $2.00 不同源
				OfficialVerified:   true,
				OfficialCacheRatio: 0.5,
			},
			wantBase:    2.0,
			wantCache:   0, // 基准不一致，连缺失维度也不补
			description: "角标分母必须保持全局 $2.00，而非渠道 $1.00",
		},
		{
			name: "同基准只补缺失维度不覆盖已有",
			row: model.PricingChannelPrice{
				OfficialModelRatio:      2.0, // 与全局同基准
				OfficialCompletionRatio: 9.9, // 试图覆盖全局已有维度
				OfficialCacheRatio:      0.5, // 全局缺失的维度
				OfficialVerified:        true,
			},
			wantBase:    2.0,
			wantCache:   0.5,
			description: "全局 completion_ratio 保持 2.0；只补 cache_ratio",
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
		OfficialModelRatio: 0.5, OfficialVerified: true, OfficialSource: "vendor://official",
	}, nil)
	assert.Equal(t, 0.5, verified["model_ratio"], "验证过的第一手快照可建基")

	unverified := guardedOfficialEntryFromChannelPrice("test-model", model.PricingChannelPrice{
		OfficialModelRatio: 0.5, OfficialVerified: false, OfficialSource: "uterroute-upstream",
	}, nil)
	assert.Empty(t, unverified, "未验证的渠道报价不得建官方基准，角标应隐藏")

	thirdParty := guardedOfficialEntryFromChannelPrice("gpt-4o", model.PricingChannelPrice{
		OfficialModelRatio: 0.5, OfficialVerified: true,
		OfficialSource: "https://help.aliyun.com/zh/model-studio/model-pricing",
	}, nil)
	assert.Empty(t, thirdParty, "百炼帮助中心对第三方模型只是渠道报价，不得建官方基准")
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
		Name:                 "优特-百炼",
		QuotaType:            0,
		ModelRatio:           1,
		OfficialVerified:     true,
		OfficialTiers:        stale,
		OfficialPerSecondUSD: 0.5,
	}, "test-model")
	assert.True(t, verifiedView.ChannelOfficialVerified)
	assert.Equal(t, stale, verifiedView.ChannelOfficialTiers)
	assert.Equal(t, 0.5, verifiedView.ChannelOfficialPerSecondUSD)
}
