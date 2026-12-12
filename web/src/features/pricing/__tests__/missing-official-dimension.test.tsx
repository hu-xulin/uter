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
import { ModelPriceCell } from '../components/model-price-cell'
import { PriceMetricOfficial } from '../components/price-with-official'
import type { PricingModel } from '../types'

vi.mock('@/hooks/use-admin', () => ({ useIsSuperAdmin: () => false }))

// 真实载荷 gemini-4-neon：平台配了 audio_ratio，但官方 preset 没有该维度。
// 官方价来源唯一：缺维度必须显示 "-"，不能回退用平台自己的（已打折）价
// 冒充官方价，否则卡片会显示 $2.1/$2.1「与官方同价」这种误导信息。
const geminiLike: PricingModel = {
  id: 1,
  model_name: 'gemini-4-neon',
  quota_type: 0,
  model_ratio: 1.05,
  completion_ratio: 5,
  cache_ratio: 0.05,
  create_cache_ratio: 1.25,
  audio_ratio: 1,
  enable_groups: ['default'],
}

// 官方 preset 有该模型，含 input/output/cache，但**不含 audio**。
const officialWithoutAudio = {
  model_ratio: 1.5,
  completion_ratio: 5,
  cache_ratio: 0.05,
  create_cache_ratio: 1.25,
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

describe('official preset missing dimension', () => {
  it('card shows "-" for a dimension the official preset does not carry', () => {
    renderCard(geminiLike, officialWithoutAudio)
    const pricing = screen.getByRole('group', { name: 'Pricing' })
    // Audio Input 列：Uter 有价，官方无价 → 官方单元格必须是 "-"。
    const audioHeader = within(pricing).getByText('Audio Input')
    const grid = audioHeader.parentElement
    expect(grid).not.toBeNull()
    // 整段价格区不应出现把平台价当官方价的重复 $2.1 展示。
    const officialRow = within(pricing).getByText('Pricing short original')
    const officialGrid = officialRow.parentElement
    if (!officialGrid) {
      throw new Error('Expected the Official row to have a parent grid')
    }
    const officialValues = within(officialGrid).getAllByTestId(
      'official-price-value'
    )
    expect(
      officialValues.some((node) => node.textContent?.trim() === '-')
    ).toBe(true)
  })

  it('table price metric does not fall back to platform price when preset lacks a dimension', () => {
    const { container } = render(
      <PriceMetricOfficial
        model={geminiLike}
        type='audio_input'
        label='Audio Input'
        unit='/ 1M'
        tokenUnit='M'
        priceRate={1}
        usdExchangeRate={1}
        selectedGroup='all'
        officialPreset={officialWithoutAudio}
      />
    )
    expect(container.textContent).toContain('Pricing short original: -')
    // 不得把平台价 $2.1 也写成官方价。
    expect(container.textContent).not.toMatch(
      /Pricing short original:\s*\$2\.1/
    )
  })

  it('keeps platform fallback when the model has no official preset entry at all', () => {
    // 没有官方 preset 条目时，沿用 ratio=1 的平台价作参照是既有设计，
    // 不能被上面的缺维度修复误伤。
    const { container } = render(
      <PriceMetricOfficial
        model={geminiLike}
        type='audio_input'
        label='Audio Input'
        unit='/ 1M'
        tokenUnit='M'
        priceRate={1}
        usdExchangeRate={1}
        selectedGroup='all'
        officialPreset={undefined}
      />
    )
    expect(container.textContent).toContain('Pricing short original: $2.1')
  })

  it('②优特原价缺 cache 维度时，卡片官方行从①补齐显示', () => {
    const miniMaxWithCardOriginal: PricingModel = {
      id: 2,
      model_name: 'MiniMax-M2.5',
      quota_type: 0,
      model_ratio: 0.1575,
      completion_ratio: 4,
      cache_ratio: 0.1,
      create_cache_ratio: 1.25,
      enable_groups: ['minimax'],
      card_original_price: {
        unit: 'per_1m_token',
        input_per_million_usd: 0.3,
        output_per_million_usd: 1.2,
      },
    }
    const presetWithCache = {
      model_ratio: 0.15,
      completion_ratio: 4,
      cache_ratio: 0.1,
      create_cache_ratio: 1.25,
      official_usd_input: 0.3,
      official_usd_output: 1.2,
      official_usd_cache: 0.03,
      official_usd_create_cache: 0.375,
    }
    renderCard(miniMaxWithCardOriginal, presetWithCache)

    const pricing = screen.getByRole('group', { name: 'Pricing' })
    const officialRow = within(pricing).getByText('Pricing short original')
    const officialGrid = officialRow.parentElement
    if (!officialGrid) throw new Error('Missing official row grid')
    const values = within(officialGrid)
      .getAllByTestId('official-price-value')
      .map((node) => node.textContent?.trim())
    expect(values).toContain('$0.03')
    expect(values).toContain('$0.38')
    expect(values).not.toContain('-')
  })

  it('②优特原价明确为 0 的维度显示 $0.00，而不是 "-"', () => {
    const gptImageWithZeroOutput: PricingModel = {
      id: 3,
      model_name: 'gpt-image-2',
      quota_type: 0,
      model_ratio: 2.5,
      completion_ratio: 0,
      cache_ratio: 0.25,
      enable_groups: ['default'],
      card_original_price: {
        unit: 'per_1m_token',
        input_per_million_usd: 5,
        output_per_million_usd: 0,
        cache_per_million_usd: 1.25,
        image_input_per_million_usd: 8,
        image_output_per_million_usd: 30,
      },
    }
    renderCard(gptImageWithZeroOutput, {})

    const pricing = screen.getByRole('group', { name: 'Pricing' })
    const officialRow = within(pricing).getByText('Pricing short original')
    const officialGrid = officialRow.parentElement
    if (!officialGrid) throw new Error('Missing official row grid')
    const values = within(officialGrid)
      .getAllByTestId('official-price-value')
      .map((node) => node.textContent?.trim())
    expect(values).toContain('$0.00')
    expect(values).not.toContain('-')
  })

  it('table cell renders 1h/12h cache write and image output/cache from the official preset', () => {
    const official = {
      model_ratio: 1,
      official_usd_create_cache_1h: 10,
      official_usd_create_cache_12h: 15,
      official_usd_image_output: 20,
      official_usd_image_cache: 25,
    }
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false, gcTime: 0 } },
    })
    render(
      <QueryClientProvider client={client}>
        <ModelPriceCell
          model={geminiLike}
          options={{
            tokenUnit: 'M',
            officialPrices: { [geminiLike.model_name]: official },
          }}
        />
      </QueryClientProvider>
    )
    // 这些维度没有平面售价倍率，优特列必须显示 "-"，官方列逐维读取后端字段。
    expect(screen.getByText('Cache Write (1h)')).toBeVisible()
    expect(screen.getByText('Cache Write (12h)')).toBeVisible()
    expect(screen.getByText('Image output')).toBeVisible()
    expect(screen.getByText('Image cache')).toBeVisible()
  })
})
