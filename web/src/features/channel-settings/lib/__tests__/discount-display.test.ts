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
import { expect, test } from 'vitest'

import { formatMultiplier, multiplierLabel } from '../discount-display'

test.each([
  { value: 0.139, expected: 'x0.14' },
  { value: 0.6, expected: 'x0.6' },
  { value: 0.75, expected: 'x0.75' },
  { value: 1, expected: 'x1.0' },
  { value: 5, expected: 'x5.0' },
  { value: 12.5, expected: 'x12.5' },
  { value: undefined, expected: '—' },
  { value: Number.NaN, expected: '—' },
  { value: Number.POSITIVE_INFINITY, expected: '—' },
])('倍率格式 $value 显示为 $expected', (caseItem) => {
  expect(formatMultiplier(caseItem.value)).toBe(caseItem.expected)
})

test('逐维倍率按 input/output 分别计算', () => {
  expect(
    multiplierLabel(
      { input: 6, output: 25 },
      { input: 10, output: 50 }
    )
  ).toBe('x0.6 / x0.5')
})

test('per-unit 倍率只显示单值', () => {
  expect(
    multiplierLabel(
      { unit: 'per_second', perUnit: 1 },
      { unit: 'per_second', perUnit: 2 }
    )
  ).toBe('x0.5')
})

test('分母非正数或缺失时倍率不可用', () => {
  expect(multiplierLabel({ input: 5 }, { input: 0 })).toBe('—')
  expect(multiplierLabel({ input: 5 }, { input: undefined })).toBe('—')
})
