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
