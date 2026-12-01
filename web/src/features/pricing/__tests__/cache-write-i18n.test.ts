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

import en from '@/i18n/locales/en.json'
import fr from '@/i18n/locales/fr.json'
import ja from '@/i18n/locales/ja.json'
import ru from '@/i18n/locales/ru.json'
import vi from '@/i18n/locales/vi.json'
import zhTW from '@/i18n/locales/zh-TW.json'
import zh from '@/i18n/locales/zh.json'

import { BILLING_PRICING_VARS } from '../lib/billing-expr'

const bundles: Record<string, Record<string, string>> = {
  en: en.translation,
  zh: zh.translation,
  'zh-TW': zhTW.translation,
  fr: fr.translation,
  ru: ru.translation,
  ja: ja.translation,
  vi: vi.translation,
}

describe('定价页缓存写入标签', () => {
  test('cc12h 维度使用可翻译的 Cache Write (12h) 键', () => {
    const variable = BILLING_PRICING_VARS.find((entry) => entry.key === 'cc12h')
    expect(variable?.shortLabel).toBe('Cache Write (12h)')
  })

  test.each([
    ['en', 'Cache Write (12h)'],
    ['zh', '缓存写（12h）'],
    ['zh-TW', '快取寫 (12h)'],
    ['fr', 'Écriture cache (12h)'],
    ['ru', 'Запись кэша (12h)'],
    ['ja', 'キャッシュ書込 (12h)'],
    ['vi', 'Ghi cache (12h)'],
  ])('%s 语言存在 Cache Write (12h) 译文', (language, expected) => {
    expect(bundles[language]['Cache Write (12h)']).toBe(expected)
  })

  test('简中 30m 标签使用缓存写（30m）', () => {
    expect(bundles.zh['Cache Write (30m)']).toBe('缓存写（30m）')
  })
})
