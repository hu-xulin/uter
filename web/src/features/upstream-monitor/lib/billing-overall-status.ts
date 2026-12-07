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
/**
 * 第 17 章管理端核验状态映射。前端禁止自行推导 PASS：
 * 所有状态都来自后端核验记录，未知值一律降级为 BLOCKED。
 */
export const BILLING_OVERALL_STATUS = {
  pending: 'PENDING',
  running: 'RUNNING',
  pass: 'PASS',
  passNormalized: 'PASS_NORMALIZED',
  costMismatch: 'COST_MISMATCH',
  billMismatch: 'BILL_MISMATCH',
  usageMismatch: 'USAGE_MISMATCH',
  priceMismatch: 'PRICE_MISMATCH',
  evidenceMissing: 'EVIDENCE_MISSING',
  upstreamUnverified: 'UPSTREAM_UNVERIFIED',
  blocked: 'BLOCKED',
  error: 'ERROR',
} as const

export type BillingOverallStatus =
  (typeof BILLING_OVERALL_STATUS)[keyof typeof BILLING_OVERALL_STATUS]

const PASS_STATES: ReadonlySet<string> = new Set([
  BILLING_OVERALL_STATUS.pass,
  BILLING_OVERALL_STATUS.passNormalized,
])

/** 只有后端明确给出的 PASS/PASS_NORMALIZED 才算通过。 */
export function isOverallStatusPass(status: string | undefined): boolean {
  return !!status && PASS_STATES.has(status)
}

/** 未知状态一律 BLOCKED，绝不默认 PASS。 */
export function normalizeOverallStatus(
  raw: string | undefined
): BillingOverallStatus {
  if (!raw) return BILLING_OVERALL_STATUS.blocked
  const status = raw.trim().toUpperCase()
  return Object.values(BILLING_OVERALL_STATUS).includes(
    status as BillingOverallStatus
  )
    ? (status as BillingOverallStatus)
    : BILLING_OVERALL_STATUS.blocked
}

/** L1/L2/L3 证据等级。显式联合类型，供后端契约与展示函数共同消费。 */
export type UpstreamEvidenceLevel = 'L1' | 'L2' | 'L3'

export const UPSTREAM_EVIDENCE_LEVEL: Record<
  'l1' | 'l2' | 'l3',
  UpstreamEvidenceLevel
> = {
  l1: 'L1',
  l2: 'L2',
  l3: 'L3',
} as const

/** 只有 L1 能证明上游实际扣费；L2/L3 一律不显示"已验证实际扣费"。 */
export function provesActualCharge(level: string | undefined): boolean {
  return level === UPSTREAM_EVIDENCE_LEVEL.l1
}

/** 证据等级展示标签键，供 i18n 使用，避免前端硬编码结论。 */
export function evidenceLevelLabelKey(level: string | undefined): string {
  switch (level) {
    case UPSTREAM_EVIDENCE_LEVEL.l1:
      return 'L1 · Upstream actual charge verified (request-level invoice)'
    case UPSTREAM_EVIDENCE_LEVEL.l2:
      return 'L2 · Account-level verification (not request-level)'
    case UPSTREAM_EVIDENCE_LEVEL.l3:
    default:
      return 'L3 · Theoretical cost only (not actual charge)'
  }
}
