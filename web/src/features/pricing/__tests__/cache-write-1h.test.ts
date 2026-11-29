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

import { getOfficialPresetTokenUSD } from '../lib/price'

// 官网 Anthropic 价格页同时给出 5m 与 1h cache write 两档。
// 官方价必须逐档展示，且 5m=1.25×base、1h=2×base，不能互相覆盖。
describe('official cache-write dimensions', () => {
  const official = {
    model_ratio: 2.5, // base = $5/M
    completion_ratio: 5,
    cache_ratio: 0.1,
    create_cache_ratio: 1.25, // 5m = $6.25/M
    create_cache_1h_ratio: 2, // 1h = $10/M
  }

  it('maps 5m and 1h cache write to distinct official USD prices', () => {
    expect(getOfficialPresetTokenUSD(official, 'create_cache')).toBeCloseTo(
      6.25
    )
    expect(getOfficialPresetTokenUSD(official, 'create_cache_1h')).toBeCloseTo(
      10
    )
  })

  it('returns NaN for 1h when the preset has no 1h ratio', () => {
    const without1h = { model_ratio: 2.5, create_cache_ratio: 1.25 }
    expect(
      Number.isNaN(getOfficialPresetTokenUSD(without1h, 'create_cache_1h'))
    ).toBe(true)
    expect(getOfficialPresetTokenUSD(without1h, 'create_cache')).toBeCloseTo(
      6.25
    )
  })
})
