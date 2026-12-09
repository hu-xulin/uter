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

import { officialTierVariablePriceUSD } from '../model-pricing-core'

describe('officialTierVariablePriceUSD', () => {
  const official = {
    model_ratio: 0.5,
    completion_ratio: 5,
    cache_ratio: 0.1,
    create_cache_ratio: 1.25,
    create_cache_1h_ratio: 2,
  }

  test('maps the Claude 1-hour cache write to its own official ratio', () => {
    // base = model_ratio * 2 = 1 USD/M; cc1h = 1 * 2 = 2 USD/M, distinct
    // from the 5-minute write (cc = 1 * 1.25 = 1.25 USD/M).
    expect(officialTierVariablePriceUSD(official, 'cc1h')).toBe(2)
    expect(officialTierVariablePriceUSD(official, 'cc')).toBe(1.25)
  })

  test('maps image/audio and long-cache dimensions from their preset ratios', () => {
    const full = {
      model_ratio: 0.5,
      completion_ratio: 5,
      image_ratio: 0.25,
      image_output_ratio: 60,
      image_cache_ratio: 0.1,
      audio_ratio: 2,
      audio_completion_ratio: 4,
      create_cache_12h_ratio: 3,
    }
    // base = model_ratio * 2 = 1 USD/M
    expect(officialTierVariablePriceUSD(full, 'img')).toBe(0.25)
    expect(officialTierVariablePriceUSD(full, 'img_o')).toBe(60)
    expect(officialTierVariablePriceUSD(full, 'img_cr')).toBe(0.1)
    expect(officialTierVariablePriceUSD(full, 'ai')).toBe(2)
    expect(officialTierVariablePriceUSD(full, 'ao')).toBe(8)
    expect(officialTierVariablePriceUSD(full, 'cc12h')).toBe(3)
  })

  test('returns null for img_o / img_cr when the preset omits those ratios', () => {
    expect(officialTierVariablePriceUSD(official, 'img_o')).toBeNull()
    expect(officialTierVariablePriceUSD(official, 'img_cr')).toBeNull()
    expect(officialTierVariablePriceUSD(official, 'cc12h')).toBeNull()
  })

  test('treats an explicit zero ratio as a real $0 price, not a missing dimension', () => {
    // gpt-image 的上游表达式 `c * 0` 把输出明确写为 0：②优特官方价会带
    // completion_ratio=0。卡片必须显示 $0，而不是把它当成缺失显示 "-"。
    const zeroOutput = { model_ratio: 2.5, completion_ratio: 0 }
    expect(officialTierVariablePriceUSD(zeroOutput, 'c')).toBe(0)
    // 字段真的不存在时仍返回 null（显示 "-"）。
    expect(officialTierVariablePriceUSD({ model_ratio: 2.5 }, 'c')).toBeNull()
    // 其他上游明确的 0 维度同理。
    expect(
      officialTierVariablePriceUSD({ model_ratio: 2.5, cache_ratio: 0 }, 'cr')
    ).toBe(0)
  })

  test('returns null for cc1h when the preset has no 1-hour ratio', () => {
    const without1h: Record<string, number> = {
      model_ratio: 0.5,
      completion_ratio: 5,
      cache_ratio: 0.1,
      create_cache_ratio: 1.25,
    }
    expect(officialTierVariablePriceUSD(without1h, 'cc1h')).toBeNull()
    // The 5-minute write and other dimensions keep working.
    expect(officialTierVariablePriceUSD(without1h, 'cc')).toBe(1.25)
    expect(officialTierVariablePriceUSD(without1h, 'c')).toBe(5)
  })
})
