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
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { describe, expect, test } from 'vitest'

import { formatTaskUsageUnitPrice } from '../lib/dynamic-price'
import {
  formatDisplayPriceNumber,
  formatOfficialPrice,
  formatPrice,
  PRICING_DISPLAY_FRACTION_DIGITS,
} from '../lib/price'
import type { PricingModel } from '../types'

const repoWeb = process.cwd()

function model(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'precision-model',
    quota_type: 0,
    model_ratio: 0.336323,
    completion_ratio: 1,
    enable_groups: ['default'],
    ...overrides,
  }
}

describe('pricing display precision', () => {
  test('rounds Uter and official display prices to two decimals', () => {
    expect(PRICING_DISPLAY_FRACTION_DIGITS).toBe(2)
    // 0.336323 × 2 = 0.672646；展示四舍五入为 0.67，底层数值不变。
    expect(formatPrice(model(), 'input', 'M')).toBe('$0.67')
    expect(formatOfficialPrice(model({ model_ratio: 0.123456 }), 'input', 'M')).toBe(
      '$0.25'
    )
    expect(model().model_ratio).toBe(0.336323)
  })

  test('always pads display prices to exactly two decimals', () => {
    expect(formatDisplayPriceNumber(1)).toBe('1.00')
    expect(formatDisplayPriceNumber(2.5)).toBe('2.50')
    expect(formatDisplayPriceNumber(0)).toBe('0.00')
    expect(formatDisplayPriceNumber(0.001)).toBe('0.01')
    expect(formatPrice(model({ model_ratio: 2.5 }), 'input', 'M')).toBe(
      '$5.00'
    )
    expect(formatTaskUsageUnitPrice(0, { tokenUnit: 'M' })).toBe('$0.00')
  })

  test('keeps more-than-two-decimal precision out of pricing display formatters', () => {
    const priceSource = readFileSync(
      resolve(repoWeb, 'src/features/pricing/lib/price.ts'),
      'utf8'
    )
    expect(priceSource).not.toMatch(/digitsLarge:\s*4/)
    expect(priceSource).not.toMatch(/digitsSmall:\s*6/)

    const dynamicSource = readFileSync(
      resolve(repoWeb, 'src/features/pricing/lib/dynamic-price.ts'),
      'utf8'
    )
    expect(dynamicSource).not.toMatch(/digitsLarge:\s*4/)
    expect(dynamicSource).not.toMatch(/digitsSmall:\s*6/)
  })
})
