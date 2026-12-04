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
  PricingOfficialTier,
  TokenUnit,
  PriceType,
} from '../types'
import {
  getCurrentTimePricingTiers,
  type ParsedTier,
  type ParsedTaskTier,
} from './billing-expr'
import { getDynamicPricingTiers } from './dynamic-price'
import { getConfiguredGroupRatio, getDisplayGroupRatio } from './model-helpers'
import { getTaskPricingDisplayTiers } from './task-matrix-display'

// ----------------------------------------------------------------------------
// Price Calculation Utilities
// ----------------------------------------------------------------------------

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
      // The 1h cache-write basis lives in the billing expression (cc1h), not
      // in a scalar ratio field on the model; token-grid callers do not render
      // this dimension (the dynamic tier grid does). Stay NaN to avoid showing
      // the 5m ratio under a 1h label.
      return Number.NaN
    case 'image':
      return hasRatio(model.image_ratio)
        ? base * Number(model.image_ratio)
        : Number.NaN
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
    digitsLarge: 4,
    digitsSmall: 6,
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
    digitsLarge: 4,
    digitsSmall: 6,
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
    digitsLarge: 4,
    digitsSmall: 4,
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
    digitsLarge: 4,
    digitsSmall: 4,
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
    digitsLarge: 4,
    digitsSmall: 6,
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
    digitsLarge: 4,
    digitsSmall: 4,
    abbreviate: false,
  })
}

/**
 * Official reference ratio (model_ratio) for a model from the selected pricing
 * preset. Used by the plaza discount badge. Returns undefined when the preset
 * has no entry for the model.
 */
export function getOfficialReferenceRatio(
  model: PricingModel,
  officialPrices?: Record<string, Record<string, number>>
): number | undefined {
  const ref = officialPrices?.[model.model_name]
  if (
    ref &&
    typeof ref.model_ratio === 'number' &&
    Number.isFinite(ref.model_ratio)
  ) {
    return ref.model_ratio
  }
  return undefined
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

/** USD price per 1M tokens for a plaza price type, from preset ratios. */
export function getOfficialPresetTokenUSD(
  entry: Record<string, number> | undefined,
  type: PriceType
): number {
  if (!entry) return Number.NaN
  const modelRatio = entry.model_ratio
  if (
    typeof modelRatio !== 'number' ||
    !Number.isFinite(modelRatio) ||
    modelRatio <= 0
  ) {
    return Number.NaN
  }
  const base = modelRatio * 2
  const ratioOf = (key: string): number => {
    const value = entry[key]
    return typeof value === 'number' && Number.isFinite(value) && value > 0
      ? value
      : Number.NaN
  }
  switch (type) {
    case 'input':
      return base
    case 'output':
      return base * ratioOf('completion_ratio')
    case 'cache':
      return base * ratioOf('cache_ratio')
    case 'create_cache':
      return base * ratioOf('create_cache_ratio')
    case 'create_cache_1h':
      return base * ratioOf('create_cache_1h_ratio')
    case 'image':
      return base * ratioOf('image_ratio')
    case 'audio_input':
      return base * ratioOf('audio_ratio')
    case 'audio_output': {
      const audio = ratioOf('audio_ratio')
      const audioCompletion = ratioOf('audio_completion_ratio')
      // 与 calculateTokenPrice 的 audio_output 同口径：官方价同样要乘
      // base(model_ratio×2)。过去这里只返回两个倍率之积，把 $3/M 的官方
      // 价算成 $0.6/M，凭空放大折扣、压掉溢价角标。
      return base * audio * audioCompletion
    }
  }
}

/** USD price per request from the preset's model_price. NaN when absent. */
export function getOfficialPresetRequestUSD(
  entry: Record<string, number> | undefined
): number {
  const price = entry?.model_price
  return typeof price === 'number' && Number.isFinite(price) && price > 0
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
    digitsLarge: 4,
    digitsSmall: 6,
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
    digitsLarge: 4,
    digitsSmall: 4,
    abbreviate: false,
  })
}

/**
 * Currently effective token-tier input price (USD per 1M) encoded in the
 * channel's configured billing expression, or null when the model is not
 * expression-billed with token tiers. Request-only tiers are ignored.
 */
function getDynamicInputPriceUSD(
  model: PricingModel,
  now: Date
): number | null {
  if (!model.billing_expr) return null
  // 优特价唯一来源是创建/编辑渠道配置的定价规则：分时表达式取当前生效档，
  // 普通表达式取解析器确认的首档。这里不再遍历全部档位取最低价，避免把角标
  // 变成与卡片当前优特价不同的第二套口径。
  const currentTiers = getCurrentTimePricingTiers(model.billing_expr, now)
  const tiers = currentTiers ?? getDynamicPricingTiers(model)
  const tier = tiers.find(
    (item) => !('unitPrices' in item) && item.billingUnit !== 'request'
  ) as ParsedTier | undefined
  if (!tier) return null
  const value = Number(tier.inputPrice)
  return Number.isFinite(value) && value > 0 ? value : null
}

/**
 * Uter 的「美元/秒」报价，取自按秒计费的 billing_expr。非按秒计费的模型
 * 返回 null。
 *
 * 取哪个系数必须与后端 `uterRouteDurationUnitPrices` **逐字同口径**：
 * 后端用 `\(([^()]*\bduration\b[^()]*)\)\s*\*\s*(数字)` 遍历全部匹配并取
 * **最后一个**，即表达式最右侧的 fallback 档（wan3.0-video 是 720p 的
 * 0.06268654），因为三元链按「前面的档位 → 最后的兜底档」书写。
 *
 * 不能改成读 `getDynamicPricingTiers` 的最后一个元素：那个数组被
 * `getTaskPricingDisplayTiers` 重排过（实测顺序为 480p/720p/1080p），
 * 末尾是 1080p。两边取到不同档位会让「折扣」变成虚假值——例如把
 * 1080p 的本地价与 720p 的官方价相比，64% 的折扣完全是错的。
 */
function getTaskPerSecondUSD(model: PricingModel): number | null {
  const expression = model.billing_expr
  if (!expression) return null
  // 与后端 `service/uterroute_pricing_expr.go` 的 `uterRouteExprDurationTerm`
  // 逐字同口径：`(…duration…) * <单价>` 与裸 `duration * <单价>` 都要匹配。
  // 上游 2026-11 起把括号省掉（MiniMax-H3 / H3-Max 的真实表达式即裸写法），
  // 只认带括号形式会让这些模型的按秒单价解析失败、角标静默消失；而价格行
  // 走另一条路径仍能显示折扣，于是卡片上就出现「有 -45% 却没角标」的分叉。
  const durationTerm =
    /(?:\(([^()]*\bduration\b[^()]*)\)|\bduration\b)\s*\*\s*([0-9]+(?:\.[0-9]+)?)/g
  let perSecond: number | null = null
  for (const match of expression.matchAll(durationTerm)) {
    // 带括号写法：group 1 是括号内容，单价在 group 2；裸写法没有 group 1，
    // 单价同样落在 group 2。两种形态共用 group 2，与后端取 match[2] 一致。
    const value = Number(match[2])
    if (Number.isFinite(value) && value > 0) perSecond = value
  }
  return perSecond
}

/**
 * 按张计费图片模型（wanx-v1 / qwen-image-2.1-pro 等）的美元/张单价，取
 * `u("image_count") * <单价>` 的**最后一个**匹配，与 getTaskPerSecondUSD
 * 的兜底档语义一致。这类上游行不下发 billing_usage_schema，表达式只有一档，
 * 系数即售价（含渠道折扣）。无该乘数形态时返回 null。
 */
function getTaskPerImageUSD(model: PricingModel): number | null {
  const expression = model.billing_expr
  if (!expression) return null
  const imageTerm =
    /u\(\s*["']image_count["']\s*\)\s*\*\s*([0-9]+(?:\.[0-9]+)?)/g
  let perImage: number | null = null
  for (const match of expression.matchAll(imageTerm)) {
    const value = Number(match[1])
    if (Number.isFinite(value) && value > 0) perImage = value
  }
  return perImage
}

/**
 * 档位键归一化：小写并去掉分隔符，把表达式的条件值
 * （`qima_output_1k` / `720P`）与官方档位 label（`1k` / `720P`）对齐。
 */
function normalizeTierKey(value: string): string {
  return value.toLowerCase().replaceAll(/[^a-z0-9]/g, '')
}

/**
 * 在官方档位里找出与某个表达式档位同档的那一档。
 *
 * 先按归一化后完全相等匹配（`720P` ↔ `720P`），再按「条件值以 label 结尾」
 * 匹配（`qima_output_1k` ↔ `1k`），多个候选时取最长的 label（避免 `k` 这类
 * 过短前缀误配）。匹配不到返回 null，由调用方静默。
 */
function matchOfficialTier(
  tier: ParsedTaskTier,
  officialTiers: PricingOfficialTier[]
): PricingOfficialTier | null {
  const keys = tier.conditions
    .map((condition) => normalizeTierKey(condition.value))
    .filter((key) => key.length > 0)
  if (keys.length === 0) return null
  for (const key of keys) {
    const exact = officialTiers.find(
      (official) => normalizeTierKey(official.label) === key
    )
    if (exact) return exact
  }
  let best: { tier: PricingOfficialTier; length: number } | null = null
  for (const key of keys) {
    for (const official of officialTiers) {
      const label = normalizeTierKey(official.label)
      if (label.length === 0 || !key.endsWith(label)) continue
      if (!best || label.length > best.length) {
        best = { tier: official, length: label.length }
      }
    }
  }
  return best?.tier ?? null
}

/**
 * 多档任务计费按**第一个档位**出角标（渠道售价 ÷ 同档官方基准）。
 *
 * `getTaskPerSecondUSD` / `getTaskPerImageUSD` 只认「乘数后直接跟数字」的
 * 单档写法，而百炼渠道价是多档三元表达式：
 *
 *   tier("official-image-2tier", u("image_count") *
 *     (u("output_image_type") == "qima_output_2k" ? 0.0600600601 : 0.03003003))
 *   tier("bailian-video", u("seconds") *
 *     (u("resolution") == "720P" ? 0.0720720721 : 0.1201201201))
 *
 * 这两类模型的真实售价在各档 `unitPrices` 里，官方基准在同渠道行的
 * `channel_official_tiers`。过去取不到单价，卡片标题静默丢掉角标，而行内
 * 价格走另一条路径仍算出 -20%，同一张卡片「有 -20% 却没角标」自相矛盾
 * （qwen-image-3.0 / wan2.7-i2v / happyhorse-*，2026-12-03）。
 *
 * 取第一个档位而不是逐档比对：用户要求角标跟随价格表首行（2026-12-03）。
 * 但**不能直接拿官方档位的下标 0** 去比——`getTaskPricingDisplayTiers`
 * 会重排档位（happyhorse-1.1-i2v 实测顺序是 720P/1080P/480P），而官方
 * `channel_official_tiers` 是 480P/720P/1080P，同下标对齐会拿 720P 售价
 * 除 480P 官方价，得出 ×1.6 的假溢价。因此按条件值匹配同档官方价。
 *
 * 第一个档位匹配不到官方档位（例如条件为空、或官方缺该档）时返回 null，
 * 交给后续单档路径；仍无参照就不出角标，不猜档。
 */
function getTaskFirstTierRatio(model: PricingModel): number | null {
  const tiers = getTaskPricingDisplayTiers(
    model.billing_expr,
    model.billing_usage_schema
  )
  const first = tiers[0]
  if (!first) return null
  // 固定费用档（constant）不是纯单价，无法与官方单价直接相比。
  if (Number(first.constant) !== 0) return null
  const saleValues = Object.values(first.unitPrices).filter(
    (value) => Number.isFinite(value) && value > 0
  )
  // 一档只应有一个计价单位（seconds / image_count）；出现多单位说明表达式
  // 结构超出本路径语义，交给其它分支，避免猜错维度。
  if (saleValues.length !== 1) return null
  const salePrice = saleValues[0]

  const officialTiers = model.channel_official_tiers ?? []
  const outputImageTiers = officialTiers.filter(
    (tier) => tier.dimension === 'output_image'
  )
  // 图片模型按 output_image 维度取档；视频/按秒档位没有 dimension（通用档），
  // 此时只排除明确属于输入侧的 input_image 档，避免把提示图单价混进比价。
  const comparableTiers =
    outputImageTiers.length > 0
      ? outputImageTiers
      : officialTiers.filter((tier) => tier.dimension !== 'input_image')
  const usableTiers = comparableTiers.filter(
    (tier) => Number.isFinite(tier.usd) && tier.usd > 0
  )
  if (usableTiers.length === 0) return null

  // 单档模型没有条件可匹配，官方也只有一档时直接比价。
  const matched =
    tiers.length === 1 && usableTiers.length === 1
      ? usableTiers[0]
      : matchOfficialTier(first, usableTiers)
  if (!matched) return null
  return salePrice / matched.usd
}

export type DiscountInfo = {
  hasDiscount: boolean
  /** Percentage saved vs official, e.g. 10 for "省 10%". */
  percent: number
  /** Chinese "zhe" multiplier, e.g. 9 for a 0.9 price ratio (rendered `x0.9`). */
  zhe: number
  /**
   * 溢价倍数（Uter 价 ÷ 官方价），**只在严格大于 1 时非空**。
   *
   * 角标过去只表达「比官方便宜」：算出来比官方贵时什么都不显示，用户看到的
   * 是一张没有任何提示的卡片，无法判断自己正在被加价。这里把同一个比例反向
   * 暴露出来，调用点据此渲染 `x1.05` 这类溢价角标。
   *
   * 已按两位小数取整并过滤：取整后 ≤ 1（即溢价 < 0.5%）返回 null —— 否则会
   * 渲染出 `x1.00` 这种「显示加价但数字看不出加价」的角标。
   */
  markup: number | null
  /**
   * 原始比价结果（Uter 价 ÷ 官方价），**只在存在官方参照价时非空**。
   *
   * 折扣/溢价角标各取比例的一侧，比值恰好为 1（或小到两位小数取整回 1）时
   * 两侧都不表达 —— 调用点据此渲染中性的 `x1.0`「与官方价一致」角标，而不是
   * 什么都没有（2026-11-02 定价广场用户反馈 seedance-2.0-ab「缺失折扣角标」）。
   * 没有官方参照（无从比价）时为 null，此时不得渲染 x1.0。
   */
  ratio: number | null
}

/**
 * 单维度溢价倍数：`uterUSD ÷ officialUSD`，两位小数取整后仍 > 1 才返回。
 *
 * 与 `DiscountInfo.markup` 同一口径（同一个取整规则），保证「模型名后的角标」
 * 与「价格行里的角标」不会一个说 x1.05、另一个说 x1.00。
 */
export function getMarkupMultiplier(
  uter: number,
  official: number
): number | null {
  if (
    !Number.isFinite(uter) ||
    !Number.isFinite(official) ||
    official <= 0 ||
    uter <= 0
  ) {
    return null
  }
  const rounded = Math.round((uter / official) * 100) / 100
  return rounded > 1 ? rounded : null
}

/**
 * 由「Uter 价 ÷ 官方价」的比值派生角标数据。
 *
 * 折扣与溢价是同一个比例的两侧，必须从同一个 ratio 派生，否则会出现
 * 「打了 8 折却显示 x1.05」这种自相矛盾的角标。
 */
function badgeFromRatio(ratio: number): DiscountInfo {
  if (!Number.isFinite(ratio) || ratio <= 0) {
    return {
      hasDiscount: false,
      percent: 0,
      zhe: 10,
      markup: null,
      ratio: null,
    }
  }
  if (ratio < 1 - 1e-9) {
    return {
      hasDiscount: true,
      percent: (1 - ratio) * 100,
      zhe: ratio * 10,
      markup: null,
      ratio,
    }
  }
  // 两位小数取整后仍然 > 1 才算「看得见的溢价」。
  const rounded = Math.round(ratio * 100) / 100
  return {
    hasDiscount: false,
    percent: 0,
    zhe: 10,
    markup: rounded > 1 ? rounded : null,
    ratio,
  }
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

/**
 * Compare the platform price (model_ratio adjusted by the viewer's group
 * ratio) against the official preset price. A discount exists when the
 * platform price is lower than the official price; a markup (`x1.05`) exists
 * when it is higher.
 *
 * When the selected pricing preset has no entry for this model, fall back to
 * comparing the group-adjusted price against the platform list price
 * (group_ratio = 1), so models discounted only via group ratio still show
 * the `x0.9` badge.
 */
export function getDiscountInfo(
  model: PricingModel,
  officialPrices?: Record<string, Record<string, number>>,
  selectedGroup?: string,
  now: Date = new Date()
): DiscountInfo {
  const official = getOfficialReferenceRatio(model, officialPrices)
  const platform = model.model_ratio
  const displayRatio = getDisplayGroupRatio(model, selectedGroup)

  // 按秒计费的视频模型（wan3.0-video / wan3.0-video-prime 等）必须走这条
  // 分支，且必须排在下面所有 token 路径之前：它们的 `model_ratio`（26.25）
  // 只是一个名义兜底值，真实计价在 billing_expr 的「每秒多少美元」里。
  // 拿它去和按秒的官方价比，历史上算出了 ×586.25 / ×390.83 的荒谬溢价。
  //
  // 参照价必须与卡片官方行同源（model-card 的 presetOfficialUSDFor 先取
  // channel_official_per_second_usd 再退预设）：wan3.0-video 的预设秒价是
  // 480p 档（¥0.3），渠道基准是 720p 档（¥0.6），相差 2 倍。过去角标只认
  // 预设，同一张卡片上出现「x1.4 溢价」与官方行「-30% 折扣」互相矛盾。
  const channelPerSecond = model.channel_official_per_second_usd
  const officialPerSecond =
    typeof channelPerSecond === 'number' &&
    Number.isFinite(channelPerSecond) &&
    channelPerSecond > 0
      ? channelPerSecond
      : getOfficialPerSecondUSD(officialPrices?.[model.model_name])
  // 渠道按秒售价：优先取 billing_expr 里的系数；`quota_type=2` 且没有
  // billing_expr 的模型（wan2.2-s2v，官方目录价与渠道价都直接以「美元/秒」
  // 落库）只能取 channel_internal_per_second_usd。过去这里只认表达式，
  // 这类模型两边都有秒价却算不出比例，卡片静默无角标。
  const channelInternalPerSecond = model.channel_internal_per_second_usd
  const uterPerSecond =
    getTaskPerSecondUSD(model) ??
    (typeof channelInternalPerSecond === 'number' &&
    Number.isFinite(channelInternalPerSecond) &&
    channelInternalPerSecond > 0
      ? channelInternalPerSecond
      : null)
  if (officialPerSecond != null && uterPerSecond != null && uterPerSecond > 0) {
    return badgeFromRatio((uterPerSecond * displayRatio) / officialPerSecond)
  }
  // 按秒计费但没有官方秒价（例如尚未同步到上游目录价）：**必须停在这里**。
  // 继续往下走会命中 token 分支，拿名义 model_ratio（26.25）去除官方的
  // 倍率字段，凭空造出 ×586 这种溢价。无从比价就不显示角标，而不是给一个
  // 错误的天价溢价。
  if (uterPerSecond != null) {
    return {
      hasDiscount: false,
      percent: 0,
      zhe: 10,
      markup: null,
      ratio: null,
    }
  }

  // 多档任务计费（百炼 official-image-2tier / bailian-video）：真实售价在
  // 表达式各档的 unitPrices 里，官方基准在同渠道行的 channel_official_tiers。
  // 按价格表第一个档位比价，必须排在按张单档路径与「有 dynamic tiers 但无
  // token 输入价」的静默分支之前，否则多档模型会在拿到单价前就被判为无从比价。
  const taskFirstTierRatio = getTaskFirstTierRatio(model)
  if (taskFirstTierRatio != null) {
    return badgeFromRatio(taskFirstTierRatio * displayRatio)
  }

  // 按张计费的图片模型（wanx-v1 / qwen-image-2.1-pro 等，表达式为
  // `tier("official-image", u("image_count") * <美元/张>)` 且无
  // billing_usage_schema）与按秒路径同构：真实计价在表达式系数里，
  // model_ratio 只是名义兜底，必须与官方行的 `official_price_per_image`
  // 同单位直接相比。过去这里拿不到参照，图片卡角标静默消失。
  const uterPerImage = getTaskPerImageUSD(model)
  if (uterPerImage != null) {
    const officialPerImage = getOfficialPerImageUSD(
      officialPrices?.[model.model_name]
    )
    if (officialPerImage != null && officialPerImage > 0) {
      return badgeFromRatio((uterPerImage * displayRatio) / officialPerImage)
    }
    return {
      hasDiscount: false,
      percent: 0,
      zhe: 10,
      markup: null,
      ratio: null,
    }
  }

  // Pay-per-request models (image / video) carry their price in `model_price`
  // rather than `model_ratio`, so the ratio comparison below can never see
  // them — every such card used to render without a discount badge even when
  // the platform sells it below the upstream catalogue price.
  if (model.quota_type === QUOTA_TYPE_VALUES.REQUEST) {
    const officialRequest = officialPrices?.[model.model_name]?.model_price
    const platformRequest = model.model_price
    if (
      typeof officialRequest === 'number' &&
      Number.isFinite(officialRequest) &&
      officialRequest > 0 &&
      typeof platformRequest === 'number' &&
      Number.isFinite(platformRequest) &&
      platformRequest > 0
    ) {
      return badgeFromRatio((platformRequest * displayRatio) / officialRequest)
    }
    return {
      hasDiscount: false,
      percent: 0,
      zhe: 10,
      markup: null,
      ratio: null,
    }
  }

  // Expression-billed models keep the configured sale price inside billing_expr
  // (model_ratio is not the effective price), so compare the currently effective
  // token tier's input price against the single official reference price. When
  // the channel row has no configured sale price the expression still resolves
  // against the global fallback (37.5), so any badge derived here is fake.
  if (hasOnlyNonBillableChannelPrices(model)) {
    return {
      hasDiscount: false,
      percent: 0,
      zhe: 10,
      markup: null,
      ratio: null,
    }
  }
  const dynamicInputUSD = getDynamicInputPriceUSD(model, now)
  // Per-image / per-request dynamic tiers (Bailian qwen-image-*.pro, etc.)
  // expose only `unitPrices`, never a token input tier. `model_ratio` is a
  // nominal fallback for these models, so dividing it by the preset's token
  // ratio produces absurd badges (x24975 on qwen-image-3.0-pro). When the
  // model has dynamic tiers but no token input price there is no valid
  // comparison on this path — stop here, same as the per-second guard above.
  if (dynamicInputUSD == null && getDynamicPricingTiers(model).length > 0) {
    return {
      hasDiscount: false,
      percent: 0,
      zhe: 10,
      markup: null,
      ratio: null,
    }
  }
  if (
    official != null &&
    Number.isFinite(official) &&
    official > 0 &&
    dynamicInputUSD != null
  ) {
    const officialInputUSD = official * 2
    const effectiveInputUSD = dynamicInputUSD * displayRatio
    if (Number.isFinite(effectiveInputUSD) && effectiveInputUSD > 0) {
      return badgeFromRatio(effectiveInputUSD / officialInputUSD)
    }
    return {
      hasDiscount: false,
      percent: 0,
      zhe: 10,
      markup: null,
      ratio: null,
    }
  }

  // A channel row without an effective configured sale price exposes its
  // catalog status (`needs_review`, `official_only`, ...) while `model_ratio`
  // stays at the global fallback (37.5 on this installation). Dividing that
  // fallback by the preset's token ratio produced absurd badges such as
  // x2497.5 on qwen3.7-flash. The price-cell already hides the price for
  // these rows; the title badge must use the same configured-only gate.
  if (hasOnlyNonBillableChannelPrices(model)) {
    return {
      hasDiscount: false,
      percent: 0,
      zhe: 10,
      markup: null,
      ratio: null,
    }
  }

  if (
    official != null &&
    Number.isFinite(official) &&
    official > 0 &&
    Number.isFinite(platform) &&
    platform > 0
  ) {
    return badgeFromRatio((platform * displayRatio) / official)
  }

  // 用户硬约束：角标只能由「优特价 / 官方价」得到。没有唯一官方价时保持
  // 静默，禁止再用分组倍率等第二套规则制造折扣角标。
  return {
    hasDiscount: false,
    percent: 0,
    zhe: 10,
    markup: null,
    ratio: null,
  }
}
