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
import zh from '@/i18n/locales/zh.json'
import zhTW from '@/i18n/locales/zh-TW.json'

/**
 * 根因守卫（2026-12-06）：语言包只允许一个 `translation` 命名空间。
 *
 * 6 个定价文案曾被写在 JSON 根层。i18next 只注册 `bundle.translation`（见
 * i18n/config.ts），所以这些 key 在全部 7 种语言里回落显示英文原文——用户
 * 截图中的 "Upstream expression only..." / "Official reference is stale" 即
 * 由此产生。`check-i18n-keys.mjs` 只校验 translation 内的覆盖，抓不到错位 key，
 * 因此这里显式锁死根层形状，防止同类回归。
 */
const bundles = { en, zh, 'zh-TW': zhTW, fr, ru, ja, vi }

describe('locale bundle namespace shape', () => {
  it('every locale has only the translation namespace at the root', () => {
    for (const [code, bundle] of Object.entries(bundles)) {
      expect(Object.keys(bundle), `${code} root keys`).toEqual(['translation'])
    }
  })

  it('the previously misplaced pricing copy lives inside translation', () => {
    const keys = [
      'Executable expression',
      'Expression is not executable',
      'No official reference from any source',
      'Official reference is stale',
      'Official source awaiting verification',
      'Upstream expression only, no verified official source',
    ]
    for (const [code, bundle] of Object.entries(bundles)) {
      for (const key of keys) {
        expect(
          Object.hasOwn(bundle.translation, key),
          `${code} must translate ${JSON.stringify(key)} inside translation`
        ).toBe(true)
      }
    }
  })
})
