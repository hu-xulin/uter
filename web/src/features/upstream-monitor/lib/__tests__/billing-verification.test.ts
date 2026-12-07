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
  billingStageRows,
  billingStagesPass,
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
    expect(
      allRows.find((row) => row.key === 'supplier_invoice')?.evidence
    ).toBe('invoice:9')
  })
})

describe('billing stage view (第 6 章)', () => {
  const stageSet = {
    usage: {
      stage: 'BILLING_STAGE_1_USAGE',
      status: 'PASS' as const,
      evidence_id: 'req-1',
    },
    cost_calculation: {
      stage: 'BILLING_STAGE_2_COST_CALCULATION',
      status: 'PASS' as const,
    },
    provider_invoice: {
      stage: 'BILLING_STAGE_3_PROVIDER_INVOICE',
      status: 'NOT_VERIFIED' as const,
      reason: 'no supplier invoice row',
    },
    uter_user_bill: {
      stage: 'BILLING_STAGE_4_UTER_USER_BILL',
      status: 'NOT_VERIFIED' as const,
    },
    aggregate: 'NOT_VERIFIED' as const,
  }

  it('只透传后端阶段结论，不本地推导通过', () => {
    const rows = billingStageRows(stageSet)
    expect(rows.map((row) => row.stage)).toEqual([
      'BILLING_STAGE_1_USAGE',
      'BILLING_STAGE_2_COST_CALCULATION',
      'BILLING_STAGE_3_PROVIDER_INVOICE',
      'BILLING_STAGE_4_UTER_USER_BILL',
    ])
    expect(rows[2].status).toBe('NOT_VERIFIED')
    expect(rows[2].passed).toBe(false)
    expect(rows[2].reason).toBe('no supplier invoice row')
    expect(billingStagesPass(stageSet)).toBe(false)
  })

  it('旧报告没有 billing_stages 时不得显示任何通过', () => {
    const rows = billingStageRows(undefined)
    expect(rows).toHaveLength(4)
    expect(rows.every((row) => row.status === 'BLOCKED' && !row.passed)).toBe(
      true
    )
    expect(billingStagesPass(undefined)).toBe(false)
  })

  it('未知状态按 BLOCKED 展示，不得当作通过', () => {
    const rows = billingStageRows({
      ...stageSet,
      usage: { stage: 'BILLING_STAGE_1_USAGE', status: 'SOMETHING' as never },
    })
    expect(rows[0].status).toBe('BLOCKED')
    expect(rows[0].passed).toBe(false)
  })

  it('聚合状态只认后端 aggregate，不用四阶段自行拼装', () => {
    expect(billingStagesPass({ ...stageSet, aggregate: 'PASS' })).toBe(true)
    expect(billingStagesPass({ ...stageSet, aggregate: 'NOT_VERIFIED' })).toBe(
      false
    )
  })
})
