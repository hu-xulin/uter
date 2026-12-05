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
	"errors"
	"sort"
	"strconv"
	"strings"
)

// 第 7.6 节比较门禁的原因码。与 pricing.go 的 UNIT_MISMATCH 共用同一字面量，
// 避免出现第二套状态枚举。
const (
	PriceCompareOfficialEvidenceMissing = "OFFICIAL_EVIDENCE_MISSING"
	PriceCompareOfficialPriceStale      = "OFFICIAL_PRICE_STALE"
	PriceCompareRegionMismatch          = "REGION_MISMATCH"
	PriceCompareServiceTierMismatch     = "SERVICE_TIER_MISMATCH"
	PriceCompareConditionMismatch       = "CONDITION_MISMATCH"
	PriceComparePriceDimensionMissing   = "PRICE_DIMENSION_MISSING"
	PriceCompareCurrencyNotNormalized   = "CURRENCY_NOT_NORMALIZED"
	PriceCompareRangeMismatch           = "CONTEXT_RANGE_MISMATCH"
	PriceCompareTimeBandMismatch        = "TIME_BAND_MISMATCH"
	PriceCompareRawPriceTypesMismatch   = "RAW_PRICE_TYPES_MISMATCH"
)

// PriceDimensionMatch 是一次逐维比较的机器可读结果。Comparable=false 时任何
// 折扣、溢价、售价生成、监测比对或实际计费都必须停止。
type PriceDimensionMatch struct {
	Comparable           bool     `json:"comparable"`
	Reason               string   `json:"reason,omitempty"`
	MismatchedDimensions []string `json:"mismatched_dimensions,omitempty"`
}

func dimensionMismatch(reason string, dimensions ...string) PriceDimensionMatch {
	return PriceDimensionMatch{Comparable: false, Reason: reason, MismatchedDimensions: dimensions}
}

// MatchComparablePriceDimension 比较两个价格档位的结构性条件。金额字段本身
// 由 MatchPriceValueDimension 单独比较：一个维度的 nil 表示上游未发布该价格，
// 而明确的 0 金额是一个有效价格，二者绝不互相填充。
func MatchComparablePriceDimension(official, channel ChannelPricingTier) PriceDimensionMatch {
	if strings.TrimSpace(official.Unit) == "" || strings.TrimSpace(channel.Unit) == "" {
		return dimensionMismatch(PricingCompareUnitMismatch, "unit:unknown")
	}
	if normalizeDimensionValue(official.Unit) != normalizeDimensionValue(channel.Unit) {
		return dimensionMismatch(PricingCompareUnitMismatch, "unit")
	}

	// RangeName 是长上下文/标准上下文的档位身份。两边都必须显式声明。
	if strings.TrimSpace(official.RangeName) == "" || strings.TrimSpace(channel.RangeName) == "" {
		return dimensionMismatch(PriceCompareRangeMismatch, "range_name:unknown")
	}
	if normalizeDimensionValue(official.RangeName) != normalizeDimensionValue(channel.RangeName) {
		return dimensionMismatch(PriceCompareRangeMismatch, "range_name")
	}

	if official.MinInputTokens != channel.MinInputTokens || official.MaxInputTokens != channel.MaxInputTokens {
		return dimensionMismatch(PriceCompareRangeMismatch, "input_token_range")
	}

	// TimeBand 的空值是"未声明时段"，不能与显式 peak/offpeak 互相匹配。
	if strings.TrimSpace(official.TimeBand) != strings.TrimSpace(channel.TimeBand) {
		return dimensionMismatch(PriceCompareTimeBandMismatch, "time_band")
	}

	if !sameRawPriceTypes(official.RawPriceTypes, channel.RawPriceTypes) {
		return dimensionMismatch(PriceCompareRawPriceTypesMismatch, "raw_price_types")
	}

	return PriceDimensionMatch{Comparable: true}
}

// sameRawPriceTypes treats a nil slice as UNKNOWN: it never equals an explicitly
// empty slice, nor a slice naming different upstream price types.
func sameRawPriceTypes(a, b []string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if len(a) != len(b) {
		return false
	}
	left := append([]string(nil), a...)
	right := append([]string(nil), b...)
	for i := range left {
		left[i] = normalizeDimensionValue(left[i])
		right[i] = normalizeDimensionValue(right[i])
	}
	sort.Strings(left)
	sort.Strings(right)
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

// tierDimensionPrice returns the pointer for one billed dimension. A nil result
// means the tier does not publish that dimension at all.
func tierDimensionPrice(tier ChannelPricingTier, dimension OfficialPriceDimension) *Money {
	switch dimension {
	case DimensionInput:
		return tier.InputPerMillionUSD
	case DimensionOutput:
		return tier.OutputPerMillionUSD
	case DimensionCacheRead:
		return tier.CachePerMillionUSD
	case DimensionCacheWrite:
		return tier.CreateCachePerMillionUSD
	case DimensionCacheWrite1h:
		return tier.CreateCache1hPerMillionUSD
	case DimensionCacheWrite12h:
		return tier.CreateCache12hPerMillionUSD
	case DimensionAudioInput:
		return tier.AudioInputPerMillionUSD
	case DimensionAudioOutput:
		return tier.AudioOutputPerMillionUSD
	case DimensionImageInput:
		return tier.ImageInputPerMillionUSD
	case DimensionImageOutput:
		return tier.ImageOutputPerMillionUSD
	case DimensionImageCache:
		return tier.ImageCachePerMillionUSD
	case DimensionThinkingInput:
		return tier.ThinkingInputPerMillionUSD
	case DimensionThinkingOutput:
		return tier.ThinkingOutputPerMillionUSD
	case DimensionThinkingCacheRead:
		return tier.ThinkingCachePerMillionUSD
	case DimensionThinkingCacheWrite:
		return tier.ThinkingCreateCachePerMillionUSD
	case DimensionThinkingImageInput:
		return tier.ThinkingImageInputPerMillionUSD
	case DimensionMultiInputOutput:
		return tier.MultiInputOutputPerMillionUSD
	case DimensionThinkingMultiOutput:
		return tier.ThinkingMultiInputOutputPerMillionUSD
	case DimensionPerSecond, DimensionPerMinute, DimensionPerImage, DimensionPerCall:
		return tier.PerUnitUSD
	default:
		return nil
	}
}

// MatchPriceValueDimension checks that the requested billed dimension exists in
// both tiers. nil and an explicit zero are different: a zero Money is a real
// published price and is allowed to take part in comparison.
func MatchPriceValueDimension(
	dimension OfficialPriceDimension, official, channel ChannelPricingTier,
) PriceDimensionMatch {
	officialPrice := tierDimensionPrice(official, dimension)
	channelPrice := tierDimensionPrice(channel, dimension)
	if officialPrice == nil {
		return dimensionMismatch(PriceComparePriceDimensionMissing, "official:"+string(dimension))
	}
	if channelPrice == nil {
		return dimensionMismatch(PriceComparePriceDimensionMissing, "channel:"+string(dimension))
	}
	if err := MatchComparablePriceDimension(official, channel); !err.Comparable {
		return err
	}
	return PriceDimensionMatch{Comparable: true}
}

// CanCompareOfficialAndChannelPrice is the gate before an official evidence
// value may be compared with a channel quote. channelIdentity is optional only
// for callers that cannot prove region/service tier/condition: those callers
// are fail-closed because an undeclared condition never matches a declared one.
func CanCompareOfficialAndChannelPrice(
	official OfficialPriceEvidence,
	channel ChannelPricingTier,
	channelIdentity ...ChannelPricingDimensions,
) error {
	// Report a missing USD normalization as its own blocking reason. IsPublishable
	// also checks NormalizedUSD, so checking it first is required to keep this
	// specific diagnostic reachable without ever allowing the comparison.
	if strings.TrimSpace(official.NormalizedUSD) == "" {
		return errors.New(PriceCompareCurrencyNotNormalized)
	}
	if !official.IsPublishable() {
		return errors.New(PriceCompareOfficialEvidenceMissing)
	}
	if official.FetchedAt <= 0 ||
		(official.EffectiveUntil > 0 && official.EffectiveUntil <= official.FetchedAt) {
		return errors.New(PriceCompareOfficialPriceStale)
	}
	// RawUnit preserves the vendor's literal unit (e.g. "每百万tokens") for
	// provenance. Comparability must use the separately normalized BillingUnit;
	// comparing the raw label to channel.Unit rejects valid cross-language quotes.
	if strings.TrimSpace(official.BillingUnit) == "" || strings.TrimSpace(channel.Unit) == "" ||
		normalizeDimensionValue(official.BillingUnit) != normalizeDimensionValue(channel.Unit) {
		return errors.New(PricingCompareUnitMismatch)
	}

	if len(channelIdentity) == 0 {
		if strings.TrimSpace(official.Region) != "" {
			return errors.New(PriceCompareRegionMismatch)
		}
		if strings.TrimSpace(official.ServiceTier) != "" {
			return errors.New(PriceCompareServiceTierMismatch)
		}
		if strings.TrimSpace(official.ConditionKey) != "" {
			return errors.New(PriceCompareConditionMismatch)
		}
	} else {
		identity := channelIdentity[0]
		if normalizeDimensionValue(official.Region) == "" ||
			normalizeDimensionValue(official.Region) != normalizeDimensionValue(identity.Region) {
			return errors.New(PriceCompareRegionMismatch)
		}
		if normalizeDimensionValue(official.ServiceTier) == "" ||
			normalizeDimensionValue(official.ServiceTier) != normalizeDimensionValue(identity.ServiceTier) {
			return errors.New(PriceCompareServiceTierMismatch)
		}
		if normalizeDimensionValue(official.ConditionKey) == "" ||
			normalizeDimensionValue(official.ConditionKey) != normalizeDimensionValue(identity.ConditionKey) {
			return errors.New(PriceCompareConditionMismatch)
		}
		if identity.Unit != "" && normalizeDimensionValue(identity.Unit) != normalizeDimensionValue(channel.Unit) {
			return errors.New(PricingCompareUnitMismatch)
		}
	}

	// LongContext / Batch / Priority are conditions, not scalar amount fields;
	// their match is already proven by the ConditionKey and ServiceTier checks
	// above. For metered dimensions the channel tier must publish that exact
	// dimension: nil means missing, while an explicit zero is a valid price.
	if official.Dimension != DimensionLongContext && official.Dimension != DimensionBatch &&
		official.Dimension != DimensionPriority && official.Dimension != DimensionUnknown {
		if tierDimensionPrice(channel, official.Dimension) == nil {
			return errors.New(PriceComparePriceDimensionMissing)
		}
	}
	return nil
}

// PriceDimensionReasonCode flattens a comparison result into its stable reason
// for audit records. A comparable result has no reason.
func PriceDimensionReasonCode(match PriceDimensionMatch) string {
	if match.Comparable {
		return ""
	}
	if match.Reason != "" {
		return match.Reason
	}
	return PricingCompareNotComparable
}

// PriceIdentityAuditLine renders one dimension identity for conflict reports.
// It never omits a declared condition, so two records with different
// conditions cannot produce the same audit line.
func PriceIdentityAuditLine(identity ChannelPricingIdentity) string {
	identity = normalizePricingIdentity(identity)
	return strings.Join([]string{
		strconv.Itoa(identity.ChannelId), identity.Provider, identity.Region,
		identity.DeploymentId, identity.ModelName, ChannelPricingDimensionsKey(identity.Dimensions),
	}, "\x00")
}
