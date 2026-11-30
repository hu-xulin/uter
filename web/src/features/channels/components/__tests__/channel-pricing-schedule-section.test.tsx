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
import { beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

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
    ).toHaveValue('1440')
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
    screen.getByRole('combobox', { name: 'Model count' })
  ).toHaveTextContent('Keep manually selected models')

  await user.click(screen.getByRole('button', { name: 'Save schedule' }))
  await waitFor(() => expect(put).toHaveBeenCalledTimes(1))
  const [, body] = put.mock.calls[0] as [string, Record<string, unknown>]
  expect(body.model_list_mode).toBe('manual')
})

test('model count renders a localized label instead of the raw enum value', async () => {
  i18next.addResourceBundle(
    'zh',
    'translation',
    {
      'Model count': '大模型数量',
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
      name: '大模型数量',
    })
    expect(combobox).toHaveTextContent('跟手动选择保持一致')
    expect(combobox).not.toHaveTextContent('manual')
  } finally {
    await i18next.changeLanguage('en')
  }
})

test('model count can opt in to mirroring the upstream model list', async () => {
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

  await user.click(screen.getByRole('combobox', { name: 'Model count' }))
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
  expect(post).toHaveBeenCalledWith('/api/channel/7/model_pricing/schedule/run')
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
