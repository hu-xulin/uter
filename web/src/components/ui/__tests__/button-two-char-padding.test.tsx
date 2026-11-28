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
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { Button } from '../button'

/**
 * UDS8-S18「两字按钮横向内边距」契约：
 *
 * 渲染后 label 恰好为两个汉字时，按钮宽度保持响应式（随内容自适应），
 * 左右内边距统一取语义变量 --ds-button-2char-padding-x（16px）。
 * 三字以上、英文、数字、纯图标按钮保持各自的尺寸档内边距，避免误伤。
 */
const TWO_CHAR_PADDING_CLASS = 'px-(--ds-button-2char-padding-x)'
const TWO_CHAR_ICON_START_CLASS =
  'has-data-[icon=inline-start]:pl-(--ds-button-2char-padding-x)'
const TWO_CHAR_ICON_END_CLASS =
  'has-data-[icon=inline-end]:pr-(--ds-button-2char-padding-x)'

function buttonClass(name: string): string {
  return screen.getByRole('button', { name }).className
}

describe('Button two-character label horizontal padding', () => {
  it('applies the 2-char padding token to a plain two-hanzi label', () => {
    render(<Button>应用</Button>)
    expect(buttonClass('应用')).toContain(TWO_CHAR_PADDING_CLASS)
  })

  it('applies the 2-char padding token to a two-hanzi label with a leading icon', () => {
    render(
      <Button>
        <span aria-hidden='true'>▦</span>
        预览
      </Button>
    )
    const className = buttonClass('预览')
    expect(className).toContain(TWO_CHAR_PADDING_CLASS)
    // 尺寸档里 has-data-[icon] 的 pl/pr 优先级更高，必须一并覆盖，
    // 否则带图标的两字按钮左侧会被压回尺寸档内边距，不是规范要求的 16px。
    expect(className).toContain(TWO_CHAR_ICON_START_CLASS)
    expect(className).toContain(TWO_CHAR_ICON_END_CLASS)
  })

  it('keeps the size padding for a three-hanzi label', () => {
    render(<Button>创建订单</Button>)
    expect(buttonClass('创建订单')).not.toContain(TWO_CHAR_PADDING_CLASS)
  })

  it('keeps the size padding for an English label', () => {
    render(<Button>Apply</Button>)
    expect(buttonClass('Apply')).not.toContain(TWO_CHAR_PADDING_CLASS)
  })

  it('keeps the size padding for a numeric label', () => {
    render(<Button>12</Button>)
    expect(buttonClass('12')).not.toContain(TWO_CHAR_PADDING_CLASS)
  })

  it('does not apply padding to an icon-only button with an aria-label', () => {
    render(
      <Button size='icon' aria-label='关闭'>
        <span aria-hidden='true'>×</span>
      </Button>
    )
    expect(buttonClass('关闭')).not.toContain(TWO_CHAR_PADDING_CLASS)
  })

  it('lets an explicit caller className override the 2-char padding', () => {
    render(<Button className='px-8'>应用</Button>)
    const className = buttonClass('应用')
    expect(className).toContain('px-8')
    expect(className).not.toContain(TWO_CHAR_PADDING_CLASS)
  })

  it('keeps the 2-char padding while loading', () => {
    render(<Button loading>应用</Button>)
    expect(buttonClass('应用')).toContain(TWO_CHAR_PADDING_CLASS)
  })
})
