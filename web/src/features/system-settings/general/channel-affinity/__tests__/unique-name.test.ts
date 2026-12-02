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

import { makeUniqueName } from '../constants'

// Input-space matrix for the "new rule name" input: an operator can paste a
// name with spaces, duplicate an existing name, or leave it blank. The result
// must always be unique and never collide with an existing entry.
describe('makeUniqueName', () => {
  test.each([
    {
      label: '空名降级 rule',
      existing: new Set<string>(),
      base: '',
      expected: 'rule',
    },
    {
      label: '纯空格降级 rule',
      existing: new Set<string>(),
      base: '   ',
      expected: 'rule',
    },
    {
      label: '前后空格被 trim',
      existing: new Set<string>(),
      base: '  VIP  ',
      expected: 'VIP',
    },
    {
      label: '不重名时原样',
      existing: new Set(['other']),
      base: 'VIP',
      expected: 'VIP',
    },
    {
      label: '重名加 -2',
      existing: new Set(['VIP']),
      base: 'VIP',
      expected: 'VIP-2',
    },
    {
      label: '连续重名选下一个空位',
      existing: new Set(['VIP', 'VIP-2', 'VIP-3']),
      base: 'VIP',
      expected: 'VIP-4',
    },
    {
      label: '空格名与已存在 rule 冲突时加后缀',
      existing: new Set(['rule']),
      base: '  ',
      expected: 'rule-2',
    },
  ])('$label', ({ existing, base, expected }) => {
    expect(makeUniqueName(existing, base)).toBe(expected)
  })

  test('返回值不与既有集合冲突', () => {
    const existing = new Set(['a', 'a-2'])
    const result = makeUniqueName(existing, 'a')
    expect(existing.has(result)).toBe(false)
  })
})
