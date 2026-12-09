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

import "math"

// OfficialPriceUSD is the single authoritative conversion from one
// resolveOfficialPrices() reference entry into per-dimension absolute USD
// prices. Every Uter surface that displays an official price — the plaza and
// the channel create/edit price previews — MUST consume this function so the
// project keeps exactly one official-price conversion implementation.
//
// Token dimensions accept ONLY the first-hand absolute USD fields published by
// vendor detail-page collectors. A preset's model_ratio is a derivative, not a
// verified official price: promoting it would let an admin-edited preset masquerade
// as a vendor list price. Regression locks
// TestOfficialTierFromReferenceRejectsRatioFields and
// TestEnrichUterAPIPricePreviewRejectsRatioOnlyPreset enforce this contract.
//
// Media dimensions (image / audio) have no absolute-price field in any official
// source; for those, and only those, a ratio derived from the same entry's
// model_ratio basis is the sole available official value.
//
// A dimension with no usable value returns 0 and the second result false;
// callers must render "-" rather than substituting a channel price or the
// platform's own ratio. An explicit first-hand 0 (e.g. an upstream `c * 0`
// expression) is a real price and is published as 0, never treated as missing.
// Nothing here writes back into the reference map.
type officialDimension string

const (
	officialDimInput         officialDimension = "input"
	officialDimOutput        officialDimension = "output"
	officialDimCache         officialDimension = "cache"
	officialDimCreateCache   officialDimension = "create_cache"
	officialDimCreateCache1h officialDimension = "create_cache_1h"
	officialDimImage         officialDimension = "image"
	officialDimAudioInput    officialDimension = "audio_input"
	officialDimAudioOutput   officialDimension = "audio_output"
)

// officialUSDPer1M returns the absolute USD per 1M tokens for one dimension.
// `absKey` is the vendor's first-hand absolute field. When it exists, it is the
// ONLY acceptable source: a missing/invalid absolute field fails closed rather
// than falling back to a preset ratio. `absKey == ""` is reserved for media
// dimensions whose official sources publish only ratios.
func officialUSDPer1M(entry map[string]float64, absKey string, ratioParts ...string) (float64, bool) {
	if entry == nil {
		return 0, false
	}
	if absKey != "" {
		if value, ok := entry[absKey]; ok && nonNegativeFinite(value) {
			return value, true
		}
		return 0, false
	}
	base := entry["model_ratio"] * 2
	if !positiveFinite(base) {
		return 0, false
	}
	for _, part := range ratioParts {
		ratio, ok := entry[part]
		if !ok || !positiveFinite(ratio) {
			return 0, false
		}
		base *= ratio
	}
	if !positiveFinite(base) {
		return 0, false
	}
	return base, true
}

// resolveOfficialUSD is the ONE conversion used by the plaza and every
// channel price preview. Dimension semantics mirror the former frontend
// getOfficialPresetTokenUSD exactly, so switching surfaces to this function
// does not change any displayed number.
func resolveOfficialUSD(entry map[string]float64, dim officialDimension) (float64, bool) {
	switch dim {
	case officialDimInput:
		return officialUSDPer1M(entry, "official_price_input_per_1m")
	case officialDimOutput:
		return officialUSDPer1M(entry, "official_price_output_per_1m")
	case officialDimCache:
		return officialUSDPer1M(entry, "official_price_cache_read_per_1m")
	case officialDimCreateCache:
		return officialUSDPer1M(entry, "official_price_cache_write_per_1m")
	case officialDimCreateCache1h:
		return officialUSDPer1M(entry, "official_price_cache_write_1h_per_1m")
	case officialDimImage:
		return officialUSDPer1M(entry, "", "image_ratio")
	case officialDimAudioInput:
		return officialUSDPer1M(entry, "", "audio_ratio")
	case officialDimAudioOutput:
		return officialUSDPer1M(entry, "", "audio_ratio", "audio_completion_ratio")
	default:
		return 0, false
	}
}

func positiveFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}

// nonNegativeFinite accepts an explicit zero first-hand price while still
// rejecting negative/NaN/Inf values. Ratio-derived dimensions keep using
// positiveFinite so an unconfigured model_ratio never becomes a fake $0 price.
func nonNegativeFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

// officialUSD fields appended to every `official_prices` entry served to the
// plaza. They are the ONLY source the frontend may read for an official USD
// price; the frontend no longer derives `model_ratio * 2` on its own. The keys
// are mirrored verbatim in web/src/features/pricing/lib/price.ts.
const (
	officialUSDFieldInput         = "official_usd_input"
	officialUSDFieldOutput        = "official_usd_output"
	officialUSDFieldCache         = "official_usd_cache"
	officialUSDFieldCreateCache   = "official_usd_create_cache"
	officialUSDFieldCreateCache1h = "official_usd_create_cache_1h"
	officialUSDFieldImage         = "official_usd_image"
	officialUSDFieldAudioInput    = "official_usd_audio_input"
	officialUSDFieldAudioOutput   = "official_usd_audio_output"
)

var officialUSDDimensions = []struct {
	dim   officialDimension
	field string
}{
	{officialDimInput, officialUSDFieldInput},
	{officialDimOutput, officialUSDFieldOutput},
	{officialDimCache, officialUSDFieldCache},
	{officialDimCreateCache, officialUSDFieldCreateCache},
	{officialDimCreateCache1h, officialUSDFieldCreateCache1h},
	{officialDimImage, officialUSDFieldImage},
	{officialDimAudioInput, officialUSDFieldAudioInput},
	{officialDimAudioOutput, officialUSDFieldAudioOutput},
}

// expandOfficialPricesUSD appends the canonical absolute USD fields to a copy
// of the official-price reference map. Input maps are never mutated: the map
// handed to the plaza is cloned at the top level and each entry is rebuilt, so
// the cached preset/vendor snapshots stay untouched. A dimension with no
// usable official value is simply omitted, which the frontend renders as "-".
func expandOfficialPricesUSD(reference map[string]map[string]float64) map[string]map[string]float64 {
	if len(reference) == 0 {
		return reference
	}
	expanded := make(map[string]map[string]float64, len(reference))
	for modelName, entry := range reference {
		out := make(map[string]float64, len(entry)+len(officialUSDDimensions))
		for key, value := range entry {
			out[key] = value
		}
		for _, dimension := range officialUSDDimensions {
			if usd, ok := resolveOfficialUSD(entry, dimension.dim); ok {
				out[dimension.field] = usd
			}
		}
		expanded[modelName] = out
	}
	return expanded
}
