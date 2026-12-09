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
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestResolveOfficialUSDTokenDimensionsOnlyAcceptFirstHandUSD locks the single
// official-price contract: a preset model_ratio is a derivative and must never
// be promoted into an official absolute price, no matter which token dimension
// is asked for.
func TestResolveOfficialUSDTokenDimensionsOnlyAcceptFirstHandUSD(t *testing.T) {
	ratioOnly := map[string]float64{
		"model_ratio":           2.5,
		"completion_ratio":      5,
		"cache_ratio":           0.1,
		"create_cache_ratio":    1.25,
		"create_cache_1h_ratio": 2,
	}
	for _, tc := range []struct {
		name string
		dim  officialDimension
	}{
		{"input", officialDimInput},
		{"output", officialDimOutput},
		{"cache", officialDimCache},
		{"create_cache", officialDimCreateCache},
		{"create_cache_1h", officialDimCreateCache1h},
	} {
		t.Run(tc.name+" rejects ratio only", func(t *testing.T) {
			value, ok := resolveOfficialUSD(ratioOnly, tc.dim)
			require.False(t, ok)
			require.Zero(t, value)
		})
	}

	firstHand := map[string]float64{
		"model_ratio":                          2.5,
		"completion_ratio":                     5,
		"official_price_input_per_1m":          5,
		"official_price_output_per_1m":         25,
		"official_price_cache_read_per_1m":     0.5,
		"official_price_cache_write_per_1m":    6.25,
		"official_price_cache_write_1h_per_1m": 10,
	}
	for _, tc := range []struct {
		dim      officialDimension
		expected float64
	}{
		{officialDimInput, 5},
		{officialDimOutput, 25},
		{officialDimCache, 0.5},
		{officialDimCreateCache, 6.25},
		{officialDimCreateCache1h, 10},
	} {
		value, ok := resolveOfficialUSD(firstHand, tc.dim)
		require.True(t, ok, "dimension %s", tc.dim)
		require.InDelta(t, tc.expected, value, 1e-9)
	}
}

func TestResolveOfficialUSDFailClosedOnInvalidFields(t *testing.T) {
	for _, invalid := range []float64{-1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		entry := map[string]float64{"official_price_input_per_1m": invalid, "model_ratio": 1}
		_, ok := resolveOfficialUSD(entry, officialDimInput)
		require.False(t, ok, "invalid absolute price %v must fail closed", invalid)
	}
	_, ok := resolveOfficialUSD(nil, officialDimInput)
	require.False(t, ok)
	_, ok = resolveOfficialUSD(map[string]float64{}, officialDimension("unknown"))
	require.False(t, ok)
}

// 上游把某些维度明确写成 0（gpt-image 表达式 `c * 0`）时，0 是合法官方价，
// 必须原样发布给卡片显示 "$0"；这与「字段不存在」返回 false 是两回事。
// 同时锁定 ratio 分支仍然拒绝 0 基准，避免未配置模型被伪装成免费。
func TestResolveOfficialUSDAcceptsExplicitZeroAbsolutePrice(t *testing.T) {
	entry := map[string]float64{
		"model_ratio":                      2.5,
		"official_price_input_per_1m":      5,
		"official_price_output_per_1m":     0,
		"official_price_cache_read_per_1m": 0,
	}
	for _, tc := range []struct {
		dim      officialDimension
		expected float64
	}{
		{officialDimOutput, 0},
		{officialDimCache, 0},
	} {
		value, ok := resolveOfficialUSD(entry, tc.dim)
		require.True(t, ok, "explicit zero dimension %s", tc.dim)
		require.Zero(t, value)
	}

	expanded := expandOfficialPricesUSD(map[string]map[string]float64{
		"gpt-image-zero": entry,
	})
	require.Contains(t, expanded["gpt-image-zero"], officialUSDFieldOutput)
	require.Zero(t, expanded["gpt-image-zero"][officialUSDFieldOutput])

	_, ok := resolveOfficialUSD(map[string]float64{"model_ratio": 0}, officialDimInput)
	require.False(t, ok, "zero model_ratio must fail closed")
}

// Media official sources publish only ratios; those dimensions have no
// first-hand absolute field, so the same-entry ratio basis is the sole source.
func TestResolveOfficialUSDMediaDimensionsUseSameEntryRatio(t *testing.T) {
	entry := map[string]float64{
		"model_ratio":            2.5,
		"image_ratio":            0.01,
		"audio_ratio":            0.4,
		"audio_completion_ratio": 1.5,
	}
	for _, tc := range []struct {
		dim      officialDimension
		expected float64
	}{
		{officialDimImage, 0.05},
		{officialDimAudioInput, 2},
		{officialDimAudioOutput, 3},
	} {
		value, ok := resolveOfficialUSD(entry, tc.dim)
		require.True(t, ok)
		require.InDelta(t, tc.expected, value, 1e-9)
	}

	incomplete := map[string]float64{"model_ratio": 2.5}
	_, ok := resolveOfficialUSD(incomplete, officialDimAudioOutput)
	require.False(t, ok, "missing audio ratio must fail closed")
}

func TestExpandOfficialPricesUSDDerivesFromSingleContract(t *testing.T) {
	reference := map[string]map[string]float64{
		"claude-sonnet-5": {
			"model_ratio":                  2.5,
			"completion_ratio":             5,
			"official_price_input_per_1m":  3,
			"official_price_output_per_1m": 15,
		},
		"ratio-only-model": {"model_ratio": 1, "completion_ratio": 4},
	}
	expanded := expandOfficialPricesUSD(reference)

	require.InDelta(t, 3, expanded["claude-sonnet-5"][officialUSDFieldInput], 1e-9)
	require.InDelta(t, 15, expanded["claude-sonnet-5"][officialUSDFieldOutput], 1e-9)
	require.NotContains(t, expanded["claude-sonnet-5"], officialUSDFieldCache)
	_, hasInput := expanded["ratio-only-model"][officialUSDFieldInput]
	require.False(t, hasInput, "preset ratio must not be expanded into an official USD field")

	// The cached reference maps must never be mutated by the plaza expansion.
	require.NotContains(t, reference["claude-sonnet-5"], officialUSDFieldInput)
	require.NotContains(t, reference["ratio-only-model"], officialUSDFieldInput)
	expanded["claude-sonnet-5"][officialUSDFieldInput] = 999
	require.InDelta(t, 3, reference["claude-sonnet-5"]["official_price_input_per_1m"], 1e-9)
}

func TestOfficialTierFromReferenceUsesFirstHandAbsolutePrices(t *testing.T) {
	entry := map[string]float64{
		"model_ratio":                      2.5,
		"official_price_input_per_1m":      3,
		"official_price_output_per_1m":     15,
		"official_price_cache_read_per_1m": 0.3,
	}
	tier, unit, ok, derived := officialTierFromReference(entry)
	require.True(t, ok)
	require.False(t, derived)
	require.Equal(t, "per_1m_token", unit)
	require.InDelta(t, 3, tier.InputPerMillionUSD.Float64(), 1e-9)
	require.InDelta(t, 15, tier.OutputPerMillionUSD.Float64(), 1e-9)
	require.InDelta(t, 0.3, tier.CachePerMillionUSD.Float64(), 1e-9)
}
