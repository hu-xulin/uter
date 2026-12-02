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

	presetRatioCacheMu.Lock()
	previous, hadPrevious := presetRatioCache[modelsDevPresetID]
	presetRatioCache[modelsDevPresetID] = &presetRatioCacheEntry{
		data: map[string]map[string]float64{
			"claude-fable-5-2": {"model_ratio": 2, "completion_ratio": 5},
		},
		fetchedAt: time.Now(),
	}
	presetRatioCacheMu.Unlock()
	t.Cleanup(func() {
		presetRatioCacheMu.Lock()
		if hadPrevious {
			presetRatioCache[modelsDevPresetID] = previous
		} else {
			delete(presetRatioCache, modelsDevPresetID)
		}
		presetRatioCacheMu.Unlock()
	})

	views := []channelModelPricingView{{
		ModelName: "claude-fable-5-2",
		FetchedAt: 100,
	}}
	enrichUterAPIPricePreviewOfficial(views)

	require.NotNil(t, views[0].Official)
	require.Equal(t, officialReferenceSource, views[0].Official.Source)
	require.Len(t, views[0].Official.Tiers, 1)
	require.InDelta(t, 4, views[0].Official.Tiers[0].InputPerMillionUSD.Float64(), 1e-9)
	require.InDelta(t, 20, views[0].Official.Tiers[0].OutputPerMillionUSD.Float64(), 1e-9)
	require.Empty(t, views[0].Official.PriceKind, "reference price must never be promoted to a first-hand list price")
}
