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
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// TestComputePricingComparisonPublishesVerifiedBadge 锁定端到端链路：
// 装载路径带回 VERIFIED + CURRENT_VERIFIED 后，比较 API 必须真的产出可见
// 角标。此前状态在装载时丢失，引擎 fail-closed 降级为 UNVERIFIED，
// 定价页角标、折扣文本与官方价状态全部静默。
func TestComputePricingComparisonPublishesVerifiedBadge(t *testing.T) {
	view := model.Pricing{
		ModelName:                         "evidence-model",
		ModelRatio:                        0.5,
		CompletionRatio:                   5,
		ChannelOfficialModelRatio:         1,
		ChannelOfficialCompletionRatio:    5,
		ChannelOfficialVerified:           true,
		ChannelOfficialVerificationStatus: string(model.PriceVerificationVerified),
		ChannelOfficialFreshnessState:     string(model.PriceFreshnessCurrentVerified),
	}
	data := pricingComparisonDataset{
		Pricing: []model.Pricing{view},
		OfficialPrices: map[string]map[string]float64{
			"evidence-model": {"model_ratio": 1, "completion_ratio": 5},
		},
	}

	result := computePricingComparison(&gin.Context{}, pricingComparisonInput{
		ModelName: "evidence-model",
		Group:     "all",
		At:        time.Date(2026, 12, 6, 3, 0, 0, 0, time.UTC),
	}, data)

	assert.Equal(t, string(model.PriceVerificationVerified), result.VerificationStatus)
	assert.Equal(t, string(model.PriceFreshnessCurrentVerified), result.FreshnessStatus)
	require.True(t, result.Badge.Visible, "已验证且当前有效的证据必须产出可见角标")
	assert.Equal(t, "0.5000", result.Badge.Ratio)
	assert.Equal(t, string(model.PriceVerificationVerified), result.Dimensions["input"].Status)
}

// TestComputePricingComparisonKeepsUnverifiedBadgeHidden 锁定 fail-closed
// 不被放宽：状态缺失或未验证时角标仍必须隐藏，补状态不等于放宽可见性。
func TestComputePricingComparisonKeepsUnverifiedBadgeHidden(t *testing.T) {
	base := model.Pricing{
		ModelName:                 "evidence-model",
		ModelRatio:                0.5,
		CompletionRatio:           5,
		ChannelOfficialModelRatio: 1,
		ChannelOfficialVerified:   true,
	}
	data := func(view model.Pricing) pricingComparisonDataset {
		return pricingComparisonDataset{
			Pricing: []model.Pricing{view},
			OfficialPrices: map[string]map[string]float64{
				"evidence-model": {"model_ratio": 1, "completion_ratio": 5},
			},
		}
	}

	cases := []struct {
		name   string
		status string
		fresh  string
	}{
		{name: "missing_state", status: "", fresh: ""},
		{name: "unverified", status: string(model.PriceVerificationUnverifiedValue), fresh: string(model.PriceFreshnessStale)},
		{name: "needs_review", status: string(model.PriceVerificationNeedsReview), fresh: string(model.PriceFreshnessStale)},
		{name: "stale", status: string(model.PriceVerificationVerified), fresh: string(model.PriceFreshnessStale)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			view := base
			view.ChannelOfficialVerificationStatus = tc.status
			view.ChannelOfficialFreshnessState = tc.fresh
			result := computePricingComparison(&gin.Context{}, pricingComparisonInput{
				ModelName: "evidence-model",
				Group:     "all",
				At:        time.Date(2026, 12, 6, 3, 0, 0, 0, time.UTC),
			}, data(view))

			assert.False(t, result.Badge.Visible, "未验证/过期证据不得显示角标")
			assert.Empty(t, result.Badge.Ratio)
			// 状态如实回报（NEEDS_REVIEW 不被改写成 UNVERIFIED），
			// 只有可见性被门禁；逐维 ratio 同样不得发布。
			assert.NotEqual(t, string(model.PriceVerificationVerified), result.Dimensions["input"].Status)
		})
	}
}
