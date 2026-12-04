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

import { getBillingMetering } from '../lib/billing-mode'
import type { PricingModel } from '../types'

/**
 * 方案 B：徽标只表达计量口径（按量 / 按次 / 按张 / 按秒），「分时计费」
 * 降级为独立子标签。判定必须收敛到单一纯函数，供徽标与价格行共用，
 * 避免两套逻辑漂移出「按次计费 $x / 秒」这类自相矛盾的组合。
 */
function makeModel(overrides: Partial<PricingModel>): PricingModel {
  return {
    id: 1,
    model_name: 'test-model',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 1,
    model_price: 0,
    enable_groups: ['default'],
    ...overrides,
  } as unknown as PricingModel
}

const tokenDimensionSchema = {
  resolution: { enum: ['480p', '720p'] },
  tokens: { type: 'number' as const, unit: 'token' as const },
}

describe('计量口径判定（方案 B）', () => {
  it('普通 token 模型 → token，无分时子标签', () => {
    const model = makeModel({ model_name: 'glm-5.3', model_ratio: 0.6 })
    expect(getBillingMetering(model)).toEqual({
      kind: 'token',
      isTimePricing: false,
    })
  })

  it('带 token 维度 schema 的视频模型 → token（声明式 schema 不参与计量）', () => {
    const model = makeModel({
      model_name: 'doubao-seedance-2-5-260628',
      model_ratio: 4.9875,
      billing_usage_schema: tokenDimensionSchema,
    })
    expect(getBillingMetering(model).kind).toBe('token')
  })

  it('quota_type=1 固定价模型 → request', () => {
    const model = makeModel({
      model_name: 'gemini-3.1-flash-image-preview',
      quota_type: 1,
      model_ratio: 0,
      model_price: 0.0755,
    })
    expect(getBillingMetering(model)).toEqual({
      kind: 'request',
      isTimePricing: false,
    })
  })

  it('按张计费模型（count schema）→ image', () => {
    const model = makeModel({
      model_name: 'wan2.7-image',
      model_ratio: 0,
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("1k", u("image_count") * 0.02)',
      billing_usage_schema: {
        image_count: { type: 'number', unit: 'count' },
      },
    })
    expect(getBillingMetering(model)).toEqual({
      kind: 'image',
      isTimePricing: false,
    })
  })

  it('按秒计费视频模型（second schema）→ videoSecond', () => {
    const model = makeModel({
      model_name: 'wan3.0-video-prime',
      model_ratio: 0,
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("720p", u("seconds") * 0.08)',
      billing_usage_schema: {
        seconds: { type: 'number', unit: 'second' },
        resolution: { enum: ['720P'] },
      },
    })
    expect(getBillingMetering(model)).toEqual({
      kind: 'videoSecond',
      isTimePricing: false,
    })
  })

  it('按秒渠道价视频模型（无 schema）→ videoSecond', () => {
    const model = makeModel({
      model_name: 'wan2.2-s2v',
      quota_type: 2,
      model_ratio: 0,
      channel_internal_per_second_usd: 0.05997,
    })
    expect(getBillingMetering(model).kind).toBe('videoSecond')
  })

  it('按秒 ASR 模型 → audioSecond，不误判为视频', () => {
    const model = makeModel({
      model_name: 'qwen-audio-3.0-asr-flash',
      quota_type: 2,
      model_ratio: 0,
      channel_internal_per_second_usd: 0.000026,
    })
    expect(getBillingMetering(model)).toEqual({
      kind: 'audioSecond',
      isTimePricing: false,
    })
  })

  it('按秒 realtime category 模型 → audioSecond', () => {
    const model = makeModel({
      model_name: 'fun-asr-realtime',
      quota_type: 2,
      model_ratio: 0,
      category: 'realtime',
      channel_internal_per_second_usd: 0.00001,
    })
    expect(getBillingMetering(model).kind).toBe('audioSecond')
  })

  it('token 分时表达式 → token 计量 + 分时标记（同层级）', () => {
    const model = makeModel({
      model_name: 'deepseek-v4.x',
      model_ratio: 0,
      billing_mode: 'tiered_expr',
      billing_expr:
        'hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? tier("peak", p * 3) : tier("off_peak", p * 1.5)',
    })
    expect(getBillingMetering(model)).toEqual({
      kind: 'token',
      isTimePricing: true,
    })
  })

  it(' wanx-v1 表达式按张计价（无 schema，靠表达式推断）→ image', () => {
    const model = makeModel({
      model_name: 'wanx-v1',
      model_ratio: 0,
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("1k", u("image_count") * 0.02)',
    })
    expect(getBillingMetering(model).kind).toBe('image')
  })

  it('按秒渠道价优先于表达式档位，不与分时子标签叠加', () => {
    const model = makeModel({
      model_name: 'wan2.2-s2v-detect',
      model_ratio: 0,
      channel_internal_per_second_usd: 0.05,
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("peak", u("seconds") * 0.08)',
      billing_usage_schema: {
        seconds: { type: 'number', unit: 'second' },
      },
    })
    expect(getBillingMetering(model)).toEqual({
      kind: 'videoSecond',
      isTimePricing: false,
    })
  })
})
