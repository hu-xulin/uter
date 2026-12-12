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
    case 'create_cache':
      return 'cache_write'
    // 1h 缓存写是独立维度（cc1h），其角标只能来自后端同维度比较结果，
    // 绝不能回退到 5m 的 cache_write 比值。
    case 'create_cache_1h':
      return 'cache_write_1h'
    case 'create_cache_12h':
      return 'cache_write_12h'
    // `image` 是每百万 token 的图像输入维度；`per_image` 才是按张计费，
    // 二者不能共用同一后端维度（审计 P0-4）。
    case 'image':
      return 'image'
    case 'image_output':
      return 'image_output'
    case 'image_cache':
      return 'image_cache'
    case 'per_image':
      return 'per_image'
    case 'audio_input':
      return 'audio_input'
    case 'audio_output':
      return 'audio_output'
    case 'per_second':
      return 'per_second'
    default:
      return undefined
  }
}

/** 后端原始维度结果只有 VERIFIED 且带 ratio 时才能参与价格行展示。 */
export function backendVerifiedRawDimensionRatio(
  result: PricingComparisonResult | undefined,
  key: string | undefined
): string | undefined {
  if (!key) return undefined
  const dimension = result?.dimensions[key]
  if (dimension?.status !== 'VERIFIED') return undefined
  return dimension.ratio || undefined
}

/** 后端维度结果只有 VERIFIED 且带 ratio 时才能参与价格行展示。 */
export function backendVerifiedDimensionRatio(
  result: PricingComparisonResult | undefined,
  type: PriceType | 'request' | 'per_second' | 'per_image'
): string | undefined {
  return backendVerifiedRawDimensionRatio(
    result,
    backendComparisonDimensionKey(type)
  )
}

/**
 * 多档行内倍率的唯一入口。当前后端实现尚未生成 `tier:*` dimension，
 * 因此生产展示会静默；若后端按契约下发，则只读取该后端结果，前端不得
 * 再用本地同档价格自算 `x...` / `-N%`。
 */
export function backendVerifiedTierRatio(
  result: PricingComparisonResult | undefined,
  tierLabel: string | undefined
): string | undefined {
  const normalized = String(tierLabel ?? '')
    .trim()
    .toLowerCase()
    .replaceAll(/[^a-z0-9]/g, '')
  if (!normalized) return undefined
  return backendVerifiedRawDimensionRatio(result, `tier:${normalized}`)
}

/** 动态价格表的变量键到后端比较维度的唯一映射。 */
export function backendVerifiedVariableRatio(
  result: PricingComparisonResult | undefined,
  variableKey: string | undefined
): string | undefined {
  switch (
    String(variableKey ?? '')
      .trim()
      .toLowerCase()
  ) {
    case 'p':
      return backendVerifiedDimensionRatio(result, 'input')
    case 'c':
      return backendVerifiedDimensionRatio(result, 'output')
    case 'cr':
      return backendVerifiedDimensionRatio(result, 'cache')
    case 'cc':
      return backendVerifiedDimensionRatio(result, 'create_cache')
    case 'cc1h':
      return backendVerifiedDimensionRatio(result, 'create_cache_1h')
    case 'cc12h':
      return backendVerifiedRawDimensionRatio(result, 'cache_write_12h')
    case 'img':
      return backendVerifiedDimensionRatio(result, 'image')
    case 'img_o':
      return backendVerifiedDimensionRatio(result, 'image_output')
    case 'img_cr':
      return backendVerifiedDimensionRatio(result, 'image_cache')
    case 'ai':
      return backendVerifiedDimensionRatio(result, 'audio_input')
    case 'ao':
      return backendVerifiedDimensionRatio(result, 'audio_output')
    case 'seconds':
    case 'duration':
      return backendVerifiedDimensionRatio(result, 'per_second')
    case 'image_count':
    case 'output_image_type':
      return backendVerifiedDimensionRatio(result, 'per_image')
    case 'fixed':
    case 'modelprice':
    case 'request':
      return backendVerifiedDimensionRatio(result, 'request')
    default:
      return undefined
  }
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

/**
 * 前端防御性校验：后端比较结果必须状态自洽才允许展示数值角标。
 *
 * 唯一契约是 verification_status=VERIFIED 且 freshness_status=CURRENT_VERIFIED
 * 与 badge.visible=true 同时成立。任何矛盾响应（visible=true 但状态未验证 /
 * 已过期 / 字段缺失）一律静默，绝不因为 badge.visible 单独为真就展示倍率。
 * 这与后端 resolvedComparisonState 的 fail-closed 判定同源。
 */
export function backendBadgeViewFromResult(
  result: PricingComparisonResult | undefined
): { ratio: number; text: string; title: string } | null {
  if (!result) return null
  const verification = result.verification_status?.trim().toUpperCase()
  const freshness = result.freshness_status?.trim().toUpperCase()
  if (verification !== 'VERIFIED' || freshness !== 'CURRENT_VERIFIED') {
    return null
  }
  return backendBadgeView(result.badge)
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
