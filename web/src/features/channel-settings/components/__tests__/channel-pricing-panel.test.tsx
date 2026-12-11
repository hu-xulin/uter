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
import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, test, vi } from 'vitest'

import { parseTierRules } from '@/features/channel-settings/lib/tier-rules'
import { api } from '@/lib/api'

import { ChannelPricingPanel } from '../channel-pricing-panel'

beforeEach(() => {
  vi.restoreAllMocks()
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url.endsWith('/model_pricing/schedule')) {
      return {
        data: {
          success: true,
          data: { channel_id: 7, enabled: false, schedule: {} },
        },
      }
    }
    if (url.endsWith('/model_pricing/reviews')) {
      return { data: { success: true, data: { channel_id: 7, items: [] } } }
    }
    if (url.endsWith('/model_pricing/history')) {
      return { data: { success: true, data: { channel_id: 7, items: [] } } }
    }
    if (url.endsWith('/sync_capabilities')) {
      return {
        data: {
          success: true,
          data: {
            provider: {
              capabilities: {
                official_pricing: { status: 'SUPPORTED' },
                channel_pricing: { status: 'SUPPORTED' },
                token_pricing: { status: 'SUPPORTED' },
                image_pricing: { status: 'SUPPORTED' },
                video_pricing: { status: 'SUPPORTED' },
                audio_pricing: { status: 'SUPPORTED' },
                per_call_pricing: { status: 'SUPPORTED' },
                per_second_pricing: { status: 'SUPPORTED' },
                per_minute_pricing: { status: 'SUPPORTED' },
                deployment_pricing: { status: 'SUPPORTED' },
              },
              sync_frequency: '',
            },
          },
        },
      }
    }
    if (url.endsWith('/pricing_audit')) {
      return { data: { success: true, data: null } }
    }
    if (url.endsWith('/model_pricing')) {
      return {
        data: {
          success: true,
          data: {
            channel_id: 7,
            items: [
              {
                channel_id: 7,
                model_name: 'qwen-plus',
                provider: 'aliyun-bailian',
                region: 'cn-beijing',
                currency: 'CNY',
                pricing_source: 'bailian-official',
                pricing_status: 'official_only',
                pricing_version: 'v1',
                fetched_at: 1,
                updated_at: 2,
                official: {
                  currency: 'CNY',
                  unit: 'per_1m_token',
                  tiers: [
                    {
                      range_name: 'Default',
                      input_per_million_usd: 2,
                      output_per_million_usd: 4,
                      unit: 'per_1m_token',
                    },
                  ],
                  source: 'bailian-official',
                  fetched_at: 1,
                  component_prices: [
                    {
                      name: 'Voice cloning',
                      type: 'tts_vc_model',
                      unit: 'per_call',
                      usd: 9.9,
                    },
                  ],
                },
              },
            ],
          },
        },
      }
    }
    return { data: { success: true, data: { items: [] } } }
  })
})

function renderPanel(
  options: {
    showSchedule?: boolean
    configureOnly?: boolean
    baseUrl?: string
    selectedModels?: string[]
  } = {}
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <ChannelPricingPanel
        channelId={7}
        baseUrl={options.baseUrl ?? 'https://example.com'}
        showSchedule={options.showSchedule}
        configureOnly={options.configureOnly}
        selectedModels={options.selectedModels}
      />
    </QueryClientProvider>
  )
}

test('pricing selects render translated labels instead of raw enum values', async () => {
  renderPanel()

  expect(
    (await screen.findAllByText('Fixed multiplier')).length
  ).toBeGreaterThan(0)
  expect(screen.getAllByText('Vendor official price').length).toBeGreaterThan(0)
  expect(screen.getAllByText('All models').length).toBeGreaterThan(0)
  expect(screen.queryByText('multiply')).not.toBeInTheDocument()
  expect(screen.queryByText('official')).not.toBeInTheDocument()
})

test('Bailian pricing keeps official basis selectable and does not force channel', async () => {
  const user = userEvent.setup()
  renderPanel({ baseUrl: 'https://dashscope.aliyuncs.com/api/v1' })

  const trigger = screen.getByRole('combobox', { name: 'Price basis' })
  await waitFor(() =>
    expect(trigger).toHaveTextContent('Vendor official price')
  )

  await user.click(trigger)
  const officialOption = await screen.findByRole('option', {
    name: 'Vendor official price',
  })
  expect(officialOption).not.toHaveAttribute('aria-disabled', 'true')
  expect(officialOption).not.toHaveAttribute('data-disabled')
  await user.click(officialOption)
  await waitFor(() =>
    expect(trigger).toHaveTextContent('Vendor official price')
  )

  await user.click(trigger)
  await user.click(
    await screen.findByRole('option', { name: 'Channel sale price' })
  )
  await waitFor(() => expect(trigger).toHaveTextContent('Channel sale price'))

  await user.click(trigger)
  await user.click(
    await screen.findByRole('option', { name: 'Vendor official price' })
  )
  await waitFor(() =>
    expect(trigger).toHaveTextContent('Vendor official price')
  )
})

test('channel model row lists additional service prices next to the token tier', async () => {
  renderPanel()

  expect(await screen.findByText(/Additional service price/)).toBeVisible()
  expect(screen.getByText(/Voice cloning/)).toBeVisible()
})

test('automatic update cadence exposes labels without touching sale prices', async () => {
  renderPanel()

  expect(
    await screen.findByText(/Model detection vs\. price sync/)
  ).toBeVisible()
  const scheduleSection = screen
    .getByText(/Model detection vs\. price sync/)
    .closest('section')
  expect(scheduleSection).not.toBeNull()
  const scoped = within(scheduleSection as HTMLElement)
  // jsdom 不会像浏览器一样通过点击 summary 切换 details.open；直接展开折叠区，
  // 让这里检查的是真实控件内容而不是折叠状态。
  const advanced = scoped
    .getByText('Advanced options')
    .closest('details') as HTMLDetailsElement
  advanced.open = true
  for (const label of [
    'Enabled',
    'Official price interval (minutes)',
    'Channel price interval (minutes)',
  ]) {
    expect(scoped.getByText(label)).toBeVisible()
  }
  expect(scoped.getByRole('button', { name: 'Save schedule' })).toBeVisible()
  // The model list is owned by upstream model detection; the cadence section
  // must not expose a second model-sync timer.
  expect(
    scoped.queryByText('Model sync interval (minutes)')
  ).not.toBeInTheDocument()
})
test('official-only rows expose an explicit adopt-official-price action', async () => {
  const post = vi.spyOn(api, 'post').mockResolvedValue({
    data: { success: true, data: { seeded: 1, skipped: 0 } },
  })
  renderPanel()

  const button = await screen.findByRole('button', {
    name: 'Use official prices',
  })
  await waitFor(() => expect(button).toBeEnabled())
  await button.click()
  await waitFor(() =>
    expect(post).toHaveBeenCalledWith(
      '/api/channel-setting/7/model_pricing/seed',
      { overwrite: false },
      expect.anything()
    )
  )
})

test('renders official, channel and default-marked Uter prices separately', async () => {
  const previous = vi.mocked(api.get).getMockImplementation()
  vi.spyOn(api, 'get').mockImplementation(async (url, ...args) => {
    if (url.endsWith('/model_pricing')) {
      return {
        data: {
          success: true,
          data: {
            channel_id: 7,
            items: [
              {
                channel_id: 7,
                model_name: 'claude-fable-5',
                provider: 'uterroute',
                region: '',
                currency: 'USD',
                pricing_source: 'uterroute-official',
                pricing_status: 'configured',
                pricing_version: 'v1',
                fetched_at: Math.floor(Date.now() / 1000),
                updated_at: Math.floor(Date.now() / 1000),
                official: {
                  currency: 'USD',
                  unit: 'expression',
                  tiers: null,
                  price_kind: 'BILLING_EXPRESSION',
                  source: 'uterroute-expression',
                  fetched_at: Math.floor(Date.now() / 1000),
                  billing_expr: 'tier("base", p * 10 + c * 50)',
                  expression_status: 'EXECUTABLE',
                },
                upstream_quote: {
                  price_basis: 'CHANNEL_DISCOUNT',
                  currency: 'USD',
                  unit: 'per_1m_token',
                  input_per_million_usd: 6,
                  output_per_million_usd: 30,
                  discount_ratio: 0.6,
                  source: 'uterroute-discount',
                },
                internal: {
                  mode: 'tiered_expr',
                  billing_expr: '((tier("base", p * 10 + c * 50)) * 0.6) * 1.1',
                  source: 'uterroute-discount',
                  discount_ratio: 0.6,
                },
              },
            ],
          },
        },
      }
    }
    if (previous) return previous(url, ...args)
    return { data: { success: true, data: { items: [] } } }
  })

  renderPanel()
  expect(await screen.findByText(/\$6\.0000 \/ \$30\.0000/)).toBeVisible()
  // 销售价表达式按维度展开（与官方价列同构），不再折叠成 Expression。
  // fixture 表达式 p * 10 + c * 50 解析为 completion ×50, input ×10；
  // 标签表顺序为 completion 先于 input。
  expect(
    await screen.findByText(/Uter sale price: completion ×50, input ×10/)
  ).toBeVisible()
  expect(screen.queryByText(/Uter sale price: Expression/)).toBeNull()
})

test('create wizard hides the schedule because Update settings owns it', async () => {
  renderPanel({ showSchedule: false })

  expect((await screen.findAllByText('All models')).length).toBeGreaterThan(0)
  expect(
    screen.queryByText(/Scheduled price update|Update settings/)
  ).not.toBeInTheDocument()
})

test('creation pricing step keeps only configuration controls', async () => {
  renderPanel({ configureOnly: true })

  expect(await screen.findByText('Batch pricing')).toBeVisible()
  expect(await screen.findByText('qwen-plus')).toBeVisible()
  for (const hidden of [
    'Upstream catalog',
    /Scheduled price update|Update settings/,
    'Pending price reviews',
    'Sync diagnostics',
    'Upstream parity',
    'Upstream reconciliation',
    'Price source audit',
    'Recent price changes',
  ]) {
    expect(screen.queryByText(hidden)).not.toBeInTheDocument()
  }
})

test('batch pricing preview keeps every table header sticky in the scroll container', async () => {
  vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        basis: 'official',
        mode: 'multiply',
        value: 0.6,
        dry_run: true,
        updated: 1,
        items: [
          {
            model_name: 'claude-fable-5',
            mode: 'per_1m_token',
            version: 'v1',
            input_per_million_usd: 6,
            output_per_million_usd: 30,
            cache_per_million_usd: 0.6,
            create_cache_per_million_usd: 8.25,
          },
        ],
        skipped: [
          { model_name: 'wan3.0-video', reason: 'multiple price tiers' },
        ],
      },
    },
  })

  renderPanel({ configureOnly: true })
  const previewButton = await screen.findByRole('button', { name: 'Preview' })
  await waitFor(() => expect(previewButton).toBeEnabled())
  await previewButton.click()

  const headers = await screen.findAllByRole('columnheader')
  expect(headers).toHaveLength(7)
  for (const header of headers) {
    expect(header).toHaveClass('sticky', 'top-0', 'bg-muted')
  }
})

test('batch pricing preview only lists selected models and pins pending ones first', async () => {
  vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        basis: 'official',
        mode: 'multiply',
        value: 0.8,
        dry_run: true,
        updated: 159,
        items: [
          {
            model_name: 'not-selected',
            mode: 'per_1m_token',
            input_per_million_usd: 1,
          },
          {
            model_name: 'qwen-image-3.0',
            mode: 'per_image',
            input_per_million_usd: 0.03,
          },
          {
            model_name: 'qwen-plus',
            mode: 'per_1m_token',
            input_per_million_usd: 0.5,
          },
          {
            model_name: 'qwen-image-3.0-pro',
            mode: 'per_image',
            input_per_million_usd: 0.03,
            dimension_margins: [
              { dimension: 'image', issue: 'purchase_missing' },
            ],
          },
        ],
        skipped: [
          { model_name: 'not-selected', reason: 'some directory-only reason' },
        ],
      },
    },
  })

  renderPanel({
    configureOnly: true,
    selectedModels: ['qwen-image-3.0', 'qwen-plus', 'qwen-image-3.0-pro'],
  })
  const previewButton = await screen.findByRole('button', { name: 'Preview' })
  await waitFor(() => expect(previewButton).toBeEnabled())
  await previewButton.click()

  const rows = await waitFor(() => {
    const found = screen
      .getAllByRole('row')
      .filter((row) => row.querySelectorAll('td').length > 0)
    expect(found).toHaveLength(3)
    return found
  })
  const names = rows.map((row) => row.querySelector('td')?.textContent ?? '')
  expect(names.some((name) => name.includes('qwen-image-3.0-pro'))).toBe(true)
  expect(
    names.some(
      (name) => name.includes('qwen-image-3.0') && !name.includes('pro')
    )
  ).toBe(true)
  expect(names.some((name) => name.includes('qwen-plus'))).toBe(true)
  expect(names.some((name) => name.includes('not-selected'))).toBe(false)
  expect(screen.getByText('3 models')).toBeVisible()
  expect(screen.queryByText('159 models')).not.toBeInTheDocument()
  expect(screen.queryByText(/skipped/i)).not.toBeInTheDocument()
  expect(names[0]).toContain('qwen-image-3.0-pro')
  expect(names[1]).toContain('qwen-image-3.0')
  expect(screen.getByText('Purchase price missing')).toBeVisible()
})

test('batch pricing preview shows the scaled expression for expression-priced models', async () => {
  vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        basis: 'channel',
        mode: 'markup',
        value: 0.1,
        dry_run: true,
        updated: 1,
        items: [
          {
            model_name: 'gpt-image-2',
            mode: 'tiered_expr',
            version: 'v1',
            billing_expr:
              'tier("base", p * 4.125 + c * 0 + cr * 1.03125 + img * 6.6 + img_o * 24.75)',
          },
        ],
        skipped: [],
      },
    },
  })

  renderPanel({ configureOnly: true })
  const previewButton = await screen.findByRole('button', { name: 'Preview' })
  await waitFor(() => expect(previewButton).toBeEnabled())
  await previewButton.click()

  expect(await screen.findByText('gpt-image-2')).toBeVisible()
  expect(screen.getByText(/img_o \* 24\.75/)).toBeVisible()
  expect(screen.getByText('Expression')).toBeVisible()
  expect(screen.queryByText(/skipped/i)).not.toBeInTheDocument()
})

describe('parseTierRules', () => {
  test('rejects non-array input', () => {
    expect(() => parseTierRules('{}')).toThrow(
      'Tier rules must be a JSON array.'
    )
  })

  test('returns undefined for blank input', () => {
    expect(parseTierRules('   ')).toBeUndefined()
  })

  test('rejects null rule entries', () => {
    expect(() => parseTierRules('[null]')).toThrow(
      'Tier rule 1 must be an object.'
    )
  })

  test('rejects invalid selectors', () => {
    expect(() =>
      parseTierRules('[{"range_name":123,"mode":"multiply","value":0.5}]')
    ).toThrow('selectors must be strings')
  })

  test('rejects empty mode', () => {
    expect(() => parseTierRules('[{"mode":"  ","value":0.5}]')).toThrow(
      'mode is required'
    )
  })

  test('rejects non-finite values', () => {
    expect(() => parseTierRules('[{"mode":"multiply","value":"0.5"}]')).toThrow(
      'finite number'
    )
  })

  test('rejects duplicate normalized selectors', () => {
    expect(() =>
      parseTierRules(
        JSON.stringify([
          {
            range_name: 'long',
            mode: 'multiply',
            value: 0.5,
          },
          {
            range_name: ' LONG ',
            mode: 'multiply',
            value: 0.7,
          },
        ])
      )
    ).toThrow('Duplicate tier rule selector')
  })

  test('rejects invalid dimension values', () => {
    expect(() =>
      parseTierRules(
        '[{"mode":"multiply","value":0.5,"dimension_values":{"input":"0.4"}}]'
      )
    ).toThrow('invalid dimension value')
  })

  test('keeps dimension values', () => {
    const result = parseTierRules(
      JSON.stringify([
        {
          range_name: 'long',
          mode: 'multiply',
          value: 0.5,
          dimension_values: {
            input: 0.4,
            output: 0.7,
          },
        },
      ])
    )

    expect(result?.[0].dimension_values).toEqual({
      input: 0.4,
      output: 0.7,
    })
    expect(result?.[0].range_name).toBe('long')
  })
})

test('sync diagnostics keep upstream official fields and official price origin apart', async () => {
  const user = userEvent.setup()
  let resolution: {
    status: string
    code: string
    count: number
    details: Record<string, number>
  } = {
    status: 'OK',
    code: 'vendor_page',
    count: 3,
    details: { total: 11, vendor_page: 3 },
  }
  let warnings: string[] = []
  let warningCodes: string[] = []
  const postSpy = vi.spyOn(api, 'post').mockImplementation(
    async () =>
      ({
        data: {
          success: true,
          data: {
            channel_id: 7,
            channel_name: 'Claude-Basic',
            checked_at: 1,
            models: { status: 'FETCHED', code: 'discovered', count: 42 },
            official_pricing: {
              status: 'UNSUPPORTED',
              code: 'no_upstream_official_field',
              count: 0,
            },
            official_resolution: resolution,
            channel_pricing: {
              status: 'OFFICIAL_ONLY',
              code: 'records',
              count: 11,
              details: {
                total: 11,
                configured: 0,
                official_only: 11,
                needs_review: 0,
              },
            },
            warnings,
            warning_codes: warningCodes,
          },
        },
      }) as never
  )

  renderPanel()
  await user.click(
    await screen.findByRole('button', { name: 'Run diagnostics' })
  )
  expect(
    await screen.findByText('3 of 11 rows use the vendor list price')
  ).toBeVisible()
  // 上游文档没声明官方字段，但参考链已落库厂商标价：不得再报「官方价格不可用」。
  expect(
    screen.queryByText(
      'Official pricing is unavailable; do not treat it as verified.'
    )
  ).not.toBeInTheDocument()

  resolution = {
    status: 'DERIVED',
    code: 'ratio_only',
    count: 11,
    details: { total: 11, ratio_only: 11 },
  }
  warnings = [
    'Official amounts are converted from ratios, not published as a vendor list price; they stay UNVERIFIED.',
  ]
  warningCodes = ['official_pricing_derived']
  await user.click(screen.getByRole('button', { name: 'Run diagnostics' }))
  expect(
    await screen.findByText('11 of 11 rows are converted from ratios')
  ).toBeVisible()
  expect(
    screen.getByText(
      'Official amounts are converted from ratios, not published as a vendor list price; they stay UNVERIFIED.'
    )
  ).toBeVisible()

  postSpy.mockRestore()
})

test('保护策略下拉与预览/应用按钮使用同一高度档，底部对齐时顶部也齐', async () => {
  renderPanel({ configureOnly: true })
  const trigger = await screen.findByLabelText('Protection mode')
  const preview = await screen.findByRole('button', { name: 'Preview' })
  const apply = await screen.findByRole('button', { name: 'Apply' })

  // Input / Select 的 md 高度与 Button 的 md 高度同为 36px；
  // 过去按钮用 sm（32px），items-end 后只有底部齐、顶部错位。
  // SelectTrigger 高度由 data-size 变体驱动，默认档即 md。
  expect(trigger.className).toContain(
    'data-[size=default]:h-(--ds-control-height-md)'
  )
  expect(trigger.getAttribute('data-size')).not.toBe('sm')
  expect(preview).toHaveClass('h-(--ds-button-height-md)')
  expect(apply).toHaveClass('h-(--ds-button-height-md)')
  expect(preview).not.toHaveClass('h-(--ds-button-height-sm)')
  expect(apply).not.toHaveClass('h-(--ds-button-height-sm)')

  // 按钮单元格与字段单元格同构（Label 占位 + 6px 间距），保证顶部也齐。
  const actionCell = preview.parentElement?.parentElement
  expect(actionCell).toHaveClass('space-y-1.5')
  expect(actionCell?.querySelector('label[aria-hidden="true"]')).toHaveClass(
    'invisible'
  )
})

// 与「检测与更新」节奏同款防线：规则 GET 瞬时失败时表单停在默认值，若不告警，
// 渠道保存会把运营配置的定价规则覆盖回出厂值。失败必须可见并可重试。
test('批量定价规则加载失败时显示可重试告警', async () => {
  const previous = vi.mocked(api.get).getMockImplementation()
  vi.spyOn(api, 'get').mockImplementation(async (url, ...args) => {
    if (url.endsWith('/model_pricing/batch_config')) {
      throw new Error('connection refused')
    }
    if (previous) return previous(url, ...args)
    return { data: { success: true, data: { items: [] } } }
  })
  renderPanel()

  expect(
    await screen.findByText(
      'Could not load the saved pricing rule. The form shows defaults; saving the channel would overwrite them.'
    )
  ).toBeVisible()
  expect(screen.getByRole('button', { name: 'Retry' })).toBeVisible()
})
