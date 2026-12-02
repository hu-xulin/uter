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
import type { BillingVerificationChain } from '../types'

export const BILLING_VERIFICATION_STATUS = {
  upstreamUsageVerified: 'UPSTREAM_USAGE_VERIFIED',
  utterSettlementVerified: 'UTER_SETTLEMENT_VERIFIED',
  purchaseCostVerified: 'PURCHASE_COST_VERIFIED',
  supplierInvoiceReconciled: 'SUPPLIER_INVOICE_RECONCILED',
} as const

type LevelKey =
  | 'upstream_usage'
  | 'uter_settlement'
  | 'purchase_cost'
  | 'supplier_invoice'

const LEVELS: ReadonlyArray<{
  key: LevelKey
  labelKey: string
  expected: string
  blockedReason: string
}> = [
  {
    key: 'upstream_usage',
    labelKey: 'Upstream usage',
    expected: BILLING_VERIFICATION_STATUS.upstreamUsageVerified,
    blockedReason: 'Same-request usage evidence is missing',
  },
  {
    key: 'uter_settlement',
    labelKey: 'Uter settlement',
    expected: BILLING_VERIFICATION_STATUS.utterSettlementVerified,
    blockedReason: 'Settled deduction voucher is missing',
  },
  {
    key: 'purchase_cost',
    labelKey: 'Purchase cost',
    expected: BILLING_VERIFICATION_STATUS.purchaseCostVerified,
    blockedReason: 'Verified frozen purchase cost is missing',
  },
  {
    key: 'supplier_invoice',
    labelKey: 'Supplier invoice',
    expected: BILLING_VERIFICATION_STATUS.supplierInvoiceReconciled,
    blockedReason: 'Matched supplier invoice line is missing',
  },
]

/**
 * 四级状态只认精确字符串，不信任 fully_verified 布尔值。旧报告没有该字段
 * 时也必须返回 false，避免历史数据被误显示为完整验证成功。
 */
export function billingChainFullyVerified(
  chain: BillingVerificationChain | undefined
): boolean {
  if (!chain) return false
  return LEVELS.every((level) => chain[level.key]?.status === level.expected)
}

export function billingVerificationRows(
  chain: BillingVerificationChain | undefined
): Array<{
  key: LevelKey
  labelKey: string
  status: string
  verified: boolean
  reason: string
  evidence: string
}> {
  return LEVELS.map((level) => {
    const entry = chain?.[level.key]
    const verified = entry?.status === level.expected
    return {
      key: level.key,
      labelKey: level.labelKey,
      status: entry?.status ?? 'UNKNOWN',
      verified,
      reason: verified ? '' : entry?.reason || level.blockedReason,
      evidence: entry?.evidence_id || '',
    }
  })
}
