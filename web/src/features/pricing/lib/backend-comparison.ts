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
import { FILTER_ALL } from '../constants'
import type {
  PricingComparisonBadge,
  PricingComparisonResult,
  PricingModel,
  PriceType,
} from '../types'
import { comparisonChannelID } from './comparison-shadow'

const DECIMAL_PATTERN = /^(\d+)(?:\.(\d+))?$/

type ParsedDecimal = {
  whole: bigint
  fraction: string
}

function parseDecimal(raw: string | undefined | null): ParsedDecimal | null {
  if (!raw) return null
  const match = DECIMAL_PATTERN.exec(raw.trim())
  if (!match) return null
  return { whole: BigInt(match[1]), fraction: match[2] ?? '' }
}

/** 两位小数四舍五入，返回放大 100 倍后的整数，避免 float64 近似。 */
function scaleRatio(raw: string | undefined, places: number): bigint | null {
  const parsed = parseDecimal(raw)
  if (!parsed) return null
  const digits = parsed.fraction.padEnd(places + 1, '0')
  let scaled =
    parsed.whole * 10n ** BigInt(places) +
    BigInt(digits.slice(0, places) || '0')
  if (Number(digits[places]) >= 5) scaled += 1n
  return scaled
}

function formatScaled(scaled: bigint, places: number): string {
  const raw = scaled.toString().padStart(places + 1, '0')
  if (places === 0) return raw
  const whole = raw.slice(0, -places)
  const fraction = raw.slice(-places).replace(/0+$/, '') || '0'
  return `${whole}.${fraction}`
}

/** 价格行维度到后端 comparison dimension 的唯一映射。 */
export function backendComparisonDimensionKey(
  type: PriceType | 'request' | 'per_second' | 'per_image'
): string | undefined {
  switch (type) {
    case 'request':
      return 'request'
    case 'input':
      return 'input'
    case 'output':
      return 'output'
    case 'cache':
      return 'cache_read'
    case 'image':
    case 'per_image':
      return 'per_image'
    case 'per_second':
      return 'per_second'
    default:
      return undefined
  }
}

/** 后端维度结果只有 VERIFIED 且带 ratio 时才能参与价格行展示。 */
export function backendVerifiedDimensionRatio(
  result: PricingComparisonResult | undefined,
  type: PriceType | 'request' | 'per_second' | 'per_image'
): string | undefined {
  const key = backendComparisonDimensionKey(type)
  if (!key) return undefined
  const dimension = result?.dimensions[key]
  if (dimension?.status !== 'VERIFIED') return undefined
  return dimension.ratio || undefined
}

/** 后端 ratio → 折扣百分比；非折扣返回 null，不参与任何本地兜底算法。 */
export function backendDiscountPercent(raw: string | undefined): number | null {
  const scaled = scaleRatio(raw, 2)
  return scaled !== null && scaled < 100n ? Number(100n - scaled) : null
}

/** 后端 ratio → 溢价文本；非溢价返回 null。 */
export function backendMarkupText(raw: string | undefined): string | null {
  const scaled = scaleRatio(raw, 2)
  return scaled !== null && scaled > 100n ? formatScaled(scaled, 2) : null
}

/** 后端 badge.ratio 的展示文本：0.7 → x0.7，1 → x1.0。 */
export function formatBackendRatio(raw: string | undefined): string | null {
  const scaled = scaleRatio(raw, 2)
  return scaled === null ? null : formatScaled(scaled, 2)
}

/** 配色只需要已经按十进制取整后的两位倍率，不参与算法判定。 */
export function backendRatioNumber(raw: string | undefined): number | null {
  const scaled = scaleRatio(raw, 2)
  return scaled === null ? null : Number(scaled) / 100
}

/** 百分比提示同样从十进制字符串推导，避免 0.1+0.2 类误差。 */
export function backendRatioTitle(raw: string | undefined): string | null {
  const scaled = scaleRatio(raw, 2)
  if (scaled === null) return null
  const diff = scaled - 100n
  return `${diff > 0n ? '+' : ''}${diff.toString()}%`
}

/** Decimal 字符串比较：用于折扣排序，禁止把 ratio 转成 number 后比较。 */
export function compareBackendRatios(a: string, b: string): number {
  const left = parseDecimal(a)
  const right = parseDecimal(b)
  if (!left || !right) return 0
  if (left.whole !== right.whole) {
    return left.whole < right.whole ? -1 : 1
  }
  const length = Math.max(left.fraction.length, right.fraction.length)
  const leftFraction = left.fraction.padEnd(length, '0')
  const rightFraction = right.fraction.padEnd(length, '0')
  if (leftFraction === rightFraction) return 0
  return leftFraction < rightFraction ? -1 : 1
}

/**
 * 唯一比较结果缓存键。
 *
 * 施工单 §4.9/§4.11：不同价格条件不得共用同一份比较结果。key 始终包含
 * 后端下发的适用范围（币种/单位/tier/region/deployment，来自唯一显示契约
 * 的 price_comparison_scope）与 pricing_version；缺失维度保持为空，不伪造
 * standard/batch 等默认值。后端比较 API 的完整身份见 identity_key。
 */
export function pricingComparisonKey(
  model: PricingModel,
  group: string = FILTER_ALL,
  channelId?: number
): string {
  const resolved =
    channelId && channelId > 0 ? channelId : (comparisonChannelID(model) ?? 0)
  const scope = model.price_comparison_scope ?? ''
  return [
    model.model_name,
    resolved,
    group,
    model.pricing_version ?? '',
    scope,
  ].join('\u0000')
}

/** 只有后端明确返回可展示 badge 时才产出角标数据。 */
export function backendBadgeView(badge: PricingComparisonBadge | undefined): {
  ratio: number
  text: string
  title: string
} | null {
  if (!badge?.visible) return null
  const text = formatBackendRatio(badge.ratio)
  const ratio = backendRatioNumber(badge.ratio)
  const title = backendRatioTitle(badge.ratio)
  if (text === null || ratio === null || title === null) return null
  return { ratio, text, title }
}
