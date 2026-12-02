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

/**
 * 回归锁：定价页 78 个 Alibaba 无 icon 模型曾退化成首字母占位（2026-12-01 FAIL）。
 * 用真实模型名验证：数据层兜底后必须解析为 Qwen.Color，且已有 icon 不被覆盖。
 */
const ALIBABA_NO_ICON_MODELS = [
  'sambert-cally-v1',
  'sambert-zhishu-v1',
  'cosyvoice-v3-flash',
  'fun-asr',
  'fun-asr-realtime',
  'gte-rerank-v2',
  'text-embedding-v4',
  'text-embedding-v3',
  'multimodal-embedding-v1',
  'gui-plus',
  'z-image-turbo',
  'decision-model',
]

describe('Alibaba 无 icon 模型的定价卡片 Logo 兜底', () => {
  it.each(ALIBABA_NO_ICON_MODELS)('%s 从首字母兜底为 Qwen.Color', (name) => {
    // usePricingData 数据层：icon 为 null（API 真实值）→ Qwen.Color
    const icon = pricingModelIconWithFallback(null, 'Alibaba')
    expect(icon).toBe('Qwen.Color')
    // 卡片解析链路：Qwen.Color → 彩色品牌图标键，不再是首字母
    expect(pricingModelIconKey(icon, name)).toBe('Qwen.Color')
  })

  it('已有产品 logo 的同厂模型不被兜底覆盖', () => {
    // 真实 API 中 wanx2.1-vace-plus=Wan.Color、qwen4-max=Qwen.Color
    expect(pricingModelIconWithFallback('Wan.Color', 'Alibaba')).toBe(
      'Wan.Color'
    )
    expect(pricingModelIconWithFallback('Qwen.Color', 'Alibaba')).toBe(
      'Qwen.Color'
    )
  })

  it('非 Alibaba 无 icon 模型仍走首字母路径（不影响其它供应商）', () => {
    expect(pricingModelIconWithFallback(null, 'Anthropic')).toBe('')
    expect(pricingModelIconWithFallback(null, 'OpenAI')).toBe('')
  })
})
