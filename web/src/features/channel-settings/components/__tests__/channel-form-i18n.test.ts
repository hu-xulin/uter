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
import { STATIC_I18N_KEYS } from '@/i18n/static-keys'

// JSON 导入带字面量类型，断言为可索引字典以便按键动态取值。
const asDict = (value: object): Record<string, string> =>
  value as Record<string, string>

const LOCALES: Record<string, Record<string, string>> = {
  en: asDict(en.translation),
  zh: asDict(zh.translation),
  'zh-TW': asDict(zhTW.translation),
  fr: asDict(fr.translation),
  ru: asDict(ru.translation),
  ja: asDict(ja.translation),
  vi: asDict(vi.translation),
}

// 渠道测试弹窗的端点类型下拉选项：以 t(option.label) 动态渲染，
// 必须登记在 static-keys 才被门禁覆盖，且 7 语言包都要有键。
const ENDPOINT_OPTION_KEYS = [
  'OpenAI (/v1/chat/completions)',
  'OpenAI Responses (/v1/responses)',
  'OpenAI Response Compaction (/v1/responses/compact)',
  'Anthropic (/v1/messages)',
  'Gemini (/v1beta/models/{model}:generateContent)',
  'Jina Rerank (/v1/rerank)',
  'Image Generation (/v1/images/generations)',
  'Embeddings (/v1/embeddings)',
]

// 创建/编辑渠道向导里新增的静态文案，中文界面必须有真实译文，
// 不得停留在英文原文（i18next 缺键会回落显示 key）。
const CHANNEL_WIZARD_KEYS = [
  'A saved channel is required to apply pricing. The rule you configure here is saved together with the channel.',
  'Pricing rule staged; it is applied when you save the channel',
  'Cadence staged; it is saved when you save the channel',
  'Save the channel before running an update',
  'Stage cadence',
  'The cadence is saved with the channel. Run an update after saving.',
  'Console credentials staged; they are saved with the channel',
  'Failed to fetch prices',
  'Failed to sync prices; the draft channel was kept for retry',
  'Automatic setup on create',
  'Model catalogue, upstream prices, price reconciliation and billing rules are fetched, applied and verified when you press Create Channel. Nothing is written before that.',
  'Fill the connection step and select models to preview official and channel prices. Nothing is saved until you create the channel.',
  'Official and channel prices fetched live from the upstream catalogue. Nothing is written until you create the channel.',
  'Pricing is saved with the channel',
  'Configure the rule now. It is written together with the channel when you press Create and applied to the prices synced at creation. No channel row is created before that.',
]

// 批量定价面板「基准价格类型」下拉：组件用 t(枚举名) 动态渲染。
// 这里必须是语言包登记的枚举键，不能写英文句子——英文句子只有
// "Official price" 恰好在别处登记过，其余会在中文界面 fallback 成英文。
const SALE_PRICE_BASE_KIND_KEYS = [
  'UNSPECIFIED',
  'OFFICIAL_PRICE',
  'UPSTREAM_QUOTE',
  'CHANNEL_ORIGINAL_PRICE',
  'PURCHASE_COST',
  'MANUAL_BASE_PRICE',
]

const SALE_PRICE_BASE_KIND_ENGLISH_SENTENCES = [
  'Unspecified - choose a base',
  'Upstream quote',
  'Purchase cost',
  'Manual base price',
]

// 两字段分工文案：字段1 选择实际计算来源，字段2 是 fail-closed 安全确认。
const PRICE_ROLE_HINT_KEYS = [
  'Price basis role hint',
  'Base price kind role hint',
]

// 批量定价面板的四段说明文案必须与下拉选项共用六价标准叫法，
// 不得出现「官方价格 / 渠道价格 / 当前渠道价格 / 渠道价 / 官价」等非标准称呼。
const BATCH_PRICING_HINT_KEYS = [
  'Price basis hint',
  'Price basis role hint',
  'Base price kind role hint',
  'Pricing rule hint',
]

const SIX_PRICE_STANDARD_ZH = [
  '官网官方价',
  '优特官方价',
  '渠道原始价',
  '渠道销售价',
  '优特采购价',
  '优特销售价',
]

const NON_STANDARD_ZH_PRICE_TERMS = [
  '官方价格',
  '渠道价格',
  '当前渠道价格',
  '上游报价',
  '渠道价',
  '官价',
]

const NON_STANDARD_EN_PRICE_TERMS = [
  'Official price uses the vendor catalog',
  'current channel price',
  'channel price from this channel',
  'official price on top of the channel price',
]

// 定价面板中 fr/vi 曾整句回落后文：label、筛选器与规则说明必须真实翻译。
const PANEL_FR_VI_TRANSLATED_KEYS = [
  'Price basis',
  'Base price kind',
  'All models',
  'Provider',
  'A JSON array of range_name/time_band overrides. A rule matching both conditions beats a single-condition rule, which beats an empty-condition global rule. Same-level conflicts block the preview; rule array order never changes the result.',
  'Tier dimension_values override the tier value and never inherit batch dimension values. discount_plus is not allowed as a tier override. Invalid JSON or duplicate selectors block the preview.',
]

describe('创建/编辑渠道选项的多语言契约', () => {
  it.each(ENDPOINT_OPTION_KEYS)(
    '端点下拉选项 %s 在 7 份语言包中都存在',
    (key) => {
      for (const [locale, dict] of Object.entries(LOCALES)) {
        expect(dict, `${locale} 缺少端点选项「${key}」`).toHaveProperty(key)
      }
    }
  )

  it.each(ENDPOINT_OPTION_KEYS)(
    '动态端点选项 %s 已登记到 static-keys 以纳入门禁',
    (key) => {
      expect(STATIC_I18N_KEYS).toContain(key)
    }
  )

  it.each(CHANNEL_WIZARD_KEYS)(
    '渠道向导文案 %s 在中文界面有真实译文',
    (key) => {
      expect(LOCALES.zh[key]).toBeTruthy()
      expect(LOCALES.zh[key]).not.toBe(key)
    }
  )

  it.each(CHANNEL_WIZARD_KEYS)(
    '渠道向导文案 %s 在 7 份语言包中都存在',
    (key) => {
      for (const [locale, dict] of Object.entries(LOCALES)) {
        expect(dict, `${locale} 缺少渠道文案「${key}」`).toHaveProperty(key)
      }
    }
  )

  it.each(SALE_PRICE_BASE_KIND_KEYS)(
    '基准价格类型选项 %s 在 7 份语言包中都存在且有值',
    (key) => {
      for (const [locale, dict] of Object.entries(LOCALES)) {
        expect(dict, `${locale} 缺少基准类型「${key}」`).toHaveProperty(key)
        expect(dict[key], `${locale} 的「${key}」为空`).toBeTruthy()
      }
    }
  )

  it.each(SALE_PRICE_BASE_KIND_KEYS)(
    '基准价格类型选项 %s 在简繁中文界面有真实译文',
    (key) => {
      expect(LOCALES.zh[key], `zh 的「${key}」未翻译`).toMatch(/[一-龥]/)
      expect(LOCALES['zh-TW'][key], `zh-TW 的「${key}」未翻译`).toMatch(
        /[一-龥]/
      )
    }
  )

  it.each(SALE_PRICE_BASE_KIND_KEYS)(
    '基准价格类型选项 %s 在 fr/ja/ru/vi 不是英文回落',
    (key) => {
      for (const locale of ['fr', 'ja', 'ru', 'vi']) {
        expect(
          LOCALES[locale][key],
          `${locale} 的「${key}」仍是英文原文`
        ).not.toBe(LOCALES.en[key])
      }
    }
  )

  it.each(SALE_PRICE_BASE_KIND_ENGLISH_SENTENCES)(
    '英文句子 %s 不得作为基准类型键（防止组件回退到动态英文 key）',
    (key) => {
      expect(LOCALES.zh).not.toHaveProperty(key)
    }
  )

  it.each(PRICE_ROLE_HINT_KEYS)(
    '价格字段分工文案 %s 在 7 份语言包中都存在且有值',
    (key) => {
      for (const [locale, dict] of Object.entries(LOCALES)) {
        expect(dict, `${locale} 缺少分工文案「${key}」`).toHaveProperty(key)
        expect(dict[key], `${locale} 的「${key}」为空`).toBeTruthy()
      }
    }
  )

  it.each(PRICE_ROLE_HINT_KEYS)(
    '价格字段分工文案 %s 在 fr/ja/ru/vi 不是英文回落',
    (key) => {
      for (const locale of ['fr', 'ja', 'ru', 'vi']) {
        expect(
          LOCALES[locale][key],
          `${locale} 的「${key}」仍是英文原文`
        ).not.toBe(LOCALES.en[key])
      }
    }
  )

  it.each(PANEL_FR_VI_TRANSLATED_KEYS)(
    '定价面板文案 %s 在 fr/vi 不是英文回落',
    (key) => {
      for (const locale of ['fr', 'vi']) {
        expect(
          LOCALES[locale][key],
          `${locale} 的「${key}」仍是英文原文`
        ).not.toBe(LOCALES.en[key])
        expect(LOCALES[locale][key], `${locale} 的「${key}」为空`).toBeTruthy()
      }
    }
  )

  it.each(BATCH_PRICING_HINT_KEYS)(
    '批量定价说明文案 %s 不残留非标准价格称呼',
    (key) => {
      for (const locale of ['zh', 'zh-TW']) {
        for (const term of NON_STANDARD_ZH_PRICE_TERMS) {
          expect(
            LOCALES[locale][key],
            `${locale} 的「${key}」仍含非标准称呼「${term}」`
          ).not.toContain(term)
        }
      }
      for (const term of NON_STANDARD_EN_PRICE_TERMS) {
        expect(
          LOCALES.en[key],
          `en 的「${key}」仍含非标准称呼「${term}」`
        ).not.toContain(term)
      }
    }
  )

  it('批量定价价格基准说明完整覆盖六价标准名称', () => {
    const combined =
      LOCALES.zh['Price basis hint'] + LOCALES.zh['Price basis role hint']
    for (const term of SIX_PRICE_STANDARD_ZH) {
      expect(combined, `中文价格基准说明缺少标准名称「${term}」`).toContain(
        term
      )
    }
  })

  it('折扣加点说明按渠道销售价与官网官方价表述，基准类型说明指向优特销售价', () => {
    expect(LOCALES.zh['Pricing rule hint']).toContain(
      '折扣加点在渠道销售价上再加官网官方价的百分点'
    )
    expect(LOCALES.zh['Base price kind role hint']).toContain(
      '本次优特销售价依据的价格类型'
    )
    expect(LOCALES.en['Pricing rule hint']).toContain(
      'vendor official price on top of the channel sale price'
    )
  })

  it.each(BATCH_PRICING_HINT_KEYS)(
    '批量定价说明文案 %s 在 7 份语言包都存在且非英文回落',
    (key) => {
      for (const [locale, dict] of Object.entries(LOCALES)) {
        expect(dict[key], `${locale} 缺少说明文案「${key}」`).toBeTruthy()
      }
      for (const locale of ['zh', 'zh-TW', 'fr', 'ru', 'ja', 'vi']) {
        expect(
          LOCALES[locale][key],
          `${locale} 的「${key}」仍是英文原文`
        ).not.toBe(LOCALES.en[key])
      }
    }
  )
})
