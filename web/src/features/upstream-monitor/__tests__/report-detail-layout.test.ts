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
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

const SRC = join(process.cwd(), 'src')
const REPORT_DETAIL = join(
  SRC,
  'features/upstream-monitor/components/upstream-monitor-report-detail.tsx'
)
// 钱包页是布局真源：页面壳、内容宽度与区块间距都由它定义。
const WALLET_LAYOUT = join(
  SRC,
  'features/profile/components/personal-page-layout.tsx'
)

const WIDTH_CLASSES = ['mx-auto', 'w-full', 'max-w-7xl']
const GAP_CLASSES = ['gap-4', 'sm:gap-5']

describe('monitor report detail layout matches wallet page', () => {
  const wallet = readFileSync(WALLET_LAYOUT, 'utf8')
  const detail = readFileSync(REPORT_DETAIL, 'utf8')

  it('wallet page is the width and gap source of truth', () => {
    for (const cls of [...WIDTH_CLASSES, ...GAP_CLASSES]) {
      expect(wallet).toContain(cls)
    }
  })

  it('uses SectionPageLayout as the page shell', () => {
    expect(detail).toContain('<SectionPageLayout')
    expect(detail).toContain('<SectionPageLayout.Content>')
  })

  it('main content container reuses wallet width and gap classes', () => {
    const match = detail.match(/<div className='([^']*max-w-7xl[^']*)'>/)
    if (!match) throw new Error('main content container not found')
    const classes = match[1].split(/\s+/)
    for (const cls of [...WIDTH_CLASSES, ...GAP_CLASSES]) {
      expect(classes).toContain(cls)
    }
  })

  it('renders every data section inside a TitledCard', () => {
    // 概览、维度得分、探针结果、实测指标、历史记录共五个区块。
    expect(detail.match(/<TitledCard\b/g)?.length ?? 0).toBeGreaterThanOrEqual(
      5
    )
  })

  it('does not keep the loose bare spacing root', () => {
    expect(detail).not.toContain("className='space-y-6'")
  })

  it('renders the four-level chain from exact statuses, not the backend boolean', () => {
    expect(detail).toContain('billingChainFullyVerified(verification)')
    expect(detail).toContain('billingVerificationRows(verification)')
    expect(detail).not.toContain('verification.fully_verified')
    expect(detail).toContain("t('Full chain verification')")
  })

  it('marks shared-engine derivation as not independently verified', () => {
    expect(detail).toContain('report.billing.derivation')
    expect(detail).toContain("report.billing.derivation === 'SHARED_ENGINE'")
    expect(detail).toContain(
      "t('Shared engine result is not independently verified')"
    )
  })

  it('renders the cost-verification three-way reconciliation', () => {
    expect(detail).toContain('report.billing?.cost_verification')
    expect(detail).toContain('costVerification.outcome')
    expect(detail).toContain("t('Cost verification')")
    expect(detail).toContain("t('Task status')")
    expect(detail).toContain("t('Theoretical vs bill')")
    expect(detail).toContain("t('Bill vs balance')")
    expect(detail).toContain("t('Usage vs bill')")
  })

  it('shows the frozen model fallback evidence on the billing card', () => {
    expect(detail).toContain(
      'formatModelFallback(report.billing.model_fallback)'
    )
    expect(detail).toContain("t('Model fallback')")
  })

  it('shows the per-dimension six-state verdict instead of a single model-level result', () => {
    expect(detail).toContain('report.dimension_verdicts')
    expect(detail).toContain('verdictByDimension.get(dimension.key)')
  })

  it('renders per-dimension price_version so pricing drift is traceable', () => {
    // 审计 §3.4：price_version 曾只有 types 声明、零渲染。
    expect(detail).toContain('priceVersionByDimension')
    expect(detail).toContain('item.price_version')
    expect(detail).toContain("id: 'price_version'")
    expect(detail).toContain("t('Price version')")
  })
})
