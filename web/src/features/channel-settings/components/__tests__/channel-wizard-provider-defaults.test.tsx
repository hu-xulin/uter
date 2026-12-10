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
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import {
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_BAILIAN,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_ROUTE,
} from '../../constants'
import { WizardHarness } from './wizard-harness'
import {
  makeEditingChannel,
  setupWizardApiMocks,
  wizardOriginalAuth,
  type WizardMockState,
} from './wizard-harness-data'

vi.setConfig({ testTimeout: 60_000 })

vi.mock('../drawers/sections/channel-model-weight-inline', () => ({
  ChannelModelWeightInline: () => null,
}))

type ProviderCase = {
  label: string
  channelType: number
  optionName: RegExp
  group: string
  apiUrl: string
  loginUrl: string
  username: string
  secret: string
}

const PROVIDER_CASES: ProviderCase[] = [
  {
    label: 'Uter-API',
    channelType: CHANNEL_TYPE_UTER_API,
    optionName: /Uter-API.*#1001/i,
    group: 'subscription',
    apiUrl: 'https://sub-api.example.com',
    loginUrl: 'https://sub-console.example.com',
    username: 'sub-user',
    secret: 'key-sub-value',
  },
  {
    label: 'Uter-Router',
    channelType: CHANNEL_TYPE_UTER_ROUTE,
    optionName: /Uter-Router.*#1002/i,
    group: 'featured',
    apiUrl: 'https://featured-api.example.com',
    loginUrl: 'https://featured-console.example.com',
    username: 'featured-user',
    secret: 'key-featured-value',
  },
  {
    label: 'Uter-Claude',
    channelType: CHANNEL_TYPE_UTER_CLAUDE,
    optionName: /Uter-Claude.*#1003/i,
    group: 'uterclaude',
    apiUrl: 'https://claude-api.example.com',
    loginUrl: 'https://claude-console.example.com',
    username: 'claude-user',
    secret: 'key-claude-value',
  },
  {
    label: 'Uter-GPT',
    channelType: CHANNEL_TYPE_UTER_GPT,
    optionName: /Uter-GPT.*#1004/i,
    group: 'utergpt',
    apiUrl: 'https://gpt-api.example.com',
    loginUrl: 'https://gpt-console.example.com',
    username: 'gpt-user',
    secret: 'key-gpt-value',
  },
  {
    label: 'Uter-Bailian',
    channelType: CHANNEL_TYPE_UTER_BAILIAN,
    optionName: /^Uter-Bailian\b/i,
    group: 'uterbailian',
    apiUrl: 'https://bailian-api.example.com',
    loginUrl: 'https://bailian-console.example.com',
    username: 'bailian-user',
    secret: 'key-bailian-value',
  },
]

let mocks: WizardMockState

function setupProviderDefaultsMocks(
  item: ProviderCase,
  overrides: { withSecret?: boolean } = {}
) {
  const withSecret = overrides.withSecret !== false
  mocks = setupWizardApiMocks({
    extraGet: (url) => {
      if (url === '/api/verify/methods') {
        return {
          scope: 'channel.credential.read',
          methods: [{ method: 'password', available: true }],
          oauth_providers: [],
          password_encryption_enabled: false,
        }
      }
      if (url === '/api/option/') {
        return [
          {
            key: 'ChannelProviderCredentialMasks',
            value: JSON.stringify(
              withSecret
                ? { [item.group]: { api_key: `${item.secret}****mask` } }
                : {}
            ),
          },
          {
            key: `channel_provider.${item.group}.api_url`,
            value: item.apiUrl,
          },
          {
            key: `channel_provider.${item.group}.login_url`,
            value: item.loginUrl,
          },
          {
            key: `channel_provider.${item.group}.username`,
            value: item.username,
          },
        ]
      }
      return undefined
    },
  })

  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/verify') {
      return {
        data: {
          success: true,
          data: {
            proof_token: `proof-${item.group}`,
            scope: 'channel.credential.read',
            method: 'password',
            expires_at: Math.floor(Date.now() / 1000) + 60,
          },
        },
      } as never
    }
    if (String(url).includes('/reveal')) {
      return {
        data: {
          success: true,
          data: { key: item.group, value: item.secret },
        },
      } as never
    }
    return { data: { success: true, data: {} } } as never
  })
}

async function assertPrefilled(item: ProviderCase): Promise<void> {
  await waitFor(() =>
    expect(screen.getByDisplayValue(item.apiUrl)).toBeVisible()
  )
  expect(screen.getByDisplayValue(item.loginUrl)).toBeVisible()
  expect(screen.getByDisplayValue(item.username)).toBeVisible()
  // 打开渠道设置只回显明文连接信息；密钥必须保持留空，由后端沿用已存密钥。
  // 因此这里绝不能出现二次验证弹窗或任何分区的 reveal 请求。
  expect(api.post).not.toHaveBeenCalledWith(
    '/api/verify',
    expect.anything(),
    expect.anything()
  )
  for (const candidate of PROVIDER_CASES) {
    expect(api.post).not.toHaveBeenCalledWith(
      `/api/option/channel-provider/channel_provider.${candidate.group}.api_key/reveal`,
      undefined,
      expect.anything()
    )
  }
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

describe('渠道设置打开时自动回显渠道管理默认值 — 新建', () => {
  test.each(PROVIDER_CASES)(
    '$label 从 $group 分区回显地址与控制台信息，不自动揭示密钥',
    async (item) => {
      const user = userEvent.setup()
      setupProviderDefaultsMocks(item)

      render(
        <WizardHarness client={mocks.client} autoFillFromProviderSettings />
      )
      await user.click(
        await screen.findByRole('option', { name: item.optionName })
      )
      await assertPrefilled(item)
    }
  )

  test('Uter-API 默认选中上游第一个分组，但不主动揭示任何分组密钥', async () => {
    const user = userEvent.setup()
    const item = PROVIDER_CASES[0]
    mocks = setupWizardApiMocks({
      extraGet: (url) => {
        if (url === '/api/option/') {
          return [
            {
              key: 'ChannelProviderCredentialMasks',
              value: JSON.stringify({
                subscription: {
                  slots: [
                    { id: 'slot-first', api_key: 'first-key****mask' },
                    { id: 'slot-second', api_key: 'second-key****mask' },
                  ],
                },
              }),
            },
            {
              key: 'channel_provider.subscription.credential_slots',
              value: JSON.stringify([
                { id: 'slot-first', group: 'Claude-稳定' },
                { id: 'slot-second', group: 'Claude-kiro' },
              ]),
            },
            {
              key: 'channel_provider.subscription.api_url',
              value: item.apiUrl,
            },
          ]
        }
        return undefined
      },
    })

    render(<WizardHarness client={mocks.client} autoFillFromProviderSettings />)
    await user.click(
      await screen.findByRole('option', { name: item.optionName })
    )

    const groupSelect = await screen.findByRole('combobox', { name: 'Group' })
    expect(groupSelect).toHaveTextContent('Claude Advanced')
    expect(api.post).not.toHaveBeenCalledWith(
      '/api/verify',
      expect.anything(),
      expect.anything()
    )
    expect(api.post).not.toHaveBeenCalledWith(
      '/api/option/channel-provider/channel_provider.subscription.slot_slot-first_api_key/reveal',
      undefined,
      expect.anything()
    )
    expect(api.post).not.toHaveBeenCalledWith(
      '/api/option/channel-provider/channel_provider.subscription.slot_slot-second_api_key/reveal',
      undefined,
      expect.anything()
    )
  })

  test('分区没有已存密钥时不弹验证框，只回显明文', async () => {
    const user = userEvent.setup()
    const item = PROVIDER_CASES[3]
    setupProviderDefaultsMocks(item, { withSecret: false })

    render(<WizardHarness client={mocks.client} autoFillFromProviderSettings />)
    await user.click(
      await screen.findByRole('option', { name: item.optionName })
    )

    await waitFor(() =>
      expect(screen.getByDisplayValue(item.apiUrl)).toBeVisible()
    )
    expect(screen.getByDisplayValue(item.username)).toBeVisible()
    expect(api.post).not.toHaveBeenCalledWith(
      '/api/verify',
      expect.anything(),
      expect.anything()
    )
  })
})

describe('渠道设置打开时自动回显渠道管理默认值 — 编辑', () => {
  const savedMaskedKey =
    'mk-2**************fxzk\nmk-p**************HLt0\nmk-W**************yr10'

  test.each(PROVIDER_CASES)(
    '$label 编辑态默认展示已存密钥掩码，不自动填入明文且不覆盖已保存地址',
    async (item) => {
      const user = userEvent.setup()
      setupProviderDefaultsMocks(item)
      const savedUrl = 'https://saved-channel.example.com'
      const savedUsername = 'saved-operator'
      const row = makeEditingChannel({
        id: 42,
        type: item.channelType,
        name: `${item.label} existing`,
        base_url: savedUrl,
        key: '',
        masked_key: savedMaskedKey,
        settings: JSON.stringify({
          upstream_console: { username: savedUsername },
        }),
      })
      mocks = setupWizardApiMocks({
        editingRow: row,
        extraGet: (url) => {
          if (url === '/api/verify/methods') {
            return {
              scope: 'channel.credential.read',
              methods: [{ method: 'password', available: true }],
              oauth_providers: [],
              password_encryption_enabled: false,
            }
          }
          if (url === '/api/option/') {
            return [
              {
                key: 'ChannelProviderCredentialMasks',
                value: JSON.stringify({
                  [item.group]: { api_key: `${item.secret}****mask` },
                }),
              },
              {
                key: `channel_provider.${item.group}.api_url`,
                value: item.apiUrl,
              },
              {
                key: `channel_provider.${item.group}.login_url`,
                value: item.loginUrl,
              },
              {
                key: `channel_provider.${item.group}.username`,
                value: item.username,
              },
            ]
          }
          return undefined
        },
      })
      mocks.postSpy.mockImplementation(async (url: string) => {
        if (url === '/api/verify') {
          return {
            data: {
              success: true,
              data: {
                proof_token: `proof-edit-${item.group}`,
                scope: 'channel.credential.read',
                method: 'password',
                expires_at: Math.floor(Date.now() / 1000) + 60,
              },
            },
          } as never
        }
        if (String(url).includes('/reveal')) {
          return {
            data: {
              success: true,
              data: { key: item.group, value: item.secret },
            },
          } as never
        }
        return { data: { success: true, data: {} } } as never
      })

      render(
        <WizardHarness
          client={mocks.client}
          currentRow={row}
          autoFillFromProviderSettings
        />
      )
      await user.click(
        await screen.findByRole('button', { name: 'Back to configuration' })
      )

      const maskedDisplay = await screen.findByLabelText('Current key')
      expect(maskedDisplay).toHaveTextContent('mk-2**************fxzk')
      expect(maskedDisplay).toHaveTextContent('mk-p**************HLt0')
      expect(maskedDisplay).toHaveTextContent('mk-W**************yr10')
      expect(screen.queryByDisplayValue(savedMaskedKey)).toBeNull()
      expect(screen.queryByDisplayValue(item.secret)).toBeNull()
      // Uter-Router 的保存地址同时出现在通用字段和专用面板，两者都必须保留。
      const savedUrlInputs = screen.getAllByDisplayValue(savedUrl)
      expect(savedUrlInputs.length).toBeGreaterThan(0)
      for (const input of savedUrlInputs) expect(input).toBeVisible()
      expect(screen.queryByDisplayValue(item.apiUrl)).toBeNull()
      expect(screen.getByDisplayValue(savedUsername)).toBeVisible()
      expect(api.post).not.toHaveBeenCalledWith(
        '/api/verify',
        expect.anything(),
        expect.anything()
      )
      expect(api.post).not.toHaveBeenCalledWith(
        `/api/option/channel-provider/channel_provider.${item.group}.api_key/reveal`,
        undefined,
        expect.anything()
      )
    }
  )

  test('点击 Edit 才切换到可编辑密钥输入框，掩码不进入表单值', async () => {
    const user = userEvent.setup()
    const item = PROVIDER_CASES[0]
    const row = makeEditingChannel({
      id: 42,
      type: item.channelType,
      name: 'Uter-API existing',
      key: '',
      masked_key: savedMaskedKey,
    })
    mocks = setupWizardApiMocks({ editingRow: row })
    render(
      <WizardHarness
        client={mocks.client}
        currentRow={row}
        autoFillFromProviderSettings
      />
    )
    await user.click(
      await screen.findByRole('button', { name: 'Back to configuration' })
    )
    const maskedDisplay = await screen.findByLabelText('Current key')
    expect(maskedDisplay).toBeVisible()
    expect(screen.queryByLabelText('API Key')).not.toBeInTheDocument()

    const keyFormItem = maskedDisplay.parentElement as HTMLElement
    await user.click(within(keyFormItem).getByRole('button', { name: 'Edit' }))

    // 多行占位符会被 Testing Library 归一化空白，按原始属性精确匹配，
    // 确保点击 Edit 后确实切到承载掩码提示的密钥输入框。
    const keyInput = await waitFor(() =>
      screen.getByPlaceholderText(
        (_, element) => element?.getAttribute('placeholder') === savedMaskedKey
      )
    )
    expect(keyInput).toHaveValue('')
    expect(screen.queryByLabelText('Current key')).toBeNull()
  })
})
