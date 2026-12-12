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

import { api } from '@/lib/api'

import { UterRouteChannelPanel } from '../uterroute-channel-panel'

function renderPanel(channelId: number | null = 7) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const view = render(
    <QueryClientProvider client={client}>
      <UterRouteChannelPanel
        channelId={channelId}
        baseUrl='https://route.example.com'
        onChangeBaseUrl={() => undefined}
      />
    </QueryClientProvider>
  )
  return { client, ...view }
}

beforeEach(() => {
  vi.restoreAllMocks()
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url.includes('/uterroute/endpoint')) {
      return {
        data: {
          success: true,
          data: {
            base_url: 'https://route.example.com',
            host: 'route.example.com',
          },
        },
      }
    }
    return { data: { success: true, data: { synced: false } } }
  })
})

test('before a channel exists the panel never offers a manual prepare action', async () => {
  renderPanel(null)

  expect(
    screen.queryByRole('button', { name: 'Prepare draft channel' })
  ).toBeNull()
  // Pricing copy is owned by Model Settings → Sync pricing; the channel
  // wizard only presents the catalog sync status.
  expect(
    screen.queryByText(
      'Prices are read from the Uter-Router catalog before the real channel is created.'
    )
  ).toBeNull()
})

test('changing the discount group re-syncs with the newly selected group', async () => {
  const user = userEvent.setup()
  const postSpy = vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        channel_pricing_written: 2,
        discount_groups: ['default', 'vip'],
        discount_group: 'vip',
      },
    },
  })
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url.includes('/uterroute/endpoint')) {
      return {
        data: {
          success: true,
          data: {
            base_url: 'https://route.example.com',
            host: 'route.example.com',
          },
        },
      }
    }
    return {
      data: {
        success: true,
        data: {
          synced: true,
          discount_group: 'default',
          discount_groups: ['default', 'vip'],
          summary: {
            models: 2,
            groups: 2,
            pricing_version: 'v1',
            fetched_at: 'now',
            price_basis: 'ratio',
          },
        },
      },
    }
  })
  renderPanel()

  await user.click(screen.getByRole('combobox', { name: 'Discount group' }))
  await user.click(await screen.findByRole('option', { name: 'vip' }))

  await waitFor(() => {
    expect(postSpy).toHaveBeenCalledWith(
      '/api/upstream/uterroute/sync',
      expect.objectContaining({ channel_id: 7, discount_group: 'vip' })
    )
  })
})

test('a failed snapshot response is treated as unsynced', async () => {
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url.includes('/uterroute/endpoint')) {
      return {
        data: {
          success: true,
          data: {
            base_url: 'https://route.example.com',
            host: 'route.example.com',
          },
        },
      }
    }
    return { data: { success: false, message: 'snapshot unavailable' } }
  })
  renderPanel()

  expect(
    await screen.findByText('No Uter-Router catalog synced yet.')
  ).toBeInTheDocument()
})

test('keeps the current discount group selectable when it is not published', async () => {
  const user = userEvent.setup()
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url.includes('/uterroute/endpoint')) {
      return {
        data: {
          success: true,
          data: {
            base_url: 'https://route.example.com',
            host: 'route.example.com',
          },
        },
      }
    }
    return {
      data: {
        success: true,
        data: {
          synced: true,
          discount_group: 'vip',
          discount_groups: ['default'],
          summary: {
            models: 1,
            groups: 1,
            fetched_at: '2026-11-28T00:00:00.000Z',
            price_basis: 'ratio',
          },
        },
      },
    }
  })
  renderPanel()

  await user.click(screen.getByRole('combobox', { name: 'Discount group' }))
  expect(await screen.findByRole('option', { name: 'vip' })).toBeInTheDocument()
  expect(
    screen.getByText(
      `Synced at: ${new Date('2026-11-28T00:00:00.000Z').toLocaleString()}`
    )
  ).toBeInTheDocument()
})

test('rolls back the discount group selection when re-sync fails', async () => {
  const user = userEvent.setup()
  vi.spyOn(api, 'post').mockRejectedValue(new Error('sync failed'))
  vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url.includes('/uterroute/endpoint')) {
      return {
        data: {
          success: true,
          data: {
            base_url: 'https://route.example.com',
            host: 'route.example.com',
          },
        },
      }
    }
    return {
      data: {
        success: true,
        data: {
          synced: true,
          discount_group: 'default',
          discount_groups: ['default', 'vip'],
          summary: {
            models: 1,
            groups: 2,
            fetched_at: 'now',
            price_basis: 'ratio',
          },
        },
      },
    }
  })
  renderPanel()

  await user.click(screen.getByRole('combobox', { name: 'Discount group' }))
  await user.click(await screen.findByRole('option', { name: 'vip' }))

  await waitFor(() => {
    expect(
      screen.getByRole('combobox', { name: 'Discount group' })
    ).toHaveTextContent('default')
  })
})

test('syncing the Uter-Router catalog invalidates the pricing query', async () => {
  const user = userEvent.setup()
  const postSpy = vi.spyOn(api, 'post').mockResolvedValue({
    data: { success: true, data: { channel_pricing_written: 2 } },
  })
  const { client } = renderPanel()
  client.setQueryData(['pricing'], { pages: [] })
  expect(client.getQueryState(['pricing'])?.isInvalidated).toBe(false)

  await user.click(
    screen.getByRole('button', { name: 'Sync Uter-Router catalog' })
  )

  await waitFor(() => {
    expect(postSpy).toHaveBeenCalledWith(
      '/api/upstream/uterroute/sync',
      expect.objectContaining({ channel_id: 7 })
    )
  })
  await waitFor(() => {
    expect(client.getQueryState(['pricing'])?.isInvalidated).toBe(true)
  })
})
