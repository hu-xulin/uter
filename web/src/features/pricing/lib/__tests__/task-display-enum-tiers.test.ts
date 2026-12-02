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

import type { BillingUsageSchema } from '../../types'
import { getTaskPricingDisplayTiers } from '../task-matrix-display'

// 真实 happyhorse-1.1-i2v 的 internal_pricing.billing_expr（DB 快照），官方价目表
// 与计费表达式都是 480P/720P/1080P 三档。plugin 曾漏声明 480P，导致展示层把
// 该档判为 unreachable 丢掉，优特价只剩两档、与官方价维度不一致。
const HAPPYHORSE_1_1_EXPR =
  'tier("bailian-video", u("seconds") * (u("resolution") == "480P" ? 0.0539730135 : u("resolution") == "720P" ? 0.107946027 : 0.143928036))'

// 修复前的 plugin schema：resolution enum 只有 720P/1080P。
const STALE_SCHEMA: BillingUsageSchema = {
  seconds: { type: 'number', unit: 'second' },
  resolution: { enum: ['720P', '1080P'] },
}

// 修复后的 plugin schema（resolutions 补 480P，与官方价目表一致）。
const FIXED_SCHEMA: BillingUsageSchema = {
  seconds: { type: 'number', unit: 'second' },
  resolution: { enum: ['480P', '720P', '1080P'] },
}

function labelsOf(schema: BillingUsageSchema): string[] {
  return getTaskPricingDisplayTiers(HAPPYHORSE_1_1_EXPR, schema).map((tier) => {
    const fromCondition = tier.conditions
      .map((condition) => condition.value)
      .filter(Boolean)
      .join('·')
    return fromCondition || tier.label
  })
}

function pricesOf(schema: BillingUsageSchema): Record<string, number> {
  const result: Record<string, number> = {}
  for (const tier of getTaskPricingDisplayTiers(HAPPYHORSE_1_1_EXPR, schema)) {
    const label = tier.conditions
      .map((condition) => condition.value)
      .filter(Boolean)
      .join('·')
    if (label) result[label] = tier.unitPrices.seconds
  }
  return result
}

describe('多档任务定价展示：优特价维度与官方价对齐', () => {
  test('表达式显式定价但 plugin schema 漏档时，展示层仍补全该档（修复前会丢 480P）', () => {
    // 三档齐全，且与官方价维度一致；顺序不参与断言（渲染按 label 对齐）。
    expect([...labelsOf(STALE_SCHEMA)].sort()).toEqual([
      '1080P',
      '480P',
      '720P',
    ])
    expect(pricesOf(STALE_SCHEMA)).toEqual({
      '480P': 0.0539730135,
      '720P': 0.107946027,
      '1080P': 0.143928036,
    })
  })

  test('plugin schema 修正后三档与价格均正确，且无重复档位', () => {
    const labels = labelsOf(FIXED_SCHEMA)
    expect([...labels].sort()).toEqual(['1080P', '480P', '720P'])
    expect(new Set(labels).size).toBe(3)
    expect(pricesOf(FIXED_SCHEMA)).toEqual({
      '480P': 0.0539730135,
      '720P': 0.107946027,
      '1080P': 0.143928036,
    })
  })

  test('表达式未提及的 enum 值不会被补全逻辑新增进展示档位', () => {
    // stale schema 只有 720P/1080P，表达式只显式提及 480P/720P。补全逻辑
    // 只能加进表达式写明的 480P，绝不凭空造出 4K 之类的第三档。
    expect(labelsOf(STALE_SCHEMA)).not.toContain('4K')
    expect(labelsOf(STALE_SCHEMA).sort()).toEqual(['1080P', '480P', '720P'])
  })

  test('plugin 与表达式都只有两档时，不冒出第三档', () => {
    const expr =
      'tier("bailian-video", u("seconds") * (u("resolution") == "720P" ? 0.1 : 0.14))'
    const tiers = getTaskPricingDisplayTiers(expr, {
      seconds: { type: 'number', unit: 'second' },
      resolution: { enum: ['720P', '1080P'] },
    })
    const labels = tiers.map((tier) =>
      tier.conditions
        .map((condition) => condition.value)
        .filter(Boolean)
        .join('·')
    )
    expect(labels).toEqual(['720P', '1080P'])
    expect(labels).not.toContain('480P')
  })
})

// 修复前 F6-1：wan2.6-i2v-flash 的表达式把三元嵌在乘积里，且音频档用裸
// u("audio") 真值判断（而非 u("audio") == true），展示层解析直接失败返回
// 空数组，卡片退化为原始表达式文本。
describe('嵌套三元 + 布尔真值条件的任务价解析', () => {
  const WAN_EXPR =
    'tier("bailian-video", u("seconds") * (u("resolution") == "720P" ? (u("audio") ? 0.0359281437 : 0.0179640719) : (u("audio") ? 0.0598802395 : 0.0299401198)))'
  const WAN_SCHEMA: BillingUsageSchema = {
    audio: { type: 'boolean' },
    resolution: { enum: ['720P', '1080P'] },
    seconds: { type: 'number', unit: 'second' },
  }

  test('解析出 4 档，价格与表达式各分支一一对应', () => {
    const tiers = getTaskPricingDisplayTiers(WAN_EXPR, WAN_SCHEMA)
    const matrix: Record<string, number> = {}
    for (const tier of tiers) {
      const label = tier.conditions
        .map((condition) => `${condition.field}=${condition.value}`)
        .join('&')
      matrix[label] = tier.unitPrices.seconds
    }
    expect(matrix).toEqual({
      'resolution=720P&audio=false': 0.0179640719,
      'resolution=720P&audio=true': 0.0359281437,
      'resolution=1080P&audio=false': 0.0299401198,
      'resolution=1080P&audio=true': 0.0598802395,
    })
  })
})
