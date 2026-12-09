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

import {
  calculateTokenPrice,
  getCardOriginalOfficialPrices,
  getOfficialPresetTokenUSD,
  mergeOfficialDisplayRatios,
} from '../lib/price'
import type { PricingModel } from '../types'

function tokenModel(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'audio-model',
    quota_type: 0,
    model_ratio: 2.5,
    completion_ratio: 1,
    enable_groups: ['default'],
    ...overrides,
  }
}

function requireRatios(
  value: Record<string, number> | undefined
): Record<string, number> {
  if (!value) throw new Error('expected official price ratios')
  return value
}

describe('official preset dimension prices', () => {
  it('audio output official price is read from the backend canonical USD field', () => {
    // 官方价唯一契约在后端 resolveOfficialUSD；前端只读后端下发的绝对价。
    // 这里同时断言它与平台 calculateTokenPrice 同口径，防止后端展开时漏乘
    // base(model_ratio×2)（历史 bug：把 $3/M 算成 $0.6/M，折扣被凭空放大）。
    const official = {
      model_ratio: 2.5,
      audio_ratio: 1,
      audio_completion_ratio: 0.6,
      official_usd_audio_output: 3,
    }
    const model = tokenModel({ audio_ratio: 1, audio_completion_ratio: 0.6 })
    expect(getOfficialPresetTokenUSD(official, 'audio_output')).toBeCloseTo(
      calculateTokenPrice(model, 'audio_output', 1)
    )
    expect(getOfficialPresetTokenUSD(official, 'audio_output')).toBeCloseTo(3)
  })

  it('audio output official price keeps distinct base across presets', () => {
    const cheap = { official_usd_audio_output: 1 }
    const pricey = { official_usd_audio_output: 4 }
    expect(getOfficialPresetTokenUSD(cheap, 'audio_output')).toBeCloseTo(1)
    expect(getOfficialPresetTokenUSD(pricey, 'audio_output')).toBeCloseTo(4)
  })

  it('never derives a second official price from ratio fields', () => {
    // 回归锁：只有 model_ratio / audio_ratio 而没有后端展开字段时，必须
    // 按「无官方价」静默返回 NaN，禁止前端再实现一套 ×2 推导。
    const ratioOnly = {
      model_ratio: 2.5,
      audio_ratio: 1,
      audio_completion_ratio: 0.6,
    }
    expect(
      Number.isNaN(getOfficialPresetTokenUSD(ratioOnly, 'audio_output'))
    ).toBe(true)
    expect(Number.isNaN(getOfficialPresetTokenUSD(ratioOnly, 'input'))).toBe(
      true
    )
  })
})

describe('extended token dimension whitelist', () => {
  const cases = [
    {
      type: 'create_cache_1h',
      field: 'official_usd_create_cache_1h',
      ratioField: 'create_cache_1h_ratio',
      tierField: 'create_cache_1h_per_million_usd',
      amount: 10,
    },
    {
      type: 'create_cache_12h',
      field: 'official_usd_create_cache_12h',
      ratioField: 'create_cache_12h_ratio',
      tierField: 'create_cache_12h_per_million_usd',
      amount: 15,
    },
    {
      type: 'image_output',
      field: 'official_usd_image_output',
      ratioField: 'image_output_ratio',
      tierField: 'image_output_per_million_usd',
      amount: 20,
    },
    {
      type: 'image_cache',
      field: 'official_usd_image_cache',
      ratioField: 'image_cache_ratio',
      tierField: 'image_cache_per_million_usd',
      amount: 25,
    },
  ] as const

  it.each(cases)(
    'reads $type official USD from the backend canonical field',
    (item) => {
      const official: Record<string, number> = {
        model_ratio: 1,
        [item.field]: item.amount,
      }
      expect(getOfficialPresetTokenUSD(official, item.type)).toBeCloseTo(
        item.amount
      )
      expect(Number.isNaN(getOfficialPresetTokenUSD({}, item.type))).toBe(true)
    }
  )

  it.each(cases)(
    'maps card original $type without inventing a scalar sale price',
    (item) => {
      const tier = {
        unit: 'per_1m_token',
        input_per_million_usd: 2,
        [item.tierField]: item.amount,
      }
      const entry = getCardOriginalOfficialPrices(tier)
      expect(entry?.[item.field]).toBeCloseTo(item.amount)
      expect(entry?.[item.ratioField]).toBeCloseTo(item.amount / 2)
      // 平面模型没有这些倍率字段；不能拿 5m / 图像输入价冒充售价。
      expect(
        Number.isNaN(
          calculateTokenPrice(tokenModel({ model_ratio: 1 }), item.type, 1)
        )
      ).toBe(true)
    }
  )
})

// gpt-image 等模型的 ②优特官方价在上游表达式里把「输出」明确写成 0
// （`c * 0`），card_original_price 里 output_per_million_usd=0 是「上游明确
// 给出的合法价格」，不是「字段缺失」。旧实现用 positive() 把 0 一并丢弃，
// 于是定价卡片的官方行在该维度显示 "-"，而优特行显示 $0，同一维度两侧
// 自相矛盾。这里锁定：上游明确为 0 的维度必须原样保留为 0，只有字段真的
// 不存在（undefined）才返回 null 让卡片显示 "-"。不按倍率推导、不生成价格。
describe('②优特官方价保留上游明确为 0 的维度', () => {
  const imageModels = [
    'gpt-image-2',
    'gpt-image-2.5-flare',
    'gpt-image-2.5-sunburst',
    'gpt-image-2.6-flare',
  ]
  const zeroCases = [
    { field: 'output_per_million_usd', ratio: 'completion_ratio' },
    { field: 'cache_per_million_usd', ratio: 'cache_ratio' },
    { field: 'image_input_per_million_usd', ratio: 'image_ratio' },
    { field: 'image_output_per_million_usd', ratio: 'image_output_ratio' },
  ] as const

  it.each(imageModels)('%s 上游明确的 output=0 保留为官方价 0', (name) => {
    const tier = {
      unit: 'per_1m_token',
      input_per_million_usd: 5,
      output_per_million_usd: 0,
      cache_per_million_usd: 1.25,
      image_input_per_million_usd: 8,
      image_output_per_million_usd: 30,
    }
    const entry = requireRatios(getCardOriginalOfficialPrices(tier))
    expect(entry).toBeDefined()
    expect(entry['completion_ratio']).toBe(0)
    expect(entry['official_usd_output']).toBe(0)
    // 其他维度不受影响
    expect(entry['official_usd_cache']).toBeCloseTo(1.25)
    expect(entry['official_usd_image']).toBeCloseTo(8)
    expect(entry['official_usd_image_output']).toBeCloseTo(30)
    expect(name).toBeTruthy()
  })

  it.each(zeroCases)(
    '上游给出 $field=0 时保留 0，字段缺失时不臆造',
    ({ field, ratio }) => {
      const withZero = requireRatios(
        getCardOriginalOfficialPrices({
          unit: 'per_1m_token',
          input_per_million_usd: 2,
          [field]: 0,
        })
      )
      expect(withZero[ratio]).toBe(0)

      const missing = requireRatios(
        getCardOriginalOfficialPrices({
          unit: 'per_1m_token',
          input_per_million_usd: 2,
        })
      )
      expect(missing[ratio]).toBeUndefined()
    }
  )

  it('明确为 0 的官方维度必须按 $0 读取，而不是被当成缺失显示 "-"', () => {
    const entry = getCardOriginalOfficialPrices({
      unit: 'per_1m_token',
      input_per_million_usd: 5,
      output_per_million_usd: 0,
    })
    expect(getOfficialPresetTokenUSD(entry, 'output')).toBe(0)
    expect(getOfficialPresetTokenUSD(entry, 'cache')).toBeNaN()
  })
})

// 卡片「官方」行的维度合并：②优特官方价优先，①官方价链只补②缺失的维度。
// MiniMax-M2.5 的 Uter-Router 行只发布了 input/output，但全局模型定义仍按
// cache read/write 渲染卡片；旧实现 `card ?? preset` 让②整份覆盖①，于是这两列
// 显示 "-"。合并只消费后端已解析的两侧价格，不生成第三套价格，也不改销售价。
describe('卡片官方行维度合并（②优先，①补缺）', () => {
  const miniMaxCard = requireRatios(
    getCardOriginalOfficialPrices({
      unit: 'per_1m_token',
      input_per_million_usd: 0.3,
      output_per_million_usd: 1.2,
    })
  )
  const miniMaxPreset = {
    model_ratio: 0.15,
    completion_ratio: 4,
    cache_ratio: 0.1,
    create_cache_ratio: 1.25,
    official_usd_input: 0.3,
    official_usd_output: 1.2,
    official_usd_cache: 0.03,
    official_usd_create_cache: 0.375,
  }

  it('MiniMax-M2.5：②缺 cache 维度时从①补齐，基准与已有维度仍以②为准', () => {
    const merged = requireRatios(
      mergeOfficialDisplayRatios(miniMaxCard, miniMaxPreset)
    )

    expect(merged.model_ratio).toBeCloseTo(0.15)
    expect(merged.completion_ratio).toBeCloseTo(4)
    expect(merged.cache_ratio).toBeCloseTo(0.1)
    expect(merged.create_cache_ratio).toBeCloseTo(1.25)
    expect(getOfficialPresetTokenUSD(merged, 'input')).toBeCloseTo(0.3)
    expect(getOfficialPresetTokenUSD(merged, 'output')).toBeCloseTo(1.2)
    expect(getOfficialPresetTokenUSD(merged, 'cache')).toBeCloseTo(0.03)
    expect(getOfficialPresetTokenUSD(merged, 'create_cache')).toBeCloseTo(0.375)
  })

  it('②已有维度（含合法 0）不被①覆盖', () => {
    const card = requireRatios(
      getCardOriginalOfficialPrices({
        unit: 'per_1m_token',
        input_per_million_usd: 5,
        output_per_million_usd: 0,
        cache_per_million_usd: 1.25,
      })
    )
    const preset = {
      model_ratio: 4,
      completion_ratio: 3.75,
      cache_ratio: 0.5,
      official_usd_output: 30,
      official_usd_cache: 2.5,
    }
    const merged = requireRatios(mergeOfficialDisplayRatios(card, preset))

    expect(merged.model_ratio).toBeCloseTo(2.5)
    expect(merged.completion_ratio).toBe(0)
    expect(getOfficialPresetTokenUSD(merged, 'output')).toBe(0)
    expect(merged.cache_ratio).toBeCloseTo(0.25)
    expect(getOfficialPresetTokenUSD(merged, 'cache')).toBeCloseTo(1.25)
  })

  it('单侧缺失时直接返回另一侧，不构造空字典', () => {
    expect(mergeOfficialDisplayRatios(undefined, miniMaxPreset)).toBe(
      miniMaxPreset
    )
    expect(mergeOfficialDisplayRatios(miniMaxCard, undefined)).toBe(miniMaxCard)
    expect(mergeOfficialDisplayRatios(undefined, undefined)).toBeUndefined()
  })
})
