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

import {
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_ROUTE,
} from '../../constants'
import {
  filterUterapiGroupSlotsForChannelType,
  resolveUterapiPreviewGroup,
  sortUterapiGroupSlots,
} from '../channel-utils'

const familyOf = (label: string) => label.split('·')[0]?.trim() ?? ''

describe('sortUterapiGroupSlots', () => {
  test('groups every model family together and sorts families alphabetically', () => {
    const labels = [
      'Grok · 经济（测试中，偶发不稳）',
      'Codex · 标准（稳定）',
      'Grok · 标准（稳定快速）',
      'Codex · 高级（稳定快速）',
      'DeepSeek 官方',
      'Claude Code · 经济（不稳定）',
      'Codex · 企业（稳定快速）',
      '生图 · Nano Banana 4K',
      '生图 · 标准',
      'Claude Code · 福利（无 Fable 模型）',
      'Claude Code · 标准（稳定）',
      'Claude Code · 高级（稳定快速）',
      'Gemini · 标准',
      '生图 · 4K',
    ]

    const sorted = sortUterapiGroupSlots(labels.map((label) => ({ label })))

    expect(sorted.map((slot) => familyOf(slot.label))).toEqual([
      'Claude Code',
      'Claude Code',
      'Claude Code',
      'Claude Code',
      'Codex',
      'Codex',
      'Codex',
      'DeepSeek 官方',
      'Gemini',
      'Grok',
      'Grok',
      '生图',
      '生图',
      '生图',
    ])
  })

  test('orders Claude and Codex variants by the requested tier sequence', () => {
    const sorted = sortUterapiGroupSlots([
      { label: 'Claude Code · 标准（稳定）' },
      { label: 'Claude Code · 高级（稳定快速）' },
      { label: 'Codex · 企业（稳定快速）' },
      { label: 'Claude Code · 经济（不稳定）' },
      { label: 'Codex · 标准（稳定）' },
      { label: 'Claude Code · 福利（无 Fable 模型）' },
      { label: 'Codex · 高级（稳定快速）' },
    ])

    expect(sorted.map((slot) => slot.label)).toEqual([
      'Claude Code · 经济（不稳定）',
      'Claude Code · 福利（无 Fable 模型）',
      'Claude Code · 标准（稳定）',
      'Claude Code · 高级（稳定快速）',
      'Codex · 标准（稳定）',
      'Codex · 高级（稳定快速）',
      'Codex · 企业（稳定快速）',
    ])
  })

  test('falls back to the whole label when no model separator is present', () => {
    const sorted = sortUterapiGroupSlots([
      { label: 'Grok · 标准' },
      { label: 'Alpha' },
      { label: 'Codex · 高级' },
    ])

    expect(sorted.map((slot) => slot.label)).toEqual([
      'Alpha',
      'Codex · 高级',
      'Grok · 标准',
    ])
  })

  test('does not mutate the input list', () => {
    const input = [{ label: 'Grok · 标准' }, { label: 'Claude Code · 标准' }]

    sortUterapiGroupSlots(input)

    expect(input.map((slot) => slot.label)).toEqual([
      'Grok · 标准',
      'Claude Code · 标准',
    ])
  })
})

const FULL_CATALOGUE = [
  'Grok · 经济（测试中，偶发不稳）',
  'Codex · 标准（稳定）',
  'Grok · 标准（稳定快速）',
  'Codex · 高级（稳定快速）',
  'DeepSeek 官方',
  'Claude Code · 经济（不稳定）',
  'Codex · 企业（稳定快速）',
  '生图 · Nano Banana 4K',
  '生图 · 标准',
  'Claude Code · 福利（无 Fable 模型）',
  'Claude Code · 标准（稳定）',
  'Claude Code · 高级（稳定快速）',
  'Gemini · 标准',
  '生图 · 4K',
]

describe('filterUterapiGroupSlotsForChannelType', () => {
  const slots = FULL_CATALOGUE.map((label) => ({ label }))

  test('Uter-GPT (1004) only keeps the Codex family, ordered by tier', () => {
    const filtered = sortUterapiGroupSlots(
      filterUterapiGroupSlotsForChannelType(slots, CHANNEL_TYPE_UTER_GPT)
    )

    expect(filtered.map((slot) => slot.label)).toEqual([
      'Codex · 标准（稳定）',
      'Codex · 高级（稳定快速）',
      'Codex · 企业（稳定快速）',
    ])
    // 默认第一项必须是 Codex 家族的标准档，而不是排序更靠前的 Claude Code。
    expect(filtered[0]?.label).toContain('Codex')
  })

  test('Uter-Claude (1003) only keeps the Claude Code family, ordered by tier', () => {
    const filtered = sortUterapiGroupSlots(
      filterUterapiGroupSlotsForChannelType(slots, CHANNEL_TYPE_UTER_CLAUDE)
    )

    expect(filtered.map((slot) => slot.label)).toEqual([
      'Claude Code · 经济（不稳定）',
      'Claude Code · 福利（无 Fable 模型）',
      'Claude Code · 标准（稳定）',
      'Claude Code · 高级（稳定快速）',
    ])
    expect(filtered[0]?.label).toContain('Claude Code')
  })

  test('Uter-API (1001) keeps the full catalogue', () => {
    const filtered = filterUterapiGroupSlotsForChannelType(
      slots,
      CHANNEL_TYPE_UTER_API
    )
    expect(filtered).toHaveLength(slots.length)
  })

  test('unknown or non-uterapi types keep the full catalogue', () => {
    expect(
      filterUterapiGroupSlotsForChannelType(slots, CHANNEL_TYPE_UTER_ROUTE)
    ).toHaveLength(slots.length)
    expect(
      filterUterapiGroupSlotsForChannelType(slots, undefined)
    ).toHaveLength(slots.length)
  })

  test('does not mutate the input list', () => {
    const input = [...slots]
    filterUterapiGroupSlotsForChannelType(input, CHANNEL_TYPE_UTER_GPT)
    expect(input).toHaveLength(slots.length)
  })
})

describe('resolveUterapiPreviewGroup', () => {
  const groupSlots = [
    { name: 'Uter-API-Claude-kiro', group: 'Claude-kiro' },
    { name: 'Uter-API-Codex-标准', group: 'Codex-标准' },
  ]

  type Case = {
    active: string
    slots: Array<{ groupName?: string }>
    expected: string
    note: string
  }

  test.each<Case>([
    {
      active: 'Uter-API-Codex-标准',
      slots: [{ groupName: 'Uter-API-Claude-kiro' }],
      expected: 'Codex-标准',
      note: '用户显式选择优先于自动默认值',
    },
    {
      active: '',
      slots: [{ groupName: 'Uter-API-Claude-kiro' }],
      expected: 'Claude-kiro',
      note: '根因：自动默认值只写入凭证槽位时仍能被预览消费',
    },
    {
      active: 'Uter-API-Removed',
      slots: [{ groupName: 'Uter-API-Claude-kiro' }],
      expected: 'Claude-kiro',
      note: '上一品牌残留的失效选择不阻断默认分组',
    },
    {
      active: '',
      slots: [{ groupName: '  ' }, { groupName: 'Uter-API-Codex-标准' }],
      expected: '',
      note: '第一槽位为空时 fail-closed，不猜测其他槽位',
    },
    {
      active: '',
      slots: [],
      expected: '',
      note: '没有凭证槽位时不臆造分组',
    },
  ])('$note', ({ active, slots, expected }) => {
    expect(resolveUterapiPreviewGroup(active, slots, groupSlots)).toBe(expected)
  })
})
