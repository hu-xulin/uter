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
    expect(onSubmit.mock.calls[0]?.[0].GitHubClientSecret).toBe(DEFAULTS.GitHubClientSecret)
    expect(onSubmit.mock.calls[0]?.[0].GitHubClientSecret).not.toBe(
      'plaintext-credential'
    )
  })
})
