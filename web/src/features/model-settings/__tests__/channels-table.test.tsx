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
import {
  createRootRoute,
  createRoute,
  createRouter,
  createMemoryHistory,
  RouterProvider,
} from '@tanstack/react-router'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { ChannelsTable } from '../components/channels-table'

const fiveChannels = [
  {
    id: 1,
    name: 'Uter-API',
    type: 1001,
    group: 'default',
    status: 1,
    models: 'gpt-4o,claude-3',
    model_count: 2,
    remark: 'API relay',
    created_time: 1,
  },
  {
    id: 2,
    name: 'Uter-Router',
    type: 1002,
    group: 'default',
    status: 1,
    models: 'gemini-3-pro',
    model_count: 1,
    remark: 'Router relay',
    created_time: 2,
  },
  {
    id: 3,
    name: 'Uter-Claude',
    type: 1003,
    group: 'default',
    status: 1,
    models: '',
    model_count: 0,
    remark: '',
    created_time: 3,
  },
  {
    id: 4,
    name: 'Uter-GPT',
    type: 1004,
    group: 'default',
    status: 1,
    models: 'gpt-5',
    model_count: 1,
    remark: 'GPT relay',
    created_time: 4,
  },
  {
    id: 5,
    name: 'Uter-Bailian',
    type: 1005,
    group: 'default',
    status: 1,
    models: 'qwen-max',
    model_count: 1,
    remark: 'Bailian relay',
    created_time: 5,
  },
]

const clients: QueryClient[] = []

async function renderTable() {
  const get = vi.spyOn(api, 'get').mockImplementation(async (url) => {
    if (url === '/api/model-setting/channels/search') {
      return {
        data: {
          success: true,
          data: { items: fiveChannels, total: fiveChannels.length },
        },
      }
    }
    return { data: { success: true, data: { items: [] } } }
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  clients.push(client)
  const root = createRootRoute()
  const authenticated = createRoute({
    getParentRoute: () => root,
    id: '_authenticated',
  })
  const settings = createRoute({
    getParentRoute: () => authenticated,
    id: 'system-settings',
  })
  const channels = createRoute({
    getParentRoute: () => settings,
    path: 'model-settings/$section',
    component: ChannelsTable,
  })
  const router = createRouter({
    routeTree: root.addChildren([
      authenticated.addChildren([settings.addChildren([channels])]),
    ]),
    history: createMemoryHistory({
      initialEntries: ['/model-settings/channels'],
    }),
  })
  await router.load()
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
  await screen.findByRole('button', { name: 'Uter-API' })
  return { get, router }
}

afterEach(() => {
  cleanup()
  clients.splice(0).forEach((client) => client.clear())
  vi.restoreAllMocks()
})

it('lists the five channel settings channels with type and linked-model counts', async () => {
  const { get } = await renderTable()
  expect(get).toHaveBeenCalledWith('/api/model-setting/channels/search', {
    params: expect.objectContaining({ p: 1, page_size: 10 }),
  })
  // 渠道标签与厂商标签同域：必须走 model-setting 搜索接口，
  // 且绝不能读管理-渠道的 channels 表对应的接口。
  expect(get).not.toHaveBeenCalledWith(
    '/api/channel-setting/search',
    expect.anything()
  )
  expect(get).not.toHaveBeenCalledWith('/api/channel', expect.anything())
  for (const name of [
    'Uter-API',
    'Uter-Router',
    'Uter-Claude',
    'Uter-GPT',
    'Uter-Bailian',
  ]) {
    expect(screen.getByRole('button', { name })).toBeVisible()
  }
  expect(
    screen.getAllByRole('columnheader').map((node) => node.textContent?.trim())
  ).toContain('Channel')
  // "gpt-4o,claude-3" has two models; an empty models string has zero.
  expect(screen.getAllByText('2')).not.toHaveLength(0)
})

it('navigates to the model list filtered by the clicked channel', async () => {
  const { router } = await renderTable()
  const user = userEvent.setup()
  await user.click(screen.getByRole('button', { name: '2' }))
  await vi.waitFor(() =>
    expect(router.state.location.search).toMatchObject({
      channel: ['Uter-API'],
    })
  )
  expect(router.state.location.pathname).toContain('/model-settings/metadata')
})
