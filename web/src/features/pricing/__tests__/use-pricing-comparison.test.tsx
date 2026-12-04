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
import { renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import {
  beforeEach,
  describe,
  expect,
  it,
  vi,
  type MockedFunction,
} from 'vitest'

import { api } from '@/lib/api'

import { FILTER_ALL } from '../constants'
import { PricingComparisonProvider } from '../hooks/use-pricing-comparison'
import {
  usePricingComparisonResult,
  usePricingComparisonResults,
  type PricingComparisonState,
} from '../hooks/use-pricing-comparison-hooks'
import { pricingComparisonKey } from '../lib/backend-comparison'
import type { PricingComparisonResult, PricingModel } from '../types'

vi.mock('@/lib/api', () => ({
  api: { get: vi.fn(), post: vi.fn() },
}))

function model(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'example-model',
    quota_type: 0,
    model_ratio: 0.9,
    completion_ratio: 3,
    enable_groups: ['default'],
    channel_ids: [42],
    ...overrides,
  }
}

function backend(): PricingComparisonResult {
  return {
    model: 'example-model',
    channel_id: 42,
    group: FILTER_ALL,
    dimensions: {},
    badge: { visible: true, ratio: '0.9', basis: 'TOKEN_RATIO' },
    verification_status: 'VERIFIED',
    freshness_status: 'CURRENT_VERIFIED',
  }
}

const get = api.get as MockedFunction<typeof api.get>

describe('usePricingComparisonResults', () => {
  beforeEach(() => {
    get.mockReset()
  })

  it('loads the backend result once per model with a frozen timestamp', async () => {
    const result = backend()
    get.mockResolvedValue({ data: { data: result } })
    const target = model()

    const { result: hook, unmount } = renderHook(() =>
      usePricingComparisonResults([target], FILTER_ALL, 42)
    )

    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(hook.current.failed).toBe(false)
    expect(
      hook.current.results[pricingComparisonKey(target, FILTER_ALL, 42)]
    ).toEqual(result)
    const url = get.mock.calls[0][0]
    expect(url).toContain('/api/pricing/comparison?')
    expect(url).toContain('model=example-model')
    expect(url).toContain('channel_id=42')
    expect(url).toContain('group=all')
    expect(url).toContain('at=')
    expect(get).toHaveBeenCalledTimes(1)
    unmount()
  })

  it('leaves failed models out of the cache instead of using local math', async () => {
    get.mockRejectedValue(new Error('network down'))
    const target = model()

    const { result: hook, unmount } = renderHook(() =>
      usePricingComparisonResults([target], FILTER_ALL)
    )

    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(hook.current.failed).toBe(true)
    expect(
      hook.current.results[pricingComparisonKey(target, FILTER_ALL)]
    ).toBeUndefined()
    unmount()
  })

  it('resolves a badge from the provider context with the same channel identity', () => {
    const target = model()
    const result = backend()
    const state: PricingComparisonState = {
      results: { [pricingComparisonKey(target, FILTER_ALL, 42)]: result },
      loading: false,
      failed: false,
      group: FILTER_ALL,
      channelId: 42,
    }
    const wrapper = ({ children }: { children: ReactNode }) => (
      <PricingComparisonProvider value={state}>
        {children}
      </PricingComparisonProvider>
    )

    const { result: hook } = renderHook(
      () => usePricingComparisonResult(target),
      { wrapper }
    )
    expect(hook.current).toEqual(result)
  })
})
