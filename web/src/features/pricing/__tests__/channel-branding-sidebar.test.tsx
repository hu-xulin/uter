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
  const channelType = options.channelType ?? 64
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
        type: 64,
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
          type: 64,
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
          type: 64,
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
      { 'Claude-Basic': { name: 'Claude-Basic', type: 64 } },
      'light'
    )
    expect(chipImage('Claude-Basic')).toBeNull()
  })
})

describe('PricingSidebar Uter-Router logo size', () => {
  // 优特-Router（类型 65）的 Uter 品牌图标宽扁，viewBox 垂直只占约 58%；
  // 同样 size=14 时视觉高度仅约 8px，比厂商图标小一圈。仅这一种渠道按
  // size=22 补偿，使视觉高度≈12.8px 与 Google G 的≈13px 对齐；其他渠道
  // （含同样用 Uter logo 的 Uter-API 64）保持 14px 不变。
  it.each([
    { type: 65, name: '优特-Router', expectedSize: '22' },
    { type: 64, name: 'Uter-API', expectedSize: '14' },
    { type: 60, name: 'Uter.ai relay', expectedSize: '14' },
  ])('type=$type ($name) renders Uter logo at width $expectedSize', ({
    type,
    name,
    expectedSize,
  }) => {
    renderSidebar({}, 'light', { channelName: name, channelType: type })
    const button = screen.getByRole('button', { name: new RegExp(name) })
    const svg = button.querySelector('svg[viewBox="0 0 1095 1095"]')
    expect(svg).not.toBeNull()
    expect(svg?.getAttribute('width')).toBe(expectedSize)
    expect(svg?.getAttribute('height')).toBe(expectedSize)
    // 22px 必须带 size-* class 才能避开 Button 的 svg 尺寸兜底（18px）。
    if (expectedSize === '22') {
      expect(svg?.classList.contains('size-5.5')).toBe(true)
    }
  })
})
