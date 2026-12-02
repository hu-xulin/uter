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
const SETTINGS_PAGE = join(
  SRC,
  'features/system-settings/components/settings-page.tsx'
)

describe('organization create action follows the system settings page layout', () => {
  const org = readFileSync(ORG_INDEX, 'utf8')
  const settingsPage = readFileSync(SETTINGS_PAGE, 'utf8')

  it('system settings page renders its primary action in SectionPageLayout.Actions', () => {
    expect(settingsPage).toContain('<SectionPageLayout.Actions>')
  })

  it('organization page exposes the title-bar actions slot on the no-organization branch', () => {
    // 无组织分支是唯一出现创建入口的分支：标题栏必须提供 Actions 插槽，
    // 且插槽容器作为 Portal 目标把按钮提升到右上角。
    expect(org).toContain('<SectionPageLayout.Actions>')
    expect(org).toContain('ref={setActionsContainer}')
  })

  it('create button is rendered into the title-bar slot via portal', () => {
    expect(org).toContain('createPortal(createButton, actionsContainer)')
    expect(org).toContain('actionsContainer={actionsContainer}')
  })

  it('create card keeps a single entry point (no bottom submit button)', () => {
    // 旧底部按钮用控制高度 token 与输入框对齐；它若回归就会出现两个创建入口。
    expect(org).not.toContain('h-(--ds-control-height-md)')
  })

  it('content containers use the same gap as the system settings page', () => {
    expect(settingsPage).toContain('max-w-7xl flex-col gap-4')
    const containers = [
      ...org.matchAll(
        /<div className='mx-auto flex w-full max-w-7xl flex-col gap-(\d+)'>/g
      ),
    ]
    expect(containers.length).toBeGreaterThanOrEqual(3)
    for (const container of containers) expect(container[1]).toBe('4')
  })
})
