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

import {
  normalizeHttp2ConnectionShards,
  normalizeHttpProtocol,
} from '../channel-form'

// Input-space matrix for the HTTP protocol select (a free-form value that can
// come from an old saved channel or an edited JSON payload), and its dependent
// shard count. Unknown values must fail closed to auto / 1, never leak into the
// relay config.
describe('normalizeHttpProtocol', () => {
  const cases: Array<{
    label: string
    input: string | undefined | null
    expected: 'auto' | 'http1'
  }> = [
    { label: 'http1 原样', input: 'http1', expected: 'http1' },
    { label: 'HTTP1 大写归一', input: 'HTTP1', expected: 'http1' },
    { label: '带空格的 HTTP1', input: '  http1  ', expected: 'http1' },
    { label: 'auto 原样', input: 'auto', expected: 'auto' },
    { label: '空串降级 auto', input: '', expected: 'auto' },
    { label: '纯空格降级 auto', input: '   ', expected: 'auto' },
    { label: 'undefined 降级 auto', input: undefined, expected: 'auto' },
    { label: 'null 降级 auto', input: null, expected: 'auto' },
    { label: 'http2 旧值降级 auto', input: 'http2', expected: 'auto' },
    { label: '未知值降级 auto', input: 'garbage', expected: 'auto' },
  ]

  test.each(cases)('$label：$input → $expected', ({ input, expected }) => {
    expect(normalizeHttpProtocol(input)).toBe(expected)
  })
})

describe('normalizeHttp2ConnectionShards', () => {
  const cases: Array<{
    label: string
    input: number | undefined | null
    expected: number
  }> = [
    { label: '正常值保留', input: 4, expected: 4 },
    { label: '边界 1 保留', input: 1, expected: 1 },
    { label: '边界 8 保留', input: 8, expected: 8 },
    { label: 'undefined 归 1', input: undefined, expected: 1 },
    { label: 'null 归 1', input: null, expected: 1 },
    { label: 'NaN 归 1', input: Number.NaN, expected: 1 },
    { label: '0 归 1', input: 0, expected: 1 },
    { label: '负数归 1', input: -3, expected: 1 },
    { label: '小于 1 的小数归 1', input: 0.5, expected: 1 },
    { label: '超过上限钳到 8', input: 99, expected: 8 },
  ]

  test.each(cases)('$label：$input → $expected', ({ input, expected }) => {
    expect(normalizeHttp2ConnectionShards(input)).toBe(expected)
  })
})
