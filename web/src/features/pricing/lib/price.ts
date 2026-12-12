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
import { formatBillingCurrencyFromUSD } from '@/lib/currency'

import { QUOTA_TYPE_VALUES, TOKEN_UNIT_DIVISORS } from '../constants'
import type {
  PricingModel,
  PricingSixPriceTier,
  TokenUnit,
  PriceType,
} from '../types'
import { getConfiguredGroupRatio, getDisplayGroupRatio } from './model-helpers'

// ----------------------------------------------------------------------------
// Price Calculation Utilities
// ----------------------------------------------------------------------------

/**
 * 定价页前端金额展示精度：四舍五入到两位小数。
 * 仅影响展示字符串；传入的 USD 数值、后端价格与计费结果保持不变。
 */
export const PRICING_DISPLAY_FRACTION_DIGITS = 2

/**
 * Format a raw price number for display only. Tiny non-zero prices are lifted
 * to the smallest visible two-decimal amount so a real price never renders
 * as a free `$0`; this does not change the value used for comparison or billing.
 */
export function formatDisplayPriceNumber(value: number): string {
  if (!Number.isFinite(value)) return '-'
  const quantum = Math.pow(10, -PRICING_DISPLAY_FRACTION_DIGITS)
  const rounded =
    value !== 0 && Math.abs(value) < quantum
      ? Math.sign(value) * quantum
      : value
  return rounded.toFixed(PRICING_DISPLAY_FRACTION_DIGITS)
}

/**
 * Strip trailing zeros from formatted price string while preserving currency symbols
 */
export function stripTrailingZeros(formatted: string): string {
  // Match currency symbol at start, number, and potential 'k' suffix
  const match = formatted.match(/^([^\d-]*)([-\d,]+\.?\d*)(k?)$/)
  if (!match) return formatted

  const [, symbol, number, suffix] = match

  // Remove commas for processing
  const cleanNumber = number.replaceAll(',', '')

  // Convert to number and back to remove trailing zeros
  const parsed = Number.parseFloat(cleanNumber)
  if (Number.isNaN(parsed)) return formatted

  // Convert to string, which automatically removes trailing zeros
  let result = parsed.toString()

  // If the result is in scientific notation, format it properly
  if (result.includes('e')) {
    result = parsed.toFixed(20).replace(/\.?0+$/, '')
  }

  return `${symbol}${result}${suffix}`
}

/**
 * Calculate token price in USD.
 *
 * Returns NaN when the required ratio field is missing/null so callers can
 * skip rendering that price type.
 */
export function calculateTokenPrice(
  model: PricingModel,
  type: PriceType,
  ratio: number
): number {
  const base = model.model_ratio * 2 * ratio

  switch (type) {
    case 'input':
      return base
    case 'output':
      return base * model.completion_ratio
    case 'cache':
      return hasRatio(model.cache_ratio)
        ? base * Number(model.cache_ratio)
        : Number.NaN
    case 'create_cache':
      return hasRatio(model.create_cache_ratio)
        ? base * Number(model.create_cache_ratio)
        : Number.NaN
    case 'create_cache_1h':
    case 'create_cache_12h':
      // 1h/12h 缓存写价格只存在于计费表达式（cc1h/cc12h）或官方价字典中，
      // 平面 PricingModel 没有对应标量倍率。返回 NaN 让展示层显示 “-”，
      // 禁止借用 5m 缓存写倍率冒充另一个维度。
      return Number.NaN
    case 'image':
      return hasRatio(model.image_ratio)
        ? base * Number(model.image_ratio)
        : Number.NaN
    case 'image_output':
    case 'image_cache':
      // 图像输出 / 图像缓存同样是表达式维度（img_o/img_cr）；平面模型没有
      // 独立售价倍率，不能拿图像输入价复用。
      return Number.NaN
    case 'audio_input':
      return hasRatio(model.audio_ratio)
        ? base * Number(model.audio_ratio)
        : Number.NaN
    case 'audio_output':
      return hasRatio(model.audio_ratio) &&
        hasRatio(model.audio_completion_ratio)
        ? base *
            Number(model.audio_ratio) *
            Number(model.audio_completion_ratio)
        : Number.NaN
  }
}

function hasRatio(value: number | null | undefined): boolean {
  return value !== undefined && value !== null && Number.isFinite(Number(value))
}

/**
 * Numeric token price in USD for a given group ratio (before the token-unit
 * divisor and currency formatting). Returns NaN when the dimension is not
 * configured for the model, so callers can skip that dimension.
 */
export function getTokenPriceUSD(
  model: PricingModel,
  type: PriceType,
  ratio: number
): number {
  return calculateTokenPrice(model, type, ratio)
}

/**
 * Apply recharge rate to price
 *
 * priceRate represents how much users need to recharge (in the display currency)
 * to get 1 USD credit. usdExchangeRate is the real exchange rate.
 *
 * The returned value will be formatted by formatBillingCurrencyFromUSD, which will
 * multiply by the display currency's exchange rate.
 *
 * Examples:
 *
 * 1. Display currency = USD:
 *    - Model: 1 USD
 *    - priceRate = 0.5 (recharge $0.5 to get $1 credit)
 *    - usdExchangeRate = 1
 *    - Return: 1 × 0.5 / 1 = 0.5
 *    - formatBillingCurrencyFromUSD(0.5) → $0.5 ✓
 *
 * 2. Display currency = CNY:
 *    - Model: 1 USD
 *    - priceRate = 4 (recharge ¥4 to get $1 credit)
 *    - usdExchangeRate = 7 (real rate: 1 USD = ¥7)
 *    - Return: 1 × 4 / 7 = 0.571
 *    - formatBillingCurrencyFromUSD(0.571) → 0.571 × 7 = ¥4 ✓
 *    - Normal price: ¥7, Recharge price: ¥4 (cheaper!)
 */
function applyRechargeRate(
  price: number,
  showWithRecharge: boolean,
  priceRate: number,
  usdExchangeRate: number
): number {
  if (!showWithRecharge) return price
  return (price * priceRate) / usdExchangeRate
}

/**
 * Format token-based price for display
 */
export function formatPrice(
  model: PricingModel,
  type: PriceType,
  tokenUnit: TokenUnit,
  showWithRecharge = false,
  priceRate = 1,
  usdExchangeRate = 1,
  selectedGroup?: string,
  showCurrencySymbol = true
): string {
  if (model.quota_type === QUOTA_TYPE_VALUES.REQUEST) {
    return '-'
  }

  const displayGroupRatio = getDisplayGroupRatio(model, selectedGroup)

  let priceInUSD = calculateTokenPrice(model, type, displayGroupRatio)
  priceInUSD = applyRechargeRate(
    priceInUSD,
    showWithRecharge,
    priceRate,
    usdExchangeRate
  )

  const price = priceInUSD / TOKEN_UNIT_DIVISORS[tokenUnit]
  return formatBillingCurrencyFromUSD(price, {
    showSymbol: showCurrencySymbol,
    digitsLarge: PRICING_DISPLAY_FRACTION_DIGITS,
    digitsSmall: PRICING_DISPLAY_FRACTION_DIGITS,
    fixedFractionDigits: PRICING_DISPLAY_FRACTION_DIGITS,
    abbreviate: false,
  })
}

/**
 * Format price for a specific group (token-based)
 */
export function formatGroupPrice(
  model: PricingModel,
  group: string,
  type: PriceType,
  tokenUnit: TokenUnit,
  showWithRecharge = false,
  priceRate = 1,
  usdExchangeRate = 1,
  groupRatio: Record<string, number>
): string {
  if (model.quota_type === QUOTA_TYPE_VALUES.REQUEST) {
    return '-'
  }

  const ratio = getConfiguredGroupRatio(groupRatio, group)
  let priceInUSD = calculateTokenPrice(model, type, ratio)

  priceInUSD = applyRechargeRate(
    priceInUSD,
    showWithRecharge,
    priceRate,
    usdExchangeRate
  )

  const price = priceInUSD / TOKEN_UNIT_DIVISORS[tokenUnit]
  return formatBillingCurrencyFromUSD(price, {
    digitsLarge: PRICING_DISPLAY_FRACTION_DIGITS,
    digitsSmall: PRICING_DISPLAY_FRACTION_DIGITS,
    fixedFractionDigits: PRICING_DISPLAY_FRACTION_DIGITS,
    abbreviate: false,
  })
}

/**
 * Format fixed price for pay-per-request models (with specific group)
 */
export function formatFixedPrice(
  model: PricingModel,
  group: string,
  showWithRecharge = false,
  priceRate = 1,
  usdExchangeRate = 1,
  groupRatio: Record<string, number>
): string {
  if (model.quota_type !== QUOTA_TYPE_VALUES.REQUEST) {
    return '-'
  }

  const ratio = getConfiguredGroupRatio(groupRatio, group)
  let priceInUSD = (model.model_price || 0) * ratio

  priceInUSD = applyRechargeRate(
    priceInUSD,
    showWithRecharge,
    priceRate,
    usdExchangeRate
  )

  return formatBillingCurrencyFromUSD(priceInUSD, {
    digitsLarge: PRICING_DISPLAY_FRACTION_DIGITS,
    digitsSmall: PRICING_DISPLAY_FRACTION_DIGITS,
    fixedFractionDigits: PRICING_DISPLAY_FRACTION_DIGITS,
    abbreviate: false,
  })
}

/**
 * Format fixed price for pay-per-request models (minimum price from all groups)
 */
export function formatRequestPrice(
  model: PricingModel,
  showWithRecharge = false,
  priceRate = 1,
  usdExchangeRate = 1,
  selectedGroup?: string,
  showCurrencySymbol = true
): string {
  if (model.quota_type !== QUOTA_TYPE_VALUES.REQUEST) {
    return '-'
  }

  const displayGroupRatio = getDisplayGroupRatio(model, selectedGroup)

  let priceInUSD = (model.model_price || 0) * displayGroupRatio

  priceInUSD = applyRechargeRate(
    priceInUSD,
    showWithRecharge,
    priceRate,
    usdExchangeRate
  )

  return formatBillingCurrencyFromUSD(priceInUSD, {
    showSymbol: showCurrencySymbol,
    digitsLarge: PRICING_DISPLAY_FRACTION_DIGITS,
    digitsSmall: PRICING_DISPLAY_FRACTION_DIGITS,
    fixedFractionDigits: PRICING_DISPLAY_FRACTION_DIGITS,
    abbreviate: false,
  })
}

/**
 * Official (standard) price — the model's list price at `group_ratio = 1`,
 * i.e. before any user-group discount/markup is applied. This is the upstream
 * official price the platform owner configured in the ratio table. No backend
 * change required: `model_ratio` already carries this value.
 */
export function formatOfficialPrice(
  model: PricingModel,
  type: PriceType,
  tokenUnit: TokenUnit,
  showWithRecharge = false,
  priceRate = 1,
  usdExchangeRate = 1,
  showCurrencySymbol = true
): string {
  if (model.quota_type === QUOTA_TYPE_VALUES.REQUEST) {
    return '-'
  }

  const priceInUSD = calculateTokenPrice(model, type, 1)

  const price = applyRechargeRate(
    priceInUSD,
    showWithRecharge,
    priceRate,
    usdExchangeRate
  )

  return formatBillingCurrencyFromUSD(price / TOKEN_UNIT_DIVISORS[tokenUnit], {
    showSymbol: showCurrencySymbol,
    digitsLarge: PRICING_DISPLAY_FRACTION_DIGITS,
    digitsSmall: PRICING_DISPLAY_FRACTION_DIGITS,
    fixedFractionDigits: PRICING_DISPLAY_FRACTION_DIGITS,
    abbreviate: false,
  })
}

/**
 * Official (standard) price for pay-per-request models at `group_ratio = 1`.
 */
export function formatOfficialRequestPrice(
  model: PricingModel,
  showWithRecharge = false,
  priceRate = 1,
  usdExchangeRate = 1,
  showCurrencySymbol = true
): string {
  if (model.quota_type !== QUOTA_TYPE_VALUES.REQUEST) {
    return '-'
  }

  const priceInUSD = (model.model_price || 0) * 1

  const price = applyRechargeRate(
    priceInUSD,
    showWithRecharge,
    priceRate,
    usdExchangeRate
  )

  return formatBillingCurrencyFromUSD(price, {
    showSymbol: showCurrencySymbol,
    digitsLarge: PRICING_DISPLAY_FRACTION_DIGITS,
    digitsSmall: PRICING_DISPLAY_FRACTION_DIGITS,
    fixedFractionDigits: PRICING_DISPLAY_FRACTION_DIGITS,
    abbreviate: false,
  })
}

/**
 * `official_prices` 里「美元/秒」官方价的键名，与后端
 * `service.uterroute_sync.go` 的 `officialPerSecondField` 必须逐字一致。
 *
 * 按秒计费的视频模型（wan3.0-video / wan3.0-video-prime 等）的计价系数是
 * 「每秒多少美元」，与 $2/1M tokens 的倍率空间无关，因此不能借用
 * `model_ratio` 承载。两者混用会让前端拿 26.25 的 token 倍率去除一个
 * 按秒的官方价，得出 ×586 这种荒谬溢价角标。
 */
export const OFFICIAL_PRICE_PER_SECOND_FIELD = 'official_price_per_second'

/**
 * 官方价（美元/秒），仅按秒计费的视频模型才有。缺失时返回 null。
 */
export function getOfficialPerSecondUSD(
  entry: Record<string, number> | undefined
): number | null {
  if (!entry) return null
  const value = entry[OFFICIAL_PRICE_PER_SECOND_FIELD]
  if (typeof value !== 'number' || !Number.isFinite(value) || value <= 0) {
    return null
  }
  return value
}

/**
 * `official_prices` 里「美元/张」官方价的键名，与后端
 * `service/vendor_official_pricing_parsers.go` 的写入键逐字一致。
 * 按张计费图片模型（wanx-v1、qwen-image-2.1-pro、z-image-turbo 等）的
 * 官方参照用它承载，语义与 `official_price_per_second` 同构。
 */
export const OFFICIAL_PRICE_PER_IMAGE_FIELD = 'official_price_per_image'

/**
 * 官方价（美元/张），仅按张计费的图片模型才有。缺失时返回 null。
 */
export function getOfficialPerImageUSD(
  entry: Record<string, number> | undefined
): number | null {
  if (!entry) return null
  const value = entry[OFFICIAL_PRICE_PER_IMAGE_FIELD]
  if (typeof value !== 'number' || !Number.isFinite(value) || value <= 0) {
    return null
  }
  return value
}

// ----------------------------------------------------------------------------
// Official preset (官方价格) helpers
//
// The platform's own price data may carry an admin-applied discount (the
// editor bakes the折后价 into model_ratio / billing_expr), so the plaza's
// "official" row must be derived from the pricing preset's ratio fields —
// never from the platform's own prices.
// ----------------------------------------------------------------------------

/**
 * `official_prices` 中官方绝对美元价字段名，与后端
 * `controller/official_price_usd.go#officialUSDField*` 逐字一致。
 *
 * 官方价在 Uter 里是唯一、全局、与上游渠道无关的。展开逻辑只存在于后端
 * resolveOfficialUSD() 一处；前端只读展开后的结果，绝不再自行用
 * `model_ratio × 2 × 各维度倍率` 推导第二套官方价。任何新增维度都必须先在
 * 后端唯一函数里注册，再在这里加映射，否则一律按「无官方价」静默处理。
 */
export const OFFICIAL_USD_FIELDS: Record<PriceType, string> = {
  input: 'official_usd_input',
  output: 'official_usd_output',
  cache: 'official_usd_cache',
  create_cache: 'official_usd_create_cache',
  create_cache_1h: 'official_usd_create_cache_1h',
  create_cache_12h: 'official_usd_create_cache_12h',
  image: 'official_usd_image',
  image_output: 'official_usd_image_output',
  image_cache: 'official_usd_image_cache',
  audio_input: 'official_usd_audio_input',
  audio_output: 'official_usd_audio_output',
}

/**
 * 卡片「官方」行的维度合并：②优特官方价优先，缺失维度从①官方价链补齐。
 *
 * 背景：Uter-Router 上游只给出部分维度（如 MiniMax-M2.5 只有 input/output，
 * 没有 cache_read/cache_write），而全局模型定义仍按该模型的完整维度渲染卡片，
 * 于是官方行在这些列显示 "-"，与优特行不一致。①官方价链（内置定价预设）对
 * 同一模型带有完整维度倍率（MiniMax-M2.5 的 cache_ratio / create_cache_ratio），
 * 且换算金额与官网一手价一致（$0.03 / $0.375）。
 *
 * 边界（不可放宽）：
 *  - ②已有的任何维度（包括值为 0 的合法价）一律以②为准，绝不被①覆盖；
 *  - 只补②真的没有的维度，且只从①官方价链取，不碰渠道价/销售价；
 *  - 不生成、不推导新价格；角标分母走独立后端 comparison，不受此合并影响；
 *  - model_ratio 以②为准，保证基准全局唯一、切换渠道不改变基准。
 */
export function mergeOfficialDisplayRatios(
  card: Record<string, number> | undefined,
  preset: Record<string, number> | undefined
): Record<string, number> | undefined {
  if (!card) return preset
  if (!preset) return card
  const merged: Record<string, number> = { ...preset }
  for (const [key, value] of Object.entries(card)) {
    merged[key] = value
  }
  return merged
}

/**
 * ②卡片原价适配为卡片「原价」行消费的价格字典。后端比较 API 的
 * `CardOriginalOfficialPrices` 产出同一组键；这里只读后端下发的金额，
 * 不按倍率或分组再次推导价格。
 */
export function getCardOriginalOfficialPrices(
  tier: PricingSixPriceTier | undefined
): Record<string, number> | undefined {
  if (!tier) return undefined
  const positive = (value: number | undefined): number =>
    typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : 0
  const unit = (tier.unit ?? '').trim().toLowerCase()
  const perUnit = positive(tier.per_unit_usd)
  if (unit === 'per_second' && perUnit > 0) {
    return { [OFFICIAL_PRICE_PER_SECOND_FIELD]: perUnit }
  }
  if (unit === 'per_image' && perUnit > 0) {
    return { [OFFICIAL_PRICE_PER_IMAGE_FIELD]: perUnit }
  }
  if ((unit === 'per_call' || unit === 'request') && perUnit > 0) {
    return { model_price: perUnit }
  }
  const input = positive(tier.input_per_million_usd)
  if (input <= 0) return undefined
  const entry: Record<string, number> = {
    model_ratio: input / 2,
    [OFFICIAL_USD_FIELDS.input]: input,
  }
  // 上游明确给出的 0（如 gpt-image 表达式 `c * 0` 的 output）是合法价格，
  // 不是字段缺失。旧实现用 positive() 把 0 一并丢弃，导致定价卡片官方行的
  // 「输出」显示 "-"，而同一维度优特行显示 $0，自相矛盾。
  // 只有字段真的不存在（undefined/null/非数字）才跳过，让卡片显示 "-"。
  // 这里只消费后端下发的金额，不推导、不生成第二套价格。
  const add = (ratioKey: string, absoluteKey: string, value?: number) => {
    if (typeof value !== 'number' || !Number.isFinite(value) || value < 0) {
      return
    }
    entry[ratioKey] = value / input
    entry[absoluteKey] = value
  }
  add(
    'completion_ratio',
    OFFICIAL_USD_FIELDS.output,
    tier.output_per_million_usd
  )
  add('cache_ratio', OFFICIAL_USD_FIELDS.cache, tier.cache_per_million_usd)
  add(
    'create_cache_ratio',
    OFFICIAL_USD_FIELDS.create_cache,
    tier.create_cache_per_million_usd
  )
  add(
    'create_cache_1h_ratio',
    OFFICIAL_USD_FIELDS.create_cache_1h,
    tier.create_cache_1h_per_million_usd
  )
  add(
    'create_cache_12h_ratio',
    OFFICIAL_USD_FIELDS.create_cache_12h,
    tier.create_cache_12h_per_million_usd
  )
  add(
    'image_ratio',
    OFFICIAL_USD_FIELDS.image,
    tier.image_input_per_million_usd
  )
  add(
    'image_output_ratio',
    OFFICIAL_USD_FIELDS.image_output,
    tier.image_output_per_million_usd
  )
  add(
    'image_cache_ratio',
    OFFICIAL_USD_FIELDS.image_cache,
    tier.image_cache_per_million_usd
  )
  add(
    'audio_ratio',
    OFFICIAL_USD_FIELDS.audio_input,
    tier.audio_input_per_million_usd
  )
  add(
    'audio_completion_ratio',
    OFFICIAL_USD_FIELDS.audio_output,
    tier.audio_output_per_million_usd
  )
  return entry
}

/** USD price per 1M tokens for a plaza price type, from the backend's
 * single official-price contract. NaN when the backend did not publish that
 * dimension, so callers skip rendering rather than inventing a number. */
export function getOfficialPresetTokenUSD(
  entry: Record<string, number> | undefined,
  type: PriceType
): number {
  if (!entry) return Number.NaN
  const value = entry[OFFICIAL_USD_FIELDS[type]]
  // 上游明确的 0 是合法官方价（gpt-image 表达式 `c * 0` 的输出），不是字段
  // 缺失。字段不存在时 entry[...] 为 undefined，仍然返回 NaN 让卡片显示 "-"。
  // 这里只读后端下发的绝对价，不按倍率生成第二套价格。
  return typeof value === 'number' && Number.isFinite(value) && value >= 0
    ? value
    : Number.NaN
}

/** USD price per request from the preset's model_price. NaN when absent. */
export function getOfficialPresetRequestUSD(
  entry: Record<string, number> | undefined
): number {
  const price = entry?.model_price
  // 同理：model_price 显式为 0 表示官方免费，不能当缺失显示 "-"。
  return typeof price === 'number' && Number.isFinite(price) && price >= 0
    ? price
    : Number.NaN
}

/** Format a USD per-1M-token price with the plaza's display semantics. */
export function formatUSDTokenPrice(
  usdPerMillionTokens: number,
  tokenUnit: TokenUnit,
  showWithRecharge = false,
  priceRate = 1,
  usdExchangeRate = 1,
  showCurrencySymbol = true
): string {
  const price = applyRechargeRate(
    usdPerMillionTokens,
    showWithRecharge,
    priceRate,
    usdExchangeRate
  )
  return formatBillingCurrencyFromUSD(price / TOKEN_UNIT_DIVISORS[tokenUnit], {
    showSymbol: showCurrencySymbol,
    digitsLarge: PRICING_DISPLAY_FRACTION_DIGITS,
    digitsSmall: PRICING_DISPLAY_FRACTION_DIGITS,
    fixedFractionDigits: PRICING_DISPLAY_FRACTION_DIGITS,
    abbreviate: false,
  })
}

/** Format a USD per-request price with the plaza's display semantics. */
export function formatUSDRequestPrice(
  usd: number,
  showWithRecharge = false,
  priceRate = 1,
  usdExchangeRate = 1,
  showCurrencySymbol = true
): string {
  const price = applyRechargeRate(
    usd,
    showWithRecharge,
    priceRate,
    usdExchangeRate
  )
  return formatBillingCurrencyFromUSD(price, {
    showSymbol: showCurrencySymbol,
    digitsLarge: PRICING_DISPLAY_FRACTION_DIGITS,
    digitsSmall: PRICING_DISPLAY_FRACTION_DIGITS,
    fixedFractionDigits: PRICING_DISPLAY_FRACTION_DIGITS,
    abbreviate: false,
  })
}

/**
 * True when the channel rows carry no billable sale price. The plaza payload
 * keeps a global fallback `model_ratio` (37.5 on this installation) for such
 * models; comparing it against the preset's token ratio produced absurd
 * badges like x2497.5. The top-level `channel_pricing_status` is only set
 * when a channel is selected, so the per-channel rows must be checked too.
 */
export function hasOnlyNonBillableChannelPrices(model: PricingModel): boolean {
  if (
    model.channel_pricing_status != null &&
    model.channel_pricing_status !== 'configured'
  ) {
    return true
  }
  const rows = Object.values(model.channel_prices ?? {})
  if (rows.length === 0) return false
  return rows.every(
    (row) =>
      row.status !== 'configured' &&
      !(typeof row.model_ratio === 'number' && row.model_ratio > 0) &&
      !(typeof row.model_price === 'number' && row.model_price > 0)
  )
}
