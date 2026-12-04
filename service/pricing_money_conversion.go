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
	"strings"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/model"
)

// MoneyConversionResult records every dimension required to reproduce an FX
// conversion later: original amount/currency, converted amount/currency, and
// the full FX snapshot (rate, source, version, effective/converted time).
type MoneyConversionResult struct {
	OriginalAmount   model.Money `json:"original_amount"`
	OriginalCurrency string      `json:"original_currency"`

	ConvertedAmount   model.Money `json:"converted_amount"`
	ConvertedCurrency string      `json:"converted_currency"`

	FXRate    string `json:"fx_rate"`
	FXSource  string `json:"fx_source"`
	FXVersion string `json:"fx_version"`

	FXEffectiveAt int64 `json:"fx_effective_at"`
	ConvertedAt   int64 `json:"converted_at"`
}

// ConvertMoneyToUSD converts an exact amount using a fully resolved FX
// snapshot. Currency codes are normalized; a mismatched pair, missing source,
// missing version or missing effective time fails closed instead of quietly
// producing a plausible-looking number.
func ConvertMoneyToUSD(original model.Money, currency string, fx ResolvedExchangeRate) (MoneyConversionResult, error) {
	if original.IsNegative() {
		return MoneyConversionResult{}, errors.New("negative amount is not allowed")
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		return MoneyConversionResult{}, errors.New("source currency is required")
	}
	if strings.ToUpper(strings.TrimSpace(fx.BaseCurrency)) != currency ||
		strings.ToUpper(strings.TrimSpace(fx.QuoteCurrency)) != "USD" {
		return MoneyConversionResult{}, errors.New("FX currency pair mismatch")
	}
	if !fx.Rate.IsPositive() {
		return MoneyConversionResult{}, errors.New("FX rate must be positive")
	}
	if strings.TrimSpace(fx.Source) == "" {
		return MoneyConversionResult{}, errors.New("FX source is required")
	}
	if strings.TrimSpace(fx.Version) == "" {
		return MoneyConversionResult{}, errors.New("FX version is required")
	}
	if fx.EffectiveAt <= 0 {
		return MoneyConversionResult{}, errors.New("FX effective time is required")
	}

	converted := model.MoneyFromDecimal(original.Decimal().Mul(fx.Rate))
	return MoneyConversionResult{
		OriginalAmount:    original,
		OriginalCurrency:  currency,
		ConvertedAmount:   converted,
		ConvertedCurrency: "USD",
		FXRate:            fx.Rate.String(),
		FXSource:          fx.Source,
		FXVersion:         fx.Version,
		FXEffectiveAt:     fx.EffectiveAt,
		ConvertedAt:       fx.ResolvedAt,
	}, nil
}

// ConvertUSDToCurrency converts an exact USD amount into a target currency
// with an explicit USD→target rate. The caller must supply a rate whose
// direction matches the target currency; this function never infers a
// direction from an unlabeled number.
func ConvertUSDToCurrency(original model.Money, targetCurrency string, usdToTarget decimal.Decimal) (model.Money, error) {
	targetCurrency = strings.ToUpper(strings.TrimSpace(targetCurrency))
	if targetCurrency == "" {
		return model.Money{}, errors.New("target currency is required")
	}
	if !usdToTarget.IsPositive() {
		return model.Money{}, errors.New("conversion rate must be positive")
	}
	return model.MoneyFromDecimal(original.Decimal().Mul(usdToTarget)), nil
}
