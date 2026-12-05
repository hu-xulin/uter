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
import { toast } from 'sonner'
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

async function openOpenAiWizard(
  user: ReturnType<typeof userEvent.setup>,
  options: { enterModels?: boolean } = {}
) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: 'OpenAI Type #1' })
  )
  if (options.enterModels !== false) {
    await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  }
}

async function openUterApiWizard(
  user: ReturnType<typeof userEvent.setup>,
  options: { enterModels?: boolean } = {}
) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter\.api.*#64/i })
  )
  if (options.enterModels !== false) {
    await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  }
}

function expectOneDraftCall() {
  const draftCalls = mocks.postSpy.mock.calls.filter(
    (call: unknown[]) => call[0] === '/api/channel/draft'
  )
  expect(draftCalls).toHaveLength(1)
}

test('仅进入模型步骤后创建草稿，连接步骤选类型不落库', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })
  // 草稿是渠道级定价的载体。停留在连接步骤时落库只会产生无 key / 无模型 /
  // 无 base_url 的空草稿，取消向导后要等 24h 过期清理才消失。
  expect(
    mocks.postSpy.mock.calls.filter(
      (call: unknown[]) => call[0] === '/api/channel/draft'
    )
  ).toHaveLength(0)

  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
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

  await user.click(screen.getByRole('combobox', { name: 'Group' }))
  await user.click(
    await screen.findByRole('option', { name: 'Claude Standard' })
  )

  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  await waitFor(() => {
    expectOneDraftCall()
  })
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

// Uter.api 的正式渠道由专用批量接口新插行，草稿不会被原地升级；若不回收，
// 每次成功创建都在渠道列表里留下一个残留行，直到 24h 过期清理才消失。
test('Uter.api 创建成功后回收向导草稿，渠道列表只剩正式渠道', async () => {
  const user = userEvent.setup()
  // 共享调用序列：草稿必须等新渠道的定价规则落库后才被删除。
  const order: string[] = []
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel/draft') {
      return { data: { success: true, data: { id: 99 } } }
    }
    if (url === '/api/channel/uterapi') {
      return {
        data: {
          success: true,
          data: {
            created: 1,
            channels: [
              {
                channel_id: 9100,
                name: 'Uter.api-Claude-kiro',
                group: 'Claude-kiro',
              },
            ],
          },
        },
      }
    }
    if (url === '/api/channel/9100/model_pricing/batch') order.push('pricing')
    return { data: { success: true, data: { created: 1 } } }
  })
  mocks.deleteSpy.mockImplementation(async () => {
    order.push('draft-delete')
    return { data: { success: true } } as never
  })

  await openUterApiWizard(user, { enterModels: false })
  await user.click(screen.getByRole('combobox', { name: 'Group' }))
  await user.click(
    await screen.findByRole('option', { name: 'Claude Standard' })
  )
  fireEvent.change(screen.getByLabelText('API keys'), {
    target: { value: 'sk-ok' },
  })
  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  await waitFor(() => expectOneDraftCall())

  await user.click(screen.getByRole('tab', { name: /Other settings/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(toast.success).toHaveBeenCalledWith('Uter.api channel created')
  )
  // 草稿是批量定价规则的载体，必须先把它复制到新渠道再删除。
  await waitFor(() => expect(order).toEqual(['pricing', 'draft-delete']))
  expect(mocks.deleteSpy).toHaveBeenCalledWith(
    '/api/channel/99',
    expect.anything()
  )
})

// 常规创建走 publish：草稿行原地升级为正式渠道，id 就是新渠道，删除会毁掉刚
// 建好的渠道。回收逻辑必须只针对没有被升级的草稿。
test('publish 原地升级草稿后不得删除该渠道', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })
  fireEvent.change(screen.getByLabelText('API Key *'), {
    target: { value: 'sk-ok' },
  })
  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  await waitFor(() => expectOneDraftCall())
  const modelsInput = screen.getByRole('combobox', {
    name: 'Select models or add custom ones',
  })
  await user.type(modelsInput, 'gpt-test{enter}')

  await user.click(screen.getByRole('tab', { name: /Other settings/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(mocks.postSpy).toHaveBeenCalledWith(
      '/api/channel/draft/99/publish',
      expect.anything(),
      expect.anything()
    )
  )
  await waitFor(() =>
    expect(toast.success).toHaveBeenCalledWith('Channel created successfully')
  )
  expect(mocks.deleteSpy).not.toHaveBeenCalled()
})

// 草稿是定价载体的内部行，不该在渠道列表里留下幽灵渠道。用户进入模型
// 步骤触发自动建草稿后直接取消向导，必须回收该草稿；否则每次放弃创建
// 都会残留一条禁用渠道，只能等 24h 过期清理或手动批量删除。
test('取消向导时回收自动创建的草稿，渠道列表不留幽灵渠道', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)
  await waitFor(() => expectOneDraftCall())

  // 未提交，按 Escape 关闭创建向导
  await user.keyboard('{Escape}')

  await waitFor(() => {
    expect(mocks.deleteSpy).toHaveBeenCalledWith(
      '/api/channel/99',
      expect.anything()
    )
  })
})

// 停留在连接步骤时尚未建草稿，关闭不应产生任何删除请求（避免误删
// 其他渠道或重复清理）。
test('未创建草稿时关闭向导不触发删除', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })
  expect(
    mocks.postSpy.mock.calls.filter(
      (call: unknown[]) => call[0] === '/api/channel/draft'
    )
  ).toHaveLength(0)

  await user.keyboard('{Escape}')

  expect(mocks.deleteSpy).not.toHaveBeenCalled()
})

// 取消按钮走 SheetClose，与 Escape 共用关闭路径；也必须回收草稿。
test('点击 Cancel 关闭向导同样回收自动创建的草稿', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)
  await waitFor(() => expectOneDraftCall())

  await user.click(screen.getByRole('button', { name: 'Cancel' }))

  await waitFor(() => {
    expect(mocks.deleteSpy).toHaveBeenCalledWith(
      '/api/channel/99',
      expect.anything()
    )
  })
})

// 取消后重开向导必须轮换幂等键，避免后端复用已经被删除的草稿 id；
// 同时旧草稿只能回收一次，不能因为重复关闭产生对同一 id 的多次删除。
test('取消后重开向导生成新的草稿，不复用已回收的 id', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)
  await waitFor(() => expectOneDraftCall())
  await user.keyboard('{Escape}')
  await waitFor(() => {
    expect(mocks.deleteSpy).toHaveBeenCalledWith(
      '/api/channel/99',
      expect.anything()
    )
  })

  // 重新打开并进入模型步骤
  await user.click(screen.getByRole('button', { name: 'Open channel' }))
  await user.click(await screen.findByRole('option', { name: 'OpenAI Type #1' }))
  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))

  await waitFor(() => {
    const draftCalls = mocks.postSpy.mock.calls.filter(
      (call: unknown[]) => call[0] === '/api/channel/draft'
    )
    expect(draftCalls).toHaveLength(2)
  })
  const draftCalls = mocks.postSpy.mock.calls.filter(
    (call: unknown[]) => call[0] === '/api/channel/draft'
  )
  const firstKey = (draftCalls[0][1] as Record<string, unknown>).idempotency_key
  const secondKey = (draftCalls[1][1] as Record<string, unknown>).idempotency_key
  expect(firstKey).toBeTruthy()
  expect(secondKey).toBeTruthy()
  expect(secondKey).not.toBe(firstKey)
})
