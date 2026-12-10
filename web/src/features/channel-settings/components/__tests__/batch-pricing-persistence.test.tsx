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
import i18next from 'i18next'
import { beforeAll, beforeEach, expect, test, vi } from 'vitest'

import en from '@/i18n/locales/en.json'
import zh from '@/i18n/locales/zh.json'
import { api } from '@/lib/api'

import { ChannelPricingPanel } from '../channel-pricing-panel'

// 全局 setup 用空字典初始化 i18next 以隔离无关测试；本文件断言真实渲染文案，
// 必须在这里加载 en 资源，否则 t(枚举键) 会直接回显 "OFFICIAL_PRICE"。
beforeAll(() => {
  i18next.addResourceBundle('en', 'translation', en.translation, true, true)
  i18next.addResourceBundle('zh', 'translation', zh.translation, true, true)
})

let storedConfig: {
  basis: string
  base_price_kind: string
  mode: string
  value: string
  scope: string
  prefixes: string
  category: string
  selected_models: string[]
  filter_providers: string
  filter_regions: string
  filter_deployments: string
  filter_sources: string
  filter_modes: string
  dimensions: string[]
  dimension_values: Record<string, number>
  tier_rules_text: string
  overwrite_manual: boolean
  min_margin_percent: string
  protection_mode: string
  approval_note: string
}

const savedConfig = {
  basis: 'official',
  base_price_kind: 'OFFICIAL_PRICE',
  mode: 'multiply',
  value: '0.42',
  scope: 'models',
  prefixes: '',
  category: 'text',
  selected_models: ['gpt-4o'],
  filter_providers: '',
  filter_regions: '',
  filter_deployments: '',
  filter_sources: '',
  filter_modes: '',
  dimensions: ['input', 'output'],
  dimension_values: { input: 0.7 },
  tier_rules_text: '',
  overwrite_manual: true,
  min_margin_percent: '15',
  protection_mode: 'partial',
  approval_note: '',
}

beforeEach(() => {
  vi.restoreAllMocks()
  storedConfig = structuredClone(savedConfig)
  vi.spyOn(api, 'put').mockImplementation(async (_url, body) => {
    storedConfig = { ...storedConfig, ...(body as typeof storedConfig) }
    return { data: { success: true, data: { id: 7, saved: true } } }
  })
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url.endsWith('/model_pricing/batch_config')) {
      return { data: { success: true, data: { config: storedConfig } } }
    }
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
    return { data: { success: true, data: { items: [] } } }
  })
})

function renderPanel(
  client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  }),
  onConfigSnapshot?: (config: { value: string }) => void,
  onRuleInvalidated?: () => void
) {
  return render(
    <QueryClientProvider client={client}>
      <ChannelPricingPanel
        channelId={7}
        baseUrl='https://example.com'
        configureOnly
        onConfigSnapshot={onConfigSnapshot}
        onRuleInvalidated={onRuleInvalidated}
      />
    </QueryClientProvider>
  )
}

test('reopening a channel restores the saved batch-pricing value and scope', async () => {
  renderPanel()

  const valueInput = await screen.findByLabelText('Value')
  await waitFor(() => expect(valueInput).toHaveValue('0.42'))
  const scopeSelect = screen.getByLabelText('3. Scope')
  expect(scopeSelect).toHaveTextContent('Specific models')
  expect(screen.getByLabelText('Minimum margin')).toHaveValue('15')
})

test('dimension-specific ratios are edited structurally, persisted and sent to preview', async () => {
  const post = vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        dry_run: true,
        updated: 0,
        items: [],
        skipped: [],
        basis: 'official',
        mode: 'multiply',
        value: 0.42,
      },
    },
  })
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: { id: 7, saved: true } },
  })
  const user = userEvent.setup()
  renderPanel()

  const inputRatio = await screen.findByLabelText('Input ratio')
  await waitFor(() => expect(inputRatio).toHaveValue(0.7))
  const outputRatio = screen.getByLabelText('Output ratio')
  await user.clear(outputRatio)
  await user.type(outputRatio, '0.45')

  await waitFor(() =>
    expect(put).toHaveBeenCalledWith(
      '/api/channel-setting/7/model_pricing/batch_config',
      expect.objectContaining({
        dimension_values: { input: 0.7, output: 0.45 },
      }),
      expect.anything()
    )
  )

  const preview = screen.getByRole('button', { name: 'Preview' })
  await waitFor(() => expect(preview).toBeEnabled())
  await preview.click()
  expect(post).toHaveBeenCalledWith(
    '/api/channel-setting/7/model_pricing/batch',
    expect.objectContaining({
      dimension_values: { input: 0.7, output: 0.45 },
    })
  )

  // 改逐维倍率后旧 preview 必须立即失效，不能让运营按旧结果 Apply。
  expect(await screen.findByTestId('batch-pricing-preview')).toBeVisible()
  await user.clear(outputRatio)
  await user.type(outputRatio, '0.55')
  await waitFor(() =>
    expect(screen.queryByTestId('batch-pricing-preview')).toBeNull()
  )
})

test('editing a control auto-saves the rule without pressing Apply', async () => {
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: { id: 7, saved: true } },
  })
  const user = userEvent.setup()
  renderPanel()

  // Wait for hydration so the auto-save effect knows the current signature.
  const valueInput = await screen.findByLabelText('Value')
  await waitFor(() => expect(valueInput).toHaveValue('0.42'))
  put.mockClear()

  await user.clear(valueInput)
  await user.type(valueInput, '0.9')

  // No Apply click: the debounced auto-save must still persist the edit.
  await waitFor(
    () =>
      expect(put).toHaveBeenCalledWith(
        '/api/channel-setting/7/model_pricing/batch_config',
        expect.objectContaining({ value: '0.9' }),
        expect.anything()
      ),
    { timeout: 3000 }
  )
})

test('closing the drawer before the debounce still flushes the edited rule', async () => {
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: { id: 7, saved: true } },
  })
  const user = userEvent.setup()
  const view = renderPanel()

  const valueInput = await screen.findByLabelText('Value')
  await waitFor(() => expect(valueInput).toHaveValue('0.42'))
  put.mockClear()

  await user.clear(valueInput)
  await user.type(valueInput, '0.77')
  // The operator closes the drawer immediately; the 600ms timer is cancelled
  // by unmount, so the unmount cleanup must flush the pending value.
  view.unmount()

  await waitFor(() =>
    expect(put).toHaveBeenCalledWith(
      '/api/channel-setting/7/model_pricing/batch_config',
      expect.objectContaining({ value: '0.77' }),
      expect.anything()
    )
  )
})

test('applying a rule persists it so the next open can restore it', async () => {
  const post = vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        dry_run: false,
        updated: 1,
        items: [],
        skipped: [],
        basis: 'official',
        mode: 'multiply',
        value: 0.42,
      },
    },
  })
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: { id: 7, saved: true } },
  })
  renderPanel()

  const apply = await screen.findByRole('button', { name: 'Apply' })
  await waitFor(() => expect(apply).toBeEnabled())
  await apply.click()

  await waitFor(() =>
    expect(put).toHaveBeenCalledWith(
      '/api/channel-setting/7/model_pricing/batch_config',
      expect.objectContaining({ value: '0.42', scope: 'models' }),
      expect.anything()
    )
  )
  expect(post).toHaveBeenCalledWith(
    '/api/channel-setting/7/model_pricing/batch',
    expect.objectContaining({ value: 0.42 })
  )
})

test('编辑规则后向父级上报快照，供主保存兜底落库', async () => {
  const onConfigSnapshot = vi.fn()
  const user = userEvent.setup()
  renderPanel(undefined, onConfigSnapshot)

  const valueInput = await screen.findByLabelText('Value')
  await waitFor(() => expect(valueInput).toHaveValue('0.42'))
  onConfigSnapshot.mockClear()

  await user.clear(valueInput)
  await user.type(valueInput, '0.8')

  // 父级必须拿到包含新值的完整规则快照，才能在主保存时原子落库，
  // 避免"改完立刻保存 → 防抖未触发 → 重开显示默认值"。
  await waitFor(() =>
    expect(onConfigSnapshot).toHaveBeenCalledWith(
      expect.objectContaining({
        value: '0.8',
        basis: 'official',
        mode: 'multiply',
      })
    )
  )
})

test('applying 0.3 and reopening the drawer shows 0.3 instead of cached 0.6', async () => {
  storedConfig = { ...storedConfig, value: '0.6' }
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        dry_run: false,
        updated: 1,
        items: [],
        skipped: [],
        basis: 'official',
        mode: 'multiply',
        value: 0.3,
      },
    },
  })
  const user = userEvent.setup()
  const first = renderPanel(client)

  const valueInput = await screen.findByLabelText('Value')
  await waitFor(() => expect(valueInput).toHaveValue('0.6'))
  await user.clear(valueInput)
  await user.type(valueInput, '0.3')
  const apply = screen.getByRole('button', { name: 'Apply' })
  await waitFor(() => expect(apply).toBeEnabled())
  await user.click(apply)

  await waitFor(() => expect(storedConfig.value).toBe('0.3'))
  first.unmount()

  renderPanel(client)
  const reopenedValue = await screen.findByLabelText('Value')
  await waitFor(() => expect(reopenedValue).toHaveValue('0.3'))
})

test('服务端配置晚于用户编辑返回时，basis/mode/value 均不被 hydration 覆盖', async () => {
  let release: () => void = () => {}
  const gate = new Promise<void>((resolve) => {
    release = resolve
  })
  const base = (
    api.get as unknown as {
      getMockImplementation(): (
        url: string,
        ...a: unknown[]
      ) => Promise<unknown>
    }
  ).getMockImplementation()
  vi.spyOn(api, 'get').mockImplementation(
    async (url: string, ...args: unknown[]) => {
      if (url.endsWith('/model_pricing/batch_config')) await gate
      return base(url, ...args)
    }
  )
  const user = userEvent.setup({ delay: null })
  renderPanel()

  const basis = screen.getByLabelText('Price basis')
  await user.click(basis)
  await user.click(
    await screen.findByRole('option', { name: 'Channel sale price' })
  )
  const mode = screen.getByLabelText('Pricing rule')
  await user.click(mode)
  await user.click(await screen.findByRole('option', { name: 'Discount' }))
  const valueInput = screen.getByLabelText('Value') as HTMLInputElement
  await user.clear(valueInput)
  await user.type(valueInput, '0.3')

  release()
  await waitFor(() =>
    expect(screen.getByLabelText('Price basis')).toHaveTextContent(
      'Channel sale price'
    )
  )
  expect(screen.getByLabelText('Pricing rule')).toHaveTextContent('Discount')
  expect(screen.getByLabelText('Value')).toHaveValue('0.3')
})

test('选择渠道价/折扣并输入 0.3 后 Apply，重开时三项均回显用户值', async () => {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        dry_run: false,
        updated: 1,
        items: [],
        skipped: [],
        basis: 'channel',
        mode: 'discount',
        value: 0.3,
      },
    },
  })
  const user = userEvent.setup({ delay: null })
  const first = renderPanel(client)
  await screen.findByLabelText('Value')

  const basis = screen.getByLabelText('Price basis')
  await user.click(basis)
  await user.click(
    await screen.findByRole('option', { name: 'Channel sale price' })
  )
  const mode = screen.getByLabelText('Pricing rule')
  await user.click(mode)
  await user.click(await screen.findByRole('option', { name: 'Discount' }))
  const valueInput = screen.getByLabelText('Value') as HTMLInputElement
  await user.clear(valueInput)
  await user.type(valueInput, '0.3')

  const apply = screen.getByRole('button', { name: 'Apply' })
  await waitFor(() => expect(apply).toBeEnabled())
  await user.click(apply)
  await waitFor(() => expect(storedConfig.value).toBe('0.3'))
  expect(storedConfig.basis).toBe('channel')
  expect(storedConfig.mode).toBe('discount')

  first.unmount()
  renderPanel(client)
  await waitFor(() =>
    expect(screen.getByLabelText('Price basis')).toHaveTextContent(
      'Channel sale price'
    )
  )
  expect(screen.getByLabelText('Pricing rule')).toHaveTextContent('Discount')
  expect(screen.getByLabelText('Value')).toHaveValue('0.3')
})

test('切换基准价时同步基准类型并落库，重开时回显', async () => {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        dry_run: false,
        updated: 1,
        items: [],
        skipped: [],
        basis: 'channel',
        mode: 'multiply',
        value: 0.42,
      },
    },
  })
  const user = userEvent.setup({ delay: null })
  const first = renderPanel(client)
  await screen.findByLabelText('Base price kind')
  expect(screen.getByLabelText('Base price kind')).toHaveTextContent(
    'Vendor official price'
  )

  // basis 切到渠道价时，基准类型必须同步为上游报价，而不是继续声明官方价。
  await user.click(screen.getByLabelText('Price basis'))
  await user.click(
    await screen.findByRole('option', { name: 'Channel sale price' })
  )
  await waitFor(() => expect(storedConfig.basis).toBe('channel'))
  await waitFor(() =>
    expect(storedConfig.base_price_kind).toBe('UPSTREAM_QUOTE')
  )
  expect(screen.getByLabelText('Base price kind')).toHaveTextContent(
    'Channel sale price'
  )

  // 运营可显式改成采购成本；该声明必须被保存并在重开后回显。
  await user.click(screen.getByLabelText('Base price kind'))
  await user.click(
    await screen.findByRole('option', { name: 'Uter purchase price' })
  )
  await waitFor(() =>
    expect(storedConfig.base_price_kind).toBe('PURCHASE_COST')
  )

  first.unmount()
  renderPanel(client)
  await waitFor(() =>
    expect(screen.getByLabelText('Base price kind')).toHaveTextContent(
      'Uter purchase price'
    )
  )
})

test('legacy config without base_price_kind stays unspecified and is not auto-saved', async () => {
  storedConfig = {
    ...savedConfig,
    base_price_kind: undefined as unknown as string,
  }
  renderPanel()
  await screen.findByLabelText('Base price kind')
  await waitFor(() =>
    expect(screen.getByLabelText('Base price kind')).toHaveTextContent(
      'Unspecified - choose a base'
    )
  )
  expect(api.put).not.toHaveBeenCalled()
})

test('editing a rule invalidates any staged Apply so save cannot execute a stale rule', async () => {
  const onRuleInvalidated = vi.fn()
  renderPanel(undefined, undefined, onRuleInvalidated)

  const valueInput = await screen.findByLabelText('Value')
  await waitFor(() => expect(valueInput).toHaveValue('0.42'))
  // 初始配置加载不算用户变更；清掉挂载期的调用，只断言之后的编辑。
  onRuleInvalidated.mockClear()

  await userEvent.clear(valueInput)
  await userEvent.type(valueInput, '0.55')

  await waitFor(() => expect(onRuleInvalidated).toHaveBeenCalled())
})

test('中文界面基准价格类型下拉与两字段分工文案均显示真实译文', async () => {
  await i18next.changeLanguage('zh')
  try {
    const user = userEvent.setup()
    renderPanel()
    // 分工文案：价格基准=选执行来源，基准价格类型=fail-closed 安全确认。
    expect(
      screen.getByText(/选择实际用于计算优特销售价的价格来源/)
    ).toBeVisible()
    expect(screen.getByText(/仅作安全确认，不参与计算/)).toBeVisible()
    await screen.findByLabelText('基准价格类型')
    await user.click(screen.getByLabelText('基准价格类型'))
    for (const name of [
      '未指定 - 请选择基准',
      '官网官方价',
      '优特官方价',
      '渠道销售价',
      '优特采购价',
      '手工基准价',
    ]) {
      expect(
        await screen.findByRole('option', { name }),
        `${name} 未显示`
      ).toBeVisible()
    }
  } finally {
    await i18next.changeLanguage('en')
  }
})

test('选择折扣加点规则时基准与基准类型联动到渠道价，避免后端 fail-closed 全量跳过', async () => {
  const user = userEvent.setup({ delay: null })
  renderPanel()
  await screen.findByLabelText('Pricing rule')
  expect(storedConfig.basis).toBe('official')
  expect(storedConfig.base_price_kind).toBe('OFFICIAL_PRICE')

  await user.click(screen.getByLabelText('Pricing rule'))
  await user.click(await screen.findByRole('option', { name: 'Discount plus' }))

  // 折扣加点 = 渠道价 + 官方价 × value，后端强制 ruleBasis=channel。
  // 基准必须联动到 channel / UPSTREAM_QUOTE，否则声明与规则基准冲突被拒。
  await waitFor(() => expect(storedConfig.basis).toBe('channel'))
  await waitFor(() =>
    expect(storedConfig.base_price_kind).toBe('UPSTREAM_QUOTE')
  )
  expect(screen.getByLabelText('Pricing rule')).toHaveTextContent(
    'Discount plus'
  )
})

test('selecting Uter official price keeps basis=uter_official and is not degraded to official', async () => {
  // 根因回归：normalizeConfig 曾把 uter_official / channel_original 静默降级为
  // official，导致界面选「优特官方价」时落库 basis=official 而
  // base_price_kind=UTER_OFFICIAL_PRICE。后端按官网官方价取基准失败，全部模型
  // RULE_BASE_PRICE_MISSING 被跳过、销售价算不出来。本用例锁住 basis 原样保留。
  renderPanel()
  await screen.findByLabelText('Base price kind')
  const user = userEvent.setup({ delay: null })

  await user.click(screen.getByLabelText('Price basis'))
  await user.click(
    await screen.findByRole('option', { name: 'Uter official price' })
  )

  await waitFor(() => expect(storedConfig.basis).toBe('uter_official'))
  await waitFor(() =>
    expect(storedConfig.base_price_kind).toBe('UTER_OFFICIAL_PRICE')
  )
  expect(screen.getByLabelText('Price basis')).toHaveTextContent(
    'Uter official price'
  )
})

test('reopening a saved uter_official config restores Uter official price without degradation', async () => {
  // 回显路径同样不能被降级：saved config basis=uter_official 重开后必须显示
  // 「优特官方价」，否则运营看到的是官网官方价、再次保存会写错基准。
  storedConfig = {
    ...savedConfig,
    basis: 'uter_official',
    base_price_kind: 'UTER_OFFICIAL_PRICE',
  }
  renderPanel()
  await screen.findByLabelText('Base price kind')
  await waitFor(() =>
    expect(screen.getByLabelText('Price basis')).toHaveTextContent(
      'Uter official price'
    )
  )
  expect(screen.getByLabelText('Base price kind')).toHaveTextContent(
    'Uter official price'
  )
})
