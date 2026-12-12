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
import userEvent from '@testing-library/user-event'
import i18next from 'i18next'
import { beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import type { ChannelPricingSyncSummary } from '../../api'
import {
  CHANNEL_TYPE_ALI,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
} from '../../constants'
import { ChannelPricingScheduleSection } from '../channel-pricing-schedule-section'

beforeEach(() => {
  vi.restoreAllMocks()
})

test('enabling a never-saved schedule submits valid defaults instead of empty basis/mode', async () => {
  // Mirrors the Go zero-value JSON for a channel with no persisted schedule.
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        channel_id: 7,
        enabled: false,
        schedule: {
          enabled: false,
          basis: '',
          mode: '',
          value: 0,
          apply_on_sync: false,
          interval_minutes: 0,
          review_mode: '',
          threshold_percent: 0,
          model_sync_interval_minutes: 0,
          official_sync_interval_minutes: 0,
          channel_sync_interval_minutes: 0,
        },
      },
    },
  })
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: {} },
  })

  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const user = userEvent.setup()
  render(
    <QueryClientProvider client={client}>
      <ChannelPricingScheduleSection channelId={7} />
    </QueryClientProvider>
  )

  // The default interval proves the zero-value response was treated as unset.
  await waitFor(() =>
    expect(
      screen.getByLabelText('Official price interval (minutes)')
    ).toHaveValue('10')
  )
  expect(screen.getByLabelText('Channel price interval (minutes)')).toHaveValue(
    '10'
  )

  await user.click(screen.getByRole('switch'))
  await user.click(screen.getByRole('button', { name: 'Save schedule' }))

  await waitFor(() => expect(put).toHaveBeenCalledTimes(1))
  const [, body] = put.mock.calls[0] as [string, Record<string, unknown>]
  expect(body.enabled).toBe(true)
  expect(body.basis).toBe('official')
  expect(body.mode).toBe('multiply')
  expect(body.value).toBe(0.6)
})

test('model count defaults to the manual selection boundary', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        channel_id: 7,
        enabled: false,
        schedule: {
          enabled: false,
          basis: '',
          mode: '',
          value: 0,
          apply_on_sync: false,
          interval_minutes: 0,
          review_mode: '',
          threshold_percent: 0,
          model_sync_interval_minutes: 0,
          official_sync_interval_minutes: 0,
          channel_sync_interval_minutes: 0,
          model_list_mode: '',
        },
      },
    },
  })
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: {} },
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const user = userEvent.setup()
  render(
    <QueryClientProvider client={client}>
      <ChannelPricingScheduleSection channelId={7} />
    </QueryClientProvider>
  )

  expect(
    screen.getByRole('combobox', { name: 'Sync strategy' })
  ).toHaveTextContent('Keep manually selected models')

  await user.click(screen.getByRole('button', { name: 'Save schedule' }))
  await waitFor(() => expect(put).toHaveBeenCalledTimes(1))
  const [, body] = put.mock.calls[0] as [string, Record<string, unknown>]
  expect(body.model_list_mode).toBe('manual')
})

test('model sync renders a localized label instead of the raw enum value', async () => {
  i18next.addResourceBundle(
    'zh',
    'translation',
    {
      'Sync strategy': '同步策略',
      'Keep manually selected models': '跟手动选择保持一致',
      'Keep in sync with upstream': '跟上游渠道保持一致',
    },
    true,
    true
  )
  await i18next.changeLanguage('zh')
  try {
    vi.spyOn(api, 'get').mockResolvedValue({
      data: {
        success: true,
        data: {
          channel_id: 7,
          enabled: false,
          schedule: {
            enabled: false,
            basis: '',
            mode: '',
            value: 0,
            apply_on_sync: false,
            interval_minutes: 0,
            review_mode: '',
            threshold_percent: 0,
            model_sync_interval_minutes: 0,
            official_sync_interval_minutes: 0,
            channel_sync_interval_minutes: 0,
            model_list_mode: '',
          },
        },
      },
    })
    const client = new QueryClient({
      defaultOptions: {
        queries: { retry: false },
        mutations: { retry: false },
      },
    })
    render(
      <QueryClientProvider client={client}>
        <ChannelPricingScheduleSection channelId={7} />
      </QueryClientProvider>
    )

    const combobox = await screen.findByRole('combobox', {
      name: '同步策略',
    })
    expect(combobox).toHaveTextContent('跟手动选择保持一致')
    expect(combobox).not.toHaveTextContent('manual')
  } finally {
    await i18next.changeLanguage('en')
  }
})

test('model sync can opt in to mirroring the upstream model list', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        channel_id: 7,
        enabled: true,
        schedule: {
          enabled: true,
          basis: 'official',
          mode: 'multiply',
          value: 0.6,
          apply_on_sync: true,
          interval_minutes: 5,
          review_mode: 'auto',
          threshold_percent: 20,
          model_sync_interval_minutes: 360,
          official_sync_interval_minutes: 10,
          channel_sync_interval_minutes: 10,
          model_list_mode: 'manual',
        },
      },
    },
  })
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: {} },
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const user = userEvent.setup()
  render(
    <QueryClientProvider client={client}>
      <ChannelPricingScheduleSection channelId={7} />
    </QueryClientProvider>
  )

  await user.click(screen.getByRole('combobox', { name: 'Sync strategy' }))
  await user.click(
    screen.getByRole('option', { name: 'Keep in sync with upstream' })
  )
  await user.click(screen.getByRole('button', { name: 'Save schedule' }))

  await waitFor(() => expect(put).toHaveBeenCalledTimes(1))
  const [, body] = put.mock.calls[0] as [string, Record<string, unknown>]
  expect(body.model_list_mode).toBe('upstream')
})

test('update now runs one immediate update for the selected channel', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        channel_id: 7,
        enabled: true,
        schedule: {
          enabled: true,
          basis: 'official',
          mode: 'multiply',
          value: 0.6,
          apply_on_sync: true,
          interval_minutes: 5,
          review_mode: 'auto',
          threshold_percent: 20,
          model_sync_interval_minutes: 360,
          official_sync_interval_minutes: 10,
          channel_sync_interval_minutes: 10,
        },
      },
    },
  })
  let finishRequest: ((value: unknown) => void) | undefined
  const post = vi.spyOn(api, 'post').mockImplementation(
    () =>
      new Promise((resolve) => {
        finishRequest = resolve
      })
  )

  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const user = userEvent.setup()
  render(
    <QueryClientProvider client={client}>
      <ChannelPricingScheduleSection channelId={7} />
    </QueryClientProvider>
  )

  await user.click(await screen.findByRole('button', { name: 'Update now' }))
  expect(post).toHaveBeenCalledWith(
    '/api/channel-setting/7/model_pricing/schedule/run'
  )
  expect(
    await screen.findByRole('button', { name: 'Updating...' })
  ).toBeDisabled()

  finishRequest?.({ data: { success: true, data: { channel_id: 7 } } })
  await waitFor(() =>
    expect(
      screen.queryByRole('button', { name: 'Updating...' })
    ).not.toBeInTheDocument()
  )
})

test('update now is disabled until a channel is selected', () => {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ChannelPricingScheduleSection channelId={null} />
    </QueryClientProvider>
  )
  expect(screen.getByRole('button', { name: 'Update now' })).toBeDisabled()
})

test('deferred cadence in the edit wizard still allows updating a saved channel', async () => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: {
        channel_id: 7,
        enabled: true,
        schedule: {
          enabled: true,
          basis: 'channel',
          mode: 'discount_plus',
          value: 0.1,
          apply_on_sync: true,
          interval_minutes: 0,
          review_mode: 'partial',
          threshold_percent: 0,
          model_sync_interval_minutes: 360,
          official_sync_interval_minutes: 10,
          channel_sync_interval_minutes: 10,
        },
      },
    },
  } as never)
  const post = vi.spyOn(api, 'post').mockResolvedValue({
    data: { success: true, data: { channel_id: 7, written: 85 } },
  } as never)
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const user = userEvent.setup()
  render(
    <QueryClientProvider client={client}>
      <ChannelPricingScheduleSection channelId={7} deferSave />
    </QueryClientProvider>
  )
  const button = await screen.findByRole('button', { name: 'Update now' })
  expect(button).toBeEnabled()
  await user.click(button)
  expect(post).toHaveBeenCalledWith(
    '/api/channel-setting/7/model_pricing/schedule/run'
  )
})

// A never-configured schedule falls back to the product defaults, which are
// channel-type aware: Uter-owned relays mirror upstream models, everyone else
// (including Alibaba Bailian) keeps the manual boundary. Both price cadences
// default to 10 minutes for every channel type.
test.each([
  {
    name: 'Uter-API mirrors upstream models',
    type: CHANNEL_TYPE_UTER_API,
    expected: 'Keep in sync with upstream',
    savedMode: 'upstream',
  },
  {
    name: 'Uter-Router mirrors upstream models',
    type: CHANNEL_TYPE_UTER_ROUTE,
    expected: 'Keep in sync with upstream',
    savedMode: 'upstream',
  },
  {
    name: 'Alibaba Bailian keeps manual selection',
    type: CHANNEL_TYPE_ALI,
    expected: 'Keep manually selected models',
    savedMode: 'manual',
  },
  {
    name: 'an ordinary provider keeps manual selection',
    type: 1,
    expected: 'Keep manually selected models',
    savedMode: 'manual',
  },
])(
  'default schedule for $name uses $savedMode and 10-minute price cadences',
  async ({ type, expected, savedMode }) => {
    vi.spyOn(api, 'get').mockResolvedValue({
      data: {
        success: true,
        data: {
          channel_id: 7,
          enabled: false,
          schedule: {
            enabled: false,
            basis: '',
            mode: '',
            value: 0,
            apply_on_sync: false,
            interval_minutes: 0,
            review_mode: '',
            threshold_percent: 0,
            model_sync_interval_minutes: 0,
            official_sync_interval_minutes: 0,
            channel_sync_interval_minutes: 0,
            model_list_mode: '',
          },
        },
      },
    })
    const put = vi.spyOn(api, 'put').mockResolvedValue({
      data: { success: true, data: {} },
    })
    const client = new QueryClient({
      defaultOptions: {
        queries: { retry: false },
        mutations: { retry: false },
      },
    })
    const user = userEvent.setup()
    render(
      <QueryClientProvider client={client}>
        <ChannelPricingScheduleSection channelId={7} channelType={type} />
      </QueryClientProvider>
    )

    expect(
      screen.getByRole('combobox', { name: 'Sync strategy' })
    ).toHaveTextContent(expected)
    expect(
      screen.getByLabelText('Official price interval (minutes)')
    ).toHaveValue('10')
    expect(
      screen.getByLabelText('Channel price interval (minutes)')
    ).toHaveValue('10')

    await user.click(screen.getByRole('button', { name: 'Save schedule' }))
    await waitFor(() => expect(put).toHaveBeenCalledTimes(1))
    const [, body] = put.mock.calls[0] as [string, Record<string, unknown>]
    expect(body.model_list_mode).toBe(savedMode)
    expect(body.official_sync_interval_minutes).toBe(10)
    expect(body.channel_sync_interval_minutes).toBe(10)
  }
)

function savedScheduleResponse() {
  return {
    data: {
      success: true,
      data: {
        channel_id: 7,
        enabled: true,
        schedule: {
          enabled: true,
          basis: 'official',
          mode: 'multiply',
          value: 0.6,
          apply_on_sync: false,
          interval_minutes: 5,
          review_mode: 'auto',
          threshold_percent: 20,
          model_sync_interval_minutes: 360,
          official_sync_interval_minutes: 11,
          channel_sync_interval_minutes: 12,
          model_list_mode: 'manual',
        },
      },
    },
  }
}

async function renderSavedSchedule() {
  vi.spyOn(api, 'get').mockResolvedValue(savedScheduleResponse())
  const put = vi.spyOn(api, 'put').mockResolvedValue({
    data: { success: true, data: {} },
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const user = userEvent.setup()
  render(
    <QueryClientProvider client={client}>
      <ChannelPricingScheduleSection channelId={7} />
    </QueryClientProvider>
  )
  await waitFor(() =>
    expect(
      screen.getByLabelText('Official price interval (minutes)')
    ).toHaveValue('11')
  )
  return { user, put }
}

// 输入空间矩阵：来源（逐字符/一次性粘贴/清空重填）、值形态（正常、空格、空串、
// 负数、小数、科学计数法、分隔符、边界值）都必须精确影响保存按钮和 payload。
test.each([
  {
    name: '逐字符输入正常值',
    value: '15',
    source: 'type',
    valid: true,
    expected: 15,
  },
  {
    name: '一次性粘贴带空格',
    value: ' 20 ',
    source: 'paste',
    valid: true,
    expected: 20,
  },
  {
    name: '清空后重填',
    value: '30',
    source: 'clear-refill',
    valid: true,
    expected: 30,
  },
  { name: '空串', value: '', source: 'paste', valid: false },
  { name: '纯空格', value: '   ', source: 'paste', valid: false },
  { name: '负数', value: '-1', source: 'type', valid: false },
  { name: '小数', value: '1.5', source: 'paste', valid: false },
  { name: '科学计数法', value: '1e3', source: 'paste', valid: false },
  { name: '加号前缀', value: '+5', source: 'paste', valid: false },
  { name: '超过一年', value: '525601', source: 'paste', valid: false },
  {
    name: '一年边界',
    value: '525600',
    source: 'paste',
    valid: true,
    expected: 525600,
  },
  { name: '非数字', value: 'abc', source: 'paste', valid: false },
])(
  '官方价同步间隔 $name -> $value',
  async ({ value, source, valid, expected }) => {
    const { user, put } = await renderSavedSchedule()
    const input = screen.getByLabelText('Official price interval (minutes)')
    if (source === 'type') {
      await user.clear(input)
      await user.type(input, value)
    } else if (source === 'clear-refill') {
      await user.clear(input)
      await user.paste(value)
    } else {
      fireEvent.change(input, { target: { value } })
    }

    const save = screen.getByRole('button', { name: 'Save schedule' })
    if (!valid) {
      expect(save).toBeDisabled()
      expect(put).not.toHaveBeenCalled()
      // 置灰必须有解释文案，否则操作员不知道为何无法保存。
      // jsdom 不会因点击 summary 打开 details，需显式展开再断言可见性。
      const advanced = screen
        .getByText('Advanced options')
        .closest('details') as HTMLDetailsElement
      advanced.open = true
      expect(
        screen.getByText(
          'Enter a whole number between 0 and 525600 (one year).'
        )
      ).toBeVisible()
      return
    }

    expect(save).toBeEnabled()
    await user.click(save)
    await waitFor(() => expect(put).toHaveBeenCalledTimes(1))
    const [, body] = put.mock.calls[0] as [string, Record<string, unknown>]
    expect(body.official_sync_interval_minutes).toBe(expected)
    expect(body.channel_sync_interval_minutes).toBe(12)
  }
)

test('字段联动与开关切换不得清空或覆盖已编辑的同步间隔', async () => {
  const { user, put } = await renderSavedSchedule()
  const official = screen.getByLabelText('Official price interval (minutes)')
  const channel = screen.getByLabelText('Channel price interval (minutes)')
  fireEvent.change(official, { target: { value: '30' } })
  fireEvent.change(channel, { target: { value: '45' } })

  await user.click(screen.getByRole('combobox', { name: 'Sync strategy' }))
  await user.click(
    screen.getByRole('option', { name: 'Keep in sync with upstream' })
  )
  await user.click(screen.getByRole('switch'))

  expect(official).toHaveValue('30')
  expect(channel).toHaveValue('45')
  await user.click(screen.getByRole('button', { name: 'Save schedule' }))
  await waitFor(() => expect(put).toHaveBeenCalledTimes(1))
  const [, body] = put.mock.calls[0] as [string, Record<string, unknown>]
  expect(body.enabled).toBe(false)
  expect(body.model_list_mode).toBe('upstream')
  expect(body.official_sync_interval_minutes).toBe(30)
  expect(body.channel_sync_interval_minutes).toBe(45)
})

test('保存失败后保留输入值，重试仍提交同一份 payload', async () => {
  const { user, put } = await renderSavedSchedule()
  put.mockRejectedValueOnce(new Error('boom'))
  const official = screen.getByLabelText('Official price interval (minutes)')
  fireEvent.change(official, { target: { value: '15' } })

  await user.click(screen.getByRole('button', { name: 'Save schedule' }))
  await waitFor(() => expect(put).toHaveBeenCalledTimes(1))
  await waitFor(() =>
    expect(screen.getByRole('button', { name: 'Save schedule' })).toBeEnabled()
  )
  expect(official).toHaveValue('15')

  await user.click(screen.getByRole('button', { name: 'Save schedule' }))
  await waitFor(() => expect(put).toHaveBeenCalledTimes(2))
  for (const call of put.mock.calls) {
    const [, body] = call as [string, Record<string, unknown>]
    expect(body.official_sync_interval_minutes).toBe(15)
    expect(body.channel_sync_interval_minutes).toBe(12)
  }
})

test('模型同步在服务端查询晚于用户选择返回时保留用户选择', async () => {
  let release: () => void = () => {}
  const gate = new Promise<void>((resolve) => {
    release = resolve
  })
  const schedulePayload = {
    channel_id: 7,
    enabled: true,
    schedule: {
      enabled: true,
      basis: 'official',
      mode: 'multiply',
      value: 0.6,
      apply_on_sync: false,
      interval_minutes: 5,
      review_mode: 'auto',
      threshold_percent: 20,
      model_sync_interval_minutes: 10,
      official_sync_interval_minutes: 10,
      channel_sync_interval_minutes: 10,
      model_list_mode: 'upstream',
    },
  }
  vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (String(url).endsWith('/model_pricing/schedule')) {
      await gate
      return { data: { success: true, data: schedulePayload } }
    }
    return {
      data: { success: true, data: { channel_id: 7, price_changes: [] } },
    }
  })
  const user = userEvent.setup({ delay: null })
  render(
    <QueryClientProvider
      client={
        new QueryClient({
          defaultOptions: {
            queries: { retry: false },
            mutations: { retry: false },
          },
        })
      }
    >
      <ChannelPricingScheduleSection channelId={7} channelType={1001} />
    </QueryClientProvider>
  )

  const combo = screen.getByRole('combobox', { name: 'Sync strategy' })
  expect(combo).toHaveTextContent('Keep in sync with upstream')
  // 策略选择位于启用开关的 fieldset 内；服务端响应尚未返回时先启用，
  // 才能在查询落地前完成用户选择，复现“晚到响应不得覆盖用户选择”的竞态。
  await user.click(screen.getByRole('switch'))
  await waitFor(() => expect(combo).not.toBeDisabled())
  await user.click(combo)
  await user.click(
    await screen.findByRole('option', { name: 'Keep manually selected models' })
  )
  expect(combo).toHaveTextContent('Keep manually selected models')

  release()
  await waitFor(() =>
    expect(combo).toHaveTextContent('Keep manually selected models')
  )
})

function mockSyncSummary(
  priceChanges: ChannelPricingSyncSummary['price_changes']
) {
  vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (String(url).endsWith('/model_pricing/schedule')) {
      return savedScheduleResponse()
    }
    return {
      data: {
        success: true,
        data: {
          channel_id: 7,
          last_sync_at: 1760000000,
          pricing_version: 'v1',
          model_added: [],
          model_removed: [],
          price_changes: priceChanges,
        },
      },
    }
  })
}

type PriceChangeCase = {
  name: string
  priceChanges: ChannelPricingSyncSummary['price_changes']
  expectedVisible?: string[]
  expectedHidden?: string[]
}

// 价格变化区域是用户在定时任务面板里判断「这次同步到底改了什么」的依据。
// 历史表会保留旧价等于新价的写入记录，UI 必须只呈现真实数值变化。
test.each<PriceChangeCase>([
  {
    name: '无记录时显示价格变化：无',
    priceChanges: [],
  },
  {
    name: '全部旧价等于新价时显示价格变化：无',
    priceChanges: [
      {
        model_name: 'claude-haiku-4-5',
        old_input_usd: 0.3,
        new_input_usd: 0.3,
        old_output_usd: 1.5,
        new_output_usd: 1.5,
        changed_at: 1,
      },
      {
        model_name: 'claude-opus-4-5',
        old_input_usd: 1.5,
        new_input_usd: 1.5,
        changed_at: 2,
      },
    ],
    expectedHidden: ['claude-haiku-4-5', 'claude-opus-4-5'],
  },
  {
    name: '输入价变化时只显示变化模型',
    priceChanges: [
      {
        model_name: 'unchanged-model',
        old_input_usd: 0.3,
        new_input_usd: 0.3,
        changed_at: 1,
      },
      {
        model_name: 'changed-input-model',
        old_input_usd: 1,
        new_input_usd: 2,
        changed_at: 2,
      },
    ],
    expectedVisible: ['changed-input-model'],
    expectedHidden: ['unchanged-model'],
  },
  {
    name: '输出价变化时也视为价格变化',
    priceChanges: [
      {
        model_name: 'unchanged-model',
        old_input_usd: 0.1,
        new_input_usd: 0.1,
        old_output_usd: 0.2,
        new_output_usd: 0.2,
        changed_at: 1,
      },
      {
        model_name: 'changed-output-model',
        old_input_usd: 0.1,
        new_input_usd: 0.1,
        old_output_usd: 0.2,
        new_output_usd: 0.3,
        changed_at: 2,
      },
    ],
    expectedVisible: ['changed-output-model'],
    expectedHidden: ['unchanged-model'],
  },
  {
    name: '缺失值到真实值的变化视为价格变化',
    priceChanges: [
      {
        model_name: 'newly-priced-model',
        new_input_usd: 0.5,
        changed_at: 1,
      },
      {
        model_name: 'no-value-history-row',
        changed_at: 2,
      },
    ],
    expectedVisible: ['newly-priced-model'],
    expectedHidden: ['no-value-history-row'],
  },
])(
  '价格变化展示矩阵：$name',
  async ({ priceChanges, expectedVisible, expectedHidden }) => {
    i18next.addResourceBundle(
      'zh',
      'translation',
      {
        'Price changes: none': '价格变化：无',
      },
      true,
      true
    )
    await i18next.changeLanguage('zh')
    try {
      mockSyncSummary(priceChanges)
      render(
        <QueryClientProvider client={new QueryClient()}>
          <ChannelPricingScheduleSection channelId={7} />
        </QueryClientProvider>
      )

      if (expectedVisible?.length) {
        for (const modelName of expectedVisible) {
          expect(await screen.findByText(new RegExp(modelName))).toBeVisible()
        }
        expect(screen.queryByText('价格变化：无')).not.toBeInTheDocument()
      } else {
        expect(await screen.findByText('价格变化：无')).toBeVisible()
      }
      for (const modelName of expectedHidden ?? []) {
        expect(
          screen.queryByText(new RegExp(modelName))
        ).not.toBeInTheDocument()
      }
    } finally {
      await i18next.changeLanguage('en')
    }
  }
)

// 操作按钮必须独占网格整行，渲染在两个间隔输入框下方。
// 之前按钮用 sm:col-span-2，在 xl 四列布局下只占两列，被自动排到
// 输入框右侧，与「配置项下方的操作区」预期不符（2026-12-07 用户反馈）。
test('操作按钮独占整行并位于两个间隔输入框下方，而不是排在右侧', async () => {
  mockSyncSummary([])
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ChannelPricingScheduleSection channelId={7} />
    </QueryClientProvider>
  )

  const updateNow = await screen.findByRole('button', { name: /Update now/i })
  const actionRow = updateNow.parentElement
  expect(actionRow).not.toBeNull()

  // 按钮行是区块内的独立块级行，不再放进间隔输入框所在的网格。
  expect(actionRow?.className).toContain('flex flex-wrap')
  expect(actionRow?.parentElement?.tagName).toBe('SECTION')

  const officialInput = screen.getByLabelText(
    'Official price interval (minutes)'
  )
  const channelInput = screen.getByLabelText('Channel price interval (minutes)')
  // 按钮行不能是输入框所在行的容器，否则仍会并排显示。
  expect(actionRow).not.toBe(officialInput.parentElement)
  expect(actionRow).not.toBe(channelInput.parentElement)
  expect(actionRow?.contains(officialInput)).toBe(false)
  expect(actionRow?.contains(channelInput)).toBe(false)

  // DOM 顺序：包含两个间隔输入框的 fieldset 之后才是按钮行。
  const intervalFieldset = actionRow?.previousElementSibling
  expect(intervalFieldset?.tagName).toBe('FIELDSET')
  expect(intervalFieldset?.contains(officialInput)).toBe(true)
  expect(intervalFieldset?.contains(channelInput)).toBe(true)
})

// 自动更新会重写售价，定价页的卡片与折扣角标都来自 ['pricing'] 查询。
// 点完「立即更新」若不刷新它，运营回到定价页看到的仍是旧价格与旧角标。
// 节奏查询瞬时失败（后端重启、连接被拒）时，组件会回落到默认值。若不显式
// 告警，操作员在默认值上点保存就会把线上节奏覆盖出厂值——失败必须可见可重试。
test('节奏加载失败时显示可重试告警，且同步摘要失败独立提示', async () => {
  vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (String(url).endsWith('/model_pricing/schedule')) {
      throw new Error('connection refused')
    }
    return {
      data: { success: true, data: { channel_id: 7, price_changes: [] } },
    }
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <ChannelPricingScheduleSection channelId={7} />
    </QueryClientProvider>
  )

  const banner = await screen.findByText(
    'Could not load the saved update cadence. The form below shows defaults; saving now would overwrite them.'
  )
  expect(banner).toBeVisible()
  const retry = screen.getAllByRole('button', { name: 'Retry' })[0]
  const getSpy = vi.spyOn(api, 'get')
  await userEvent.click(retry)
  await waitFor(() => expect(getSpy).toHaveBeenCalled())
  expect(
    screen.queryByText(
      'Could not load the sync summary. The panel below may be empty.'
    )
  ).not.toBeInTheDocument()
})

test('同步摘要加载失败时单独提示，不影响节奏表单可用性', async () => {
  vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (String(url).endsWith('/model_pricing/sync-summary')) {
      throw new Error('connection refused')
    }
    return savedScheduleResponse()
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <ChannelPricingScheduleSection channelId={7} />
    </QueryClientProvider>
  )

  expect(
    await screen.findByText(
      'Could not load the sync summary. The panel below may be empty.'
    )
  ).toBeVisible()
  expect(
    screen.queryByText(
      'Could not load the saved update cadence. The form below shows defaults; saving now would overwrite them.'
    )
  ).not.toBeInTheDocument()
  // 节奏本身加载成功，官方间隔应正常回显为已保存的 11 而不是默认值。
  await waitFor(() =>
    expect(
      screen.getByLabelText('Official price interval (minutes)')
    ).toHaveValue('11')
  )
})

test('创建向导（无渠道 id）不显示加载失败告警', async () => {
  vi.spyOn(api, 'get').mockRejectedValue(new Error('should not be called'))
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ChannelPricingScheduleSection channelId={null} />
    </QueryClientProvider>
  )
  expect(
    screen.queryByText(
      'Could not load the saved update cadence. The form below shows defaults; saving now would overwrite them.'
    )
  ).not.toBeInTheDocument()
})

test('立即更新成功后必须刷新定价页缓存', async () => {
  mockSyncSummary([])
  vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        channel_id: 7,
        provider: 'uterclaude',
        written: 0,
        repriced: 10,
        reviews: 0,
        changes: 0,
      },
    },
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const invalidateSpy = vi.spyOn(client, 'invalidateQueries')

  render(
    <QueryClientProvider client={client}>
      <ChannelPricingScheduleSection channelId={7} />
    </QueryClientProvider>
  )

  await userEvent.click(
    await screen.findByRole('button', { name: /Update now/i })
  )

  await waitFor(() => {
    const invalidatedKeys = invalidateSpy.mock.calls.map(
      (call) => (call[0] as { queryKey?: unknown[] } | undefined)?.queryKey
    )
    expect(invalidatedKeys).toContainEqual(['pricing'])
  })
})
