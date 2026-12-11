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
import i18next from 'i18next'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { ModelCard } from '../components/model-card'
import type { PricingModel } from '../types'

/**
 * 单位只在计费徽标行出现一次（2026-12-03 用户反馈）。
 *
 * 过去只有动态档位模型能在徽标后带单位：wan2.2-s2v 走 per-second 分支时
 * 徽标为空、价格行却仍写「/ 秒」；quota_type=1 的图片模型则在徽标下方
 * 另起一行「按次」。两类都必须与 wan3.0-video-prime 统一样式。
 */

function renderCard(
  model: PricingModel,
  official: Record<string, number> = {}
) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <ModelCard
        model={model}
        onClick={() => {}}
        priceRate={1}
        usdExchangeRate={1}
        tokenUnit='M'
        selectedGroup='all'
        pricingSource='models.dev'
        officialPrices={{ [model.model_name]: official }}
      />
    </QueryClientProvider>
  )
}

let previousLanguage: string

beforeEach(async () => {
  previousLanguage = i18next.language
  await i18next.changeLanguage('zhCN')
})

afterEach(async () => {
  await i18next.changeLanguage(previousLanguage)
})

type UnitCase = {
  name: string
  model: PricingModel
  official?: Record<string, number>
  expectedSuffix: string
  forbiddenText: string
}

const cases: UnitCase[] = [
  {
    name: '按秒视频模型：徽标带 / 1秒 视频，价格行不再重复 / 秒',
    model: {
      id: 1,
      model_name: 'wan2.2-s2v',
      quota_type: 2,
      model_ratio: 0,
      model_price: 0,
      enable_groups: ['default'],
      channel_internal_per_second_usd: 0.05997,
      channel_official_per_second_usd: 0.074963,
      billing_usage_schema: {
        resolution: { enum: ['480P', '720P'] },
        seconds: { type: 'number', unit: 'second' },
      },
    } as unknown as PricingModel,
    expectedSuffix: 'Second metering（/ 1秒 视频）',
    forbiddenText: '/ 秒',
  },
  {
    name: '按秒 ASR 模型：徽标带 / 1秒 音频，不误写视频',
    model: {
      id: 2,
      model_name: 'qwen-audio-3.0-asr-flash',
      quota_type: 2,
      model_ratio: 0,
      model_price: 0,
      enable_groups: ['default'],
      channel_internal_per_second_usd: 0.000026,
      channel_official_per_second_usd: 0.000033,
    } as unknown as PricingModel,
    expectedSuffix: 'Second metering（/ 1秒 音频）',
    forbiddenText: '/ 秒',
  },
  {
    name: '按次图片模型：徽标带 / 1次，不再单独渲染「按次」表头',
    model: {
      id: 3,
      model_name: 'wan2.7-image-pro',
      category: 'image',
      quota_type: 1,
      model_ratio: 0,
      completion_ratio: 0,
      model_price: 0.0648,
      enable_groups: ['default'],
      billing_usage_schema: {
        image_count: { type: 'number', unit: 'count' },
      },
    } as unknown as PricingModel,
    official: { official_price_per_request: 0.072 },
    expectedSuffix: 'Image metering（/ 1张 图片）',
    forbiddenText: 'Per-request',
  },
  {
    name: '按次计费模型无 schema 时仍显示 / 1次',
    model: {
      id: 4,
      model_name: 'gemini-3.1-flash-image-preview',
      category: 'image',
      quota_type: 1,
      model_ratio: 0,
      model_price: 0.0755,
      enable_groups: ['default'],
    } as unknown as PricingModel,
    expectedSuffix: 'Image metering（/ 1张 图片）',
    forbiddenText: 'Per-request',
  },
]

describe('计费单位徽标统一展示', () => {
  it.each(cases)('$name', (item) => {
    const { container } = renderCard(item.model, item.official)
    const text = container.textContent ?? ''
    expect(text).toContain(item.expectedSuffix)
    expect(text).not.toContain(item.forbiddenText)
  })

  it('按次图片模型不出现独立「按次」表头节点', () => {
    renderCard(cases[2].model, cases[2].official)
    expect(screen.queryByText('Per-request')).not.toBeInTheDocument()
  })
})
