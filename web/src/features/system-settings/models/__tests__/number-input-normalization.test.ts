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

import { toNumberOrNull } from '../model-pricing-core'

// Input-space matrix for the price/ratio text input -> number boundary.
// These values are used directly in billing expressions, so "invalid input"
// must collapse to null (never NaN, never 0, never a partial parse).
describe('toNumberOrNull', () => {
  const cases: Array<{
    label: string
    input: unknown
    expected: number | null
  }> = [
    { label: '正常整数字符串', input: '15', expected: 15 },
    { label: '正常小数字符串', input: '0.3', expected: 0.3 },
    { label: '数字 0 保留而非当作空', input: 0, expected: 0 },
    { label: '字符串 0 保留', input: '0', expected: 0 },
    { label: '负数保留', input: '-3.75', expected: -3.75 },
    { label: '前后空格被 Number 容忍', input: '  2.5  ', expected: 2.5 },
    { label: '空字符串归 null', input: '', expected: null },
    { label: '纯空格归 null', input: '   ', expected: null },
    { label: 'null 归 null', input: null, expected: null },
    { label: 'undefined 归 null', input: undefined, expected: null },
    { label: 'false 归 null', input: false, expected: null },
    { label: 'true 归 null', input: true, expected: null },
    { label: '非数字文本归 null', input: 'abc', expected: null },
    { label: '半解析文本归 null 而非取前缀', input: '12abc', expected: null },
    { label: 'Infinity 文本归 null', input: 'Infinity', expected: null },
    { label: 'NaN 归 null', input: Number.NaN, expected: null },
    {
      label: '正 Infinity 归 null',
      input: Number.POSITIVE_INFINITY,
      expected: null,
    },
    { label: '科学计数法保留', input: '1e-3', expected: 0.001 },
  ]

  test.each(cases)('$label：$input → $expected', ({ input, expected }) => {
    expect(toNumberOrNull(input)).toBe(expected)
  })
})
