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
import { createInstance, type Resource, type TFunction } from 'i18next'
import { expect, test } from 'vitest'

import en from '@/i18n/locales/en.json'
import zhTW from '@/i18n/locales/zh-TW.json'
import zh from '@/i18n/locales/zh.json'

import { formatBillingCondition } from '../billing-expression/condition-display'

type Lang = 'zh' | 'zh-TW' | 'en'

const RESOURCES: Record<Lang, Resource> = {
  zh: { zh },
  'zh-TW': { 'zh-TW': zhTW },
  en: { en },
}

async function translator(lang: Lang): Promise<TFunction> {
  const instance = createInstance()
  await instance.init({ lng: lang, resources: RESOURCES[lang] })
  return instance.t
}

// 输入来源 × 值形态：月/日/分钟的单值、闭区间与开区间。
const calendarCases: Array<[string, string]> = [
  ['month("UTC") == 10', '10月（UTC）'],
  ['month("UTC") >= 10 && month("UTC") <= 12', '10月至12月（UTC）'],
  ['month("UTC") > 9 && month("UTC") < 12', '10月至11月（UTC）'],
  ['day("UTC") == 14', '14日（UTC）'],
  ['day("UTC") >= 14 && day("UTC") <= 31', '14日至31日（UTC）'],
  ['day("UTC") > 13 && day("UTC") < 32', '14日至31日（UTC）'],
  ['minute("UTC") == 5', '第5分钟（UTC）'],
  ['minute("UTC") >= 5 && minute("UTC") <= 10', '第5至10分钟（UTC）'],
]

// 字段联动：月+日合并、析取、补集消除歧义。
const combinedCases: Array<[string, string]> = [
  ['month("UTC") == 10 && day("UTC") == 14', '10月14日（UTC）'],
  [
    'month("UTC") == 10 && day("UTC") >= 14 && day("UTC") <= 31',
    '10月14日至31日（UTC）',
  ],
  [
    'month("UTC") == 10 && day("UTC") >= 14 && day("UTC") <= 31 || month("UTC") == 11',
    '10月14日至31日或11月（UTC）',
  ],
  [
    '!(month("UTC") == 10 && day("UTC") >= 14 && day("UTC") <= 31 || month("UTC") == 11)',
    '（10月14日至31日或11月）以外的时段（UTC）',
  ],
]

// 回归：星期与小时原本就是自然语言，不能被历法重构破坏。
const preservedCases: Array<[string, string]> = [
  ['weekday("UTC") == 1', '周一（UTC）'],
  ['hour("UTC") >= 9 && hour("UTC") < 12', '09:00至12:00（UTC）'],
]

test.each(calendarCases)(
  '中文历法条件 %s 显示为 %s',
  async (source, expected) => {
    const t = await translator('zh')
    expect(formatBillingCondition(source, t, 'zh')).toBe(expected)
  }
)

test.each(combinedCases)(
  '中文条件组合 %s 显示为 %s',
  async (source, expected) => {
    const t = await translator('zh')
    expect(formatBillingCondition(source, t, 'zh')).toBe(expected)
  }
)

test.each(preservedCases)('原有条件 %s 保持 %s', async (source, expected) => {
  const t = await translator('zh')
  expect(formatBillingCondition(source, t, 'zh')).toBe(expected)
})

// 多语言：同一份 AST 在 zh-TW / en 下各自成句，不漏英文源码。
test.each([
  [
    'zh-TW',
    'month("UTC") == 10 && day("UTC") >= 14 && day("UTC") <= 31',
    '10月14日至31日（UTC）',
  ],
  [
    'en',
    'month("UTC") == 10 && day("UTC") >= 14 && day("UTC") <= 31',
    'days 14–31 of month 10 (UTC)',
  ],
  ['en', 'month("UTC") == 10', 'month 10 (UTC)'],
] as Array<[Lang, string, string]>)(
  '%s 下 %s 显示为 %s',
  async (lang, source, expected) => {
    const t = await translator(lang)
    expect(formatBillingCondition(source, t, lang)).toBe(expected)
  }
)

// 端到端：真实上游表达式（channel_model_pricing.internal_pricing 的 billing_expr），
// 日条件只有下界 >= 14，仍应补全到 31 日并包含补集与时区后缀。
test('真实分档表达式的 discount 与 peak 条件均可读', async () => {
  const t = await translator('zh')
  const discount =
    '((month("UTC") == 10 && day("UTC") >= 14) || month("UTC") == 11)'
  const peak = `!${discount}`
  expect(formatBillingCondition(discount, t, 'zh')).toBe(
    '10月14日至31日或11月（UTC）'
  )
  expect(formatBillingCondition(peak, t, 'zh')).toBe(
    '（10月14日至31日或11月）以外的时段（UTC）'
  )
  // 核心回归：调试式字段名不能再次出现。
  for (const source of [discount, peak]) {
    const rendered = formatBillingCondition(source, t, 'zh') ?? ''
    expect(rendered).not.toContain('本月:')
    expect(rendered).not.toContain('天:')
  }
})
