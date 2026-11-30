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

const WEB_ROOT = join(import.meta.dirname, '..', '..')
const PAGES_FILE = join(WEB_ROOT, 'e2e', 'visual', 'lib', 'pages.ts')

/**
 * 从 pages.ts 源码中抽取一个导出数组常量内的 name 列表。
 * 用静态解析而非 import：pages.ts 依赖 @playwright/test 的 Locator/Page 类型，
 * 静态守卫不应在 vitest 进程拉起 Playwright 运行时。
 */
function routeNamesIn(exportName) {
  const src = readFileSync(PAGES_FILE, 'utf8')
  // 行首精确匹配 export 声明，避免命中注释里提到的同名标识符。
  const match = src.match(new RegExp(`^export const ${exportName}\\b`, 'm'))
  if (!match || match.index === undefined) {
    throw new Error(`未找到导出常量 ${exportName}`)
  }
  const start = match.index
  // 从 `= [` 起定位数组字面量，避免误命中 `VisualRoute[]` 类型标注里的方括号。
  const eq = src.indexOf('=', start)
  const arrStart = src.indexOf('[', eq)
  let depth = 0
  let arrEnd = -1
  for (let i = arrStart; i < src.length; i++) {
    if (src[i] === '[') depth++
    else if (src[i] === ']') {
      depth--
      if (depth === 0) {
        arrEnd = i
        break
      }
    }
  }
  if (arrEnd < 0) throw new Error(`${exportName} 数组未闭合`)
  const body = src.slice(arrStart, arrEnd + 1)
  return [...body.matchAll(/name:\s*'([^']+)'/g)].map((m) => m[1])
}

describe('视觉轨路由分类守卫', () => {
  const publicRoutes = routeNamesIn('PUBLIC_ROUTES')
  const authGated = routeNamesIn('AUTH_GATED_PUBLIC_ROUTES')
  const authenticated = routeNamesIn('AUTHENTICATED_ROUTES')

  it('pricing/rankings 必须从公开轨移除（否则公开轨截到 /sign-in 当基线）', () => {
    expect(publicRoutes).not.toContain('pricing')
    expect(publicRoutes).not.toContain('rankings')
  })

  it('pricing/rankings 必须纳入需登录公开页清单，由鉴权轨登录态采集', () => {
    expect(authGated).toContain('pricing')
    expect(authGated).toContain('rankings')
  })

  it('三个清单之间不得有重复路由（同一页只能有一个采集口径）', () => {
    const all = [...publicRoutes, ...authGated, ...authenticated]
    expect(new Set(all).size).toBe(all.length)
  })
})
