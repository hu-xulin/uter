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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOfficialPriceDisplayMetaReachesCard 覆盖方案 §13.3：来源状态与生效时间
// 必须经由唯一显示契约 channelPriceDisplayView 到达定价卡片，顶层与 per-channel
// 视图不得各写一套。前端只消费这些字段，不得自行推导。
func TestOfficialPriceDisplayMetaReachesCard(t *testing.T) {
	price := MoneyFromFloat(3)
	inputEvidence := OfficialPriceEvidence{
		Dimension:     DimensionInput,
		EffectiveFrom: 900,
		SourceURL:     "https://vendor.example/pricing/input",
	}
	view := ChannelOfficialPricing{
		Source:             "official",
		SourceURL:          "https://vendor.example/pricing",
		FetchedAt:          1000,
		VerificationStatus: string(PriceVerificationStale),
		FreshnessState:     string(PriceFreshnessLastKnownGood),
		Tiers:              []ChannelPricingTier{{InputPerMillionUSD: &price}},
		Evidence:           map[string]OfficialPriceEvidence{OfficialEvidenceKeyFromEvidence(inputEvidence): inputEvidence},
	}
	raw, err := json.Marshal(&view)
	require.NoError(t, err)

	official, err := channelPricingOfficialView(string(raw))
	require.NoError(t, err)
	assert.Equal(t, string(PriceVerificationStale), official.verificationStatus)
	assert.Equal(t, string(PriceFreshnessLastKnownGood), official.freshnessState)
	assert.Equal(t, int64(900), official.effectiveFrom)
	assert.Equal(t, "https://vendor.example/pricing/input", official.sourceURL)

	entry := channelPriceDisplayView("", channelInternalPrice{
		officialTier:      official.tier,
		officialUnit:      official.unit,
		officialStatus:    official.verificationStatus,
		officialFreshness: official.freshnessState,
		officialEffective: official.effectiveFrom,
		officialSourceURL: official.sourceURL,
	})
	assert.Equal(t, string(PriceVerificationStale), entry.OfficialVerificationStatus)
	assert.Equal(t, string(PriceFreshnessLastKnownGood), entry.OfficialFreshnessState)
	assert.Equal(t, int64(900), entry.OfficialEffectiveFrom)
	assert.Equal(t, "https://vendor.example/pricing/input", entry.OfficialSourceURL)

	top := Pricing{}
	applyChannelPriceDisplay(&top, entry)
	assert.Equal(t, entry.OfficialVerificationStatus, top.ChannelOfficialVerificationStatus)
	assert.Equal(t, entry.OfficialFreshnessState, top.ChannelOfficialFreshnessState)
	assert.Equal(t, entry.OfficialEffectiveFrom, top.ChannelOfficialEffectiveFrom)
	assert.Equal(t, entry.OfficialSourceURL, top.ChannelOfficialSourceURL,
		"顶层与 per-channel 视图必须由同一个显示契约写入")
}

// TestOfficialPriceDisplayMetaDoesNotFallBackToFetchTime 覆盖历史记录：没有
// 逐维证据时不显示任何生效时间，抓取时间只代表观察时间，不得冒充生效时间；
// 来源 URL 为空保持空。
func TestOfficialPriceDisplayMetaDoesNotFallBackToFetchTime(t *testing.T) {
	price := MoneyFromFloat(3)
	view := ChannelOfficialPricing{
		Source:    "official",
		FetchedAt: 1000,
		Tiers:     []ChannelPricingTier{{InputPerMillionUSD: &price}},
	}
	raw, err := json.Marshal(&view)
	require.NoError(t, err)

	official, err := channelPricingOfficialView(string(raw))
	require.NoError(t, err)
	assert.Equal(t, int64(0), official.effectiveFrom)
	assert.Empty(t, official.sourceURL)

	entry := channelPriceDisplayView("", channelInternalPrice{
		officialTier:      official.tier,
		officialEffective: official.effectiveFrom,
		officialSourceURL: official.sourceURL,
	})
	assert.Equal(t, int64(0), entry.OfficialEffectiveFrom)
	assert.Empty(t, entry.OfficialSourceURL)
}
