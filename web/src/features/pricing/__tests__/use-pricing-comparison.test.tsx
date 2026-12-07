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
import { act, renderHook, waitFor } from '@testing-library/react'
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
const post = api.post as MockedFunction<typeof api.post>

describe('usePricingComparisonResults', () => {
  beforeEach(() => {
    get.mockReset()
    post.mockReset()
  })

  it('loads all models in one batch request with a frozen timestamp', async () => {
    const result = backend()
    post.mockResolvedValue({
      data: {
        success: true,
        data: {
          results: [{ model_name: 'example-model', channel_id: 42, result }],
        },
      },
    })
    const target = model()

    const { result: hook, unmount } = renderHook(() =>
      usePricingComparisonResults([target], FILTER_ALL, 42)
    )

    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(hook.current.failed).toBe(false)
    expect(
      hook.current.results[pricingComparisonKey(target, FILTER_ALL, 42)]
    ).toEqual(result)
    expect(post).toHaveBeenCalledTimes(1)
    const [url, requestBody] = post.mock.calls[0]
    expect(url).toBe('/api/pricing/comparison/batch')
    const body = requestBody as {
      models: unknown
      group: string
      at: string
    }
    expect(body.models).toEqual([
      { model_name: 'example-model', channel_id: 42 },
    ])
    expect(body.group).toBe(FILTER_ALL)
    expect(body.at).toMatch(/^\d{4}-\d{2}-\d{2}T/)
    expect(get).not.toHaveBeenCalled()
    unmount()
  })

  it('maps batch results by request index without cross-model mixups', async () => {
    const first = backend()
    const second = backend()
    second.model = 'second-model'
    post.mockResolvedValue({
      data: {
        success: true,
        data: {
          results: [
            { model_name: 'example-model', channel_id: 42, result: first },
            { model_name: 'second-model', channel_id: 42, result: second },
          ],
        },
      },
    })
    const target = model()
    const other = model({
      id: 2,
      model_name: 'second-model',
      pricing_version: 'v2',
    })

    const { result: hook, unmount } = renderHook(() =>
      usePricingComparisonResults([target, other], FILTER_ALL, 42)
    )

    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(post).toHaveBeenCalledTimes(1)
    expect(
      hook.current.results[pricingComparisonKey(target, FILTER_ALL, 42)]
    ).toEqual(first)
    expect(
      hook.current.results[pricingComparisonKey(other, FILTER_ALL, 42)]
    ).toEqual(second)
    unmount()
  })

  it('leaves failed models out of the cache instead of using local math', async () => {
    post.mockRejectedValue(new Error('network down'))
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

  it.each([
    { status: 500, label: '5xx' },
    { status: 429, label: '429' },
  ])(
    'retries up to three attempts on $label, then fails closed',
    async ({ status }) => {
      post.mockRejectedValue(
        Object.assign(new Error('rate limited'), {
          response: { status, headers: {}, data: {} },
        })
      )
      const target = model()

      const { result: hook, unmount } = renderHook(() =>
        usePricingComparisonResults([target], FILTER_ALL, 42)
      )

      await waitFor(() => expect(hook.current.loading).toBe(false), {
        timeout: 4000,
      })
      expect(post).toHaveBeenCalledTimes(3)
      expect(hook.current.failed).toBe(true)
      expect(
        hook.current.results[pricingComparisonKey(target, FILTER_ALL, 42)]
      ).toBeUndefined()
      expect(
        hook.current.errors[pricingComparisonKey(target, FILTER_ALL, 42)]
      ).toBe(
        status === 429 ? 'COMPARISON_API_RATE_LIMITED' : 'COMPARISON_API_FAILED'
      )
      unmount()
    }
  )

  it('does not retry unrecoverable 4xx errors', async () => {
    post.mockRejectedValue(
      Object.assign(new Error('forbidden'), {
        response: { status: 403, headers: {}, data: {} },
      })
    )
    const target = model()

    const { result: hook, unmount } = renderHook(() =>
      usePricingComparisonResults([target], FILTER_ALL, 42)
    )

    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(post).toHaveBeenCalledTimes(1)
    expect(hook.current.failed).toBe(true)
    unmount()
  })

  it('honors Retry-After from the 429 response instead of the local backoff', async () => {
    vi.useFakeTimers()
    try {
      const result = backend()
      post
        .mockRejectedValueOnce(
          Object.assign(new Error('rate limited'), {
            response: {
              status: 429,
              headers: { 'retry-after': '1' },
              data: { retry_after: 1 },
            },
          })
        )
        .mockResolvedValueOnce({
          data: {
            success: true,
            data: {
              results: [
                { model_name: 'example-model', channel_id: 42, result },
              ],
            },
          },
        })
      const target = model()

      const { result: hook } = renderHook(() =>
        usePricingComparisonResults([target], FILTER_ALL, 42)
      )
      // 首次失败 → 等待 1s（Retry-After）→ 第二次尝试成功。
      await act(async () => {
        await vi.advanceTimersByTimeAsync(1000)
      })

      expect(post).toHaveBeenCalledTimes(2)
      expect(hook.current.failed).toBe(false)
      expect(
        hook.current.results[pricingComparisonKey(target, FILTER_ALL, 42)]
      ).toEqual(result)
    } finally {
      vi.useRealTimers()
    }
  })

  it('re-requests the same signature after a total failure instead of locking it', async () => {
    vi.useFakeTimers()
    try {
      const result = backend()
      // 前三轮整批失败，触发自愈；自愈轮返回成功。
      post
        .mockRejectedValueOnce(new Error('network down'))
        .mockRejectedValueOnce(new Error('network down'))
        .mockRejectedValueOnce(new Error('network down'))
        .mockResolvedValueOnce({
          data: {
            success: true,
            data: {
              results: [
                { model_name: 'example-model', channel_id: 42, result },
              ],
            },
          },
        })
      const target = model()

      const { result: hook } = renderHook(() =>
        usePricingComparisonResults([target], FILTER_ALL, 42)
      )
      // 3 次尝试（指数退避）+ 自愈延迟，给足 5 秒。
      await act(async () => {
        await vi.advanceTimersByTimeAsync(5000)
      })

      expect(post).toHaveBeenCalledTimes(4)
      expect(hook.current.failed).toBe(false)
      expect(
        hook.current.results[pricingComparisonKey(target, FILTER_ALL, 42)]
      ).toEqual(result)
    } finally {
      vi.useRealTimers()
    }
  })

  it('reuses cached results across re-renders with the same signature', async () => {
    const result = backend()
    post.mockResolvedValue({
      data: {
        success: true,
        data: {
          results: [{ model_name: 'example-model', channel_id: 42, result }],
        },
      },
    })
    const target = model()
    const other = model({ id: 2, model_name: 'second-model' })

    const {
      result: hook,
      rerender,
      unmount,
    } = renderHook(
      ({ models }) => usePricingComparisonResults(models, FILTER_ALL, 42),
      { initialProps: { models: [target, other] } }
    )
    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(post).toHaveBeenCalledTimes(1)

    // 仅交换顺序产生新数组引用，但签名排序后不变，不得重复请求。
    rerender({ models: [other, target] })
    await Promise.resolve()
    expect(post).toHaveBeenCalledTimes(1)
    unmount()
  })

  it('discards stale results when the channel changes', async () => {
    const result = backend()
    post.mockResolvedValue({
      data: {
        success: true,
        data: {
          results: [{ model_name: 'example-model', channel_id: 42, result }],
        },
      },
    })
    const target = model()

    const {
      result: hook,
      rerender,
      unmount,
    } = renderHook(
      ({ channelId }) =>
        usePricingComparisonResults([target], FILTER_ALL, channelId),
      { initialProps: { channelId: 42 as number | undefined } }
    )
    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(post).toHaveBeenCalledTimes(1)

    rerender({ channelId: 99 })
    await waitFor(() => expect(post).toHaveBeenCalledTimes(2))
    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(
      hook.current.results[pricingComparisonKey(target, FILTER_ALL, 99)]
    ).toBeUndefined()
    unmount()
  })

  it('treats a pricing-version change as a new cache identity', async () => {
    const result = backend()
    post.mockResolvedValue({
      data: {
        success: true,
        data: {
          results: [{ model_name: 'example-model', channel_id: 42, result }],
        },
      },
    })

    const {
      result: hook,
      rerender,
      unmount,
    } = renderHook(
      ({ version }) =>
        usePricingComparisonResults(
          [model({ pricing_version: version })],
          FILTER_ALL,
          42
        ),
      { initialProps: { version: 'v1' } }
    )
    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(post).toHaveBeenCalledTimes(1)

    rerender({ version: 'v2' })
    await waitFor(() => expect(post).toHaveBeenCalledTimes(2))
    await waitFor(() =>
      expect(
        hook.current.results[
          pricingComparisonKey(model({ pricing_version: 'v2' }), FILTER_ALL, 42)
        ]
      ).toEqual(result)
    )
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
      errors: {},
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

  it('records a diagnostic reason and retries a transient batch failure without inventing badges', async () => {
    post
      .mockRejectedValueOnce({ response: { status: 503 } })
      .mockRejectedValueOnce({ response: { status: 429 } })
      .mockResolvedValueOnce({
        data: {
          success: true,
          data: {
            results: [
              {
                model_name: 'example-model',
                channel_id: 42,
                result: backend(),
              },
            ],
          },
        },
      })
    const target = model()

    const { result: hook, unmount } = renderHook(() =>
      usePricingComparisonResults([target], FILTER_ALL, 42)
    )

    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(post).toHaveBeenCalledTimes(3)
    expect(hook.current.failed).toBe(false)
    expect(hook.current.errors).toEqual({})
    expect(
      hook.current.results[pricingComparisonKey(target, FILTER_ALL, 42)]
    ).toBeDefined()
    unmount()
  })

  it('keeps a stable failure reason and does not retry a 4xx request', async () => {
    post.mockRejectedValue({ response: { status: 400 } })
    const target = model()

    const { result: hook, unmount } = renderHook(() =>
      usePricingComparisonResults([target], FILTER_ALL, 42)
    )

    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(post).toHaveBeenCalledTimes(1)
    expect(hook.current.failed).toBe(true)
    expect(
      hook.current.errors[pricingComparisonKey(target, FILTER_ALL, 42)]
    ).toBe('COMPARISON_API_FAILED')
    expect(
      hook.current.results[pricingComparisonKey(target, FILTER_ALL, 42)]
    ).toBeUndefined()
    unmount()
  })

  it('records channel mismatch per card instead of silently dropping it', async () => {
    post.mockResolvedValue({
      data: {
        success: true,
        data: {
          results: [],
        },
      },
    })
    const target = model()

    const { result: hook, unmount } = renderHook(() =>
      usePricingComparisonResults([target], FILTER_ALL, 42)
    )

    await waitFor(() => expect(hook.current.loading).toBe(false))
    expect(
      hook.current.errors[pricingComparisonKey(target, FILTER_ALL, 42)]
    ).toBe('COMPARISON_RESULT_MISSING')
    expect(
      hook.current.results[pricingComparisonKey(target, FILTER_ALL, 42)]
    ).toBeUndefined()
    unmount()
  })
})
