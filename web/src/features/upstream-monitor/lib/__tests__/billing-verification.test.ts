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
import { describe, expect, it } from 'vitest'

import type { BillingVerificationChain } from '../../types'
import {
  billingChainFullyVerified,
  billingVerificationRows,
} from '../billing-verification'

const verifiedChain: BillingVerificationChain = {
  upstream_usage: { status: 'UPSTREAM_USAGE_VERIFIED', evidence_id: 'req-1' },
  uter_settlement: {
    status: 'UTER_SETTLEMENT_VERIFIED',
    evidence_id: 'req-1',
  },
  purchase_cost: {
    status: 'PURCHASE_COST_VERIFIED',
    evidence_id: 'purchase-v1',
  },
  supplier_invoice: {
    status: 'SUPPLIER_INVOICE_RECONCILED',
    evidence_id: 'invoice:9',
  },
  pricing_version: 'pv-1',
  purchase_version: 'purchase-v1',
  fully_verified: true,
}

describe('billing four-level verification contract', () => {
  it('requires all four exact statuses, not the backend boolean alone', () => {
    expect(billingChainFullyVerified(verifiedChain)).toBe(true)

    const forged: BillingVerificationChain = {
      ...verifiedChain,
      supplier_invoice: { status: 'SUPPLIER_INVOICE_UNRECONCILED' },
    }
    expect(billingChainFullyVerified(forged)).toBe(false)
  })

  it('fails closed when the chain is absent or partially unknown', () => {
    expect(billingChainFullyVerified(undefined)).toBe(false)

    const partial: BillingVerificationChain = {
      ...verifiedChain,
      purchase_cost: { status: 'SOMETHING_ELSE' },
      fully_verified: true,
    }
    expect(billingChainFullyVerified(partial)).toBe(false)
  })

  it('exposes four stable rows with explicit reasons for missing evidence', () => {
    const rows = billingVerificationRows(undefined)
    expect(rows.map((row) => row.key)).toEqual([
      'upstream_usage',
      'uter_settlement',
      'purchase_cost',
      'supplier_invoice',
    ])
    expect(rows.every((row) => row.verified === false)).toBe(true)
    expect(rows.every((row) => row.reason.length > 0)).toBe(true)

    const allRows = billingVerificationRows(verifiedChain)
    expect(allRows.every((row) => row.verified)).toBe(true)
    expect(allRows.find((row) => row.key === 'supplier_invoice')?.evidence).toBe(
      'invoice:9'
    )
  })
})
