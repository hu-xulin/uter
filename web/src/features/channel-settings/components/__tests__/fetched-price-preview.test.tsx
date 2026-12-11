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
import type { ComponentProps } from 'react'
import { beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import {
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_BAILIAN,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_ROUTE,
  usesSixPricePreview,
} from '../../constants'
import type {
  ChannelModelPricingRecord,
  ChannelOfficialPricingTier,
} from '../../types'
import {
  FetchedPricePreview,
  PricePreviewTable,
  SixPricePreviewTable,
} from '../fetched-price-preview'

function pricingItem() {
  return {
    channel_id: 7,
    model_name: 'qwen-plus',
    provider: 'aliyun-bailian',
    region: 'cn-beijing',
    deployment_id: '',
    currency: 'CNY',
    pricing_source: 'bailian-official',
    pricing_status: 'official_only',
    pricing_version: 'v1',
    price_supported: true,
    fetched_at: 1,
    updated_at: 2,
    stale: false,
    fetched_age_hours: 0,
    official: {
      currency: 'CNY',
      unit: 'per_1m_token',
      tiers: [
        {
          range_name: 'Default',
          input_per_million_usd: 2,
          output_per_million_usd: 4,
          unit: 'per_1m_tokens',
        },
      ],
      channel_original_price: {
        range_name: 'channel_original',
        input_per_million_usd: 2,
        output_per_million_usd: 4,
        unit: 'per_1m_tokens',
      },
      source: 'bailian-official',
      fetched_at: 1,
    },
    upstream_quote: {
      price_basis: 'CHANNEL_CATALOG',
      currency: 'CNY',
      unit: 'per_1m_token',
      input_per_million_usd: 1.5,
      output_per_million_usd: 3,
      source: 'bailian-official',
    },
  }
}

beforeEach(() => {
  vi.restoreAllMocks()
})

function renderPreview(
  props: Partial<ComponentProps<typeof FetchedPricePreview>> = {}
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <FetchedPricePreview channelId={7} {...props} />
    </QueryClientProvider>
  )
}

test('fetched price preview shows official and channel prices per model', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [pricingItem()] } },
  })
  renderPreview()

  expect(await screen.findByText('qwen-plus')).toBeVisible()
  expect(screen.getByText('$2.0000 / $4.0000')).toBeVisible()
  expect(screen.getByText('$1.5000 / $3.0000')).toBeVisible()
  // 渠道折扣 = 渠道售价 / 渠道原价，两个维度分别计算：1.5/2、3/4。
  expect(screen.getByText('Channel discount')).toBeVisible()
  expect(screen.getByText('x0.75 / x0.75')).toBeVisible()
})

type DiscountCase = {
  name: string
  channelOriginalTier: ChannelOfficialPricingTier
  quoteInput: number | undefined
  quoteOutput: number | undefined
  expected: string
}

function tokenTier(
  input: number | undefined,
  output: number | undefined
): ChannelOfficialPricingTier {
  return {
    range_name: 'base',
    unit: 'per_1m_token',
    input_per_million_usd: input,
    output_per_million_usd: output,
  }
}

const discountCases: DiscountCase[] = [
  {
    name: '正常值：两个维度折扣不同',
    channelOriginalTier: tokenTier(10, 50),
    quoteInput: 6,
    quoteOutput: 25,
    expected: 'x0.6 / x0.5',
  },
  {
    name: '前导零小值：0.05997 按两位小数四舍五入',
    channelOriginalTier: tokenTier(10, 50),
    quoteInput: 0.5997,
    quoteOutput: 25,
    expected: 'x0.06 / x0.5',
  },
  {
    name: '渠道原价 input 为 0：该维度不可算，只显示 output',
    channelOriginalTier: tokenTier(0, 50),
    quoteInput: 5,
    quoteOutput: 25,
    expected: 'x0.5',
  },
  {
    name: '渠道原价两个维度都为 0：整体不可用',
    channelOriginalTier: tokenTier(0, 0),
    quoteInput: 5,
    quoteOutput: 25,
    expected: '—',
  },
  {
    name: '渠道原价字段缺失：整体不可用',
    channelOriginalTier: tokenTier(undefined, undefined),
    quoteInput: 5,
    quoteOutput: 25,
    expected: '—',
  },
  {
    name: '渠道售价 input 缺失：只显示 output',
    channelOriginalTier: tokenTier(10, 50),
    quoteInput: undefined,
    quoteOutput: 25,
    expected: 'x0.5',
  },
  {
    name: '负值不合法：该维度不可算',
    channelOriginalTier: tokenTier(-10, 50),
    quoteInput: 5,
    quoteOutput: 25,
    expected: 'x0.5',
  },
]

test.each(discountCases)('渠道折扣矩阵：$name', (caseItem) => {
  const row = {
    ...pricingItem(),
    official: {
      ...pricingItem().official,
      channel_original_price: caseItem.channelOriginalTier,
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      input_per_million_usd: caseItem.quoteInput,
      output_per_million_usd: caseItem.quoteOutput,
    },
  }
  render(<PricePreviewTable items={[row]} />)

  expect(screen.getByText(caseItem.expected)).toBeVisible()
})

test('渠道折扣按 per-unit 模型只显示单值，且可用首档归一化金额', () => {
  const row = {
    ...pricingItem(),
    official: {
      ...pricingItem().official,
      tiers: [{ range_name: 'base', unit: 'per_second', per_unit_usd: 2 }],
      channel_original_price: {
        range_name: 'channel_original',
        unit: 'per_second',
        per_unit_usd: 2,
      },
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      unit: 'per_second',
      per_unit_usd: undefined,
      tiers: [{ range_name: 'base', unit: 'per_second', per_unit_usd: 0.5 }],
    },
  }
  render(<PricePreviewTable items={[row]} />)

  expect(screen.getByText('x0.25')).toBeVisible()
})

test('渠道价不可用时折扣列显示破折号而不是复用官方价', () => {
  const needsReviewRow = {
    ...pricingItem(),
    pricing_status: 'needs_review',
    upstream_quote: {
      price_basis: 'OFFICIAL_REFERENCE',
      currency: 'USD',
      unit: 'per_1m_token',
      input_per_million_usd: 10,
      output_per_million_usd: 50,
      source: 'uterroute-expression',
    },
  }
  render(<PricePreviewTable items={[needsReviewRow]} />)

  // 官方价 $2/$4 仍显示；渠道价列显示 Not available，折扣列显示破折号。
  expect(screen.getByText('$2.0000 / $4.0000')).toBeVisible()
  expect(screen.getByText('Not available')).toBeVisible()
  expect(screen.getByText('—')).toBeVisible()
  expect(screen.queryByText('x5.0 / x12.5')).not.toBeInTheDocument()
})

test('fetched price preview keeps Bailian third-party price as channel price only', () => {
  // DeepSeek/GLM are not Alibaba-owned models. Their help-page quote is a
  // Bailian channel price: it belongs in channel_price_tiers and upstream_quote,
  // never in the official price column.
  const bailianRow = {
    ...pricingItem(),
    model_name: 'deepseek-v4.1-flash',
    official: {
      ...pricingItem().official,
      tiers: [],
      channel_price_tiers: [
        {
          range_name: 'Default',
          input_per_million_usd: 2,
          output_per_million_usd: 4,
          unit: 'per_1m_token',
        },
      ],
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      price_basis: 'CHANNEL_CATALOG',
      input_per_million_usd: 2,
      output_per_million_usd: 4,
    },
  }

  render(<PricePreviewTable items={[bailianRow]} />)

  expect(screen.getByText('Not available')).toBeVisible()
  expect(screen.getByText('$2.0000 / $4.0000')).toBeVisible()
  expect(screen.queryByText('$1.5000 / $3.0000')).not.toBeInTheDocument()
})

test('fetched price preview remaps saved upstream prices to unsaved redirect aliases', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [pricingItem()] } },
  })
  renderPreview({
    modelMapping: '{"qwen-alias":"qwen-plus"}',
    models: ['qwen-alias'],
  })

  expect(await screen.findByText('qwen-alias')).toBeVisible()
  expect(screen.queryByText('qwen-plus')).not.toBeInTheDocument()
  expect(screen.getByText('$2.0000 / $4.0000')).toBeVisible()
  expect(screen.getByText('$1.5000 / $3.0000')).toBeVisible()
})

test('fetched price preview surfaces draft and fetch failures with retry', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [] } },
  })
  const onRetrySetup = vi.fn()
  const onRetryFetch = vi.fn()
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const view = render(
    <QueryClientProvider client={client}>
      <FetchedPricePreview
        channelId={0}
        setupState='failed'
        setupError='draft failed'
        onRetrySetup={onRetrySetup}
      />
    </QueryClientProvider>
  )
  expect(screen.getByText('draft failed')).toBeVisible()
  screen.getByRole('button', { name: 'Retry' }).click()
  expect(onRetrySetup).toHaveBeenCalledTimes(1)

  view.rerender(
    <QueryClientProvider client={client}>
      <FetchedPricePreview
        channelId={7}
        fetchState='failed'
        onRetryFetch={onRetryFetch}
      />
    </QueryClientProvider>
  )
  expect(
    screen.getByText('Failed to fetch prices from the catalog')
  ).toBeVisible()
  screen.getByRole('button', { name: 'Retry' }).click()
  expect(onRetryFetch).toHaveBeenCalledTimes(1)
})

test('fetched price preview shows a sync hint when the catalog is empty', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [] } },
  })
  renderPreview()

  expect(
    await screen.findByText(
      'No prices fetched yet. Sync the channel catalog first.'
    )
  ).toBeVisible()
})

test.each([
  {
    channelType: CHANNEL_TYPE_UTER_API,
    headers: [
      'Model',
      'Official price',
      'Channel price',
      'Channel discount',
      'Billing expression',
    ],
  },
  {
    channelType: CHANNEL_TYPE_UTER_ROUTE,
    headers: [
      'Model',
      'Vendor official price',
      'Channel original price',
      'Uter original price',
      'Channel sale price',
      'Uter purchase price',
      'Channel discount',
    ],
  },
  {
    channelType: CHANNEL_TYPE_UTER_CLAUDE,
    headers: [
      'Model',
      'Vendor official price',
      'Channel original price',
      'Uter original price',
      'Channel sale price',
      'Uter purchase price',
      'Channel discount',
    ],
  },
  {
    channelType: CHANNEL_TYPE_UTER_GPT,
    headers: [
      'Model',
      'Vendor official price',
      'Channel original price',
      'Uter original price',
      'Channel sale price',
      'Uter purchase price',
      'Channel discount',
    ],
  },
  {
    channelType: CHANNEL_TYPE_UTER_BAILIAN,
    headers: [
      'Model',
      'Vendor official price',
      'Channel original price',
      'Uter original price',
      'Channel sale price',
      'Uter purchase price',
      'Channel discount',
    ],
  },
])('渠道 %i 无价格时仍展示完整表头', async (caseItem) => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [] } },
  })
  renderPreview({ channelType: caseItem.channelType })

  expect(
    await screen.findByText(
      'No prices fetched yet. Sync the channel catalog first.'
    )
  ).toBeVisible()
  for (const header of caseItem.headers) {
    expect(screen.getByText(header)).toBeVisible()
  }
})

test('price preview header stays fixed while only the rows scroll', () => {
  render(<PricePreviewTable items={[pricingItem()]} />)

  const header = screen.getByText('Model').parentElement
  expect(header).toHaveClass('sticky', 'top-0', 'z-10', 'bg-muted')
  // 表头必须钉在滚动容器里；若容器不滚动，sticky 会失效。
  expect(header?.parentElement).toHaveClass('max-h-80', 'overflow-y-auto')
})

test('fetched price preview hides catalog rows for models the channel no longer serves', async () => {
  // 复现渠道 1271「优特-百炼」：渠道只发布 23 个模型，但同步过的目录把 168
  // 个模型的价格全写进了价格表。获取价格步骤不能把 145 个已下架模型显示出来。
  const staleRow = {
    ...pricingItem(),
    model_name: 'MiniMax-M2.5',
    official: {
      ...pricingItem().official,
      tiers: [
        {
          range_name: 'Default',
          input_per_million_usd: 11,
          output_per_million_usd: 22,
          unit: 'per_1m_tokens',
        },
      ],
    },
  }
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: { channel_id: 7, items: [staleRow, pricingItem()] },
    },
  })
  renderPreview({ models: ['qwen-plus'] })

  expect(await screen.findByText('qwen-plus')).toBeVisible()
  expect(screen.queryByText('MiniMax-M2.5')).not.toBeInTheDocument()
  expect(screen.queryByText('$11.0000 / $22.0000')).not.toBeInTheDocument()
})

test('needs_review row never renders the official price as the channel price', async () => {
  // 复现截图 claude-fable-5 等 6 行：后端 channelUpstreamQuote 回落到
  // OFFICIAL_REFERENCE 填入 upstream_quote（$10/$50），但渠道价真实为空。
  // 界面必须显示"不可用"，不能把官方价冒充渠道价。
  const needsReviewRow = {
    ...pricingItem(),
    model_name: 'claude-fable-5',
    pricing_status: 'needs_review',
    upstream_quote: {
      price_basis: 'OFFICIAL_REFERENCE',
      currency: 'USD',
      unit: 'per_1m_token',
      input_per_million_usd: 10,
      output_per_million_usd: 50,
      source: 'uterroute-expression',
    },
  }
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [needsReviewRow] } },
  })
  renderPreview()

  expect(await screen.findByText('claude-fable-5')).toBeVisible()
  // 官方价列（fixture 为 $2/$4）仍显示；渠道价列必须显示"不可用"，
  // 绝不能把 upstream_quote 里的 $10/$50 渲染出来。
  expect(screen.getByText('$2.0000 / $4.0000')).toBeVisible()
  expect(screen.queryByText('$10.0000 / $50.0000')).not.toBeInTheDocument()
  expect(screen.getByText('Not available')).toBeVisible()
})

// In the create wizard, no draft channel exists until the operator explicitly
// asks for one. The preview must expose that action in the idle state instead
// of showing a permanent "Preparing the draft channel..." message with no
// way forward (channelId 0 means "not created yet").
test('idle preview without a draft channel exposes a create-draft action', () => {
  const onRetrySetup = vi.fn()
  renderPreview({ channelId: 0, setupState: 'idle', onRetrySetup })

  expect(
    screen.queryByText('Preparing the draft channel...')
  ).not.toBeInTheDocument()
  const button = screen.getByRole('button', { name: 'Create draft channel' })
  button.click()
  expect(onRetrySetup).toHaveBeenCalledTimes(1)
})

// Editing a channel: after the operator reselects models in the "fetch models"
// step, the price preview must re-fetch for the new selection. A queryKey that
// only contains channelId leaves the old cached rows in place, so the new
// models are silently shown as "Not available".
test('fetched price preview re-queries when the selected models change', async () => {
  const getSpy = vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [pricingItem()] } },
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const { rerender } = render(
    <QueryClientProvider client={client}>
      <FetchedPricePreview channelId={7} models={['qwen-plus']} />
    </QueryClientProvider>
  )
  expect(await screen.findByText('qwen-plus')).toBeVisible()
  const callsAfterFirst = getSpy.mock.calls.length

  rerender(
    <QueryClientProvider client={client}>
      <FetchedPricePreview channelId={7} models={['qwen-plus', 'new-model']} />
    </QueryClientProvider>
  )

  await vi.waitFor(() => {
    expect(getSpy.mock.calls.length).toBeGreaterThan(callsAfterFirst)
  })
})

// T10 API 集成：后端 JSON（含表达式字段）→ 前端组件的完整传递。
// 官方价、渠道价、计费表达式三者身份独立；表达式系数绝不冒充官方价。
test('T10 expression-only row shows distinct official reason, channel price and expression dimensions', async () => {
  const expressionOnlyRow = {
    ...pricingItem(),
    model_name: 'claude-opus-5-5',
    official: {
      currency: 'USD',
      unit: 'expression',
      tiers: [],
      channel_price: {
        range_name: 'channel',
        unit: 'per_1m_token',
        input_per_million_usd: 0.5553,
        output_per_million_usd: 2.7765,
      },
      source: 'uterapi:/api/pricing',
      fetched_at: 1,
      price_kind: 'BILLING_EXPRESSION',
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("standard", p * 4 + cr * 0.2 + c * 20)',
      expression_hash: 'abc123',
      expression_status: 'EXECUTABLE',
    },
    upstream_quote: {
      price_basis: 'CHANNEL_DISCOUNT',
      currency: 'USD',
      unit: 'per_1m_token',
      input_per_million_usd: 0.5553,
      output_per_million_usd: 2.7765,
      source: 'uterapi:/api/pricing',
    },
  }
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: { channel_id: 7, items: [expressionOnlyRow] },
    },
  })

  renderPreview({ channelId: 7, models: ['claude-opus-5-5'] })

  expect(
    await screen.findByText(
      'Upstream expression only, no verified official source'
    )
  ).toBeVisible()
  expect(screen.getByText('$0.5553 / $2.7765')).toBeVisible()
  expect(screen.getByText(/cache read ×0\.2/)).toBeVisible()
  expect(screen.getByText(/input ×4/)).toBeVisible()
  // 官方价列绝不能出现表达式系数本身
  expect(screen.queryByText('$4.0000 / $20.0000')).not.toBeInTheDocument()
})

type SixPriceCase = {
  name: string
  officialTiers: ChannelOfficialPricingTier[]
  cardTier?: ChannelOfficialPricingTier
  originalTier?: ChannelOfficialPricingTier
  quoteInput?: number
  quoteOutput?: number
  expected: string[]
}

const sixPriceTier = (
  input: number,
  output: number
): ChannelOfficialPricingTier => ({
  range_name: 'standard',
  input_per_million_usd: input,
  output_per_million_usd: output,
  unit: 'per_1m_tokens',
})

test.each<SixPriceCase>([
  {
    name: '六价齐全时按官网原价/渠道原价/优特原价/渠道销售价/优特进价/渠道折扣逐列展示',
    officialTiers: [sixPriceTier(5, 25)],
    cardTier: sixPriceTier(4, 20),
    originalTier: sixPriceTier(0.617, 3.085),
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: [
      '$5.0000 / $25.0000',
      '$0.6170 / $3.0850',
      '$4.0000 / $20.0000',
      '$0.5553 / $2.7765',
      // 渠道折扣 = 渠道售价 ÷ 渠道原价，与优特原价（4/20）无关。
      'x0.9 / x0.9',
    ],
  },
  {
    name: '渠道原价缺失时该列与折扣列都不可用，官网价与渠道价照常显示',
    officialTiers: [sixPriceTier(5, 25)],
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: ['$5.0000 / $25.0000', '$0.5553 / $2.7765', '—'],
  },
  {
    name: '官网原价缺失时只显示不可用，不影响渠道原价与优特原价',
    officialTiers: [],
    cardTier: sixPriceTier(4, 20),
    originalTier: sixPriceTier(0.617, 3.085),
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: ['$4.0000 / $20.0000', '$0.6170 / $3.0850', 'x0.9 / x0.9'],
  },
  {
    name: '渠道原价为零或负数时不渲染 Infinity 折扣',
    officialTiers: [sixPriceTier(5, 25)],
    cardTier: sixPriceTier(0, 0),
    originalTier: sixPriceTier(0, 0),
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: ['—'],
  },
])('$name', (caseItem) => {
  const row = {
    ...pricingItem(),
    model_name: 'claude-opus-5-5',
    official: {
      ...pricingItem().official,
      tiers: caseItem.officialTiers,
      card_original_price: caseItem.cardTier,
      channel_original_price: caseItem.originalTier,
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("standard", p * 4 + cr * 0.2 + c * 20)',
      expression_hash: 'six-price-test',
      expression_status: 'EXECUTABLE',
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      input_per_million_usd: caseItem.quoteInput ?? 0,
      output_per_million_usd: caseItem.quoteOutput ?? 0,
    },
  }
  render(<SixPricePreviewTable items={[row]} />)

  expect(screen.getByText('Vendor official price')).toBeVisible()
  expect(screen.getByText('Channel original price')).toBeVisible()
  expect(screen.getByText('Uter original price')).toBeVisible()
  expect(screen.getByText('Channel sale price')).toBeVisible()
  expect(screen.getByText('Uter purchase price')).toBeVisible()
  expect(screen.getByText('Channel discount')).toBeVisible()
  // 优特售价与计费表达式不属于这张预览表的列口径。
  expect(screen.queryByText('Uter sale price')).toBeNull()
  expect(screen.queryByText('Billing expression')).toBeNull()
  expect(screen.queryByText(/input ×4/)).toBeNull()
  for (const expected of caseItem.expected) {
    expect(screen.getByText(expected)).toBeVisible()
  }
})

test('六价表逐维展示优特原价与渠道销售价的 1h/12h 缓存写和图片输出/缓存', () => {
  const row = {
    ...pricingItem(),
    model_name: 'qwen3.8-max',
    official: {
      ...pricingItem().official,
      tiers: [sixPriceTier(5, 25)],
      card_original_price: {
        ...sixPriceTier(4, 20),
        create_cache_1h_per_million_usd: 12,
        create_cache_12h_per_million_usd: 18,
        image_output_per_million_usd: 30,
        image_cache_per_million_usd: 1.5,
      },
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("card_original", p * 4 + c * 20)',
      expression_status: 'EXECUTABLE',
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      input_per_million_usd: 0.5553,
      output_per_million_usd: 2.7765,
      create_cache_1h_per_million_usd: 9,
      create_cache_12h_per_million_usd: 13.5,
      image_output_per_million_usd: 22.5,
      image_cache_per_million_usd: 1.2,
    },
  }
  render(<SixPricePreviewTable items={[row]} />)

  expect(screen.getByText(/Cache Write \(1h\) \$12\.0000/)).toBeVisible()
  expect(screen.getByText(/Cache Write \(12h\) \$18\.0000/)).toBeVisible()
  expect(screen.getByText(/Image output \$30\.0000/)).toBeVisible()
  expect(screen.getByText(/Image cache \$1\.5000/)).toBeVisible()
  expect(screen.getByText(/Cache Write \(1h\) \$9\.0000/)).toBeVisible()
  expect(screen.getByText(/Cache Write \(12h\) \$13\.5000/)).toBeVisible()
  expect(screen.getByText(/Image output \$22\.5000/)).toBeVisible()
  expect(screen.getByText(/Image cache \$1\.2000/)).toBeVisible()
})

// 回归守卫：品牌渠道价格预览表固定六列（官网原价/渠道原价/优特原价/渠道售价/
// 优特进价/渠道折扣）。优特售价是定价规则产物，只有价格落库后才有意义；目录预览
// 行的 internal 只是上游报价的派生值，把它当销售价展示会让运营误判规则已生效。
// 计费表达式属于模型详情页的诊断信息，不占预览表列位。
test('品牌渠道预览表固定六列：任何行都不渲染优特售价与计费表达式列', () => {
  const rows = [
    { ...pricingItem(), channel_id: 0 },
    {
      ...pricingItem(),
      channel_id: 2002,
      internal: {
        mode: 'tiered_expr' as const,
        billing_expr:
          'tier("standard", p * 0.7249626308 + cr * 0.0724962631 + cc * 0.9062032885 + cc1h * 1.4499252616 + c * 3.624813154)',
        source: 'batch',
        updated_at: 1,
      },
    },
  ]
  const view = render(<SixPricePreviewTable items={rows} />)

  for (const header of [
    'Vendor official price',
    'Channel original price',
    'Uter original price',
    'Channel sale price',
    'Uter purchase price',
    'Channel discount',
  ]) {
    expect(screen.getByText(header)).toBeVisible()
  }
  expect(screen.queryByText('Uter sale price')).toBeNull()
  expect(screen.queryByText('Billing expression')).toBeNull()
  // 优特售价的系数（0.7249…）绝不能从任何列漏出来。
  expect(screen.queryByText(/0\.7249/)).toBeNull()
  view.unmount()
})

test('六价表在 per-unit 模型上按首档归一化金额计算单一渠道折扣', () => {
  const row = {
    ...pricingItem(),
    official: {
      ...pricingItem().official,
      tiers: [{ range_name: 'base', unit: 'per_second', per_unit_usd: 5 }],
      // 渠道折扣的分母是渠道原价（②），不是优特原价（③）。
      channel_original_price: {
        range_name: 'base',
        unit: 'per_second',
        per_unit_usd: 2,
      },
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      unit: 'per_second',
      per_unit_usd: 0.278,
    },
  }
  render(<SixPricePreviewTable items={[row]} />)
  expect(screen.getByText('x0.14')).toBeVisible()
})

test('中文界面渠道折扣仍按倍率展示', async () => {
  const row = {
    ...pricingItem(),
    official: {
      ...pricingItem().official,
      tiers: [{ range_name: 'base', unit: 'per_second', per_unit_usd: 5 }],
      // 渠道折扣的分母是渠道原价（②），不是优特原价（③）。
      channel_original_price: {
        range_name: 'base',
        unit: 'per_second',
        per_unit_usd: 2,
      },
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      unit: 'per_second',
      per_unit_usd: 0.278,
    },
  }
  const previousLanguage = i18next.language
  await i18next.changeLanguage('zhCN')
  try {
    render(<SixPricePreviewTable items={[row]} />)
    expect(screen.getByText('x0.14')).toBeVisible()
  } finally {
    await i18next.changeLanguage(previousLanguage)
  }
})

// 回归守卫：优特-Router(1002) 的获取价格页必须与优特-Claude(1003) 一样展示
// 六价字段。后端已为 1002 写入 card_original_price / channel_original_price，
// 前端曾因判定只看 1003/1004 而漏掉 1002，导致显示退化为四列表。
test('usesSixPricePreview covers Router 1002 / Claude 1003 / GPT 1004 / Bailian 1005 but not legacy 1001', () => {
  expect(usesSixPricePreview(CHANNEL_TYPE_UTER_ROUTE)).toBe(true)
  expect(usesSixPricePreview(CHANNEL_TYPE_UTER_CLAUDE)).toBe(true)
  expect(usesSixPricePreview(CHANNEL_TYPE_UTER_GPT)).toBe(true)
  expect(usesSixPricePreview(CHANNEL_TYPE_UTER_BAILIAN)).toBe(true)
  expect(usesSixPricePreview(CHANNEL_TYPE_UTER_API)).toBe(false)
  expect(usesSixPricePreview(null)).toBe(false)
  expect(usesSixPricePreview(undefined)).toBe(false)
})

test('FetchedPricePreview renders Uter-Router six-column price grid with purchase price and channel discount but no sale-price column', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [pricingItem()] } },
  })
  renderPreview({ channelType: CHANNEL_TYPE_UTER_ROUTE })
  expect(await screen.findByText('qwen-plus')).toBeVisible()
  expect(screen.getByText('Vendor official price')).toBeVisible()
  expect(screen.getByText('Channel original price')).toBeVisible()
  expect(screen.getByText('Uter original price')).toBeVisible()
  expect(screen.getByText('Channel sale price')).toBeVisible()
  expect(screen.getByText('Uter purchase price')).toBeVisible()
  // 渠道折扣是渠道售价 ÷ 渠道原价的派生列，Router 预览表也必须展示。
  expect(screen.getByText('Channel discount')).toBeVisible()
  expect(screen.queryByText('Billing expression')).toBeNull()
  expect(screen.queryByText('Uter sale price')).toBeNull()
  // 三品牌统一命名后 Router 专属旧名字必须彻底消失，避免两套叫法。
  expect(screen.queryByText('Router vendor original price')).toBeNull()
  expect(screen.queryByText('Router channel original price')).toBeNull()
  expect(screen.queryByText('Router official base price')).toBeNull()
  expect(screen.queryByText('Router channel sale price')).toBeNull()
  expect(screen.queryByText('Router purchase cost')).toBeNull()
  expect(screen.queryByText('Dreamrouter catalogue price')).toBeNull()
  expect(screen.queryByText('Dreamrouter sale price')).toBeNull()
  expect(screen.queryByText('Router official price')).toBeNull()
})

test('Uter-Router 预览表渠道折扣按渠道售价 ÷ 渠道原价逐维计算', () => {
  const row = {
    ...pricingItem(),
    official: {
      ...pricingItem().official,
      channel_original_price: {
        range_name: 'base',
        unit: 'per_1m_token',
        input_per_million_usd: 2,
        output_per_million_usd: 4,
      },
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      input_per_million_usd: 1.5,
      output_per_million_usd: 3,
    },
  }
  render(<SixPricePreviewTable items={[row]} channelType={CHANNEL_TYPE_UTER_ROUTE} />)
  // 1.5 / 2 = 0.75、3 / 4 = 0.75 → 统一显示 x0.75 / x0.75。
  expect(screen.getByText('Channel discount')).toBeVisible()
  expect(screen.getByText('x0.75 / x0.75')).toBeVisible()
})

test('Uter-Router 预览表渠道折扣：中文按倍率展示且缺渠道原价时不渲染 Infinity', async () => {
  const withOriginal = {
    ...pricingItem(),
    official: {
      ...pricingItem().official,
      channel_original_price: {
        range_name: 'base',
        unit: 'per_1m_token',
        input_per_million_usd: 2,
        output_per_million_usd: 4,
      },
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      input_per_million_usd: 0.278,
      output_per_million_usd: 1.39,
    },
  }
  const previousLanguage = i18next.language
  await i18next.changeLanguage('zhCN')
  const first = render(
    <SixPricePreviewTable items={[withOriginal]} channelType={CHANNEL_TYPE_UTER_ROUTE} />
  )
  // 0.278 / 2 = 0.139 → x0.14；1.39 / 4 = 0.3475 → x0.35。
  expect(screen.getByText(/x0\.14 \/ x0\.35/)).toBeVisible()
  first.unmount()

  // 渠道原价为 0 时折扣列必须显示破折号，不能出现 Infinity / NaN。
  const zeroOriginal = {
    ...withOriginal,
    official: {
      ...withOriginal.official,
      channel_original_price: {
        range_name: 'base',
        unit: 'per_1m_token',
        input_per_million_usd: 0,
        output_per_million_usd: 0,
      },
    },
  }
  render(<SixPricePreviewTable items={[zeroOriginal]} channelType={CHANNEL_TYPE_UTER_ROUTE} />)
  expect(screen.getByText('—')).toBeVisible()
  expect(screen.queryByText(/Infinity|NaN/)).toBeNull()
  await i18next.changeLanguage(previousLanguage)
})

test('FetchedPricePreview keeps Uter-Claude six-price grid unchanged', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [pricingItem()] } },
  })
  renderPreview({ channelType: CHANNEL_TYPE_UTER_CLAUDE })
  expect(await screen.findByText('qwen-plus')).toBeVisible()
  expect(screen.getByText('Vendor official price')).toBeVisible()
  expect(screen.getByText('Uter original price')).toBeVisible()
  expect(screen.getByText('Channel original price')).toBeVisible()
  expect(screen.getByText('Channel sale price')).toBeVisible()
  expect(screen.getByText('Channel discount')).toBeVisible()
  expect(screen.queryByText('Router vendor original price')).toBeNull()
  expect(screen.queryByText('Router channel original price')).toBeNull()
  expect(screen.queryByText('Router official base price')).toBeNull()
  expect(screen.queryByText('Router channel sale price')).toBeNull()
  expect(screen.queryByText('Router purchase cost')).toBeNull()
  expect(screen.queryByText('Router official price')).toBeNull()
  expect(screen.queryByText('Dreamrouter catalogue price')).toBeNull()
  expect(screen.queryByText('Dreamrouter sale price')).toBeNull()
})

function headerLabels(): string[] {
  const header = screen.getByText('Model').parentElement
  return [...(header?.children ?? [])].map((node) => node.textContent ?? '')
}

// 回归守卫：四个优特品牌渠道共用同一套六列口径（运营 2026-12-11 最终裁决）。
// 曾出现 Router 用六列、Claude/GPT/Bailian 用八列（含优特售价与计费表达式）
// 的分裂，运营在不同渠道看到不同列，误判价格缺失。
test.each([
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_BAILIAN,
])('SixPricePreviewTable 渠道 %i 使用统一六列口径', (channelType) => {
  const view = render(
    <SixPricePreviewTable items={[pricingItem()]} channelType={channelType} />
  )
  expect(headerLabels()).toEqual([
    'Model',
    'Vendor official price',
    'Channel original price',
    'Uter original price',
    'Channel sale price',
    'Uter purchase price',
    'Channel discount',
  ])
  expect(screen.queryByText('Billing expression')).toBeNull()
  expect(screen.queryByText('Uter sale price')).toBeNull()
  expect(screen.queryByText('Router vendor original price')).toBeNull()
  expect(screen.queryByText('Router channel original price')).toBeNull()
  expect(screen.queryByText('Router official base price')).toBeNull()
  expect(screen.queryByText('Router channel sale price')).toBeNull()
  expect(screen.queryByText('Router purchase cost')).toBeNull()
  expect(screen.queryByText('Dreamrouter catalogue price')).toBeNull()
  expect(screen.queryByText('Dreamrouter sale price')).toBeNull()
  view.unmount()
})

type RouterPriceCase = {
  name: string
  officialTiers: ChannelOfficialPricingTier[]
  cardTier?: ChannelOfficialPricingTier
  originalTier?: ChannelOfficialPricingTier
  quoteInput?: number
  quoteOutput?: number
  quoteUnit?: string
  quotePerUnit?: number
  quoteBasis?: string
  expected: Array<[string, number]>
}

test.each<RouterPriceCase>([
  {
    name: '四类价格齐全时按官网价/渠道原价/优特原价/渠道售价顺序展示精确值',
    officialTiers: [sixPriceTier(5, 25)],
    originalTier: sixPriceTier(0.617, 3.085),
    cardTier: sixPriceTier(4, 20),
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: [
      ['$5.0000 / $25.0000', 1],
      ['$0.6170 / $3.0850', 1],
      ['$4.0000 / $20.0000', 1],
      ['$0.5553 / $2.7765', 1],
    ],
  },
  {
    name: '官网原价缺失时只影响第一列',
    officialTiers: [],
    originalTier: sixPriceTier(0.617, 3.085),
    cardTier: sixPriceTier(4, 20),
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: [
      ['Not available', 1],
      ['$0.6170 / $3.0850', 1],
      ['$4.0000 / $20.0000', 1],
      ['$0.5553 / $2.7765', 1],
    ],
  },
  {
    name: '渠道原价与优特原价缺失时各自显示不可用且不互相回填',
    officialTiers: [sixPriceTier(5, 25)],
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: [
      ['$5.0000 / $25.0000', 1],
      ['Not available', 2],
      ['$0.5553 / $2.7765', 1],
    ],
  },
  {
    name: '官方参考价冒充渠道报价时渠道售价显示不可用',
    officialTiers: [sixPriceTier(5, 25)],
    originalTier: sixPriceTier(0.617, 3.085),
    cardTier: sixPriceTier(4, 20),
    quoteInput: 99,
    quoteOutput: 99,
    quoteBasis: 'OFFICIAL_REFERENCE',
    expected: [
      ['$5.0000 / $25.0000', 1],
      ['$0.6170 / $3.0850', 1],
      ['$4.0000 / $20.0000', 1],
      ['Not available', 1],
    ],
  },
  {
    name: '按秒模型四列均显示单一金额和单位',
    officialTiers: [{ range_name: 'base', unit: 'per_second', per_unit_usd: 5 }],
    originalTier: { range_name: 'base', unit: 'per_second', per_unit_usd: 0.617 },
    cardTier: { range_name: 'base', unit: 'per_second', per_unit_usd: 0.4 },
    quoteUnit: 'per_second',
    quotePerUnit: 0.278,
    expected: [
      ['$5.0000 · Per second', 1],
      ['$0.6170 · Per second', 1],
      ['$0.4000 · Per second', 1],
      ['$0.2780 · Per second', 1],
    ],
  },
])('Uter-Router 价格列 $name', (caseItem) => {
  const base = pricingItem()
  const row = {
    ...base,
    model_name: 'router-model',
    provider: 'uterroute',
    pricing_status: 'configured',
    official: {
      ...base.official,
      tiers: caseItem.officialTiers,
      card_original_price: caseItem.cardTier,
      channel_original_price: caseItem.originalTier,
    },
    upstream_quote: {
      ...base.upstream_quote,
      price_basis: caseItem.quoteBasis ?? 'CHANNEL_DISCOUNT',
      source: 'uterroute-expression',
      unit: caseItem.quoteUnit ?? base.upstream_quote.unit,
      input_per_million_usd: caseItem.quoteInput,
      output_per_million_usd: caseItem.quoteOutput,
      per_unit_usd: caseItem.quotePerUnit,
    },
  }
  render(
    <SixPricePreviewTable items={[row]} channelType={CHANNEL_TYPE_UTER_ROUTE} />
  )

  for (const [text, count] of caseItem.expected) {
    expect(screen.getAllByText(text)).toHaveLength(count)
  }
  if (caseItem.quoteBasis === 'OFFICIAL_REFERENCE') {
    expect(screen.queryByText('$99.0000 / $99.0000')).toBeNull()
  }
})

type RouterPurchaseCostCase = {
  name: string
  purchase?: ChannelModelPricingRecord['purchase']
  expected: string
}

/**
 * ⑤ 优特进价的展示矩阵：未配置、表达式首档、按秒、按次四种形态。
 * 采购价只能显示后端下发的真实金额，缺金额时必须落到「未配置」，
 * 绝不能拿 ③ 渠道原价或 ④ 渠道售价顶上。
 */
test.each<RouterPurchaseCostCase>([
  {
    name: '无采购价契约时显示未配置',
    purchase: undefined,
    expected: 'Not configured',
  },
  {
    name: '表达式采购价带首档金额时显示 input / output',
    purchase: {
      verified: false,
      pricing: {
        mode: 'tiered_expr',
        billing_expr: 'tier("channel", p * 0.5 + c * 2)',
        tiers: [
          {
            range_name: 'channel',
            unit: 'per_1m_token',
            input_per_million_usd: 0.5,
            output_per_million_usd: 2,
          },
        ],
        updated_at: 1,
      },
    },
    expected: '$0.5000 / $2.0000',
  },
  {
    name: '按秒采购价显示单一金额与单位',
    purchase: {
      verified: false,
      pricing: { mode: 'per_second', per_second_usd: 0.0172, updated_at: 1 },
    },
    expected: '$0.0172 · Per second',
  },
  {
    name: '按次采购价显示单一金额与单位',
    purchase: {
      verified: true,
      pricing: { mode: 'per_call', per_call_usd: 0.01, updated_at: 1 },
    },
    expected: '$0.0100 · Per call',
  },
])('Uter-Router 优特进价列 $name', (caseItem) => {
  const base = pricingItem()
  const row = {
    ...base,
    model_name: 'router-model',
    provider: 'uterroute',
    official: {
      ...base.official,
      tiers: [sixPriceTier(5, 25)],
      card_original_price: sixPriceTier(4, 20),
      channel_original_price: sixPriceTier(4, 20),
    },
    upstream_quote: {
      ...base.upstream_quote,
      price_basis: 'CHANNEL_DISCOUNT',
      input_per_million_usd: 0.5553,
      output_per_million_usd: 2.7765,
    },
    purchase: caseItem.purchase,
  }
  render(
    <SixPricePreviewTable items={[row]} channelType={CHANNEL_TYPE_UTER_ROUTE} />
  )
  expect(screen.getByText(caseItem.expected)).toBeVisible()
})

/**
 * Uter-Claude（1003）的 ⑤ 优特进价列必须显示后端下发的首档金额。
 *
 * 修复前后端只写 billing_expr 不写 tiers，而 formatPurchaseCost 不解析表达式，
 * 于是数据库里有完整采购契约、界面上却恒显示「未配置」，运营看到的现象是
 * 「进价没生成」。这条用例锁定「同一行 ④渠道售价与 ⑤优特进价同时有值」。
 */
test('SixPricePreviewTable 渠道 1003 的优特进价列显示首档金额而不是未配置', () => {
  const base = pricingItem()
  const row: ChannelModelPricingRecord = {
    ...base,
    model_name: 'claude-opus-4-6',
    provider: 'uterclaude',
    official: {
      ...base.official,
      tiers: [sixPriceTier(5, 25)],
      card_original_price: sixPriceTier(5, 25),
      channel_original_price: sixPriceTier(5, 25),
    },
    upstream_quote: {
      ...base.upstream_quote,
      price_basis: 'CHANNEL_DISCOUNT',
      input_per_million_usd: 0.7212,
      output_per_million_usd: 3.6061,
    },
    purchase: {
      verified: false,
      pricing: {
        mode: 'tiered_expr',
        billing_expr:
          '(tier("standard", p * 0.1540209268 + cr * 0.0154020927 + cc * 0.1925261584 + cc1h * 0.3080418535 + c * 0.7701046338)) * 0.9',
        tiers: [
          {
            range_name: 'purchase',
            unit: 'per_1m_token',
            input_per_million_usd: 0.138618834,
            output_per_million_usd: 0.693094171,
            cache_per_million_usd: 0.0138618834,
            create_cache_per_million_usd: 0.1732735427,
          },
        ],
        updated_at: 1,
      },
    },
  }

  render(<SixPricePreviewTable items={[row]} channelType={CHANNEL_TYPE_UTER_CLAUDE} />)

  expect(
    screen.getByText(
      '$0.1386 / $0.6931 · Cache Read $0.0139 · Cache Write $0.1733'
    )
  ).toBeVisible()
  expect(screen.queryByText('Not configured')).toBeNull()
  // ④渠道售价同列有值，两个价格维度不能出现「一个有值一个无值」。
  expect(screen.getByText('$0.7212 / $3.6061')).toBeVisible()
})

test('FetchedPricePreview keeps legacy four-column table for Uter-API 1001', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, items: [pricingItem()] } },
  })
  renderPreview({ channelType: CHANNEL_TYPE_UTER_API })
  expect(await screen.findByText('qwen-plus')).toBeVisible()
  expect(screen.getByText('Official price')).toBeVisible()
  expect(screen.getByText('Channel discount')).toBeVisible()
  expect(screen.queryByText('Uter original price')).toBeNull()
})

/**
 * 时间门控促销模型（gemini-4-carbon / gemini-4-argon）的渠道折扣回归守卫。
 *
 * 后端 channelUpstreamQuote 必须用当前生效档（ChannelPrice）作为④渠道售价
 * 的顶层代表值，不能用 tiers[0] 的过期 discount 促销档。若误用促销首档，
 * ②渠道原价（peak 默认档 4/20）与④渠道售价（discount 1.2/6）档位错配，
 * 渠道折扣会显示 x0.3 而非 x0.6。tiers 数组仍保留全部档位供详情页展示。
 */
test.each([
  {
    name: 'gemini-4-carbon',
    saleInput: 2.4,
    saleOutput: 12,
    expectedInput: '$2.4000 / $12.0000',
    discount: 'x0.6',
    wrongDiscount: 'x0.3',
  },
  {
    name: 'gemini-4-argon-gemini',
    saleInput: 2.4,
    saleOutput: 12,
    expectedInput: '$2.4000 / $12.0000',
    discount: 'x0.6',
    wrongDiscount: 'x0.3',
  },
  {
    name: 'gemini-4-argon-gemini-uc',
    saleInput: 3,
    saleOutput: 15,
    expectedInput: '$3.0000 / $15.0000',
    discount: 'x0.75',
    wrongDiscount: 'x0.3',
  },
])(
  '时间门控模型 $name 渠道折扣取当前生效档而非促销首档',
  async (tc) => {
    const original = sixPriceTier(4, 20)
    const row = {
      ...pricingItem(),
      model_name: tc.name,
      official: {
        ...pricingItem().official,
        card_original_price: original,
        channel_original_price: { ...original, range_name: 'card_original' },
        billing_mode: 'tiered_expr' as const,
        expression_status: 'EXECUTABLE' as const,
      },
      upstream_quote: {
        ...pricingItem().upstream_quote,
        price_basis: 'CHANNEL_CATALOG' as const,
        source: 'uterroute-expression',
        // 顶层 = 当前生效档（peak），tiers[0] = 过期促销档（discount）。
        input_per_million_usd: tc.saleInput,
        output_per_million_usd: tc.saleOutput,
        tiers: [
          { ...sixPriceTier(1.2, 6), range_name: 'discount' },
          { ...sixPriceTier(tc.saleInput, tc.saleOutput), range_name: 'peak' },
        ],
      },
    }

    const previousLanguage = i18next.language
    await i18next.changeLanguage('zhCN')
    try {
      render(
        <SixPricePreviewTable
          items={[row]}
          channelType={CHANNEL_TYPE_UTER_ROUTE}
        />
      )

      // ④渠道售价取顶层当前档；折扣 = 当前档 / 渠道原价（peak 默认档）。
      expect(screen.getByText(tc.expectedInput)).toBeVisible()
      expect(screen.getByText(`${tc.discount} / ${tc.discount}`)).toBeVisible()
      // 促销首档 1.2/6 不能作为顶层售价或折扣结果出现。
      expect(screen.queryByText('$1.2000 / $6.0000')).toBeNull()
      expect(
        screen.queryByText(`${tc.wrongDiscount} / ${tc.wrongDiscount}`)
      ).toBeNull()
    } finally {
      await i18next.changeLanguage(previousLanguage)
    }
  }
)

/**
 * gemini-3.1-flash-lite 存量脏 tiers[0].cache=0.375（cache_storage 覆盖 bug）
 * 不得进入④渠道售价，否则 cache 维度折扣变成 15 倍。upstream_quote 顶层用
 * 权威 ChannelPrice.cache=0.01875 时，input/output 折扣应为 x0.75。
 */
test('gemini-3.1-flash-lite 的 cache 折扣取权威渠道售价而非存量脏 tier', async () => {
  const original: ChannelOfficialPricingTier = {
    range_name: 'card_original',
    unit: 'per_1m_token',
    input_per_million_usd: 0.25,
    output_per_million_usd: 1.5,
    cache_per_million_usd: 0.025,
  }
  const row = {
    ...pricingItem(),
    model_name: 'gemini-3.1-flash-lite',
    official: {
      ...pricingItem().official,
      card_original_price: original,
      channel_original_price: original,
      billing_mode: 'tiered_expr' as const,
      expression_status: 'EXECUTABLE' as const,
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      price_basis: 'CHANNEL_CATALOG' as const,
      source: 'uterroute-expression',
      input_per_million_usd: 0.1875,
      output_per_million_usd: 1.125,
      cache_per_million_usd: 0.01875,
      tiers: [
        {
          ...sixPriceTier(0.1875, 1.125),
          range_name: 'mirror_group',
          cache_per_million_usd: 0.375,
        },
      ],
    },
  }

  const previousLanguage = i18next.language
  await i18next.changeLanguage('zhCN')
  try {
    render(
      <SixPricePreviewTable
        items={[row]}
        channelType={CHANNEL_TYPE_UTER_ROUTE}
      />
    )
    // ④渠道售价列显示权威 cache≈0.01875，而非存量脏 tier 的 0.375。
    expect(screen.getByText(/Cache Read \$0\.0187/)).toBeVisible()
    expect(screen.queryByText(/Cache Read \$0\.3750/)).toBeNull()
    // 权威渠道售价的 input/output 折扣正确，脏 tier 的 15 倍不得出现。
    expect(screen.getByText('x0.75 / x0.75')).toBeVisible()
    expect(screen.queryByText(/x15\.0/)).toBeNull()
  } finally {
    await i18next.changeLanguage(previousLanguage)
  }
})
