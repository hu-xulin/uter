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

  it('billing-source and mirror copy lives only inside translation', () => {
    // 2026-12-10：Bailian V2 / Uter-Router mirror 的 39 条文案曾被同时写到
    // 6 个非英语包的根层与 translation。i18next 只注册 translation，根层是
    // 旧译文死数据；sync-i18n 的键形状并集又会让根层副本在任意包中复活。
    // 这里同时锁死「7 种语言根层无副本」与「translation 内 7 种语言齐全」。
    const scopedKeys = Object.keys(en.translation).filter(
      (key) =>
        key.startsWith('Bailian V2:') || key.startsWith('Uter-Router mirror')
    )
    expect(scopedKeys.length).toBeGreaterThan(0)
    for (const [code, bundle] of Object.entries(bundles)) {
      for (const key of scopedKeys) {
        expect(
          Object.hasOwn(bundle, key),
          `${code} must not keep ${JSON.stringify(key)} at the bundle root`
        ).toBe(false)
        expect(
          Object.hasOwn(bundle.translation, key),
          `${code} must translate ${JSON.stringify(key)} inside translation`
        ).toBe(true)
      }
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

  it('brands channel type 64 as Uter-API in all seven locales', () => {
    // The channel type 64 card, its default channel name and every toast that
    // mentions the gateway use the "Uter-API" spelling (matching "Uter-Router").
    // The old "Uter.api" / "Uter Subscription" source keys must be gone so a
    // stale t() call fails loudly instead of silently showing a retired brand.
    const oldKeys = Object.keys(en.translation).filter(
      (key) => key.includes('Uter.api') || key === 'Uter Subscription'
    )
    expect(oldKeys, 'no retired Uter source key may remain').toEqual([])

    const brandedKeys = [
      'Uter-API',
      'Uter-API channel created',
      'Uter-API channel created, but pricing sync failed',
      'Failed to create the Uter-API channel',
      'Unable to load Uter-API billing groups',
      'Uter-API gateway: pick one group per channel and paste its key',
    ]
    for (const [code, bundle] of Object.entries(bundles)) {
      for (const key of brandedKeys) {
        expect(
          Object.hasOwn(bundle.translation, key),
          `${code} must translate ${JSON.stringify(key)} inside translation`
        ).toBe(true)
      }
    }
  })
})
