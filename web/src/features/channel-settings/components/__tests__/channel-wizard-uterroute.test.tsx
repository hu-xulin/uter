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

import { CHANNEL_TYPE_UTER_ROUTE } from '../../constants'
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

async function pickUterRoute(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter-Router.*#1002/i })
  )
}

// ── 创建态：四步与专属面板 ─────────────────────────────────────

test('Uter-Router 创建向导四步中，Connection & Models 显示专属面板而非通用模型同步', async () => {
  const user = userEvent.setup()
  await pickUterRoute(user)

  expect(screen.getAllByRole('tab')).toHaveLength(6)
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  // The catalogue panel owns model discovery for this provider.
  expect(
    await screen.findByRole('button', { name: /Sync Uter-Router catalog/ })
  ).toBeVisible()
  expect(
    screen.queryByRole('button', { name: /Sync model information/ })
  ).toBeNull()
})

test('Uter-Router 创建态确认页未创建渠道时也展示价格复核表头', async () => {
  const user = userEvent.setup()
  await pickUterRoute(user)
  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await screen.findByRole('tabpanel', { name: /Other & Confirm/ })

  expect(screen.getByText('Price review')).toBeVisible()
  expect(
    screen.getByText('Create a draft channel to fetch prices.')
  ).toBeVisible()
  for (const header of [
    'Model',
    'Channel original price',
    'Channel sale price',
    'Channel discount',
    'Uter original price',
    'Uter sale price',
    'Uter discount',
  ]) {
    expect(screen.getByText(header)).toBeVisible()
  }
})

test('Uter-Router 连接与模型步骤在用户分组上方显示镜像模式开关', async () => {
  const user = userEvent.setup()
  await pickUterRoute(user)
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))

  // 镜像开关必须出现在用户分组字段之前（分组是必填多选）。
  const mirror = await screen.findByRole('switch', {
    name: 'Uter-Router mirror mode',
  })
  const groups = await screen.findByText('Groups')
  expect(
    mirror.compareDocumentPosition(groups) & Node.DOCUMENT_POSITION_FOLLOWING
  ).toBeTruthy()
})

test.each([
  { name: '默认开启', toggle: false, expected: true },
  { name: '手工关闭', toggle: true, expected: false },
])(
  'Uter-Router 创建态$name，提交时用新渠道 id 写入对应状态',
  async ({ toggle, expected }) => {
    const user = userEvent.setup()
    mocks.postSpy.mockImplementation(async (url: string, body?: unknown) => {
      if (url === '/api/channel-setting/fetch_models') {
        return { data: { success: true, data: ['router-model'] } } as never
      }
      if (url === '/api/channel-setting/uterapi') {
        return {
          data: {
            success: true,
            data: {
              created: 1,
              channels: [{ channel_id: 77, name: 'Uter-Router', type: 1002 }],
            },
          },
        } as never
      }
      if (url === '/api/ratio_sync/uterroute/mirror-mode') {
        const enabled = (body as { enabled?: boolean })?.enabled
        return {
          data: { success: true, mirror_mode: enabled === true },
        } as never
      }
      return { data: { success: true, data: {} } } as never
    })

    await pickUterRoute(user)
    await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
    const mirrorSwitch = screen.getByRole('switch', {
      name: 'Uter-Router mirror mode',
    })
    // 默认开启：初始为选中；拨动一次即手工关闭。
    expect(mirrorSwitch).toHaveAttribute('aria-checked', 'true')
    if (toggle) await user.click(mirrorSwitch)
    await user.click(
      screen.getByRole('button', { name: /Fetch from Upstream/ })
    )
    await user.click(
      await screen.findByRole('checkbox', { name: 'router-model' })
    )
    await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
    await user.click(screen.getByRole('button', { name: 'Create Channel' }))

    await waitFor(() =>
      expect(mocks.postSpy).toHaveBeenCalledWith(
        '/api/ratio_sync/uterroute/mirror-mode',
        { channel_id: 77, enabled: expected }
      )
    )
  }
)

test('Uter-Router 创建态显示凭证分组、密钥形式与逐行掩码', async () => {
  const user = userEvent.setup()
  await pickUterRoute(user)

  expect(
    await screen.findByText(
      /Credential group: Uter Select\. Key format: multi-line, one key per line; a single key occupies one line\./
    )
  ).toBeVisible()
  // 已存密钥直接回显在密钥输入框里，且不再带排序序号。
  const keyField = screen.getByPlaceholderText(
    (_, element) =>
      element?.getAttribute('placeholder') ===
      'route-key****one\nroute-key****two'
  )
  expect(keyField).toBeVisible()
  const hint = await screen.findByTestId('uterroute-saved-key-hint')
  expect(hint.textContent).toBe(
    'Leave empty to use the Uter-Router key saved in System Settings'
  )
})

test('Uter-Router 创建态默认添加模式跟随渠道管理里保存的多密钥配置', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({
    extraGet: (url) => {
      if (url === '/api/option/') {
        return [
          {
            key: 'ChannelProviderCredentialMasks',
            value: JSON.stringify({
              featured: {
                slots: [
                  {
                    id: 'slot-route',
                    api_key: 'route-key****one\nroute-key****two',
                  },
                ],
              },
            }),
          },
          {
            key: 'channel_provider.featured.credential_slots',
            value: JSON.stringify([
              { id: 'slot-route', group: 'default', mode: 'multi_to_single' },
            ]),
          },
        ]
      }
      return undefined
    },
  })
  await pickUterRoute(user)

  // 渠道管理里优特-Router 保存的是多密钥模式，创建向导必须默认选中多密钥，
  // 而不是永远落回单密钥。
  await waitFor(() =>
    expect(
      screen.getByRole('combobox', { name: 'Add Mode' }).textContent
    ).toContain('Multi-Key Mode (multiple keys, one channel)')
  )
})

test('Uter-Router 创建态默认添加模式保持单密钥时不被系统设置改写', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({
    extraGet: (url) => {
      if (url === '/api/option/') {
        return [
          {
            key: 'ChannelProviderCredentialMasks',
            value: JSON.stringify({
              featured: {
                slots: [{ id: 'slot-route', api_key: 'route-key****one' }],
              },
            }),
          },
          {
            key: 'channel_provider.featured.credential_slots',
            value: JSON.stringify([
              { id: 'slot-route', group: 'default', mode: 'single' },
            ]),
          },
        ]
      }
      return undefined
    },
  })
  await pickUterRoute(user)

  await waitFor(() =>
    expect(
      screen.getByRole('combobox', { name: 'Add Mode' }).textContent
    ).toContain('Single Key')
  )
})

test('Uter-Router 向导不再展示 Fetch prices 独立步骤，价格控件在价格与定价步骤', async () => {
  const user = userEvent.setup()
  await pickUterRoute(user)

  expect(screen.queryByRole('tab', { name: /Fetch prices/ })).toBeNull()
  await user.click(screen.getByRole('tab', { name: /Prices & Pricing/ }))
  expect(screen.getByRole('group', { name: 'Channel pricing' })).toBeVisible()
  expect(
    screen.queryByText(
      'Fetch prices, configure pricing rules and automatic updates in Model Settings → Sync pricing, after the channel is created.'
    )
  ).toBeNull()
})

// ── 草稿：channelId 只在最后一步创建，获取模型/价格阶段不建草稿 ──

test('Uter-Router 无草稿时不显示 Prepare draft channel，也不会提前建草稿', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({
    // No draft exists: snapshot unsynced and endpoint resolves.
    uterRouteSnapshot: { synced: false },
  })
  await pickUterRoute(user)
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))

  // 回归：Uter-Router 参考 Uter-API，创建向导在按下 Create 前不落草稿渠道。
  // 面板只提示草稿会自动创建，不得再提供手动 Prepare draft 按钮提前建渠道。
  expect(
    screen.queryByText(
      /Prices are read from the Uter-Router catalog before the real channel is created/
    )
  ).toBeNull()
  expect(
    screen.queryByRole('button', { name: 'Prepare draft channel' })
  ).toBeNull()
  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/channel-setting/draft',
    expect.anything(),
    expect.anything()
  )
})

test('Uter-Router 创建态可选择多密钥模式与策略，且切换步骤不提前创建草稿', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({
    // No draft exists; the wizard must not create one before the final Create.
    uterRouteSnapshot: { synced: false },
  })
  mocks.postSpy.mockResolvedValue({
    data: { success: true, data: { id: 77 } },
  } as never)

  await pickUterRoute(user)
  await user.click(screen.getByRole('combobox', { name: 'Add Mode' }))
  await user.click(
    await screen.findByRole('option', {
      name: 'Multi-Key Mode (multiple keys, one channel)',
    })
  )
  await user.click(screen.getByRole('combobox', { name: 'Multi-Key Strategy' }))
  await user.click(await screen.findByRole('option', { name: 'Polling' }))
  fireEvent.change(screen.getByLabelText(/API Key/), {
    target: { value: 'route-key-a\nroute-key-b' },
  })

  // 多密钥配置是本地表单状态：切换四步中的任意步骤都不得落草稿。
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await screen.findByRole('tabpanel', { name: /Other & Confirm/ })
  expect(
    screen.queryByRole('button', { name: 'Prepare draft channel' })
  ).toBeNull()
  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/channel-setting/draft',
    expect.anything(),
    expect.anything()
  )
})

test('Uter-Router 创建态反复切换步骤不会重复触发草稿 API', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({ uterRouteSnapshot: { synced: false } })
  await pickUterRoute(user)
  for (const step of [
    /Connection & Models/,
    /Routing & Mapping/,
    /Request & Response/,
    /Other & Confirm/,
    /Connection & Models/,
  ]) {
    await user.click(screen.getByRole('tab', { name: step }))
  }
  await waitFor(() =>
    expect(mocks.postSpy).not.toHaveBeenCalledWith(
      '/api/channel-setting/draft',
      expect.anything(),
      expect.anything()
    )
  )
})

test('Uter-Router 切换向导步骤后保留手填的 Base URL', async () => {
  const user = userEvent.setup()
  await pickUterRoute(user)
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))

  const baseUrlInput = await screen.findByLabelText('Base URL')
  await user.clear(baseUrlInput)
  await user.type(baseUrlInput, 'https://router-manual.example.com')

  for (const step of [
    /Routing & Mapping/,
    /Request & Response/,
    /Other & Confirm/,
    /Connection & Models/,
  ]) {
    await user.click(screen.getByRole('tab', { name: step }))
  }

  await waitFor(() =>
    expect(screen.getByLabelText('Base URL')).toHaveValue(
      'https://router-manual.example.com'
    )
  )
})

test('Uter-Router 最终提交直接创建真实渠道，不生成草稿', async () => {
  const user = userEvent.setup()
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel-setting/fetch_models') {
      return { data: { success: true, data: ['router-model'] } } as never
    }
    if (url === '/api/channel-setting/uterapi') {
      return {
        data: {
          success: true,
          data: {
            created: 1,
            channels: [{ channel_id: 77, name: 'Uter-Router', type: 1002 }],
          },
        },
      } as never
    }
    return { data: { success: true, data: {} } } as never
  })

  await pickUterRoute(user)
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await user.click(screen.getByRole('button', { name: /Fetch from Upstream/ }))
  await user.click(
    await screen.findByRole('checkbox', { name: 'router-model' })
  )
  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(mocks.postSpy).toHaveBeenCalledWith(
      '/api/channel-setting/uterapi',
      expect.objectContaining({ type: CHANNEL_TYPE_UTER_ROUTE }),
      expect.anything()
    )
  )
  expect(
    mocks.postSpy.mock.calls.filter(
      (call: unknown[]) => call[0] === '/api/channel-setting/draft'
    )
  ).toHaveLength(0)
})

// ── 同步：目录同步失败与成功 ────────────────────────────────────

test('Uter-Router 编辑态目录同步失败时展示错误 toast', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_ROUTE,
    name: 'Uter-Router existing',
    base_url: 'https://route.example.com',
    key: 'sk-existing',
  })
  mocks = setupWizardApiMocks({
    editingRow: row,
    uterRouteSnapshot: {
      synced: true,
      summary: {
        models: 1,
        groups: 1,
        pricing_version: 'v1',
        fetched_at: 'now',
        price_basis: 'ratio',
      },
      models: [],
      discount_groups: ['default', 'vip'],
      discount_group: 'default',
    },
  })
  mocks.postSpy.mockRejectedValue(new Error('catalog down'))
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Uter-Router existing')
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))

  await user.click(
    await screen.findByRole('button', { name: /Sync Uter-Router catalog/ })
  )
  await waitFor(() => expect(toast.error).toHaveBeenCalledWith('catalog down'))
})

test('Uter-Router 编辑态切换折扣组按新组重新同步', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_ROUTE,
    name: 'Uter-Router existing',
    base_url: 'https://route.example.com',
    key: 'sk-existing',
  })
  mocks = setupWizardApiMocks({
    editingRow: row,
    uterRouteSnapshot: {
      synced: true,
      summary: {
        models: 1,
        groups: 1,
        pricing_version: 'v1',
        fetched_at: 'now',
        price_basis: 'ratio',
      },
      models: [],
      discount_groups: ['default', 'vip'],
      discount_group: 'default',
    },
  })
  mocks.postSpy.mockResolvedValue({
    data: {
      success: true,
      data: {
        channel_pricing_written: 1,
        discount_groups: ['default', 'vip'],
        discount_group: 'vip',
        models: 1,
        groups: 1,
        pricing_version: 'v1',
        fetched_at: 'now',
        price_basis: 'ratio',
      },
    },
  } as never)
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Uter-Router existing')
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))

  await user.click(
    await screen.findByRole('combobox', { name: 'Discount group' })
  )
  await user.click(await screen.findByRole('option', { name: 'vip' }))

  await waitFor(() =>
    expect(mocks.postSpy).toHaveBeenCalledWith(
      '/api/upstream/uterroute/sync',
      expect.objectContaining({ channel_id: 42, discount_group: 'vip' })
    )
  )
})

// ── 端点异常：仍可进入向导 ─────────────────────────────────────

test('Uter-Router endpoint 查询失败时仍可进入向导', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({ uterRouteEndpoint: null })
  await pickUterRoute(user)

  expect(screen.queryByRole('button', { name: 'Change provider' })).toBeNull()
  expect(
    document.querySelector('[data-slot="channel-provider-display"]')
  ).toHaveTextContent('Uter-Router')
  expect(screen.getAllByRole('tab')).toHaveLength(6)
})

// ── 编辑态：type 1002 不自动建草稿，面板无 Prepare ────────────────

test('Uter-Router 编辑态显示专属面板但没有 Prepare draft，且不自动建草稿', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_ROUTE,
    name: 'Uter-Router existing',
    base_url: 'https://route.example.com',
    key: 'sk-existing',
  })
  mocks = setupWizardApiMocks({ editingRow: row })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Uter-Router existing')
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))

  expect(
    await screen.findByRole('button', { name: /Sync Uter-Router catalog/ })
  ).toBeVisible()
  expect(
    screen.queryByRole('button', { name: 'Prepare draft channel' })
  ).toBeNull()
  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/channel-setting/draft',
    expect.anything()
  )
})
