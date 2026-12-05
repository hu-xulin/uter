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
import { describe, expect, test, vi } from 'vitest'

import { useHydratedValue } from '../use-hydrated-value'

type Config = { basis: string; value: number }

const normalize = (data: Config | undefined): Config => ({
  basis: data?.basis ?? 'official',
  value: data?.value ?? 0.42,
})

describe('useHydratedValue', () => {
  test('数据首次到达时采纳一次并置位', async () => {
    const onAdopt = vi.fn()
    const { result, rerender } = renderHook(
      ({ data }) =>
        useHydratedValue({
          entityKey: 42,
          data,
          normalize,
          onAdopt,
          dirty: false,
          querySucceeded: data != null,
        }),
      { initialProps: { data: undefined as Config | undefined } }
    )

    expect(result.current).toBe(false)
    expect(onAdopt).not.toHaveBeenCalled()

    const server = { basis: 'channel', value: 0.3 }
    rerender({ data: server })
    await waitFor(() => expect(onAdopt).toHaveBeenCalledTimes(1))
    expect(onAdopt).toHaveBeenCalledWith(normalize(server))
    expect(result.current).toBe(true)
  })

  test('已 hydrate 的实体对 refetch 的相同数据不重复采纳', async () => {
    const onAdopt = vi.fn()
    const first = { basis: 'channel', value: 0.3 }
    const { rerender } = renderHook(
      ({ data }) =>
        useHydratedValue({
          entityKey: 42,
          data,
          normalize,
          onAdopt,
          dirty: false,
          querySucceeded: true,
        }),
      { initialProps: { data: first as Config | undefined } }
    )

    await waitFor(() => expect(onAdopt).toHaveBeenCalledTimes(1))

    rerender({ data: { basis: 'channel', value: 0.3 } })
    await act(async () => {})
    expect(onAdopt).toHaveBeenCalledTimes(1)
  })

  test('查询晚于用户编辑返回时拒绝采纳，保留本地值', async () => {
    const onAdopt = vi.fn()
    const { result, rerender } = renderHook(
      ({ data }) =>
        useHydratedValue({
          entityKey: 42,
          data,
          normalize,
          onAdopt,
          dirty: true,
          querySucceeded: true,
        }),
      { initialProps: { data: undefined as Config | undefined } }
    )

    rerender({ data: { basis: 'official', value: 0.42 } })
    await act(async () => {})
    expect(onAdopt).not.toHaveBeenCalled()
    // dirty 时数据到达应置位锁定：后续 refetch 不再进入仲裁，
    // 与 panel 原 lastHydratedChannelRef 的「dirty 也置位」语义等价。
    expect(result.current).toBe(true)
  })

  test('dirty 锁定后即使用户撤销编辑变干净，数据也不再被采纳', async () => {
    const onAdopt = vi.fn()
    const { result, rerender } = renderHook(
      ({ data, dirty }) =>
        useHydratedValue({
          entityKey: 42,
          data,
          normalize,
          onAdopt,
          dirty,
          querySucceeded: true,
        }),
      {
        initialProps: {
          data: { basis: 'official', value: 0.42 } as Config | undefined,
          dirty: true,
        },
      }
    )

    await waitFor(() => expect(result.current).toBe(true))
    expect(onAdopt).not.toHaveBeenCalled()

    // 用户撤销编辑（dirty 变 false），且 refetch 返回新数据：
    // 已锁定实体不应再被采纳，保留用户当前表单值。
    rerender({ data: { basis: 'channel', value: 0.3 }, dirty: false })
    await act(async () => {})
    expect(onAdopt).not.toHaveBeenCalled()
  })

  test('实体切换重置 hydrated 状态，允许对新实体采纳', async () => {
    const onAdopt = vi.fn()
    const { rerender } = renderHook(
      ({ entityKey, data }) =>
        useHydratedValue({
          entityKey,
          data,
          normalize,
          onAdopt,
          dirty: false,
          querySucceeded: true,
        }),
      {
        initialProps: {
          entityKey: 42,
          data: { basis: 'channel', value: 0.3 } as Config | undefined,
        },
      }
    )

    await waitFor(() => expect(onAdopt).toHaveBeenCalledTimes(1))

    rerender({ entityKey: 43, data: { basis: 'discount', value: 0.6 } })
    await waitFor(() => expect(onAdopt).toHaveBeenCalledTimes(2))
    expect(onAdopt).toHaveBeenLastCalledWith(
      normalize({ basis: 'discount', value: 0.6 })
    )
  })

  test('查询成功但无数据时置位为已 hydrate 且不采纳', async () => {
    const onAdopt = vi.fn()
    const { result } = renderHook(() =>
      useHydratedValue({
        entityKey: 42,
        data: undefined,
        normalize,
        onAdopt,
        dirty: false,
        querySucceeded: true,
      })
    )

    await waitFor(() => expect(result.current).toBe(true))
    expect(onAdopt).not.toHaveBeenCalled()
  })

  test('查询未成功时保持未 hydrate，不采纳', async () => {
    const onAdopt = vi.fn()
    const { result, rerender } = renderHook(
      ({ success }) =>
        useHydratedValue({
          entityKey: 42,
          data: success ? { basis: 'channel', value: 0.3 } : undefined,
          normalize,
          onAdopt,
          dirty: false,
          querySucceeded: success,
        }),
      { initialProps: { success: false } }
    )

    expect(result.current).toBe(false)
    expect(onAdopt).not.toHaveBeenCalled()
    rerender({ success: true })
    await waitFor(() => expect(onAdopt).toHaveBeenCalledTimes(1))
  })

  test('校验失败的数据不采纳', async () => {
    const onAdopt = vi.fn()
    const { result } = renderHook(() =>
      useHydratedValue({
        entityKey: 42,
        data: { basis: 'channel', value: -1 },
        normalize,
        onAdopt,
        dirty: false,
        querySucceeded: true,
        isValid: (data) => data.value >= 0,
      })
    )

    await act(async () => {})
    expect(onAdopt).not.toHaveBeenCalled()
    expect(result.current).toBe(false)
  })
})
