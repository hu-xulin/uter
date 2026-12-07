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
import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { ModelCard } from '../components/model-card'
import { PriceMetricOfficial } from '../components/price-with-official'
import { PricingComparisonProvider } from '../hooks/use-pricing-comparison'
import { pricingComparisonKey } from '../lib/backend-comparison'
import type { PricingComparisonResult, PricingModel } from '../types'

/**
 * 官方价行始终划线的口径（2026-12-03 用户反馈）：
 * 折扣倍率 >= 1（x1.0 持平、x1.05 溢价）时官方价同样要划线。
 *
 * 划线表达的是「这一行是官方参考价」，与当前优特价是高是低无关：
 * - 折扣（x0.6）：官方价划线 + -N%（既有行为）
 * - 持平（x1.0）：官方价划线，不显示 -N%
 * - 溢价（x1.05）：官方价划线 + x1.05
 * 唯一不划线的是「没有有效官方价」（缺维度显示 '-' / '—'），
 * 因为划线一条不存在的参考价会误导读者。
 */

function tokenModel(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'strike-parity-model',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 1,
    enable_groups: ['default'],
    group_ratio: { default: 1 },
    ...overrides,
  }
}

function comparisonFor(
  model: PricingModel,
  ratio: number
): PricingComparisonResult {
  const ratioText = ratio.toFixed(6)
  return {
    model: model.model_name,
    dimensions: {
      input: {
        official: '2.000000',
        utter: (ratio * 2).toFixed(6),
        ratio: ratioText,
        status: 'VERIFIED',
      },
    },
    badge: { visible: true, ratio: ratioText },
    verification_status: 'VERIFIED',
    freshness_status: 'CURRENT_VERIFIED',
  }
}

function renderCard(model: PricingModel, ratio?: number) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  const comparison =
    ratio === undefined ? undefined : comparisonFor(model, ratio)
  return render(
    <QueryClientProvider client={queryClient}>
      <PricingComparisonProvider
        value={{
          results: comparison
            ? { [pricingComparisonKey(model, 'default')]: comparison }
            : {},
          loading: false,
          failed: !comparison,
          group: 'default',
          errors: {},
        }}
      >
        <ModelCard
          model={model}
          onClick={() => {}}
          priceRate={1}
          usdExchangeRate={1}
          tokenUnit='M'
          selectedGroup='default'
          pricingSource='models.dev'
          officialPrices={{
            [model.model_name]: { model_ratio: 1, official_usd_input: 2 },
          }}
        />
      </PricingComparisonProvider>
    </QueryClientProvider>
  )
}

describe('官方价行在 x1.0 / x1.05 也要划线', () => {
  it.each([
    { name: '持平 x1.0', ratio: 1, markup: null },
    { name: '溢价 x1.05', ratio: 1.05, markup: 'x1.05' },
    { name: '折扣 x0.8', ratio: 0.8, markup: null },
  ])('表格视图 PriceMetricOfficial：$name 官方价划线', ({ ratio, markup }) => {
    const model = tokenModel({ model_ratio: ratio })
    const { container } = render(
      <PriceMetricOfficial
        model={model}
        type='input'
        label='Input'
        unit='/ 1M Tokens'
        tokenUnit='M'
        priceRate={1}
        usdExchangeRate={1}
        selectedGroup='default'
        officialPreset={{ model_ratio: 1, official_usd_input: 2 }}
        comparison={comparisonFor(model, ratio)}
      />
    )
    const strike = container.querySelector('.line-through')
    expect(strike).not.toBeNull()
    expect(strike?.textContent).toMatch(/\$/)
    if (markup) {
      expect(container.textContent).toContain(markup)
    }
  })

  it.each([
    { name: '持平 x1.0', ratio: 1, markup: null },
    { name: '溢价 x1.05', ratio: 1.05, markup: 'x1.05' },
  ])('卡片视图 token 维度：$name 官方价划线', ({ ratio, markup }) => {
    const { container } = renderCard(tokenModel({ model_ratio: ratio }), ratio)
    const strikes = container.querySelectorAll('.line-through')
    // 至少 input 维度有有效官方价并划线（x0.6/x1.0/x1.05 一致）。
    expect(strikes.length).toBeGreaterThanOrEqual(1)
    if (markup) {
      expect(container.textContent).toContain(markup)
    }
  })

  it('缺官方价维度时显示 "-"，不得划线', () => {
    const { container } = render(
      <PriceMetricOfficial
        model={tokenModel({ model_ratio: 1 })}
        type='input'
        label='Input'
        unit='/ 1M Tokens'
        tokenUnit='M'
        priceRate={1}
        usdExchangeRate={1}
        selectedGroup='default'
        // preset 存在但缺 input 维度 → 官方价不可比
        // （运行时结构为 { model_ratio?, completion_ratio? }，props 类型标注偏窄）
        officialPreset={
          { completion_ratio: 2 } as unknown as Record<string, number>
        }
      />
    )
    expect(container.querySelector('.line-through')).toBeNull()
  })

  it('后端比较缺失时不显示本地推算的溢价', () => {
    const model = tokenModel({ model_ratio: 1.05 })
    const { container } = render(
      <PriceMetricOfficial
        model={model}
        type='input'
        label='Input'
        unit='/ 1M Tokens'
        tokenUnit='M'
        priceRate={1}
        usdExchangeRate={1}
        selectedGroup='default'
        officialPreset={{ model_ratio: 1, official_usd_input: 2 }}
      />
    )
    expect(container.textContent).not.toContain('x1.05')
  })
})
