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

/**
 * WCAG 2.5.3 / axe label-content-name-mismatch 回归守卫。
 *
 * 中文界面下四个排序按钮的可见文本是「折扣 / 时间 / 名称 / 价格」，而
 * aria-label 描述固定为英文方向（如 "Discount Low to High"）。若 accessible
 * name 不含可见中文文本，axe 报 serious 违规；真实生产页曾因此不合规，且
 * axe 轨因 /pricing 被 requireAuth 重定向到 /sign-in 而假通过，未捕获。
 *
 * 用稳定的英文方向描述定位按钮（修复前后不变），再断言 accessible name
 * 含中文可见文本：未修复时定位成功但断言失败（红），修复后通过（绿）。
 */
describe('pricing sort buttons accessible name in Chinese', () => {
  beforeEach(() => {
    i18n.addResourceBundle('zhCN', 'translation', zhCN.translation, true, true)
  })

  afterEach(async () => {
    cleanup()
    await act(async () => {
      await i18n.changeLanguage('en')
    })
  })

  it('includes the visible Chinese label in every sort button accessible name', async () => {
    await act(async () => {
      await i18n.changeLanguage('zhCN')
    })
    render(<PricingToolbar {...toolbarProps()} />)

    // [英文方向描述（定位锚点）, 中文可见文本]
    const cases: Array<[string, string]> = [
      ['Discount Low to High', '折扣'],
      ['Time Newest to Oldest', '时间'],
      ['Name A to Z', '名称'],
      ['Input Price Low to High', '价格'],
    ]
    for (const [anchor, visible] of cases) {
      const button = screen.getByRole('button', {
        name: new RegExp(anchor),
      })
      expect(
        button.getAttribute('aria-label'),
        `按钮「${anchor}」的 aria-label 必须包含可见中文文本「${visible}」`
      ).toContain(visible)
    }
  })
})
