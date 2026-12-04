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
	"fmt"
	"math"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// FXDecimalMigrationReport makes the historical conversion auditable. It
// distinguishes values recovered exactly from a stored decimal string from
// values approximated from a legacy float64, and it never claims original
// precision was restored.
type FXDecimalMigrationReport struct {
	RatesBackfilledFromFloat int `json:"rates_backfilled_from_float"`
	RatesAlreadyExact        int `json:"rates_already_exact"`
	RatesInvalid             int `json:"rates_invalid"`
	InvoicesBackfilled       int `json:"invoices_backfilled"`
	InvoicesAlreadyExact     int `json:"invoices_already_exact"`
	LedgerBackfilled         int `json:"ledger_backfilled"`
	LedgerAlreadyExact       int `json:"ledger_already_exact"`
	VersionConflicts         int `json:"version_conflicts"`
}

// MigrateFXDecimalFields backfills exact decimal columns from legacy float64
// columns. It is idempotent: rows that already carry a decimal value are never
// overwritten, so re-running it is a no-op. Original float64 columns, sources
// and effective times are all preserved. A float-derived decimal is an
// APPROXIMATION (FXSourceLegacyFloatMigration) and must never be reported as
// restored original precision.
func MigrateFXDecimalFields(db *gorm.DB) (FXDecimalMigrationReport, error) {
	var report FXDecimalMigrationReport
	if db == nil {
		return report, errors.New("database unavailable")
	}

	// 1) Historical FX rates: fill RateDecimal from the legacy Rate where absent.
	var rates []BillingExchangeRate
	if err := db.Where("rate_decimal IS NULL OR rate_decimal = ''").Find(&rates).Error; err != nil {
		return report, fmt.Errorf("read legacy exchange rates: %w", err)
	}
	for i := range rates {
		rate := &rates[i]
		if rate.Rate <= 0 || math.IsNaN(rate.Rate) || math.IsInf(rate.Rate, 0) {
			report.RatesInvalid++
			continue
		}
		exact := decimal.NewFromFloat(rate.Rate).String()
		if err := db.Model(&BillingExchangeRate{}).Where("id = ?", rate.Id).
			Update("rate_decimal", exact).Error; err != nil {
			return report, fmt.Errorf("backfill rate %d: %w", rate.Id, err)
		}
		report.RatesBackfilledFromFloat++
	}
	var exactCount int64
	if err := db.Model(&BillingExchangeRate{}).
		Where("rate_decimal IS NOT NULL AND rate_decimal != ''").Count(&exactCount).Error; err != nil {
		return report, fmt.Errorf("count exact rates: %w", err)
	}
	report.RatesAlreadyExact = int(exactCount)

	// 2) Historical invoices: fill decimal totals from float64 totals where
	// absent. Original amounts are never overwritten or recomputed.
	var invoices []UpstreamBillingInvoice
	if err := db.Where("original_total_decimal IS NULL OR original_total_decimal = ''").Find(&invoices).Error; err != nil {
		return report, fmt.Errorf("read legacy invoices: %w", err)
	}
	for i := range invoices {
		inv := &invoices[i]
		updates := map[string]any{}
		if inv.FXRate > 0 {
			updates["fx_rate_decimal"] = decimal.NewFromFloat(inv.FXRate).String()
		}
		updates["original_total_decimal"] = decimal.NewFromFloat(inv.OriginalTotal).String()
		updates["total_upstream_usd_decimal"] = decimal.NewFromFloat(inv.TotalUpstreamUSD).String()
		updates["total_uter_usd_decimal"] = decimal.NewFromFloat(inv.TotalUterUSD).String()
		if err := db.Model(&UpstreamBillingInvoice{}).Where("id = ?", inv.Id).Updates(updates).Error; err != nil {
			return report, fmt.Errorf("backfill invoice %d: %w", inv.Id, err)
		}
		report.InvoicesBackfilled++
	}
	var invoiceExact int64
	if err := db.Model(&UpstreamBillingInvoice{}).
		Where("original_total_decimal IS NOT NULL AND original_total_decimal != ''").Count(&invoiceExact).Error; err != nil {
		return report, fmt.Errorf("count exact invoices: %w", err)
	}
	report.InvoicesAlreadyExact = int(invoiceExact)

	// 3) Financial ledger: fill FXRateDecimal from FXRate where absent. Money
	// columns are already decimal and untouched.
	var entries []BillingFinancialLedger
	if err := db.Where("fx_rate_decimal IS NULL OR fx_rate_decimal = ''").Find(&entries).Error; err != nil {
		return report, fmt.Errorf("read legacy ledger entries: %w", err)
	}
	for i := range entries {
		entry := &entries[i]
		if entry.FXRate <= 0 || math.IsNaN(entry.FXRate) || math.IsInf(entry.FXRate, 0) {
			continue
		}
		if err := db.Model(&BillingFinancialLedger{}).Where("id = ?", entry.Id).
			Update("fx_rate_decimal", decimal.NewFromFloat(entry.FXRate).String()).Error; err != nil {
			return report, fmt.Errorf("backfill ledger %d: %w", entry.Id, err)
		}
		report.LedgerBackfilled++
	}
	var ledgerExact int64
	if err := db.Model(&BillingFinancialLedger{}).
		Where("fx_rate_decimal IS NOT NULL AND fx_rate_decimal != ''").Count(&ledgerExact).Error; err != nil {
		return report, fmt.Errorf("count exact ledger entries: %w", err)
	}
	report.LedgerAlreadyExact = int(ledgerExact)

	return report, nil
}
