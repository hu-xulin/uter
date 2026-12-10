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
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import { CHANNEL_TYPE_UTER_ROUTE } from '../../constants'
import { WizardHarness } from './wizard-harness'
import {
  makeEditingChannel,
  setupWizardApiMocks,
  wizardOriginalAuth,
  type WizardMockState,
} from './wizard-harness-data'

vi.setConfig({ testTimeout: 60_000 })

// 测试环境下连接步骤会额外挂载 models 步骤（见 channel-configuration.tsx），
// 其中的 ChannelModelWeightInline 也会 useSystemOptions() 拉取 /api/option/，
// 与抽屉自己的查询共享 ['system-options'] key。把它替换成空组件，确保
// 「编辑态自动填入」只能靠抽屉自己的查询拿到系统设置，从而精准回归该缺陷。
vi.mock('../drawers/sections/channel-model-weight-inline', () => ({
  ChannelModelWeightInline: () => null,
}))

let mocks: WizardMockState

/**
 * 连接步骤把「上游控制台登录（可选）」默认收起（渐进披露），所以操作
 * 控制台自动填入前必须先展开该区块；已配置控制台登录时它默认就是展开态，
 * 这里按 aria-expanded 判断，两种情况都能用。
 */
async function expandConsoleLogin(
  user: ReturnType<typeof userEvent.setup>
): Promise<void> {
  const trigger = await screen.findByRole('button', {
    name: 'Upstream console login (optional)',
  })
  if (trigger.getAttribute('aria-expanded') !== 'true') {
    await user.click(trigger)
  }
  await screen.findByTestId('console-autofill-button')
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

/**
 * 注入三类验证端点 + 系统设置明文 option，让「自动获取」按钮走完整
 * step-up 流程：拉验证方式 → 输入登录密码 → 换 proof → 揭示凭证。
 */
function setupAutofillMocks() {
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
            value: JSON.stringify({
              featured: {
                api_key: 'route-key****one',
                password: 'console-pw****',
              },
            }),
          },
          {
            key: 'channel_provider.featured.login_url',
            value: 'https://featured.example.com',
          },
          {
            key: 'channel_provider.featured.api_url',
            value: 'https://featured-api.example.com',
          },
          {
            key: 'channel_provider.featured.username',
            value: 'featured-user',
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
            proof_token: 'proof-autofill',
            scope: 'channel.credential.read',
            method: 'password',
            expires_at: Math.floor(Date.now() / 1000) + 60,
          },
        },
      } as never
    }
    const key = String(url).match(
      /^\/api\/option\/channel-provider\/(.+)\/reveal$/
    )?.[1]
    if (key) {
      return {
        data: {
          success: true,
          data: {
            key,
            value: key.includes('api_key')
              ? 'route-secret-key'
              : 'console-secret-password',
          },
        },
      } as never
    }
    return { data: { success: true, data: {} } } as never
  })
}

async function openUterRoute(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter-Router.*#1002/i })
  )
}

test('密钥存在分组槽位时自动填入只写明文地址，不揭示密钥', async () => {
  const user = userEvent.setup()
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
            value: JSON.stringify({
              featured: {
                slots: [{ id: 'slot-mwxg677x-1', api_key: 'sk-a****1' }],
              },
            }),
          },
          {
            key: 'channel_provider.featured.api_url',
            value: 'https://featured-api.example.com',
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
            proof_token: 'proof-slot',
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
          data: { key: 'slot', value: 'sk-real-key' },
        },
      } as never
    }
    return { data: { success: true, data: {} } } as never
  })

  await openUterRoute(user)
  await user.click(await screen.findByTestId('credentials-autofill-button'))

  // 「自动填入信息」只写系统设置里的明文 API 地址：不弹二次验证、不揭示
  // 密钥。已存密钥以「留空即用」的掩码提示生效，绝不明文回填。
  await waitFor(() =>
    expect(
      screen.getByDisplayValue('https://featured-api.example.com')
    ).toBeVisible()
  )
  expect(api.post).not.toHaveBeenCalledWith(
    '/api/verify',
    expect.anything(),
    expect.anything()
  )
  expect(api.post).not.toHaveBeenCalledWith(
    '/api/option/channel-provider/channel_provider.featured.slot_slot-mwxg677x-1_api_key/reveal',
    undefined,
    expect.anything()
  )
  expect(screen.queryByDisplayValue('sk-real-key')).toBeNull()
})

test('系统设置无保存凭证时点击自动获取给出明确提示，不弹验证框', async () => {
  const user = userEvent.setup()
  // 空掩码 + 无明文 login_url，属于「系统设置未配置 featured 组」场景。
  mocks = setupWizardApiMocks({
    providerCredentialMasks: {},
  })
  await openUterRoute(user)

  // 可选的控制台登录默认收起：默认态不渲染其字段，避免把主流程挤出首屏。
  const consoleTrigger = await screen.findByRole('button', {
    name: 'Upstream console login (optional)',
  })
  expect(consoleTrigger).toHaveAttribute('aria-expanded', 'false')
  expect(
    screen.queryByTestId('console-autofill-button')
  ).not.toBeInTheDocument()
  await user.click(consoleTrigger)
  expect(consoleTrigger).toHaveAttribute('aria-expanded', 'true')

  await user.click(await screen.findByTestId('credentials-autofill-button'))

  // 无密钥时不请求 proof，也不打开二次验证对话框。
  await waitFor(() =>
    expect(api.post).not.toHaveBeenCalledWith(
      '/api/verify',
      expect.anything(),
      expect.anything()
    )
  )
  // 两个区块的按钮统一叫「自动填入信息」，各自下方有说明文案。
  expect(
    screen.getAllByRole('button', { name: 'Auto fill information' })
  ).toHaveLength(2)
  const credentialsButton = screen.getByTestId('credentials-autofill-button')
  const consoleButton = screen.getByTestId('console-autofill-button')
  const credentialsHint = screen.getByText(
    'Auto fill API credentials from settings'
  )
  const consoleHint = screen.getByText('Auto fill console login from settings')
  expect(credentialsHint).toBeVisible()
  expect(consoleHint).toBeVisible()
  // 说明文案紧跟按钮下方，且控制台按钮已移出标题行、位于描述下方。
  expect(credentialsButton.nextElementSibling).toBe(credentialsHint)
  expect(consoleButton.nextElementSibling).toBe(consoleHint)
  expect(consoleButton.parentElement?.textContent).not.toContain(
    'Upstream console login'
  )
})

test('Uter-Router 自动获取：只填独立 API 地址，不弹二次验证', async () => {
  const user = userEvent.setup()
  setupAutofillMocks()
  await openUterRoute(user)

  await user.click(await screen.findByTestId('credentials-autofill-button'))

  // 运营点「自动填入信息」时并没有要查看密钥，不得弹二次验证。
  await waitFor(() =>
    expect(
      screen.getByDisplayValue('https://featured-api.example.com')
    ).toBeVisible()
  )
  expect(api.post).not.toHaveBeenCalledWith(
    '/api/verify',
    expect.anything(),
    expect.anything()
  )
  expect(screen.queryByDisplayValue('route-secret-key')).toBeNull()
  expect(
    screen.getByText(
      'Leave empty to use the Uter-Router key saved in System Settings'
    )
  ).toBeVisible()
})

test('编辑态托管渠道自动获取：系统设置在编辑态也会加载并填入凭证', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_ROUTE,
    name: 'Uter-Router existing',
    base_url: 'https://route.example.com',
    key: 'sk-existing',
  })
  // 编辑态：系统设置里只存了明文 login_url / username，没有需 step-up 的密码。
  mocks = setupWizardApiMocks({
    editingRow: row,
    extraGet: (url) => {
      if (url === '/api/option/') {
        return [
          {
            key: 'ChannelProviderCredentialMasks',
            value: JSON.stringify({
              featured: { api_key: 'route-key****one' },
            }),
          },
          {
            key: 'channel_provider.featured.login_url',
            value: 'https://featured.example.com',
          },
          {
            key: 'channel_provider.featured.username',
            value: 'featured-user',
          },
        ]
      }
      return undefined
    },
  })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Uter-Router existing')

  // 回归核心：编辑态也必须拉取系统设置，否则自动填入只会报「仍在加载中」。
  await waitFor(() => expect(api.get).toHaveBeenCalledWith('/api/option/'))

  await expandConsoleLogin(user)
  await user.click(await screen.findByTestId('console-autofill-button'))

  // 无密码掩码时不弹验证框，直接把明文地址 / 用户名填进表单。
  await waitFor(() =>
    expect(
      screen.getByDisplayValue('https://featured.example.com')
    ).toBeVisible()
  )
  await waitFor(() =>
    expect(screen.getByDisplayValue('featured-user')).toBeVisible()
  )
})

test('统一契约：自动填入控制台信息先暂存，点更新渠道后才落库', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_ROUTE,
    name: 'Uter-Router existing',
    base_url: 'https://route.example.com',
    key: 'sk-existing',
  })
  mocks = setupWizardApiMocks({
    editingRow: row,
    extraGet: (url) => {
      if (url === '/api/option/') {
        return [
          {
            key: 'ChannelProviderCredentialMasks',
            value: JSON.stringify({
              featured: { api_key: 'route-key****one' },
            }),
          },
          {
            key: 'channel_provider.featured.login_url',
            value: 'https://featured.example.com',
          },
          { key: 'channel_provider.featured.username', value: 'featured-user' },
        ]
      }
      return undefined
    },
  })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Uter-Router existing')

  await expandConsoleLogin(user)
  await user.click(await screen.findByTestId('console-autofill-button'))

  // Strict save: filling credentials must not silently write to the live
  // channel. The form keeps them until the operator presses Update Channel.
  expect(api.post).not.toHaveBeenCalledWith(
    `/api/channel-setting/${row.id}/upstream_console/credentials`,
    expect.anything(),
    expect.anything()
  )
  await user.click(screen.getByRole('button', { name: 'Update Channel' }))

  await waitFor(() =>
    expect(api.post).toHaveBeenCalledWith(
      `/api/channel-setting/${row.id}/upstream_console/credentials`,
      expect.objectContaining({
        login_url: 'https://featured.example.com',
        username: 'featured-user',
      }),
      expect.anything()
    )
  )
})

test('Uter-Router 控制台自动获取：只填地址与用户名，密码留空沿用已存', async () => {
  const user = userEvent.setup()
  setupAutofillMocks()
  await openUterRoute(user)

  await expandConsoleLogin(user)
  await user.click(await screen.findByTestId('console-autofill-button'))

  await waitFor(() =>
    expect(screen.getByDisplayValue('featured-user')).toBeVisible()
  )
  expect(screen.getByDisplayValue('https://featured.example.com')).toBeVisible()
  // 控制台密码不揭示、不弹二次验证：留空即由后端沿用系统设置里的已存密码，
  // 要看明文必须点密码字段的眼睛。
  expect(api.post).not.toHaveBeenCalledWith(
    '/api/verify',
    expect.anything(),
    expect.anything()
  )
  expect(api.post).not.toHaveBeenCalledWith(
    '/api/option/channel-provider/channel_provider.featured.password/reveal',
    undefined,
    expect.anything()
  )
  expect(screen.queryByDisplayValue('console-secret-password')).toBeNull()
  expect(
    screen.getByText('Leave empty to keep the stored password')
  ).toBeVisible()
})

// ── 回归：品牌 1005 自动填入后，渠道类型必须保持 Uter-Bailian ────────────────
// 真实浏览器复现：创建百炼渠道 → 点「自动填入信息」→ 向导头部的 provider
// 变成「Uter-Router」(type 1002)，导致用百炼凭据创建出错误类型的渠道。
// 现在自动填入不再揭示密钥，但类型归属仍必须锁定，此测试继续守住该回归。
test('品牌 1005 自动填入凭据后，渠道类型保持 Uter-Bailian 不被改成 Uter-Router', async () => {
  const user = userEvent.setup()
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
            value: JSON.stringify({
              uterbailian: { api_key: 'bailian-key****mask' },
            }),
          },
          {
            key: 'channel_provider.uterbailian.api_url',
            value: 'ws-ssc8bd9i0yuj89n4.cn-beijing.maas.aliyuncs.com',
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
            proof_token: 'proof-bailian',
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
          data: { key: 'bailian', value: 'sk-bailian-real-key' },
        },
      } as never
    }
    return { data: { success: true, data: {} } } as never
  })

  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /^Uter-Bailian\b/i })
  )
  await screen.findByDisplayValue('Uter-Bailian')

  await user.click(await screen.findByTestId('credentials-autofill-button'))

  await waitFor(() =>
    expect(
      screen.getByDisplayValue(
        'ws-ssc8bd9i0yuj89n4.cn-beijing.maas.aliyuncs.com'
      )
    ).toBeVisible()
  )
  // 不揭示密钥、不弹二次验证。
  expect(api.post).not.toHaveBeenCalledWith(
    '/api/verify',
    expect.anything(),
    expect.anything()
  )
  expect(screen.queryByDisplayValue('sk-bailian-real-key')).toBeNull()
  // 核心断言：品牌 1005 自动填入不能把渠道类型改成 Uter-Router (1002)。
  expect(screen.queryByDisplayValue('Uter-Router')).toBeNull()
  expect(screen.getByDisplayValue('Uter-Bailian')).toBeVisible()
})
