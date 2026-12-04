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
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// FX source classes. A market reference rate, a payment settlement rate, an
// upstream account settlement rate and an operator-entered rate are NOT
// interchangeable; callers must record which one they are persisting. An
// operator-supplied rate can never be promoted to OFFICIAL by this layer.
const (
	FXSourceOfficial = "OFFICIAL"
	FXSourceProvider = "PROVIDER"
	FXSourceOperator = "OPERATOR"
	FXSourceLegacy   = "LEGACY"
)

// FXSourceLegacyFloatMigration marks a rate whose decimal value was recovered
// from a legacy float64 field. It is an approximation, NOT a restoration of
// the original precision, and must never be presented as verified source data.
const FXSourceLegacyFloatMigration = "legacy_float_migration"

// ValidFXSources is the allow-list for persisted rate provenance. OnConflict
// on the unique (pair, effective_at) key keeps the first writer authoritative.
var ValidFXSources = map[string]struct{}{
	FXSourceOfficial: {},
	FXSourceProvider: {},
	FXSourceOperator: {},
	FXSourceLegacy:   {},
}

func IsValidFXSource(source string) bool {
	_, ok := ValidFXSources[strings.ToUpper(strings.TrimSpace(source))]
	return ok
}

// BillingExchangeRate is one historical conversion rate into USD. Bills must
// be reproducible, so a rate is never overwritten: a new value is a new
// effective timestamp.
type BillingExchangeRate struct {
	Id            int64  `gorm:"primaryKey;autoIncrement"`
	BaseCurrency  string `gorm:"size:16;uniqueIndex:idx_billing_fx_rate,priority:1"`
	QuoteCurrency string `gorm:"size:16;uniqueIndex:idx_billing_fx_rate,priority:2"`
	// EffectiveAt is when the rate applies; CreatedAt is when it was recorded.
	EffectiveAt int64 `gorm:"uniqueIndex:idx_billing_fx_rate,priority:3;index"`
	// Rate is legacy compatibility only. New writes set it for old readers but
	// no new calculation path may read it as the source of truth.
	Rate float64
	// RateDecimal is the exact source of truth for all new calculations.
	RateDecimal string `gorm:"size:80"`
	Source      string `gorm:"size:128"`
	Version     string `gorm:"size:64"`
	CreatedAt   int64  `gorm:"index"`
}

func (BillingExchangeRate) TableName() string { return "billing_exchange_rates" }

// DecimalRate returns the exact rate. It prefers RateDecimal; it only falls
// back to the legacy float64 field when no decimal string is recorded, and a
// legacy-derived value must be treated as approximate (see
// FXSourceLegacyFloatMigration), never as restored original precision.
func (r BillingExchangeRate) DecimalRate() (decimal.Decimal, error) {
	if strings.TrimSpace(r.RateDecimal) != "" {
		rate, err := decimal.NewFromString(r.RateDecimal)
		if err != nil {
			return decimal.Zero, fmt.Errorf("invalid decimal FX rate: %w", err)
		}
		if !rate.IsPositive() {
			return decimal.Zero, errors.New("FX rate must be positive")
		}
		return rate, nil
	}
	if math.IsNaN(r.Rate) || math.IsInf(r.Rate, 0) || r.Rate <= 0 {
		return decimal.Zero, errors.New("legacy FX rate is invalid")
	}
	return decimal.NewFromFloat(r.Rate), nil
}

// IsLegacyFloat reports whether the exact value could only be recovered from
// the legacy float64 field. Used by migration reports to avoid claiming that
// original precision was restored.
func (r BillingExchangeRate) IsLegacyFloat() bool {
	return strings.TrimSpace(r.RateDecimal) == ""
}

// BillingExchangeRateVersion derives a stable version for one rate value.
// Kept for historical records only; new paths must use the Decimal version.
func BillingExchangeRateVersion(base, quote string, rate float64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s>%s:%.10f", strings.ToUpper(base), strings.ToUpper(quote), rate)))
	return fmt.Sprintf("%x", sum[:16])
}

// BillingExchangeRateVersionDecimal derives a stable version from a decimal
// rate. decimal.Decimal.String() normalizes trailing zeros, so 7.2 and
// 7.200000 share a version while 7.200001 differs. Direction is part of the
// material, so CNY>USD and USD>CNY never collide.
func BillingExchangeRateVersionDecimal(base, quote string, rate decimal.Decimal) string {
	material := strings.ToUpper(strings.TrimSpace(base)) +
		">" +
		strings.ToUpper(strings.TrimSpace(quote)) +
		":" +
		rate.String()
	sum := sha256.Sum256([]byte(material))
	return fmt.Sprintf("%x", sum[:16])
}

// SaveBillingExchangeRateDecimal records one exact rate. Duplicate
// (pair, effective_at) is ignored so the first writer stays authoritative:
// two concurrent sync tasks cannot create two different rates for the same
// business moment. The float64 Rate is populated only for legacy readers.
func SaveBillingExchangeRateDecimal(
	base string,
	quote string,
	effectiveAt int64,
	rate decimal.Decimal,
	source string,
) error {
	if DB == nil {
		return errors.New("database unavailable")
	}
	base = strings.ToUpper(strings.TrimSpace(base))
	quote = strings.ToUpper(strings.TrimSpace(quote))
	source = strings.ToUpper(strings.TrimSpace(source))

	if base == "" || quote == "" {
		return errors.New("currency pair is required")
	}
	if base == quote {
		return errors.New("identity exchange rate must not be stored as a market rate")
	}
	if !rate.IsPositive() {
		return errors.New("FX rate must be positive")
	}
	if !IsValidFXSource(source) {
		return fmt.Errorf("FX source %q is not in the allow-list", source)
	}
	if effectiveAt <= 0 {
		return errors.New("FX effective time is required")
	}

	legacyRate, _ := rate.Float64()
	row := BillingExchangeRate{
		BaseCurrency:  base,
		QuoteCurrency: quote,
		EffectiveAt:   effectiveAt,
		Rate:          legacyRate,
		RateDecimal:   rate.String(),
		Source:        source,
		Version:       BillingExchangeRateVersionDecimal(base, quote, rate),
		CreatedAt:     time.Now().Unix(),
	}
	return DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
}

// SaveBillingExchangeRate records one rate. A duplicate (same currency pair and
// effective time) is ignored so the first record stays authoritative.
func SaveBillingExchangeRate(rate BillingExchangeRate) error {
	if DB == nil {
		return nil
	}
	rate.BaseCurrency = strings.ToUpper(strings.TrimSpace(rate.BaseCurrency))
	rate.QuoteCurrency = strings.ToUpper(strings.TrimSpace(rate.QuoteCurrency))
	if rate.BaseCurrency == "" || rate.QuoteCurrency == "" || rate.Rate <= 0 {
		return nil
	}
	if rate.Version == "" {
		rate.Version = BillingExchangeRateVersion(rate.BaseCurrency, rate.QuoteCurrency, rate.Rate)
	}
	if rate.CreatedAt == 0 {
		rate.CreatedAt = time.Now().Unix()
	}
	return DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&rate).Error
}

// LatestBillingExchangeRate returns the newest rate effective at or before
// asOf. asOf <= 0 means "latest recorded".
func LatestBillingExchangeRate(base, quote string, asOf int64) (*BillingExchangeRate, error) {
	if DB == nil {
		return nil, gorm.ErrRecordNotFound
	}
	query := DB.Where("base_currency = ? AND quote_currency = ?",
		strings.ToUpper(strings.TrimSpace(base)), strings.ToUpper(strings.TrimSpace(quote)))
	if asOf > 0 {
		query = query.Where("effective_at <= ?", asOf)
	}
	var rate BillingExchangeRate
	if err := query.Order("effective_at desc, id desc").First(&rate).Error; err != nil {
		return nil, err
	}
	return &rate, nil
}
