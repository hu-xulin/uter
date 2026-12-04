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

import { ModelCard } from '../components/model-card'
import type { PricingModel } from '../types'

vi.mock('@/hooks/use-admin', () => ({ useIsSuperAdmin: () => false }))

function renderCard(model: PricingModel) {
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
      />
    </QueryClientProvider>
  )
}

// 方案 §13.3：页面不能使用首字母占位代替应当存在的厂商 Logo；资源缺失时
// 使用统一的明确缺失状态。既有 Alibaba/Qwen.Color 品牌兜底不受影响。
describe('模型卡片 Logo 缺失态', () => {
  it('没有可用 Logo 时显示统一缺失状态而不是首字母', () => {
    renderCard({
      id: 1,
      model_name: 'unknown-brand-model',
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
    })
    const missing = screen.getByTestId('model-logo-missing')
    expect(missing.getAttribute('title')).toBe('Model logo unavailable')
    // 首字母占位已被移除，不得残留单个大写字母充当图标。
    expect(screen.queryByText('U')).toBeNull()
  })

  it('有产品 Logo 时不显示缺失状态', () => {
    renderCard({
      id: 2,
      model_name: 'gpt-6-astra',
      icon: 'OpenAI.Mono',
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
    })
    expect(screen.queryByTestId('model-logo-missing')).toBeNull()
  })
})
