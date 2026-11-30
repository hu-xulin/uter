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

// The automatic draft provisioning is intentionally gated behind the runtime
// flag so ordinary wizard tests can drive each step explicitly. This suite
// turns it on to verify the production behaviour end-to-end.
beforeEach(() => {
  vi.stubEnv('NODE_ENV', 'production')
  mocks = setupWizardApiMocks({
    extraGet: (url) => {
      if (typeof url === 'string' && url.includes('/model_pricing/schedule')) {
        return { enabled: false }
      }
      return undefined
    },
  })
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel/draft') {
      return { data: { success: true, data: { id: 99 } } }
    }
    return { data: { success: true, data: { created: 1 } } }
  })
})

afterEach(() => {
  cleanup()
  mocks.client.clear()
  useAuthStore.setState({ auth: wizardOriginalAuth })
  vi.unstubAllEnvs()
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

async function openOpenAiWizard(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: 'OpenAI Type #1' })
  )
}

function expectOneDraftCall() {
  const draftCalls = mocks.postSpy.mock.calls.filter(
    (call: unknown[]) => call[0] === '/api/channel/draft'
  )
  expect(draftCalls).toHaveLength(1)
}

test('选定渠道类型后自动创建草稿渠道，仅创建一次', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)

  await waitFor(() => {
    expectOneDraftCall()
  })
})

test('自动创建的草稿请求携带非空幂等键（跨刷新重试可复用草稿）', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)

  await waitFor(() => {
    expectOneDraftCall()
  })
  const draftCall = mocks.postSpy.mock.calls.find(
    (call: unknown[]) => call[0] === '/api/channel/draft'
  )
  expect(draftCall).toBeDefined()
  const body = draftCall?.[1] as Record<string, unknown>
  expect(typeof body.idempotency_key).toBe('string')
  expect((body.idempotency_key as string).length).toBeGreaterThan(0)
})

test('草稿就绪后自动更新步骤的定时控件可编辑', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)

  await waitFor(() => {
    expectOneDraftCall()
  })

  await user.click(screen.getByRole('tab', { name: /Automatic updates/ }))
  const saveSchedule = await screen.findByRole('button', {
    name: 'Save schedule',
  })
  expect(saveSchedule).toBeVisible()
  expect((saveSchedule as HTMLButtonElement).disabled).toBe(false)
  expect(
    (
      screen.getByRole('button', {
        name: 'Update now',
      }) as HTMLButtonElement
    ).disabled
  ).toBe(false)
})

test('草稿就绪后配置价格步骤的批量定价控件可编辑', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)

  await waitFor(() => {
    expectOneDraftCall()
  })

  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))
  await screen.findByText('Batch pricing')
  // 草稿就绪后手动创建草稿按钮消失，批量定价 Apply/Preview 可用。
  expect(
    screen.queryByRole('button', { name: 'Create draft channel' })
  ).toBeNull()
  expect(
    (screen.getByRole('button', { name: 'Apply' }) as HTMLButtonElement)
      .disabled
  ).toBe(false)
  expect(
    (screen.getByRole('button', { name: 'Preview' }) as HTMLButtonElement)
      .disabled
  ).toBe(false)
})

async function openUterApiWizard(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter\.api.*#64/i })
  )
}

test('Uter.api 选类型后自动建草稿，配置价格步骤显示完整批量定价控件', async () => {
  const user = userEvent.setup()
  await openUterApiWizard(user)

  await waitFor(() => {
    expectOneDraftCall()
  })

  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))
  await screen.findByText('Batch pricing')
  expect(
    (screen.getByRole('button', { name: 'Apply' }) as HTMLButtonElement)
      .disabled
  ).toBe(false)
})

test('Uter.api 草稿选定分组和模型后落库预览价格，使批量定价有可更新行', async () => {
  mocks = setupWizardApiMocks({
    extraGet: (url) => {
      if (
        typeof url === 'string' &&
        url.startsWith('/api/channel/fetch_models/')
      ) {
        return ['seed-model-a', 'seed-model-b']
      }
      if (typeof url === 'string' && url.includes('/model_pricing/schedule')) {
        return { enabled: false }
      }
      return undefined
    },
  })
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel/draft') {
      return { data: { success: true, data: { id: 99 } } }
    }
    if (url.includes('/uterapi/price-preview/seed')) {
      return {
        data: {
          success: true,
          data: { channel_id: 99, seeded: 2 },
        },
      }
    }
    return { data: { success: true, data: { created: 1 } } }
  })

  const user = userEvent.setup()
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter\.api.*#64/i })
  )
  await waitFor(() => {
    expectOneDraftCall()
  })

  await user.click(screen.getByRole('combobox', { name: 'Group' }))
  await user.click(await screen.findByRole('option', { name: 'Claude Standard' }))

  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  const modelsInput = screen.getByRole('combobox', {
    name: 'Select models or add custom ones',
  })
  await user.type(modelsInput, 'seed-model-a{enter}')
  await user.type(modelsInput, 'seed-model-b{enter}')

  await waitFor(() => {
    const seedCalls = mocks.postSpy.mock.calls.filter(
      (call: unknown[]) =>
        typeof call[0] === 'string' &&
        call[0] === '/api/channel/99/uterapi/price-preview/seed'
    )
    expect(seedCalls.length).toBe(1)
    expect(seedCalls[0][1]).toMatchObject({ group: 'Claude-max' })
  })
})

test('Uter.api 自动更新步骤显示完整定时控件且可编辑', async () => {
  const user = userEvent.setup()
  await openUterApiWizard(user)

  await waitFor(() => {
    expectOneDraftCall()
  })

  await user.click(screen.getByRole('tab', { name: /Automatic updates/ }))
  const saveSchedule = await screen.findByRole('button', {
    name: 'Save schedule',
  })
  expect((saveSchedule as HTMLButtonElement).disabled).toBe(false)
})
