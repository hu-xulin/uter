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
import { describe, expect, it } from 'vitest'

import en from '@/i18n/locales/en.json'
import fr from '@/i18n/locales/fr.json'
import ja from '@/i18n/locales/ja.json'
import ru from '@/i18n/locales/ru.json'
import vi from '@/i18n/locales/vi.json'
import zhTW from '@/i18n/locales/zh-TW.json'
import zh from '@/i18n/locales/zh.json'

const BUNDLES: Record<string, Record<string, string>> = {
  en: en.translation,
  zh: zh.translation,
  'zh-TW': zhTW.translation,
  fr: fr.translation,
  ru: ru.translation,
  ja: ja.translation,
  vi: vi.translation,
}

// 这批文案曾整体错位：英文包里是简体中文、法语包里是日语、俄语包里是
// 越南语、日语包里是俄语、越南语包里是简体中文。用「强信号字符」判定
// 语言归属，不覆盖日语汉字/法语重音这类正常现象，避免误报。
const SHIFTED_KEYS = [
  'This usage guide is not available in your language. Showing English.',
  'No usage guide for this version.',
  'Could not load the usage guide',
  'View source file',
  'Could not show the usage guide. {{problem}}',
  '{{file}} line {{line}}: {{reason}}',
  'No changes are listed',
  'Links must use http, https or mailto, or be relative',
  'This content is not allowed here',
  'Images are not allowed',
  'HTML is not allowed',
  'Each entry must be one paragraph of text',
  'Each category needs one bulleted list below it',
  'Categories are out of order',
  'Unknown category heading',
  'The version heading is missing or names another version',
  'The # Changelog heading is missing',
  'The guide must start with a level-1 heading',
  'The list of translations is invalid',
  'The plugin, version or language in the metadata does not match',
  'The language in the metadata does not match the file',
  'changelogVersion must be 1',
  'The metadata at the top of the file is invalid',
  'The file is not UTF-8 text',
]

// 这批 key 本身是中文/日文/俄文/越南文，但七个语言包过去全把 key 原文
// 当成 value，导致英文等界面漏出外文。每个 key 的 value 必须按其所在
// 语言包归属，而不是回显 key。
const FOREIGN_KEY_KEYS = [
  '组织额度',
  '您的消耗由组织预算支付',
  '組織額度',
  '您的消耗由組織預算支付',
  '定价规则',
  '定價規則',
  '価格ルール',
  'Квота организации',
  'Правило ценообразования',
  'Hạn mức tổ chức',
  'Mức tiêu thụ của bạn được tính vào ngân sách của tổ chức',
]

const CYRILLIC = /[\u0400-\u04ff]/
const KANA = /[\u3040-\u30ff]/
const HAN = /[\u4e00-\u9fff]/
// 越南语特有字母（法语里不存在）：ă â đ ơ ư 及其大写
const VIETNAMESE_ONLY = /[ăâđơưĂÂĐƠƯ]/

function forbiddenScript(locale: string, value: string): string | null {
  if (locale !== 'ru' && CYRILLIC.test(value)) return 'cyrillic'
  if (locale !== 'ja' && KANA.test(value)) return 'kana'
  if (locale !== 'vi' && VIETNAMESE_ONLY.test(value)) return 'vietnamese'
  // 日语正常使用汉字，不把 ja 包的汉字判成中文错位
  if (
    locale !== 'zh' &&
    locale !== 'zh-TW' &&
    locale !== 'ja' &&
    HAN.test(value)
  ) {
    return 'han'
  }
  return null
}

describe('locale language guard for previously shifted copy', () => {
  it('puts each value in the locale that owns its language', () => {
    const bad: string[] = []
    for (const key of [...SHIFTED_KEYS, ...FOREIGN_KEY_KEYS]) {
      for (const [locale, bundle] of Object.entries(BUNDLES)) {
        const value = bundle[key]
        if (typeof value !== 'string') {
          bad.push(`${key} [${locale}] missing`)
          continue
        }
        const forbidden = forbiddenScript(locale, value)
        if (forbidden) bad.push(`${key} [${locale}] contains ${forbidden}`)
      }
    }
    expect(bad).toEqual([])
  })

  it('keeps English values as English source text', () => {
    const bad = SHIFTED_KEYS.filter((key) => BUNDLES.en[key] !== key)
    expect(bad).toEqual([])
  })

  it('does not echo foreign-language keys in English', () => {
    const bad = FOREIGN_KEY_KEYS.filter((key) => BUNDLES.en[key] === key)
    expect(bad).toEqual([])
  })
})
