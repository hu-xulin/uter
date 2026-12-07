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
import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { IconUterBailian } from '../icon-uter-bailian'
import { IconUterClaude } from '../icon-uter-claude'
import { IconUterGPT } from '../icon-uter-gpt'

/**
 * UDS 10-ICONOGRAPHY-STANDARD 契约：
 * - 颜色继承 `currentColor`，不得写死调色板色值（浅/深主题自动适配）；
 * - 纯装饰图标对辅助技术隐藏；
 * - 默认尺寸 20px（--ds-icon-sm），调用方可按 12/16/20/24 覆盖。
 */
const CASES = [
  { name: 'IconUterBailian', Component: IconUterBailian },
  { name: 'IconUterClaude', Component: IconUterClaude },
  { name: 'IconUterGPT', Component: IconUterGPT },
] as const

describe.each(CASES)('$name', ({ Component }) => {
  it('inherits currentColor instead of hard-coding a palette value', () => {
    const { container } = render(<Component />)
    const svg = container.querySelector('svg')
    expect(svg).not.toBeNull()
    expect(svg).toHaveAttribute('fill', 'currentColor')
    // 任何 path 都不得带自己的 fill，否则会覆盖继承色。
    for (const path of container.querySelectorAll('path')) {
      expect(path.getAttribute('fill')).toBeNull()
    }
  })

  it('is hidden from assistive technology', () => {
    const { container } = render(<Component />)
    const svg = container.querySelector('svg')
    expect(svg).toHaveAttribute('aria-hidden', 'true')
    expect(svg).toHaveAttribute('focusable', 'false')
  })

  it('defaults to the 20px icon token and honours an explicit size', () => {
    const { container, rerender } = render(<Component />)
    const svg = () => container.querySelector('svg')
    expect(svg()).toHaveAttribute('width', '20')
    expect(svg()).toHaveAttribute('height', '20')
    rerender(<Component size={16} />)
    expect(svg()).toHaveAttribute('width', '16')
    expect(svg()).toHaveAttribute('height', '16')
  })

  it('renders a single brand glyph with a square viewBox', () => {
    const { container } = render(<Component />)
    expect(container.querySelector('svg')).toHaveAttribute(
      'viewBox',
      '0 0 1024 1024'
    )
    expect(container.querySelectorAll('path')).toHaveLength(1)
  })
})
