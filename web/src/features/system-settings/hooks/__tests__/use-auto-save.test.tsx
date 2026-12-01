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
import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useAutoSave } from '../use-auto-save'

describe('useAutoSave 统一内核', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  async function advance(ms = 750) {
    await act(async () => {
      vi.advanceTimersByTime(ms)
      await Promise.resolve()
    })
  }

  it('修订号变化后防抖落库一次', async () => {
    const save = vi.fn(async () => {})
    const { rerender } = renderHook(
      ({ revision }) =>
        useAutoSave({ revision, save, delay: 50, enabled: true }),
      { initialProps: { revision: 0 } }
    )

    rerender({ revision: 1 })
    await advance(60)

    expect(save).toHaveBeenCalledTimes(1)
  })

  it('同一修订号只保存一次，不被无关重渲染重复触发', async () => {
    const save = vi.fn(async () => {})
    const { rerender } = renderHook(
      ({ revision }) =>
        useAutoSave({ revision, save, delay: 50, enabled: true }),
      { initialProps: { revision: 0 } }
    )

    rerender({ revision: 1 })
    await advance(60)
    rerender({ revision: 1 })
    await advance(60)

    expect(save).toHaveBeenCalledTimes(1)
  })

  it('shouldSave=false 时不落库，即便修订号已变化', async () => {
    const save = vi.fn(async () => {})
    const { rerender } = renderHook(
      ({ revision, shouldSave }) =>
        useAutoSave({
          revision,
          save,
          delay: 50,
          enabled: true,
          shouldSave,
        }),
      { initialProps: { revision: 0, shouldSave: false } }
    )

    rerender({ revision: 1, shouldSave: false })
    await advance(60)

    expect(save).not.toHaveBeenCalled()
  })

  it('卸载时 flush 尚未到期的最后一批编辑', async () => {
    const save = vi.fn(async () => {})
    const { rerender, unmount } = renderHook(
      ({ revision }) =>
        useAutoSave({ revision, save, delay: 500, enabled: true }),
      { initialProps: { revision: 0 } }
    )

    rerender({ revision: 1 })
    unmount()
    await advance(10)

    expect(save).toHaveBeenCalledTimes(1)
  })

  it('shouldSave=false 时卸载也不 flush', async () => {
    const save = vi.fn(async () => {})
    const { rerender, unmount } = renderHook(
      ({ revision, shouldSave }) =>
        useAutoSave({
          revision,
          save,
          delay: 500,
          enabled: true,
          shouldSave,
        }),
      { initialProps: { revision: 0, shouldSave: false } }
    )

    rerender({ revision: 1, shouldSave: false })
    unmount()
    await advance(10)

    expect(save).not.toHaveBeenCalled()
  })
})
