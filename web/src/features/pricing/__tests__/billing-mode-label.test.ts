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

import { getBillingModeLabelKey } from '../lib/billing-mode'
import type { PricingModel } from '../types'

/**
 * 计费徽标必须与价格行的计量单位一致（2026-12-03 用户反馈）。
 *
 * doubao-seedance-* 携带 billing_usage_schema 只是为了说明分辨率、参考视频
 * 等用量维度，真正的计量字段是 unit=token 的 tokens，按 /1M Tokens 计价。
 * 过去 `hasTaskUsageSchema()` 仅判断 schema 非空，把这类模型以及带同类 schema
 * 的按次模型都标成「任务计费」，与价格行单位自相矛盾。本用例组锁定「声明式
 * schema 不参与计费判定」，同时确保真实任务／按次／动态模型不受影响。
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

describe('计费模式徽标与计量单位一致性', () => {
  it('doubao-seedance 的 token 计量 schema 应标为 Token-based 而非任务计费', () => {
    const model = makeModel({
      model_name: 'doubao-seedance-2-5-260628',
      model_ratio: 4.9875,
      billing_usage_schema: tokenDimensionSchema,
    })

    expect(getBillingModeLabelKey(model)).toBe('Token-based')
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

    expect(getBillingModeLabelKey(model)).toBe('Token-based')
  })

  it('schema 同时含 token 与 seconds 计量字段时仍标任务计费', () => {
    const model = makeModel({
      model_name: 'mixed-metered-model',
      billing_usage_schema: {
        tokens: { type: 'number', unit: 'token' },
        seconds: { type: 'number', unit: 'second' },
      },
    })

    expect(getBillingModeLabelKey(model)).toBe('Task billing')
  })

  it('带任务表达式的秒计费视频模型保持任务计费', () => {
    const model = makeModel({
      model_name: 'wan2.7-t2v',
      model_ratio: 0,
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("720p", u("seconds") * 0.08)',
      billing_usage_schema: {
        seconds: { type: 'number', unit: 'second' },
        resolution: { enum: ['720P', '1080P'] },
      },
    })

    expect(getBillingModeLabelKey(model)).toBe('Task billing')
  })

  it('按次计费模型即使带 token schema 也不标 Token-based', () => {
    const model = makeModel({
      model_name: 'per-request-model',
      quota_type: 1,
      model_ratio: 0,
      model_price: 0.05,
      billing_usage_schema: tokenDimensionSchema,
    })

    expect(getBillingModeLabelKey(model)).toBe('Per Request')
  })

  it('无 schema 的普通 token 模型保持 Token-based', () => {
    const model = makeModel({ model_name: 'glm-5.3', model_ratio: 0.6 })

    expect(getBillingModeLabelKey(model)).toBe('Token-based')
  })

  it('峰谷分时表达式的 token 模型在兼容层映射为 Dynamic Pricing', () => {
    const model = makeModel({
      model_name: 'time-priced-model',
      billing_mode: 'tiered_expr',
      // 分时与主计量同层级（取代主徽标文案），兼容层仍映射为旧 Dynamic Pricing 键。
      billing_expr:
        'hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? tier("peak", p * 3) : tier("off_peak", p * 1.5)',
    })

    expect(getBillingModeLabelKey(model)).toBe('Dynamic Pricing')
  })

  it('按秒计费的 ASR 模型应标任务计费而非按次计费', () => {
    const model = makeModel({
      model_name: 'qwen-audio-3.0-asr-flash',
      quota_type: 2,
      model_ratio: 0,
      channel_internal_per_second_usd: 0.000026,
    })

    expect(getBillingModeLabelKey(model)).toBe('Task billing')
  })

  it('按秒计费的视频模型应标任务计费', () => {
    const model = makeModel({
      model_name: 'wan2.2-s2v',
      quota_type: 2,
      model_ratio: 0,
      channel_internal_per_second_usd: 0.05997,
      billing_usage_schema: {
        resolution: { enum: ['480P', '720P'] },
        seconds: { type: 'number', unit: 'second' },
      },
    })

    expect(getBillingModeLabelKey(model)).toBe('Task billing')
  })
})
