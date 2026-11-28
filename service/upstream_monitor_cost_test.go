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
)

func TestClassifyProbeModality(t *testing.T) {
	cases := []struct {
		model string
		want  probeModality
	}{
		{"gpt-5.6-luna", probeModalityText},
		{"claude-opus-4-8", probeModalityText},
		{"qwen-image-2.0-pro", probeModalityImage},
		{"gpt-image-2", probeModalityImage},
		{"flux-pro", probeModalityImage},
		{"wan2.7-image", probeModalityVideo}, // wan2 video family wins over image
		{"seedance-1.0", probeModalityVideo},
		{"kling-v2", probeModalityVideo},
		{"sora-2", probeModalityVideo},
		{"qwen-tts-flash", probeModalityImage},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, classifyProbeModality(tc.model), tc.model)
	}
}

func TestProbeCostCapsOrderedByModality(t *testing.T) {
	assert.Equal(t, 0.001, probeCostCapUSD(probeModalityText))
	assert.Equal(t, 0.01, probeCostCapUSD(probeModalityImage))
	assert.Equal(t, 0.1, probeCostCapUSD(probeModalityVideo))
	assert.Less(t, probeCostCapUSD(probeModalityText), probeCostCapUSD(probeModalityImage))
	assert.Less(t, probeCostCapUSD(probeModalityImage), probeCostCapUSD(probeModalityVideo))
}

func TestSelectProbeModelsKeepsAllText(t *testing.T) {
	models := []string{"gpt-5.6-luna", "claude-opus-4-8", "qwen-max", "gpt-5.6-sol"}
	require.Equal(t, models, selectProbeModels(models))
}

func TestSelectProbeModelsDedupesImageVideoByVendorVersion(t *testing.T) {
	// 同厂商同版本只测一个：wan2.7 家族的多个能力档位只保留一个。
	models := []string{
		"qwen-max", // text, always kept
		"wan2.7-image-pro",
		"wan2.7-image",
		"wan2.7-image-pro-2026-03-03",
		"seedance-1.0",
		"seedance-1.0-pro",
	}
	selected := selectProbeModels(models)
	assert.Contains(t, selected, "qwen-max")
	assert.Contains(t, selected, "wan2.7-image-pro") // lexically first in group
	assert.Contains(t, selected, "seedance-1.0")
	assert.Len(t, selected, 3, "each vendor/version family collapses to one probe")
	assert.NotContains(t, selected, "wan2.7-image")
	assert.NotContains(t, selected, "seedance-1.0-pro")
}

func TestSelectProbeModelsPreservesOrderAndSkipsEmpty(t *testing.T) {
	models := []string{"", "  ", "gpt-5.6-luna", "qwen-image-2.0", "qwen-image-2.0-pro"}
	require.Equal(t, []string{"gpt-5.6-luna", "qwen-image-2.0"}, selectProbeModels(models))
}
