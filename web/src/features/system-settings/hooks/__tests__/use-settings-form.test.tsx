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

import { useSettingsForm } from '../use-settings-form'

type Values = {
  Notice: string
  GitHubClientSecret: string
}

const DEFAULTS: Values = {
  Notice: '',
  GitHubClientSecret: '',
}

describe('useSettingsForm autoSave', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  async function flush() {
    await act(async () => {
      vi.advanceTimersByTime(750)
      await Promise.resolve()
    })
  }

  it('输入普通字段不自动写库，显式提交时只提交变化字段', async () => {
    const onSubmit = vi.fn(
      async (_data: Values, _changed: Record<string, unknown>) => {}
    )
    const { result } = renderHook(() =>
      useSettingsForm<Values>({
        defaultValues: DEFAULTS,
        autoSave: true,
        onSubmit,
      })
    )

    act(() => {
      result.current.form.setValue('Notice', 'maintenance', {
        shouldDirty: true,
      })
    })
    await act(async () => {
      await Promise.resolve()
    })
    await flush()

    // 新契约：输入只标记 dirty，不写库。
    expect(onSubmit).not.toHaveBeenCalled()

    await act(async () => {
      await result.current.handleSubmit()
    })

    expect(onSubmit).toHaveBeenCalledTimes(1)
    expect(onSubmit.mock.calls[0]?.[1]).toEqual({ Notice: 'maintenance' })
  })

  it('密钥字段变化不触发自动保存', async () => {
    const onSubmit = vi.fn(async () => {})
    const { result } = renderHook(() =>
      useSettingsForm<Values>({
        defaultValues: DEFAULTS,
        autoSave: true,
        onSubmit,
      })
    )

    act(() => {
      result.current.form.setValue('GitHubClientSecret', 'secret', {
        shouldDirty: true,
      })
    })
    await act(async () => {
      await Promise.resolve()
    })
    await flush()

    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('autoSave 关闭时不落库', async () => {
    const onSubmit = vi.fn(async () => {})
    const { result } = renderHook(() =>
      useSettingsForm<Values>({
        defaultValues: DEFAULTS,
        autoSave: false,
        onSubmit,
      })
    )

    act(() => {
      result.current.form.setValue('Notice', 'not saved', {
        shouldDirty: true,
      })
    })
    await flush()

    expect(onSubmit).not.toHaveBeenCalled()
  })
})
