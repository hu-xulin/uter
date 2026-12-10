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

import { normalizeModelList } from '../upstream-update-utils'

// Input-space matrix for the model list that gets persisted to a channel.
// Duplicates, whitespace and blank entries must be collapsed without losing
// legitimate names — this is the boundary that guards the manual model
// selection contract.
describe('normalizeModelList', () => {
  test.each([
    { label: '空数组', input: [], expected: [] },
    { label: '基本去重', input: ['a', 'b', 'a'], expected: ['a', 'b'] },
    { label: '前后空格被 trim', input: ['  a  ', 'b'], expected: ['a', 'b'] },
    {
      label: '空白项被丢弃',
      input: ['a', '', '   ', 'b'],
      expected: ['a', 'b'],
    },
    { label: '数字转字符串', input: [1, 2], expected: ['1', '2'] },
    { label: '0 转字符串保留', input: [0], expected: ['0'] },
    {
      label: 'null/undefined 被丢弃',
      input: [null, undefined, 'a'],
      expected: ['a'],
    },
    { label: 'false 被丢弃', input: [false, 'a'], expected: ['a'] },
    { label: 'trim 后重复被合并', input: ['a', ' a '], expected: ['a'] },
  ])('$label', ({ input, expected }) => {
    expect(normalizeModelList(input)).toEqual(expected)
  })

  test('不修改入参数组', () => {
    const input = [' a ', 'b']
    normalizeModelList(input)
    expect(input).toEqual([' a ', 'b'])
  })
})
