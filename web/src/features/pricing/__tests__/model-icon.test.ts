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

import {
  pricingModelIconKey,
  pricingModelIconWithFallback,
} from '../lib/model-helpers'

describe('pricingModelIconKey', () => {
  it('uses the transparent OpenAI glyph for bare and color/avatar keys', () => {
    expect(pricingModelIconKey('OpenAI')).toBe('OpenAI.Mono')
    expect(pricingModelIconKey('OpenAI.Avatar')).toBe('OpenAI.Mono')
    expect(pricingModelIconKey('OpenAI.Color')).toBe('OpenAI.Mono')
  })

  it('uses the transparent OpenAI glyph for chained and mixed-case keys', () => {
    expect(pricingModelIconKey(`OpenAI.Avatar.type={'platform'}`)).toBe(
      'OpenAI.Mono'
    )
    expect(pricingModelIconKey(' openai.avatar ')).toBe('OpenAI.Mono')
  })

  it('keeps other product logos in their brand-color variant', () => {
    expect(pricingModelIconKey('Claude')).toBe('Claude.Color')
    expect(pricingModelIconKey('Qwen')).toBe('Qwen.Color')
  })

  it('renders Kimi models with the theme-adaptive glyph so the logo is visible in both themes', () => {
    // Kimi.Color's body is white on transparent (dark-background asset): on a
    // white card only a blue dot remains. Kimi.Avatar is legible but its black
    // disc melts into dark surfaces. Moonshot.Avatar is the vendor company
    // logo, which model cards must never show. All normalize to KimiAdaptive.
    expect(pricingModelIconKey('Kimi')).toBe('KimiAdaptive')
    expect(pricingModelIconKey('Kimi.Color')).toBe('KimiAdaptive')
    expect(pricingModelIconKey('Moonshot.Avatar')).toBe('KimiAdaptive')
  })

  it('normalizes Z.AI company logos to the ChatGLM product logo', () => {
    expect(pricingModelIconKey('ZAI.Avatar', 'glm-5.3')).toBe('ChatGLM.Color')
    expect(pricingModelIconKey('ZAI.Avatar', 'glm-5.1')).toBe('ChatGLM.Color')
    expect(pricingModelIconKey('ZAI.Avatar', 'glm-5.2')).toBe('ChatGLM.Color')
  })

  it('forces the GLM product logo by model name even for a wrong-brand icon', () => {
    // cmaas-glm-5.3 is stored with Hunyuan.Color; the card must show glm.svg.
    expect(pricingModelIconKey('Hunyuan.Color', 'cmaas-glm-5.3')).toBe(
      'ChatGLM.Color'
    )
  })

  it('keeps an empty icon empty so the card renders its initial', () => {
    expect(pricingModelIconKey('')).toBe('')
    expect(pricingModelIconKey(undefined)).toBe('')
  })
})

// ---------------------------------------------------------------------------
// 供应商兜底（2026-12-01 用户裁决）：Alibaba 无 icon 的模型用 Qwen.Color，
// 不再退化成首字母。按「输入空间矩阵」枚举，禁止只测单一 happy path。
// ---------------------------------------------------------------------------
type IconFallbackCase = {
  name: string
  icon: string | undefined | null
  vendor: string | undefined | null
  expected: string
}

const ICON_FALLBACK_CASES: IconFallbackCase[] = [
  // 来源形态：逐字段空值
  {
    name: 'icon 为 undefined',
    icon: undefined,
    vendor: 'Alibaba',
    expected: 'Qwen.Color',
  },
  {
    name: 'icon 为 null',
    icon: null,
    vendor: 'Alibaba',
    expected: 'Qwen.Color',
  },
  { name: 'icon 为空串', icon: '', vendor: 'Alibaba', expected: 'Qwen.Color' },
  {
    name: 'icon 为纯空格',
    icon: '   ',
    vendor: 'Alibaba',
    expected: 'Qwen.Color',
  },
  {
    name: 'icon 为 tab/换行',
    icon: '\t\n ',
    vendor: 'Alibaba',
    expected: 'Qwen.Color',
  },
  // 值形态：已有 icon 一律原样保留（含前后空格也保留原串，不改运营数据）
  {
    name: '已有 Qwen.Color 原样保留',
    icon: 'Qwen.Color',
    vendor: 'Alibaba',
    expected: 'Qwen.Color',
  },
  {
    name: '已有 Wan.Color 不被 Qwen 覆盖',
    icon: 'Wan.Color',
    vendor: 'Alibaba',
    expected: 'Wan.Color',
  },
  {
    name: '已有带空格的 icon 原样返回',
    icon: '  Claude.Color  ',
    vendor: 'Alibaba',
    expected: '  Claude.Color  ',
  },
  // 字段联动：供应商别名归一化（canonicalVendorName）
  {
    name: 'vendor=Alibaba 真实名',
    icon: '',
    vendor: 'Alibaba',
    expected: 'Qwen.Color',
  },
  {
    name: 'vendor=qwen 别名',
    icon: '',
    vendor: 'qwen',
    expected: 'Qwen.Color',
  },
  {
    name: 'vendor=aliyun 别名',
    icon: '',
    vendor: 'aliyun',
    expected: 'Qwen.Color',
  },
  {
    name: 'vendor=QwenDomainModel 别名',
    icon: '',
    vendor: 'QwenDomainModel',
    expected: 'Qwen.Color',
  },
  // canonicalVendorName 的别名表只收拼音/英文，中文显示名不在其内（既有契约）；
  // 真实数据 vendor.name 恒为 "Alibaba"，故中文名保持不兜底而不是扩表影响其它功能。
  {
    name: 'vendor=中文显示名不在别名表',
    icon: '',
    vendor: '通义千问',
    expected: '',
  },
  {
    name: 'vendor 带空格/大小写',
    icon: '',
    vendor: '  ALIBABA ',
    expected: 'Qwen.Color',
  },
  // 非 Alibaba 不兜底，保持首字母路径
  {
    name: '非 Alibaba 空 icon 保持空',
    icon: '',
    vendor: 'Anthropic',
    expected: '',
  },
  { name: 'OpenAI 空 icon 保持空', icon: '', vendor: 'OpenAI', expected: '' },
  { name: 'vendor 缺失保持空', icon: '', vendor: undefined, expected: '' },
  { name: 'vendor 为空串保持空', icon: '', vendor: '', expected: '' },
  // 非 Alibaba 已有 icon 不受影响
  {
    name: '非 Alibaba 已有 icon 原样',
    icon: 'Claude.Color',
    vendor: 'Anthropic',
    expected: 'Claude.Color',
  },
]

describe('pricingModelIconWithFallback', () => {
  it.each(ICON_FALLBACK_CASES)('$name', ({ icon, vendor, expected }) => {
    expect(pricingModelIconWithFallback(icon, vendor)).toBe(expected)
  })

  it('兜底结果能被 pricingModelIconKey 解析为彩色品牌图标', () => {
    // 端到端：数据层兜底 → 卡片图标解析链路，确认不会停在首字母 fallback
    const fallback = pricingModelIconWithFallback(null, 'Alibaba')
    expect(pricingModelIconKey(fallback)).toBe('Qwen.Color')
  })
})
