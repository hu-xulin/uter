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
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/model"
)

// ResolvedExchangeRate is the complete, auditable FX snapshot for one
// conversion. Any amount that depends on it must persist Source, Version and
// EffectiveAt so a historical bill can be recomputed with the exact same rate.
type ResolvedExchangeRate struct {
	BaseCurrency  string
	QuoteCurrency string

	Rate decimal.Decimal

	Source  string
	Version string

	EffectiveAt int64
	ResolvedAt  int64
}

// ResolveExchangeRateAt resolves the rate effective at a business time. It is
// the explicit entry point for historical replays; never substitute time.Now()
// for a historical bill.
func ResolveExchangeRateAt(currency string, asOf int64) (ResolvedExchangeRate, error) {
	return ResolveExchangeRateToUSDDecimal(currency, "", "", asOf)
}

// ResolveExchangeRateToUSDDecimal resolves an exact rate to USD. Precedence:
// explicit string rate (with mandatory source), then the newest rate effective
// at asOf. A missing rate is an error; it is never silently treated as 1.
func ResolveExchangeRateToUSDDecimal(
	currency string,
	explicitRate string,
	source string,
	asOf int64,
) (ResolvedExchangeRate, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		return ResolvedExchangeRate{}, errors.New("source currency is required")
	}
	if currency == "USD" {
		return ResolvedExchangeRate{
			BaseCurrency: "USD", QuoteCurrency: "USD",
			Rate:   decimal.NewFromInt(1),
			Source: "identity", Version: "identity:USD",
			EffectiveAt: asOf, ResolvedAt: time.Now().Unix(),
		}, nil
	}

	if strings.TrimSpace(explicitRate) != "" {
		rate, err := decimal.NewFromString(strings.TrimSpace(explicitRate))
		if err != nil {
			return ResolvedExchangeRate{}, fmt.Errorf("invalid explicit FX rate: %w", err)
		}
		if !rate.IsPositive() {
			return ResolvedExchangeRate{}, errors.New("explicit FX rate must be positive")
		}
		if strings.TrimSpace(source) == "" {
			return ResolvedExchangeRate{}, errors.New("explicit FX rate source is required")
		}
		now := time.Now().Unix()
		return ResolvedExchangeRate{
			BaseCurrency: currency, QuoteCurrency: "USD",
			Rate: rate, Source: strings.TrimSpace(source),
			Version:     model.BillingExchangeRateVersionDecimal(currency, "USD", rate),
			EffectiveAt: now, ResolvedAt: now,
		}, nil
	}

	if asOf <= 0 {
		asOf = time.Now().Unix()
	}
	hist, err := model.LatestBillingExchangeRate(currency, "USD", asOf)
	if err != nil || hist == nil {
		return ResolvedExchangeRate{}, fmt.Errorf("no effective USD exchange rate for %s at %d", currency, asOf)
	}
	rate, err := hist.DecimalRate()
	if err != nil {
		return ResolvedExchangeRate{}, err
	}
	if !rate.IsPositive() {
		return ResolvedExchangeRate{}, errors.New("resolved FX rate is not positive")
	}
	return ResolvedExchangeRate{
		BaseCurrency: currency, QuoteCurrency: "USD",
		Rate: rate, Source: hist.Source, Version: hist.Version,
		EffectiveAt: hist.EffectiveAt, ResolvedAt: time.Now().Unix(),
	}, nil
}

// ResolveExchangeRateToUSD is the legacy float64 facade. It must delegate to
// the Decimal resolver so there is exactly one source of truth; new business
// paths must call ResolveExchangeRateToUSDDecimal directly. Behaviour is kept
// for old callers: empty/USD currency is identity, an explicit positive rate
// takes precedence, a missing rate is an error.
func ResolveExchangeRateToUSD(currency string, explicit float64, source string) (rate float64, fxSource, fxVersion string, err error) {
	normalized := strings.ToUpper(strings.TrimSpace(currency))
	if normalized == "" || normalized == "USD" {
		return 1, "identity", "", nil
	}
	if math.IsNaN(explicit) || math.IsInf(explicit, 0) || explicit < 0 {
		return 0, "", "", errors.New("exchange rate must be a finite non-negative number")
	}

	explicitStr := ""
	if explicit > 0 {
		explicitStr = strconv.FormatFloat(explicit, 'f', -1, 64)
		if strings.TrimSpace(source) == "" {
			source = "explicit"
		}
	}
	resolved, err := ResolveExchangeRateToUSDDecimal(currency, explicitStr, source, time.Now().Unix())
	if err != nil {
		return 0, "", "", err
	}
	rate, _ = resolved.Rate.Float64()
	return rate, resolved.Source, resolved.Version, nil
}
