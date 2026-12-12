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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createInstance, type i18n } from 'i18next'
import { useState } from 'react'
import { I18nextProvider } from 'react-i18next'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import en from '@/i18n/locales/en.json'

import { SettingsPageProvider } from '../../components/settings-page-context'
import {
  DEFAULT_CREDIT_PURCHASE_COST_RATE,
  type ChannelProviderPrefix,
} from '../channel-provider-settings-form'
import { ChannelProviderSettingsSection } from '../channel-provider-settings-section'
import type { ChannelCredentialDisclosure } from '../use-channel-credential-disclosure'

const updateOptionMock = vi.fn()

vi.mock('../../hooks/use-update-option', () => ({
  useUpdateOption: () => ({
    mutateAsync: (update: unknown) => updateOptionMock(update),
    isPending: false,
  }),
}))

vi.mock('../../../channel-settings/api', () => ({
  getUterAPIPricingGroups: vi.fn().mockResolvedValue({
    success: true,
    data: {
      groups: [
        { key: 'claude-economy', name: 'Claude Code · 经济' },
        { key: 'claude-standard', name: 'Claude Code · 标准' },
      ],
    },
  }),
}))

let testI18n: i18n

function Fixture(props: {
  prefix: ChannelProviderPrefix
  creditPurchaseCostRate?: string
}) {
  const [container, setContainer] = useState<HTMLDivElement | null>(null)
  const [client] = useState(
    () => new QueryClient({ defaultOptions: { mutations: { retry: false } } })
  )
  const disclosure: ChannelCredentialDisclosure = {
    verification: {} as never,
    reveal: vi.fn(),
    hide: vi.fn(),
    revealed: {},
    pendingKey: null,
    isRevealing: false,
  }

  return (
    <I18nextProvider i18n={testI18n}>
      <QueryClientProvider client={client}>
        <div ref={setContainer} />
        <SettingsPageProvider actionsContainer={container}>
          <ChannelProviderSettingsSection
            title='Uter Provider'
            description='saved values fill empty connection fields on the server.'
            prefix={props.prefix}
            values={{
              loginUrl: '',
              username: '',
              password: 'abcd****wxyz',
              apiKey: 'key1****aaaa\nkey2****bbbb',
              apiUrl: '',
              creditPurchaseCostRate:
                props.creditPurchaseCostRate ??
                DEFAULT_CREDIT_PURCHASE_COST_RATE,
              slots: [],
            }}
            disclosure={disclosure}
          />
        </SettingsPageProvider>
      </QueryClientProvider>
    </I18nextProvider>
  )
}

beforeEach(async () => {
  updateOptionMock.mockReset()
  updateOptionMock.mockResolvedValue(undefined)
  testI18n = createInstance()
  await testI18n.init({
    lng: 'en',
    fallbackLng: 'en',
    resources: { en: { translation: en } },
    interpolation: { escapeValue: false },
  })
})

describe('ChannelProviderSettingsSection credential inputs', () => {
  const prefixes: ChannelProviderPrefix[] = [
    'featured',
    'subscription',
    'uterclaude',
    'utergpt',
    'uterbailian',
  ]

  it.each(prefixes)(
    '%s renders only grouped key fields, with no standalone API Key field',
    async (prefix) => {
      render(<Fixture prefix={prefix} />)
      // The standalone "API Key" textarea duplicated the grouped slots below
      // it and has been removed for every provider (featured/subscription/
      // uterbailian share this section).
      expect(screen.queryByLabelText('API Key')).toBeNull()
      const groupedKey = await screen.findByLabelText('API keys 1')
      expect(groupedKey.tagName).toBe('TEXTAREA')
    }
  )

  it.each(prefixes)(
    '%s keeps Password as a single-line input',
    async (prefix) => {
      render(<Fixture prefix={prefix} />)
      const password = await screen.findByLabelText('Password')
      expect(password.tagName).toBe('INPUT')
    }
  )

  it('uterbailian renders the Alibaba Cloud AccessKey pair', async () => {
    render(<Fixture prefix='uterbailian' />)
    expect(await screen.findByLabelText('Access Key ID')).toBeInTheDocument()
    expect(screen.getByLabelText('Access Key Secret')).toBeInTheDocument()
    expect(screen.getByText('Alibaba Cloud AccessKey')).toBeVisible()
  })

  it.each(['featured', 'subscription'] as const)(
    '%s does not render Uter-Bailian AccessKey fields',
    async (prefix) => {
      render(<Fixture prefix={prefix} />)
      expect(await screen.findByLabelText('Password')).toBeInTheDocument()
      expect(screen.queryByLabelText('Access Key ID')).toBeNull()
      expect(screen.queryByLabelText('Access Key Secret')).toBeNull()
    }
  )

  it.each(prefixes)(
    '%s renders grouped key slot controls with mode and keys',
    async (prefix) => {
      render(<Fixture prefix={prefix} />)
      expect(await screen.findByText('Grouped API keys')).toBeVisible()
      expect(screen.getByLabelText('Key group 1')).toBeInTheDocument()
      expect(screen.getByLabelText('Add Mode 1')).toBeInTheDocument()
      expect(screen.getByLabelText('API keys 1')).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Add group' })).toBeVisible()
    }
  )

  it('subscription offers the upstream pricing groups in the key slot', async () => {
    const user = userEvent.setup()
    render(<Fixture prefix='subscription' />)
    const groupSelect = await screen.findByRole('combobox', {
      name: 'Key group 1',
    })
    await user.click(groupSelect)
    expect(
      await screen.findByRole('option', { name: 'Claude Code · 经济' })
    ).toBeVisible()
    expect(screen.getByText('Claude Code · 标准')).toBeVisible()
  })

  it('reveals the rotation strategy only for multi-key mode', async () => {
    const user = userEvent.setup()
    render(<Fixture prefix='uterbailian' />)
    expect(screen.queryByLabelText('Rotation strategy 1')).toBeNull()
    await user.click(screen.getByLabelText('Add Mode 1'))
    await user.click(
      await screen.findByRole('option', {
        name: 'Multi-Key Mode (multiple keys, one channel)',
      })
    )
    expect(
      await screen.findByLabelText('Rotation strategy 1')
    ).toBeInTheDocument()
  })
})

describe('ChannelProviderSettingsSection credit purchase cost rate', () => {
  const rateLabel = 'Credit purchase cost rate (CNY per credit dollar)'

  function setNativeInputValue(input: HTMLInputElement, value: string) {
    const nativeSetter = Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      'value'
    )?.set
    nativeSetter?.call(input, value)
    fireEvent.input(input, { target: { value } })
  }

  it.each([
    'subscription',
    'featured',
    'uterclaude',
    'utergpt',
    'uterbailian',
  ] as const)('%s renders the rate field', async (prefix) => {
    render(<Fixture prefix={prefix} />)
    expect(await screen.findByLabelText(rateLabel)).toBeInTheDocument()
  })

  it.each([
    [
      'featured',
      'Uter purchase price = channel original price × group multiplier × this rate ÷ live USD exchange rate. Measured from ¥68.86 crediting $10.',
    ],
    [
      'subscription',
      'Uter purchase price = channel original price × group multiplier × this rate ÷ live USD exchange rate. Measured from ¥51.52 crediting $50.',
    ],
    [
      'uterclaude',
      'Uter purchase price = channel original price × group multiplier × this rate ÷ live USD exchange rate. Measured from ¥51.52 crediting $50.',
    ],
    [
      'utergpt',
      'Uter purchase price = channel original price × group multiplier × this rate ÷ live USD exchange rate. Measured from ¥51.52 crediting $50.',
    ],
  ] as const)(
    '%s shows the Uter purchase price formula',
    async (prefix, formula) => {
      render(<Fixture prefix={prefix} />)
      expect(await screen.findByText(formula)).toBeVisible()
      expect(screen.queryByText(/^Real channel price =/)).toBeNull()
    }
  )

  type InputSourceCase = {
    name: string
    target: string
    apply: (
      user: ReturnType<typeof userEvent.setup>,
      input: HTMLInputElement
    ) => Promise<void> | void
  }

  const inputSources: InputSourceCase[] = [
    {
      name: '逐字符输入',
      target: '1.0400',
      apply: async (user, input) => {
        await user.clear(input)
        await user.type(input, '1.0400')
      },
    },
    {
      name: '浏览器 autofill 一次性 change',
      target: '1.0500',
      apply: (_user, input) => {
        fireEvent.change(input, { target: { value: '1.0500' } })
      },
    },
    {
      name: '粘贴',
      target: '1.0600',
      apply: async (user, input) => {
        await user.clear(input)
        await user.click(input)
        await user.paste('1.0600')
      },
    },
    {
      name: '程序 setValue',
      target: '1.0700',
      apply: (_user, input) => {
        setNativeInputValue(input, '1.0700')
      },
    },
    {
      name: '清空后重填',
      target: '1.0800',
      apply: async (user, input) => {
        await user.type(input, '9.9999')
        await user.clear(input)
        await user.type(input, '1.0800')
      },
    },
  ]

  const costRateCases = [
    {
      prefix: 'subscription',
      optionKey: 'UterAPICreditPurchaseCostRate',
      label: rateLabel,
    },
    {
      prefix: 'featured',
      optionKey: 'UterRouteCreditPurchaseCostRate',
      label: rateLabel,
    },
    {
      prefix: 'uterclaude',
      optionKey: 'UterClaudeCreditPurchaseCostRate',
      label: rateLabel,
    },
    {
      prefix: 'utergpt',
      optionKey: 'UterGPTCreditPurchaseCostRate',
      label: rateLabel,
    },
    {
      prefix: 'uterbailian',
      optionKey: 'UterBailianCreditPurchaseCostRate',
      label: rateLabel,
    },
  ] as const

  it.each(
    costRateCases.flatMap(({ prefix, optionKey, label }) =>
      inputSources.map(
        (source) => [prefix, optionKey, label, source.name, source] as const
      )
    )
  )(
    '保存成本率：输入不写库，点保存写对应 option key',
    async (prefix, optionKey, label, _name, { target, apply }) => {
      const user = userEvent.setup()
      render(<Fixture prefix={prefix} />)
      const input = (await screen.findByLabelText(label)) as HTMLInputElement
      await apply(user, input)

      // 新契约：控件改动只更新内存，任何输入来源都不触发后台写库。
      await new Promise((resolve) => setTimeout(resolve, 900))
      expect(updateOptionMock).not.toHaveBeenCalled()
      expect(input).toHaveValue(target)

      // 显式保存是唯一写库入口，且写入对应 provider 的 option key。
      await user.click(
        screen.getByRole('button', {
          name: 'Save channel provider settings',
        })
      )
      await waitFor(
        () =>
          expect(updateOptionMock).toHaveBeenCalledWith({
            key: optionKey,
            value: target,
          }),
        { timeout: 3000 }
      )
      // 成本率只有一个字段变化，断言成本率写入恰好一次。
      const costRateCalls = updateOptionMock.mock.calls.filter(
        ([req]) => req.key === optionKey
      )
      expect(costRateCalls).toHaveLength(1)
      // 保存后前端继续展示刚保存的值， refetch 不清空。
      expect(input).toHaveValue(target)
    }
  )

  const invalidValues = [
    '',
    '   ',
    '0',
    '-1',
    'abc',
    '1,0304',
    '９.９９９９',
    '9'.repeat(400),
  ]

  it.each(invalidValues)('拒绝非法成本率 %#', async (raw) => {
    const user = userEvent.setup()
    render(<Fixture prefix='subscription' />)
    const input = await screen.findByLabelText(rateLabel)
    await user.clear(input)
    if (raw.trim()) {
      await user.paste(raw)
    }
    await new Promise((resolve) => setTimeout(resolve, 900))
    expect(updateOptionMock).not.toHaveBeenCalled()
  })

  it('编辑态未修改时不写 option', async () => {
    render(<Fixture prefix='subscription' creditPurchaseCostRate='1.0304' />)
    await screen.findByLabelText(rateLabel)
    await new Promise((resolve) => setTimeout(resolve, 900))
    expect(updateOptionMock).not.toHaveBeenCalled()
  })
})
