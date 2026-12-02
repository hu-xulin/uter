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
const MONITOR_PAGE = join(SRC, 'features/upstream-monitor/index.tsx')
// 系统信息页是本次宽度对齐的参照基准。
const SYSTEM_INFO = join(SRC, 'features/system-info/index.tsx')

const WIDTH_CLASSES = ['mx-auto', 'w-full', 'max-w-7xl']
const SCROLL_CLASSES = ['h-full', 'min-h-0', 'overflow-y-auto']

function contentContainerClasses(source: string): string[] {
  const match = source.match(
    /<SectionPageLayout\.Content>\s*<div className='([^']*)'>/
  )
  if (!match) throw new Error('monitor content container not found')
  return match[1].split(/\s+/)
}

describe('monitor page width matches system info page', () => {
  const systemInfo = readFileSync(SYSTEM_INFO, 'utf8')
  const monitorPage = readFileSync(MONITOR_PAGE, 'utf8')

  it('system info page keeps the canonical max-w-7xl width container', () => {
    const match = systemInfo.match(/<div className='([^']*max-w-7xl[^']*)'>/)
    if (!match) throw new Error('system info width container not found')
    const classes = match[1].split(/\s+/)
    for (const cls of WIDTH_CLASSES) {
      expect(classes).toContain(cls)
    }
  })

  it('monitor content container reuses the system info width classes', () => {
    const classes = contentContainerClasses(monitorPage)
    for (const cls of WIDTH_CLASSES) {
      expect(classes).toContain(cls)
    }
  })

  it('keeps the full-height scroll container required by fixedContent', () => {
    // fixedContent 分支使用 overflow-hidden，页面必须自带滚动容器；
    // 宽度修复不得回退此前的"无法滚动"缺陷守卫。
    expect(monitorPage).toContain('fixedContent')
    const classes = contentContainerClasses(monitorPage)
    for (const cls of SCROLL_CLASSES) {
      expect(classes).toContain(cls)
    }
  })
})
