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
import { describe, expect, test } from 'vitest'

import type { SystemOption } from '@/features/system-settings/types'

import {
  computeProviderDefaults,
  fillIfEmpty,
  readSavedCredentialSlotGroups,
} from '../channel-provider-defaults'

const masks = (
  view: Record<
    string,
    {
      api_key?: string
      password?: string
      slots?: Array<{ id?: string; api_key?: string }>
    }
  >
): SystemOption => ({
  key: 'ChannelProviderCredentialMasks',
  value: JSON.stringify(view),
})

describe('computeProviderDefaults — 五个分区明文与密钥来源', () => {
  const connectionOptions: SystemOption[] = [
    { key: 'channel_provider.featured.api_url', value: 'https://route-api' },
    {
      key: 'channel_provider.featured.login_url',
      value: 'https://route-login',
    },
    { key: 'channel_provider.featured.username', value: 'route-user' },
    { key: 'channel_provider.subscription.api_url', value: 'https://sub-api' },
    { key: 'channel_provider.uterclaude.api_url', value: 'https://claude-api' },
    { key: 'channel_provider.utergpt.api_url', value: 'https://gpt-api' },
    {
      key: 'channel_provider.uterbailian.api_url',
      value: 'https://bailian-api',
    },
  ]
  const keyCases = [
    {
      group: 'featured',
      maskKey: 'route-key****1',
      apiUrl: 'https://route-api',
    },
    {
      group: 'subscription',
      maskKey: 'sub-key****1',
      apiUrl: 'https://sub-api',
    },
    {
      group: 'uterclaude',
      maskKey: 'claude-key****1',
      apiUrl: 'https://claude-api',
    },
    { group: 'utergpt', maskKey: 'gpt-key****1', apiUrl: 'https://gpt-api' },
    {
      group: 'uterbailian',
      maskKey: 'bailian-key****1',
      apiUrl: 'https://bailian-api',
    },
  ] as const

  test.each(keyCases)(
    '$group 分区读取独立 API 地址与该分区密钥来源',
    ({ group, maskKey, apiUrl }) => {
      const options: SystemOption[] = [
        ...connectionOptions,
        masks({ [group]: { api_key: maskKey } }),
      ]
      const defaults = computeProviderDefaults(options, group, [])
      expect(defaults.groups).toHaveLength(1)
      expect(defaults.groups[0].keySource?.optionKey).toBe(
        `channel_provider.${group}.api_key`
      )
      expect(defaults.groups[0].keySource?.maskLines).toEqual([maskKey])
      expect(defaults.apiUrl).toBe(apiUrl)
    }
  )

  test('Uter-Claude / Uter-GPT 不共享订阅密钥', () => {
    const options: SystemOption[] = [
      masks({
        subscription: { api_key: 'sub-key****1' },
        uterclaude: { api_key: 'claude-key****1' },
        utergpt: { api_key: 'gpt-key****1' },
      }),
    ]
    const claude = computeProviderDefaults(options, 'uterclaude', [])
    const gpt = computeProviderDefaults(options, 'utergpt', [])
    expect(claude.groups[0].keySource?.optionKey).toBe(
      'channel_provider.uterclaude.api_key'
    )
    expect(gpt.groups[0].keySource?.optionKey).toBe(
      'channel_provider.utergpt.api_key'
    )
  })

  test('明文 API 地址与控制台登录地址分离，绝不互相推导', () => {
    const defaults = computeProviderDefaults(connectionOptions, 'featured', [])
    expect(defaults.apiUrl).toBe('https://route-api')
    expect(defaults.loginUrl).toBe('https://route-login')
    expect(defaults.username).toBe('route-user')
    expect(defaults.apiUrl).not.toBe(defaults.loginUrl)
  })

  test('未配置的分区返回空明文与空密钥来源（fail-closed）', () => {
    const defaults = computeProviderDefaults([], 'utergpt', [])
    expect(defaults.apiUrl).toBe('')
    expect(defaults.loginUrl).toBe('')
    expect(defaults.username).toBe('')
    expect(defaults.groups[0].keySource).toBeNull()
  })
})

describe('computeProviderDefaults — 分组默认回显', () => {
  test('顶层旧 key 作为所有分组的兜底来源，不按猜测分配分组', () => {
    const options: SystemOption[] = [
      masks({ subscription: { api_key: 'legacy-key****1' } }),
    ]
    const defaults = computeProviderDefaults(options, 'subscription', [
      { name: 'Uter-API-First', group: 'First' },
      { name: 'Uter-API-Second', group: 'Second' },
    ])
    expect(defaults.groups).toEqual([
      {
        groupName: 'Uter-API-First',
        keySource: {
          optionKey: 'channel_provider.subscription.api_key',
          maskLines: ['legacy-key****1'],
          group: '',
          mode: '',
        },
      },
      {
        groupName: 'Uter-API-Second',
        keySource: {
          optionKey: 'channel_provider.subscription.api_key',
          maskLines: ['legacy-key****1'],
          group: '',
          mode: '',
        },
      },
    ])
  })

  test('已有分组槽位时，未匹配分组不得拿到别的分组密钥', () => {
    const options: SystemOption[] = [
      masks({
        subscription: {
          slots: [{ id: 'slot-a', api_key: 'group-key****1' }],
        },
      }),
      {
        key: 'channel_provider.subscription.credential_slots',
        value: JSON.stringify([{ id: 'slot-a', group: 'Second' }]),
      },
    ]
    const defaults = computeProviderDefaults(options, 'subscription', [
      { name: 'Uter-API-First', group: 'First' },
      { name: 'Uter-API-Second', group: 'Second' },
    ])
    expect(defaults.groups[0].keySource).toBeNull()
    expect(defaults.groups[1].keySource?.optionKey).toBe(
      'channel_provider.subscription.slot_slot-a_api_key'
    )
  })

  test('上游计费分组逐组按 group key 精确匹配已存密钥，顺序稳定', () => {
    const options: SystemOption[] = [
      masks({
        subscription: {
          slots: [
            { id: 'slot-a', api_key: 'a****1' },
            { id: 'slot-b', api_key: 'b****1' },
          ],
        },
      }),
      {
        key: 'channel_provider.subscription.credential_slots',
        value: JSON.stringify([
          { id: 'slot-a', group: 'Claude-max' },
          { id: 'slot-b', group: 'Claude-kiro' },
        ]),
      },
    ]
    const billingGroups = [
      { name: 'Uter-API-Claude-kiro', group: 'Claude-kiro' },
      { name: 'Uter-API-Claude-max', group: 'Claude-max' },
    ]
    const defaults = computeProviderDefaults(
      options,
      'subscription',
      billingGroups
    )
    expect(defaults.groups).toEqual([
      {
        groupName: 'Uter-API-Claude-kiro',
        keySource: {
          optionKey: 'channel_provider.subscription.slot_slot-b_api_key',
          maskLines: ['b****1'],
          group: 'Claude-kiro',
          mode: '',
        },
      },
      {
        groupName: 'Uter-API-Claude-max',
        keySource: {
          optionKey: 'channel_provider.subscription.slot_slot-a_api_key',
          maskLines: ['a****1'],
          group: 'Claude-max',
          mode: '',
        },
      },
    ])
  })

  test('第一个分组就是默认回显项；无已存密钥时 keySource 为 null 不跨组取密钥', () => {
    const options: SystemOption[] = [
      masks({
        subscription: {
          slots: [{ id: 'slot-a', api_key: 'a****1' }],
        },
      }),
      {
        key: 'channel_provider.subscription.credential_slots',
        value: JSON.stringify([{ id: 'slot-a', group: 'OnlyGroup' }]),
      },
    ]
    const defaults = computeProviderDefaults(options, 'subscription', [
      { name: 'Uter-API-First', group: 'First' },
      { name: 'Uter-API-OnlyGroup', group: 'OnlyGroup' },
    ])
    expect(defaults.groups[0].groupName).toBe('Uter-API-First')
    expect(defaults.groups[0].keySource).toBeNull()
    expect(defaults.groups[1].keySource?.group).toBe('OnlyGroup')
  })
})

describe('readSavedCredentialSlotGroups', () => {
  test('按保存顺序去重读取分组，损坏元数据 fail-closed 返回空', () => {
    expect(
      readSavedCredentialSlotGroups(
        [
          {
            key: 'channel_provider.subscription.credential_slots',
            value: JSON.stringify([
              { id: 'a', group: 'G1' },
              { id: 'b', group: 'G2' },
              { id: 'c', group: 'G1' },
            ]),
          },
        ],
        'subscription'
      )
    ).toEqual(['G1', 'G2'])
    expect(
      readSavedCredentialSlotGroups(
        [
          {
            key: 'channel_provider.subscription.credential_slots',
            value: '{bad json',
          },
        ],
        'subscription'
      )
    ).toEqual([])
  })
})

describe('fillIfEmpty — 只填空字段', () => {
  const cases = [
    { current: '', value: 'default', expected: 'default' },
    { current: '   ', value: 'default', expected: 'default' },
    { current: 'typed', value: 'default', expected: 'typed' },
    { current: '  typed  ', value: 'default', expected: '  typed  ' },
  ]
  test.each(cases)(
    'current="$current" 时得到 "$expected"',
    ({ current, value, expected }) => {
      expect(fillIfEmpty(current, value)).toBe(expected)
    }
  )
})
