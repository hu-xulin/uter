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
