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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createJSONStorage } from 'zustand/middleware'

import {
  DEFAULT_CURRENCY_CONFIG,
  useSystemConfigStore,
} from '@/stores/system-config-store'

import { ModelCard } from '../components/model-card'
import type { PricingModel } from '../types'

vi.mock('@/hooks/use-admin', () => ({ useIsSuperAdmin: () => false }))

/**
 * 《优特-Router 价格名字与规则重定义 2026-12-09》§3：
 * 「Router销售价中没有的价格维度，该字段直接不展示。」
 *
 * 判定只看 ⑥ Router销售价是否有可显示数值；其他渠道继续沿用
 * 「平台价或官方价」双侧判定，不能被这条规则误伤。
 */
const baseModel: PricingModel = {
  id: 1,
  model_name: 'claude-sonnet-5',
  quota_type: 0,
  model_ratio: 1,
  completion_ratio: 5,
  cache_ratio: 0.1,
  enable_groups: ['default'],
}

function renderCard(model: PricingModel, official: Record<string, number>) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  return render(
    <QueryClientProvider client={client}>
      <ModelCard
        model={model}
        onClick={() => {}}
        priceRate={1}
        usdExchangeRate={1}
        tokenUnit='M'
        selectedGroup='all'
        officialPrices={{ [model.model_name]: official }}
      />
    </QueryClientProvider>
  )
}

beforeEach(() => {
  const storage = new Map<string, string>()
  vi.stubGlobal('localStorage', {
    getItem: (k: string) => storage.get(k) ?? null,
    setItem: (k: string, v: string) => void storage.set(k, v),
    removeItem: (k: string) => void storage.delete(k),
    clear: () => storage.clear(),
    key: () => null,
    get length() {
      return storage.size
    },
  })
  useSystemConfigStore.persist.setOptions({
    storage: createJSONStorage(() => localStorage),
  })
  useSystemConfigStore.getState().setConfig({
    currency: { ...DEFAULT_CURRENCY_CONFIG, quotaDisplayType: 'USD' },
  })
})

// Router销售价缺失 audio_input，但官方 preset 有该维度。
const officialWithAudio = {
  model_ratio: 1,
  completion_ratio: 5,
  official_usd_input: 3,
  official_usd_audio_input: 2,
}

describe('Router sale price decides dimension visibility', () => {
  it.each([
    {
      provider: 'uterroute',
      expectVisible: false,
      note: '优特-Router 只看售价',
    },
    { provider: 'uterapi', expectVisible: true, note: '其他渠道保留双侧判定' },
    { provider: undefined, expectVisible: true, note: '无渠道身份按旧口径' },
  ])(
    '$provider：Router销售价缺 audio_input 时列可见性=$expectVisible（$note）',
    ({ provider, expectVisible }) => {
      renderCard(
        { ...baseModel, channel_price_provider: provider },
        officialWithAudio
      )
      const pricing = screen.getByRole('group', { name: 'Pricing' })
      const header = within(pricing).queryByText('Audio Input')
      if (expectVisible) {
        expect(header).not.toBeNull()
      } else {
        expect(header).toBeNull()
      }
    }
  )

  it('Router销售价有值的维度在优特-Router 卡片上仍然展示（官方缺该维度）', () => {
    renderCard(
      { ...baseModel, audio_ratio: 1, channel_price_provider: 'uterroute' },
      { model_ratio: 1, completion_ratio: 5 }
    )
    const pricing = screen.getByRole('group', { name: 'Pricing' })
    expect(within(pricing).queryByText('Audio Input')).not.toBeNull()
  })

  it('优特-Router 与 Uter.api 在同一模型上得到不同的维度集合', () => {
    const official = officialWithAudio
    const { unmount } = renderCard(
      { ...baseModel, channel_price_provider: 'uterroute' },
      official
    )
    const routerHeaders = within(
      screen.getByRole('group', { name: 'Pricing' })
    ).queryAllByText('Audio Input')
    unmount()

    renderCard({ ...baseModel, channel_price_provider: 'uterapi' }, official)
    const apiHeaders = within(
      screen.getByRole('group', { name: 'Pricing' })
    ).queryAllByText('Audio Input')

    expect(routerHeaders).toHaveLength(0)
    expect(apiHeaders.length).toBeGreaterThan(0)
  })
})
