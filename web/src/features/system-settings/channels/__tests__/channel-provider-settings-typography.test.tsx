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
import { render, screen } from '@testing-library/react'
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

vi.mock('../../hooks/use-update-option', () => ({
  useUpdateOption: () => ({
    mutateAsync: vi.fn(),
    isPending: false,
  }),
}))

vi.mock('../../../channel-settings/api', () => ({
  getUterAPIPricingGroups: vi.fn().mockResolvedValue({
    success: true,
    data: { groups: [] },
  }),
}))

let testI18n: i18n

function Fixture(props: { prefix: ChannelProviderPrefix }) {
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
              apiKey: 'key1****aaaa',
              apiUrl: '',
              creditPurchaseCostRate: DEFAULT_CREDIT_PURCHASE_COST_RATE,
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
  testI18n = createInstance()
  await testI18n.init({
    lng: 'en',
    fallbackLng: 'en',
    resources: { en: { translation: en } },
    interpolation: { escapeValue: false },
  })
})

/**
 * 渠道管理 4 个页面（Uter Select / Uter-Bailian / Uter-Claude / Uter-GPT）
 * 共用同一个 section 组件。卡片内的分组标题此前写成
 * `<h3 className='font-medium'>` / `<span className='font-medium'>`：没有字号
 * 类，继承 body 的 14px，再用 500 覆盖掉标题的 600 —— 与 14/400 的说明只差
 * 一个字重，分组在视觉上塌进正文。规范档位是 group-title（16/600/24）。
 *
 * 矩阵按「页面 × 标题层级」覆盖：同一标题在 4 个 provider 上都要同档，
 * 任何一个 provider 单独漏改都会在这里被点名。
 */
type TitleTierCase = {
  prefix: ChannelProviderPrefix
  /** 视觉档位对应的语义层级：分组标题 h4，容器首行 h5。 */
  level: 4 | 5
  name: string
}

const groupedKeysCase = (prefix: ChannelProviderPrefix): TitleTierCase[] => [
  { prefix, level: 4, name: 'Grouped API keys' },
  { prefix, level: 5, name: 'Group 1' },
]

const TITLE_TIER_CASES: TitleTierCase[] = [
  ...groupedKeysCase('featured'),
  ...groupedKeysCase('subscription'),
  ...groupedKeysCase('uterclaude'),
  ...groupedKeysCase('utergpt'),
  ...groupedKeysCase('uterbailian'),
  { prefix: 'featured', level: 4, name: 'Credit purchase cost rate' },
  { prefix: 'subscription', level: 4, name: 'Credit purchase cost rate' },
  { prefix: 'uterclaude', level: 4, name: 'Credit purchase cost rate' },
  { prefix: 'utergpt', level: 4, name: 'Credit purchase cost rate' },
  { prefix: 'uterbailian', level: 4, name: 'Credit purchase cost rate' },
  { prefix: 'uterbailian', level: 4, name: 'Alibaba Cloud AccessKey' },
]

describe('ChannelProviderSettingsSection heading tiers', () => {
  it.each(TITLE_TIER_CASES)(
    '$prefix · $name 走 group-title 档（16/600/24）且语义层级为 h$level',
    async ({ prefix, level, name }) => {
      render(<Fixture prefix={prefix} />)

      const heading = screen.getByRole('heading', { level, name })
      expect(heading).toHaveClass('ds-heading', 'ds-heading--group-title')
      // 旧写法用 `font-medium`（500）压过标题的 600，必须彻底消失。
      expect(heading.className).not.toContain('font-medium')
    }
  )

  it.each([
    'featured',
    'subscription',
    'uterclaude',
    'utergpt',
    'uterbailian',
  ] as ChannelProviderPrefix[])(
    '%s 不再渲染任何无字号档位的 h3 分组标题',
    async (prefix) => {
      render(<Fixture prefix={prefix} />)

      // 页面区块标题已统一为 group-title（h4）。h3 只留给 SettingsSection
      // 的卡片标题（18/600），本组件内部不得再自造一个 h3。
      expect(screen.queryAllByRole('heading', { level: 3 })).toHaveLength(0)
    }
  )
})
