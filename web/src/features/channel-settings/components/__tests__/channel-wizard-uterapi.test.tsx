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

import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import {
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
} from '../../constants'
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

async function pickUterApi(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter-API.*#1001/i })
  )
}

async function pickGroup(
  user: ReturnType<typeof userEvent.setup>,
  name: string
) {
  await user.click(screen.getByRole('combobox', { name: 'Group' }))
  await user.click(await screen.findByRole('option', { name }))
}

function typeKeys(value: string) {
  fireEvent.change(screen.getByLabelText('API keys'), { target: { value } })
}

// ── 创建态：对齐 newapi 的四步结构（每一步可达） ────────────────

test('Uter-API 创建向导展示六步且每一步都可切换，价格控件在价格与定价步骤', async () => {
  const user = userEvent.setup()
  await pickUterApi(user)

  const steps = [
    /Connection & Models/,
    /Prices & Pricing/,
    /Detection & Updates/,
    /Routing & Mapping/,
    /Request & Response/,
    /Other & Confirm/,
  ]
  expect(screen.getAllByRole('tab')).toHaveLength(6)
  for (const step of steps) {
    const tab = screen.getByRole('tab', { name: step })
    await user.click(tab)
    expect(tab).toHaveAttribute('aria-selected', 'true')
  }
  expect(screen.queryByRole('tab', { name: /Fetch prices/ })).toBeNull()
  expect(screen.queryByRole('tab', { name: /Configure prices/ })).toBeNull()
  expect(screen.queryByRole('tab', { name: /Automatic updates/ })).toBeNull()
  // Channel pricing lives in the Prices & Pricing step.
  await user.click(screen.getByRole('tab', { name: /Prices & Pricing/ }))
  expect(screen.getByRole('group', { name: 'Channel pricing' })).toBeVisible()
  expect(
    screen.queryByText(
      'Fetch prices, configure pricing rules and automatic updates in Model Settings → Sync pricing, after the channel is created.'
    )
  ).toBeNull()
})

test('Uter-API 单个分组卡片只显示分组字段，不重复显示分组标题', async () => {
  const user = userEvent.setup()
  await pickUterApi(user)

  expect(screen.queryByText('Group 1')).not.toBeInTheDocument()
  expect(screen.getByText('Group', { exact: true })).toBeVisible()
})

// ── 创建态：提交前置校验（未选分组 / 无密钥） ───────────────────

test('Uter-API 未选分组直接创建：报错并跳回连接步骤，不发请求', async () => {
  const user = userEvent.setup()
  await pickUterApi(user)

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(toast.error).toHaveBeenCalledWith(
      'Choose a group and enter at least one API key'
    )
  )
  expect(
    screen.getByRole('tab', { name: /Connection & Models/ })
  ).toHaveAttribute('aria-selected', 'true')
  expect(mocks.postSpy).not.toHaveBeenCalled()
})

test('Uter-API 选了分组但密钥为空：报错且不发请求', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({ providerCredentialMasks: {} })
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(toast.error).toHaveBeenCalledWith(
      'Enter an API key for every group, or leave it empty to use the saved key'
    )
  )
  expect(mocks.postSpy).not.toHaveBeenCalled()
})

type LegacySavedKeyCase = {
  label: string
  providerOption: RegExp
  maskGroup: string
  pickLabel: string
  expectedSlotName: string
  expectedGroup: string
  expectedType: number
}

const legacySavedKeyCases: LegacySavedKeyCase[] = [
  {
    label: 'Uter-API',
    providerOption: /Uter-API Type #1001/i,
    maskGroup: 'subscription',
    pickLabel: 'Claude Standard',
    expectedSlotName: 'Uter-API-Claude-max',
    expectedGroup: 'Claude-max',
    expectedType: CHANNEL_TYPE_UTER_API,
  },
  {
    label: 'Uter-Claude',
    providerOption: /Uter-Claude Type #1003/i,
    maskGroup: 'uterclaude',
    pickLabel: 'Claude Standard',
    expectedSlotName: 'Uter-Claude',
    expectedGroup: 'Claude-max',
    expectedType: CHANNEL_TYPE_UTER_CLAUDE,
  },
  {
    label: 'Uter-GPT',
    providerOption: /Uter-GPT Type #1004/i,
    maskGroup: 'utergpt',
    pickLabel: 'Codex Standard',
    expectedSlotName: 'Uter-GPT',
    expectedGroup: 'Codex-标准',
    expectedType: CHANNEL_TYPE_UTER_GPT,
  },
]

test.each(legacySavedKeyCases)(
  '$label 仅有顶层已存密钥时留空也提交，由后端按该分组回退',
  async ({
    providerOption,
    maskGroup,
    pickLabel,
    expectedSlotName,
    expectedGroup,
    expectedType,
  }) => {
    const user = userEvent.setup()
    mocks = setupWizardApiMocks({
      providerCredentialMasks: {
        [maskGroup]: { api_key: 'legacy-key****1' },
      },
    })
    render(<WizardHarness client={mocks.client} />)
    await user.click(
      await screen.findByRole('option', { name: providerOption })
    )
    await pickGroup(user, pickLabel)
    // 等待系统设置密钥掩码回显完成，再触发提交：留空复用已存密钥的放行判断
    // 依赖这份已加载的凭证来源，不能在查询仍 pending 时就断言提交结果。
    await screen.findByPlaceholderText('legacy-key****1')

    await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
    await user.click(screen.getByRole('button', { name: 'Create Channel' }))

    await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
    const [url, payload] = mocks.postSpy.mock.calls[0]
    expect(url).toBe('/api/channel-setting/uterapi')
    expect(payload.type).toBe(expectedType)
    expect(payload.slots).toEqual([
      {
        name: expectedSlotName,
        group: expectedGroup,
        keys: [],
      },
    ])
    expect(toast.error).not.toHaveBeenCalled()
  }
)

test('系统设置槽位保存显示分组名时留空也提交', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({
    extraGet: (url) => {
      if (url === '/api/option/') {
        return [
          {
            key: 'ChannelProviderCredentialMasks',
            value: JSON.stringify({
              uterclaude: {
                slots: [{ id: 'slot-display', api_key: 'sk-display****1' }],
              },
            }),
          },
          {
            key: 'channel_provider.uterclaude.credential_slots',
            value: JSON.stringify([
              {
                id: 'slot-display',
                group: 'Claude Standard',
                mode: 'single',
                strategy: 'random',
              },
            ]),
          },
        ]
      }
      return undefined
    },
  })
  render(<WizardHarness client={mocks.client} />)
  await user.click(
    await screen.findByRole('option', { name: /Uter-Claude Type #1003/i })
  )
  await pickGroup(user, 'Claude Standard')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
  const [, payload] = mocks.postSpy.mock.calls[0]
  expect(payload.slots).toEqual([
    {
      name: 'Uter-Claude',
      group: 'Claude-max',
      keys: [],
    },
  ])
  expect(toast.error).not.toHaveBeenCalled()
})

test('其他分组有已存密钥不能给当前分组的留空行兜底', async () => {
  const user = userEvent.setup()
  // 系统设置里只有 Claude-kiro 分组存了密钥；所选的 Claude-max 没有。
  mocks = setupWizardApiMocks({
    extraGet: (url) => {
      if (url === '/api/option/') {
        return [
          {
            key: 'ChannelProviderCredentialMasks',
            value: JSON.stringify({
              subscription: {
                slots: [{ id: 'slot-kiro', api_key: 'sk-kiro****1' }],
              },
            }),
          },
          {
            key: 'channel_provider.subscription.credential_slots',
            value: JSON.stringify([
              { id: 'slot-kiro', group: 'Claude-kiro', mode: 'single' },
            ]),
          },
        ]
      }
      return undefined
    },
  })
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(toast.error).toHaveBeenCalledWith(
      'Enter an API key for every group, or leave it empty to use the saved key'
    )
  )
  expect(mocks.postSpy).not.toHaveBeenCalled()
})

test('Uter-API 密钥仅含空白行：视为无密钥，不发请求', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({ providerCredentialMasks: {} })
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')
  typeKeys('   \n\t\n  ')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(toast.error).toHaveBeenCalledWith(
      'Enter an API key for every group, or leave it empty to use the saved key'
    )
  )
  expect(mocks.postSpy).not.toHaveBeenCalled()
})

// ── 创建态：密钥去重与单分组提交载荷 ────────────────────────────

async function pickMode(
  user: ReturnType<typeof userEvent.setup>,
  name: string,
  index = 1
) {
  const label = index === 1 ? 'Add Mode' : `Add Mode ${index}`
  await user.click(screen.getByRole('combobox', { name: label }))
  await user.click(await screen.findByRole('option', { name }))
}

test('Uter-API 单密钥模式只提交第一行 key', async () => {
  const user = userEvent.setup()
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')
  typeKeys('sk-a\nsk-b')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
  const [url, payload] = mocks.postSpy.mock.calls[0]
  expect(url).toBe('/api/channel-setting/uterapi')
  expect(payload.slots).toEqual([
    { name: 'Uter-API-Claude-max', group: 'Claude-max', keys: ['sk-a'] },
  ])
})

test('Uter-API 批量模式每个 key 建一个渠道并去重', async () => {
  const user = userEvent.setup()
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')
  await pickMode(user, 'Batch Add (one key per line)')
  typeKeys('sk-a\n\nsk-b\nsk-a\n  sk-c  \n')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
  const [, payload] = mocks.postSpy.mock.calls[0]
  expect(payload.slots).toEqual([
    { name: 'Uter-API-Claude-max 1', group: 'Claude-max', keys: ['sk-a'] },
    { name: 'Uter-API-Claude-max 2', group: 'Claude-max', keys: ['sk-b'] },
    { name: 'Uter-API-Claude-max 3', group: 'Claude-max', keys: ['sk-c'] },
  ])
})

test('Uter-API 多密钥模式把去重后的 key 放在同一个渠道', async () => {
  const user = userEvent.setup()
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')
  await pickMode(user, 'Multi-Key Mode (multiple keys, one channel)')
  typeKeys('sk-a\n\nsk-b\nsk-a\n  sk-c  \n')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
  const [, payload] = mocks.postSpy.mock.calls[0]
  expect(payload.slots).toEqual([
    {
      name: 'Uter-API-Claude-max',
      group: 'Claude-max',
      keys: ['sk-a', 'sk-b', 'sk-c'],
    },
  ])
})

test('Uter-API 创建时只能选一个分组，一次只创建一个渠道', async () => {
  const user = userEvent.setup()
  await pickUterApi(user)

  // 创建流程不再提供多分组入口：没有添加按钮，也没有第二个分组框。
  expect(screen.queryByRole('button', { name: 'Add group' })).toBeNull()
  expect(screen.getAllByRole('combobox', { name: 'Group' })).toHaveLength(1)

  await pickGroup(user, 'Claude Economy')
  await pickMode(user, 'Multi-Key Mode (multiple keys, one channel)')
  typeKeys('sk-a\nsk-b')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
  const [, payload] = mocks.postSpy.mock.calls[0]
  expect(payload.slots).toEqual([
    {
      name: 'Uter-API-Claude-kiro',
      group: 'Claude-kiro',
      keys: ['sk-a', 'sk-b'],
    },
  ])
})

type UterFamilyProviderCase = {
  label: string
  option: RegExp
  expectedName: string
  expectedType: number
  expectedSlotName: string
  /** 该品牌下拉里可选、且属于本家族的分组。 */
  pickLabel: string
  expectedGroup: string
  /** 该品牌下拉不应出现的其他家族分组。 */
  excludedLabel: string
}

const uterFamilyProviderCases: UterFamilyProviderCase[] = [
  {
    label: 'Uter-API',
    option: /Uter-API Type #1001/i,
    expectedName: 'Uter-API',
    expectedType: CHANNEL_TYPE_UTER_API,
    expectedSlotName: 'Uter-API-Claude-max',
    pickLabel: 'Claude Standard',
    expectedGroup: 'Claude-max',
    excludedLabel: '__none__',
  },
  {
    label: 'Uter-Claude',
    option: /Uter-Claude Type #1003/i,
    expectedName: 'Uter-Claude',
    expectedType: CHANNEL_TYPE_UTER_CLAUDE,
    expectedSlotName: 'Uter-Claude',
    pickLabel: 'Claude Standard',
    expectedGroup: 'Claude-max',
    excludedLabel: 'Codex Standard',
  },
  {
    label: 'Uter-GPT',
    option: /Uter-GPT Type #1004/i,
    expectedName: 'Uter-GPT',
    expectedType: CHANNEL_TYPE_UTER_GPT,
    expectedSlotName: 'Uter-GPT',
    pickLabel: 'Codex Standard',
    expectedGroup: 'Codex-标准',
    excludedLabel: 'Claude Standard',
  },
]

test.each(uterFamilyProviderCases)(
  '选择 $label 创建渠道：头部、名称、类型与分组家族都跟随所选品牌',
  async ({
    option,
    expectedName,
    expectedType,
    expectedSlotName,
    pickLabel,
    expectedGroup,
    excludedLabel,
  }) => {
    const user = userEvent.setup()
    render(<WizardHarness client={mocks.client} />)
    await user.click(await screen.findByRole('option', { name: option }))

    expect(screen.getByRole('textbox', { name: /^Name/i })).toHaveValue(
      expectedName
    )
    expect(
      document.querySelector('[data-slot="channel-provider-display"]')
    ).toHaveTextContent(expectedName)

    // 打开分组下拉：本品牌家族可见，其他家族不可见。
    await user.click(screen.getByRole('combobox', { name: 'Group' }))
    expect(await screen.findByRole('option', { name: pickLabel })).toBeVisible()
    if (excludedLabel !== '__none__') {
      expect(screen.queryByRole('option', { name: excludedLabel })).toBeNull()
    }
    // 关闭下拉后再用 helper 选取，避免与后续 pickGroup 重复点击。
    await user.keyboard('{Escape}')

    await pickGroup(user, pickLabel)
    typeKeys('sk-a')
    await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
    await user.click(screen.getByRole('button', { name: 'Create Channel' }))

    await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
    const [url, payload] = mocks.postSpy.mock.calls[0]
    expect(url).toBe('/api/channel-setting/uterapi')
    expect(payload.type).toBe(expectedType)
    expect(payload.slots).toEqual([
      { name: expectedSlotName, group: expectedGroup, keys: ['sk-a'] },
    ])
  }
)

// ── 名称输入框：输入空间矩阵 ─────────────────────────────────────
// 不写「一个 bug 一条用例」，而是枚举名称字段的全部输入维度：
//   来源（逐字符 type / autofill 一次性 change / 粘贴特殊字符）
//   形态（正常 / 前后空格 / 纯空格 / 清空）
// 每条都精确断言提交 payload，任何一条退化都会立即定位到具体维度。
type NameInputCase = {
  label: string
  apply: (
    el: HTMLElement,
    user: ReturnType<typeof userEvent.setup>
  ) => Promise<void> | void
  expected: string | null
}

const nameInputCases: NameInputCase[] = [
  {
    label: '浏览器历史记录 autofill：一次性 change 填入',
    apply: (el) =>
      void fireEvent.change(el, { target: { value: 'Claude-Basic' } }),
    expected: 'Claude-Basic',
  },
  {
    label: '逐字符输入',
    apply: async (el, user) => {
      await user.clear(el)
      await user.type(el, 'Claude-Basic')
    },
    expected: 'Claude-Basic',
  },
  {
    label: '前后空格被 trim',
    apply: (el) =>
      void fireEvent.change(el, { target: { value: '  Claude-Basic  ' } }),
    expected: 'Claude-Basic',
  },
  {
    label: '粘贴含分隔符的特殊字符',
    apply: (el) =>
      void fireEvent.change(el, { target: { value: 'Claude/Basic · Pro' } }),
    expected: 'Claude/Basic · Pro',
  },
  {
    // Name is required, so an emptied field must be blocked by validation and
    // never reach the API with an auto-generated fallback name.
    label: '清空名称被必填校验拦截，不发请求',
    apply: async (el, user) => {
      await user.clear(el)
    },
    expected: null,
  },
  {
    label: '仅空格视为未填，回退自动命名',
    apply: (el) => void fireEvent.change(el, { target: { value: '   ' } }),
    expected: 'Uter-API-Claude-kiro',
  },
]

test.each(nameInputCases)(
  '名称输入矩阵：$label',
  async ({ apply, expected }) => {
    const user = userEvent.setup()
    mocks.postSpy.mockResolvedValue({
      data: { success: true, data: { created: 1, channels: [] } },
    } as never)
    await pickUterApi(user)

    await apply(screen.getByRole('textbox', { name: /^Name/i }), user)
    await pickGroup(user, 'Claude Economy')
    typeKeys('sk-a')

    await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
    await user.click(screen.getByRole('button', { name: 'Create Channel' }))

    if (expected === null) {
      await waitFor(() => expect(mocks.postSpy).not.toHaveBeenCalled())
      return
    }
    await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
    const [, payload] = mocks.postSpy.mock.calls[0]
    expect(payload.slots[0].name).toBe(expected)
  }
)

test('名称输入后切换分组与密钥模式仍保留用户名', async () => {
  const user = userEvent.setup()
  mocks.postSpy.mockResolvedValue({
    data: { success: true, data: { created: 1, channels: [] } },
  } as never)
  await pickUterApi(user)

  fireEvent.change(screen.getByRole('textbox', { name: /^Name/i }), {
    target: { value: 'Claude-Basic' },
  })
  await pickGroup(user, 'Claude Economy')
  await pickMode(user, 'Batch Add (one key per line)')
  typeKeys('sk-a\nsk-b')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
  const [, payload] = mocks.postSpy.mock.calls[0]
  expect(payload.slots.map((slot: { name: string }) => slot.name)).toEqual([
    'Claude-Basic 1',
    'Claude-Basic 2',
  ])
})

// ── Uter-API 密钥输入框：输入空间矩阵 ───────────────────────────
// Keys are split per line by the backend; the payload must carry exactly what
// the operator entered (autofill, paste, whitespace) without silent rewrites.
type UterApiKeyCase = {
  label: string
  value: string
  mode?: string
  expectedKeys: string[]
  expectedSlots: number
}

const uterApiKeyCases: UterApiKeyCase[] = [
  {
    label: '单密钥',
    value: 'sk-one',
    expectedKeys: ['sk-one'],
    expectedSlots: 1,
  },
  {
    label: 'autofill 一次性填入',
    value: 'sk-autofilled',
    expectedKeys: ['sk-autofilled'],
    expectedSlots: 1,
  },
  {
    // Uter-API trims keys in splitCredentialKeys (mirroring the backend's
    // normalizeUterAPIKeys); a key must never carry stray whitespace.
    label: '前后空格被 trim',
    value: '  sk-padded  ',
    expectedKeys: ['sk-padded'],
    expectedSlots: 1,
  },
  {
    label: '单密钥模式只取首行',
    value: 'sk-first\nsk-second',
    expectedKeys: ['sk-first'],
    expectedSlots: 1,
  },
  {
    label: '批量模式去重并按行建渠道',
    value: 'sk-a\nsk-b\nsk-a',
    mode: 'Batch Add (one key per line)',
    expectedKeys: ['sk-a', 'sk-b'],
    expectedSlots: 2,
  },
  {
    label: '批量模式忽略空白行',
    value: 'sk-a\n\n  \nsk-b',
    mode: 'Batch Add (one key per line)',
    expectedKeys: ['sk-a', 'sk-b'],
    expectedSlots: 2,
  },
]

test.each(uterApiKeyCases)(
  'Uter-API 密钥矩阵：$label',
  async ({ value, mode, expectedKeys, expectedSlots }) => {
    const user = userEvent.setup()
    mocks.postSpy.mockResolvedValue({
      data: { success: true, data: { created: 1, channels: [] } },
    } as never)
    await pickUterApi(user)

    await pickGroup(user, 'Claude Economy')
    if (mode) await pickMode(user, mode)
    typeKeys(value)

    await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
    await user.click(screen.getByRole('button', { name: 'Create Channel' }))

    await waitFor(() => expect(mocks.postSpy).toHaveBeenCalledTimes(1))
    const [, payload] = mocks.postSpy.mock.calls[0]
    expect(payload.slots).toHaveLength(expectedSlots)
    expect(payload.slots.map((slot: { keys: string[] }) => slot.keys)).toEqual(
      expectedKeys.map((key) => [key])
    )
  }
)

// ── 创建态：提交成功 / 部分价格失败 / 服务端异常 / created=0 ─────

// 品牌渠道共用创建分支：创建成功提示必须跟随实际品牌，不能写死 Uter-API。
// 回归于「优特-Claude」创建成功却提示「Uter-API channel created」。
test.each([
  [/Uter-Claude.*#1003/i, 'Claude Standard', 'Uter-Claude'],
  [/Uter-GPT.*#1004/i, 'Codex Standard', 'Uter-GPT'],
])(
  '%s 创建成功提示使用自身品牌名而非写死的 Uter-API',
  async (option, group, brand) => {
    const user = userEvent.setup()
    mocks.postSpy.mockResolvedValue({
      data: { success: true, data: { created: 1, channels: [] } },
    } as never)
    render(<WizardHarness client={mocks.client} />)
    await user.click(await screen.findByRole('option', { name: option }))
    await pickGroup(user, group as string)
    typeKeys('sk-ok')

    await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
    await user.click(screen.getByRole('button', { name: 'Create Channel' }))

    await waitFor(() =>
      expect(toast.success).toHaveBeenCalledWith(`${brand} channel created`)
    )
  }
)

test('Uter-API 创建成功：提示成功并关闭抽屉', async () => {
  const user = userEvent.setup()
  mocks.postSpy.mockResolvedValue({
    data: { success: true, data: { created: 1, channels: [] } },
  } as never)
  await pickUterApi(user)
  await pickGroup(user, 'Claude Economy')
  typeKeys('sk-ok')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(toast.success).toHaveBeenCalledWith('Uter-API channel created')
  )
  expect(toast.warning).not.toHaveBeenCalled()
  await waitFor(() =>
    expect(
      screen.queryByRole('tab', { name: /Connection & Models/ })
    ).toBeNull()
  )
})

test('Uter-API 创建成功只走专用创建端点，不额外调用批量定价接口', async () => {
  const user = userEvent.setup()
  mocks.postSpy.mockResolvedValue({
    data: {
      success: true,
      data: {
        created: 1,
        channels: [
          {
            channel_id: 9001,
            name: 'Uter-API-Claude-kiro',
            group: 'Claude-kiro',
          },
        ],
      },
    },
  } as never)
  await pickUterApi(user)
  await pickGroup(user, 'Claude Economy')
  typeKeys('sk-ok')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  // Uter-API prices are applied by the dedicated create endpoint. Creating a
  // channel must not issue an extra batch-pricing write from the wizard.
  await waitFor(() =>
    expect(
      screen.queryByRole('tab', { name: /Connection & Models/ })
    ).toBeNull()
  )
  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/channel-setting/9001/model_pricing/batch',
    expect.anything(),
    expect.anything()
  )
})

test('Uter-API 任一分渠道价格同步失败：提示 warning 而非 success', async () => {
  const user = userEvent.setup()
  mocks.postSpy.mockResolvedValue({
    data: {
      success: true,
      data: {
        created: 1,
        channels: [{ id: 1, pricing_error: 'catalog fetch failed' }],
      },
    },
  } as never)
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')
  typeKeys('sk-ok')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(toast.warning).toHaveBeenCalledWith(
      'Uter-API channel created, but pricing sync failed'
    )
  )
  expect(toast.success).not.toHaveBeenCalled()
})

test('Uter-API 创建请求抛错：提示服务端错误且不误报成功', async () => {
  const user = userEvent.setup()
  mocks.postSpy.mockRejectedValue(new Error('500 upstream down'))
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')
  typeKeys('sk-ok')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  // handleServerError preserves the concrete server reason over the fallback.
  await waitFor(() =>
    expect(toast.error).toHaveBeenCalledWith('500 upstream down')
  )
  expect(toast.success).not.toHaveBeenCalled()
})

test('Uter-API created=0：服务端业务失败不误报成功、抽屉保持打开', async () => {
  const user = userEvent.setup()
  mocks.postSpy.mockResolvedValue({
    data: {
      success: false,
      message: 'no Uter-API channel could be created',
      data: { created: 0, channels: [] },
    },
  } as never)
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')
  typeKeys('sk-ok')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))

  await waitFor(() =>
    expect(toast.error).toHaveBeenCalledWith(
      'no Uter-API channel could be created'
    )
  )
  expect(toast.success).not.toHaveBeenCalled()
  expect(
    screen.getByRole('tab', { name: /Other & Confirm/ })
  ).toBeInTheDocument()
})

// ── 分组查询失败 / 空目录 ──────────────────────────────────────

test('Uter-API 分组列表为空：分组下拉无可选项且无法创建', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({ groups: [] })
  await pickUterApi(user)

  await user.click(screen.getByRole('combobox', { name: 'Group' }))
  await waitFor(() => expect(screen.queryAllByRole('option')).toHaveLength(0))
  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))
  await waitFor(() =>
    expect(toast.error).toHaveBeenCalledWith(
      'Choose a group and enter at least one API key'
    )
  )
})

test('Uter-API 分组查询失败：显示上游未配置提示与重试，而不是空分组', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({ groupsError: true })
  await pickUterApi(user)

  expect(
    await screen.findByText(/Unable to load Uter-API billing groups/)
  ).toBeVisible()
  expect(
    screen.getByText(/Check that the Uter-API upstream URL is configured/)
  ).toBeVisible()
  expect(
    screen.queryByRole('combobox', { name: 'Group' })
  ).not.toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Retry' })).toBeInTheDocument()
})

test('Uter-API 向导不再展示 Fetch prices 独立步骤，价格控件在价格与定价步骤', async () => {
  const user = userEvent.setup()
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')

  expect(screen.queryByRole('tab', { name: /Fetch prices/ })).toBeNull()
  expect(screen.queryByText('No published prices for this group.')).toBeNull()
  await user.click(screen.getByRole('tab', { name: /Prices & Pricing/ }))
  expect(screen.getByRole('group', { name: 'Channel pricing' })).toBeVisible()
  expect(
    screen.queryByText(
      'Fetch prices, configure pricing rules and automatic updates in Model Settings → Sync pricing, after the channel is created.'
    )
  ).toBeNull()
})

// ── 编辑态：type 1001 走普通编辑路径 ──────────────────────────────

test('Uter-API 编辑态展示并可修改分组，PUT 保存分组绑定，保留 Base URL 与 Key 输入', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    id: 4242,
    type: CHANNEL_TYPE_UTER_API,
    name: 'Uter-API existing',
    base_url: 'https://uter.api.example',
    key: 'sk-existing',
  })
  mocks = setupWizardApiMocks({
    editingRow: row,
    billingGroups: [{ channelId: 4242, group: 'Claude-kiro' }],
  })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Uter-API existing')

  // 编辑态必须能看到分组下拉，并回显已保存的分组。
  const groupCombo = await screen.findByRole('combobox', { name: 'Group' })
  await waitFor(() =>
    expect(api.get).toHaveBeenCalledWith(
      '/api/channel-setting/4242/upstream_billing_group'
    )
  )
  await waitFor(() =>
    expect(api.get).toHaveBeenCalledWith(
      '/api/channel-setting/4242/upstream_billing_group'
    )
  )
  expect(screen.getByRole('textbox', { name: 'Base URL' })).toBeVisible()
  // The stored key is masked until reveal; assert the key textarea by name.
  expect(screen.getByRole('textbox', { name: 'API Key' })).toBeVisible()

  // 改选另一个分组并提交：分组身份必须随主渠道 PUT 一次提交，不能再在保存后
  // 追加专用端点写入，否则重验可能读到旧分组。
  await user.click(groupCombo)
  await user.click(
    await screen.findByRole('option', { name: /Claude Standard/i })
  )
  await user.click(screen.getByRole('button', { name: 'Update Channel' }))
  const channelPut = mocks.putSpy.mock.calls.find(
    (call: unknown[]) => call[0] === '/api/channel-setting/'
  )
  expect(channelPut).toBeDefined()
  // 保存的是纯分组 key（Claude-max），不是下拉 value 的 Uter-API- 前缀形式。
  expect(channelPut?.[1]).toMatchObject({
    id: 4242,
    upstream_billing_group: 'Claude-max',
  })
  expect(
    mocks.putSpy.mock.calls.some(
      (call: unknown[]) =>
        call[0] === '/api/channel-setting/4242/upstream_billing_group'
    )
  ).toBe(false)
  expect(mocks.postSpy).not.toHaveBeenCalled()

  // 保存后重新打开编辑抽屉：下拉框必须回显刚保存的分组 label，
  // 不能停留在旧值或退化成原始 value（Uter-API-Claude-max）。
  mocks.client.clear()
  cleanup()
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  const reopenedCombo = await screen.findByRole('combobox', { name: 'Group' })
  await waitFor(() =>
    expect(reopenedCombo).toHaveTextContent('Claude Standard')
  )
  expect(reopenedCombo).not.toHaveTextContent('Claude Economy')
  expect(reopenedCombo).not.toHaveTextContent('Uter-API-')
})

test('Uter-API 创建态密钥留空时，获取模型步骤可同步模型信息且不跳回连接步骤', async () => {
  // 回归：Uter-API 密钥来自系统设置，创建态可以留空。过去 handleFetchModels
  // 无条件要求 form.key 非空，点「Sync model information」会被跳回连接步骤，
  // 导致「全部选择」永远 disabled、无法选全部模型。
  const user = userEvent.setup()
  await pickUterApi(user)
  await pickGroup(user, 'Claude Economy')
  // 不填 key，直接切到「获取模型」步骤。
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await screen.findByRole('tabpanel', { name: /Connection & Models/ })

  await user.click(
    screen.getByRole('button', { name: /Sync model information/i })
  )
  await waitFor(() =>
    expect(api.get).toHaveBeenCalledWith('/api/channel-setting/models')
  )
  // 仍停留在获取模型步骤，没有被跳回连接步骤。
  expect(
    screen.getByRole('tab', { name: /Connection & Models/ })
  ).toHaveAttribute('aria-selected', 'true')
})

// ── 选择分组后自动填入该分组已保存的密钥 ────────────────────────

/** 在系统设置里给 Claude-kiro / Claude-max 各配一把已存密钥，并打通 step-up 揭示。 */
function setupGroupKeyAutofillMocks() {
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
              subscription: {
                slots: [
                  { id: 'slot-kiro', api_key: 'sk-kiro****1' },
                  { id: 'slot-max', api_key: 'sk-max****2' },
                ],
              },
            }),
          },
          {
            key: 'channel_provider.subscription.credential_slots',
            value: JSON.stringify([
              { id: 'slot-kiro', group: 'Claude-kiro', mode: 'single' },
              { id: 'slot-max', group: 'Claude-max', mode: 'single' },
            ]),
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
            proof_token: 'proof-group-key',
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
          data: { key: 'slot', value: 'sk-kiro-real-key' },
        },
      } as never
    }
    return { data: { success: true, data: { created: 1 } } } as never
  })
}

test('选择分组只切换分组，不自动揭示该分组密钥', async () => {
  const user = userEvent.setup()
  setupGroupKeyAutofillMocks()
  await pickUterApi(user)

  await pickGroup(user, 'Claude Economy')

  expect(screen.getByLabelText('API keys')).toHaveValue('')
  expect(api.post).not.toHaveBeenCalledWith(
    '/api/verify',
    expect.anything(),
    expect.anything()
  )
  expect(api.post).not.toHaveBeenCalledWith(
    '/api/option/channel-provider/channel_provider.subscription.slot_slot-kiro_api_key/reveal',
    undefined,
    expect.anything()
  )
})

test('用户已手工输入密钥时切换分组不覆盖已有内容', async () => {
  const user = userEvent.setup()
  setupGroupKeyAutofillMocks()
  await pickUterApi(user)
  typeKeys('sk-my-manual-key')

  await pickGroup(user, 'Claude Economy')

  expect(screen.getByLabelText('API keys')).toHaveValue('sk-my-manual-key')
  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/verify',
    expect.anything(),
    expect.anything()
  )
})

test('已存密钥提示只显示所选分组对应的那一把，不列出其他分组的密钥', async () => {
  const user = userEvent.setup()
  setupGroupKeyAutofillMocks()
  await pickUterApi(user)

  // 未选分组时不能把系统设置里所有分组的密钥回显出来。
  expect(screen.queryByTestId('uterapi-subscription-key-hint')).toBeNull()

  await pickGroup(user, 'Claude Economy')

  // 掩码回显在密钥输入框内，不带排序序号；下方只保留说明文案。
  const keyField = screen.getByLabelText('API keys')
  expect(keyField.getAttribute('placeholder')).toBe('sk-kiro****1')
  const hint = await screen.findByTestId('uterapi-subscription-key-hint')
  expect(hint.textContent).toBe(
    'Selected group: Claude Economy. Leave empty to use the saved Uter-API subscription keys.'
  )
  expect(hint.textContent).not.toContain('sk-max****2')

  // 切换分组只更新掩码提示，不揭示密钥，也不弹二次验证。
  await pickGroup(user, 'Claude Standard')
  const switched = await screen.findByTestId('uterapi-subscription-key-hint')
  expect(screen.getByLabelText('API keys').getAttribute('placeholder')).toBe(
    'sk-max****2'
  )
  expect(switched.textContent).not.toContain('sk-kiro****1')
})

test('系统设置中没有所选分组的密钥时不填入也不弹验证框', async () => {
  const user = userEvent.setup()
  // 默认 mocks 只有顶层 subscription.api_key，没有分组槽位元数据。
  await pickUterApi(user)

  await pickGroup(user, 'Claude Economy')

  expect(screen.getByLabelText('API keys')).toHaveValue('')
  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/verify',
    expect.anything(),
    expect.anything()
  )
})

test('Uter-API 自动填入按钮位于身份验证区，点击后只填入 API 地址', async () => {
  const user = userEvent.setup()
  mocks = setupWizardApiMocks({
    extraGet: (url) => {
      if (url === '/api/option/') {
        return [
          {
            key: 'ChannelProviderCredentialMasks',
            value: JSON.stringify({
              subscription: { api_key: 'sub-key****1' },
            }),
          },
          {
            key: 'channel_provider.subscription.api_url',
            value: 'https://uter-api.example.com',
          },
        ]
      }
      return undefined
    },
  })
  await pickUterApi(user)

  // 按钮必须位于身份验证区，而不是连接区最上方。
  const authSection = screen.getByRole('heading', {
    name: 'Authentication',
  }).parentElement?.parentElement
  const button = screen.getByTestId('credentials-autofill-button')
  expect(authSection).not.toBeNull()
  expect(authSection).toContainElement(button)
  expect(screen.getByLabelText('API address')).toHaveValue('')

  await user.click(button)

  await waitFor(() =>
    expect(screen.getByLabelText('API address')).toHaveValue(
      'https://uter-api.example.com'
    )
  )
  // Uter-API 下按钮只填地址：不弹验证框、不预先展开分组密钥槽位。
  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/verify',
    expect.anything(),
    expect.anything()
  )
})

// ── 品牌 Logo：分组选择预填内置初始值，且不覆盖手填 ──────────────

test('Uter-API 选择 Claude 分组后品牌编辑区预填内置 logo', async () => {
  const user = userEvent.setup()
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))

  expect(screen.getByLabelText('Logo image')).toHaveValue(
    '/brand-logos/claude-light.png'
  )
  expect(screen.getByLabelText('Dark logo image')).toHaveValue(
    '/brand-logos/claude-dark.png'
  )
})

test('Uter-API 切换分组时更新预填 logo，但保留手工填写的 logo', async () => {
  mocks = setupWizardApiMocks({
    groups: [
      { key: 'Claude-max', name: 'Claude Standard', ratio: 2.5 },
      { key: 'Codex Pro', name: 'Codex Standard', ratio: 0.4 },
    ],
  })
  const user = userEvent.setup()
  await pickUterApi(user)
  await pickGroup(user, 'Claude Standard')

  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))
  expect(screen.getByLabelText('Logo image')).toHaveValue(
    '/brand-logos/claude-light.png'
  )

  // 操作者手填的 logo 在切换分组后必须保留。
  await user.clear(screen.getByLabelText('Logo image'))
  await user.type(
    screen.getByLabelText('Logo image'),
    'https://cdn.example/custom.png'
  )
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await pickGroup(user, 'Codex Standard')
  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))

  expect(screen.getByLabelText('Logo image')).toHaveValue(
    'https://cdn.example/custom.png'
  )
})

// ── 编辑态：改上游分组必须同步分组家族的内置 logo ────────────────

test('Uter-API 编辑态改分组时按家族更新内置 logo', async () => {
  const user = userEvent.setup()
  // 落库为 Claude 的内置 pair，模拟此前按分组自动写入的渠道。
  const row = makeEditingChannel({
    id: 4242,
    type: CHANNEL_TYPE_UTER_API,
    name: 'Claude-Max',
    base_url: 'https://uter.api.example',
    key: 'sk-existing',
    settings: JSON.stringify({
      branding: {
        logo: '/brand-logos/claude-light.png',
        logo_dark: '/brand-logos/claude-dark.png',
      },
    }),
  })
  mocks = setupWizardApiMocks({
    editingRow: row,
    groups: [
      { key: 'Claude-max', name: 'Claude Standard', ratio: 2.5 },
      { key: 'Codex Pro', name: 'Codex Standard', ratio: 0.4 },
    ],
    extraGet: (url) => {
      if (url === '/api/channel-setting/4242/upstream_billing_group') {
        return { channel_id: 4242, group: 'Claude-max' }
      }
      return undefined
    },
  })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Claude-Max')

  await user.click(await screen.findByRole('combobox', { name: 'Group' }))
  await user.click(
    await screen.findByRole('option', { name: /Codex Standard/i })
  )
  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))

  expect(screen.getByLabelText('Logo image')).toHaveValue(
    '/brand-logos/openai-light.png'
  )
  expect(screen.getByLabelText('Dark logo image')).toHaveValue(
    '/brand-logos/openai-dark.png'
  )
})

test('Uter-API 编辑态手填 logo 改分组时不被覆盖', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    id: 4242,
    type: CHANNEL_TYPE_UTER_API,
    name: 'Claude-Basic',
    base_url: 'https://uter.api.example',
    key: 'sk-existing',
    settings: JSON.stringify({
      branding: {
        logo: 'https://cdn.example/custom.png',
        logo_dark: 'https://cdn.example/custom-dark.png',
      },
    }),
  })
  mocks = setupWizardApiMocks({
    editingRow: row,
    groups: [
      { key: 'Claude-max', name: 'Claude Standard', ratio: 2.5 },
      { key: 'Codex Pro', name: 'Codex Standard', ratio: 0.4 },
    ],
    extraGet: (url) => {
      if (url === '/api/channel-setting/4242/upstream_billing_group') {
        return { channel_id: 4242, group: 'Claude-max' }
      }
      return undefined
    },
  })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Claude-Basic')

  await user.click(await screen.findByRole('combobox', { name: 'Group' }))
  await user.click(
    await screen.findByRole('option', { name: /Codex Standard/i })
  )
  await user.click(screen.getByRole('tab', { name: /Other & Confirm/ }))

  expect(screen.getByLabelText('Logo image')).toHaveValue(
    'https://cdn.example/custom.png'
  )
  expect(screen.getByLabelText('Dark logo image')).toHaveValue(
    'https://cdn.example/custom-dark.png'
  )
})
