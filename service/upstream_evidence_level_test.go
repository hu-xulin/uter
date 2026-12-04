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
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestResolveUpstreamEvidenceLevel 覆盖第 17 章 17.5.1 的三级证据判定与
// "禁止把 L3 理论成本冒充实际扣费验证成功"的硬约束。
func TestResolveUpstreamEvidenceLevel(t *testing.T) {
	tests := []struct {
		name string
		in   EvidenceLevelInput
		want UpstreamEvidenceLevel
	}{
		{
			name: "L1 requires request link authorization and reconciled invoice",
			in: EvidenceLevelInput{
				InvoiceLineLinked: true, AccountAuthorized: true,
				InvoiceStatus: BillingVerifySupplierInvoiceReconciled,
			},
			want: EvidenceLevelL1,
		},
		{
			name: "linked invoice without authorization downgrades to L3",
			in: EvidenceLevelInput{
				InvoiceLineLinked: true, InvoiceStatus: BillingVerifySupplierInvoiceReconciled,
			},
			want: EvidenceLevelL3,
		},
		{
			name: "linked invoice not reconciled downgrades to L3",
			in: EvidenceLevelInput{
				InvoiceLineLinked: true, AccountAuthorized: true,
				InvoiceStatus: BillingVerifySupplierInvoiceUnreconciled,
			},
			want: EvidenceLevelL3,
		},
		{
			name: "L2 account level only",
			in: EvidenceLevelInput{
				AccountLevelOnly: true, AccountAuthorized: true,
				InvoiceStatus: BillingVerifySupplierInvoiceUnreconciled,
			},
			want: EvidenceLevelL2,
		},
		{
			name: "empty input is L3",
			in:   EvidenceLevelInput{},
			want: EvidenceLevelL3,
		},
		{
			name: "theory only is L3",
			in: EvidenceLevelInput{
				InvoiceStatus: BillingVerifySupplierInvoiceUnreconciled,
			},
			want: EvidenceLevelL3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ResolveUpstreamEvidenceLevel(tt.in))
		})
	}
}

// TestEvidenceLevelProvesActualCharge 锁定只有 L1 能证明实际扣费。
func TestEvidenceLevelProvesActualCharge(t *testing.T) {
	assert.True(t, EvidenceLevelL1.ProvesActualCharge())
	assert.False(t, EvidenceLevelL2.ProvesActualCharge())
	assert.False(t, EvidenceLevelL3.ProvesActualCharge())
	assert.Contains(t, EvidenceLevelL3.DisplayLabel(), "非实际扣费")
	assert.NotContains(t, EvidenceLevelL2.DisplayLabel(), "已验证实际扣费")
}
