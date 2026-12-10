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
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { useAuthStore } from '@/stores/auth-store'

import { WizardHarness } from './wizard-harness'
import {
  setupWizardApiMocks,
  wizardOriginalAuth,
  type WizardMockState,
} from './wizard-harness-data'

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

vi.setConfig({ testTimeout: 60_000 })

let mocks: WizardMockState

beforeEach(() => {
  mocks = setupWizardApiMocks()
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel-setting') {
      return { data: { success: true, data: { id: 88 } } } as never
    }
    return { data: { success: true, data: {} } } as never
  })
})

afterEach(() => {
  cleanup()
  mocks.client.clear()
  useAuthStore.setState({ auth: wizardOriginalAuth })
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

async function openBailian(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /^Uter-Bailian\b/i })
  )
  // Wait for the provider panel to mount before querying its fields.
  await screen.findByRole('tab', { name: /Connection & Models/ })
}

// The draft is no longer created from the pricing step. Drive the wizard to
// the real Create action and read the payload it sends at that moment, so the
// name/key matrix still checks what is actually persisted.
async function createDraft(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await user.type(
    screen.getByRole('combobox', {
      name: 'Select models or add custom ones',
    }),
    'bailian-matrix-model{enter}'
  )
  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))
  // Uter-Bailian creates the real channel directly; there is no draft row.
  await waitFor(() =>
    expect(mocks.postSpy).toHaveBeenCalledWith(
      '/api/channel-setting',
      expect.anything(),
      expect.anything()
    )
  )
  const request = mocks.postSpy.mock.calls.find(
    ([url]: [string, ...unknown[]]) => url === '/api/channel-setting'
  )?.[1] as { channel?: { name?: string; key?: string; type?: number } }
  return request.channel ?? {}
}

// ── 百炼名称输入框：输入空间矩阵 ─────────────────────────────────
type NameCase = {
  label: string
  apply: (
    el: HTMLElement,
    user: ReturnType<typeof userEvent.setup>
  ) => void | Promise<void>
  expected: string
}

const nameCases: NameCase[] = [
  {
    label: 'autofill 一次性写入历史名称',
    apply: (el) =>
      void fireEvent.change(el, { target: { value: 'Claude-Basic' } }),
    expected: 'Claude-Basic',
  },
  {
    label: '逐字符输入',
    apply: async (el, user) => {
      await user.clear(el)
      await user.type(el, 'Bailian-Pro')
    },
    expected: 'Bailian-Pro',
  },
  {
    label: '前后空格被保留到 payload（草稿层不 trim）',
    apply: (el) =>
      void fireEvent.change(el, { target: { value: '  Padded  ' } }),
    expected: '  Padded  ',
  },
  {
    label: '特殊字符原样提交',
    apply: (el) =>
      void fireEvent.change(el, { target: { value: '通义/千问 · Pro' } }),
    expected: '通义/千问 · Pro',
  },
]

test.each(nameCases)('百炼名称矩阵：$label', async ({ apply, expected }) => {
  const user = userEvent.setup()
  await openBailian(user)

  await apply(screen.getByRole('textbox', { name: /^Name/i }), user)

  // Provide a key so the draft gate passes.
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await user.click(screen.getByRole('combobox', { name: 'Add Mode' }))
  await user.click(
    await screen.findByRole('option', {
      name: 'Multi-Key Mode (multiple keys, one channel)',
    })
  )
  fireEvent.change(
    await screen.findByLabelText(/API Key/),
    { target: { value: 'sk-bailian-a' } }
  )
  const payload = await createDraft(user)
  expect(payload.name).toBe(expected)
  expect(payload.type).toBe(1005)
})

// ── 百炼密钥输入框：输入空间矩阵 ─────────────────────────────────
type KeyCase = {
  label: string
  value: string
  expected: string
}

const keyCases: KeyCase[] = [
  { label: '单密钥', value: 'sk-one', expected: 'sk-one' },
  {
    label: '多行密钥逐行保留',
    value: 'sk-a\nsk-b\nsk-c',
    expected: 'sk-a\nsk-b\nsk-c',
  },
  // The draft payload preserves the raw textarea value; the backend trims and
  // drops blank lines when it splits keys, so the front-end must not silently
  // rewrite what the operator typed.
  {
    label: '尾部换行原样提交由后端清洗',
    value: 'sk-a\nsk-b\n',
    expected: 'sk-a\nsk-b\n',
  },
  { label: 'autofill 单值', value: 'sk-autofilled', expected: 'sk-autofilled' },
  {
    label: '密钥两侧空格提交时裁剪',
    value: '  sk-padded  ',
    expected: 'sk-padded',
  },
]

test.each(keyCases)('百炼密钥矩阵：$label', async ({ value, expected }) => {
  const user = userEvent.setup()
  await openBailian(user)

  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await user.click(screen.getByRole('combobox', { name: 'Add Mode' }))
  await user.click(
    await screen.findByRole('option', {
      name: 'Multi-Key Mode (multiple keys, one channel)',
    })
  )
  fireEvent.change(
    await screen.findByLabelText(/API Key/),
    { target: { value } }
  )
  const payload = await createDraft(user)
  expect(payload.key).toBe(expected)
})
