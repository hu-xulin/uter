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
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

const WEB = process.cwd()
const DOCS = join(WEB, '..', 'docs')
const REPO = join(WEB, '..')
const readWeb = (rel: string) => readFileSync(join(WEB, rel), 'utf8')
const readDocs = (rel: string) => readFileSync(join(DOCS, rel), 'utf8')

const HEAD = 'fa5e1d5269f90490c17b500aa0c29bb19c022027'

/**
 * UDS8 唯一性守卫。
 *
 * 旧版本设计系统及其兼容层证据已彻底删除。这些断言锁定两类真实结果：
 *   ① 所有旧版本证据文件确实不存在（负向存在性守卫，fail-closed）；
 *   ② UDS8 自身迁移成果仍然存续：CM-06 令牌化、字体别名清理、
 *      173 组例外采纳为 UDS8_ADOPTED、签名凭证预填且不再引用已删证据。
 */
describe('UDS8 唯一性守卫', () => {
  const theme = readWeb('src/styles/theme.css')

  it('CM-06 输入框边框在 Light / Dark 都接入 UDS8 令牌', () => {
    const matches = theme.match(
      /--input:\s*var\(\s*--ds-color-border-input\s*\)/g
    )
    expect(matches).toHaveLength(2)
    expect(theme).not.toContain('#45465f')
    expect(theme).not.toContain('CM-06 ISOLATE')
  })

  it('font-sans / font-manrope 历史别名已删除', () => {
    expect(theme).not.toMatch(/--font-sans\s*:/)
    expect(theme).not.toMatch(/--font-manrope\s*:/)
    expect(theme).toMatch(/--font-inter:\s*var\(--font-ui\)/)
  })

  it('四处调用改用 UDS8 唯一字体工具类 font-ui', () => {
    const files = [
      'src/features/home/components/hero-terminal-demo.tsx',
      'src/features/task-plugins/components/plugin-endpoints.tsx',
      'src/features/channels/components/dialogs/advanced-custom-editor-dialog.tsx',
      'src/components/ui/kbd.tsx',
    ]
    for (const file of files) {
      const src = readWeb(file)
      expect(src, file).not.toContain('font-sans')
      expect(src, file).toContain('font-ui')
    }
  })

  it('173 组例外全部切换为 UDS8_ADOPTED 且保留原始理由', () => {
    const data = JSON.parse(
      readDocs('design-system/audit/comprehensive/decision-execution.json')
    ) as {
      ownerDirective?: { targetHead?: string }
      results: Array<{
        previousStatus?: string
        status: string
        decision?: string
        originalAction?: string
      }>
      totals: { statusCounts: Record<string, number> }
    }

    expect(data.ownerDirective?.targetHead).toBe(HEAD)
    const adopted = data.results.filter(
      (x) => x.previousStatus === 'REGISTERED_EXCEPTION'
    )
    expect(adopted).toHaveLength(173)
    expect(
      adopted.every(
        (x) =>
          x.status === 'UDS8_ADOPTED' &&
          x.decision === 'MIGRATE_UDS8' &&
          !!x.originalAction
      )
    ).toBe(true)
    expect(data.totals.statusCounts.REGISTERED_EXCEPTION).toBe(0)
    expect(data.totals.statusCounts.UDS8_ADOPTED).toBe(173)
  })

  it('EX-005 决议证据指向当前工作树真实存在的文件', () => {
    const registry = JSON.parse(
      readDocs('design-system/EXCEPTION-REGISTRY.json')
    ) as {
      items: Array<{
        id: string
        status: string
        action?: string
        evidence?: string
        decision?: { groups?: number; registeredExceptionRemaining?: number }
      }>
    }
    const ex005 = registry.items.find((x) => x.id === 'EX-005')
    expect(ex005?.status).toBe('RESOLVED')
    expect(ex005?.action).toBe('MIGRATE_TO_UDS8')
    expect(ex005?.evidence).toBe(
      'docs/design-system/audit/comprehensive/decision-execution.json'
    )
    expect(existsSync(join(REPO, String(ex005?.evidence ?? '')))).toBe(true)
    expect(ex005?.decision?.groups).toBe(173)
    expect(ex005?.decision?.registeredExceptionRemaining).toBe(0)
  })

  it('签名凭证只留下姓名输入与手写画布，其余字段已预填', () => {
    const html = readDocs('design-system/audit/UDS8-SIGNATURE-CREDENTIAL.html')
    expect(html.match(/<input\b/g) ?? []).toHaveLength(1)
    expect(html).toContain('<canvas id="sig"')
    expect(html).toContain(HEAD)
    expect(html).toContain('component_evidence:{verified:65,total:65')
    expect(html).toContain('registeredExceptions:173,uds8Adopted:173')
  })

  it('旧版本退役证据文件均已删除', () => {
    const removed = [
      'docs/adr/0002-preserve-uds-3-runtime-compatibility-boundary.md',
      'docs/design-system/audit/UDS8-RETIREMENT-EXECUTION-EVIDENCE.md',
      'docs/design-system/audit/UDS8-RETIREMENT-COMPARISON.html',
      'docs/design-system/audit/UDS8-FINAL-DECISION-AND-SIGNATURE.html',
      'docs/design-system/audit/UDS8-UDS3-COMPATIBILITY-RETIREMENT-REPORT.md',
      'docs/design-system/audit/uds8-legacy-reference-report.json',
      'docs/design-system/audit/UDS8-FULL-PROJECT-CLEANUP-REPORT.md',
      'docs/design-system/audit/UDS8-FULL-SITE-MIGRATION-REPORT.md',
      'docs/design-system/audit/PHASE6-MIGRATION-EVIDENCE.md',
    ]
    for (const rel of removed) {
      expect(existsSync(join(REPO, rel)), rel).toBe(false)
    }
  })

  it('签名凭证与接受记录不再引用已删除的退役证据', () => {
    const html = readDocs('design-system/audit/UDS8-SIGNATURE-CREDENTIAL.html')
    expect(html).not.toContain('UDS8-RETIREMENT-EXECUTION-EVIDENCE')
    const sig = JSON.parse(
      readDocs('design-system/audit/UDS8-FINAL-ACCEPTANCE-SIGNATURE.json')
    ) as { uds8_adoption?: { evidence?: string } }
    const evidencePath = sig.uds8_adoption?.evidence
    expect(evidencePath).toBe(
      'docs/design-system/audit/comprehensive/decision-execution.json'
    )
    expect(existsSync(join(REPO, String(evidencePath ?? '')))).toBe(true)
  })
})
