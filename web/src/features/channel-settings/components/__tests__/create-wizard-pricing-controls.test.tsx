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
})

afterEach(() => {
  cleanup()
  mocks.client.clear()
  useAuthStore.setState({ auth: wizardOriginalAuth })
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

async function openUterApiWizard(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter-API.*#1001/i })
  )
  await screen.findByRole('tab', { name: /Connection & Models/ })
}

test('新建渠道向导在价格与定价、检测与更新步骤渲染对应控件', async () => {
  const user = userEvent.setup()
  await openUterApiWizard(user)

  await user.click(screen.getByRole('tab', { name: /Prices & Pricing/ }))
  expect(
    await screen.findByText('Models and prices are fetched on create')
  ).toBeVisible()
  expect(screen.getByText('Batch pricing')).toBeVisible()
  expect(
    screen.queryByRole('button', { name: 'Configure pricing now' })
  ).toBeNull()

  await user.click(screen.getByRole('tab', { name: /Detection & Updates/ }))
  expect(screen.getByText('Model detection vs. price sync')).toBeVisible()
})

test('新建渠道向导不再把价格配置跳转到模型设置', async () => {
  const user = userEvent.setup()
  await openUterApiWizard(user)

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))

  expect(
    screen.queryByText(
      'Fetch prices, configure pricing rules and automatic updates in Model Settings → Sync pricing, after the channel is created.'
    )
  ).toBeNull()
})
