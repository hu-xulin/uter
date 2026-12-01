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

async function openOpenAiWizard(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: 'OpenAI Type #1' })
  )
}

test('新建渠道的“配置价格”步骤展示真实批量定价控件，而非仅占位文案', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)

  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))

  // 回归点：创建态此前只显示一句占位说明，批量定价/价格维度等配置项全部消失。
  expect(await screen.findByText('Batch pricing')).toBeVisible()
  expect(screen.getByText('Price basis')).toBeVisible()
  expect(screen.getByText('2. Price dimensions')).toBeVisible()
  // 自动完成的说明仍保留，但不是唯一内容。
  expect(screen.getByText('Pricing completes automatically')).toBeVisible()
})

test('新建渠道的“自动更新”步骤展示真实定时设置控件，而非仅占位文案', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)

  await user.click(screen.getByRole('tab', { name: /Automatic updates/ }))

  // 回归点：创建态此前只显示“先创建渠道”占位，定时/启停/立即更新设置全部消失。
  expect(
    await screen.findByRole('button', { name: 'Save schedule' })
  ).toBeVisible()
  expect(screen.getByRole('button', { name: 'Update now' })).toBeVisible()
  expect(screen.getByText('Official price interval (minutes)')).toBeVisible()
  expect(screen.getByText('Channel price interval (minutes)')).toBeVisible()
})
