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

const previewRows = [
  {
    channel_id: 0,
    model_name: 'gpt-test',
    provider: 'openai',
    region: '',
    deployment_id: '',
    currency: 'USD',
    pricing_source: 'newapi:/api/pricing',
    pricing_status: 'official_only',
    pricing_version: '',
    price_supported: true,
    fetched_at: 1,
    updated_at: 1,
    stale: false,
    fetched_age_hours: 0,
    official: {
      currency: 'USD',
      unit: 'per_1m_token',
      tiers: [
        {
          range_name: 'base',
          unit: 'per_1m_token',
          input_per_million_usd: 10,
          output_per_million_usd: 50,
        },
      ],
      source: 'newapi:/api/pricing',
      fetched_at: 1,
    },
    upstream_quote: {
      price_basis: 'CHANNEL_DISCOUNT',
      currency: 'USD',
      unit: 'per_1m_token',
      input_per_million_usd: 25,
      output_per_million_usd: 125,
      source: 'channel-discount',
    },
  },
]

beforeEach(() => {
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
    if (url === '/api/channel/price-preview') {
      return { data: { success: true, data: { items: previewRows } } }
    }
    return { data: { success: true, data: { created: 1 } } }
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

function expectNoDraft() {
  expect(postCalls('/api/channel/draft')).toHaveLength(0)
  expect(postCalls('/api/channel/99/uterapi/price-preview/seed')).toHaveLength(0)
}

async function selectProvider(
  user: ReturnType<typeof userEvent.setup>,
  name: RegExp
) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(await screen.findByRole('option', { name }))
}

async function openOpenAiWizard(
  user: ReturnType<typeof userEvent.setup>,
  options: { enterModels?: boolean } = {}
) {
  await selectProvider(user, /OpenAI Type #1/)
  if (options.enterModels !== false) {
    await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  }
}

async function openUterApiWizard(
  user: ReturnType<typeof userEvent.setup>,
  options: { enterModels?: boolean } = {}
) {
  await selectProvider(user, /Uter\.api.*#64/i)
  if (options.enterModels !== false) {
    await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  }
}

async function fillConnectionAndModels(
  user: ReturnType<typeof userEvent.setup>,
  keyLabel: string,
  modelName: string
) {
  fireEvent.change(screen.getByLabelText(keyLabel), {
    target: { value: 'test-key' },
  })
  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  await user.type(
    screen.getByRole('combobox', {
      name: 'Select models or add custom ones',
    }),
    `${modelName}{enter}`
  )
}

async function submitWizard(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole('tab', { name: /Other settings/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))
}

test('连接步骤选择类型不建草稿，也不触发任何写请求', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })

  expectNoDraft()
  expect(mocks.postSpy).not.toHaveBeenCalled()
  expect(mocks.putSpy).not.toHaveBeenCalled()
  expect(mocks.deleteSpy).not.toHaveBeenCalled()
})

test('逐步骤走完创建向导全程零落库', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })

  for (const tab of [
    'Fetch models',
    'Fetch prices',
    'Configure prices',
    'Automatic updates',
    'Other settings',
  ]) {
    await user.click(screen.getByRole('tab', { name: new RegExp(tab) }))
  }

  expectNoDraft()
  expect(postCalls('/api/channel/99/upstream/prices/sync')).toHaveLength(0)
  expect(mocks.putSpy).not.toHaveBeenCalled()
  expect(mocks.deleteSpy).not.toHaveBeenCalled()
})

test('获取价格步骤用只读预览展示官方价、渠道价和渠道折扣', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })
  await fillConnectionAndModels(user, 'API Key *', 'gpt-test')
  await user.click(screen.getByRole('tab', { name: /Fetch prices/ }))

  await waitFor(() =>
    expect(postCalls('/api/channel/price-preview')).toHaveLength(1)
  )
  expect(screen.getByText('Official price')).toBeVisible()
  expect(screen.getByText('Channel price')).toBeVisible()
  expect(screen.getByText('Channel discount')).toBeVisible()
  expect(screen.getAllByText('gpt-test').length).toBeGreaterThan(0)
  expectNoDraft()
})

test('价格预览请求携带类型、密钥和模型，但不写任何渠道', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })
  fireEvent.change(screen.getByLabelText('API Key *'), {
    target: { value: 'test-key' },
  })
  fireEvent.change(screen.getByLabelText('Base URL'), {
    target: { value: 'https://preview.example' },
  })
  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  await user.type(
    screen.getByRole('combobox', {
      name: 'Select models or add custom ones',
    }),
    'gpt-test{enter}'
  )
  await user.click(screen.getByRole('tab', { name: /Fetch prices/ }))

  await waitFor(() =>
    expect(postCalls('/api/channel/price-preview')).toHaveLength(1)
  )
  const body = postCalls('/api/channel/price-preview')[0][1] as Record<
    string,
    unknown
  >
  expect(body).toMatchObject({
    key: 'test-key',
    base_url: 'https://preview.example',
    models: ['gpt-test'],
  })
  expect(body.type).toBe(1)
  expectNoDraft()
})

test('点击 Create Channel 后才建草稿并原地发布', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })
  await fillConnectionAndModels(user, 'API Key *', 'gpt-test')
  await submitWizard(user)

  await waitFor(() => expect(postCalls('/api/channel/draft')).toHaveLength(1))
  const body = postCalls('/api/channel/draft')[0][1] as Record<string, unknown>
  expect(typeof body.idempotency_key).toBe('string')
  expect((body.idempotency_key as string).length).toBeGreaterThan(0)
  await waitFor(() =>
    expect(postCalls('/api/channel/draft/99/publish')).toHaveLength(1)
  )
  await waitFor(() =>
    expect(toast.success).toHaveBeenCalledWith('Channel created successfully')
  )
})

test('配置价格步骤的 Apply 先暂存，提交后才重算价格', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })
  await fillConnectionAndModels(user, 'API Key *', 'gpt-test')
  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))
  await screen.findByText('Batch pricing')
  await user.click(screen.getByRole('button', { name: 'Apply' }))

  await waitFor(() =>
    expect(toast.success).toHaveBeenCalledWith(
      'Pricing rule staged; it is applied when you save the channel'
    )
  )
  expect(postCalls('/api/channel/99/model_pricing/batch')).toHaveLength(0)
  await submitWizard(user)
  await waitFor(() =>
    expect(postCalls('/api/channel/99/model_pricing/batch')).toHaveLength(1)
  )
})

test('自动更新步骤在向导内只暂存计划且 Update now 禁用', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user, { enterModels: false })
  await user.click(screen.getByRole('tab', { name: /Automatic updates/ }))

  expect(
    await screen.findByRole('button', { name: 'Stage cadence' })
  ).toBeVisible()
  expect(
    (screen.getByRole('button', { name: 'Update now' }) as HTMLButtonElement)
      .disabled
  ).toBe(true)
  expect(mocks.putSpy).not.toHaveBeenCalled()
})

test('创建提交时先同步价格和暂存规则，再发布草稿', async () => {
  const user = userEvent.setup()
  const order: string[] = []
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel/draft') {
      order.push('draft')
      return { data: { success: true, data: { id: 99 } } }
    }
    if (url === '/api/channel/price-preview') {
      return { data: { success: true, data: { items: previewRows } } }
    }
    if (url === '/api/channel/99/upstream/prices/sync') order.push('sync')
    if (url === '/api/channel/draft/99/publish') order.push('publish')
    return { data: { success: true, data: { created: 1 } } }
  })
  mocks.putSpy.mockImplementation(async (url: string) => {
    order.push(url)
    return { data: { success: true } }
  })

  await openOpenAiWizard(user, { enterModels: false })
  await fillConnectionAndModels(user, 'API Key *', 'gpt-test')
  await user.click(screen.getByRole('tab', { name: /Configure prices/ }))
  await screen.findByText('Batch pricing')
  await user.click(screen.getByRole('tab', { name: /Automatic updates/ }))
  await screen.findByRole('button', { name: 'Stage cadence' })
  await submitWizard(user)

  await waitFor(() => expect(order).toContain('publish'))
  expect(order).toEqual([
    'draft',
    'sync',
    '/api/channel/99/model_pricing/batch_config',
    '/api/channel/99/model_pricing/schedule',
    '/api/channel/',
    'publish',
  ])
})

test('提交后同步失败保留草稿，不发布也不删除', async () => {
  const user = userEvent.setup()
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel/draft') {
      return { data: { success: true, data: { id: 99 } } }
    }
    if (url === '/api/channel/price-preview') {
      return { data: { success: true, data: { items: previewRows } } }
    }
    if (url === '/api/channel/99/upstream/prices/sync') {
      throw new Error('sync unavailable')
    }
    return { data: { success: true, data: { created: 1 } } }
  })

  await openOpenAiWizard(user, { enterModels: false })
  await fillConnectionAndModels(user, 'API Key *', 'gpt-test')
  await submitWizard(user)

  await waitFor(() =>
    expect(toast.error).toHaveBeenCalledWith('sync unavailable')
  )
  expect(postCalls('/api/channel/draft')).toHaveLength(1)
  expect(postCalls('/api/channel/draft/99/publish')).toHaveLength(0)
  expect(mocks.deleteSpy).not.toHaveBeenCalled()
})

test('未提交就取消向导不产生任何草稿回收删除', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)
  await user.click(screen.getByRole('tab', { name: /Fetch prices/ }))
  await user.keyboard('{Escape}')

  expectNoDraft()
  expect(mocks.deleteSpy).not.toHaveBeenCalled()
})

test('取消后重开向导不复用草稿，因为从未创建过草稿', async () => {
  const user = userEvent.setup()
  await openOpenAiWizard(user)
  await user.keyboard('{Escape}')

  await user.click(screen.getByRole('button', { name: 'Open channel' }))
  await user.click(await screen.findByRole('option', { name: 'OpenAI Type #1' }))
  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))

  expectNoDraft()
  expect(mocks.deleteSpy).not.toHaveBeenCalled()
})

test('Uter.api 走专用批量端点，创建全程不建草稿也不删渠道', async () => {
  const user = userEvent.setup()
  const order: string[] = []
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel/draft') {
      return { data: { success: true, data: { id: 99 } } }
    }
    if (url === '/api/channel/price-preview') {
      return { data: { success: true, data: { items: previewRows } } }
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
  await openUterApiWizard(user, { enterModels: false })
  await user.click(screen.getByRole('combobox', { name: 'Group' }))
  await user.click(
    await screen.findByRole('option', { name: 'Claude Standard' })
  )
  fireEvent.change(screen.getByLabelText('API keys'), {
    target: { value: 'test-key' },
  })
  await submitWizard(user)

  await waitFor(() =>
    expect(toast.success).toHaveBeenCalledWith('Uter.api channel created')
  )
  expect(order).toEqual(['pricing'])
  expectNoDraft()
  expect(mocks.deleteSpy).not.toHaveBeenCalled()
})

test('Uter.api 在获取价格步骤用只读端点，不产生 seed 落库', async () => {
  mocks = setupWizardApiMocks({
    extraGet: (url) => {
      if (
        typeof url === 'string' &&
        url.startsWith('/api/channel/fetch_models/')
      ) {
        return ['seed-model-a']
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
    if (url === '/api/channel/price-preview') {
      return { data: { success: true, data: { items: previewRows } } }
    }
    return { data: { success: true, data: { created: 1 } } }
  })

  const user = userEvent.setup()
  await selectProvider(user, /Uter\.api.*#64/i)
  await user.click(screen.getByRole('combobox', { name: 'Group' }))
  await user.click(
    await screen.findByRole('option', { name: 'Claude Standard' })
  )
  await user.click(screen.getByRole('tab', { name: /Fetch models/ }))
  await user.type(
    screen.getByRole('combobox', {
      name: 'Select models or add custom ones',
    }),
    'seed-model-a{enter}'
  )
  await user.click(screen.getByRole('tab', { name: /Fetch prices/ }))

  await waitFor(() =>
    expect(postCalls('/api/channel/price-preview')).toHaveLength(1)
  )
  const body = postCalls('/api/channel/price-preview')[0][1] as Record<
    string,
    unknown
  >
  expect(body).toMatchObject({ group: 'Claude-max' })
  expect(postCalls('/api/channel/99/uterapi/price-preview/seed')).toHaveLength(0)
  expectNoDraft()
})
