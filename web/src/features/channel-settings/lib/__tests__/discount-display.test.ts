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

import {
  amountsFromInternal,
  formatMultiplier,
  multiplierLabel,
} from '../discount-display'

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
    multiplierLabel({ input: 6, output: 25 }, { input: 10, output: 50 })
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

// 渠道折扣列：同一分组倍率对 input/output 一致，只显示首个倍率。
test.each([
  {
    numerator: { input: 6, output: 25 },
    denominator: { input: 10, output: 50 },
    expected: 'x0.6',
  },
  {
    numerator: { input: 9.5, output: 47.5 },
    denominator: { input: 10, output: 50 },
    expected: 'x0.95',
  },
  { numerator: { output: 25 }, denominator: { output: 50 }, expected: 'x0.5' },
  { numerator: { input: 6 }, denominator: { input: 10 }, expected: 'x0.6' },
])('渠道折扣 firstOnly 只显示首个倍率', (caseItem) => {
  expect(multiplierLabel(caseItem.numerator, caseItem.denominator, true)).toBe(
    caseItem.expected
  )
})

test('firstOnly 分子分母均缺维度时仍返回破折号', () => {
  expect(multiplierLabel({}, {}, true)).toBe('—')
})

test('firstOnly 对 per-unit 单值不受影响', () => {
  expect(multiplierLabel({ perUnit: 1 }, { perUnit: 2 }, true)).toBe('x0.5')
})

test('工具函数默认逐维展示保留，供未来确实需要双维的场景使用', () => {
  expect(
    multiplierLabel({ input: 6, output: 25 }, { input: 10, output: 50 })
  ).toBe('x0.6 / x0.5')
})

test('分母非正数或缺失时倍率不可用', () => {
  expect(multiplierLabel({ input: 5 }, { input: 0 })).toBe('—')
  expect(multiplierLabel({ input: 5 }, { input: undefined })).toBe('—')
})

// 优特售价「未配置」回归锁：按秒 duration 表达式必须有可展示金额。
// 覆盖截图中 4 个模型的两类表达式形态，防止维度解析回归再次误报未配置。
test.each([
  {
    name: 'MiniMax-H3 / H3-Max 裸 duration',
    expr: 'has(lower(param("size")), "2k") ? tier("2k", duration * 0.1194029851) : tier("768p", duration * 0.0746268657)',
    perUnit: 0.1194029851,
  },
  {
    name: 'wan3.0-video / prime 钳位 duration',
    expr: 'has(lower(param("size")), "1080") ? tier("1080p", (duration > 0 ? duration : 5) * 0.1791045) : tier("720p", (duration > 0 ? duration : 5) * 0.0895522)',
    perUnit: 0.1791045,
  },
])('按秒表达式的优特售价映射为 per_second 单值：$name', (caseItem) => {
  const amounts = amountsFromInternal({
    mode: 'tiered_expr',
    billing_expr: caseItem.expr,
    updated_at: 1,
  })
  expect(amounts.unit).toBe('per_second')
  expect(amounts.perUnit).toBe(caseItem.perUnit)
  expect(amounts.input).toBeUndefined()
  expect(amounts.output).toBeUndefined()
})

test('按秒表达式可算出优特折扣（原价同口径 per_second）', () => {
  const sale = amountsFromInternal({
    mode: 'tiered_expr',
    billing_expr: 'tier("base", duration * 0.03)',
    updated_at: 1,
  })
  const original = { unit: 'per_second', perUnit: 0.06 }
  expect(multiplierLabel(sale, original)).toBe('x0.5')
})
