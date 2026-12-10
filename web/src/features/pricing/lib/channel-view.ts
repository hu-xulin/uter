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
  PricingChannel,
  PricingChannelPrice,
  PricingModel,
} from '../types'

export type OfficialPrices = Record<string, Record<string, number>>

// Numeric type guard: `Number.isFinite` alone does not narrow
// `number | undefined`, which would fail assignment to a `number` field.
function finiteRatio(value: number | undefined): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

// Official reference prices are only meaningful when strictly positive: the
// plaza's getOfficialPresetTokenUSD treats a missing/non-positive backend
// official_usd_* field as "no verified official basis" and drops the column.
// Preserve that fail-closed contract.
function positiveRatio(value: number | undefined): value is number {
  return finiteRatio(value) && value > 0
}

/**
 * Find one channel's price by its stable ID. The ID-keyed map is the primary
 * contract; the full-identity map is the fallback for a channel that serves
 * several regions/deployments, where a single channel ID has several rows.
 */
function findPriceByChannelID(
  model: PricingModel,
  channelID: string
): PricingChannelPrice | undefined {
  const direct = model.channel_prices_by_id?.[channelID]
  if (direct) return direct
  const identities = model.channel_prices_by_identity
  if (!identities) return undefined
  const prefix = `${channelID}|`
  const key = Object.keys(identities).find((candidate) =>
    candidate.startsWith(prefix)
  )
  return key ? identities[key] : undefined
}

function resolveNumericChannelID(
  channelFilter: string,
  channelIdByName?: Record<string, number>
): string | undefined {
  if (/^\d+$/.test(channelFilter)) return channelFilter
  const mapped = channelIdByName?.[channelFilter]
  return mapped === undefined ? undefined : String(mapped)
}

function channelRowIsBillable(
  models: PricingModel[],
  channelID: number
): boolean {
  return models.some((model) => {
    const price = findPriceByChannelID(model, String(channelID))
    if (!price) return false
    const quotaType =
      typeof price.quota_type === 'number' ? price.quota_type : 0
    return quotaType >= 0
  })
}

/**
 * 旧链接/旧 payload 里的展示名只能映射到一个渠道。同名渠道必须优先落到有
 * 可计费价格行的 ID，否则 needs_review / official_only 的同名渠道会遮蔽
 * 真正计费的渠道，卡片回落到全局价格。新 payload 的筛选值始终是 ID。
 */
export function buildChannelIdByName(
  models: PricingModel[],
  channels: PricingChannel[]
): Record<string, number> {
  const candidates = new Map<string, number[]>()
  for (const channel of channels) {
    const id = channel.id
    if (typeof id !== 'number' || id <= 0) continue
    const ids = candidates.get(channel.name) ?? []
    if (!ids.includes(id)) ids.push(id)
    candidates.set(channel.name, ids)
  }
  const result: Record<string, number> = {}
  for (const [name, ids] of candidates) {
    result[name] = ids.find((id) => channelRowIsBillable(models, id)) ?? ids[0]
  }
  return result
}

/**
 * Expand the all-channels view into ONE CARD PER CHANNEL.
 *
 * Product rule (2026-12-02): 官方价全局唯一，渠道价跟着渠道走，不同渠道的渠道价
 * 各自独立、不可比较. Each channel has its own purchase price, its own rule and
 * its own sale price; collapsing them into a single "lowest price" card both
 * hid the other channels and implied a comparison that must not happen.
 *
 * The card therefore carries the channel's own price plus the channel name, and
 * the official reference stays the single global `officialPrices` entry, so the
 * badge on every card is `该渠道售价 / 全局官方价`.
 */
function expandPerChannel(models: PricingModel[]): PricingModel[] {
  const expanded: PricingModel[] = []
  let expandedAny = false
  for (const model of models) {
    const byID = model.channel_prices_by_id
    if (!byID || Object.keys(byID).length === 0) {
      expanded.push(model)
      continue
    }
    // Stable order: by channel ID, so the card order never depends on object
    // key insertion order.
    const entries = Object.entries(byID).sort(
      ([a], [b]) => Number(a) - Number(b)
    )
    let modelExpanded = false
    for (const [rawChannelId, price] of entries) {
      const channelId = Number(rawChannelId)
      if (!Number.isInteger(channelId)) continue
      const merged = applyChannelPrice(model, price)
      merged.channel_price_name = price.name
      // A single card represents exactly one channel. The map key is the
      // authoritative stable ID; price.channel_id may be absent in legacy rows.
      merged.channel_ids = [channelId]
      merged.channels = price.name ? [price.name] : []
      expanded.push(merged)
      modelExpanded = true
    }
    if (!modelExpanded) expanded.push(model)
    else expandedAny = true
  }
  // Callers (and existing tests) rely on the aggregate view preserving the
  // original array identity when there is nothing to split per channel.
  return expandedAny ? expanded : models
}

/**
 * Select the price shown for one channel filter. The all-channels view expands
 * one card per channel (channels are isolated and their prices are never
 * compared); a specific channel filter shows that channel's own sale price but
 * keeps the globally resolved official basis.
 * `channelFilter` is a channel ID for new clients; legacy name values and the
 * optional name map are kept only as fallback for older payloads/bookmarks.
 */
export function applyChannelView(
  models: PricingModel[],
  channelFilter: string,
  officialPrices: OfficialPrices | undefined,
  allChannels: string,
  channelIdByName?: Record<string, number>
): { models: PricingModel[]; officialPrices: OfficialPrices } {
  if (channelFilter === allChannels) {
    return {
      models: expandPerChannel(models),
      officialPrices: officialPrices ?? {},
    }
  }
  const numericID = resolveNumericChannelID(channelFilter, channelIdByName)
  const official: OfficialPrices = { ...officialPrices }
  const viewed = models.map((model) => {
    const byID = numericID ? findPriceByChannelID(model, numericID) : undefined
    const legacyName = numericID ? byID?.name : channelFilter
    const channelPrice =
      byID ?? model.channel_prices?.[legacyName ?? channelFilter]
    if (!channelPrice) {
      if (model.channels?.includes(legacyName ?? channelFilter)) {
        return { ...model, channel_pricing_status: 'missing' }
      }
      return model
    }
    const merged = applyChannelPrice(model, channelPrice)
    // 官方分母全局唯一：切换渠道只换销售价，不允许渠道行覆盖全局官方价。
    // 同基准的渠道行仅补全局条目缺失的维度；全局价缺失时只有验证过的第一手
    // 快照可建基。这样 billing 缺失维度仍能回落到全局 ratio，卡片也不会因
    // 渠道行没有 create_cache 报价而丢掉 Cache Write 官方维度。
    const globalOfficial = officialPrices?.[model.model_name]
    const entry = officialEntry(channelPrice, globalOfficial, model.model_name)
    if (Object.keys(entry).length > 0) {
      official[model.model_name] = entry
    }
    return merged
  })
  return { models: viewed, officialPrices: official }
}

function applyChannelPrice(
  model: PricingModel,
  price: PricingChannelPrice
): PricingModel {
  const merged = { ...model }
  if (merged.channel_prices) delete merged.channel_prices
  if (price.status) merged.channel_pricing_status = price.status
  if (price.comparison_scope) {
    merged.price_comparison_scope = price.comparison_scope
  }
  // ②/③属于当前渠道行；切换渠道时必须同步替换，nil 则清掉上一渠道的残留。
  merged.card_original_price = price.card_original_price
  merged.channel_original_price = price.channel_original_price
  merged.card_original_tiers = price.card_original_tiers

  // official_only / needs_review rows carry no billable price. Keep the
  // catalogue price untouched and only surface the review status/basis.
  if (price.quota_type < 0) {
    // The sale price is not billable, so the top-level channel's official
    // basis must not be attributed to this row either. Clear it fail-closed.
    clearChannelOfficialBasis(merged)
    return merged
  }

  // A configured tiered expression is the channel's billable price. It must
  // win over any global expression and stay in the token bucket so the plaza's
  // token/request facets keep working.
  if (price.billing_expr) {
    merged.quota_type = 0
    merged.billing_mode = price.billing_mode || 'tiered_expr'
    merged.billing_expr = price.billing_expr
    merged.model_ratio = 0
    merged.model_price = 0
    merged.completion_ratio = 0
    merged.channel_internal_per_second_usd = undefined
    applyChannelOfficialBasis(merged, price, model.model_name)
    return merged
  }

  if (price.quota_type === 2) {
    merged.quota_type = 2
    merged.channel_internal_per_second_usd = price.per_second_usd
    merged.model_ratio = 0
    merged.model_price = 0
    merged.billing_expr = ''
    merged.billing_mode = ''
    applyChannelOfficialBasis(merged, price, model.model_name)
    return merged
  }
  if (price.quota_type === 3) {
    merged.quota_type = 3
    merged.model_ratio = 0
    merged.model_price = 0
    merged.billing_expr = ''
    merged.billing_mode = ''
    applyChannelOfficialBasis(merged, price, model.model_name)
    return merged
  }
  if (price.quota_type === 1) {
    merged.quota_type = 1
    merged.model_price = price.model_price ?? 0
    merged.model_ratio = 0
    merged.completion_ratio = 0
    merged.channel_internal_per_second_usd = undefined
    merged.billing_expr = ''
    merged.billing_mode = ''
    applyChannelOfficialBasis(merged, price, model.model_name)
    return merged
  }
  merged.quota_type = 0
  merged.model_ratio = price.model_ratio ?? 0
  merged.completion_ratio = price.completion_ratio ?? 1
  merged.model_price = 0
  merged.billing_expr = ''
  merged.billing_mode = ''
  merged.channel_internal_per_second_usd = undefined
  // A channel row overrides a dimension only when it actually carries one.
  // Billing (relay/helper/price.go) falls back to the global ratio for
  // cache/create_cache/audio whenever the channel price is nil, so replacing
  // those fields with `undefined` here made the card drop dimensions that are
  // still billable at the global rate (e.g. gemini-4-neon lost Audio Input,
  // gemini-3.6-flash lost Cache Write). Keep the model's global value when the
  // channel row omits the dimension. image_ratio is intentionally untouched:
  // billing never reads it from a channel row, so the global value always wins.
  if (finiteRatio(price.cache_ratio)) merged.cache_ratio = price.cache_ratio
  if (finiteRatio(price.create_cache_ratio)) {
    merged.create_cache_ratio = price.create_cache_ratio
  }
  if (finiteRatio(price.audio_ratio)) merged.audio_ratio = price.audio_ratio
  if (finiteRatio(price.audio_completion_ratio)) {
    merged.audio_completion_ratio = price.audio_completion_ratio
  }
  applyChannelOfficialBasis(merged, price, model.model_name)
  return merged
}

/**
 * Bind the per-second official basis to the selected channel row.
 *
 * The aggregated (all-channels) card keeps the cheapest comparable channel's
 * official basis in `channel_official_tiers` / `channel_official_per_second_usd`.
 * When the visitor filters to another channel, the sale price is replaced by
 * that row's billing_expr but these two official fields were left untouched,
 * so a single `base` tier from Uter-Router (id 1402) was rendered next to the
 * three resolution tiers of 优特-百炼 (id 1403) — mixing two channels and
 * producing a bogus markup (wan3.0-video, 2026-12-02). The official basis is
 * part of the same row as the sale price and must switch with it. Fail-closed:
 * a row with no official quote clears the stale basis instead of inheriting
 * an unrelated channel's price.
 */
function applyChannelOfficialBasis(
  merged: PricingModel,
  price: PricingChannelPrice,
  modelName: string
): void {
  // 角标会直接读取 channel_official_tiers / channel_official_per_second_usd。
  // 多档/按秒/表达式路径与 token 路径必须共用同一个当前官方价门禁：
  // 普通渠道报价、STALE 与 LAST_KNOWN_GOOD 均不得提供分母，也不能沿用
  // 顶层或上一渠道的值。
  if (!comparisonOfficialVerified(modelName, price)) {
    merged.channel_official_tiers = undefined
    merged.channel_official_per_second_usd = undefined
    return
  }
  const tiers = price.official_tiers
  if (Array.isArray(tiers) && tiers.length > 0) {
    merged.channel_official_tiers = tiers
  } else {
    merged.channel_official_tiers = undefined
  }
  if (
    typeof price.official_per_second_usd === 'number' &&
    Number.isFinite(price.official_per_second_usd) &&
    price.official_per_second_usd > 0
  ) {
    merged.channel_official_per_second_usd = price.official_per_second_usd
  } else {
    merged.channel_official_per_second_usd = undefined
  }
}

function clearChannelOfficialBasis(merged: PricingModel): void {
  merged.channel_official_tiers = undefined
  merged.channel_official_per_second_usd = undefined
}

const OFFICIAL_BASIS_TOLERANCE = 0.01

function hasOfficialEntry(
  entry?: Record<string, number>
): entry is Record<string, number> {
  return !!entry && Object.keys(entry).length > 0
}

function cloneOfficialEntry(
  entry: Record<string, number>
): Record<string, number> {
  return { ...entry }
}

// 同一模型切换渠道时，官方分母必须保持全局唯一。1% 容差只用于判断渠道行
// 与全局价是否同源，不能用来放宽覆盖规则。
function officialBasisWithinTolerance(
  entry: Record<string, number>,
  channelModelRatio?: number
): boolean {
  const base = entry.model_ratio
  if (!positiveRatio(base) || !positiveRatio(channelModelRatio)) return false
  return Math.abs(base - channelModelRatio) / base <= OFFICIAL_BASIS_TOLERANCE
}

function addPositiveOfficial(
  entry: Record<string, number>,
  key: string,
  value: number | undefined
): void {
  if (positiveRatio(value)) entry[key] = value
}

function officialEntryFromChannel(
  price: PricingChannelPrice
): Record<string, number> {
  const entry: Record<string, number> = {}
  if (positiveRatio(price.official_model_ratio)) {
    entry.model_ratio = price.official_model_ratio
    addPositiveOfficial(
      entry,
      'completion_ratio',
      price.official_completion_ratio
    )
    addPositiveOfficial(entry, 'cache_ratio', price.official_cache_ratio)
    addPositiveOfficial(
      entry,
      'create_cache_ratio',
      price.official_create_cache_ratio
    )
    addPositiveOfficial(entry, 'image_ratio', price.official_image_ratio)
    addPositiveOfficial(
      entry,
      'image_output_ratio',
      price.official_image_output_ratio
    )
    addPositiveOfficial(
      entry,
      'image_cache_ratio',
      price.official_image_cache_ratio
    )
    addPositiveOfficial(
      entry,
      'create_cache_1h_ratio',
      price.official_create_cache_1h_ratio
    )
    addPositiveOfficial(
      entry,
      'create_cache_12h_ratio',
      price.official_create_cache_12h_ratio
    )
    addPositiveOfficial(entry, 'audio_ratio', price.official_audio_ratio)
    addPositiveOfficial(
      entry,
      'audio_completion_ratio',
      price.official_audio_completion_ratio
    )
  }
  if (positiveRatio(price.official_model_price)) {
    entry.model_price = price.official_model_price
    // 按张计费同时支持 model_price（卡片）与 official_price_per_image（表格）；
    // 只有第一手官方快照才带 official_unit，普通渠道报价不得伪造按张官方价。
    if (price.official_unit?.toLowerCase() === 'per_image') {
      entry.official_price_per_image = price.official_model_price
    }
  }
  addPositiveOfficial(
    entry,
    'official_price_per_second',
    price.official_per_second_usd
  )
  return entry
}

function fillMissingOfficialDimensionsFromChannel(
  entry: Record<string, number>,
  price: PricingChannelPrice
): Record<string, number> {
  if (!officialBasisWithinTolerance(entry, price.official_model_ratio)) {
    return cloneOfficialEntry(entry)
  }
  const merged = cloneOfficialEntry(entry)
  const addMissing = (key: string, value: number | undefined): void => {
    if (positiveRatio(value) && merged[key] === undefined) merged[key] = value
  }
  addMissing('completion_ratio', price.official_completion_ratio)
  addMissing('cache_ratio', price.official_cache_ratio)
  addMissing('create_cache_ratio', price.official_create_cache_ratio)
  addMissing('image_ratio', price.official_image_ratio)
  addMissing('image_output_ratio', price.official_image_output_ratio)
  addMissing('image_cache_ratio', price.official_image_cache_ratio)
  addMissing('create_cache_1h_ratio', price.official_create_cache_1h_ratio)
  addMissing('create_cache_12h_ratio', price.official_create_cache_12h_ratio)
  addMissing('audio_ratio', price.official_audio_ratio)
  addMissing('audio_completion_ratio', price.official_audio_completion_ratio)
  return merged
}

const ALIBABA_OWNED_BAILIAN_PROVIDERS = new Set([
  'qwen',
  'qwen-domain-model',
  'wan',
  'happyhorse',
  'happyoyster',
])

const ALIBABA_OWNED_BAILIAN_MODEL_PREFIXES = [
  'qwen',
  'qwq',
  'qvq',
  'wan',
  'wanx',
  'tongyi',
  'happyhorse',
  'happyoyster',
]

function isBailianHelpCenterOfficialSource(source?: string): boolean {
  const value = (source ?? '').trim().toLowerCase()
  return (
    value === 'bailian-channel' ||
    value.includes('help.aliyun.com') ||
    value.includes('alibabacloud.com/help')
  )
}

// 与后端 model.IsAlibabaOwnedBailianModel 同构：有 provider 时以目录身份为准，
// 缺 provider 才按模型名前缀兜底；aliyun-bailian 是上游渠道名而非模型身份。
function isAlibabaOwnedBailianModel(
  modelName: string,
  provider: string
): boolean {
  const owner = (provider ?? '').trim().toLowerCase()
  if (owner !== '') {
    if (owner === 'aliyun-bailian') return false
    return ALIBABA_OWNED_BAILIAN_PROVIDERS.has(owner)
  }
  const name = (modelName ?? '').trim().toLowerCase()
  return ALIBABA_OWNED_BAILIAN_MODEL_PREFIXES.some((prefix) =>
    name.startsWith(prefix)
  )
}

// 与后端 model.OfficialPriceCurrentVerified +
// controller.comparisonOfficialVerified 同构。
// 缺失状态、未知状态、STALE 和 LAST_KNOWN_GOOD 一律不能作为当前官方价。
function comparisonOfficialVerified(
  modelName: string,
  price: PricingChannelPrice
): boolean {
  if (price.official_verified !== true) return false

  if (
    String(price.official_verification_status ?? '')
      .trim()
      .toUpperCase() !== 'VERIFIED'
  ) {
    return false
  }

  if (
    String(price.official_freshness_state ?? '')
      .trim()
      .toUpperCase() !== 'CURRENT_VERIFIED'
  ) {
    return false
  }

  if (
    isBailianHelpCenterOfficialSource(price.official_source) &&
    !isAlibabaOwnedBailianModel(modelName, price.name)
  ) {
    return false
  }

  return true
}

// 与后端 guardedOfficialEntryFromChannelPrice 同构：全局价存在时只允许同基准
// 补缺，绝不覆盖；全局价缺失时只有第一手验证快照可建基，普通渠道报价返回空
// map，让角标按 NOT_COMPARABLE 隐藏。
function officialEntry(
  price: PricingChannelPrice,
  global: Record<string, number> | undefined,
  modelName: string
): Record<string, number> {
  if (hasOfficialEntry(global)) {
    // 与后端 guardedOfficialEntryFromChannelPrice 同构：未验证渠道行不能
    // 给全局官方价补任何维度，即使 1% 容差内同基准。
    if (
      !comparisonOfficialVerified(modelName, price) ||
      !officialBasisWithinTolerance(global, price.official_model_ratio)
    ) {
      return cloneOfficialEntry(global)
    }
    return fillMissingOfficialDimensionsFromChannel(global, price)
  }
  if (!comparisonOfficialVerified(modelName, price)) return {}
  return officialEntryFromChannel(price)
}
