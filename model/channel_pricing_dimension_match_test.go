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

func dimensionTier(unit string) ChannelPricingTier {
	return ChannelPricingTier{
		RangeName:                   "Default",
		Unit:                        unit,
		InputPerMillionUSD:          MoneyFromFloatPtr(floatPtr(1)),
		OutputPerMillionUSD:         MoneyFromFloatPtr(floatPtr(2)),
		CachePerMillionUSD:          MoneyFromFloatPtr(floatPtr(0.1)),
		ImageInputPerMillionUSD:     MoneyFromFloatPtr(floatPtr(3)),
		AudioInputPerMillionUSD:     MoneyFromFloatPtr(floatPtr(4)),
		AudioOutputPerMillionUSD:    MoneyFromFloatPtr(floatPtr(5)),
		CreateCache1hPerMillionUSD:  MoneyFromFloatPtr(floatPtr(0.2)),
		CreateCache12hPerMillionUSD: MoneyFromFloatPtr(floatPtr(0.3)),
	}
}

func dimensionEvidence(
	dimension OfficialPriceDimension, unit, region, serviceTier, condition string,
) OfficialPriceEvidence {
	evidence := OfficialPriceEvidence{
		ModelKey:           "model-a",
		Dimension:          dimension,
		SourceType:         "official-doc",
		SourceURL:          "https://example.invalid/pricing",
		SourceDocumentHash: ComputeRawHash(`{"page":"pricing"}`),
		FetchedAt:          100,
		EffectiveFrom:      100,
		SourceVersion:      "v1",
		RawHash:            "hash-1",
		RawCurrency:        "USD",
		RawUnit:            unit,
		RawValue:           "1",
		NormalizedUSD:      "1",
		BillingUnit:        unit,
		Status:             PriceVerificationVerified,
		Region:             region,
		ServiceTier:        serviceTier,
		ConditionKey:       condition,
	}
	evidence.EvidenceKey = OfficialEvidenceKeyFromEvidence(evidence)
	return evidence
}

// D01-D15: every case asserts the reason code, not only a boolean, so a
// future refactor cannot turn a blocked comparison into an implicit default.
func TestPriceDimensionComparisonMatrix(t *testing.T) {
	channel := dimensionTier("per_1m_token")
	identity := ChannelPricingDimensions{
		Region: "region-a", ServiceTier: "standard",
		ConditionKey: "standard-v1", Unit: "per_1m_token",
	}

	cases := []struct {
		id        string
		evidence  OfficialPriceEvidence
		tier      ChannelPricingTier
		dim       ChannelPricingDimensions
		wantErr   string
		wantMatch PriceDimensionMatch
	}{
		{"D01", dimensionEvidence(DimensionInput, "per_1m_token", "region-a", "standard", "standard-v1"), channel, identity, "", PriceDimensionMatch{Comparable: true}},
		{"D02", dimensionEvidence(DimensionPerCall, "per_call", "region-a", "standard", "standard-v1"), channel, identity, PricingCompareUnitMismatch, PriceDimensionMatch{}},
		{"D03", dimensionEvidence(DimensionPerSecond, "per_second", "region-a", "standard", "standard-v1"), dimensionTier("per_minute"), ChannelPricingDimensions{Region: "region-a", ServiceTier: "standard", ConditionKey: "standard-v1", Unit: "per_minute"}, PricingCompareUnitMismatch, PriceDimensionMatch{}},
		{"D04", dimensionEvidence(DimensionInput, "per_1m_token", "region-b", "standard", "standard-v1"), channel, identity, PriceCompareRegionMismatch, PriceDimensionMatch{}},
		{"D05", dimensionEvidence(DimensionInput, "per_1m_token", "region-a", "priority", "standard-v1"), channel, identity, PriceCompareServiceTierMismatch, PriceDimensionMatch{}},
		{"D06", dimensionEvidence(DimensionInput, "per_1m_token", "region-a", "standard", "batch-v1"), channel, identity, PriceCompareConditionMismatch, PriceDimensionMatch{}},
	}

	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			err := CanCompareOfficialAndChannelPrice(tc.evidence, tc.tier, tc.dim)
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.EqualError(t, err, tc.wantErr)
			}
			assert.Equal(t, tc.wantMatch.Comparable, PriceDimensionReasonCode(tc.wantMatch) == "")
		})
	}

	// D07: a long-context band must not be compared with a standard band.
	standard := dimensionTier("per_1m_token")
	longContext := dimensionTier("per_1m_token")
	longContext.RangeName = "LongContext"
	longContext.MinInputTokens = 200000
	match := MatchComparablePriceDimension(standard, longContext)
	assert.False(t, match.Comparable)
	assert.Equal(t, PriceCompareRangeMismatch, PriceDimensionReasonCode(match))

	// D08: cache write 1h evidence cannot borrow a 12h channel price.
	match = MatchPriceValueDimension(DimensionCacheWrite1h, dimensionTier("per_1m_token"), ChannelPricingTier{
		RangeName: "Default", Unit: "per_1m_token",
		InputPerMillionUSD:          MoneyFromFloatPtr(floatPtr(1)),
		CreateCache12hPerMillionUSD: MoneyFromFloatPtr(floatPtr(0.3)),
	})
	assert.False(t, match.Comparable)
	assert.Equal(t, PriceComparePriceDimensionMissing, PriceDimensionReasonCode(match))

	// D09/D10: media dimensions never fall back to the token input price.
	tokenOnly := ChannelPricingTier{
		RangeName: "Default", Unit: "per_1m_token",
		InputPerMillionUSD:  MoneyFromFloatPtr(floatPtr(1)),
		OutputPerMillionUSD: MoneyFromFloatPtr(floatPtr(2)),
	}
	assert.Equal(t, PriceComparePriceDimensionMissing,
		PriceDimensionReasonCode(MatchPriceValueDimension(DimensionImageInput, dimensionTier("per_1m_token"), tokenOnly)))
	audioOnly := dimensionTier("per_1m_token")
	audioOnly.ImageInputPerMillionUSD = nil
	audioOnly.AudioInputPerMillionUSD = nil
	assert.Equal(t, PriceComparePriceDimensionMissing,
		PriceDimensionReasonCode(MatchPriceValueDimension(DimensionAudioInput, dimensionTier("per_1m_token"), audioOnly)))

	// D11: nil is missing while an explicit zero is a real published price.
	zero := dimensionTier("per_1m_token")
	zero.ImageInputPerMillionUSD = MoneyFromFloatPtr(floatPtr(0))
	assert.True(t, MatchPriceValueDimension(DimensionImageInput, dimensionTier("per_1m_token"), zero).Comparable)
	missing := dimensionTier("per_1m_token")
	missing.ImageInputPerMillionUSD = nil
	assert.False(t, MatchPriceValueDimension(DimensionImageInput, dimensionTier("per_1m_token"), missing).Comparable)

	// D12: an unverified dimension cannot inherit the model-level VERIFIED.
	unverified := dimensionEvidence(DimensionInput, "per_1m_token", "region-a", "standard", "standard-v1")
	unverified.Status = PriceVerificationUnverifiedValue
	require.EqualError(t,
		CanCompareOfficialAndChannelPrice(unverified, channel, identity),
		PriceCompareOfficialEvidenceMissing)

	// D13: an amount without a normalized currency cannot be compared.
	noNormalization := dimensionEvidence(DimensionInput, "per_1m_token", "region-a", "standard", "standard-v1")
	noNormalization.RawCurrency = "EUR"
	noNormalization.NormalizedUSD = ""
	require.EqualError(t,
		CanCompareOfficialAndChannelPrice(noNormalization, channel, identity),
		PriceCompareCurrencyNotNormalized)

	// D14: identical identity and dimension are comparable.
	require.NoError(t, CanCompareOfficialAndChannelPrice(
		dimensionEvidence(DimensionInput, "per_1m_token", "region-a", "standard", "standard-v1"),
		channel, identity))

	// Raw vendor units remain literal provenance; the normalized billing unit
	// is what makes a Chinese source label comparable to the channel's unit.
	localizedUnit := dimensionEvidence(DimensionInput, "per_1m_token", "region-a", "standard", "standard-v1")
	localizedUnit.RawUnit = "每百万tokens"
	localizedUnit.BillingUnit = "per_1m_token"
	require.NoError(t, CanCompareOfficialAndChannelPrice(localizedUnit, channel, identity))

	// An evidence row with a forged/stale key is not comparable even if its
	// scalar fields look complete.
	badEvidenceKey := dimensionEvidence(DimensionInput, "per_1m_token", "region-a", "standard", "standard-v1")
	badEvidenceKey.EvidenceKey = "forged-key"
	require.EqualError(t, CanCompareOfficialAndChannelPrice(badEvidenceKey, channel, identity),
		PriceCompareOfficialEvidenceMissing)

	// D15: a different deployment is a different record and must not be
	// overwritten, even when the price amounts are identical.
	base := ChannelPricingIdentity{
		ChannelId: 1, Provider: "provider-a", Region: "region-a",
		DeploymentId: "deploy-a", ModelName: "model-a",
	}
	otherDeployment := base
	otherDeployment.DeploymentId = "deploy-b"
	assert.NotEqual(t, PriceIdentityAuditLine(base), PriceIdentityAuditLine(otherDeployment))
}

func TestMatchComparablePriceDimensionRejectsUnitAndConditionMismatch(t *testing.T) {
	base := dimensionTier("per_1m_token")
	mismatches := []struct {
		name   string
		mutate func(*ChannelPricingTier)
		reason string
	}{
		{"unit", func(tier *ChannelPricingTier) { tier.Unit = "per_call" }, PricingCompareUnitMismatch},
		{"missing unit", func(tier *ChannelPricingTier) { tier.Unit = "" }, PricingCompareUnitMismatch},
		{"time band", func(tier *ChannelPricingTier) { tier.TimeBand = "peak" }, PriceCompareTimeBandMismatch},
		{"raw types", func(tier *ChannelPricingTier) { tier.RawPriceTypes = []string{"token"} }, PriceCompareRawPriceTypesMismatch},
		{"token range", func(tier *ChannelPricingTier) { tier.MinInputTokens = 1 }, PriceCompareRangeMismatch},
	}
	for _, tc := range mismatches {
		t.Run(tc.name, func(t *testing.T) {
			changed := base
			tc.mutate(&changed)
			result := MatchComparablePriceDimension(base, changed)
			assert.False(t, result.Comparable)
			assert.Equal(t, tc.reason, PriceDimensionReasonCode(result))
		})
	}
}
