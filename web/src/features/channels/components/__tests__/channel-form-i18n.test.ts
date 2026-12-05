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
})
