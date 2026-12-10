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
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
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

function postCalls(url: string) {
  return mocks.postSpy.mock.calls.filter((call: unknown[]) => call[0] === url)
}

function putCalls(url: string) {
  return mocks.putSpy.mock.calls.filter((call: unknown[]) => call[0] === url)
}

function expectNoDraftOrDelete() {
  expect(postCalls('/api/channel-setting/draft')).toHaveLength(0)
  expect(postCalls('/api/channel-setting/draft/42/publish')).toHaveLength(0)
  expect(mocks.deleteSpy).not.toHaveBeenCalled()
}

beforeEach(() => {
  mocks = setupWizardApiMocks()
})

afterEach(() => {
  cleanup()
  mocks.client.clear()
  useAuthStore.setState({ auth: wizardOriginalAuth })
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

async function enterEditingWizard(user: ReturnType<typeof userEvent.setup>) {
  // Price orchestration moved to Model Settings → Sync pricing. Type 1001
  // editing now uses the same four-step wizard as every other channel.
  render(
    <WizardHarness
      client={mocks.client}
      currentRow={makeEditingChannel({ type: 1001 })}
    />
  )
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Existing channel')
}

test('编辑态六步向导逐步骤操作不建草稿、不调用只读价格预览、不删渠道', async () => {
  const user = userEvent.setup()
  await enterEditingWizard(user)

  for (const tab of [
    'Connection & Models',
    'Prices & Pricing',
    'Detection & Updates',
    'Routing & Mapping',
    'Request & Response',
    'Other & Confirm',
  ]) {
    await user.click(screen.getByRole('tab', { name: new RegExp(tab) }))
  }

  expectNoDraftOrDelete()
  expect(postCalls('/api/channel-setting/price-preview')).toHaveLength(0)
  expect(mocks.putSpy).not.toHaveBeenCalled()
})

test('编辑态向导在价格与定价步骤渲染价格控件而非跳转提示', async () => {
  const user = userEvent.setup()
  await enterEditingWizard(user)

  expect(screen.getAllByRole('tab')).toHaveLength(6)
  expect(screen.queryByRole('tab', { name: /Configure prices/ })).toBeNull()
  expect(screen.queryByRole('tab', { name: /Automatic updates/ })).toBeNull()

  await user.click(screen.getByRole('tab', { name: /Prices & Pricing/ }))
  expect(await screen.findByText('Batch pricing')).toBeVisible()
  expect(
    screen.queryByText(
      'Fetch prices, configure pricing rules and automatic updates in Model Settings → Sync pricing, after the channel is created.'
    )
  ).toBeNull()
  expectNoDraftOrDelete()
})

test('编辑态未打开价格面板时保存不新建渠道，也不改写价格规则', async () => {
  const user = userEvent.setup()
  await enterEditingWizard(user)

  await user.click(screen.getByRole('button', { name: 'Update Channel' }))
  await vi.waitFor(() =>
    expect(putCalls('/api/channel-setting/')).toHaveLength(1)
  )
  expectNoDraftOrDelete()
  expect(
    putCalls('/api/channel-setting/42/model_pricing/batch_config')
  ).toHaveLength(0)
})

test('编辑态打开价格面板后保存会把规则随渠道一起落库', async () => {
  const user = userEvent.setup()
  await enterEditingWizard(user)

  await user.click(screen.getByRole('tab', { name: /Prices & Pricing/ }))
  await screen.findByText('Batch pricing')

  await user.click(screen.getByRole('button', { name: 'Update Channel' }))
  await vi.waitFor(() =>
    expect(putCalls('/api/channel-setting/')).toHaveLength(1)
  )
  expectNoDraftOrDelete()
  expect(
    putCalls('/api/channel-setting/42/model_pricing/batch_config')
  ).toHaveLength(1)
})
