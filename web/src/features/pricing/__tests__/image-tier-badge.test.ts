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
  backendDiscountPercent,
  backendMarkupText,
  backendVerifiedDimensionRatio,
  backendVerifiedTierRatio,
} from '../lib/backend-comparison'
import type { PricingComparisonResult } from '../types'

const resultWith = (
  dimensions: PricingComparisonResult['dimensions']
): PricingComparisonResult => ({
  model: 'qwen-image-3.0-pro',
  dimensions,
  badge: { visible: false },
  verification_status: 'VERIFIED',
  freshness_status: 'CURRENT_VERIFIED',
})

describe('per-image and tier ratios come only from backend dimensions', () => {
  it('stays silent when the backend sends no per-image or tier dimension', () => {
    const result = resultWith({})
    expect(backendVerifiedDimensionRatio(result, 'per_image')).toBeUndefined()
    expect(backendVerifiedTierRatio(result, 'qima_output_1k')).toBeUndefined()
    expect(backendDiscountPercent(undefined)).toBeNull()
    expect(backendMarkupText(undefined)).toBeNull()
  })

  it.each([
    ['0.8', 20, null],
    ['1.25', null, '1.25'],
  ])('renders backend per-image ratio %s', (ratio, discount, markup) => {
    const result = resultWith({
      per_image: {
        official: '0.003003',
        utter: '0.002402',
        ratio,
        status: 'VERIFIED',
      },
    })
    const raw = backendVerifiedDimensionRatio(result, 'per_image')
    expect(backendDiscountPercent(raw)).toBe(discount)
    expect(backendMarkupText(raw)).toBe(markup)
  })

  it('does not reuse an input dimension as a per-tier dimension', () => {
    const result = resultWith({
      input: { official: '1', utter: '0.8', ratio: '0.8', status: 'VERIFIED' },
    })
    expect(backendVerifiedTierRatio(result, '1k')).toBeUndefined()
  })
})
