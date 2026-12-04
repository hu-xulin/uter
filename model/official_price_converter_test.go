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
package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOfficialPriceConverterMatrix 锁定方案 §3.5 的八类独立转换器：每类只
// 声明自己的计费维度；倍率推导价必须先命中 ratio 转换器，不能因带 tier
// 金额就被当作官网绝对价。
func TestOfficialPriceConverterMatrix(t *testing.T) {
	tokenTier := ChannelPricingTier{
		InputPerMillionUSD:  MoneyFromFloatPtr(floatPtr(1)),
		OutputPerMillionUSD: MoneyFromFloatPtr(floatPtr(4)),
	}
	cases := []struct {
		name         string
		view         ChannelOfficialPricing
		wantID       OfficialPriceConverterID
		wantEligible bool
		wantNoMatch  bool
		wantDerived  bool
	}{
		{
			name: "倍率推导价优先于绝对价金额",
			view: ChannelOfficialPricing{
				PriceKind: "OFFICIAL_RATIO", Tiers: []ChannelPricingTier{tokenTier},
				RatioBasis: &ChannelRatioBasis{
					RawRatio: 0.5, BasisUSDPerMillion: MoneyFromFloat(2),
					Formula: "input/2", FormulaVersion: "v1", ResultInputUSD: MoneyFromFloat(1),
				},
			},
			wantID: OfficialConverterRatio, wantEligible: false, wantDerived: true,
		},
		{name: "token", view: ChannelOfficialPricing{PriceKind: "OFFICIAL_LIST", Tiers: []ChannelPricingTier{tokenTier}}, wantID: OfficialConverterToken, wantEligible: true},
		{name: "缓存有效期", view: ChannelOfficialPricing{Tiers: []ChannelPricingTier{{CachePerMillionUSD: MoneyFromFloatPtr(floatPtr(0.25))}}}, wantID: OfficialConverterCacheTTL, wantEligible: true},
		{name: "音频", view: ChannelOfficialPricing{Tiers: []ChannelPricingTier{{AudioInputPerMillionUSD: MoneyFromFloatPtr(floatPtr(2))}}}, wantID: OfficialConverterAudio, wantEligible: true},
		{name: "图片token", view: ChannelOfficialPricing{Tiers: []ChannelPricingTier{{ImageOutputPerMillionUSD: MoneyFromFloatPtr(floatPtr(8))}}}, wantID: OfficialConverterImage, wantEligible: true},
		{name: "按秒", view: ChannelOfficialPricing{ComponentPrices: []ChannelPricingComponent{{Type: "per_second", USD: MoneyFromFloat(0.01)}}}, wantID: OfficialConverterPerSecond, wantEligible: true},
		{name: "按张", view: ChannelOfficialPricing{ComponentPrices: []ChannelPricingComponent{{Type: "per-image", USD: MoneyFromFloat(0.04)}}}, wantID: OfficialConverterPerImage, wantEligible: true},
		{name: "按次", view: ChannelOfficialPricing{ComponentPrices: []ChannelPricingComponent{{Type: "per_call", USD: MoneyFromFloat(0.02)}}}, wantID: OfficialConverterPerCall, wantEligible: true},
		{name: "未知形状fail-closed", view: ChannelOfficialPricing{}, wantNoMatch: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ConvertOfficialPriceView(tc.view)
			if tc.wantNoMatch {
				require.ErrorIs(t, err, ErrOfficialConverterNoMatch)
				assert.False(t, got.OfficialEligible)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.Converter)
			assert.Equal(t, tc.wantEligible, got.OfficialEligible)
			assert.Equal(t, tc.wantDerived, got.DerivedFromOfficial)
		})
	}
}

// 转换器是官方证据生产者的前置门：ratio 推导价即使带绝对金额，也只能落到
// UNVERIFIED，不能升级为 VERIFIED 官方价。
func TestOfficialEvidenceRejectsRatioDerivedView(t *testing.T) {
	setupOfficialEvidenceDB(t)
	record := officialEvidenceRecord("official", "ratio-derived-rejected", "anthropic", 1.25)
	record.NormalizedPricing = `{"currency":"USD","unit":"per_1m_token","price_kind":"OFFICIAL_RATIO","source":"official","tiers":[{"range_name":"default","input_per_million_usd":1.25,"output_per_million_usd":5}],"ratio_basis":{"raw_ratio":0.625,"basis_usd_per_million":2,"formula":"input/2","formula_version":"v1","result_input_usd_per_million":1.25}}`
	_, err := UpsertChannelOfficialPricing([]ChannelOfficialPricingRecord{record})
	require.NoError(t, err)

	view := readOfficialEvidenceView(t, "ratio-derived-rejected")
	input, ok := lookupEvidenceForDimension(view.Evidence, DimensionInput)
	require.True(t, ok)
	assert.Equal(t, PriceVerificationUnverifiedValue, input.Status)
	assert.False(t, input.IsPublishable())
	assert.Equal(t, string(PriceVerificationUnverifiedValue), view.VerificationStatus)
}
