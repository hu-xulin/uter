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

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

func TestUterAPISeedModelsUsesFormSelectionWhenProvided(t *testing.T) {
	channelModels := []string{"saved-a", "saved-b"}
	cases := []struct {
		name      string
		requested []string
		want      []string
	}{
		{
			name:      "omitted models keeps saved channel models",
			requested: nil,
			want:      channelModels,
		},
		{
			name:      "empty array seeds nothing",
			requested: []string{},
			want:      []string{},
		},
		{
			name:      "form selection replaces saved models",
			requested: []string{"new-a", "saved-b"},
			want:      []string{"new-a", "saved-b"},
		},
		{
			name:      "form selection is trimmed and deduplicated",
			requested: []string{"  new-a  ", "new-a", "", "   ", "new-b"},
			want:      []string{"new-a", "new-b"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, uterAPISeedModels(channelModels, tc.requested))
		})
	}
}

func TestEnrichUterAPIPricePreviewOfficialUsesGlobalPriorityChain(t *testing.T) {
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{"PricingSource": "models.dev"}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	// 官方参考价必须由本用例唯一决定：若沿用真实缓存，前面的测试可能已触发
	// 后台刷新，第二轮读到 Anthropic 官方 $8/1M，掩盖 preset 优先级链的结果。
	setOfficialReferenceProvidersForTest(t, nil, nil, nil)
	// 施工单 §3.2：只有绝对价格字段能进入官方价对象。倍率字段即使来自
	// 全局优先级链，也只作为推导依据，不得换算成官方绝对标价。
	seedPresetRatioCache(t, modelsDevPresetID, map[string]map[string]float64{
		"claude-fable-5-2": {"model_price": 4},
	})

	views := []channelModelPricingView{{
		ModelName: "claude-fable-5-2",
		FetchedAt: 100,
	}}
	enrichUterAPIPricePreviewOfficial(views)

	require.NotNil(t, views[0].Official)
	require.Equal(t, officialReferenceSource, views[0].Official.Source)
	require.Len(t, views[0].Official.Tiers, 1)
	require.Equal(t, "per_call", views[0].Official.Unit)
	require.InDelta(t, 4, views[0].Official.Tiers[0].PerUnitUSD.Float64(), 1e-9)
	require.Nil(t, views[0].Official.Tiers[0].InputPerMillionUSD,
		"per-call reference must not invent a token price")
	require.Equal(t, "per_call", views[0].PriceShape)
	require.True(t, views[0].PriceSupported)
	require.Empty(t, views[0].Official.PriceKind,
		"reference-derived absolute price is not a first-hand official list price")
}

// ratio-only preset 不得借全局优先级链把倍率换算值写入官方价对象。
func TestEnrichUterAPIPricePreviewRejectsRatioOnlyPreset(t *testing.T) {
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{"PricingSource": "models.dev"}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	setOfficialReferenceProvidersForTest(t, nil, nil, nil)
	seedPresetRatioCache(t, modelsDevPresetID, map[string]map[string]float64{
		"claude-fable-5-2": {"model_ratio": 2, "completion_ratio": 5},
	})

	views := []channelModelPricingView{{
		ModelName: "claude-fable-5-2",
		FetchedAt: 100,
	}}
	enrichUterAPIPricePreviewOfficial(views)

	require.Nil(t, views[0].Official)
	require.False(t, views[0].PriceSupported)
}
