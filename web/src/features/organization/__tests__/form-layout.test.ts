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
const ORG_INDEX = join(SRC, 'features/organization/index.tsx')
const SYSTEM_INFO_SECTION = join(
  SRC,
  'features/system-settings/general/system-info-section.tsx'
)
const SETTINGS_FORM_LAYOUT = join(
  SRC,
  'features/system-settings/components/settings-form-layout.tsx'
)

describe('organization create form follows the system settings form contract', () => {
  const org = readFileSync(ORG_INDEX, 'utf8')
  const systemInfo = readFileSync(SYSTEM_INFO_SECTION, 'utf8')

  it('reuses the same form layout primitives as the system information section', () => {
    for (const component of [
      'SettingsSection',
      'SettingsForm',
      'SettingsFormGrid',
      'SettingsFormGridItem',
    ]) {
      expect(systemInfo).toContain(component)
      expect(org).toContain(component)
    }
  })

  it('renders all four create fields inside the settings form grid', () => {
    expect(org).toContain("<SettingsSection title={t('Create Organization')}>")
    const gridItems = org.match(/<SettingsFormGridItem>/g) ?? []
    expect(gridItems).toHaveLength(4)
  })

  it('uses the field label tier instead of a hard-coded typography class', () => {
    // 设置页标签统一走 field 档（16/600），说明走 text-sm（14/400）。
    // 旧的 FORM_FIELD_LABEL_CLASS 是绕开档位上下文的硬编码，回退即层级失配。
    expect(org).toContain("tier='field'")
    expect(org).not.toContain('FORM_FIELD_LABEL_CLASS')
  })

  it('associates every create field label with its input', () => {
    for (const id of [
      'create-org-name',
      'create-org-owner',
      'create-org-budget',
      'create-org-member-limit',
    ]) {
      expect(org).toContain(`htmlFor='${id}'`)
      expect(org).toContain(`id='${id}'`)
    }
  })

  it('exposes field descriptions to assistive technology', () => {
    for (const id of ['create-org-owner', 'create-org-budget']) {
      expect(org).toContain(`aria-describedby='${id}-description'`)
      expect(org).toContain(`id='${id}-description'`)
    }
  })

  it('keeps every explanation at the settings description tier', () => {
    const descriptions = org.match(/text-muted-foreground text-sm/g) ?? []
    // 区块说明、所有者约束、预算口径三条，与系统设置页 FormDescription 同档。
    expect(descriptions.length).toBeGreaterThanOrEqual(3)
  })

  it('submits through the form so keyboard activation works', () => {
    expect(org).toContain('event.preventDefault()')
    expect(org).toContain('void submit()')
  })

  it('inherits the single-column responsive stack from the settings form grid', () => {
    const layout = readFileSync(SETTINGS_FORM_LAYOUT, 'utf8')
    // min-w-0 防止长值撑破窄屏；单列纵向排列是设置页所有断点的统一策略。
    expect(layout).toContain('flex min-w-0 flex-col gap-6')
  })
})
