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

const RANKING_COMPONENTS = join(
  import.meta.dirname,
  '..',
  '..',
  'src',
  'features',
  'rankings',
  'components'
)

const MARK = "data-visual-dynamic='ranking-value'"

/**
 * 排行榜页的 Token 用量 / 占比 / 涨跌 / 日期轴都是实时数据，每次请求都会变。
 * 视觉回归靠 harness 对这些元素做 mask 才能稳定；删掉标记会让基线在重采后
 * 立刻漂移（2026-11-30 实测：8 个历史 diff 中 2 个就是 rankings 动态数据）。
 * 这里静态守卫每个承载动态数据的组件都必须保留标记。
 */
describe('排行榜动态数据视觉 mask 守卫', () => {
  const files = [
    'models-section.tsx', // 总 Token 数 + 历史柱状图（含日期轴）
    'model-leaderboard.tsx', // 每个模型的 Token 数
    'market-share-section.tsx', // 市场份额图 + 厂商 Token / 占比
    'pulse-section.tsx', // 涨跌榜排名 / 变化幅度
    'growth-text.tsx', // 涨跌幅百分比
  ]

  it.each(files)('%s 必须保留 data-visual-dynamic 标记', (file) => {
    const src = readFileSync(join(RANKING_COMPONENTS, file), 'utf8')
    expect(src).toContain(MARK)
  })

  it('rankings 路由必须把 ranking-value 标记为显式 mask selector', () => {
    // harness 原生只 mask [data-visual-volatile]；data-visual-dynamic 必须由
    // 路由的 mask 显式声明，否则业务标记写在组件上也不会生效。
    const pages = readFileSync(
      join(import.meta.dirname, '..', '..', 'e2e', 'visual', 'lib', 'pages.ts'),
      'utf8'
    )
    const rankingsBlock = pages.slice(
      pages.indexOf("name: 'rankings'"),
      pages.indexOf("name: 'rankings'") + 500
    )
    expect(rankingsBlock).toContain('[data-visual-dynamic="ranking-value"]')
  })
})
