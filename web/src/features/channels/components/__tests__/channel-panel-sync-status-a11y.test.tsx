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
import { beforeEach, describe, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { UterRouteChannelPanel } from '../uterroute-channel-panel'

function renderPanel() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <UterRouteChannelPanel
        channelId={7}
        baseUrl='https://route.example.com'
        onChangeBaseUrl={() => undefined}
      />
    </QueryClientProvider>
  )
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

describe('Uter Route sync status accessible feedback (Phase 3)', () => {
  // A live status region lets assistive technology announce sync progress
  // without relying on the Badge colour alone.
  test('sync status is exposed as a live status region', async () => {
    renderPanel()
    const status = await screen.findByRole('status')
    await waitFor(() => {
      expect(status.textContent?.length).toBeGreaterThan(0)
    })
  })

  test('synced snapshot with an empty price basis shows an explicit unknown label', async () => {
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
            discount_groups: ['default'],
            summary: {
              models: 2,
              groups: 1,
              pricing_version: 'v1',
              fetched_at: 'now',
              price_basis: '',
            },
          },
        },
      }
    })
    renderPanel()
    await screen.findByText(/2 models/)
    // Ratio basis unknown must never render as a bare "Price basis:" with no value.
    // t('Unknown pricing basis') resolves to the key itself in this suite.
    expect(
      screen.getByText(/Price basis:.*Unknown pricing basis/)
    ).toBeTruthy()
  })
})
