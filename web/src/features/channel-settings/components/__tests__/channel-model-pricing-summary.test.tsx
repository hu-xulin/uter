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
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, expect, test, vi } from 'vitest'

import { getChannelBillingSnapshots, getChannelModelPricing } from '../../api'
import { ChannelModelPricingSection } from '../channel-model-pricing-section'
import { summarizePricingByIdentity } from '../channel-model-pricing-utils'

vi.mock('../../api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../../api')>()
  return {
    ...actual,
    getChannelModelPricing: vi.fn(),
    getChannelBillingSnapshots: vi.fn(),
  }
})

function record(
  modelName: string,
  provider: string,
  pricingStatus: 'configured' | 'needs_review' | 'official_only'
) {
  return {
    channel_id: 1233,
    model_name: modelName,
    provider,
    region: '',
    deployment_id: '',
    currency: 'USD',
    pricing_source: 'uterroute-official',
    pricing_status: pricingStatus,
    pricing_version: 'v1',
    price_supported: true,
    fetched_at: 1,
    updated_at: 1,
    stale: false,
    fetched_age_hours: 0,
  }
}

function renderSection(
  options: { modelMapping?: string; publishedModels?: string[] } = {}
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <ChannelModelPricingSection channelId={1233} {...options} />
    </QueryClientProvider>
  )
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(getChannelBillingSnapshots).mockResolvedValue({
    success: true,
    data: { items: [] },
  } as never)
})

test('counts each pricing identity and surfaces the review filter', async () => {
  const user = userEvent.setup()
  // m-a exists under two providers: those are two independent price records,
  // not a duplicate row, so both must be counted and shown.
  vi.mocked(getChannelModelPricing).mockResolvedValue({
    success: true,
    data: {
      items: [
        record('m-a', 'uterroute', 'configured'),
        record('m-a', 'newapi-compatible', 'configured'),
        record('m-b', 'uterroute', 'configured'),
        record('m-c', 'uterroute', 'needs_review'),
      ],
    },
  } as never)

  renderSection()
  await waitFor(() =>
    expect(screen.getByText(/4 models · 3 configured · 1 review/)).toBeVisible()
  )

  const toggle = screen.getByRole('button', { name: /Needs review/ })
  expect(toggle).toHaveAttribute('aria-pressed', 'false')
  await user.click(toggle)
  expect(toggle).toHaveAttribute('aria-pressed', 'true')
  expect(screen.getByText('m-c')).toBeVisible()
  expect(screen.queryByText('m-a')).not.toBeInTheDocument()
  expect(screen.queryByText('m-b')).not.toBeInTheDocument()

  await user.click(toggle)
  // m-a still renders both provider rows once the filter is released; the
  // assertion only cares that the model is visible again.
  expect(screen.getAllByText('m-a').length).toBeGreaterThan(0)
  expect(screen.getByText('m-b')).toBeInTheDocument()
})

test('only the first model price detail is expanded by default', async () => {
  const user = userEvent.setup()
  vi.mocked(getChannelModelPricing).mockResolvedValue({
    success: true,
    data: {
      items: [
        record('model-first', 'uterroute', 'configured'),
        record('model-second', 'uterroute', 'configured'),
        record('model-third', 'uterroute', 'configured'),
      ],
    },
  } as never)

  renderSection()
  await waitFor(() =>
    expect(screen.getByText(/3 models · 3 configured · 0 review/)).toBeVisible()
  )

  // 所有模型的标题行都在，可通过外层容器下拉查看。
  expect(screen.getByText('model-first')).toBeVisible()
  expect(screen.getByText('model-second')).toBeVisible()
  expect(screen.getByText('model-third')).toBeVisible()

  // 默认只有第一个模型展开价格明细；其余两个的价格标签不渲染。
  const firstToggle = screen.getByRole('button', {
    name: /model-first/,
  })
  const secondToggle = screen.getByRole('button', {
    name: /model-second/,
  })
  const thirdToggle = screen.getByRole('button', {
    name: /model-third/,
  })
  expect(firstToggle).toHaveAttribute('aria-expanded', 'true')
  expect(secondToggle).toHaveAttribute('aria-expanded', 'false')
  expect(thirdToggle).toHaveAttribute('aria-expanded', 'false')

  // 只有一处 Uter 售价明细（属于第一个模型）。
  expect(screen.getAllByText(/Uter sale price:/)).toHaveLength(1)

  // 点击第二个模型可切换展开，第一个自动收起。
  await user.click(secondToggle)
  expect(screen.getByRole('button', { name: /model-first/ })).toHaveAttribute(
    'aria-expanded',
    'false'
  )
  expect(screen.getByRole('button', { name: /model-second/ })).toHaveAttribute(
    'aria-expanded',
    'true'
  )
})

test('shows only published aliases when the channel uses redirects', async () => {
  vi.mocked(getChannelModelPricing).mockResolvedValue({
    success: true,
    data: {
      items: [
        record('MiniMax-H3-Max', 'uterroute', 'configured'),
        record('MiniMax-H3-Max-dr', 'uterroute', 'configured'),
        record('Unmapped-Model', 'uterroute', 'configured'),
      ],
    },
  } as never)

  renderSection({
    modelMapping: '{"MiniMax-H3-Max-dr":"MiniMax-H3-Max"}',
    publishedModels: ['MiniMax-H3-Max-dr'],
  })

  await waitFor(() =>
    expect(screen.getByText(/1 models · 1 configured · 0 review/)).toBeVisible()
  )
  expect(screen.getByText('MiniMax-H3-Max-dr')).toBeVisible()
  expect(screen.queryByText('MiniMax-H3-Max')).not.toBeInTheDocument()
  expect(screen.queryByText('Unmapped-Model')).not.toBeInTheDocument()
})

test('historical price rows for deselected models are hidden from the pricing tab', async () => {
  // Claude-Basic 场景：价格表保留 9 条历史行，用户取消勾选 1 个模型后只剩
  // 8 个已发布模型。定价页必须按当前模型集合裁剪，不能展示全部历史行。
  const published = [
    'claude-sonnet-5',
    'claude-opus-5',
    'claude-haiku-5',
    'claude-sonnet-4',
    'claude-opus-4',
    'claude-haiku-4',
    'claude-3-7-sonnet',
    'claude-3-5-haiku',
  ]
  const removed = 'claude-removed-model'
  vi.mocked(getChannelModelPricing).mockResolvedValue({
    success: true,
    data: {
      items: [...published, removed].map((name) =>
        record(name, 'uterroute', 'configured')
      ),
    },
  } as never)

  renderSection({ publishedModels: published })
  await waitFor(() =>
    expect(screen.getByText(/8 models · 8 configured · 0 review/)).toBeVisible()
  )
  expect(screen.queryByText(removed)).not.toBeInTheDocument()
  for (const name of published) {
    expect(screen.getByText(name)).toBeVisible()
  }
})

test('explicitly empty published models show an empty pricing list', async () => {
  vi.mocked(getChannelModelPricing).mockResolvedValue({
    success: true,
    data: {
      items: [record('claude-sonnet-5', 'uterroute', 'configured')],
    },
  } as never)

  renderSection({ publishedModels: [] })
  await waitFor(() =>
    expect(screen.getByText(/No channel pricing records yet/)).toBeVisible()
  )
  expect(screen.queryByText('claude-sonnet-5')).not.toBeInTheDocument()
})

test('keeps Bailian third-party price as channel price only', async () => {
  // 非阿里系模型在阿里云帮助页上的价格是百炼渠道价，不能显示为官方价。
  const bailianRecord = {
    ...record('glm-5.2', 'alibaba-bailian', 'configured'),
    official: {
      currency: 'USD',
      unit: 'per_1m_token',
      tiers: [],
      channel_price_tiers: [
        {
          range_name: 'Default',
          unit: 'per_1m_token',
          input_per_million_usd: 8,
          output_per_million_usd: 28,
        },
      ],
      source: 'bailian-official',
      fetched_at: 1,
      currency_inferred: true,
    },
  }
  vi.mocked(getChannelModelPricing).mockResolvedValue({
    success: true,
    data: { items: [bailianRecord] },
  } as never)

  renderSection()
  await waitFor(() =>
    expect(screen.getByText(/Upstream official price:/)).toHaveTextContent(
      'Not available'
    )
  )
  expect(screen.getByText(/Upstream channel price tiers \(1\)/)).toBeVisible()
})

test('applies the same alias-only rule to a different channel mapping', async () => {
  vi.mocked(getChannelModelPricing).mockResolvedValue({
    success: true,
    data: {
      items: [
        record('gpt-5-upstream', 'uterroute', 'configured'),
        record('gpt-5-upstream-dr', 'uterroute', 'configured'),
        record('claude-upstream-dr', 'uterroute', 'configured'),
      ],
    },
  } as never)

  renderSection({
    modelMapping: '{"gpt-5-upstream-dr":"gpt-5-upstream"}',
    publishedModels: ['gpt-5-upstream-dr'],
  })

  await waitFor(() =>
    expect(screen.getByText(/1 models · 1 configured · 0 review/)).toBeVisible()
  )
  expect(screen.getByText('gpt-5-upstream-dr')).toBeVisible()
  expect(screen.queryByText('gpt-5-upstream')).not.toBeInTheDocument()
  expect(screen.queryByText('claude-upstream-dr')).not.toBeInTheDocument()
})

test('a configured identity cannot hide another identity awaiting review', async () => {
  vi.mocked(getChannelModelPricing).mockResolvedValue({
    success: true,
    data: {
      items: [
        record('m-a', 'uterroute', 'needs_review'),
        record('m-a', 'newapi-compatible', 'configured'),
      ],
    },
  } as never)

  renderSection()
  await waitFor(() =>
    expect(screen.getByText(/2 models · 1 configured · 1 review/)).toBeVisible()
  )
})

test('one model name with four identities yields four independent counts', () => {
  const items = [
    {
      ...record('model-a', 'provider-a', 'configured'),
      region: 'region-a',
      deployment_id: 'deploy-a',
    },
    {
      ...record('model-a', 'provider-a', 'configured'),
      region: 'region-a',
      deployment_id: 'deploy-b',
      pricing_status: 'configured' as const,
    },
    {
      ...record('model-a', 'provider-a', 'needs_review'),
      region: 'region-b',
      deployment_id: 'deploy-a',
      pricing_status: 'needs_review' as const,
    },
    {
      ...record('model-a', 'provider-b', 'official_only'),
      region: 'region-a',
      deployment_id: 'deploy-a',
      pricing_status: 'official_only' as const,
    },
  ]
  expect(summarizePricingByIdentity(items)).toEqual({
    total: 4,
    configured: 2,
    review: 1,
    officialOnly: 1,
  })

  // 同一身份重复出现时，needs_review 优先，不能被 configured 行掩盖。
  const repeated = [
    {
      ...record('model-a', 'provider-a', 'configured'),
      region: 'region-a',
      deployment_id: 'deploy-a',
      pricing_status: 'configured' as const,
    },
    {
      ...record('model-a', 'provider-a', 'needs_review'),
      region: 'region-a',
      deployment_id: 'deploy-a',
      pricing_status: 'needs_review' as const,
    },
  ]
  expect(summarizePricingByIdentity(repeated)).toEqual({
    total: 1,
    configured: 0,
    review: 1,
    officialOnly: 0,
  })
})
