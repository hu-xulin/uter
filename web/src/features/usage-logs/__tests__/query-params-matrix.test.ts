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

import { buildQueryParams } from '../lib/query-params'

// Input-space matrix for the filter/query builder: every filter value the user
// can type or clear flows through here. Empty/nullish values must be omitted so
// they don't become `?type=` filters; 0 and false are valid and must survive.
describe('buildQueryParams', () => {
  test.each([
    { label: '空串被省略', value: '', present: false },
    { label: 'null 被省略', value: null, present: false },
    { label: 'undefined 被省略', value: undefined, present: false },
    { label: '数字 0 保留', value: 0, present: true, as: '0' },
    { label: 'false 保留', value: false, present: true, as: 'false' },
    { label: 'true 保留', value: true, present: true, as: 'true' },
    { label: '空格串保留为真实值', value: '  ', present: true, as: '  ' },
    { label: '普通文本保留', value: 'abc', present: true, as: 'abc' },
    {
      label: '数组按 String 展开',
      value: ['a', 'b'],
      present: true,
      as: 'a,b',
    },
  ])('$label', ({ value, present, ...rest }) => {
    const params = buildQueryParams({ key: value })
    expect(params.has('key')).toBe(present)
    if (present) expect(params.get('key')).toBe((rest as { as: string }).as)
  })

  test('多字段只保留有效值，顺序稳定', () => {
    const params = buildQueryParams({
      a: '1',
      b: '',
      c: 0,
      d: null,
      e: false,
    })
    expect(params.toString()).toBe('a=1&c=0&e=false')
  })
})
