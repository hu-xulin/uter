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
const TYPES = join(SRC, 'features/upstream-monitor/types.ts')

describe('monitor report usage quality evidence (§14.3/§14.9)', () => {
  const detail = readFileSync(REPORT_DETAIL, 'utf8')
  const types = readFileSync(TYPES, 'utf8')

  it('BillingReconciliation exposes usage_quality as optional string', () => {
    expect(types).toMatch(/usage_quality\?: string/)
  })

  it('detail renders usage quality with a stable test id', () => {
    expect(detail).toContain("data-testid='usage-quality'")
    expect(detail).toContain('report.billing.usage_quality')
  })

  it('only VERIFIED is shown without the incomplete-evidence warning', () => {
    // 非 VERIFIED 必须追加明确提示，禁止用绿色 PASS 掩盖 PARTIAL/MISSING 等。
    expect(detail).toMatch(/usage_quality === 'VERIFIED'/)
    expect(detail).toContain(
      "t('Usage evidence is incomplete, not a full billing check')"
    )
  })

  it('does not fabricate a PASS label from usage quality alone', () => {
    // 该字段只作为证据展示，不得直接映射成 PASS 文本。
    const match = detail.match(/data-testid='usage-quality'[\s\S]{0,600}/)
    expect(match).toBeTruthy()
    expect(match?.[0]).not.toMatch(/\bt\('Passed'\)|\bt\('PASS'\)/)
  })
})
