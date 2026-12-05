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
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// The coefficient regexes below intentionally accept only plain decimals.
// Reject exponent notation before they can match the mantissa (e.g. the "1"
// in "1e-5") and leave a partially scaled expression behind.
var uterRouteScientificNotation = regexp.MustCompile(`[0-9]+(?:\.[0-9]+)?[eE][+-]?[0-9]+`)

// Task-usage billing expressions for Bailian video and image models put the
// per-unit USD price inside a ternary chain that is the right operand of a
// usage fact:
//
//	u("seconds") * (u("resolution") == "1080P" ? 0.165026 : ...)
//	u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.5 : 0.2)
//
// The literals following ?/:/ are real prices here, unlike the bare discount
// multipliers deliberately left alone by the unit-coefficient pass. This
// regex is anchored to the known usage-fact prefixes so no other ternary
// constant in the expression can be touched.
var usagePriceBranchPrefix = regexp.MustCompile(`u\(\s*"(?:seconds|image_count|input_image_count|output_image_count)"\s*\)\s*\*\s*\(`)
var usageTernaryPriceLiteral = regexp.MustCompile(`([?:]\s*)([0-9]+(?:\.[0-9]+)?)`)

// A flat per-unit task price (e.g. `u("image_count") * 0.029985`) has no
// ternary branches, so the branch scaler above cannot see it. Match the exact
// `u("<known fact>") * <decimal literal>` form and scale just that literal.
// Keeping the fact allowlist identical prevents touching unrelated
// multiplications in an expression. Scientific notation is rejected by the
// caller before this runs, and the greedy decimal group consumes the whole
// literal, so no boundary guard is needed here.
var usageFlatPriceLiteral = regexp.MustCompile(`(u\(\s*"(?:seconds|image_count|input_image_count|output_image_count)"\s*\)\s*\*\s*)([0-9]+(?:\.[0-9]+)?)`)

// Some Bailian rows wrap a single flat price in parentheses, e.g.
// `u("seconds") * (0.0958904109589041)`. The plain flat regex above requires
// the decimal immediately after `*`, so it misses this shape and the row fails
// closed (stays unscaled). Match the parenthesized single literal explicitly;
// a ternary operand `u("seconds") * (u("resolution") == ... ? ...)` starts with
// `u(` inside the parens and is therefore never matched here.
var usageParenFlatPriceLiteral = regexp.MustCompile(`(u\(\s*"(?:seconds|image_count|input_image_count|output_image_count)"\s*\)\s*\*\s*\()([0-9]+(?:\.[0-9]+)?)(\))`)

// scaleUsagePriceBranches scales only the ternary price literals under a
// known `u("<usage fact>") * (...)` operand. It returns false when no operand
// is present or its parentheses are unbalanced, so callers fail closed instead
// of rewriting a partially parsed expression.
func scaleUsagePriceBranches(expr string, factor decimal.Decimal) (string, bool) {
	// Flat `u("<fact>") * <decimal>` prices (e.g. a single per-image quote)
	// have no ternary branches. Scale them first; the pattern requires a
	// decimal literal directly after `*`, so ternary operands that start with
	// `(` are left untouched for the branch pass below.
	flatScaled := false
	scaled := usageFlatPriceLiteral.ReplaceAllStringFunc(expr, func(term string) string {
		match := usageFlatPriceLiteral.FindStringSubmatch(term)
		value, err := decimal.NewFromString(match[2])
		if err != nil {
			return term
		}
		flatScaled = true
		return match[1] + value.Mul(factor).Round(10).String()
	})
	// Parenthesized single price: `u("seconds") * (0.0958)`. Scale the literal
	// while preserving the wrapping parentheses.
	scaled = usageParenFlatPriceLiteral.ReplaceAllStringFunc(scaled, func(term string) string {
		match := usageParenFlatPriceLiteral.FindStringSubmatch(term)
		value, err := decimal.NewFromString(match[2])
		if err != nil {
			return term
		}
		flatScaled = true
		return match[1] + value.Mul(factor).Round(10).String() + match[3]
	})
	locations := usagePriceBranchPrefix.FindAllStringIndex(scaled, -1)
	if len(locations) == 0 {
		return scaled, flatScaled
	}
	var builder strings.Builder
	last := 0
	scaledAny := flatScaled
	for _, location := range locations {
		depth := 1
		end := location[1]
		for end < len(scaled) && depth > 0 {
			switch scaled[end] {
			case '(':
				depth++
			case ')':
				depth--
			}
			end++
		}
		if depth != 0 {
			return scaled, false
		}
		inner := scaled[location[1] : end-1]
		newInner := usageTernaryPriceLiteral.ReplaceAllStringFunc(inner, func(term string) string {
			match := usageTernaryPriceLiteral.FindStringSubmatch(term)
			value, err := decimal.NewFromString(match[2])
			if err != nil {
				return term
			}
			scaledAny = true
			return match[1] + value.Mul(factor).Round(10).String()
		})
		builder.WriteString(scaled[last:location[1]])
		builder.WriteString(newInner)
		builder.WriteString(")")
		last = end
	}
	builder.WriteString(scaled[last:])
	return builder.String(), scaledAny
}

// scaleBillingExprByFactor multiplies every price coefficient in an upstream
// billing expression by factor, preserving the complete tier structure.
//
// It must not be replaced by a string-level "(expr) * factor" wrap: the
// billing engine rejects an ordinary multiplier outside fixed() charges, and
// such a wrap would silently leave a fixed() branch unscaled in mixed
// expressions (e.g. `len <= K ? tier("short", p * 1) : tier("long", fixed(0.05))`).
// Instead each coefficient is scaled in place:
//   - fixed(amount) charges: the numeric literal inside fixed();
//   - token/duration unit coefficients: the numeric literal in `<var> * n`.
//
// A failed normalization means the result is not executable, so callers must
// fail closed and leave the price unconfigured rather than charge an
// unscaled branch.
func scaleBillingExprByFactor(expr string, factor float64) (string, bool) {
	if factor <= 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return "", false
	}
	return scaleBillingExprByDecimal(expr, decimal.NewFromFloat(factor))
}

// scaleBillingExprByDecimal scales monetary coefficients without a float64
// round-trip. FX conversion calls this path so its serialized expression is
// derived from the exact decimal exchange-rate factor.
func scaleBillingExprByDecimal(expr string, factor decimal.Decimal) (string, bool) {
	raw := strings.TrimSpace(expr)
	if raw == "" || !factor.IsPositive() {
		return "", false
	}
	if uterRouteScientificNotation.MatchString(raw) {
		return "", false
	}
	scaled := raw
	scaledAny := false
	if len(uterRouteFixedPriceDiscount.FindAllString(raw, -1)) > 0 {
		scaled = uterRouteFixedPriceDiscount.ReplaceAllStringFunc(scaled, func(term string) string {
			match := uterRouteFixedPriceDiscount.FindStringSubmatch(term)
			value, err := decimal.NewFromString(match[1])
			if err != nil {
				return term
			}
			scaledAny = true
			return "fixed(" + value.Mul(factor).Round(10).String() + ")"
		})
	}
	// Duration prices are written as `(…duration…) * <usd_per_second>` or
	// bare `duration * <usd_per_second>`. They have no identifier directly in
	// front of `*`, so the unit-term regex below cannot see them. Scaling this
	// branch first also prevents the unit pass from scaling bare `duration`
	// twice; a plain `(expr) * factor` wrap is still forbidden because the
	// billing engine rejects ordinary multipliers around fixed() charges.
	scaled = uterRouteExprDurationTerm.ReplaceAllStringFunc(scaled, func(term string) string {
		match := uterRouteExprDurationTerm.FindStringSubmatch(term)
		value, err := decimal.NewFromString(match[2])
		if err != nil {
			return term
		}
		scaledAny = true
		scaledValue := value.Mul(factor).Round(10).String()
		if match[1] == "" {
			return "duration * " + scaledValue
		}
		return "(" + match[1] + ") * " + scaledValue
	})
	// Task-usage prices (`u("seconds") * (...)` and image-count variants) have
	// no identifier or fixed() coefficient for the passes above. Scale only
	// the price literals inside that operand; conditions and thresholds stay.
	scaled, usageScaled := scaleUsagePriceBranches(scaled, factor)
	scaledAny = scaledAny || usageScaled
	// Scale per-unit token coefficients in place. A bare request quantity such
	// as `tier(...) * image_count` has no numeric coefficient and is left
	// untouched; `image_count * 5` is a per-image price and must be scaled.
	scaled = uterRouteExprUnitTermScaled.ReplaceAllStringFunc(scaled, func(term string) string {
		match := uterRouteExprUnitTermScaled.FindStringSubmatch(term)
		if match[1] == "duration" {
			return term
		}
		value, err := decimal.NewFromString(match[2])
		if err != nil {
			return term
		}
		scaledAny = true
		return match[1] + " * " + value.Mul(factor).Round(10).String()
	})
	if !scaledAny {
		return "", false
	}
	normalized := NormalizeUpstreamExpression(scaled)
	if !normalized.Executable {
		return "", false
	}
	return scaled, true
}
