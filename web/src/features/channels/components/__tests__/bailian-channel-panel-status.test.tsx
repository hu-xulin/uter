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
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { BailianChannelPanel } from '../bailian-channel-panel'

vi.mock('sonner', () => ({
  toast: {
    error: vi.fn(),
    success: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    loading: vi.fn(),
    dismiss: vi.fn(),
  },
}))

let statusPayload: unknown
let requestedChannelIds: unknown[] = []

function renderPanel(channelId = 88) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <BailianChannelPanel
        channelId={channelId}
        baseUrl='https://ws.us-east-1.maas.aliyuncs.com/compatible-mode/v1'
        onCreateDraft={undefined}
        onChangeBaseUrl={() => undefined}
      />
    </QueryClientProvider>
  )
}

beforeEach(() => {
  statusPayload = { synced: false }
  requestedChannelIds = []
  vi.spyOn(api, 'get').mockImplementation(async (url, config) => {
    if (url === '/api/ratio_sync/bailian/status') {
      const params = config?.params as { channel_id?: number } | undefined
      requestedChannelIds.push(params?.channel_id)
      return { data: { success: true, data: statusPayload } }
    }
    if (url === '/api/ratio_sync/bailian/regions') {
      return { data: { success: true, data: { regions: [] } } }
    }
    if (typeof url === 'string' && url.includes('/bailian/coverage')) {
      return { data: { success: true, data: { models: [], unmatched: 0 } } }
    }
    throw new Error(`Unexpected GET ${url}`)
  })
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

test('finished_at alone never renders Synced', async () => {
  statusPayload = {
    post_create: {
      channel_id: 88,
      state: 'FAILED',
      finished_at: '2026-11-30T00:00:00Z',
      failure_step: 'fetch_catalog',
      failure_reason: 'HTTP 401 Unauthorized',
      steps: { fetch_catalog: { status: 'FAILED' } },
    },
  }
  renderPanel()
  expect(await screen.findByText('Sync failed')).toBeVisible()
  expect(screen.queryByText('Synced')).toBeNull()
})

test('partial success shows partial label and failed step', async () => {
  statusPayload = {
    post_create: {
      channel_id: 88,
      state: 'PARTIAL_SUCCESS',
      finished_at: '2026-11-30T00:00:00Z',
      failure_step: 'apply_prices',
      failure_reason: 'price write failed',
      steps: {
        fetch_catalog: { status: 'SUCCESS' },
        apply_metadata: { status: 'SUCCESS' },
        apply_prices: { status: 'FAILED' },
      },
    },
  }
  renderPanel()
  expect(await screen.findByText('Partially synced')).toBeVisible()
  expect(await screen.findByText('price write failed')).toBeVisible()
})

test('authentication failure renders explicit auth message', async () => {
  statusPayload = {
    post_create: {
      channel_id: 88,
      state: 'FAILED',
      failure_step: 'verify_keys',
      failure_reason: 'invalid api key',
      steps: { verify_keys: { status: 'FAILED' } },
    },
  }
  renderPanel()
  expect(await screen.findByText(/Authentication failed/)).toBeVisible()
})

test('all success steps with explicit state renders Synced', async () => {
  statusPayload = {
    post_create: {
      channel_id: 88,
      state: 'SUCCESS',
      finished_at: '2026-11-30T00:00:00Z',
      steps: {
        discover_models: { status: 'SUCCESS' },
        fetch_catalog: { status: 'SUCCESS' },
        apply_metadata: { status: 'SUCCESS' },
        apply_prices: { status: 'SUCCESS' },
      },
    },
  }
  renderPanel()
  await waitFor(() => expect(screen.getByText('Synced')).toBeVisible())
})

test('status request carries channel id so channels do not share state', async () => {
  statusPayload = {
    post_create: { channel_id: 88, state: 'SUCCESS', steps: {} },
  }
  renderPanel(88)
  await waitFor(() => expect(requestedChannelIds).toContain(88))
})

test('sync status is exposed as a live status region', async () => {
  statusPayload = {
    post_create: { channel_id: 88, state: 'SUCCESS', steps: {} },
  }
  renderPanel(88)
  const status = await screen.findByRole('status')
  expect(status.textContent?.length).toBeGreaterThan(0)
})
