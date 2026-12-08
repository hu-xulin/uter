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
