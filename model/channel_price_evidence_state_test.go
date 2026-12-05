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

// TestChannelInternalPriceViewsCarryOfficialEvidenceState 锁定定价页角标
// 未展示的根因：装载路径必须把 normalized_pricing 里的验证状态、新鲜度、
// 来源与生效时间写进显示契约载体。
//
// 此前的测试只覆盖 channelPriceDisplayView（手工把状态塞进 channelInternalPrice），
// 因此「装载时漏赋值」这一层完全没有被测到：数据库里 134 行
// VERIFIED + CURRENT_VERIFIED 证据在定价页被降级成 UNVERIFIED，角标、
// 折扣文本与官方价状态全部静默。
func TestChannelInternalPriceViewsCarryOfficialEvidenceState(t *testing.T) {
	input := MoneyFromFloat(3)
	output := MoneyFromFloat(15)
	internal := ChannelInternalPricing{
		Mode:                ChannelPricingModePerMillionTokens,
		InputUSDPerMillion:  &input,
		OutputUSDPerMillion: &output,
	}
	internalRaw, err := json.Marshal(&internal)
	require.NoError(t, err)

	official := ChannelOfficialPricing{
		Currency:           "USD",
		Unit:               "per_1m_token",
		PriceKind:          "OFFICIAL_LIST",
		Source:             "https://vendor.example/pricing",
		SourceURL:          "https://vendor.example/pricing",
		VerificationStatus: string(PriceVerificationVerified),
		FreshnessState:     string(PriceFreshnessCurrentVerified),
		Tiers: []ChannelPricingTier{{
			InputPerMillionUSD: &input,
			RawComponents: []ChannelPricingRawComponent{{
				RawCurrency: "USD",
				RawAmount:   MoneyFromFloat(3),
			}},
		}},
	}
	officialRaw, err := json.Marshal(&official)
	require.NoError(t, err)

	rows := []ChannelModelPricing{{
		ChannelId:         7,
		ModelName:         "evidence-model",
		Provider:          "vendor",
		Currency:          "USD",
		InternalPricing:   string(internalRaw),
		NormalizedPricing: string(officialRaw),
		PricingStatus:     ChannelPricingStatusConfigured,
	}}
	channelNames := map[int]string{7: "evidence-channel"}

	_, _, byChannelID, _ := buildChannelInternalPriceViews(channelNames, rows)
	entry, ok := byChannelID["evidence-model"][7]
	require.True(t, ok, "装载路径必须产出稳定渠道 ID 视图")

	assert.Equal(t, string(PriceVerificationVerified), entry.officialStatus,
		"验证状态必须在装载时保留，否则下游 fail-closed 会把已验证降级为未验证")
	assert.Equal(t, string(PriceFreshnessCurrentVerified), entry.officialFreshness)
	assert.NotEmpty(t, entry.officialSource, "已验证行的来源身份必须一并保留")

	view := channelPriceDisplayView("evidence-channel", entry)
	assert.Equal(t, string(PriceVerificationVerified), view.OfficialVerificationStatus)
	assert.Equal(t, string(PriceFreshnessCurrentVerified), view.OfficialFreshnessState)

	top := Pricing{}
	applyChannelPriceDisplay(&top, view)
	assert.Equal(t, string(PriceVerificationVerified), top.ChannelOfficialVerificationStatus)
	assert.Equal(t, string(PriceFreshnessCurrentVerified), top.ChannelOfficialFreshnessState)
}

// TestChannelPricingEvidenceStateSurvivesMissingTiers 锁定同类实例：
// BILLING_EXPRESSION / RATIO_ONLY 行没有 tiers，无法作为官方基准参与比较，
// 但它们携带的真实状态仍必须可读。把「能否比较」和「状态是什么」混在
// 一个门禁里，会让这些行连状态都回报不了。
func TestChannelPricingEvidenceStateSurvivesMissingTiers(t *testing.T) {
	official := ChannelOfficialPricing{
		Currency:           "USD",
		Unit:               "expression",
		PriceKind:          "BILLING_EXPRESSION",
		Source:             "https://vendor.example/pricing",
		VerificationStatus: string(PriceVerificationUnverifiedValue),
		FreshnessState:     string(PriceFreshnessStale),
	}
	raw, err := json.Marshal(&official)
	require.NoError(t, err)

	_, viewErr := channelPricingOfficialView(string(raw))
	require.Error(t, viewErr, "没有 tiers 且非权威来源时不得产出官方基准")

	state, err := channelPricingEvidenceState(string(raw))
	require.NoError(t, err)
	assert.Equal(t, string(PriceVerificationUnverifiedValue), state.verificationStatus)
	assert.Equal(t, string(PriceFreshnessStale), state.freshnessState)
}

// TestChannelEvidenceStateNeverFabricatesVerification 锁定 fail-closed：
// 状态缺失时必须保持空值，由下游按未验证处理；绝不补成 VERIFIED。
func TestChannelEvidenceStateNeverFabricatesVerification(t *testing.T) {
	official := ChannelOfficialPricing{
		Currency: "USD",
		Unit:     "per_1m_token",
	}
	raw, err := json.Marshal(&official)
	require.NoError(t, err)

	state, err := channelPricingEvidenceState(string(raw))
	require.NoError(t, err)
	assert.Empty(t, state.verificationStatus)
	assert.Empty(t, state.freshnessState)
	assert.Zero(t, state.effectiveFrom)
	assert.Empty(t, state.sourceURL)

	entry := channelInternalPrice{}
	applyChannelEvidenceState(&entry, string(raw))
	assert.Empty(t, entry.officialStatus)
	assert.Empty(t, entry.officialFreshness)
}

// TestApplyChannelEvidenceStateKeepsExpiredEvidenceHonest 锁定过期证据：
// STALE / NEEDS_REVIEW 必须如实回报，不得被清空（清空会让前端显示
// "Unverified" 而不是真实的过期状态），也不得被提升为已验证。
func TestApplyChannelEvidenceStateKeepsExpiredEvidenceHonest(t *testing.T) {
	official := ChannelOfficialPricing{
		Currency:           "USD",
		Unit:               "per_1m_token",
		PriceKind:          "OFFICIAL_LIST",
		VerificationStatus: string(PriceVerificationNeedsReview),
		FreshnessState:     string(PriceFreshnessStale),
		SourceURL:          "https://vendor.example/pricing",
	}
	raw, err := json.Marshal(&official)
	require.NoError(t, err)

	entry := channelInternalPrice{}
	applyChannelEvidenceState(&entry, string(raw))

	assert.Equal(t, string(PriceVerificationNeedsReview), entry.officialStatus)
	assert.Equal(t, string(PriceFreshnessStale), entry.officialFreshness)
	assert.Equal(t, "https://vendor.example/pricing", entry.officialSourceURL)

	view := channelPriceDisplayView("ch", entry)
	assert.Equal(t, string(PriceVerificationNeedsReview), view.OfficialVerificationStatus)
	assert.Equal(t, string(PriceFreshnessStale), view.OfficialFreshnessState)
}
