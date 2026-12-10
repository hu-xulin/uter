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

import type {
  BailianV2DisplayCell,
  BailianV2DisplayRow,
} from '../../lib/bailian-v2-mirror'
import { BailianV2MirrorCard } from '../bailian-v2-mirror-card'

function cell(overrides: Partial<BailianV2DisplayCell>): BailianV2DisplayCell {
  return {
    entryId: 'e1',
    itemKey: 'input',
    cellState: 'VERIFIED',
    displayText: '2',
    amount: '2',
    currency: 'CNY',
    unit: 'TOKEN',
    displayNote: '',
    reference: '',
    ...overrides,
  }
}

function row(cells: BailianV2DisplayCell[]): BailianV2DisplayRow {
  return {
    specId: 's1',
    modelId: 'qwen3.7-plus',
    region: 'cn-beijing',
    scope: '中国内地',
    dimensions: { mode: 'thinking', tier: 'not_applicable' },
    cells,
  }
}

describe('BailianV2MirrorCard five-state rendering', () => {
  it('renders NOT_AVAILABLE as a dash with an official-not-provided note', () => {
    render(
      <BailianV2MirrorCard
        row={row([cell({ cellState: 'NOT_AVAILABLE', displayText: '2' })])}
      />
    )
    expect(screen.getByText('-')).toBeDefined()
    expect(
      screen.getByText('Bailian V2: not provided officially')
    ).toBeDefined()
  })

  it('renders FREE with the free label and keeps the published note', () => {
    render(
      <BailianV2MirrorCard
        row={row([
          cell({
            cellState: 'FREE',
            displayText: '限时免费',
            displayNote: '限时免费',
          }),
        ])}
      />
    )
    expect(screen.getByText('Bailian V2: free')).toBeDefined()
    expect(screen.getByText('限时免费')).toBeDefined()
  })

  it('renders NOT_CHARGED distinct from FREE', () => {
    render(
      <BailianV2MirrorCard row={row([cell({ cellState: 'NOT_CHARGED' })])} />
    )
    expect(screen.getByText('Bailian V2: not charged')).toBeDefined()
  })

  it('renders REFERENCE with a see-table note', () => {
    render(
      <BailianV2MirrorCard
        row={row([cell({ cellState: 'REFERENCE', displayText: '见上方表格' })])}
      />
    )
    expect(screen.getByText('Bailian V2: see referenced table')).toBeDefined()
  })

  it('renders VERIFIED value verbatim with its unit and no derived price', () => {
    render(
      <BailianV2MirrorCard
        row={row([cell({ displayText: '2.5', unit: '元/百万Token' })])}
      />
    )
    expect(screen.getByText(/2\.5/)).toBeDefined()
  })

  it('hides not_applicable dimensions but shows concrete ones', () => {
    render(<BailianV2MirrorCard row={row([cell({})])} />)
    expect(screen.getByText(/mode: thinking/)).toBeDefined()
    expect(screen.queryByText(/not_applicable/)).toBeNull()
  })

  it('uses the shared card title and right-aligned tabular numeric column', () => {
    render(<BailianV2MirrorCard row={row([cell({ displayText: '2.5' })])} />)

    expect(screen.getByText('qwen3.7-plus')).toHaveAttribute(
      'data-slot',
      'card-title'
    )
    const value = screen.getByText(/2\.5/)
    expect(value.className).toContain('text-right')
    expect(value.className).toContain('font-mono')
    expect(value.className).toContain('tabular-nums')
  })

  // 回归锁：卡片内所有辅助说明必须与全站卡片默认档一致（Card 基础
  // `text-sm` / CardDescription `text-sm` = 14px）。禁止再出现本页独有的
  // `text-2xs`(12px) 或比卡片正文更小的 `text-xs`(13px)，否则同一张卡片内
  // 会出现主次倒挂且与其它页面不一致。
  it('keeps every helper line on the shared 14px card scale', () => {
    render(
      <BailianV2MirrorCard
        row={row([cell({ cellState: 'NOT_AVAILABLE', displayText: '2' })])}
      />
    )

    const note = screen.getByText('Bailian V2: not provided officially')
    const itemKey = screen.getByText('input')
    const dimension = screen.getByText(/mode: thinking/)

    for (const node of [note, itemKey, dimension]) {
      expect(node.className).toContain('text-sm')
      expect(node.className).not.toContain('text-xs')
      expect(node.className).not.toContain('text-2xs')
    }
  })
})
