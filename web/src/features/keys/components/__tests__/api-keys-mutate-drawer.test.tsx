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
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, test, vi } from 'vitest'

// 本测试聚焦 API Key 抽屉表单；策略链接依赖 RouterProvider，与被测行为无关。
vi.mock(
  '@/features/system-settings/request-policies/related-policy-link',
  () => ({
    RelatedPolicyLink: () => null,
  })
)

const { createInstance } = await import('i18next')
const { I18nextProvider, initReactI18next } = await import('react-i18next')
const { QueryClient, QueryClientProvider } =
  await import('@tanstack/react-query')
const { api } = await import('@/lib/api')
const { ApiKeysProvider } = await import('../api-keys-provider')
const { ApiKeysMutateDrawer } = await import('../api-keys-mutate-drawer')
const { useAuthStore } = await import('@/stores/auth-store')

const i18n = createInstance()
await i18n.use(initReactI18next).init({
  lng: 'en',
  resources: { en: { translation: {} } },
})

type ApiMethod = (url: string, data?: unknown) => Promise<{ data: unknown }>
type MockableApi = {
  get: ApiMethod
  post: ApiMethod
}
type RenderedDrawer = {
  queryClient: InstanceType<typeof QueryClient>
  unmount: () => void
}
type DrawerUser = {
  id: number
  username: string
  role: number
  group?: string
}

const apiClient = api as unknown as MockableApi
const originalGet = apiClient.get
const originalPost = apiClient.post
let renderedDrawer: RenderedDrawer | null = null

function installApiFixtures(
  createdPayloads: Array<Record<string, unknown>>,
  channels: string[] = ['Claude-Max', 'GPT-Pro']
) {
  apiClient.get = async (url) => {
    switch (url) {
      case '/api/status':
        return { data: { data: { default_use_auto_group: true } } }
      case '/api/user/models':
        return { data: { success: true, data: [] } }
      case '/api/user/self/groups':
        return {
          data: {
            success: true,
            data: {
              auto: { desc: 'Automatic routing', ratio: 'auto' },
              default: { desc: 'Standard access', ratio: 1 },
              vip: { desc: 'Priority access', ratio: 2 },
            },
          },
        }
      case '/api/token/auto-groups':
        return {
          data: {
            success: true,
            data: { groups: ['vip', 'default'], max_count: 3 },
          },
        }
      case '/api/user/self/channels':
        return { data: { success: true, data: channels } }
      default:
        throw new Error(`Unexpected GET ${url}`)
    }
  }
  apiClient.post = async (url, data) => {
    expect(url).toBe('/api/token/')
    expect(data && typeof data === 'object').toBeTruthy()
    createdPayloads.push(data as Record<string, unknown>)
    return { data: { success: true, data: {} } }
  }
}

async function renderCreateDrawer(
  user: DrawerUser = {
    id: 1,
    username: 'root',
    role: 100,
    group: 'default',
  }
): Promise<void> {
  useAuthStore.getState().auth.setUser(user)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const freshAt = Date.now() + 60_000
  queryClient.setQueryData(
    ['status'],
    { default_use_auto_group: true },
    { updatedAt: freshAt }
  )
  queryClient.setQueryData(
    ['user-models'],
    { success: true, data: [] },
    { updatedAt: freshAt }
  )
  queryClient.setQueryData(
    ['user-groups'],
    {
      success: true,
      data: {
        auto: { desc: 'Automatic routing', ratio: 'auto' },
        default: { desc: 'Standard access', ratio: 1 },
        vip: { desc: 'Priority access', ratio: 2 },
      },
    },
    { updatedAt: freshAt }
  )
  queryClient.setQueryData(
    ['token-auto-groups'],
    {
      success: true,
      data: { groups: ['vip', 'default'], max_count: 3 },
    },
    { updatedAt: freshAt }
  )
  const view = render(
    <QueryClientProvider client={queryClient}>
      <I18nextProvider i18n={i18n}>
        <ApiKeysProvider>
          <ApiKeysMutateDrawer open onOpenChange={() => undefined} />
        </ApiKeysProvider>
      </I18nextProvider>
    </QueryClientProvider>
  )
  renderedDrawer = { queryClient, unmount: view.unmount }
  await waitFor(
    () => {
      const saveButton = findButton('Save changes', false)
      expect(saveButton).toBeEnabled()
    },
    { timeout: 1500 }
  )
}

function findButton(text: string, required: true): HTMLButtonElement
function findButton(text: string, required: false): HTMLButtonElement | null
function findButton(text: string, required = true): HTMLButtonElement | null {
  const button = screen
    .queryAllByRole<HTMLButtonElement>('button')
    .find((candidate) => candidate.textContent?.includes(text))
  if (required && !button) {
    throw new Error(`Expected button containing "${text}"`)
  }
  return button ?? null
}

function getControlByLabel(labelText: 'Name' | 'Quantity'): HTMLInputElement
function getControlByLabel(labelText: 'Group'): HTMLButtonElement
function getControlByLabel(labelText: 'Auto group order'): HTMLElement
function getControlByLabel(labelText: string): HTMLElement {
  const label = [...document.querySelectorAll<HTMLLabelElement>('label')].find(
    (candidate) => {
      const text = candidate.textContent?.trim()
      // 必填字段在文案后渲染一个星号（UDS8-S19），两种形式都精确匹配，
      // 不把「包含」当命中，避免误取相邻字段。
      return text === labelText || text === `${labelText} *`
    }
  )
  if (!label) {
    throw new Error(`Expected label "${labelText}"`)
  }

  const control =
    label.control ??
    label
      .closest('[data-slot="form-item"]')
      ?.querySelector<HTMLElement>(
        '[data-slot="form-control"], input, textarea, button[role="combobox"], [role="group"]'
      )
  if (!control) {
    throw new Error(`Expected control for label "${labelText}"`)
  }
  return control
}

function changeInput(input: HTMLInputElement, value: string): void {
  fireEvent.input(input, { target: { value } })
}

async function selectChannel(channelName = 'Claude-Max'): Promise<void> {
  const user = userEvent.setup()
  const triggers = [
    ...document.querySelectorAll<HTMLButtonElement>('button[role="combobox"]'),
  ]
  const channelTrigger = triggers.find((candidate) =>
    candidate.textContent?.includes('Select a channel')
  )
  if (!channelTrigger) {
    throw new Error(
      `Expected channel combobox, got: ${triggers
        .map((item) => item.textContent)
        .join(' | ')}`
    )
  }
  await user.click(channelTrigger)
  const option = await screen.findByRole('option', { name: channelName })
  await user.click(option)
}

function selectComboboxOption(
  trigger: HTMLButtonElement,
  optionDescription: string
): void {
  fireEvent.click(trigger)
  const option = [
    ...document.querySelectorAll<HTMLElement>('[data-slot="command-item"]'),
  ].find((candidate) => candidate.textContent?.includes(optionDescription))
  if (!option) {
    throw new Error(`Expected option containing "${optionDescription}"`)
  }
  fireEvent.click(option)
}

afterEach(() => {
  apiClient.get = originalGet
  apiClient.post = originalPost
  useAuthStore.getState().auth.reset()
  localStorage.clear()
  if (renderedDrawer) {
    renderedDrawer.unmount()
    renderedDrawer.queryClient.clear()
    renderedDrawer = null
  }
})

describe('API keys mutate drawer Auto group integration', () => {
  test('inherits the root Auto order and sends an empty override for every batch-created key', async () => {
    const createdPayloads: Array<Record<string, unknown>> = []
    installApiFixtures(createdPayloads)
    await renderCreateDrawer()

    const groupTrigger = getControlByLabel('Group')
    expect(groupTrigger.textContent?.includes('auto')).toBe(true)
    expect(
      document.body.textContent?.includes(
        'Using the complete global Auto order (2 groups)'
      )
    ).toBe(true)
    expect(
      [
        ...document.querySelectorAll('[data-slot="global-auto-order-name"]'),
      ].map((item) => item.textContent)
    ).toEqual(['vip', 'default'])
    expect(findButton('Restore global Auto', true).disabled).toBe(true)

    changeInput(getControlByLabel('Name'), 'batch')
    changeInput(getControlByLabel('Quantity'), '2')
    await selectChannel()
    fireEvent.click(findButton('Save changes', true))
    await waitFor(() => expect(createdPayloads).toHaveLength(2))

    expect(createdPayloads.length).toBe(2)
    expect(createdPayloads[0]?.name).toBe('batch')
    for (const payload of createdPayloads) {
      expect(payload.group).toBe('auto')
      expect(payload.auto_groups).toEqual([])
      expect(payload.cross_group_retry).toBe(true)
    }
  })

  test('preserves an unsaved custom order and mode after Auto to ordinary to Auto changes', async () => {
    const createdPayloads: Array<Record<string, unknown>> = []
    installApiFixtures(createdPayloads)
    await renderCreateDrawer()

    const autoOrderControl = getControlByLabel('Auto group order')
    const addGroupTrigger = autoOrderControl.querySelector<HTMLButtonElement>(
      'button[role="combobox"]'
    )
    if (!addGroupTrigger) {
      throw new Error('Expected Auto group order combobox')
    }
    selectComboboxOption(addGroupTrigger, 'Priority access')

    expect(
      document.querySelector('button[aria-label="Remove vip"]')
    ).toBeTruthy()
    expect(document.body.textContent?.includes('1 / 3 groups selected')).toBe(
      true
    )
    expect(findButton('Restore global Auto', true).disabled).toBe(false)

    const groupTrigger = getControlByLabel('Group')
    selectComboboxOption(groupTrigger, 'Standard access')
    expect(document.querySelector('button[aria-label="Remove vip"]')).toBe(null)
    selectComboboxOption(groupTrigger, 'Automatic routing')

    expect(
      document.querySelector('button[aria-label="Remove vip"]')
    ).toBeTruthy()
    expect(document.body.textContent?.includes('1 / 3 groups selected')).toBe(
      true
    )
    expect(findButton('Restore global Auto', true).disabled).toBe(false)

    changeInput(getControlByLabel('Name'), 'custom')
    await selectChannel()
    fireEvent.click(findButton('Save changes', true))
    await waitFor(() => expect(createdPayloads).toHaveLength(1))
    expect(createdPayloads[0]?.auto_groups).toEqual(['vip'])
  })
})

describe('API keys mutate drawer group permissions', () => {
  const cases = [
    {
      name: '普通用户分组跟随账号分组且不可更改',
      authGroup: 'vip',
      expectedGroup: 'vip',
    },
    {
      name: '普通用户账号无分组时固定为 default',
      authGroup: undefined,
      expectedGroup: 'default',
    },
  ]

  test.each(cases)('$name', async ({ authGroup, expectedGroup }) => {
    const createdPayloads: Array<Record<string, unknown>> = []
    installApiFixtures(createdPayloads)
    await renderCreateDrawer({
      id: 2,
      username: 'member',
      role: 1,
      group: authGroup,
    })

    const groupTrigger = getControlByLabel('Group')
    expect(groupTrigger).toBeDisabled()
    expect(groupTrigger.textContent?.includes(expectedGroup)).toBe(true)
    expect(
      document.body.textContent?.includes(
        'The API key group follows your account group and cannot be changed.'
      )
    ).toBe(true)

    changeInput(getControlByLabel('Name'), 'fixed-group')
    await selectChannel()
    fireEvent.click(findButton('Save changes', true))
    await waitFor(() => expect(createdPayloads).toHaveLength(1))

    expect(createdPayloads[0]?.group).toBe(expectedGroup)
    expect(createdPayloads[0]?.cross_group_retry).toBe(false)
    expect(createdPayloads[0]?.auto_groups).toEqual([])
  })
})

describe('API keys mutate drawer user quota query switch', () => {
  test('sends false for a new key after the switch, which starts on, is turned off', async () => {
    const createdPayloads: Array<Record<string, unknown>> = []
    installApiFixtures(createdPayloads)
    await renderCreateDrawer()

    fireEvent.click(findButton('Advanced Settings', true))
    const quotaQuerySwitch = await screen.findByRole('switch', {
      name: 'Allow querying user quota',
    })
    expect(quotaQuerySwitch).toBeChecked()
    fireEvent.click(quotaQuerySwitch)
    expect(quotaQuerySwitch).not.toBeChecked()

    changeInput(getControlByLabel('Name'), 'no-user-quota')
    await selectChannel()
    fireEvent.click(findButton('Save changes', true))
    await waitFor(() => expect(createdPayloads).toHaveLength(1))
    expect(createdPayloads[0]?.allow_user_quota_query).toBe(false)
  })
})

describe('API keys mutate drawer required markers', () => {
  type RequiredCase = {
    name: string
    fillName: boolean
    selectChannel: boolean
    expectedSubmissions: number
  }

  const cases: RequiredCase[] = [
    {
      name: '缺少名称与渠道时阻止提交',
      fillName: false,
      selectChannel: false,
      expectedSubmissions: 0,
    },
    {
      name: '仅填写名称但未选渠道时阻止提交',
      fillName: true,
      selectChannel: false,
      expectedSubmissions: 0,
    },
    {
      name: '仅选择渠道但未填写名称时阻止提交',
      fillName: false,
      selectChannel: true,
      expectedSubmissions: 0,
    },
    {
      name: '名称与渠道齐备时允许提交',
      fillName: true,
      selectChannel: true,
      expectedSubmissions: 1,
    },
  ]

  test.each(cases)(
    '$name',
    async ({ fillName, selectChannel: pick, expectedSubmissions }) => {
      const createdPayloads: Array<Record<string, unknown>> = []
      installApiFixtures(createdPayloads)
      await renderCreateDrawer()

      if (fillName) changeInput(getControlByLabel('Name'), 'required-case')
      if (pick) await selectChannel()
      fireEvent.click(findButton('Save changes', true))
      await waitFor(() =>
        expect(createdPayloads).toHaveLength(expectedSubmissions)
      )
    }
  )

  test('名称与渠道标签渲染星号且控件带 aria-required', async () => {
    installApiFixtures([])
    await renderCreateDrawer()

    const nameLabel = [
      ...document.querySelectorAll<HTMLLabelElement>('label'),
    ].find((candidate) => candidate.textContent?.trim() === 'Name *')
    const channelsLabel = [
      ...document.querySelectorAll<HTMLLabelElement>('label'),
    ].find((candidate) => candidate.textContent?.trim() === 'Channels *')
    expect(nameLabel).toBeTruthy()
    expect(channelsLabel).toBeTruthy()

    expect(getControlByLabel('Name')).toHaveAttribute('aria-required', 'true')
    expect(
      document
        .querySelector('button[role="combobox"]')
        ?.textContent?.includes('Select a channel')
    ).toBe(true)
    const channelTrigger = [
      ...document.querySelectorAll<HTMLButtonElement>(
        'button[role="combobox"]'
      ),
    ].find((candidate) => candidate.textContent?.includes('Select a channel'))
    expect(channelTrigger).toHaveAttribute('aria-required', 'true')
  })
})

describe('API keys mutate drawer channel option order', () => {
  test('渠道下拉按定价页左侧固定渠道顺序置顶，其余按名称排序', async () => {
    const createdPayloads: Array<Record<string, unknown>> = []
    installApiFixtures(createdPayloads, [
      '普通渠道Z',
      'GPT-Pro',
      '优特-百炼',
      'Alpha 渠道',
      'Claude-Basic',
      '优特-精选',
    ])
    await renderCreateDrawer()

    const user = userEvent.setup()
    const channelTrigger = [
      ...document.querySelectorAll<HTMLButtonElement>(
        'button[role="combobox"]'
      ),
    ].find((candidate) => candidate.textContent?.includes('Select a channel'))
    if (!channelTrigger) {
      throw new Error('Expected channel combobox')
    }
    await user.click(channelTrigger)

    const optionLabels = [
      ...document.querySelectorAll<HTMLElement>('[data-slot="command-item"]'),
    ].map((item) => item.querySelector('.font-medium')?.textContent ?? '')
    expect(optionLabels).toEqual([
      '优特-精选',
      '优特-百炼',
      'Claude-Basic',
      'GPT-Pro',
      'Alpha 渠道',
      '普通渠道Z',
    ])
  })
})
