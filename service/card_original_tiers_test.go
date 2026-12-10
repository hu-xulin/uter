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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// B1 根因回归：优特原价过去只从多档 billing_expr 里取最后一个系数成为单档
// 标量，丢失其余档位，定价页划线行第二档空白。此矩阵锁定"每档真值都从上游
// 表达式原文提取，零推算"，并守住单档/无档/非法档的边界。
func TestCardOriginalTiersFromExpression(t *testing.T) {
	cases := []struct {
		name       string
		expr       string
		wantLabels []string
		wantUSD    map[string]float64
	}{
		{
			name:       "MiniMax-H3-Max 480p与768p两档全提取",
			expr:       `has(lower(param("metadata.parameters.resolution")), "480") || has(lower(param("size")), "480") ? tier("480p", duration * 0.0492537313) : tier("768p", duration * 0.0746268657)`,
			wantLabels: []string{"480p", "768p"},
			wantUSD:    map[string]float64{"480p": 0.0492537313, "768p": 0.0746268657},
		},
		{
			name:       "wan3.0-video 三档分辨率全提取",
			expr:       `u("resolution") == "1080P" ? tier("1080p", (duration > 0 ? duration : 5) * 0.177313422) : (u("resolution") == "480P" ? tier("480p", (duration > 0 ? duration : 5) * 0.044328372) : tier("720p", (duration > 0 ? duration : 5) * 0.0886567))`,
			wantLabels: []string{"1080p", "480p", "720p"},
			wantUSD:    map[string]float64{"1080p": 0.177313422, "480p": 0.044328372, "720p": 0.0886567},
		},
		{
			name:       "单档表达式返回nil保留旧标量路径",
			expr:       `tier("base", duration * 0.0746268657)`,
			wantLabels: nil,
			wantUSD:    nil,
		},
		{
			name:       "无档位表达式返回nil",
			expr:       `p * 2 + c * 10`,
			wantLabels: nil,
			wantUSD:    nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tiers := cardOriginalTiersFromExpression(tc.expr)
			if tc.wantLabels == nil {
				require.Empty(t, tiers)
				return
			}
			require.Len(t, tiers, len(tc.wantLabels))
			gotLabels := make([]string, 0, len(tiers))
			for _, tier := range tiers {
				gotLabels = append(gotLabels, tier.Label)
				assert.Equal(t, tc.wantUSD[tier.Label], tier.USD, "档位 %s 的金额必须等于上游表达式真值", tier.Label)
				assert.Equal(t, "USD", tier.Currency)
				assert.Equal(t, "billing_expr", tier.Source)
			}
			assert.ElementsMatch(t, tc.wantLabels, gotLabels)
		})
	}
}

// 根因变体：写入链路必须同时落库单档标量（兼容旧客户端）与完整多档真值，
// 且只对有权写优特官方价的 provider 生效。
func TestSetBrandedCardOriginalPriceWritesBothViews(t *testing.T) {
	expr := `tier("480p", duration * 0.0492537313) : tier("768p", duration * 0.0746268657)`
	official := &model.ChannelOfficialPricing{}
	setBrandedCardOriginalPrice(official, expr, "uterroute")

	require.NotNil(t, official.CardOriginalPrice, "旧单档标量必须保留以兼容既有客户端")
	require.Len(t, official.CardOriginalTiers, 2, "完整多档真值必须同时落库")
	assert.ElementsMatch(t, []string{"480p", "768p"},
		[]string{official.CardOriginalTiers[0].Label, official.CardOriginalTiers[1].Label})
}
