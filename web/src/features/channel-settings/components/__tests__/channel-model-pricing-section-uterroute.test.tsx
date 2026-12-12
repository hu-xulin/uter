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
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import {
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_ROUTE,
} from '../../constants'
import { ChannelModelPricingSection } from '../channel-model-pricing-section'

/**
 * 优特-Router 编辑渠道「价格与定价」的逐模型明细必须按运营口径展示五类价格与折扣比例：
 * 官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价。
 * 五个值都来自后端不同字段，任何一处回退成别的价格都会让运营读错成本。
 */
function uterRoutePricingItem() {
  return {
    channel_id: 7,
    model_name: 'router-model',
    provider: 'uterroute',
    currency: 'USD',
    pricing_source: 'uterroute-official',
    pricing_status: 'configured',
    pricing_version: 'v1',
    price_supported: true,
    fetched_at: 1,
    updated_at: 2,
    official: {
      currency: 'USD',
      unit: 'per_1m_token',
      tiers: [
        {
          range_name: 'base',
          unit: 'per_1m_token',
          input_per_million_usd: 5,
          output_per_million_usd: 25,
        },
      ],
      card_original_price: {
        range_name: 'base',
        unit: 'per_1m_token',
        input_per_million_usd: 4,
        output_per_million_usd: 20,
      },
      channel_original_price: {
        range_name: 'base',
        unit: 'per_1m_token',
        input_per_million_usd: 4,
        output_per_million_usd: 20,
      },
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("base", p * 4 + c * 20)',
      expression_status: 'EXECUTABLE',
      source: 'uterroute-official',
      fetched_at: 1,
    },
    upstream_quote: {
      price_basis: 'CHANNEL_DISCOUNT',
      currency: 'USD',
      unit: 'per_1m_token',
      input_per_million_usd: 0.5553,
      output_per_million_usd: 2.7765,
      source: 'uterroute-expression',
    },
    purchase: {
      verified: false,
      source: 'uterroute:/api/pricing#purchase',
      pricing: {
        mode: 'tiered_expr',
        billing_expr: 'tier("base", p * 0.5236 + c * 2.618)',
        tiers: [
          {
            range_name: 'channel',
            unit: 'per_1m_token',
            input_per_million_usd: 0.5236,
            output_per_million_usd: 2.618,
          },
        ],
        updated_at: 3,
      },
    },
    internal: {
      mode: 'tiered_expr',
      billing_expr: 'tier("base", p * 0.5553 + c * 2.7765)',
      source: 'uterroute-discount',
      updated_at: 3,
    },
  }
}

function renderSection(channelType: number) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <ChannelModelPricingSection
        channelId={7}
        channelType={channelType}
        publishedModels={['router-model']}
      />
    </QueryClientProvider>
  )
}

beforeEach(() => {
  vi.restoreAllMocks()
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url.endsWith('/model_pricing')) {
      return {
        data: {
          success: true,
          data: { channel_id: 7, items: [uterRoutePricingItem()] },
        },
      }
    }
    return { data: { success: true, data: { channel_id: 7, items: [] } } }
  })
})

test('优特-Router 编辑明细按运营口径展示五类价格与折扣比例且各自取到对应字段', async () => {
  renderSection(CHANNEL_TYPE_UTER_ROUTE)

  // 等模型行渲染完再断言，避免匹配到顶部说明段落里的旧措辞。
  expect(await screen.findByText('router-model')).toBeVisible()

  // ①官网原价取 official.tiers 首档，独立于 ②③。
  const official = screen.getByText(/^Vendor official price:/)
  expect(official.textContent).toContain('$5.0000')

  // ②渠道原价取 card_original_price（billing_expr 首档系数原值）。
  const channelOriginal = screen.getByText(/^Channel original price:/)
  expect(channelOriginal.textContent).toContain('$4.0000')

  // ③优特原价取 channel_original_price，不乘成本率汇率。
  const uterOriginal = screen.getByText(/^Uter original price:/)
  expect(uterOriginal.textContent).toContain('$4.0000')

  // ④渠道售价取上游报价，不得用官方价冒充。
  const channelSale = screen.getByText(/^Channel sale price:/)
  expect(channelSale.textContent).toContain('$0.5553')

  // ⑤优特进价取 purchase.pricing 首档，不得回退成 ③ 或 ④。
  const purchase = screen.getByText(/^Uter purchase price:/)
  expect(purchase.textContent).toContain('$0.5236')
  expect(purchase.textContent).not.toContain('$0.5553')

  // 旧名字必须彻底消失，避免同一个价格出现两套叫法。顶部说明段落不属于
  // 价格标签，所以只锚定以冒号开头的明细行。
  expect(screen.queryByText(/^Upstream official price:/)).toBeNull()
  expect(screen.queryByText(/^Upstream channel price:/)).toBeNull()
  expect(screen.queryByText(/^Contract cost:/)).toBeNull()
})

test('其他品牌渠道统一使用新价格名，不保留 Router 专属旧标签', async () => {
  renderSection(CHANNEL_TYPE_UTER_CLAUDE)

  expect(await screen.findByText('router-model')).toBeVisible()

  expect(screen.getByText(/^Vendor official price:/)).toBeVisible()
  expect(screen.getByText(/^Uter original price:/)).toBeVisible()
  expect(screen.getByText(/^Channel original price:/)).toBeVisible()
  expect(screen.getByText(/^Channel sale price:/)).toBeVisible()
  expect(screen.getByText(/^Uter sale price:/)).toBeVisible()
  expect(screen.getByText(/^Uter purchase price:/)).toBeVisible()

  expect(screen.queryByText(/^Upstream official price:/)).toBeNull()
  expect(screen.queryByText(/^Upstream channel price:/)).toBeNull()
  expect(screen.queryByText(/^Contract cost:/)).toBeNull()
  expect(screen.queryByText(/^Router vendor original price:/)).toBeNull()
  expect(screen.queryByText(/^Router channel original price:/)).toBeNull()
  expect(screen.queryByText(/^Router official base price:/)).toBeNull()
  expect(screen.queryByText(/^Router channel sale price:/)).toBeNull()
  expect(screen.queryByText(/^Router purchase cost:/)).toBeNull()
})

test('同模型多分组分别展示，人工编辑回传所点分组的价格身份', async () => {
  const groupedItem = (group: string) => ({
    ...uterRoutePricingItem(),
    condition_key: `upstream_group:${group}`,
    upstream_group: group,
    pricing_version: `v-${group}`,
  })
  vi.mocked(api.get).mockImplementation(async (url) => {
    if (String(url).endsWith('/model_pricing')) {
      return {
        data: {
          success: true,
          data: {
            channel_id: 7,
            items: [groupedItem('claude'), groupedItem('claude-aws')],
          },
        },
      }
    }
    return { data: { success: true, data: { items: [] } } }
  })
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: groupedItem('claude-aws') },
  })

  renderSection(CHANNEL_TYPE_UTER_ROUTE)
  expect(await screen.findAllByText('router-model')).toHaveLength(2)
  expect(screen.getByText('claude')).toBeVisible()
  expect(screen.getByText('claude-aws')).toBeVisible()

  fireEvent.click(
    screen.getByRole('button', {
      name: /router-model · claude-aws · configured/,
    })
  )
  const editButton = screen.getByRole('button', { name: 'Edit' })
  fireEvent.click(editButton)
  fireEvent.click(screen.getByRole('button', { name: 'Save' }))

  await waitFor(() => expect(put).toHaveBeenCalledTimes(1))
  expect(put).toHaveBeenCalledWith(
    '/api/channel-setting/7/model_pricing',
    expect.objectContaining({
      model_name: 'router-model',
      condition_key: 'upstream_group:claude-aws',
      upstream_group: 'claude-aws',
    }),
    expect.anything()
  )
})
