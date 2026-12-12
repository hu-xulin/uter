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
import { describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { ModelDetailsContent } from '../components/model-details'
import { QUOTA_TYPE_VALUES } from '../constants'
import type { PricingModel } from '../types'

vi.mock('@visactor/react-vchart', () => ({ VChart: () => null }))

function renderDetails(model: PricingModel) {
  vi.spyOn(api, 'get').mockResolvedValue({ data: { data: { groups: [] } } })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <ModelDetailsContent
        model={model}
        groupRatio={{ default: 1 }}
        usableGroup={{ default: { desc: '', ratio: 1 } }}
        endpointMap={{}}
        autoGroups={[]}
        priceRate={1}
        usdExchangeRate={6.69}
        tokenUnit='M'
      />
    </QueryClientProvider>
  )
}

/**
 * 详情弹窗「按分组定价」区的 1x 基准价来自本站 model_ratio（优特价），
 * 不是厂商官网价。文案必须叫 Uter sale price (1x)，避免与卡片上的 Uter original price 混淆。
 */
describe('详情弹窗 1x 基准价文案', () => {
  it('token 模型：1x 基准价标注为 Uter sale price (1x)，不出现 Official price (1x)', () => {
    renderDetails({
      id: 1,
      model_name: 'claude-opus-5-5',
      quota_type: 0,
      model_ratio: 0.6,
      completion_ratio: 5,
      enable_groups: ['default'],
      group_ratio: { default: 1 },
    })
    expect(
      screen.getAllByText(/Uter sale price \(1x\)/i).length
    ).toBeGreaterThan(0)
    expect(screen.queryByText(/Official price \(1x\)/i)).not.toBeInTheDocument()
  })

  it('按次计费模型：1x 基准价同样标注为 Uter sale price (1x)', () => {
    renderDetails({
      id: 2,
      model_name: 'image-model',
      quota_type: QUOTA_TYPE_VALUES.REQUEST,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
      group_ratio: { default: 1 },
      model_price: 2,
    })
    expect(
      screen.getAllByText(/Uter sale price \(1x\)/i).length
    ).toBeGreaterThan(0)
    expect(screen.queryByText(/Official price \(1x\)/i)).not.toBeInTheDocument()
  })

  it('动态定价模型：1x 摘要同样标注为 Uter sale price (1x)', () => {
    renderDetails({
      id: 3,
      model_name: 'dynamic-model',
      quota_type: 0,
      model_ratio: 0.3,
      completion_ratio: 1,
      enable_groups: ['default'],
      group_ratio: { default: 1 },
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("standard", p * 2 + c * 8)',
    })
    expect(
      screen.getAllByText(/Uter sale price \(1x\)/i).length
    ).toBeGreaterThan(0)
    expect(screen.queryByText(/Official price \(1x\)/i)).not.toBeInTheDocument()
  })
})
