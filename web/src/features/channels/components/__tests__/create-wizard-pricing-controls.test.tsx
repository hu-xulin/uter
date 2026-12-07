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
    await screen.findByRole('option', { name: /Uter-API.*#64/i })
  )
  await screen.findByRole('tab', { name: /Configure prices/ })
}

test('新建渠道的“配置价格”步骤展示真实批量定价控件，而非仅占位文案', async () => {
  const user = userEvent.setup()
  await openUterApiWizard(user)

  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))

  // 回归点：创建态此前只显示一句占位说明，批量定价/价格维度等配置项全部消失。
  expect(await screen.findByText('Batch pricing')).toBeVisible()
  expect(screen.getByText('Price basis')).toBeVisible()
  expect(screen.getByText('2. Price dimensions')).toBeVisible()
  // 规则不再静默自动落库，而是随渠道创建一并保存。
  expect(screen.getByText('Pricing is saved with the channel')).toBeVisible()
})

test('新建渠道的“自动更新”步骤展示真实定时设置控件，而非仅占位文案', async () => {
  const user = userEvent.setup()
  await openUterApiWizard(user)

  await user.click(screen.getByRole('tab', { name: /Automatic updates/ }))

  // 回归点：创建态仍展示完整定时控件，但没有渠道行可写，按钮改为暂存并
  // 随「创建渠道」一起落库；Update now 必须禁用，不能触发无渠道的立即同步。
  expect(
    await screen.findByRole('button', { name: 'Stage cadence' })
  ).toBeVisible()
  const updateNow = screen.getByRole('button', { name: 'Update now' })
  expect(updateNow).toBeVisible()
  expect((updateNow as HTMLButtonElement).disabled).toBe(true)
  expect(screen.getByText('Official price interval (minutes)')).toBeVisible()
  expect(screen.getByText('Channel price interval (minutes)')).toBeVisible()
})

test('确认步骤展示真实定价规则摘要，而不是固定显示“未配置”', async () => {
  const user = userEvent.setup()
  await openUterApiWizard(user)

  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))
  await user.click(screen.getByRole('combobox', { name: 'Price basis' }))
  await user.click(
    await screen.findByRole('option', { name: 'Uter official price' })
  )
  const valueInput = screen.getByRole('textbox', { name: 'Value' })
  await user.clear(valueInput)
  await user.type(valueInput, '0.3')

  await user.click(screen.getByRole('tab', { name: /Other settings/ }))

  // 回归点：创建流程里渠道 ID 在点「创建渠道」之前恒为空，历史实现用
  // `effectiveChannelId ? 已配置 : 未配置` 判断，导致运营配好规则后确认页
  // 仍显示「未配置」，误判规则没生效。确认页必须回显真实规则摘要。
  expect(screen.queryByText('Not configured')).not.toBeInTheDocument()
  expect(
    await screen.findByText(/Uter official price · Fixed multiplier · 0\.3/)
  ).toBeVisible()
})
