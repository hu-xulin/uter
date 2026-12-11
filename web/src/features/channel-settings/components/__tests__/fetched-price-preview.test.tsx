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
  // 渠道折扣 = 渠道价 / 官方价，两个维度分别计算：1.5/2、3/4。
  expect(screen.getByText('Channel discount')).toBeVisible()
  expect(screen.getByText('0.7500 / 0.7500')).toBeVisible()
})

type DiscountCase = {
  name: string
  officialTier: ChannelOfficialPricingTier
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
    officialTier: tokenTier(10, 50),
    quoteInput: 0.5997,
    quoteOutput: 25,
    expected: '0.0600 / 0.5000',
  },
  {
    name: '前导零小值：0.05997 按四位小数四舍五入',
    officialTier: tokenTier(10, 50),
    quoteInput: 0.05997,
    quoteOutput: 2.9985,
    expected: '0.0060 / 0.0600',
  },
  {
    name: '官方价 input 为 0：该维度不可算，只显示 output',
    officialTier: tokenTier(0, 50),
    quoteInput: 5,
    quoteOutput: 25,
    expected: '0.5000',
  },
  {
    name: '官方价两个维度都为 0：整体不可用',
    officialTier: tokenTier(0, 0),
    quoteInput: 5,
    quoteOutput: 25,
    expected: '—',
  },
  {
    name: '官方价字段缺失：整体不可用',
    officialTier: tokenTier(undefined, undefined),
    quoteInput: 5,
    quoteOutput: 25,
    expected: '—',
  },
  {
    name: '渠道价 input 缺失：只显示 output',
    officialTier: tokenTier(10, 50),
    quoteInput: undefined,
    quoteOutput: 25,
    expected: '0.5000',
  },
  {
    name: '负值不合法：该维度不可算',
    officialTier: tokenTier(-10, 50),
    quoteInput: 5,
    quoteOutput: 25,
    expected: '0.5000',
  },
]

test.each(discountCases)('渠道折扣矩阵：$name', (caseItem) => {
  const row = {
    ...pricingItem(),
    official: {
      ...pricingItem().official,
      tiers: caseItem.officialTier ? [caseItem.officialTier] : [],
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
    },
    upstream_quote: {
      ...pricingItem().upstream_quote,
      unit: 'per_second',
      per_unit_usd: undefined,
      tiers: [{ range_name: 'base', unit: 'per_second', per_unit_usd: 0.5 }],
    },
  }
  render(<PricePreviewTable items={[row]} />)

  expect(screen.getByText('0.2500')).toBeVisible()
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
  expect(screen.queryByText('5.0000 / 12.5000')).not.toBeInTheDocument()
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
    name: '六价齐全时按官网原价/优特原价/渠道原价/渠道销售价/折扣比例逐列展示',
    officialTiers: [sixPriceTier(5, 25)],
    cardTier: sixPriceTier(4, 20),
    originalTier: sixPriceTier(0.617, 3.085),
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: [
      '$5.0000 / $25.0000',
      '$4.0000 / $20.0000',
      '$0.6170 / $3.0850',
      '$0.5553 / $2.7765',
      '13.9% / 13.9%',
    ],
  },
  {
    name: '优特原价缺失时该列与折扣列都不可用，官网价与渠道价照常显示',
    officialTiers: [sixPriceTier(5, 25)],
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: ['$5.0000 / $25.0000', '$0.5553 / $2.7765', '—'],
  },
  {
    name: '官网原价缺失时只显示不可用，不影响优特原价与渠道原价',
    officialTiers: [],
    cardTier: sixPriceTier(4, 20),
    originalTier: sixPriceTier(0.617, 3.085),
    quoteInput: 0.5553,
    quoteOutput: 2.7765,
    expected: ['$4.0000 / $20.0000', '$0.6170 / $3.0850', '13.9% / 13.9%'],
  },
  {
    name: '优特原价为零或负数时不渲染 Infinity 折扣',
    officialTiers: [sixPriceTier(5, 25)],
    cardTier: sixPriceTier(0, 0),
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
  expect(screen.getByText('Uter original price')).toBeVisible()
  expect(screen.getByText('Channel original price')).toBeVisible()
  expect(screen.getByText('Channel sale price')).toBeVisible()
  expect(screen.getByText('Discount rate')).toBeVisible()
  expect(screen.getByText(/input ×4/)).toBeVisible()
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

test('优特售价列消费内部表达式首档金额并保留 1h 维度，缺失时显示不可用', () => {
  const withInternal = {
    ...pricingItem(),
    internal: {
      mode: 'tiered_expr' as const,
      billing_expr:
        'tier("standard", p * 0.7249626308 + cr * 0.0724962631 + cc * 0.9062032885 + cc1h * 1.4499252616 + c * 3.624813154)',
      source: 'batch',
      updated_at: 1,
    },
  }
  const first = render(<SixPricePreviewTable items={[withInternal]} />)
  expect(screen.getByText('Uter sale price')).toBeVisible()
  expect(screen.getByText(/^\$0\.7250 \/ \$3\.6248/)).toBeVisible()
  expect(screen.getByText(/Cache Write \(1h\) \$1\.4499/)).toBeVisible()
  first.unmount()

  render(<SixPricePreviewTable items={[pricingItem()]} />)
  expect(screen.getByText('Uter sale price')).toBeVisible()
  expect(screen.getAllByText('Not available').length).toBeGreaterThan(0)
})

// 回归守卫：目录预览行（价格尚未落库，channel_id 恒为 0）不得出现「优特售价」
// 列。此时 internal 只是上游报价的自动派生值，把它当销售价展示会让运营误判
// 定价规则已生效，也会让渠道售价与优特售价看起来永远相同。
test('目录预览行不渲染优特售价列，已落库行才渲染', () => {
  const catalogRow = {
    ...pricingItem(),
    channel_id: 0,
    internal: {
      mode: 'tiered_expr' as const,
      billing_expr: 'tier("standard", p * 0.5979073244 + c * 2.9895366218)',
      source: 'uterclaude:/api/pricing#group=Claude-kiro',
      updated_at: 1,
    },
  }
  const catalog = render(<SixPricePreviewTable items={[catalogRow]} />)
  expect(screen.queryByText('Uter sale price')).toBeNull()
  expect(screen.queryByText(/0\.5979/)).toBeNull()
  // 其余五价与折扣列必须照常展示，不能因为隐藏一列而退化成四列表。
  expect(screen.getByText('Channel sale price')).toBeVisible()
  expect(screen.getByText('Discount rate')).toBeVisible()
  catalog.unmount()

  const persisted = render(
    <SixPricePreviewTable items={[{ ...catalogRow, channel_id: 2002 }]} />
  )
  expect(screen.getByText('Uter sale price')).toBeVisible()
  persisted.unmount()
})

test('六价表在 per-unit 模型上按首档归一化金额计算单一折扣比例', () => {
  const row = {
    ...pricingItem(),
    official: {
      ...pricingItem().official,
      tiers: [{ range_name: 'base', unit: 'per_second', per_unit_usd: 5 }],
      card_original_price: {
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
  expect(screen.getByText('13.9%')).toBeVisible()
})

test('中文界面折扣比例仍按折展示', async () => {
  const row = {
    ...pricingItem(),
    official: {
      ...pricingItem().official,
      tiers: [{ range_name: 'base', unit: 'per_second', per_unit_usd: 5 }],
      card_original_price: {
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
    expect(screen.getByText('1.39折')).toBeVisible()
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

test('FetchedPricePreview renders Uter-Router five-price grid with discount rate but no expression', async () => {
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
  // 折扣比例是渠道售价 ÷ 渠道原价的派生列，Router 预览表也必须展示。
  expect(screen.getByText('Discount rate')).toBeVisible()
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

test('Uter-Router 预览表折扣比例按渠道售价 ÷ 渠道原价逐维计算', () => {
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
  // 1.5 / 2 = 0.75、3 / 4 = 0.75 → 英文按百分比显示 75.0% / 75.0%。
  expect(screen.getByText('Discount rate')).toBeVisible()
  expect(screen.getByText('75.0% / 75.0%')).toBeVisible()
})

test('Uter-Router 预览表折扣比例：中文按折展示且缺渠道原价时不渲染 Infinity', async () => {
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
  // 0.278 / 2 = 0.139 → 1.39 折；1.39 / 4 = 0.3475 → toFixed(2) 得 3.47 折。
  expect(screen.getByText(/1\.39折 \/ 3\.47折/)).toBeVisible()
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
  expect(screen.getByText('Discount rate')).toBeVisible()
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

test('SixPricePreviewTable uses unified price names and Router five-price order only for Uter-Router 1002', () => {
  const row = pricingItem()
  const router = render(
    <SixPricePreviewTable items={[row]} channelType={CHANNEL_TYPE_UTER_ROUTE} />
  )
  expect(headerLabels()).toEqual([
    'Model',
    'Vendor official price',
    'Channel original price',
    'Uter original price',
    'Channel sale price',
    'Uter purchase price',
    'Discount rate',
  ])
  expect(screen.getByText('Discount rate')).toBeVisible()
  expect(screen.queryByText('Billing expression')).toBeNull()
  expect(screen.queryByText('Uter sale price')).toBeNull()
  expect(screen.queryByText('Router vendor original price')).toBeNull()
  expect(screen.queryByText('Router channel original price')).toBeNull()
  expect(screen.queryByText('Router official base price')).toBeNull()
  expect(screen.queryByText('Router channel sale price')).toBeNull()
  expect(screen.queryByText('Router purchase cost')).toBeNull()
  expect(screen.queryByText('Dreamrouter catalogue price')).toBeNull()
  expect(screen.queryByText('Dreamrouter sale price')).toBeNull()
  router.unmount()

  render(
    <SixPricePreviewTable
      items={[row]}
      channelType={CHANNEL_TYPE_UTER_CLAUDE}
    />
  )
  expect(headerLabels()).toEqual([
    'Model',
    'Vendor official price',
    'Uter original price',
    'Channel original price',
    'Channel sale price',
    'Uter sale price',
    'Discount rate',
    'Billing expression',
  ])
  expect(screen.queryByText('Uter purchase price')).toBeNull()
  expect(screen.queryByText('Router official price')).toBeNull()
  expect(screen.queryByText('Dreamrouter catalogue price')).toBeNull()
  expect(screen.queryByText('Dreamrouter sale price')).toBeNull()
  expect(screen.queryByText('Router purchase cost')).toBeNull()
})

type RouterFourPriceCase = {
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

test.each<RouterFourPriceCase>([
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
])('Uter-Router 四价表 $name', (caseItem) => {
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
