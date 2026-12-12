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
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { PricingSidebar } from '../components/pricing-sidebar'
import type { PricingChannel, PricingFacetModels, PricingModel } from '../types'

const mockUseTheme = vi.fn(() => ({ resolvedTheme: 'light' }))
vi.mock('@/context/theme-provider', () => ({
  useTheme: () => mockUseTheme(),
}))

function model(name: string, channels: string[]): PricingModel {
  return {
    id: 1,
    model_name: name,
    vendor_name: 'Vendor A',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 1,
    enable_groups: ['default'],
    channels,
  } as PricingModel
}

function renderSidebar(
  channelBrandings: Record<string, PricingChannel>,
  theme: 'light' | 'dark' = 'light',
  options: { channelName?: string; channelType?: number } = {}
) {
  mockUseTheme.mockReturnValue({ resolvedTheme: theme })
  const channelName = options.channelName ?? 'Claude-Basic'
  const channelType = options.channelType ?? 1001
  const models = [model('claude-3', [channelName])]
  const facetModels: PricingFacetModels = {
    channel: models,
    vendor: [],
    tag: [],
    quotaType: [],
    endpointType: [],
  }
  return render(
    <PricingSidebar
      quotaTypeFilter='all'
      endpointTypeFilter='all'
      vendorFilter='all'
      channelFilter='all'
      tagFilter='all'
      onQuotaTypeChange={vi.fn()}
      onEndpointTypeChange={vi.fn()}
      onVendorChange={vi.fn()}
      onChannelChange={vi.fn()}
      onTagChange={vi.fn()}
      vendors={[]}
      channels={[{ id: 1, name: channelName, type: channelType }]}
      channelTypes={{ '1': channelType }}
      channelBrandings={channelBrandings}
      models={models}
      facetModels={facetModels}
      hasActiveFilters={false}
      onClearFilters={vi.fn()}
    />
  )
}

/** 找到渠道 chip（按钮）内部的 img；没有则返回 null。 */
function chipImage(label: string): HTMLImageElement | null {
  const button = screen.getByRole('button', { name: new RegExp(label) })
  return button.querySelector('img')
}

describe('PricingSidebar channel branding', () => {
  beforeEach(() => {
    mockUseTheme.mockReturnValue({ resolvedTheme: 'light' })
  })

  it('renders the custom light logo instead of the type icon for a configured channel', () => {
    renderSidebar({
      'Claude-Basic': {
        name: 'Claude-Basic',
        type: 1001,
        display_name: 'Claude 基础版',
        logo: 'data:image/png;base64,LIGHT',
        logo_dark: 'data:image/png;base64,DARK',
      },
    })
    const img = chipImage('Claude-Basic')
    expect(img).not.toBeNull()
    expect(img?.getAttribute('src')).toBe('data:image/png;base64,LIGHT')
  })

  it('prefers logo_dark in dark theme and falls back to logo when logo_dark is missing', () => {
    const { unmount } = renderSidebar(
      {
        'Claude-Basic': {
          name: 'Claude-Basic',
          type: 1001,
          logo: 'data:image/png;base64,LIGHT',
          logo_dark: 'https://cdn.example.com/dark.svg',
        },
      },
      'dark'
    )
    expect(chipImage('Claude-Basic')?.getAttribute('src')).toBe(
      'https://cdn.example.com/dark.svg'
    )
    unmount()

    renderSidebar(
      {
        'Claude-Basic': {
          name: 'Claude-Basic',
          type: 1001,
          logo: 'data:image/png;base64,LIGHT',
        },
      },
      'dark'
    )
    expect(chipImage('Claude-Basic')?.getAttribute('src')).toBe(
      'data:image/png;base64,LIGHT'
    )
  })

  it('falls back to the type icon when no branding logo is configured', () => {
    renderSidebar(
      { 'Claude-Basic': { name: 'Claude-Basic', type: 1001 } },
      'light'
    )
    expect(chipImage('Claude-Basic')).toBeNull()
  })
})

describe('PricingSidebar channel logo size', () => {
  // Uter 母版是扁环（viewBox 内图形高度只占 70.7%），厂商 Mono 图标占 91.7%
  // 且被按钮兜底撑到 18px 盒子（可视墨迹约 16.5px）。按可视墨迹高反推，
  // 渠道筛选栏的 Uter 品牌 logo 用 23px 盒子（23 × 0.707 ≈ 16.3px）与
  // Google 图标视觉等高；尺寸走 inline style 以免被按钮兜底吞掉，母版不变形。
  it.each([
    { type: 1002, name: '优特-Router' },
    { type: 1001, name: 'Uter-API' },
    { type: 60, name: 'Uter.ai relay' },
    { type: 58, name: 'Advanced Custom' },
  ])(
    'type=$type ($name) renders Uter logo at the visual-height-matched 23px size',
    ({ type, name }) => {
      renderSidebar({}, 'light', { channelName: name, channelType: type })
      const button = screen.getByRole('button', { name: new RegExp(name) })
      const svg = button.querySelector(
        'svg[viewBox="0 0 800 800"]'
      ) as SVGSVGElement | null
      expect(svg).not.toBeNull()
      expect(svg?.getAttribute('width')).toBe('23')
      expect(svg?.getAttribute('height')).toBe('23')
      expect(svg?.style.width).toBe('23px')
      expect(svg?.style.height).toBe('23px')
      expect(svg?.classList.contains('size-5.5')).toBe(false)
    }
  )

  // 非 Uter 品牌渠道不得套用 Uter 母版图标（该图标才会拿到 18px 补偿）。
  // LobeHub 图标在测试环境为懒加载，这里只断言未误用 Uter 母版 svg。
  it('does not apply the Uter master icon to non-Uter channels', () => {
    renderSidebar({}, 'light', {
      channelName: 'OpenAI Basic',
      channelType: 1,
    })
    const button = screen.getByRole('button', { name: /OpenAI Basic/ })
    expect(button.querySelector('svg[viewBox="0 0 800 800"]')).toBeNull()
  })
})
