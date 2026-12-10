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
import type { PricingModel } from '../types'

/**
 * B1 根因回归（2026-12-10 用户反馈）：视频模型的优特售价有多档（如 480p/720p/768p），
 * 但标着 "Original/官方" 的划线行只显示一档、第二档空白。根因是优特原价
 * (card_original_price) 只有单档标量，而上游 billing_expr 的多档真值被有损
 * 压缩丢弃。修复后端下发 card_original_tiers 全档真值，划线行逐档对齐渲染。
 *
 * 硬约束：划线行的每个金额都必须是传入的真值，零推算、零跨档对齐。
 */
function renderCard(model: PricingModel) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  const comparisonState: PricingComparisonState = {
    results: {},
    loading: false,
    failed: true,
    group: FILTER_ALL,
    errors: {},
  }
  return render(
    <QueryClientProvider client={queryClient}>
      <PricingComparisonProvider value={comparisonState}>
        <ModelCard
          model={model}
          onClick={() => {}}
          priceRate={1}
          usdExchangeRate={1}
          tokenUnit='M'
          selectedGroup='all'
          pricingSource='models.dev'
          officialPrices={{ [model.model_name]: {} }}
        />
      </PricingComparisonProvider>
    </QueryClientProvider>
  )
}

const videoSchema = {
  resolution: { enum: ['480P', '720P', '1080P'] },
  seconds: { type: 'number', unit: 'second' },
}

const twoTierCases = [
  {
    name: '视频模型两档优特原价真值逐档显示',
    modelName: 'wan3.0-video-strike-test',
    saleExpr: `has(lower(param("size")), "480") || has(lower(param("size")), "720") ? tier("480p", duration * 0.08) : tier("720p", duration * 0.12)`,
    originalTiers: [
      { label: '480p', usd: 0.1, currency: 'USD', source: 'billing_expr' },
      { label: '720p', usd: 0.15, currency: 'USD', source: 'billing_expr' },
    ],
    // 划线行必须出现的两个真值金额，零推算
    wantTexts: ['$0.1', '$0.15'],
  },
]

describe('优特原价多档划线行（B1）', () => {
  for (const tc of twoTierCases) {
    it(tc.name, () => {
      const model = {
        id: 1,
        model_name: tc.modelName,
        quota_type: 0, // tiered_expr 在显示契约里保持 0，走 dynamicSummary 分支
        model_ratio: 0,
        completion_ratio: 1,
        model_price: 0,
        enable_groups: ['default'],
        channels: ['优特-Router'],
        billing_mode: 'tiered_expr',
        billing_expr: tc.saleExpr,
        billing_usage_schema: videoSchema,
        card_original_tiers: tc.originalTiers,
      } as unknown as PricingModel

      renderCard(model)

      const row = screen.getByTestId('card-original-multi-tier-row')
      expect(row).toBeTruthy()
      // 逐档真值都必须显示，第二档不再空白
      for (const text of tc.wantTexts) {
        expect(row.textContent).toContain(text)
      }
      // 档位标签按优特售价档位对齐显示
      expect(row.textContent).toContain('480')
      expect(row.textContent).toContain('720')
    })
  }

  it('无 card_original_tiers 时不渲染多档行（回退旧单档路径）', () => {
    const model = {
      id: 2,
      model_name: 'legacy-single-tier',
      quota_type: 0,
      model_ratio: 0,
      completion_ratio: 1,
      model_price: 0,
      enable_groups: ['default'],
      channels: ['优特-Router'],
      billing_mode: 'tiered_expr',
      billing_expr: `tier("480p", duration * 0.02) : tier("768p", duration * 0.03)`,
      billing_usage_schema: videoSchema,
      // 无 card_original_tiers
    } as unknown as PricingModel

    renderCard(model)
    expect(screen.queryByTestId('card-original-multi-tier-row')).toBeNull()
  })
})
