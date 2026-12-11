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
import { describe, expect, it } from 'vitest'

import { isMaskedSecret } from '@/lib/secret'

import type { ChannelProviderSettings } from '../../types'
import { readChannelProviderCredentialSlots } from '../channel-provider-credential-slots'
import { defaultChannelProviderSettings } from '../channel-provider-settings-defaults'
import {
  applyChannelProviderMaskView,
  buildChannelProviderUpdates,
  buildCreditPurchaseCostRateUpdates,
  channelProviderOptionKey,
  DEFAULT_CREDIT_PURCHASE_COST_RATE,
  DEFAULT_UTER_BAILIAN_CREDIT_PURCHASE_COST_RATE,
  DEFAULT_UTER_CLAUDE_CREDIT_PURCHASE_COST_RATE,
  DEFAULT_UTER_GPT_CREDIT_PURCHASE_COST_RATE,
  DEFAULT_UTER_ROUTE_CREDIT_PURCHASE_COST_RATE,
  parseCreditPurchaseCostRate,
  type ChannelProviderFormValues,
} from '../channel-provider-settings-form'

const baseSettings: ChannelProviderSettings = {
  ChannelProviderCredentialMasks: '{}',
  'channel_provider.featured.login_url': '',
  'channel_provider.featured.username': '',
  'channel_provider.featured.password': 'abcd****wxyz',
  'channel_provider.featured.api_key': 'abcd****wxyz',
  'channel_provider.uterbailian.login_url': '',
  'channel_provider.uterbailian.username': '',
  'channel_provider.uterbailian.password': '',
  'channel_provider.uterbailian.api_key': '',
  'channel_provider.subscription.login_url': '',
  'channel_provider.subscription.username': '',
  'channel_provider.subscription.password': '',
  'channel_provider.subscription.api_key': '',
  'channel_provider.subscription.credential_slots': '[]',
}

const masked: ChannelProviderFormValues = {
  loginUrl: 'https://console.example.com',
  username: 'operator',
  password: 'abcd****wxyz',
  apiKey: 'key1\nkey2',
  apiUrl: 'https://api.example.com',
  slots: [],
}

describe('applyChannelProviderMaskView', () => {
  it('uses per-line masks for multiline secrets', () => {
    const view = JSON.stringify({
      featured: {
        password: 'pass****word',
        api_key: 'line****one\nshor*\nline****two',
      },
    })

    const result = applyChannelProviderMaskView(baseSettings, [
      { key: 'ChannelProviderCredentialMasks', value: view },
    ])

    expect(result['channel_provider.featured.api_key']).toBe(
      'line****one\nshor*\nline****two'
    )
    expect(result['channel_provider.featured.password']).toBe('pass****word')
    expect(result['channel_provider.uterbailian.api_key']).toBe('')
  })

  it('restores the derived Uter-Bailian AccessKey Secret mask', () => {
    const view = JSON.stringify({
      uterbailian: { access_key_secret: 'UTER****0001' },
    })

    const result = applyChannelProviderMaskView(baseSettings, [
      { key: 'ChannelProviderCredentialMasks', value: view },
    ])

    expect(result['channel_provider.uterbailian.access_key_secret']).toBe(
      'UTER****0001'
    )
    expect(result['channel_provider.uterbailian.access_key_id']).toBeUndefined()
  })

  it('keeps option-level masks when the derived view is invalid', () => {
    expect(
      applyChannelProviderMaskView(baseSettings, [
        { key: 'ChannelProviderCredentialMasks', value: 'not-json' },
      ])
    ).toBe(baseSettings)
  })

  // Regression: getOptionValue only keeps keys declared in defaultSettings, so
  // the dynamic credential_slots key is dropped before this resolver runs.
  // After a save refetch that made useResetForm wipe the operator's groups,
  // the slots looked "completely cleared" for every managed provider.
  it.each(['featured', 'subscription', 'uterbailian'] as const)(
    '%s restores saved credential slots after getOptionValue dropped them',
    (prefix) => {
      const slotId = `slot-${prefix}`
      const metadata = JSON.stringify([
        {
          id: slotId,
          group: 'claude-standard',
          label: 'Claude Standard',
          mode: 'multi_to_single',
          strategy: 'polling',
        },
      ])
      // What SettingsPage passes in: slot keys were filtered out of settings
      // by getOptionValue, but are still present in the raw option list.
      const settingsAfterFilter: ChannelProviderSettings = {
        ...baseSettings,
        [`channel_provider.${prefix}.credential_slots`]: '',
      }
      const raw = [
        { key: `channel_provider.${prefix}.credential_slots`, value: metadata },
        {
          key: 'ChannelProviderCredentialMasks',
          value: JSON.stringify({
            [prefix]: {
              password: '',
              api_key: '',
              slots: [{ id: slotId, api_key: 'key1****aaaa\nkey2****bbbb' }],
            },
          }),
        },
      ]

      const resolved = applyChannelProviderMaskView(settingsAfterFilter, raw)
      const slots = readChannelProviderCredentialSlots(resolved, prefix)

      expect(slots).toHaveLength(1)
      expect(slots[0]).toMatchObject({
        slotId,
        group: 'claude-standard',
        mode: 'multi_to_single',
        strategy: 'polling',
        apiKey: 'key1****aaaa\nkey2****bbbb',
      })
      // Plaintext from the raw slot key must never leak into form state.
      expect(JSON.stringify(slots)).not.toContain('sk-plaintext')
    }
  )

  // Regression: a save bug once overwrote all providers' credential_slots
  // with a single stale id while the real keys survived under other ids. The
  // operator saw "no API keys"; recovery must rebuild every slot from the
  // authoritative option keys instead of trusting the stale metadata.
  it('recovers saved keys when credential_slots metadata lost their ids', () => {
    const staleMetadata = JSON.stringify([
      {
        id: 'slot-stale',
        group: '',
        label: '',
        mode: 'single',
        strategy: 'random',
      },
    ])
    const savedSlots = [
      { id: 'slot-kiro', group: 'Claude-kiro' },
      { id: 'slot-max', group: 'Claude-max' },
      { id: 'slot-codex', group: 'Codex Pro' },
    ]
    const raw = [
      {
        key: 'channel_provider.subscription.credential_slots',
        value: staleMetadata,
      },
      {
        key: 'ChannelProviderCredentialMasks',
        value: JSON.stringify({ subscription: { password: '', api_key: '' } }),
      },
      ...savedSlots.map((slot) => ({
        key: `channel_provider.subscription.slot_${slot.id}_api_key`,
        // Use the exact shape MaskSecretValue emits (head4 + stars + tail4).
        // The old fixture had letters in the star block and a `*.key` tail,
        // which the backend can never generate.
        value: `sk-${slot.id.slice(0, 1)}****${slot.group.replaceAll(/\W/g, '').slice(0, 4)}`,
      })),
    ]

    const resolved = applyChannelProviderMaskView(baseSettings, raw)
    const slots = readChannelProviderCredentialSlots(resolved, 'subscription')

    // All recovered keys are present, and the stale metadata entry is kept
    // rather than dropped so no operator-configured slot is silently lost.
    const slotIds = slots.map((slot) => slot.slotId)
    expect(slotIds).toEqual(
      expect.arrayContaining(savedSlots.map((slot) => slot.id))
    )
    expect(slotIds).toContain('slot-stale')
    for (const slot of slots.filter((item) =>
      savedSlots.some((saved) => saved.id === item.slotId)
    )) {
      expect(isMaskedSecret(slot.apiKey)).toBe(true)
    }
  })
})

describe('buildChannelProviderUpdates', () => {
  it('does not write backend masks back to secret options', () => {
    expect(buildChannelProviderUpdates('featured', masked, masked)).toEqual([])
  })

  it('maps every changed field to its full option key and keeps multiline keys', () => {
    const values: ChannelProviderFormValues = {
      loginUrl: 'https://new.example.com',
      username: 'new-operator',
      password: 'new-password',
      apiKey: 'line-one\nline-two',
      apiUrl: 'https://new-api.example.com',
      slots: [],
    }

    expect(buildChannelProviderUpdates('featured', values, masked)).toEqual([
      {
        key: 'channel_provider.featured.login_url',
        value: 'https://new.example.com',
      },
      { key: 'channel_provider.featured.username', value: 'new-operator' },
      { key: 'channel_provider.featured.password', value: 'new-password' },
      { key: 'channel_provider.featured.api_key', value: 'line-one\nline-two' },
      {
        key: 'channel_provider.featured.api_url',
        value: 'https://new-api.example.com',
      },
    ])
  })

  it('skips blank secrets but still saves non-secret changes', () => {
    const values: ChannelProviderFormValues = {
      ...masked,
      username: 'renamed',
      password: '',
      apiKey: '',
    }

    expect(buildChannelProviderUpdates('uterbailian', values, masked)).toEqual([
      { key: 'channel_provider.uterbailian.username', value: 'renamed' },
    ])
  })

  it('treats AccessKey ID as a level-1 secret: blank or masked never writes an empty string', () => {
    const defaults: ChannelProviderFormValues = {
      ...masked,
      accessKeyId: 'UTER****0001',
    }
    // 用户清空 AccessKey ID 输入框：按 L1 契约应保留已存值，不写空串覆盖。
    expect(
      buildChannelProviderUpdates(
        'uterbailian',
        { ...defaults, accessKeyId: '' },
        defaults
      )
    ).toEqual([])
    // 掩码是「未修改」标记，不得回写为明文或空值。
    expect(
      buildChannelProviderUpdates('uterbailian', defaults, defaults)
    ).toEqual([])
    // 输入新明文时仍正常保存。
    expect(
      buildChannelProviderUpdates(
        'uterbailian',
        { ...defaults, accessKeyId: 'UTERFAKEID0000002' },
        defaults
      )
    ).toEqual([
      {
        key: 'channel_provider.uterbailian.access_key_id',
        value: 'UTERFAKEID0000002',
      },
    ])
  })

  it('writes the Bailian AccessKey pair and never writes back masks', () => {
    const defaults: ChannelProviderFormValues = {
      ...masked,
      accessKeyId: 'UTER****0001',
      accessKeySecret: 'UTER****0001',
    }
    expect(
      buildChannelProviderUpdates('uterbailian', defaults, defaults)
    ).toEqual([])

    const values: ChannelProviderFormValues = {
      ...defaults,
      accessKeyId: 'UTERFAKEID0000002',
      accessKeySecret: 'UTERFAKESECRET0002',
    }
    expect(
      buildChannelProviderUpdates('uterbailian', values, defaults)
    ).toEqual([
      {
        key: 'channel_provider.uterbailian.access_key_id',
        value: 'UTERFAKEID0000002',
      },
      {
        key: 'channel_provider.uterbailian.access_key_secret',
        value: 'UTERFAKESECRET0002',
      },
    ])
  })

  it('uses the provider prefix for subscription credentials', () => {
    expect(channelProviderOptionKey('subscription', 'apiKey')).toBe(
      'channel_provider.subscription.api_key'
    )
  })
})

describe('Uter-API credit purchase cost rate', () => {
  it('ships the same default value as the backend constant', () => {
    expect(defaultChannelProviderSettings.UterAPICreditPurchaseCostRate).toBe(
      DEFAULT_CREDIT_PURCHASE_COST_RATE
    )
    expect(DEFAULT_CREDIT_PURCHASE_COST_RATE).toBe('1.0304')
  })

  const validCases: Array<{ name: string; raw: string; expected: number }> = [
    { name: '正常小数', raw: '1.0304', expected: 1.0304 },
    { name: '前后空格', raw: '  1.0304  ', expected: 1.0304 },
    { name: '整数', raw: '2', expected: 2 },
    { name: '科学计数法', raw: '1e-3', expected: 0.001 },
    { name: '带正号', raw: '+1.0304', expected: 1.0304 },
  ]

  it.each(validCases)('接受$name', ({ raw, expected }) => {
    expect(parseCreditPurchaseCostRate(raw)).toBe(expected)
  })

  const invalidCases: Array<{ name: string; raw: string }> = [
    { name: '空串', raw: '' },
    { name: '纯空格', raw: '   ' },
    { name: '零', raw: '0' },
    { name: '负数', raw: '-1' },
    { name: '非数字', raw: 'abc' },
    { name: '千分位分隔符', raw: '1,0304' },
    { name: '全角数字', raw: '１.０３０４' },
    { name: '无穷大', raw: 'Infinity' },
    { name: 'NaN', raw: 'NaN' },
    { name: '超长数值', raw: '9'.repeat(400) },
  ]

  it.each(invalidCases)('拒绝$name', ({ raw }) => {
    expect(parseCreditPurchaseCostRate(raw)).toBeNull()
  })

  it('优特-API、优特精选与 Uter-Bailian 各写自己的成本率键', () => {
    const subscriptionDefaults: ChannelProviderFormValues = {
      ...masked,
      creditPurchaseCostRate: DEFAULT_CREDIT_PURCHASE_COST_RATE,
    }
    const subscriptionValues: ChannelProviderFormValues = {
      ...subscriptionDefaults,
      creditPurchaseCostRate: '  1.0500  ',
    }
    expect(
      buildCreditPurchaseCostRateUpdates(
        'subscription',
        subscriptionValues,
        subscriptionDefaults
      )
    ).toEqual([{ key: 'UterAPICreditPurchaseCostRate', value: '1.0500' }])

    const featuredDefaults: ChannelProviderFormValues = {
      ...masked,
      creditPurchaseCostRate: DEFAULT_UTER_ROUTE_CREDIT_PURCHASE_COST_RATE,
    }
    const featuredValues: ChannelProviderFormValues = {
      ...featuredDefaults,
      creditPurchaseCostRate: '  6.9000  ',
    }
    expect(
      buildCreditPurchaseCostRateUpdates(
        'featured',
        featuredValues,
        featuredDefaults
      )
    ).toEqual([{ key: 'UterRouteCreditPurchaseCostRate', value: '6.9000' }])

    // Uter-Bailian（68）拥有独立成本率 key，不复用订阅/精选的值。
    const bailianDefaults: ChannelProviderFormValues = {
      ...masked,
      creditPurchaseCostRate: DEFAULT_UTER_BAILIAN_CREDIT_PURCHASE_COST_RATE,
    }
    const bailianValues: ChannelProviderFormValues = {
      ...bailianDefaults,
      creditPurchaseCostRate: '  1.2500  ',
    }
    expect(
      buildCreditPurchaseCostRateUpdates(
        'uterbailian',
        bailianValues,
        bailianDefaults
      )
    ).toEqual([{ key: 'UterBailianCreditPurchaseCostRate', value: '1.2500' }])
  })

  it('Uter-Router 默认成本率为 6.886，且默认值与后端一致', () => {
    expect(defaultChannelProviderSettings.UterRouteCreditPurchaseCostRate).toBe(
      DEFAULT_UTER_ROUTE_CREDIT_PURCHASE_COST_RATE
    )
    expect(DEFAULT_UTER_ROUTE_CREDIT_PURCHASE_COST_RATE).toBe('6.886')
  })

  it('编辑态未修改时不写入，清空后重填写入新值', () => {
    const defaults: ChannelProviderFormValues = {
      ...masked,
      creditPurchaseCostRate: '1.0304',
    }
    expect(
      buildCreditPurchaseCostRateUpdates(
        'subscription',
        { ...defaults, creditPurchaseCostRate: ' 1.0304 ' },
        defaults
      )
    ).toEqual([])
    expect(
      buildCreditPurchaseCostRateUpdates(
        'subscription',
        { ...defaults, creditPurchaseCostRate: '' },
        defaults
      )
    ).toEqual([])
    expect(
      buildCreditPurchaseCostRateUpdates(
        'subscription',
        { ...defaults, creditPurchaseCostRate: '1.0712' },
        defaults
      )
    ).toEqual([{ key: 'UterAPICreditPurchaseCostRate', value: '1.0712' }])
  })

  it('即使绕过组件校验，非法值也不会写入 option', () => {
    const defaults: ChannelProviderFormValues = {
      ...masked,
      creditPurchaseCostRate: '1.0304',
    }
    expect(
      buildCreditPurchaseCostRateUpdates(
        'subscription',
        { ...defaults, creditPurchaseCostRate: '0' },
        defaults
      )
    ).toEqual([])
  })

  it('Uter-Claude / Uter-GPT 是独立配置分组，默认成本率均为 1.0304', () => {
    expect(
      defaultChannelProviderSettings.UterClaudeCreditPurchaseCostRate
    ).toBe(DEFAULT_UTER_CLAUDE_CREDIT_PURCHASE_COST_RATE)
    expect(defaultChannelProviderSettings.UterGPTCreditPurchaseCostRate).toBe(
      DEFAULT_UTER_GPT_CREDIT_PURCHASE_COST_RATE
    )
    expect(
      defaultChannelProviderSettings['channel_provider.uterclaude.api_url']
    ).toBe('')
    expect(
      defaultChannelProviderSettings['channel_provider.utergpt.api_url']
    ).toBe('')
    expect(DEFAULT_UTER_CLAUDE_CREDIT_PURCHASE_COST_RATE).toBe('1.0304')
    expect(DEFAULT_UTER_GPT_CREDIT_PURCHASE_COST_RATE).toBe('1.0304')
  })

  it('Uter-Bailian 使用独立的 1.0 默认成本率', () => {
    expect(
      defaultChannelProviderSettings.UterBailianCreditPurchaseCostRate
    ).toBe(DEFAULT_UTER_BAILIAN_CREDIT_PURCHASE_COST_RATE)
    expect(DEFAULT_UTER_BAILIAN_CREDIT_PURCHASE_COST_RATE).toBe('1')
  })

  it.each([
    ['uterclaude', 'UterClaudeCreditPurchaseCostRate'],
    ['utergpt', 'UterGPTCreditPurchaseCostRate'],
    ['uterbailian', 'UterBailianCreditPurchaseCostRate'],
  ] as const)('%s 写入自己的成本率 option key', (prefix, optionKey) => {
    const defaults: ChannelProviderFormValues = {
      ...masked,
      creditPurchaseCostRate: '1.0304',
    }
    const values: ChannelProviderFormValues = {
      ...defaults,
      creditPurchaseCostRate: '2.5',
    }
    expect(
      buildCreditPurchaseCostRateUpdates(prefix, values, defaults)
    ).toEqual([{ key: optionKey, value: '2.5' }])
    expect(channelProviderOptionKey(prefix, 'apiUrl')).toBe(
      `channel_provider.${prefix}.api_url`
    )
  })
})
