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
import { describe, expect, it } from 'vitest'

import { ModelCard } from '../components/model-card'
import { FILTER_ALL } from '../constants'
import { PricingComparisonProvider } from '../hooks/use-pricing-comparison'
import type { PricingComparisonState } from '../hooks/use-pricing-comparison-hooks'
import { pricingComparisonKey } from '../lib/backend-comparison'
import type {
  PricingComparisonDimension,
  PricingComparisonResult,
  PricingModel,
} from '../types'

function verifiedDimension(ratio: string): PricingComparisonDimension {
  return { official: '1', uter: '1', ratio, status: 'VERIFIED' }
}

function comparisonResult(
  model: PricingModel,
  dimensions: Record<string, PricingComparisonDimension>,
  badgeRatio: string
): PricingComparisonResult {
  return {
    model: model.model_name,
    dimensions,
    badge: { visible: true, ratio: badgeRatio, basis: 'FIRST_TIER' },
    verification_status: 'VERIFIED',
    freshness_status: 'CURRENT_VERIFIED',
  }
}

function renderCard(model: PricingModel, comparison: PricingComparisonResult) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  const state: PricingComparisonState = {
    results: { [pricingComparisonKey(model, FILTER_ALL)]: comparison },
    loading: false,
    failed: false,
    group: FILTER_ALL,
    errors: {},
  }
  return render(
    <QueryClientProvider client={queryClient}>
      <PricingComparisonProvider value={state}>
        <ModelCard
          model={model}
          onClick={() => {}}
          priceRate={1}
          usdExchangeRate={1}
          tokenUnit='M'
          selectedGroup={FILTER_ALL}
          pricingSource='channel'
          officialPrices={{ [model.model_name]: {} }}
        />
      </PricingComparisonProvider>
    </QueryClientProvider>
  )
}

const imageOutputModel: PricingModel = {
  id: 15719,
  model_name: 'gemini-3.1-flash-image',
  quota_type: 0,
  model_ratio: 0,
  completion_ratio: 0,
  enable_groups: ['gemini-image-preview'],
  channels: ['优特-Router'],
  channel_price_provider: 'uterroute',
  billing_mode: 'tiered_expr',
  billing_expr:
    'tier("base", p * 0.25 + c * 0.375 + cr * 0.25 + cc * 0.375 + img_o * 60 + img_cr * 10)',
  card_original_price: {
    range_name: 'card_original',
    input_per_million_usd: 0.5,
    output_per_million_usd: 0.75,
    cache_per_million_usd: 0.5,
    create_cache_per_million_usd: 0.75,
    image_output_per_million_usd: 120,
    image_cache_per_million_usd: 20,
    unit: 'per_1m_token',
  },
}

const minimaxModel: PricingModel = {
  id: 13169,
  model_name: 'MiniMax-H3-Max',
  quota_type: 2,
  model_ratio: 0,
  completion_ratio: 1,
  model_price: 0,
  enable_groups: ['minimax-h3'],
  channels: ['优特-Router'],
  channel_price_provider: 'uterroute',
  billing_mode: 'tiered_expr',
  billing_expr:
    'has(lower(param("metadata.parameters.resolution")), "480") || has(lower(param("size")), "480") ? tier("480p", duration * 0.0295522388) : tier("768p", duration * 0.0447761195)',
  billing_usage_schema: {
    resolution: { enum: ['480P', '720P', '1080P'] },
    seconds: { type: 'number', unit: 'second' },
  },
  card_original_price: {
    range_name: 'card_original',
    per_unit_usd: 0.0746268657,
    unit: 'per_second',
  },
  card_original_tiers: [
    { label: '480p', usd: 0.0492537313, dimension: 'per_second' },
    { label: '768p', usd: 0.0746268657, dimension: 'per_second' },
  ],
}

describe('定价卡片展示层交叉验证', () => {
  it('图像输出与图像缓存维度必须渲染后端验证过的折扣', () => {
    renderCard(
      imageOutputModel,
      comparisonResult(
        imageOutputModel,
        {
          input: verifiedDimension('0.5000'),
          output: verifiedDimension('0.5000'),
          cache_read: verifiedDimension('0.5000'),
          cache_write: verifiedDimension('0.5000'),
          image_output: verifiedDimension('0.5000'),
          image_cache: verifiedDimension('0.5000'),
        },
        '0.5000'
      )
    )
    expect(screen.getByText('x0.5')).toBeTruthy()
    expect(screen.getAllByText('-50%').length).toBeGreaterThan(0)
    expect(screen.getByText('$120', { exact: false })).toBeTruthy()
    expect(screen.getByText('$60', { exact: false })).toBeTruthy()
  })

  it('按秒多档模型的每一档都必须渲染后端验证过的折扣', () => {
    renderCard(
      minimaxModel,
      comparisonResult(
        minimaxModel,
        {
          per_second: verifiedDimension('0.6000'),
          'tier:480p': verifiedDimension('0.6000'),
          'tier:768p': verifiedDimension('0.6000'),
        },
        '0.6000'
      )
    )
    expect(screen.getByText('x0.6')).toBeTruthy()
    expect(screen.getAllByText('-40%').length).toBeGreaterThanOrEqual(2)
    expect(screen.getByText('$0.07', { exact: false })).toBeTruthy()
    expect(screen.getByText('$0.04', { exact: false })).toBeTruthy()
  })
})
