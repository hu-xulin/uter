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
import { cleanup, render, screen } from '@testing-library/react'
import i18n from 'i18next'
import { act } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import zhCN from '@/i18n/locales/zh.json'

import {
  PricingToolbar,
  type PricingToolbarProps,
} from '../components/pricing-toolbar'
import type { PricingFacetModels } from '../types'

/**
 * 定价工具栏整排按钮的固定宽度回归守卫。
 *
 * 截图场景：一行内混排「标准/充值」「/1M //1K」两个分段控件、四个排序
 * 按钮（折扣/时间/名称/价格）、网格/列表视图切换，共 7 个控件组。
 *
 * 等宽口径（用户指定）：每个「控件组」显式固定 80px CSS（w-[80px]，不走
 * 受 density 影响的 --spacing）；组内 item
 * 用 flex-1 平分。80px 下容不下 UDS8-S18 的两字 16px 内边距，故内边距
 * 压缩到 Small 档 12px（排序按钮）/ 6px（分段格）——这是为满足固定宽度
 * 而对内间距条款的刻意偏离，字号未变。2× Retina 截图上是 160 物理 px。
 *
 * 本守卫按输入来源（排序按钮 / 分段 / 视图切换）矩阵精确断言固定宽度、
 * 等高与压缩后的内边距，禁止只补单条复现。
 */

const UNIFORM_WIDTH = 'w-[80px]'
const FLEX_FILL = 'flex-1'
const UNIFORM_HEIGHT = 'h-(--ds-control-sm)'
const SORT_PADDING = 'px-(--ds-button-padding-x-sm)'
const SEGMENT_PADDING =
  'group-data-[spacing=0]/toggle-group:px-(--primitive-space-1-5)'
const ICON_TEXT_GAP = 'gap-(--primitive-space-2)'

function toolbarProps(): PricingToolbarProps {
  return {
    filteredCount: 2,
    totalCount: 2,
    sortBy: 'name',
    tokenUnit: 'M',
    showRechargePrice: false,
    viewMode: 'card',
    quotaTypeFilter: 'all',
    endpointTypeFilter: 'all',
    vendorFilter: 'all',
    channelFilter: 'all',
    tagFilter: 'all',
    onSortChange: vi.fn(),
    onTokenUnitChange: vi.fn(),
    onRechargePriceChange: vi.fn(),
    onViewModeChange: vi.fn(),
    onQuotaTypeChange: vi.fn(),
    onEndpointTypeChange: vi.fn(),
    onVendorChange: vi.fn(),
    onChannelChange: vi.fn(),
    onTagChange: vi.fn(),
    vendors: [],
    channels: [],
    models: [],
    facetModels: {} as PricingFacetModels,
    hasActiveFilters: false,
    activeFilterCount: 0,
    onClearFilters: vi.fn(),
  }
}

/** 可见文案 → 定位用的英文方向描述锚点（渲染语言为 zhCN 时稳定）。 */
const SORT_BUTTONS: Array<[string, string]> = [
  ['折扣', 'Discount Low to High'],
  ['时间', 'Time Newest to Oldest'],
  ['名称', 'Name A to Z'],
  ['价格', 'Input Price Low to High'],
]

describe('定价工具栏按钮整排等宽与 UDS8 内间距', () => {
  beforeEach(() => {
    i18n.addResourceBundle('zhCN', 'translation', zhCN.translation, true, true)
  })

  afterEach(async () => {
    cleanup()
    await act(async () => {
      await i18n.changeLanguage('en')
    })
  })

  it('四个排序按钮：固定 80px 宽、Small 档高、12px 内边距与 8px 图文间距', async () => {
    await act(async () => {
      await i18n.changeLanguage('zhCN')
    })
    render(<PricingToolbar {...toolbarProps()} />)

    for (const [visible, anchor] of SORT_BUTTONS) {
      const button = screen.getByRole('button', { name: new RegExp(anchor) })
      const cls = button.className

      expect(cls, `「${visible}」须固定宽 ${UNIFORM_WIDTH}`).toContain(
        UNIFORM_WIDTH
      )
      expect(cls, `「${visible}」须 Small 档等高 ${UNIFORM_HEIGHT}`).toContain(
        UNIFORM_HEIGHT
      )
      expect(
        cls,
        `「${visible}」内边距须压到 Small 档 12px 以塞进 80px`
      ).toContain(SORT_PADDING)
      expect(
        cls,
        `「${visible}」图文间距须 8px token，不得被 gap-1.5(6px) 覆盖`
      ).toContain(ICON_TEXT_GAP)
      expect(cls).not.toContain('gap-2 ')
    }
  })

  it('两个分段控件整组固定 80px 等高；item 平分且内边距 6px', async () => {
    await act(async () => {
      await i18n.changeLanguage('zhCN')
    })
    const { container } = render(<PricingToolbar {...toolbarProps()} />)

    // 等宽加在整组容器上，而非每个 item。
    const groups = [...container.querySelectorAll('[data-slot="toggle-group"]')]
    expect(groups).toHaveLength(2)
    for (const group of groups) {
      expect(group.className, '分段控件整组须与其它控件组等宽').toContain(
        UNIFORM_WIDTH
      )
    }

    const items = [
      ...container.querySelectorAll('[data-slot="toggle-group-item"]'),
    ]
    // 标准 / 充值 / /1M / /1K，共四个。
    expect(items).toHaveLength(4)

    type Case = { label: string; padding: string }
    const cases: Case[] = [
      { label: '标准', padding: SEGMENT_PADDING },
      { label: '充值', padding: SEGMENT_PADDING },
      { label: '/1M', padding: SEGMENT_PADDING },
      { label: '/1K', padding: SEGMENT_PADDING },
    ]

    for (const item of items) {
      const cls = item.className
      expect(
        cls,
        `分段「${item.textContent}」须 flex-1 平分整组宽度`
      ).toContain(FLEX_FILL)
      expect(cls, `分段「${item.textContent}」须 Small 档等高`).toContain(
        UNIFORM_HEIGHT
      )
    }

    for (const { label, padding } of cases) {
      const item = items.find((node) => node.textContent?.trim() === label)
      expect(item, `未找到分段「${label}」`).toBeDefined()
      expect(
        item?.className,
        `分段「${label}」内边距须取 ${padding}，不得被 px-2(8px) 强制`
      ).toContain(padding)
      expect(item?.className).not.toContain(
        'group-data-[spacing=0]/toggle-group:px-2 '
      )
    }
  })

  it('视图切换：外层框与排序按钮同宽同高，内部图标按钮保持正方形', async () => {
    await act(async () => {
      await i18n.changeLanguage('zhCN')
    })
    const { container } = render(<PricingToolbar {...toolbarProps()} />)

    // zhCN 下无障碍名为中文「视图模式」，用 t 的当前值定位，避免硬编码语言。
    const viewModeLabel = i18n.t('View mode')
    const viewModeGroup = screen.getByRole('group', { name: viewModeLabel })
    expect(viewModeGroup.className).toContain(UNIFORM_WIDTH)
    expect(viewModeGroup.className).toContain(UNIFORM_HEIGHT)
    // 容器未残留旧的 40px 高度。
    expect(viewModeGroup.className).not.toContain('h-(--ds-control-height-md)')

    // 内部两个图标按钮仍走 icon-sm 方形档，不因外层等宽被拉成长方形。
    const iconButtons = [...viewModeGroup.querySelectorAll('button')]
    expect(iconButtons).toHaveLength(2)
    for (const button of iconButtons) {
      expect(button.className).toContain('aspect-square')
      expect(button.className).toContain('size-(--ds-button-height-sm)')
    }
    expect(container.querySelectorAll('[aria-label="View mode"]')).toHaveLength(
      0
    )
  })
})
