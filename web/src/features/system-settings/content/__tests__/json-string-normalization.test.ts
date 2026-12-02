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

import { normalizeJsonString } from '../utils'

// Input-space matrix for a JSON textarea that is persisted as a string. The
// content can be an operator-typed fragment, a pasted document, or a blank
// field. Invalid JSON must be preserved (trimmed) rather than silently turned
// into a different structure.
describe('normalizeJsonString', () => {
  test.each([
    { label: '空串用默认 []', value: '', expected: '[]' },
    { label: '纯空格用默认 []', value: '   ', expected: '[]' },
    { label: '自定义默认值', value: '', fallback: '{}', expected: '{}' },
    { label: '合法 JSON 被压缩', value: '{ "a": 1 }', expected: '{"a":1}' },
    { label: '数组保留', value: '[1, 2]', expected: '[1,2]' },
    { label: '带空格的合法 JSON 被压缩', value: '  [ 1 ]  ', expected: '[1]' },
    {
      label: '非法 JSON 保留去空格原文',
      value: '  { bad  ',
      expected: '{ bad',
    },
    { label: '纯文本保留', value: '  hello  ', expected: 'hello' },
    { label: '数字字面量规范化', value: '  42  ', expected: '42' },
    { label: 'null 字面量规范化', value: 'null', expected: 'null' },
  ])('$label', ({ value, fallback, expected }) => {
    expect(normalizeJsonString(value, fallback)).toBe(expected)
  })
})
