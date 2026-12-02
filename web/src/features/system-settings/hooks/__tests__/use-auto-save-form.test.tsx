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
import { useForm } from 'react-hook-form'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import {
  isAutoSavePaused,
  pauseAutoSave,
  resumeAutoSave,
} from '../auto-save-state'
import { useAutoSave } from '../use-auto-save'

type Values = {
  Notice: string
  GitHubClientSecret: string
  StripePublishableKey: string
}

const DEFAULTS: Values = {
  Notice: '',
  GitHubClientSecret: '',
  StripePublishableKey: '',
}

function useTestForm(
  onSubmit: (data: Values) => Promise<void>,
  enabled = true
) {
  const form = useForm<Values>({ defaultValues: DEFAULTS })
  useAutoSave({ form, onSubmit, delay: 50, enabled })
  return form
}

function useTestFormWithAutoSave(onSubmit: (data: Values) => Promise<void>) {
  const form = useForm<Values>({ defaultValues: DEFAULTS })
  const autoSave = useAutoSave({ form, onSubmit, delay: 50 })
  return { form, autoSave }
}

async function flushDebounce() {
  await act(async () => {
    vi.advanceTimersByTime(60)
    await Promise.resolve()
  })
}

describe('useAutoSave', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    while (isAutoSavePaused()) resumeAutoSave()
    vi.useRealTimers()
  })

  it('saves changed plain-text fields after the user stops typing', async () => {
    const onSubmit = vi.fn(async (_data: Values) => {})
    const { result } = renderHook(() => useTestForm(onSubmit))

    act(() => {
      result.current.setValue('Notice', 'maintenance window', {
        shouldDirty: true,
      })
    })
    await flushDebounce()

    expect(onSubmit).toHaveBeenCalledTimes(1)
    expect(onSubmit.mock.calls[0]?.[0].Notice).toBe('maintenance window')
  })

  it('保存请求在途时继续输入：新修订不会被吞掉，保存完成后自动补存', async () => {
    let resolveFirst: (() => void) | undefined
    const firstSave = new Promise<void>((resolve) => {
      resolveFirst = resolve
    })
    const onSubmit = vi
      .fn<(data: Values) => Promise<void>>()
      .mockImplementationOnce(() => firstSave)
      .mockResolvedValue(undefined)
    const { result } = renderHook(() => useTestForm(onSubmit))

    act(() => {
      result.current.setValue('Notice', 'first edit', { shouldDirty: true })
    })
    await flushDebounce()
    expect(onSubmit).toHaveBeenCalledTimes(1)
    expect(onSubmit.mock.calls[0]?.[0].Notice).toBe('first edit')

    // 第一次保存仍未返回时用户继续输入；过去 watch 直接 return，
    // 这个编辑不会产生新修订，保存完成后 form.reset 会把它覆盖掉。
    act(() => {
      result.current.setValue('Notice', 'second edit', { shouldDirty: true })
    })

    await act(async () => {
      resolveFirst?.()
      await Promise.resolve()
    })
    await flushDebounce()
    // 等待内置 80ms 重试定时器（互斥解除后重排）。
    await act(async () => {
      vi.advanceTimersByTime(100)
      await Promise.resolve()
    })

    expect(onSubmit).toHaveBeenCalledTimes(2)
    expect(onSubmit.mock.calls[1]?.[0].Notice).toBe('second edit')
  })

  it('never auto-saves a secret field', async () => {
    const onSubmit = vi.fn(async (_data: Values) => {})
    const { result } = renderHook(() => useTestForm(onSubmit))

    act(() => {
      result.current.setValue('GitHubClientSecret', 'plaintext-credential', {
        shouldDirty: true,
      })
    })
    await flushDebounce()

    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('auto-saves public values whose key ends with key', async () => {
    const onSubmit = vi.fn(async (_data: Values) => {})
    const { result } = renderHook(() => useTestForm(onSubmit))

    act(() => {
      result.current.setValue('StripePublishableKey', 'pk_live_public', {
        shouldDirty: true,
      })
    })
    await flushDebounce()

    expect(onSubmit).toHaveBeenCalledTimes(1)
  })

  it('supports explicit opt-out', async () => {
    const onSubmit = vi.fn(async (_data: Values) => {})
    const { result } = renderHook(() => useTestForm(onSubmit, false))

    act(() => {
      result.current.setValue('Notice', 'not auto saved', {
        shouldDirty: true,
      })
    })
    await flushDebounce()

    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('密钥字段变脏不再永久阻塞其它普通字段的自动保存', async () => {
    const onSubmit = vi.fn(async (_data: Values) => {})
    const { result } = renderHook(() => useTestForm(onSubmit))

    // 先让密钥字段变脏（历史实现会把整批 pendingKeys 永久锁死）。
    act(() => {
      result.current.setValue('GitHubClientSecret', 'new-secret', {
        shouldDirty: true,
      })
    })
    await flushDebounce()
    expect(onSubmit).not.toHaveBeenCalled()

    // 再改普通字段：必须照常触发自动保存。
    act(() => {
      result.current.setValue('Notice', 'plain change', {
        shouldDirty: true,
      })
    })
    await flushDebounce()

    expect(onSubmit).toHaveBeenCalledTimes(1)
    expect(onSubmit.mock.calls[0]?.[0].Notice).toBe('plain change')
  })

  it('提交前把密钥字段还原为默认值，绝不写明文', async () => {
    const onSubmit = vi.fn(async (_data: Values) => {})
    const { result } = renderHook(() => useTestForm(onSubmit))

    act(() => {
      result.current.setValue('GitHubClientSecret', 'plaintext-credential', {
        shouldDirty: true,
      })
      result.current.setValue('Notice', 'plain change', {
        shouldDirty: true,
      })
    })
    await flushDebounce()

    expect(onSubmit).toHaveBeenCalledTimes(1)
    expect(onSubmit.mock.calls[0]?.[0].Notice).toBe('plain change')
    expect(onSubmit.mock.calls[0]?.[0].GitHubClientSecret).toBe(
      DEFAULTS.GitHubClientSecret
    )
    expect(onSubmit.mock.calls[0]?.[0].GitHubClientSecret).not.toBe(
      'plaintext-credential'
    )
  })

  it('对话框草稿编辑期间暂停落库，恢复后只补存最新修订', async () => {
    const onSubmit = vi.fn(async (_data: Values) => {})
    const { result } = renderHook(() => useTestForm(onSubmit))

    pauseAutoSave()
    act(() => {
      result.current.setValue('Notice', 'dialog draft', { shouldDirty: true })
    })
    await flushDebounce()
    expect(onSubmit).not.toHaveBeenCalled()

    resumeAutoSave()
    await act(async () => {
      vi.advanceTimersByTime(100)
      await Promise.resolve()
    })

    expect(onSubmit).toHaveBeenCalledTimes(1)
    expect(onSubmit.mock.calls[0]?.[0].Notice).toBe('dialog draft')
  })

  it('对话框草稿并入页面草稿后丢弃待保存修订，恢复时不会提前落库', async () => {
    const onSubmit = vi.fn(async (_data: Values) => {})
    const { result } = renderHook(() => useTestFormWithAutoSave(onSubmit))

    pauseAutoSave()
    act(() => {
      result.current.form.setValue('Notice', 'page draft', {
        shouldDirty: true,
      })
    })
    await flushDebounce()
    expect(onSubmit).not.toHaveBeenCalled()

    act(() => {
      result.current.autoSave.discardPending()
    })
    resumeAutoSave()
    await act(async () => {
      vi.advanceTimersByTime(100)
      await Promise.resolve()
    })

    expect(onSubmit).not.toHaveBeenCalled()
  })
})
