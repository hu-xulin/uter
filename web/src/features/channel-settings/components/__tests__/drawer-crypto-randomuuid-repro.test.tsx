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
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterContextProvider,
} from '@tanstack/react-router'
import { cleanup, render } from '@testing-library/react'
import { afterEach, expect, test } from 'vitest'

import { randomUUID } from '@/lib/random-id'

import { ChannelsProvider } from '../channels-provider'
import { ChannelMutateDrawer } from '../drawers/channel-mutate-drawer'

afterEach(() => cleanup())

test('降级 randomUUID 生成合法 UUID v4，不依赖 crypto.randomUUID', () => {
  const original = globalThis.crypto?.randomUUID
  Object.defineProperty(globalThis.crypto, 'randomUUID', {
    configurable: true,
    value: undefined,
  })
  try {
    const value = randomUUID()
    expect(value).toMatch(
      /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/
    )
  } finally {
    if (original) {
      Object.defineProperty(globalThis.crypto, 'randomUUID', {
        configurable: true,
        value: original,
      })
    }
  }
})

test('创建渠道抽屉在 crypto.randomUUID 不可用时仍可渲染（5 个渠道不打不开）', async () => {
  const original = globalThis.crypto?.randomUUID
  Object.defineProperty(globalThis.crypto, 'randomUUID', {
    configurable: true,
    value: undefined,
  })
  try {
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    const router = createRouter({
      routeTree: createRootRoute({}),
      history: createMemoryHistory({ initialEntries: ['/'] }),
    })
    let threw: unknown = null
    try {
      render(
        <QueryClientProvider client={client}>
          <RouterContextProvider router={router}>
            <ChannelsProvider>
              <ChannelMutateDrawer open onOpenChange={() => undefined} />
            </ChannelsProvider>
          </RouterContextProvider>
        </QueryClientProvider>
      )
    } catch (error) {
      threw = error
    }
    expect(threw).toBeNull()
  } finally {
    if (original) {
      Object.defineProperty(globalThis.crypto, 'randomUUID', {
        configurable: true,
        value: original,
      })
    }
  }
})
