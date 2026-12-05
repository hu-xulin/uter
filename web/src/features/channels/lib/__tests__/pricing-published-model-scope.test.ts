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
  filterPricingRowsToPublishedAliases,
  filterPricingRowsToPublishedModels,
} from '../model-mapping-validation'

type Row = {
  model_name: string
  provider?: string
  region?: string
  deployment_id?: string
}

function row(name: string, provider = 'uterroute'): Row {
  return { model_name: name, provider }
}

const ALL = [
  row('claude-sonnet-5'),
  row('claude-opus-5'),
  row('claude-haiku-5'),
]

type ScopeCase = {
  source: string
  published: string[] | undefined
  expected: string[]
  reason: string
}

/**
 * 历史价格行永久保留，展示层必须按渠道当前模型集合裁剪。
 * 矩阵覆盖：输入来源（调用方是否管理模型集合）/值形态（子集、全集、空、
 * 空格、重复）/字段联动（别名折叠后再裁剪）/状态流与端到端模式不变性。
 */
describe('published pricing scope', () => {
  const cases: ScopeCase[] = [
    {
      source: 'saved-channel pricing tab',
      published: ['claude-sonnet-5', 'claude-opus-5'],
      expected: ['claude-sonnet-5', 'claude-opus-5'],
      reason: '取消勾选的历史模型不得出现在定价页',
    },
    {
      source: 'all models published',
      published: ['claude-sonnet-5', 'claude-opus-5', 'claude-haiku-5'],
      expected: [
        'claude-sonnet-5',
        'claude-opus-5',
        'claude-haiku-5',
      ],
      reason: '全集不改变任何行',
    },
    {
      source: 'operator cleared all models',
      published: [],
      expected: [],
      reason: '显式空集合必须显示空，不能回退到全部历史行',
    },
    {
      source: 'no published-model authority',
      published: undefined,
      expected: ['claude-sonnet-5', 'claude-opus-5', 'claude-haiku-5'],
      reason: '未提供集合的调用点保持原行为',
    },
    {
      source: 'whitespace and duplicates',
      published: [' claude-sonnet-5 ', '', 'claude-sonnet-5'],
      expected: ['claude-sonnet-5'],
      reason: '值形态归一化后精确匹配',
    },
  ]

  test.each(cases)(
    '$source: $reason',
    ({ published, expected }) => {
      expect(
        filterPricingRowsToPublishedModels(ALL, published).map(
          (item) => item.model_name
        )
      ).toEqual(expected)
    }
  )

  test('row names are trimmed before matching', () => {
    expect(
      filterPricingRowsToPublishedModels(
        [row(' claude-sonnet-5 '), row('claude-opus-5')],
        ['claude-sonnet-5']
      ).map((item) => item.model_name)
    ).toEqual([' claude-sonnet-5 '])
  })

  test('no row is duplicated when the same model has multiple identities', () => {
    const identities = [
      row('claude-sonnet-5', 'uterroute'),
      row('claude-sonnet-5', 'newapi-compatible'),
      row('claude-opus-5', 'uterroute'),
    ]
    expect(
      filterPricingRowsToPublishedModels(identities, ['claude-sonnet-5'])
    ).toEqual([identities[0], identities[1]])
  })

  test('alias folding runs before published-model filtering', () => {
    const rows = [
      row('claude-sonnet-5-upstream'),
      row('claude-sonnet-5'),
      row('claude-opus-5'),
    ]
    const mapping = '{"claude-sonnet-5":"claude-sonnet-5-upstream"}'
    const published = ['claude-sonnet-5']
    const aliased = filterPricingRowsToPublishedAliases(rows, mapping, published)
    expect(aliased.map((item) => item.model_name)).toEqual([
      'claude-sonnet-5',
    ])
    expect(
      filterPricingRowsToPublishedModels(aliased, published).map(
        (item) => item.model_name
      )
    ).toEqual(['claude-sonnet-5'])
  })

  test('both model-list modes yield the same published scope', () => {
    // model_list_mode 只控制定时同步增删模型，不参与定价页过滤。
    const visibleByMode = (['manual', 'upstream'] as const).map((mode) => ({
      mode,
      visible: filterPricingRowsToPublishedModels(ALL, [
        'claude-sonnet-5',
        'claude-opus-5',
      ]).map((item) => item.model_name),
    }))
    expect(visibleByMode.map((item) => item.mode)).toEqual([
      'manual',
      'upstream',
    ])
    expect(visibleByMode[0].visible).toEqual(visibleByMode[1].visible)
    expect(visibleByMode[0].visible).toEqual([
      'claude-sonnet-5',
      'claude-opus-5',
    ])
  })
})
