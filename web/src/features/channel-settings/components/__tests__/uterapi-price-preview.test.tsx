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

import {
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_ROUTE,
} from '../../constants'
import { UterApiPricePreview } from '../uterapi-price-preview'

function previewItem() {
  return {
    channel_id: 0,
    model_name: 'gpt-a',
    provider: 'uterapi',
    region: '',
    deployment_id: '',
    currency: 'USD',
    pricing_source: 'newapi:/api/pricing',
    pricing_status: 'official_only',
    pricing_version: '',
    price_supported: true,
    fetched_at: 1,
    updated_at: 1,
    stale: false,
    fetched_age_hours: 0,
    official: {
      currency: 'USD',
      unit: 'per_1m_token',
      tiers: [
        {
          range_name: 'base',
          input_per_million_usd: 10,
          output_per_million_usd: 50,
          unit: 'per_1m_token',
        },
      ],
      channel_original_price: {
        range_name: 'channel_original',
        input_per_million_usd: 10,
        output_per_million_usd: 50,
        unit: 'per_1m_token',
      },
      source: 'newapi:/api/pricing',
      fetched_at: 1,
    },
    upstream_quote: {
      price_basis: 'CHANNEL_DISCOUNT',
      currency: 'USD',
      unit: 'per_1m_token',
      input_per_million_usd: 5,
      output_per_million_usd: 25,
      source: 'uterroute-discount',
    },
  }
}

function renderPreview(
  group: string,
  props: Partial<ComponentProps<typeof UterApiPricePreview>> = {}
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <UterApiPricePreview group={group} {...props} />
    </QueryClientProvider>
  )
}

function catalogItem(modelName: string, input: number, output: number) {
  return {
    ...previewItem(),
    model_name: modelName,
    official: {
      ...previewItem().official,
      tiers: [
        {
          range_name: 'base',
          input_per_million_usd: input,
          output_per_million_usd: output,
          unit: 'per_1m_token',
        },
      ],
    },
  }
}

beforeEach(() => {
  vi.restoreAllMocks()
})

test('Uter-API preview shows official and channel prices for the selected group', async () => {
  const get = vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        group: 'Codex',
        group_name: 'Codex · Standard',
        ratio: 0.5,
        currency: 'USD',
        fetched_at: 1,
        authenticated: true,
        items: [previewItem()],
      },
    },
  })
  renderPreview('Codex')

  expect(await screen.findByText('gpt-a')).toBeVisible()
  expect(screen.getByText('$10.0000 / $50.0000')).toBeVisible()
  expect(screen.getByText('$5.0000 / $25.0000')).toBeVisible()
  expect(screen.getByText('x0.5 / x0.5')).toBeVisible()
  expect(screen.getByText(/Codex · Standard/)).toBeVisible()
  const call = get.mock.calls.find(([url]) =>
    String(url).includes('/uterapi/price-preview')
  )
  expect(call?.[1]).toMatchObject({ params: { group: 'Codex' } })
})

test('Uter-API preview labels public-catalog fallback as reference only', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        group: 'Codex',
        group_name: 'Codex · Standard',
        ratio: 0.5,
        currency: 'USD',
        fetched_at: 1,
        authenticated: false,
        items: [previewItem()],
      },
    },
  })
  renderPreview('Codex')

  expect(
    await screen.findByText(
      'Public catalog reference prices: no upstream credential was available, so model availability is unverified.'
    )
  ).toBeVisible()
  expect(await screen.findByText('gpt-a')).toBeVisible()
})

test('Uter-API preview asks for a group before querying', () => {
  const get = vi.spyOn(api, 'get')
  renderPreview('')

  expect(
    screen.getByText('Choose a billing group to preview its prices.')
  ).toBeVisible()
  for (const header of [
    'Model',
    'Official price',
    'Channel price',
    'Channel discount',
    'Billing expression',
  ]) {
    expect(screen.getByText(header)).toBeVisible()
  }
  expect(
    get.mock.calls.some(([url]) =>
      String(url).includes('/uterapi/price-preview')
    )
  ).toBe(false)
})

test('Uter-API preview surfaces a failure without crashing', async () => {
  vi.spyOn(api, 'get').mockRejectedValue(new Error('upstream down'))
  renderPreview('Codex')

  expect(
    await screen.findByText('Could not preview prices for this group.')
  ).toBeVisible()
  expect(screen.getByText('Channel discount')).toBeVisible()
})

// 品牌渠道共用预览组件，目录文案必须跟随当前渠道类型，不能写死 Uter-API。
// 回归于：创建「优特-Claude」时错误显示「Uter-API 目录官方价格与渠道价格」。
test.each([
  [CHANNEL_TYPE_UTER_API, 'Uter-API'],
  [CHANNEL_TYPE_UTER_ROUTE, 'Uter-Router'],
  [CHANNEL_TYPE_UTER_CLAUDE, 'Uter-Claude'],
  [CHANNEL_TYPE_UTER_GPT, 'Uter-GPT'],
])('目录文案按渠道类型 %i 显示品牌 %s', (channelType, brand) => {
  renderPreview('', { channelType })
  expect(
    screen.getByText(
      `Official and channel prices from the ${brand} catalog for the selected group.`
    )
  ).toBeVisible()
})

test('目录文案缺省渠道类型时回退到 Uter-API', () => {
  renderPreview('')
  expect(
    screen.getByText(
      'Official and channel prices from the Uter-API catalog for the selected group.'
    )
  ).toBeVisible()
})

test('品牌渠道即使没有计费分组也展示六列表头', () => {
  renderPreview('', { channelType: CHANNEL_TYPE_UTER_ROUTE })

  expect(
    screen.getByText('Choose a billing group to preview its prices.')
  ).toBeVisible()
  for (const header of [
    'Model',
    'Vendor official price',
    'Channel original price',
    'Uter original price',
    'Channel sale price',
    'Uter purchase price',
    'Channel discount',
  ]) {
    expect(screen.getByText(header)).toBeVisible()
  }
})

// 编辑态新增模型的价格可见性：用户在「获取模型」里新勾选模型、尚未保存时，
// 落库价格表仍只有旧模型。catalog 预览必须按当前表单选中的模型集合展示，
// 让新模型的价格立即出现；这里按「输入空间矩阵」枚举各种选择形态。
type PreviewSelectionCase = {
  name: string
  selected: string[]
  expectedVisible: string[]
  expectedHidden: string[]
}

const catalogModels = [
  catalogItem('claude-sonnet-4-6', 3, 15),
  catalogItem('claude-haiku-4-5-20251001', 1, 5),
  catalogItem('claude-opus-4-6', 15, 75),
]

const previewSelectionCases: PreviewSelectionCase[] = [
  {
    name: '已选 9 个中新增 2 个：目录里 3 个模型里选中 2 个只显示 2 个',
    selected: ['claude-sonnet-4-6', 'claude-haiku-4-5-20251001'],
    expectedVisible: ['claude-sonnet-4-6', 'claude-haiku-4-5-20251001'],
    expectedHidden: ['claude-opus-4-6'],
  },
  {
    name: '全选：显示目录全部模型',
    selected: [
      'claude-sonnet-4-6',
      'claude-haiku-4-5-20251001',
      'claude-opus-4-6',
    ],
    expectedVisible: [
      'claude-sonnet-4-6',
      'claude-haiku-4-5-20251001',
      'claude-opus-4-6',
    ],
    expectedHidden: [],
  },
  {
    name: '空选择：不显示任何模型价格（不回退到整个目录）',
    selected: [],
    expectedVisible: [],
    expectedHidden: [
      'claude-sonnet-4-6',
      'claude-haiku-4-5-20251001',
      'claude-opus-4-6',
    ],
  },
  {
    name: '选择的模型不在目录：显示空价格，不展示目录其它模型',
    selected: ['not-in-catalog'],
    expectedVisible: [],
    expectedHidden: [
      'claude-sonnet-4-6',
      'claude-haiku-4-5-20251001',
      'claude-opus-4-6',
    ],
  },
  {
    name: '前后空格与重复值：规范化后仍能匹配到选中模型',
    selected: ['  claude-sonnet-4-6  ', 'claude-sonnet-4-6', ''],
    expectedVisible: ['claude-sonnet-4-6'],
    expectedHidden: ['claude-haiku-4-5-20251001', 'claude-opus-4-6'],
  },
]

test.each(previewSelectionCases)(
  'Uter-API 目录预览按当前选中模型过滤：$name',
  async (caseItem) => {
    vi.spyOn(api, 'get').mockResolvedValue({
      data: {
        success: true,
        data: {
          group: 'Codex',
          group_name: 'Codex · Standard',
          ratio: 0.5,
          currency: 'USD',
          fetched_at: 1,
          authenticated: true,
          items: catalogModels,
        },
      },
    })

    renderPreview('Codex', { models: caseItem.selected })

    for (const model of caseItem.expectedVisible) {
      expect(await screen.findByText(model)).toBeVisible()
    }
    for (const model of caseItem.expectedHidden) {
      expect(screen.queryByText(model)).not.toBeInTheDocument()
    }
    // 即使过滤后一行都没有，表头也必须保持可见。
    expect(screen.getByText('Channel discount')).toBeVisible()
  }
)

test('选中模型缺少目录价格时明确提示数量，不再静默隐藏', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        group: 'Codex',
        group_name: 'Codex · Standard',
        ratio: 0.5,
        currency: 'USD',
        fetched_at: 1,
        authenticated: true,
        items: catalogModels,
      },
    },
  })

  renderPreview('Codex', {
    models: ['claude-sonnet-4-6', 'model-without-any-price'],
  })

  expect(await screen.findByText('claude-sonnet-4-6')).toBeVisible()
  expect(
    await screen.findByText(/selected models without a price: 1/i)
  ).toBeVisible()
})

test('Uter-API 目录预览在传空 models 时保持旧行为：展示整个目录', async () => {
  // models 属性缺省的调用方（创建向导以外）不应因新参数而改变行为。
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        group: 'Codex',
        group_name: 'Codex · Standard',
        ratio: 0.5,
        currency: 'USD',
        fetched_at: 1,
        authenticated: true,
        items: catalogModels,
      },
    },
  })

  renderPreview('Codex')

  expect(await screen.findByText('claude-sonnet-4-6')).toBeVisible()
  expect(screen.getByText('claude-haiku-4-5-20251001')).toBeVisible()
  expect(screen.getByText('claude-opus-4-6')).toBeVisible()
})

test('目录预览加载期间不把全部选中模型误报为无价', async () => {
  // 根因回归：query 数据未就绪时 items 为空，旧逻辑会把所有选中模型算作
  // missingPriceCount，短暂显示「无可用价格的已选模型：N」的错误警告。
  let resolveRequest: ((value: unknown) => void) | undefined
  vi.spyOn(api, 'get').mockImplementation(
    () =>
      new Promise((resolve) => {
        resolveRequest = resolve
      })
  )

  renderPreview('Codex', {
    models: ['claude-sonnet-4-6', 'claude-opus-4-6'],
  })

  // 加载中：既不该有缺价警告，也不该把目录模型当成已加载
  expect(screen.queryByText(/selected models without a price/i)).toBeNull()
  expect(screen.queryByText('claude-sonnet-4-6')).toBeNull()

  // 解析后：目录中两个模型都有价，仍不应出现缺价警告
  resolveRequest?.({
    data: {
      success: true,
      data: {
        group: 'Codex',
        group_name: 'Codex · Standard',
        ratio: 0.5,
        currency: 'USD',
        fetched_at: 1,
        authenticated: true,
        items: catalogModels,
      },
    },
  })

  expect(await screen.findByText('claude-sonnet-4-6')).toBeVisible()
  expect(screen.queryByText(/selected models without a price/i)).toBeNull()
})
