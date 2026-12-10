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

import { CHANNEL_TYPE_UTER_API } from '../../constants'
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
  mocks = setupWizardApiMocks()
})

afterEach(() => {
  cleanup()
  mocks.client.clear()
  useAuthStore.setState({ auth: wizardOriginalAuth })
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

function wizardStepButton(name: RegExp) {
  return screen.getByRole('button', { name }) as HTMLButtonElement
}

function selectedTab(name: RegExp) {
  const tab = screen.getByRole('tab', { name })
  return tab.getAttribute('aria-selected')
}

test('create wizard exposes step navigation with first-step guard', async () => {
  const user = userEvent.setup()
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter-API.*#1001/i })
  )

  const previous = wizardStepButton(/上一步|Previous/i)
  const next = wizardStepButton(/下一步|Next/i)

  // 第一步：上一步禁用，下一步可用。
  expect(previous.disabled).toBe(true)
  expect(next.disabled).toBe(false)
  expect(selectedTab(/Connection & Models|连接与模型/i)).toBe('true')

  await user.click(next)
  expect(selectedTab(/Prices & Pricing|价格与定价/i)).toBe('true')
  expect(previous.disabled).toBe(false)

  await user.click(previous)
  expect(selectedTab(/Connection & Models|连接与模型/i)).toBe('true')
  expect(previous.disabled).toBe(true)
})

test('edit wizard exposes the same step navigation after configuration loads', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    id: 4242,
    type: CHANNEL_TYPE_UTER_API,
    name: 'Uter-API existing',
    base_url: 'https://uter.api.example',
    key: 'sk-existing',
  })
  mocks = setupWizardApiMocks({ editingRow: row })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Uter-API existing')

  const previous = wizardStepButton(/上一步|Previous/i)
  const next = wizardStepButton(/下一步|Next/i)
  expect(previous.disabled).toBe(true)
  expect(next.disabled).toBe(false)

  await user.click(next)
  expect(selectedTab(/Prices & Pricing|价格与定价/i)).toBe('true')
  expect(previous.disabled).toBe(false)
})
