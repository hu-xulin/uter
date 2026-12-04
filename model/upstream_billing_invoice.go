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
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UpstreamBillingInvoice is one imported supplier invoice period. Rows holds
// the matched/unmatched detail as JSON so the audit trail stays complete
// without a second relational table.
type UpstreamBillingInvoice struct {
	Id        int64  `gorm:"primaryKey;autoIncrement"`
	ChannelId int    `gorm:"index"`
	Provider  string `gorm:"size:64"`
	Period    string `gorm:"size:64"`
	Currency  string `gorm:"size:16"`
	// Fingerprint is the stable identity of the supplier document. It is derived
	// from provider/channel/supplier account/invoice number/period/currency and
	// a hash of the raw rows, NEVER from the database auto-increment id, so a
	// re-import of the same invoice cannot book the same money twice. Pointer
	// keeps historical rows (NULL) backward compatible with the unique index.
	Fingerprint *string `gorm:"size:64;uniqueIndex:idx_supplier_invoice_identity"`
	// FXRate converts OriginalTotal (supplier currency) into TotalUpstreamUSD.
	// FXSource/FXVersion record where the rate came from and its historical
	// entry, so the conversion can be reproduced later.
	FXRate    float64
	FXSource  string `gorm:"size:128"`
	FXVersion string `gorm:"size:64"`
	// Exact decimal fields are the source of truth for all new reconciliation,
	// profit and cost verification. The float64 fields above are kept only for
	// legacy display compatibility; new paths must never read them as truth.
	FXRateDecimal           string `gorm:"size:80"`
	OriginalTotalDecimal    string `gorm:"size:80"`
	TotalUpstreamUSDDecimal string `gorm:"size:80"`
	TotalUterUSDDecimal     string `gorm:"size:80"`
	// OriginalTotal keeps the supplier's own amount so the conversion can be
	// re-audited.
	OriginalTotal   float64
	SupplierAccount string `gorm:"size:128"`
	InvoiceNumber   string `gorm:"size:128"`
	Source          string `gorm:"size:255"`
	Note            string `gorm:"size:255"`
	// 成本验证证据：只有操作员取得真实账户授权并录入余额变化时才有值。
	// 它们不参与发票身份指纹，但监测链必须能读回，才能把 BLOCKED 与VERIFIED 区分开。
	CostVerificationAuthorized bool
	BalanceDeltaUSD            float64
	TotalUpstreamUSD           float64
	TotalUterUSD               float64
	Matched                    int
	Mismatched                 int
	Unmatched                  int
	Unsupported                int
	Rows                       string `gorm:"type:text"`
	CreatedAt                  int64  `gorm:"index"`
}

func (UpstreamBillingInvoice) TableName() string { return "upstream_billing_invoices" }

func SaveUpstreamBillingInvoice(invoice *UpstreamBillingInvoice) error {
	if invoice.CreatedAt == 0 {
		invoice.CreatedAt = time.Now().Unix()
	}
	return DB.Create(invoice).Error
}

// GetUpstreamBillingInvoiceByFingerprint finds an already imported supplier
// document by its stable identity. A NULL fingerprint (historical rows) never
// matches, so legacy data cannot collide with a newly keyed import.
func GetUpstreamBillingInvoiceByFingerprint(channelID int, fingerprint string) (*UpstreamBillingInvoice, error) {
	if DB == nil || strings.TrimSpace(fingerprint) == "" {
		return nil, nil
	}
	var invoice UpstreamBillingInvoice
	err := DB.Where("channel_id = ? AND fingerprint = ?", channelID, fingerprint).
		First(&invoice).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &invoice, nil
}

// SaveUpstreamBillingInvoiceWithLedger persists the imported invoice and its
// financial ledger entry in ONE transaction. The ledger insert uses a
// redundant OnConflict(DoNothing) on the stable EntryKey as a second, racing
// import guard; a real write failure rolls the invoice back so the caller can
// never observe "import succeeded" with no money booked.
func SaveUpstreamBillingInvoiceWithLedger(invoice *UpstreamBillingInvoice, entry BillingFinancialLedger) error {
	if DB == nil {
		return errors.New("database unavailable")
	}
	now := time.Now().Unix()
	if invoice.CreatedAt == 0 {
		invoice.CreatedAt = now
	}
	if entry.CreatedAt == 0 {
		entry.CreatedAt = now
	}
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(invoice).Error; err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&entry).Error
	})
}

func ListUpstreamBillingInvoices(channelId, limit int) ([]UpstreamBillingInvoice, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var rows []UpstreamBillingInvoice
	err := DB.Where("channel_id = ?", channelId).Order("id desc").Limit(limit).Find(&rows).Error
	return rows, err
}

func GetUpstreamBillingInvoice(channelId int, id int64) (*UpstreamBillingInvoice, error) {
	var invoice UpstreamBillingInvoice
	err := DB.Where("channel_id = ? AND id = ?", channelId, id).First(&invoice).Error
	if err != nil {
		return nil, err
	}
	return &invoice, nil
}
