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
import type { PricingModel } from '../types'
import { getCurrentTimePricingTiers } from './billing-expr'
import {
  isDynamicPricingModel,
  withInferredUsageSchema,
} from './dynamic-price'

/**
 * 计量口径（方案 B，2026-12-03 用户决策）。
 *
 * 徽标只表达「按什么单位计费」，不再承载业务分类：
 *   - token       → 按量收费（/ 1M Tokens）
 *   - request     → 按次收费（/ 1次）
 *   - image       → 按张收费（/ 1张 图片）
 *   - videoSecond → 按秒收费（/ 1秒 视频）
 *   - audioSecond → 按秒收费（/ 1秒 音频）
 *
 * 「分时计费」与计量口径同层级：仅当计费表达式能解析出按峰谷时段分档
 * （getCurrentTimePricingTiers 非空）时，徽标文案由计量口径改为「分时计费」，
 * 单位后缀仍按真实计量口径给出。任务档位（720P/1K 图片）不是时段分档，
 * 不触发该文案。
 *
 * 判定优先级（命中即返回，判据只来自真实计费数据）：
 *   1. channel_internal_per_second_usd > 0 → 按秒（音频/视频按 category 或模型名区分）
 *   2. quota_type=1 固定价 → 按次（schema 仅为产出维度声明，不参与计费）
 *   3. 参与计费的 schema 计量单位：second → 按秒；count/image → 按张
 *   4. quota_type=0 / 其他 → 按量（token）
 */
export type BillingMeteringKind =
  | 'token'
  | 'request'
  | 'image'
  | 'videoSecond'
  | 'audioSecond'

export type BillingMetering = {
  kind: BillingMeteringKind
  isTimePricing: boolean
}

const AUDIO_MODEL_PATTERN = /asr|audio|transcribe|speech|voice/i
const AUDIO_CATEGORIES = new Set(['realtime', 'chat'])

function isAudioPerSecondModel(model: PricingModel): boolean {
  return (
    AUDIO_CATEGORIES.has(model.category ?? '') ||
    AUDIO_MODEL_PATTERN.test(model.model_name ?? '')
  )
}

/**
 * 读取参与计费的 schema 计量单位。
 *
 * 「声明式 schema」只描述维度枚举（分辨率、参考视频）或 token 用量，
 * 不代表按该维度计费：doubao-seedance-* 的 tokens 字段 unit=token，
 * 实际按 /1M Tokens 计价，不能据此判成按张/按秒。
 */
function meteredUnits(model: PricingModel): Set<string> {
  const schema = withInferredUsageSchema(model).billing_usage_schema ?? {}
  return new Set(
    Object.values(schema)
      .filter(
        (field) =>
          field.type === 'number' &&
          field.unit !== undefined &&
          field.unit !== 'token'
      )
      .map((field) => field.unit as string)
  )
}

export function getBillingMetering(model: PricingModel): BillingMetering {
  // 1. 按秒渠道价优先：ASR/实时类按音频，其余按视频。
  if ((model.channel_internal_per_second_usd ?? 0) > 0) {
    return {
      kind: isAudioPerSecondModel(model) ? 'audioSecond' : 'videoSecond',
      isTimePricing: false,
    }
  }

  // 2. quota_type=1 固定价模型按次收费：wan2.7-image-pro 带 image_count
  //    schema，但 billing_mode=null 且 model_price=0.0648，schema 只描述
  //    本次请求产出几张图，真实计费是按次固定价（2026-12-03 用户反馈）。
  if (model.quota_type === 1) return { kind: 'request', isTimePricing: false }

  // 3. 参与计费的 schema 计量单位：second → 按秒视频；count/image → 按张。
  //    声明式 schema（仅 token 单位 / 枚举维度）不参与，已在 meteredUnits 过滤。
  const units = meteredUnits(model)
  if (units.has('second')) return { kind: 'videoSecond', isTimePricing: false }
  // credit / count / image 均为「按件」性质的独立计量，统一为 image 口径。
  if (units.has('count') || units.has('image') || units.has('credit')) {
    return { kind: 'image', isTimePricing: false }
  }

  // 4. 分时计费标记：表达式解析出峰谷时段分档，且非任务档位。
  const isTimePricing =
    isDynamicPricingModel(model) &&
    (getCurrentTimePricingTiers(model.billing_expr ?? '', new Date())?.length ??
      0) > 0

  return { kind: 'token', isTimePricing }
}

/* ------------------------------------------------------------------ */
/* 兼容层：旧徽标键即将被 ModelBillingModeBadge 的计量口径取代，但     */
/* dynamic-price 的历史单测仍直接断言旧键，保留映射避免无依据改动测试。 */
/* ------------------------------------------------------------------ */

export type BillingModeLabelKey =
  | 'Per Request'
  | 'Dynamic Pricing'
  | 'Token-based'
  | 'Task billing'

/** 由计量口径推导旧徽标键，供尚未迁移的调用方使用。 */
export function toLegacyBillingModeLabelKey(
  metering: BillingMetering
): BillingModeLabelKey {
  if (metering.isTimePricing) return 'Dynamic Pricing'
  if (metering.kind === 'request') return 'Per Request'
  if (
    metering.kind === 'image' ||
    metering.kind === 'videoSecond' ||
    metering.kind === 'audioSecond'
  ) {
    return 'Task billing'
  }
  return 'Token-based'
}

export function getBillingModeLabelKey(
  model: PricingModel
): BillingModeLabelKey {
  return toLegacyBillingModeLabelKey(getBillingMetering(model))
}
