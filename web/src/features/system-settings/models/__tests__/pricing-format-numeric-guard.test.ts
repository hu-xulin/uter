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

import { formatPricingNumber } from '../pricing-format'
import { hasPricingValue } from '../model-pricing-snapshots'

// Input-space matrix for the display formatter and the snapshot presence gate:
// a whitespace-only or boolean value must never produce a "0" price string or
// be treated as a present price.
describe('formatPricingNumber numeric guard', () => {
  const cases: Array<{ label: string; input: unknown; expected: string }> = [
    { label: '正常小数', input: '0.3', expected: '0.3' },
    { label: '数字 0 保留', input: 0, expected: '0' },
    { label: '空格串不显示 0', input: '   ', expected: '' },
    { label: '空串不显示', input: '', expected: '' },
    { label: '布尔 true 不显示 1', input: true, expected: '' },
    { label: '布尔 false 不显示', input: false, expected: '' },
    { label: '非数字不显示', input: 'abc', expected: '' },
    { label: 'null 不显示', input: null, expected: '' },
    { label: 'undefined 不显示', input: undefined, expected: '' },
  ]

  test.each(cases)('$label：$input → "$expected"', ({ input, expected }) => {
    expect(formatPricingNumber(input)).toBe(expected)
  })
})

describe('hasPricingValue', () => {
  test.each([
    { label: '正常值存在', value: '0.3', expected: true },
    { label: '空串不存在', value: '', expected: false },
    { label: 'undefined 不存在', value: undefined, expected: false },
  ])('$label', ({ value, expected }) => {
    expect(hasPricingValue(value)).toBe(expected)
  })
})
