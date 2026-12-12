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

import {
  CHANNEL_TYPE_UTER_BAILIAN,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_NEW_API,
  CHANNEL_TYPES,
} from '../../constants'

const PACKS: Record<string, { translation: Record<string, string> }> = {
  en,
  zh,
  'zh-TW': zhTW,
  fr,
  ru,
  ja,
  vi,
}

/**
 * 渠道命名契约（第 1、2 点）：
 * - 英文（en 及非中文语言）统一 Uter-XXX；
 * - 中文简体统一「优特-XXX」，繁体统一「優特-XXX」；
 * - 旧名「优特-精选 / 优特-百炼」不得再出现在任何语言包的值里。
 *
 * 这些键同时驱动「创建渠道」供应商卡片与「自定义」里的渠道类型列表，
 * 因此一处回退会让两个入口重新出现旧名。
 */
const TYPE_CASES = [
  {
    type: CHANNEL_TYPE_NEW_API,
    key: 'Uter-API',
    zh: '优特-API',
    tw: '優特-API',
  },
  {
    type: CHANNEL_TYPE_UTER_ROUTE,
    key: 'Uter-Router',
    zh: '优特-Router',
    tw: '優特-Router',
  },
  {
    type: CHANNEL_TYPE_UTER_CLAUDE,
    key: 'Uter-Claude',
    zh: '优特-Claude',
    tw: '優特-Claude',
  },
  {
    type: CHANNEL_TYPE_UTER_GPT,
    key: 'Uter-GPT',
    zh: '优特-GPT',
    tw: '優特-GPT',
  },
  {
    type: CHANNEL_TYPE_UTER_BAILIAN,
    key: 'Uter-Bailian',
    zh: '优特-Bailian',
    tw: '優特-Bailian',
  },
] as const

describe('Uter 渠道类型命名契约', () => {
  it.each(TYPE_CASES)('类型 $type 的英文名是 $key', ({ type, key }) => {
    expect(CHANNEL_TYPES[type as keyof typeof CHANNEL_TYPES]).toBe(key)
  })

  it.each(TYPE_CASES)('类型 $key 的中文名是 $zh', ({ key, zh: value }) => {
    expect(PACKS.zh.translation[key]).toBe(value)
  })

  it.each(TYPE_CASES)('类型 $key 的繁体名是 $tw', ({ key, tw: value }) => {
    expect(PACKS['zh-TW'].translation[key]).toBe(value)
  })

  it.each(TYPE_CASES)(
    '类型 $key 在英文与其余语言保持 Uter- 前缀',
    ({ key }) => {
      for (const locale of ['en', 'fr', 'ru', 'ja', 'vi']) {
        expect(PACKS[locale].translation[key]).toBe(key)
      }
    }
  )
})

describe('渠道卡片与凭据分组命名契约', () => {
  // 「创建渠道」卡片使用 'Uter-Router'，系统设置与凭据提示使用 'Uter Select'。
  it('Uter-Router / Uter Select 中文显示为 优特-Router', () => {
    expect(PACKS.zh.translation['Uter-Router']).toBe('优特-Router')
    expect(PACKS.zh.translation['Uter Select']).toBe('优特-Router')
    expect(PACKS['zh-TW'].translation['Uter-Router']).toBe('優特-Router')
    expect(PACKS['zh-TW'].translation['Uter Select']).toBe('優特-Router')
  })

  it('Uter Bailian 中文显示为 优特-Bailian，英文为 Uter-Bailian', () => {
    expect(PACKS.zh.translation['Uter Bailian']).toBe('优特-Bailian')
    expect(PACKS['zh-TW'].translation['Uter Bailian']).toBe('優特-Bailian')
    for (const locale of ['en', 'fr', 'ru', 'ja', 'vi']) {
      expect(PACKS[locale].translation['Uter Bailian']).toBe('Uter-Bailian')
    }
  })

  it('Uter-Router / Uter Select 在非中文语言统一为 Uter-Router', () => {
    for (const locale of ['en', 'fr', 'ru', 'ja', 'vi']) {
      expect(PACKS[locale].translation['Uter-Router']).toBe('Uter-Router')
      expect(PACKS[locale].translation['Uter Select']).toBe('Uter-Router')
    }
  })
})

describe('旧渠道名不得回流', () => {
  it.each(Object.keys(PACKS))('%s 语言包不再包含旧名', (locale) => {
    const legacy = ['优特-精选', '优特-百炼', '優特-精選', '優特-百鍊']
    const offenders = Object.entries(PACKS[locale].translation).filter(
      ([, value]) =>
        typeof value === 'string' && legacy.some((name) => value.includes(name))
    )
    expect(offenders).toEqual([])
  })

  // 回归：英文源 key 曾残留旧名 "Uter Route"（翻译值却已改为 Uter-Router），
  // 导致 key 与英文原文不一致。中文用"优特-Router"、英文用"Uter-Router"，
  // 任何语言包都不得再出现含 "Uter Route" 的 key。
  it.each(Object.keys(PACKS))(
    '%s 语言包不含旧英文源 key Uter Route',
    (locale) => {
      const offenders = Object.keys(PACKS[locale].translation).filter((key) =>
        key.includes('Uter Route')
      )
      expect(offenders).toEqual([])
    }
  )
})
