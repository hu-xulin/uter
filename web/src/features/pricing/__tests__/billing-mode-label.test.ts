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

import { getCardBilling } from '../lib/card-billing-kind'
import type { PricingModel } from '../types'

/**
 * 计费种类必须与价格行的计量单位一致（2026-12-03 用户反馈）。
 *
 * doubao-seedance-* 携带 billing_usage_schema 只是为了说明分辨率、参考视频
 * 等用量维度，真正的计量字段是 unit=token 的 tokens，按 /1M Tokens 计价。
 * 过去 `hasTaskUsageSchema()` 仅判断 schema 非空，把这类模型以及带同类 schema
 * 的按次模型都标成「任务计费」，与价格行单位自相矛盾。本用例组锁定「声明式
 * schema 不参与计费判定」，同时确保真实任务／按次／动态模型不受影响。
 *
 * 2026-12-11 起本用例组断言对象从已下线的旧徽标兼容层（Token-based /
 * Task billing / Per Request）改为 12 种卡片计费种类——判定语义未变，
 * 只是断言口径与生产代码同步。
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
  resolution: { enum: ['480p', '720p', '1080p'] },
  tokens: { type: 'number' as const, unit: 'token' as const },
  video_input: { enum: ['none', 'video'] },
}

describe('计费种类与计量单位一致性', () => {
  it('doubao-seedance 的 token 计量 schema 应判为倍率按量而非任务计费', () => {
    const model = makeModel({
      model_name: 'doubao-seedance-2-5-260628',
      model_ratio: 4.9875,
      billing_usage_schema: tokenDimensionSchema,
    })

    expect(getCardBilling(model).kind).toBe('token_ratio')
  })

  it('同规则适用于其他带 token 维度 schema 的视频模型，而非单个模型特例', () => {
    const model = makeModel({
      model_name: 'video-model-with-token-schema',
      model_ratio: 2,
      billing_usage_schema: {
        tokens: { type: 'number', unit: 'token' },
        resolution: { enum: ['720p', '1080p'] },
      },
    })

    expect(getCardBilling(model).kind).toBe('token_ratio')
  })

  it('schema 同时含 token 与 seconds 计量字段时仍按真实表达式判定', () => {
    const model = makeModel({
      model_name: 'mixed-metered-model',
      category: 'video',
      billing_usage_schema: {
        tokens: { type: 'number', unit: 'token' },
        seconds: { type: 'number', unit: 'second' },
      },
    })

    // schema 只声明维度、不参与计费：无表达式时仍是纯倍率推导。
    expect(getCardBilling(model).kind).toBe('token_ratio')
  })

  it('带任务表达式的秒计费视频模型保持任务计费', () => {
    const model = makeModel({
      model_name: 'wan2.7-t2v',
      category: 'video',
      model_ratio: 0,
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("720p", u("seconds") * 0.08)',
      billing_usage_schema: {
        seconds: { type: 'number', unit: 'second' },
        resolution: { enum: ['720P', '1080P'] },
      },
    })

    expect(getCardBilling(model).kind).toBe('video_second')
  })

  it('按次计费模型即使带 token schema 也判为按次', () => {
    const model = makeModel({
      model_name: 'per-request-model',
      quota_type: 1,
      model_ratio: 0,
      model_price: 0.05,
      billing_usage_schema: tokenDimensionSchema,
    })

    expect(getCardBilling(model).kind).toBe('token_call')
  })

  it('无 schema 的普通 token 模型保持倍率按量', () => {
    const model = makeModel({ model_name: 'glm-5.3', model_ratio: 0.6 })

    expect(getCardBilling(model).kind).toBe('token_ratio')
  })

  it('峰谷分时表达式的 token 模型判为分时按量', () => {
    const model = makeModel({
      model_name: 'time-priced-model',
      billing_mode: 'tiered_expr',
      billing_expr:
        'hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? tier("peak", p * 3) : tier("off_peak", p * 1.5)',
    })

    expect(getCardBilling(model).kind).toBe('token_time_gated')
  })

  it('按秒计费的 ASR 模型应判音频按秒而非视频按秒', () => {
    const model = makeModel({
      model_name: 'qwen-audio-3.0-asr-flash',
      category: 'chat',
      quota_type: 2,
      model_ratio: 0,
      channel_internal_per_second_usd: 0.000026,
    })

    expect(getCardBilling(model).kind).toBe('audio_second')
  })

  it('按秒计费的视频模型应判视频按秒', () => {
    const model = makeModel({
      model_name: 'wan2.2-s2v',
      category: 'video',
      quota_type: 2,
      model_ratio: 0,
      channel_internal_per_second_usd: 0.05997,
      billing_usage_schema: {
        resolution: { enum: ['480P', '720P'] },
        seconds: { type: 'number', unit: 'second' },
      },
    })

    expect(getCardBilling(model).kind).toBe('video_second')
  })

  it('图像族按张计费模型判为图像按张', () => {
    const model = makeModel({
      model_name: 'qwen-image-3.0',
      category: 'image',
      model_ratio: 37.5,
      billing_usage_schema: {
        image_count: { type: 'number', unit: 'count' },
      },
    })

    expect(getCardBilling(model).kind).toBe('image_call')
  })
})
