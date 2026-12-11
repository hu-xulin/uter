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

const readSource = (relativePath: string) =>
  readFileSync(join(process.cwd(), 'src', relativePath), 'utf8')

/**
 * 首页顶部主题切换与管理页主题设置必须使用同一个统一图标。
 * 用户已选定 `Sun` 作为网站主题切换图标；`Palette` 只允许作为历史图标名留在
 * 适配器里，不允许再被主题入口引用，避免两处入口再次分叉。
 */
describe('主题入口图标一致性', () => {
  const publicTheme = readSource('components/theme-switch.tsx')
  const adminTheme = readSource('components/config-drawer.tsx')

  it('首页顶部主题切换使用 Sun', () => {
    expect(publicTheme).toMatch(
      /import\s*\{[^}]*\bSun\b[^}]*\}\s*from\s*['"]@\/components\/ui\/hugeicon-adapter['"]/
    )
    expect(publicTheme).toMatch(/<Sun\b/)
  })

  it('管理页主题设置使用 Sun，不再使用 Palette', () => {
    expect(adminTheme).toMatch(
      /import\s*\{[^}]*\bSun\b[^}]*\}\s*from\s*['"]@\/components\/ui\/hugeicon-adapter['"]/
    )
    expect(adminTheme).toMatch(/<Sun\b/)
    expect(adminTheme).not.toMatch(/\bPalette\b/)
  })
})
