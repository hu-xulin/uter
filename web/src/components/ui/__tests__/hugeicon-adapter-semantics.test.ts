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
import * as HugeIcons from '@hugeicons/core-free-icons'
import { describe, expect, it } from 'vitest'

/**
 * UDS8 图标适配层语义守卫。
 *
 * 适配层是 lucide 语义名 → hugeicons 图标的兼容层。曾有若干映射把「名称承诺的
 * 语义元素」偷换成别的图形（如 FileWarning 指向文件对比、ShieldAlert 指向无
 * 叹号的纯盾牌、卡片视图指向井号、列表视图指向一张桌子），导致界面图标与语义
 * 不符。这些错配靠编译与视觉回归都守不住，故在此锁定真实底层节点。
 *
 * 注意：只锁定「语义元素缺失/被偷换」的项；纯画法风格变体（Check→Tick01
 * 等仍是对勾）不在此列，避免把合理别名误判为缺陷。
 */
const ADAPTER_PATH = join(
  process.cwd(),
  'src/components/ui/hugeicon-adapter.tsx'
)
const body = readFileSync(ADAPTER_PATH, 'utf8')

/** 断言导出名绑定到指定的 hugeicons 节点。 */
function expectBoundTo(exportName: string, iconName: string) {
  // 允许 buildIcon( 与 HugeIcons 之间存在换行/空白：oxfmt 会按行宽把较长的
  // 单行调用折成多行。这里校验的是语义绑定，不校验源码的具体排版。
  const re = new RegExp(
    `export const ${exportName} = buildIcon\\(\\s*HugeIcons\\.(\\w+),`
  )
  const match = body.match(re)
  expect(match, `适配层缺少导出 ${exportName}`).not.toBeNull()
  expect(match?.[1], `${exportName} 的底层图标应为 ${iconName}`).toBe(iconName)
  expect(HugeIcons, `hugeicons 未导出 ${iconName}`).toHaveProperty(iconName)
}

describe('hugeicon 适配层语义映射', () => {
  it('卡片网格映射为真正的 2x2 方格，而非井号交叉线', () => {
    expectBoundTo('Grid2X2', 'Grid2x2Icon')
    expectBoundTo('GridView', 'GridViewIcon')
  })

  it('列表/表格视图映射为列表或表格，而非一张桌子', () => {
    expectBoundTo('List', 'ListViewIcon')
    expectBoundTo('Table2', 'Table02Icon')
  })

  it('带警示语义的图标保留警示元素', () => {
    expectBoundTo('ShieldAlert', 'ShieldAlertIcon')
    expectBoundTo('FileWarning', 'FileExclamationPointIcon')
  })

  it('带形状限定的图标保留限定元素', () => {
    expectBoundTo('CircleDashed', 'CircleDashedIcon')
    expectBoundTo('Circle', 'CircleIcon')
  })

  // 「站点与品牌」导航项使用 Browser：浏览器窗口才是网站语义；
  // Globe 表达全球/国际，ColorPicker 表达配色工具，均不贴合站点配置入口。
  it('站点导航图标映射为真正的浏览器窗口', () => {
    expectBoundTo('Browser', 'BrowserIcon')
  })

  it('括号/外链/断链/上箭头圆圈语义不被偷换', () => {
    expectBoundTo('Braces', 'BracesIcon')
    expectBoundTo('ExternalLinkIcon', 'ExternalLinkIcon')
    expectBoundTo('Link2Off', 'UnlinkIcon')
    expectBoundTo('ArrowUpCircle', 'CircleArrowUpIcon')
  })
})
