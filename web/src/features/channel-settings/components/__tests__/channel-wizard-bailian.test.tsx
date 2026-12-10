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
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { useAuthStore } from '@/stores/auth-store'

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

// The dedicated Uter-Bailian brand channel owns the six-step wizard.
const CHANNEL_TYPE_UTER_BAILIAN = 1005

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

async function pickBailian(user: ReturnType<typeof userEvent.setup>) {
  render(<WizardHarness client={mocks.client} />)
  // The dedicated brand channel is listed as Uter-Bailian (1005).
  const option = await screen.findByRole('option', {
    name: /^Uter-Bailian\b/i,
  })
  await user.click(option)
}

// ── 创建态：四步与面板 ─────────────────────────────────────────

test('百炼创建向导展示四步，Connection & Models 显示百炼专属面板', async () => {
  const user = userEvent.setup()
  await pickBailian(user)

  expect(screen.getAllByRole('tab')).toHaveLength(4)
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  expect(await screen.findByText('Alibaba Bailian')).toBeVisible()
  expect(
    screen.getByText(
      'Sync the upstream catalog, model metadata and reference prices before choosing models.'
    )
  ).toBeVisible()
  expect(
    screen.queryByRole('button', { name: /Sync model information/ })
  ).toBeNull()
})

test('百炼创建态显示凭证分组、密钥形式与逐行掩码', async () => {
  const user = userEvent.setup()
  await pickBailian(user)

  expect(
    await screen.findByText(
      /Credential group: Uter-Bailian\. Key format: multi-line, one key per line; a single key occupies one line\./
    )
  ).toBeVisible()
  // 已存密钥直接回显在密钥输入框里，且不再带排序序号。
  const keyField = screen.getByPlaceholderText(
    (_, element) =>
      element?.getAttribute('placeholder') === 'bailian-key****one'
  )
  expect(keyField).toBeVisible()
  const hint = await screen.findByTestId('bailian-saved-key-hint')
  expect(hint.textContent).toBe(
    'Leave empty to use the Alibaba Bailian key saved in System Settings'
  )
})

test('百炼向导不再展示 Fetch prices 独立步骤，价格控件在 Other Settings', async () => {
  const user = userEvent.setup()
  await pickBailian(user)

  expect(screen.queryByRole('tab', { name: /Fetch prices/ })).toBeNull()
  await user.click(screen.getByRole('tab', { name: /Other Settings/ }))
  expect(screen.getByRole('group', { name: 'Channel pricing' })).toBeVisible()
  expect(
    screen.queryByText(
      'Fetch prices, configure pricing rules and automatic updates in Model Settings → Sync pricing, after the channel is created.'
    )
  ).toBeNull()
})

// ── 草稿门禁：无 key / 无 base_url 不自动建草稿 ──────────────────

test('百炼无 key 时不自动创建草稿', async () => {
  const user = userEvent.setup()
  await pickBailian(user)
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await screen.findByText('Alibaba Bailian')

  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/channel-setting/draft',
    expect.anything(),
    expect.anything()
  )
})

test('百炼填写密钥后未点击创建草稿仍不自动建草稿', async () => {
  const user = userEvent.setup()
  await pickBailian(user)

  await user.click(screen.getByRole('combobox', { name: 'Add Mode' }))
  await user.click(
    await screen.findByRole('option', {
      name: 'Multi-Key Mode (multiple keys, one channel)',
    })
  )
  await user.click(screen.getByRole('combobox', { name: 'Multi-Key Strategy' }))
  await user.click(await screen.findByRole('option', { name: 'Polling' }))
  fireEvent.change(screen.getByLabelText(/API Key/), {
    target: { value: 'sk-ws-a' },
  })

  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await screen.findByRole('button', { name: 'Fetch from Upstream' })

  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/channel-setting/draft',
    expect.anything(),
    expect.anything()
  )
})

test('百炼创建态支持三种密钥添加模式', async () => {
  const user = userEvent.setup()
  await pickBailian(user)

  await user.click(screen.getByRole('combobox', { name: 'Add Mode' }))
  for (const option of [
    'Single Key',
    'Batch Add (one key per line)',
    'Multi-Key Mode (multiple keys, one channel)',
  ]) {
    expect(await screen.findByRole('option', { name: option })).toBeVisible()
  }
  await user.click(
    await screen.findByRole('option', {
      name: 'Multi-Key Mode (multiple keys, one channel)',
    })
  )

  expect(
    await screen.findByRole('combobox', { name: 'Multi-Key Strategy' })
  ).toBeVisible()
})

test('百炼多密钥向导尚无价格行时，从上游获取仍展示已发现模型', async () => {
  const user = userEvent.setup()
  mocks.postSpy.mockImplementation(async (url: string) => {
    if (url === '/api/channel-setting') {
      return { data: { success: true, data: { id: 77 } } } as never
    }
    if (url === '/api/channel-setting/fetch_models') {
      return {
        data: { success: true, data: ['upstream-model'] },
      } as never
    }
    return { data: { success: true, data: {} } } as never
  })

  await pickBailian(user)
  await user.click(screen.getByRole('combobox', { name: 'Add Mode' }))
  await user.click(
    await screen.findByRole('option', {
      name: 'Multi-Key Mode (multiple keys, one channel)',
    })
  )
  await user.click(screen.getByRole('combobox', { name: 'Multi-Key Strategy' }))
  await user.click(await screen.findByRole('option', { name: 'Polling' }))
  fireEvent.change(screen.getByLabelText(/API Key/), {
    target: { value: 'sk-ws-a\nsk-ws-b\nsk-ws-c' },
  })

  // The wizard no longer creates a draft from the pricing step. Discovery
  // must work with no persisted price row at all.
  expect(
    mocks.postSpy.mock.calls.filter(
      (call: unknown[]) => call[0] === '/api/channel-setting/draft'
    )
  ).toHaveLength(0)

  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await user.click(screen.getByRole('button', { name: 'Fetch from Upstream' }))

  // No channel row means the Bailian catalogue has not written any price row.
  // That must not turn a successful upstream discovery into "no models".
  expect(
    await screen.findByRole('checkbox', { name: 'upstream-model' })
  ).toBeVisible()
  expect(screen.queryByText('No models returned by the upstream')).toBeNull()

  // 百炼与 Uter-Claude 一样：最终提交直接创建真实渠道，不生成草稿。
  await user.click(screen.getByRole('checkbox', { name: 'upstream-model' }))
  await user.click(screen.getByRole('tab', { name: /Other Settings/ }))
  await user.click(screen.getByRole('button', { name: 'Create Channel' }))
  await waitFor(() =>
    expect(mocks.postSpy).toHaveBeenCalledWith(
      '/api/channel-setting',
      expect.objectContaining({
        mode: 'multi_to_single',
        multi_key_mode: 'polling',
        channel: expect.objectContaining({
          key: 'sk-ws-a\nsk-ws-b\nsk-ws-c',
        }),
      }),
      expect.anything()
    )
  )
  expect(
    mocks.postSpy.mock.calls.filter(
      (call: unknown[]) => call[0] === '/api/channel-setting/draft'
    )
  ).toHaveLength(0)
})

test('百炼编辑态价格目录为空时，从上游获取仍展示已发现模型', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_BAILIAN,
    name: 'Bailian empty price catalogue',
    base_url: 'https://myws.cn-beijing.maas.aliyuncs.com/api/v1',
    key: 'sk-existing',
    models: 'existing-model',
  })
  mocks = setupWizardApiMocks({ editingRow: row, pricingRows: [] })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Bailian empty price catalogue')
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))

  await user.click(screen.getByRole('button', { name: 'Fetch from Upstream' }))

  expect(
    await screen.findByRole('checkbox', { name: 'upstream-model' })
  ).toBeVisible()
  expect(
    screen.queryByText('Models without a usable price are hidden.')
  ).toBeNull()
})

test('百炼编辑态从上游获取后会重新计算目录覆盖率', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_BAILIAN,
    name: 'Bailian stale coverage',
    base_url: 'https://myws.cn-beijing.maas.aliyuncs.com/api/v1',
    key: 'sk-existing',
    models: 'qwen-a,MiniMax/MiniMax-M2.1',
  })
  let coverageCalls = 0
  const coverage = {
    matched: 1,
    channel_models: 2,
    unmatched: 1,
    models: [
      {
        model_name: 'MiniMax/MiniMax-M2.1',
        in_catalog: false,
        action: 'REVIEW_REQUIRED',
      },
    ],
  }
  mocks = setupWizardApiMocks({
    editingRow: row,
    extraGet: (url) => {
      if (typeof url === 'string' && url.includes('/bailian/coverage')) {
        coverageCalls += 1
        return coverage
      }
      return undefined
    },
  })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Bailian stale coverage')
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  expect(await screen.findByText(/1 unmatched/)).toBeVisible()
  expect(screen.getAllByText(/MiniMax\/MiniMax-M2\.1/).length).toBeGreaterThan(
    0
  )
  const callsBeforeFetch = coverageCalls

  await user.click(screen.getByRole('button', { name: 'Fetch from Upstream' }))

  await waitFor(() => expect(coverageCalls).toBeGreaterThan(callsBeforeFetch))
})

test('百炼已有价格行时，从上游获取仍展示全部已发现模型', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_BAILIAN,
    name: 'Bailian partial price catalogue',
    base_url: 'https://myws.cn-beijing.maas.aliyuncs.com/api/v1',
    key: 'sk-existing',
    models: 'existing-model',
  })
  mocks = setupWizardApiMocks({
    editingRow: row,
    pricingRows: [
      {
        channel_id: row.id,
        model_name: 'priced-model',
        provider: 'alibaba-bailian',
        region: '',
        deployment_id: '',
        pricing_status: 'configured',
        pricing_version: 'v1',
      },
    ],
    extraGet: (url) =>
      url === '/api/channel-setting/fetch_models/42'
        ? ['priced-model', 'unpriced-model']
        : undefined,
  })
  render(<WizardHarness client={mocks.client} currentRow={row} />)

  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Bailian partial price catalogue')
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await user.click(screen.getByRole('button', { name: 'Fetch from Upstream' }))

  expect(
    await screen.findByRole('checkbox', { name: 'priced-model' })
  ).toBeVisible()
  expect(
    await screen.findByRole('checkbox', { name: 'unpriced-model' })
  ).toBeVisible()
  expect(
    screen.queryByText('Models without a usable price are hidden.')
  ).toBeNull()
})

// ── 手动同步：refresh / apply ───────────────────────────────────

test('百炼创建态无草稿时不展示目录同步按钮', async () => {
  const user = userEvent.setup()
  await pickBailian(user)
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await screen.findByText('Alibaba Bailian')

  // The sync/apply controls require a persisted channel; before the draft is
  // created the panel only shows the region/workspace editor.
  expect(
    screen.queryByRole('button', { name: 'Sync channel catalog' })
  ).toBeNull()
  expect(
    screen.queryByRole('button', { name: 'Apply catalog metadata' })
  ).toBeNull()
})

test('百炼编辑态可手动 Sync channel catalog 并写入 refresh 请求', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_BAILIAN,
    name: 'Bailian existing',
    base_url: 'https://myws.cn-beijing.maas.aliyuncs.com/api/v1',
    key: 'sk-existing',
  })
  mocks = setupWizardApiMocks({ editingRow: row })
  mocks.postSpy.mockResolvedValue({
    data: { success: true, data: { actual_models: 2 } },
  } as never)
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Bailian existing')
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))

  await user.click(
    await screen.findByRole('button', { name: 'Sync channel catalog' })
  )
  await waitFor(() =>
    expect(mocks.postSpy).toHaveBeenCalledWith(
      '/api/ratio_sync/bailian/catalog/refresh',
      expect.objectContaining({ channel_id: 42 })
    )
  )
})

// ── 编辑态：不自动拉价、baseUrlChanged 警告 ──────────────────────

test('百炼编辑态不自动触发 catalog apply', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_BAILIAN,
    name: 'Bailian existing',
    base_url: 'https://myws.cn-beijing.maas.aliyuncs.com/api/v1',
    key: 'sk-existing',
  })
  mocks = setupWizardApiMocks({ editingRow: row })
  mocks.postSpy.mockResolvedValue({
    data: { success: true, data: {} },
  } as never)
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Bailian existing')
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await screen.findByText('Alibaba Bailian')

  expect(mocks.postSpy).not.toHaveBeenCalledWith(
    '/api/ratio_sync/bailian/catalog/apply',
    expect.anything()
  )
})

test('百炼编辑态可切换 Region 与 Workspace ID', async () => {
  const user = userEvent.setup()
  const row = makeEditingChannel({
    type: CHANNEL_TYPE_UTER_BAILIAN,
    name: 'Bailian existing',
    base_url: 'https://myws.cn-beijing.maas.aliyuncs.com/api/v1',
    key: 'sk-existing',
  })
  mocks = setupWizardApiMocks({ editingRow: row })
  render(<WizardHarness client={mocks.client} currentRow={row} />)
  await user.click(
    await screen.findByRole('button', { name: 'Back to configuration' })
  )
  await screen.findByDisplayValue('Bailian existing')
  await user.click(screen.getByRole('tab', { name: /Connection & Models/ }))
  await screen.findByText('Alibaba Bailian')

  expect(await screen.findByDisplayValue('myws')).toBeVisible()
  expect(screen.getByRole('combobox', { name: 'Region' })).toBeVisible()
  // BaseUrlChanged refresh is a Uter-Router-only behaviour; Bailian must not
  // surface it.
  expect(screen.queryByText('Gateway address changed')).toBeNull()
})

// ── 回归：选择更多模型后必须重新 apply 目录价格 ─────────────────
// BailianPricingRecords only writes price rows for the models passed at apply
// time. The auto-price key therefore has to change when the model set grows,
// otherwise a 62-model apply followed by "select all 278" leaves the extra
// models permanently unpriced.
test('百炼自动拉价 key 随模型集合变化，顺序无关', async () => {
  const { bailianAutoPriceKey } = await import('../../lib/bailian-auto-price')
  const small = bailianAutoPriceKey(42, ['model-a', 'model-b'])
  const grown = bailianAutoPriceKey(42, ['model-a', 'model-b', 'model-c'])
  expect(grown).not.toBe(small)

  // Order and duplicates must not create a new key (no needless re-apply).
  expect(bailianAutoPriceKey(42, ['model-b', 'model-a', 'model-b'])).toBe(small)
  // A different channel never shares the key.
  expect(bailianAutoPriceKey(43, ['model-a', 'model-b'])).not.toBe(small)
})
