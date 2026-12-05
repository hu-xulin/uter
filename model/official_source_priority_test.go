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
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sourcePriorityTestNow anchors these fixtures around the real clock.
// IsPublishable() (used by ArbitrateOfficialEvidence) evaluates EffectiveUntil
// against time.Now(), so a fixed 1970-era timestamp is always expired. Mapping
// the historical 500/1000/400 fixtures relative to now preserves their original
// "reference / valid / expired" semantics.
var sourcePriorityTestNow = time.Now().Unix()

func fixtureUntil(until int64) int64 {
	return sourcePriorityTestNow + (until - 500)
}

func officialEvidenceFixture(source, usd string, until int64) OfficialPriceEvidence {
	e := OfficialPriceEvidence{
		ModelKey:       "model-x",
		Dimension:      DimensionInput,
		SourceType:     source,
		BillingUnit:    "1M tokens",
		NormalizedUSD:  usd,
		RawValue:       usd,
		RawCurrency:    "USD",
		RawUnit:        "1M tokens",
		RawHash:        "hash-" + source + "-" + usd,
		Status:         PriceVerificationVerified,
		EffectiveFrom:  1,
		EffectiveUntil: fixtureUntil(until),
		SourceVersion:  "v1",
		RawEvidenceRef: "https://vendor.example/pricing",
	}
	e.EvidenceKey = OfficialEvidenceKeyFromEvidence(e)
	return e
}

func derivedCandidateFixture(usd string) OfficialPriceEvidence {
	e := officialEvidenceFixture(OfficialSourceDerivedFromUpstream, usd, 1000)
	e.Status = DerivedCandidateStatus()
	return e
}

// 四类来源必须归入正确的优先级，且推导源永远最低。
func TestClassifyOfficialSourcePriority(t *testing.T) {
	cases := map[string]OfficialSourceTier{
		"official_api":              OfficialSourceTierVendorSite,
		"bailian-help-center":       OfficialSourceTierVendorSite,
		"models.dev-all":            OfficialSourceTierModelsDev,
		"modelsdev":                 OfficialSourceTierModelsDev,
		"litellm":                   OfficialSourceTierLiteLLM,
		"DERIVED_FROM_UPSTREAM":     OfficialSourceTierDerived,
		"derived-from-channel-cost": OfficialSourceTierDerived,
		"":                          OfficialSourceTierUnknown,
	}
	for source, want := range cases {
		assert.Equal(t, want, ClassifyOfficialSource(source), source)
	}
	assert.True(t, ClassifyOfficialSource("official_api") < ClassifyOfficialSource("models.dev-all"))
	assert.True(t, ClassifyOfficialSource("models.dev-all") < ClassifyOfficialSource("litellm"))
	assert.True(t, ClassifyOfficialSource("litellm") < ClassifyOfficialSource(OfficialSourceDerivedFromUpstream))
}

// 第 1 章 D.1：官网有效证据存在时，第四级推导候选不得覆盖。
func TestDerivedCandidateCannotOverrideVerifiedVendorEvidence(t *testing.T) {
	existing := officialEvidenceFixture("official_api", "1.00", 1000)
	incoming := derivedCandidateFixture("0.10")

	decision, err := ArbitrateOfficialEvidence(incoming, &existing, sourcePriorityTestNow)
	require.Error(t, err)
	assert.Equal(t, OfficialEvidenceRejectLower, decision)
}

// 第 1 章 D.2：三层都不可用时，第四级候选只能以候选身份进入（NEEDS_REVIEW）。
func TestDerivedCandidateAcceptedOnlyAsCandidateWhenNoHigherTier(t *testing.T) {
	incoming := derivedCandidateFixture("0.10")
	decision, err := ArbitrateOfficialEvidence(incoming, nil, sourcePriorityTestNow)
	require.NoError(t, err)
	assert.Equal(t, OfficialEvidenceAcceptDerived, decision)
	assert.Equal(t, PriceVerificationNeedsReview, DerivedCandidateStatus())
	assert.False(t, DerivedCandidateStatus().CanPublish(), "第四级候选不得直接发布")
}

// 第 1 章 D.4：第四级候选必须保留原始值、单位、版本与证据定位。
func TestDerivedCandidateRequiresRawEvidence(t *testing.T) {
	ok := derivedCandidateFixture("0.10")
	require.NoError(t, ValidateDerivedCandidate(ok))

	missingRaw := ok
	missingRaw.RawValue = ""
	assert.ErrorIs(t, ValidateDerivedCandidate(missingRaw), ErrDerivedCandidateRawEvidenceMissing)

	missingUnit := ok
	missingUnit.RawUnit = ""
	assert.ErrorIs(t, ValidateDerivedCandidate(missingUnit), ErrDerivedCandidateRawEvidenceMissing)

	missingVersion := ok
	missingVersion.SourceVersion = ""
	assert.ErrorIs(t, ValidateDerivedCandidate(missingVersion), ErrDerivedCandidateFormulaVersionMissing)

	missingRef := ok
	missingRef.RawEvidenceRef = ""
	assert.ErrorIs(t, ValidateDerivedCandidate(missingRef), ErrDerivedCandidateSourceRefMissing)

	notDerived := ok
	notDerived.SourceType = "official_api"
	assert.ErrorIs(t, ValidateDerivedCandidate(notDerived), ErrNotDerivedOfficialSource)
}

// 第四级候选缺证据时不得进入候选流程，必须显式拒绝。
func TestArbitrateRejectsIncompleteDerivedCandidate(t *testing.T) {
	incoming := derivedCandidateFixture("0.10")
	incoming.RawEvidenceRef = ""
	decision, err := ArbitrateOfficialEvidence(incoming, nil, sourcePriorityTestNow)
	assert.Error(t, err)
	assert.Equal(t, OfficialEvidenceRejectInvalid, decision)
}

// 第 1 章 §4：同优先级、同有效区间、数值不同 → CONFLICT，阻断自动发布。
func TestSameTierConflictingValuesCreateConflict(t *testing.T) {
	existing := officialEvidenceFixture("official_api", "1.00", 1000)
	incoming := officialEvidenceFixture("official_api", "1.20", 1000)

	decision, err := ArbitrateOfficialEvidence(incoming, &existing, sourcePriorityTestNow)
	assert.ErrorIs(t, err, ErrOfficialEvidenceConflict)
	assert.Equal(t, OfficialEvidenceConflict, decision)
}

// 同优先级、数值相同 → 不重复覆盖已验证证据。
func TestSameTierSameValueIsNotOverwritten(t *testing.T) {
	existing := officialEvidenceFixture("official_api", "1.00", 1000)
	incoming := officialEvidenceFixture("official_api", "1.00", 1000)

	decision, err := ArbitrateOfficialEvidence(incoming, &existing, sourcePriorityTestNow)
	assert.ErrorIs(t, err, ErrOfficialEvidenceAlreadyVerified)
	assert.Equal(t, OfficialEvidenceRejectLower, decision)
}

// 低优先级永远不得覆盖高优先级，即使对方已过期（过期由使用门禁阻断）。
func TestLowerPriorityNeverOverwritesEvenWhenExistingExpired(t *testing.T) {
	existing := officialEvidenceFixture("official_api", "1.00", 400) // 已过期
	incoming := officialEvidenceFixture("litellm", "0.90", 1000)

	decision, err := ArbitrateOfficialEvidence(incoming, &existing, sourcePriorityTestNow)
	assert.ErrorIs(t, err, ErrOfficialEvidenceLowerPriority)
	assert.Equal(t, OfficialEvidenceRejectLower, decision)
}

// 更高优先级可以替换较低优先级。
func TestHigherPriorityReplacesLower(t *testing.T) {
	existing := officialEvidenceFixture("litellm", "0.90", 1000)
	incoming := officialEvidenceFixture("official_api", "1.00", 1000)

	decision, err := ArbitrateOfficialEvidence(incoming, &existing, sourcePriorityTestNow)
	require.NoError(t, err)
	assert.Equal(t, OfficialEvidenceAccept, decision)
}

// 第 1 章 D.6：同步成功不得在内容未变化时延长有效期。
func TestRefreshMustNotExtendExpiryWithoutNewEvidence(t *testing.T) {
	previous := officialEvidenceFixture("official_api", "1.00", 400)
	same := previous
	same.EffectiveUntil = fixtureUntil(1000)
	assert.True(t, RefreshMustNotExtendExpiry(previous, same),
		"相同内容不得延长有效期")

	fresh := previous
	fresh.RawHash = "new-hash"
	fresh.EffectiveUntil = fixtureUntil(1000)
	assert.False(t, RefreshMustNotExtendExpiry(previous, fresh),
		"拿到新证据才允许设置新的有效期")

	noHash := previous
	noHash.RawHash = ""
	assert.True(t, RefreshMustNotExtendExpiry(previous, noHash))
}

// 空来源与不可发布证据必须拒绝，不得静默进入候选集。
func TestArbitrateRejectsInvalidIncoming(t *testing.T) {
	emptySource := officialEvidenceFixture("", "1.00", 1000)
	decision, err := ArbitrateOfficialEvidence(emptySource, nil, sourcePriorityTestNow)
	assert.ErrorIs(t, err, ErrOfficialEvidenceSourceMissing)
	assert.Equal(t, OfficialEvidenceRejectInvalid, decision)

	unverified := officialEvidenceFixture("official_api", "1.00", 1000)
	unverified.Status = PriceVerificationUnverifiedValue
	decision, err = ArbitrateOfficialEvidence(unverified, nil, sourcePriorityTestNow)
	assert.ErrorIs(t, err, ErrOfficialEvidenceNotPublishable)
	assert.Equal(t, OfficialEvidenceRejectInvalid, decision)
}

// 第 1 章 D.5：身份任一字段不同即不同证据键，不得补缺或合并。
func TestDifferentIdentityNeverMerges(t *testing.T) {
	base := officialEvidenceFixture("official_api", "1.00", 1000)
	otherRegion := base
	otherRegion.Region = "cn"
	otherRegion.EvidenceKey = OfficialEvidenceKeyFromEvidence(otherRegion)

	assert.NotEqual(t, base.EvidenceKey, otherRegion.EvidenceKey,
		"region 不同必须产生不同证据身份，不得互相补缺")
}
