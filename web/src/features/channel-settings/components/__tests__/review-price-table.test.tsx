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
import { render, screen } from '@testing-library/react'
import type { ComponentProps } from 'react'
import { beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { ReviewPriceTable } from '../review-price-table'

const REVIEW_HEADERS = [
  'Model',
  'Channel original price',
  'Channel sale price',
  'Channel discount',
  'Uter original price',
  'Uter sale price',
  'Uter discount',
  'Review status',
]

function tokenItem() {
  return {
    channel_id: 7,
    model_name: 'router-model',
    provider: 'uterroute',
    region: '',
    deployment_id: '',
    currency: 'USD',
    pricing_status: 'configured',
    pricing_source: 'uterroute-official',
    pricing_version: 'v1',
    price_supported: true,
    fetched_at: 1,
    updated_at: 2,
    stale: false,
    fetched_age_hours: 0,
    official: {
      currency: 'USD',
      unit: 'per_1m_token',
      tiers: [
        {
          range_name: 'official',
          unit: 'per_1m_token',
          input_per_million_usd: 6,
          output_per_million_usd: 30,
        },
      ],
      channel_original_price: {
        range_name: 'channel_original',
        unit: 'per_1m_token',
        input_per_million_usd: 4,
        output_per_million_usd: 20,
      },
      card_original_price: {
        range_name: 'card_original',
        unit: 'per_1m_token',
        input_per_million_usd: 5,
        output_per_million_usd: 25,
      },
      source: 'uterroute-official',
      fetched_at: 1,
    },
    upstream_quote: {
      price_basis: 'CHANNEL_DISCOUNT',
      currency: 'USD',
      unit: 'per_1m_token',
      input_per_million_usd: 2,
      output_per_million_usd: 10,
      source: 'uterroute-expression',
    },
    internal: {
      mode: 'tiered_expr' as const,
      billing_expr: 'tier("base", p * 3 + c * 15)',
      tiers: [
        {
          range_name: 'base',
          unit: 'per_1m_token',
          input_per_million_usd: 3,
          output_per_million_usd: 15,
        },
      ],
      updated_at: 2,
    },
  }
}

function renderTable(
  props: Partial<ComponentProps<typeof ReviewPriceTable>> = {}
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <ReviewPriceTable channelId={7} {...props} />
    </QueryClientProvider>
  )
}

beforeEach(() => {
  vi.restoreAllMocks()
})

test('确认区块逐模型展示六列价格与倍率折扣', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [tokenItem()] } },
  })
  renderTable({ models: ['router-model'] })

  expect(await screen.findByText('router-model')).toBeVisible()
  for (const header of REVIEW_HEADERS) {
    expect(screen.getByText(header)).toBeVisible()
  }
  // ①渠道原价 / ④渠道售价 / ⑤优特售价各自取独立字段，互不回填。
  expect(screen.getByText('$4.0000 / $20.0000')).toBeVisible()
  expect(screen.getByText('$2.0000 / $10.0000')).toBeVisible()
  expect(screen.getByText('$5.0000 / $25.0000')).toBeVisible()
  expect(screen.getByText('$3.0000 / $15.0000')).toBeVisible()
  // 渠道折扣与优特折扣都只显示一个倍率，避免同值重复：
  // 渠道折扣 = ④/② = 2/4 = x0.5；优特折扣 = 优特售价/③ = 3/5 = x0.6。
  expect(screen.getByText('x0.5')).toBeVisible()
  expect(screen.getByText('x0.6')).toBeVisible()
  // 2/4、3/5 均为合法折扣：复核状态为正确。
  expect(screen.getByText('Correct')).toBeVisible()
})

test('渠道售价为负时复核状态显示错误并给出原因', async () => {
  const item = tokenItem()
  const quote = item.upstream_quote
  if (!quote) throw new Error('missing upstream quote')
  quote.input_per_million_usd = -4
  quote.output_per_million_usd = -20
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [item] } },
  })
  renderTable({ models: ['router-model'] })

  expect(await screen.findByText('Incorrect')).toBeVisible()
  expect(
    screen.getByTitle(/Channel discount must be a positive finite number/)
  ).toBeVisible()
})

test('折扣加点加价（倍率 > 1）为合法配置，复核状态正确', async () => {
  const item = tokenItem()
  const tier = item.internal.tiers[0]
  if (!tier) throw new Error('missing internal tier')
  tier.input_per_million_usd = 5.5
  tier.output_per_million_usd = 27.5
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [item] } },
  })
  renderTable({ models: ['router-model'] })

  expect(await screen.findByText('Correct')).toBeVisible()
})

test('确认区块按 per-unit 模型展示单一倍率折扣', async () => {
  const item = tokenItem()
  const perSecondTier = {
    range_name: 'per_second',
    unit: 'per_second',
    per_unit_usd: 2,
  }
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        channel_id: 7,
        items: [
          {
            ...item,
            official: {
              ...item.official,
              tiers: [perSecondTier],
              channel_original_price: perSecondTier,
              card_original_price: { ...perSecondTier, per_unit_usd: 5 },
            },
            upstream_quote: {
              ...item.upstream_quote,
              unit: 'per_second',
              per_unit_usd: 1,
            },
            internal: {
              mode: 'per_second',
              per_second_usd: 3.75,
              updated_at: 2,
            },
          },
        ],
      },
    },
  })
  renderTable({ models: ['router-model'] })

  expect(await screen.findByText('router-model')).toBeVisible()
  expect(screen.getByText('$2.0000 · Per second')).toBeVisible()
  expect(screen.getByText('$1.0000 · Per second')).toBeVisible()
  expect(screen.getByText('x0.5')).toBeVisible()
  expect(screen.getByText('x0.75')).toBeVisible()
})

test('创建态 channelId=0 仍展示完整表头且不请求价格', () => {
  const get = vi.spyOn(api, 'get')
  renderTable({ channelId: 0, models: [] })

  expect(
    screen.getByText('Create a draft channel to fetch prices.')
  ).toBeVisible()
  for (const header of REVIEW_HEADERS) {
    expect(screen.getByText(header)).toBeVisible()
  }
  expect(get).not.toHaveBeenCalled()
})

test('创建态 channelId=0 用只读预览行渲染价格复核', () => {
  const get = vi.spyOn(api, 'get')
  renderTable({
    channelId: 0,
    models: ['router-model'],
    previewItems: [tokenItem()],
  })

  expect(screen.getByText('router-model')).toBeVisible()
  expect(screen.getByText('$4.0000 / $20.0000')).toBeVisible()
  expect(screen.getByText('$2.0000 / $10.0000')).toBeVisible()
  expect(screen.getByText('Correct')).toBeVisible()
  expect(get).not.toHaveBeenCalled()
})

test('确认区块无价格记录时仍展示完整表头', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [] } },
  })
  renderTable({ models: ['router-model'] })

  expect(
    await screen.findByText(
      'No channel pricing records yet. Sync the channel catalog first.'
    )
  ).toBeVisible()
  for (const header of REVIEW_HEADERS) {
    expect(screen.getByText(header)).toBeVisible()
  }
})
