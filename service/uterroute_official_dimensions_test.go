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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// 官方价必须与优特价共享同一套维度。上游 billing_expr 里出现的
// img_o / img / cc1h 等计价项，此前被官方价解析忽略，导致优特-精选渠道的
// gemini-nano-banana-2.1、gemini-3.1-flash-image 等模型「官方价」比「优特价」
// 少维度。这里锁定解析层把这些维度完整解出。

func TestUterRouteOfficialUnitPricesParsesMediaDimensions(t *testing.T) {
	tests := []struct {
		name         string
		expr         string
		imageOut     float64
		imageIn      float64
		cacheWrite1h float64
		wantOK       bool
	}{
		{
			name:     "gemini-nano-banana-2.1 img_o",
			expr:     `tier("base", p * 1.5 + c * 7.5 + img_o * 30)`,
			imageOut: 30,
			wantOK:   true,
		},
		{
			name:     "gemini-3.1-flash-image img_o with cache",
			expr:     `tier("base", p * 0.5 + c * 0.75 + cr * 0.5 + cc * 0.75 + img_o * 120)`,
			imageOut: 120,
			wantOK:   true,
		},
		{
			name:     "gpt-image img and img_o",
			expr:     `tier("base", p * 5 + c * 0 + cr * 1.25 + img * 8 + img_o * 30)`,
			imageOut: 30,
			imageIn:  8,
			wantOK:   true,
		},
		{
			name:         "claude 1h cache write",
			expr:         `tier("base", p * 5 + c * 25 + cr * 0.5 + cc * 1.25 + cc1h * 6)`,
			cacheWrite1h: 6,
			wantOK:       true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			units, ok := uterRouteOfficialUnitPrices(tt.expr)
			require.Equal(t, tt.wantOK, ok)
			if tt.imageOut > 0 {
				require.True(t, units.ImageOutputPresent, "img_o must be present")
				require.InDelta(t, tt.imageOut, units.ImageOutput, 1e-12)
			}
			if tt.imageIn > 0 {
				require.True(t, units.ImagePresent, "img must be present")
				require.InDelta(t, tt.imageIn, units.Image, 1e-12)
			}
			if tt.cacheWrite1h > 0 {
				require.True(t, units.CacheWrite1hPresent, "cc1h must be present")
				require.InDelta(t, tt.cacheWrite1h, units.CacheWrite1h, 1e-12)
			}
		})
	}
}

// cc1h / cc12h 必须识别成独立维度，不能被正则截成尾部的 h 或忽略。
func TestUterRouteOfficialUnitPricesLongCacheWritesAreDistinct(t *testing.T) {
	units, ok := uterRouteOfficialUnitPrices(`tier("base", p * 1 + cc * 1.25 + cc1h * 2 + cc12h * 3)`)
	require.True(t, ok)
	require.True(t, units.CreateCachePresent)
	require.InDelta(t, 1.25, units.CreateCache, 1e-12)
	require.True(t, units.CacheWrite1hPresent)
	require.InDelta(t, 2, units.CacheWrite1h, 1e-12)
	require.True(t, units.CacheWrite12hPresent)
	require.InDelta(t, 3, units.CacheWrite12h, 1e-12)
}

// 官方 tier 与 price line 都要带上完整维度，否则落库的
// normalized_pricing.tiers / official_price 仍然缺维度。
func TestUterRouteOfficialTierKeepsMediaDimensions(t *testing.T) {
	units, ok := uterRouteOfficialUnitPrices(`tier("base", p * 0.5 + c * 0.75 + img_o * 120)`)
	require.True(t, ok)

	tier := uterRouteOfficialTierFromUnits(units, false)
	require.NotNil(t, tier.InputPerMillionUSD)
	require.InDelta(t, 0.5, tier.InputPerMillionUSD.Float64(), 1e-12)
	require.NotNil(t, tier.ImageOutputPerMillionUSD, "official tier must carry image output")
	require.InDelta(t, 120, tier.ImageOutputPerMillionUSD.Float64(), 1e-12)

	line, status := uterRouteExprPriceLine(`tier("base", p * 0.5 + c * 0.75 + img_o * 120)`)
	require.Equal(t, "DERIVED_FROM_EXPR", status)
	require.NotNil(t, line.ImageOutput)
	require.InDelta(t, 120, *line.ImageOutput, 1e-12)

	// 缩放后的渠道价也必须保留该维度。
	scaled := scaleUpstreamPriceLine(line, 0.4)
	require.NotNil(t, scaled.ImageOutput)
	require.InDelta(t, 48, *scaled.ImageOutput, 1e-12)
}

// 官方价 ratio map 是定价广场的官方价来源；媒体维度必须出现，
// 否则定价卡片上官方价缺维度而优特价完整。
func TestUterRouteOfficialReferenceKeepsMediaRatios(t *testing.T) {
	line := &UpstreamPriceLine{
		Input:        floatPtr(1),
		ImageOutput:  floatPtr(120),
		CacheWrite1h: floatPtr(2),
	}
	entry := map[string]float64{"model_ratio": *line.Input / 2}
	uterRouteAddLineRatios(entry, line)
	require.InDelta(t, 120, entry["image_output_ratio"], 1e-12)
	require.InDelta(t, 2, entry["create_cache_1h_ratio"], 1e-12)
}

// 结构层面：ChannelPricingTier 必须能承载这些官方维度（JSON 往返）。
func TestChannelPricingTierRoundTripsOfficialMediaDimensions(t *testing.T) {
	tier := model.ChannelPricingTier{
		RangeName:                  "base",
		Unit:                       "per_1m_token",
		ImageOutputPerMillionUSD:   model.MoneyFromFloatPtr(floatPtr(120)),
		CreateCache1hPerMillionUSD: model.MoneyFromFloatPtr(floatPtr(2)),
	}
	raw, err := json.Marshal(tier)
	require.NoError(t, err)
	var got model.ChannelPricingTier
	require.NoError(t, json.Unmarshal(raw, &got))
	require.NotNil(t, got.ImageOutputPerMillionUSD)
	require.InDelta(t, 120, got.ImageOutputPerMillionUSD.Float64(), 1e-12)
	require.NotNil(t, got.CreateCache1hPerMillionUSD)
	require.InDelta(t, 2, got.CreateCache1hPerMillionUSD.Float64(), 1e-12)
}
