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
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { toast } from 'sonner'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { useAuthStore } from '@/stores/auth-store'

import { WizardHarness } from './wizard-harness'
import {
  makeEditingChannel,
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
  mocks = setupWizardApiMocks({
    editingRow: makeEditingChannel({ type: 64 }),
    extraGet: (url) => {
      if (typeof url === 'string' && url.includes('/model_pricing/schedule')) {
        return { enabled: false }
      }
      return undefined
    },
  })
})

afterEach(() => {
  cleanup()
  mocks.client.clear()
  useAuthStore.setState({ auth: wizardOriginalAuth })
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

function postCalls(url: string) {
  return mocks.postSpy.mock.calls.filter((call: unknown[]) => call[0] === url)
}

function putCalls(url: string) {
  return mocks.putSpy.mock.calls.filter((call: unknown[]) => call[0] === url)
}

function expectNoDraftOrDelete() {
  expect(postCalls('/api/channel/draft')).toHaveLength(0)
  expect(postCalls('/api/channel/draft/42/publish')).toHaveLength(0)
  expect(mocks.deleteSpy).not.toHaveBeenCalled()
}

async function enterEditingWizard(user: ReturnType<typeof userEvent.setup>) {
  // 定价规则/自动更新工作台属于 Uter 自有渠道（64-68），普通 newapi
  // 渠道没有这六步；这里显式用 64 验证严格保存契约。
  render(
    <WizardHarness
      client={mocks.client}
      currentRow={makeEditingChannel({ type: 64 })}
    />
  )
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Existing channel')
}

async function submitUpdate(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole('button', { name: 'Update Channel' }))
}

test('编辑态逐步骤操作不建草稿、不调用只读价格预览、不删渠道', async () => {
  const user = userEvent.setup()
  await enterEditingWizard(user)

  for (const tab of [
    'Fetch models',
    'Fetch prices',
    'Configure prices',
    'Automatic updates',
    'Other settings',
  ]) {
    await user.click(screen.getByRole('tab', { name: new RegExp(tab) }))
  }

  expectNoDraftOrDelete()
  expect(postCalls('/api/channel/price-preview')).toHaveLength(0)
  expect(mocks.putSpy).not.toHaveBeenCalled()
})

test('编辑态改定价规则不自动落库，Update Channel 后才写入', async () => {
  const user = userEvent.setup()
  await enterEditingWizard(user)
  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))

  const basis = await screen.findByRole('combobox', { name: 'Price basis' })
  await user.click(basis)
  await user.click(
    await screen.findByRole('option', { name: 'Channel sale price' })
  )

  // 超过面板 600ms 防抖窗口后仍不应写库：编辑态禁止后台悄悄落库。
  await new Promise((resolve) => setTimeout(resolve, 900))
  expect(putCalls('/api/channel/42/model_pricing/batch_config')).toHaveLength(0)
  expectNoDraftOrDelete()

  await submitUpdate(user)
  await waitFor(() =>
    expect(putCalls('/api/channel/42/model_pricing/batch_config')).toHaveLength(
      1
    )
  )
  expectNoDraftOrDelete()
})

test('编辑态 Apply 只暂存，Update Channel 后才重算价格', async () => {
  const user = userEvent.setup()
  await enterEditingWizard(user)
  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))
  await screen.findByText('Batch pricing')

  await user.click(screen.getByRole('button', { name: 'Apply' }))
  await waitFor(() =>
    expect(toast.success).toHaveBeenCalledWith(
      'Pricing rule staged; it is applied when you save the channel'
    )
  )
  expect(postCalls('/api/channel/42/model_pricing/batch')).toHaveLength(0)

  await submitUpdate(user)
  await waitFor(() =>
    expect(postCalls('/api/channel/42/model_pricing/batch')).toHaveLength(1)
  )
  expectNoDraftOrDelete()
})

test('编辑态计划暂存且 Update now 可运行已保存配置，Update Channel 后才写计划', async () => {
  const user = userEvent.setup()
  await enterEditingWizard(user)
  await user.click(screen.getByRole('tab', { name: /Automatic updates/ }))

  expect(
    await screen.findByRole('button', { name: 'Stage cadence' })
  ).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Save schedule' })).toBeNull()
  // 已落库渠道在编辑向导里必须能直接运行一次更新；节奏字段仍随渠道保存。
  expect(
    (screen.getByRole('button', { name: 'Update now' }) as HTMLButtonElement)
      .disabled
  ).toBe(false)

  await new Promise((resolve) => setTimeout(resolve, 900))
  expect(putCalls('/api/channel/42/model_pricing/schedule')).toHaveLength(0)

  await user.click(screen.getByRole('button', { name: 'Update now' }))
  await waitFor(() =>
    expect(
      postCalls('/api/channel/42/model_pricing/schedule/run')
    ).toHaveLength(1)
  )
  expect(putCalls('/api/channel/42/model_pricing/schedule')).toHaveLength(0)

  await submitUpdate(user)
  await waitFor(() =>
    expect(putCalls('/api/channel/42/model_pricing/schedule')).toHaveLength(1)
  )
  expectNoDraftOrDelete()
})

test('编辑态所有暂存写入先于渠道更新执行，且不会新建渠道', async () => {
  const user = userEvent.setup()
  const order: string[] = []
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel/42/model_pricing/batch') order.push('batch')
    if (url === '/api/channel/fetch_models') {
      return { data: { success: true, data: ['upstream-model'] } }
    }
    return { data: { success: true, data: {} } }
  })
  mocks.putSpy.mockImplementation(async (url: string) => {
    order.push(url)
    return { data: { success: true } }
  })

  await enterEditingWizard(user)
  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))
  await screen.findByText('Batch pricing')
  await user.click(screen.getByRole('button', { name: 'Apply' }))
  await user.click(screen.getByRole('tab', { name: /Automatic updates/ }))
  await screen.findByRole('button', { name: 'Stage cadence' })
  await submitUpdate(user)

  await waitFor(() => expect(order).toContain('/api/channel/'))
  expect(order).toEqual([
    '/api/channel/42/model_pricing/batch_config',
    '/api/channel/42/model_pricing/schedule',
    'batch',
    '/api/channel/',
  ])
  expectNoDraftOrDelete()
})
