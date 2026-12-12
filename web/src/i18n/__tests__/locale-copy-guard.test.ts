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
import { readdirSync, readFileSync } from 'node:fs'
import { join, relative } from 'node:path'

import { describe, expect, it } from 'vitest'

import en from '@/i18n/locales/en.json'
import fr from '@/i18n/locales/fr.json'
import ja from '@/i18n/locales/ja.json'
import ru from '@/i18n/locales/ru.json'
import vi from '@/i18n/locales/vi.json'
import zhTW from '@/i18n/locales/zh-TW.json'
import zh from '@/i18n/locales/zh.json'

const LOCALES: Record<string, Record<string, string>> = {
  en: en.translation,
  zh: zh.translation,
  'zh-TW': zhTW.translation,
  fr: fr.translation,
  ru: ru.translation,
  ja: ja.translation,
  vi: vi.translation,
}

// 这两个键的 key 因兼容既有 t() 调用而保留旧品牌，
// 但展示值必须已换成 Uter，否则所有语言界面都会漏出旧品牌。
const LEGACY_BRAND_KEYS = [
  'Warning: Base URL should not end with /v1. New API will handle it automatically. This may cause request failures.',
  'Custom API base URL. For official channels, New API has built-in addresses. Only fill this for third-party proxy sites or special endpoints. Do not add /v1 or trailing slash.',
]

const HTML_ENTITY_KEY =
  'Concatenate channel system prompt with user&apos;s prompt'

const SOURCE_ROOT = join(process.cwd(), 'src')

function sourceFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) {
      if (entry.name === '__tests__' || entry.name === 'locales') return []
      return sourceFiles(path)
    }
    if (!/\.(?:ts|tsx|js|jsx)$/.test(entry.name)) return []
    if (/\.(?:test|spec)\./.test(entry.name)) return []
    return [path]
  })
}

// `t(result.message || 'fallback')` 的动态回退键不会被静态 t('...') 扫描捕获。
// 一旦回退值没登记，非英文界面在服务端没有 message 时就会漏出英文。
function dynamicFallbackKeys(): Map<string, string[]> {
  const pattern = /\bt\([^()\n]*?\|\|\s*(['"])(.*?)\1/g
  const found = new Map<string, string[]>()
  for (const path of sourceFiles(SOURCE_ROOT)) {
    const source = readFileSync(path, 'utf8')
    for (const match of source.matchAll(pattern)) {
      const key = match[2]
      if (!key) continue
      const file = relative(SOURCE_ROOT, path)
      found.set(key, [...(found.get(key) ?? []), file])
    }
  }
  return found
}

describe('locale display copy guard', () => {
  it('does not show legacy New API brand in any locale value', () => {
    const bad: string[] = []
    for (const key of LEGACY_BRAND_KEYS) {
      for (const [language, bundle] of Object.entries(LOCALES)) {
        if (bundle[key]?.includes('New API')) bad.push(`${key} [${language}]`)
      }
    }
    expect(bad).toEqual([])
  })

  it('shows a real apostrophe instead of an HTML entity in English', () => {
    const value = LOCALES.en[HTML_ENTITY_KEY]
    expect(value).toBeDefined()
    expect(value).not.toContain('&apos;')
    expect(value).toContain("user's prompt")
  })

  it('registers every dynamic t() fallback key in all seven locales', () => {
    const missing: string[] = []
    for (const [key, files] of dynamicFallbackKeys()) {
      for (const [language, bundle] of Object.entries(LOCALES)) {
        if (!bundle[key]) missing.push(`${key} [${language}] (${files[0]})`)
      }
    }
    expect(missing).toEqual([])
  })
})
