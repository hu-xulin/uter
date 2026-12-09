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

import { CHANNEL_TYPE_UTER_ROUTE } from '../../constants'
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
  mocks = setupWizardApiMocks({ uterRouteSnapshot: { synced: false } })
  mocks.postSpy.mockResolvedValue({
    data: { success: true, data: { id: 77 } },
  } as never)
})

afterEach(() => {
  cleanup()
  mocks.client.clear()
  useAuthStore.setState({ auth: wizardOriginalAuth })
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

async function openUterRoute(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter-Router.*#65/i })
  )
  await screen.findByRole('tab', { name: /Fetch models/ })
}

async function prepareDraft(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  await user.click(
    await screen.findByRole('button', { name: 'Prepare draft channel' })
  )
  await waitFor(() =>
    expect(mocks.postSpy).toHaveBeenCalledWith(
      '/api/channel/draft',
      expect.anything(),
      expect.anything()
    )
  )
  return mocks.postSpy.mock.calls.find(
    ([url]: [string, ...unknown[]]) => url === '/api/channel/draft'
  )?.[1] as { name?: string; key?: string; type?: number }
}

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
      void fireEvent.change(el, { target: { value: 'Uter-Select-Basic' } }),
    expected: 'Uter-Select-Basic',
  },
  {
    label: '逐字符输入',
    apply: async (el, user) => {
      await user.clear(el)
      await user.type(el, 'Route-Pro')
    },
    expected: 'Route-Pro',
  },
  {
    label: '前后空格原样保留',
    apply: (el) =>
      void fireEvent.change(el, { target: { value: '  Padded  ' } }),
    expected: '  Padded  ',
  },
  {
    label: '特殊字符原样提交',
    apply: (el) =>
      void fireEvent.change(el, { target: { value: '精选/Claude · Pro' } }),
    expected: '精选/Claude · Pro',
  },
]

test.each(nameCases)(
  'Uter-Router 名称矩阵：$label',
  async ({ apply, expected }) => {
    const user = userEvent.setup()
    await openUterRoute(user)

    await apply(screen.getByRole('textbox', { name: /^Name/i }), user)
    await user.click(screen.getByRole('tab', { name: /Connect channel/ }))
    await user.click(screen.getByRole('combobox', { name: 'Add Mode' }))
    await user.click(
      await screen.findByRole('option', {
        name: 'Multi-Key Mode (multiple keys, one channel)',
      })
    )
    fireEvent.change(
      await screen.findByPlaceholderText(
        'Enter one key per line for batch creation'
      ),
      { target: { value: 'route-key-a' } }
    )

    const payload = await prepareDraft(user)
    expect(payload.name).toBe(expected)
    expect(payload.type).toBe(CHANNEL_TYPE_UTER_ROUTE)
  }
)

type KeyCase = { label: string; value: string; expected: string }

const keyCases: KeyCase[] = [
  { label: '单密钥', value: 'route-key-a', expected: 'route-key-a' },
  {
    label: '多行密钥逐行保留',
    value: 'route-a\nroute-b',
    expected: 'route-a\nroute-b',
  },
  {
    label: '尾部换行原样提交由后端清洗',
    value: 'route-a\n',
    expected: 'route-a\n',
  },
  {
    label: 'autofill 单值',
    value: 'route-autofilled',
    expected: 'route-autofilled',
  },
  {
    label: '密钥含空格原样提交',
    value: '  route-padded  ',
    expected: '  route-padded  ',
  },
]

test.each(keyCases)(
  'Uter-Router 密钥矩阵：$label',
  async ({ value, expected }) => {
    const user = userEvent.setup()
    await openUterRoute(user)

    await user.click(screen.getByRole('tab', { name: /Connect channel/ }))
    await user.click(screen.getByRole('combobox', { name: 'Add Mode' }))
    await user.click(
      await screen.findByRole('option', {
        name: 'Multi-Key Mode (multiple keys, one channel)',
      })
    )
    fireEvent.change(
      await screen.findByPlaceholderText(
        'Enter one key per line for batch creation'
      ),
      { target: { value } }
    )

    const payload = await prepareDraft(user)
    expect(payload.key).toBe(expected)
  }
)
