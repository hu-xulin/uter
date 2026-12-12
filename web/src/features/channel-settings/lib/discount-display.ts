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
import type {
  ChannelInternalPricingView,
  ChannelOfficialPricingTier,
  ChannelUpstreamQuoteView,
} from '../types'
import {
  isPerUnitTier,
  resolveDisplayPerUnitUSD,
  resolveInternalExpressionDisplay,
} from './official-price-display'

/**
 * 折扣倍率的唯一格式化入口：`x0.5` 表示售价是原价的 0.5 倍。
 *
 * 精度与定价页角标（backend-comparison.ts#formatBackendRatio）一致：
 * 两位小数四舍五入、去尾零但至少保留一位小数（0.6 → x0.6，1 → x1.0）。
 * 缺值 / 非有限值统一返回破折号，绝不渲染 Infinity / NaN。
 */
export function formatMultiplier(value: number | undefined | null): string {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  const rounded = Math.round(value * 100) / 100
  const text = rounded.toFixed(2).replace(/0+$/, '').replace(/\.$/, '')
  return `x${text.includes('.') ? text : `${text}.0`}`
}

/** 参与比价的一组可比金额：per-unit 单值，token 模型 input/output 双维。 */
export type DiscountAmounts = {
  unit?: string
  input?: number
  output?: number
  perUnit?: number
}

function ratioValue(
  numerator: number | undefined,
  denominator: number | undefined
): number | undefined {
  if (
    typeof numerator !== 'number' ||
    !Number.isFinite(numerator) ||
    typeof denominator !== 'number' ||
    !Number.isFinite(denominator) ||
    denominator <= 0
  ) {
    return undefined
  }
  return numerator / denominator
}

/** 官方 / 优特原价 tier → 可比金额。 */
export function amountsFromTier(
  tier: ChannelOfficialPricingTier | null | undefined
): DiscountAmounts {
  if (!tier) return {}
  if (isPerUnitTier(tier)) {
    return { unit: tier.unit, perUnit: resolveDisplayPerUnitUSD(tier) }
  }
  return {
    unit: tier.unit,
    input: tier.input_per_million_usd,
    output: tier.output_per_million_usd,
  }
}

/**
 * 渠道售价 quote → 可比金额。顶层是当前生效档；per-unit 多分辨率行的权威
 * 金额在 raw_components，缺失时才回落 tiers[0]（与预览表口径一致）。
 */
export function amountsFromQuote(
  quote: ChannelUpstreamQuoteView | null | undefined
): DiscountAmounts {
  if (!quote) return {}
  if (isPerUnitTier(quote)) {
    return {
      unit: quote.unit,
      perUnit:
        resolveDisplayPerUnitUSD(quote) ??
        resolveDisplayPerUnitUSD(quote.tiers?.[0]),
    }
  }
  return {
    unit: quote.unit,
    input: quote.input_per_million_usd,
    output: quote.output_per_million_usd,
  }
}

/**
 * 已落库的优特售价 internal → 可比金额。优先首档金额，其次顶层金额，
 * 最后才解析 tiered_expr 系数（只读展示，不改计费契约）。
 */
export function amountsFromInternal(
  internal: ChannelInternalPricingView | null | undefined
): DiscountAmounts {
  if (!internal) return {}
  let perUnitFromMode: number | undefined
  if (internal.mode === 'per_call') {
    perUnitFromMode = internal.per_call_usd
  } else if (internal.mode === 'per_second') {
    perUnitFromMode = internal.per_second_usd
  } else if (internal.mode === 'per_minute') {
    perUnitFromMode = internal.per_minute_usd
  }
  if (perUnitFromMode !== undefined) {
    return { unit: internal.mode, perUnit: perUnitFromMode }
  }
  const firstTier = internal.tiers?.[0]
  if (firstTier) {
    if (isPerUnitTier(firstTier)) {
      return {
        unit: firstTier.unit,
        perUnit: resolveDisplayPerUnitUSD(firstTier),
      }
    }
    return {
      unit: firstTier.unit,
      input: firstTier.input_per_million_usd,
      output: firstTier.output_per_million_usd,
    }
  }
  if (
    internal.input_per_million_usd !== undefined ||
    internal.output_per_million_usd !== undefined
  ) {
    return {
      unit: 'per_1m_token',
      input: internal.input_per_million_usd,
      output: internal.output_per_million_usd,
    }
  }
  const parsed = resolveInternalExpressionDisplay(internal)
  if (parsed.status === 'executable') {
    const input = parsed.dimensions.find((item) => item.label === 'input')
    const output = parsed.dimensions.find((item) => item.label === 'completion')
    if (input || output) {
      return {
        unit: 'per_1m_token',
        input: input?.coefficient,
        output: output?.coefficient,
      }
    }
    // 按秒计费（视频/音频生成）的纯 duration 表达式：映射为 per_second
    // 单值，让「优特售价」列显示金额、「优特折扣」按原价同口径折算。
    // 这是只读展示映射，不改 internal.mode，也不触碰任何计费路径。
    const duration = parsed.dimensions.find((item) => item.label === 'Duration')
    if (duration) {
      return { unit: 'per_second', perUnit: duration.coefficient }
    }
  }
  return {}
}

/**
 * 逐维计算倍率：per-unit 单值，token 模型 input/output 双维。
 * 任一维度缺值时只显示可计算维度，全部缺值返回破折号。
 *
 * firstOnly：折扣列只需要一个倍率。同一分组倍率对 input/output 一致，
 * 展示 `x0.6 / x0.6` 属重复；置 true 时优先显示 input，input 缺失才回落到
 * output。不改变判定口径，仅收敛展示；渠道折扣列和优特折扣列都传 true。
 */
export function multiplierLabel(
  numerator: DiscountAmounts,
  denominator: DiscountAmounts,
  firstOnly = false
): string {
  if (numerator.perUnit !== undefined || denominator.perUnit !== undefined) {
    return formatMultiplier(ratioValue(numerator.perUnit, denominator.perUnit))
  }
  const input = formatMultiplier(ratioValue(numerator.input, denominator.input))
  const output = formatMultiplier(
    ratioValue(numerator.output, denominator.output)
  )
  if (firstOnly) {
    if (input !== '—') return input
    return output === '—' ? '—' : output
  }
  if (input === '—' && output === '—') return '—'
  if (output === '—') return input
  if (input === '—') return output
  return `${input} / ${output}`
}
