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
import type { PricingChannelPrice, PricingModel } from '../types'

export type OfficialPrices = Record<string, Record<string, number>>

// Numeric type guard: `Number.isFinite` alone does not narrow
// `number | undefined`, which would fail assignment to a `number` field.
function finiteRatio(value: number | undefined): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

// Official reference prices are only meaningful when strictly positive: the
// plaza's getOfficialPresetTokenUSD treats model_ratio <= 0 as "no official
// basis" and would drop the whole official column. Preserve that contract.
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
 * compared); a specific channel filter shows that channel's own configured
 * price and official basis.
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
    // The official basis belongs to the same channel row as the sale price.
    // Skipping this for tiered expressions made the card compare a discounted
    // channel expression against an unrelated public catalogue price.
    // Merge onto the model's global official basis instead of replacing it:
    // billing falls back to the global ratio for any dimension the channel row
    // does not carry, so the reference row must keep those dimensions too or
    // the card silently drops them (e.g. a channel with no create_cache quote
    // made the Cache Write dimension disappear).
    const globalOfficial = officialPrices?.[model.model_name]
    const entry = officialEntry(channelPrice, globalOfficial)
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
    applyChannelOfficialBasis(merged, price)
    return merged
  }

  if (price.quota_type === 2) {
    merged.quota_type = 2
    merged.channel_internal_per_second_usd = price.per_second_usd
    merged.model_ratio = 0
    merged.model_price = 0
    merged.billing_expr = ''
    merged.billing_mode = ''
    applyChannelOfficialBasis(merged, price)
    return merged
  }
  if (price.quota_type === 3) {
    merged.quota_type = 3
    merged.model_ratio = 0
    merged.model_price = 0
    merged.billing_expr = ''
    merged.billing_mode = ''
    applyChannelOfficialBasis(merged, price)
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
    applyChannelOfficialBasis(merged, price)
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
  applyChannelOfficialBasis(merged, price)
  return merged
}

/**
 * Bind the per-second official basis to the selected channel row.
 *
 * The aggregated (all-channels) card keeps the cheapest comparable channel's
 * official basis in `channel_official_tiers` / `channel_official_per_second_usd`.
 * When the visitor filters to another channel, the sale price is replaced by
 * that row's billing_expr but these two official fields were left untouched,
 * so a single `base` tier from Uter Route (id 1402) was rendered next to the
 * three resolution tiers of 优特-百炼 (id 1403) — mixing two channels and
 * producing a bogus markup (wan3.0-video, 2026-12-02). The official basis is
 * part of the same row as the sale price and must switch with it. Fail-closed:
 * a row with no official quote clears the stale basis instead of inheriting
 * an unrelated channel's price.
 */
function applyChannelOfficialBasis(
  merged: PricingModel,
  price: PricingChannelPrice
): void {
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

function officialEntry(
  price: PricingChannelPrice,
  global?: Record<string, number>
): Record<string, number> {
  // Start from the model's global official basis and overlay the channel's own
  // reference prices dimension by dimension. Replacing the whole basis with a
  // fresh object that fills omitted dimensions with `0` made the official
  // column drop those dimensions (0 is filtered out by ratioOf in price.ts).
  // Billing compares against the global reference whenever a dimension is
  // absent from the channel quote, so the reference row must keep them.
  const entry: Record<string, number> = { ...global }
  if (positiveRatio(price.official_model_ratio)) {
    entry.model_ratio = price.official_model_ratio
    if (finiteRatio(price.official_completion_ratio)) {
      entry.completion_ratio = price.official_completion_ratio
    }
    if (finiteRatio(price.official_cache_ratio)) {
      entry.cache_ratio = price.official_cache_ratio
    }
    if (finiteRatio(price.official_create_cache_ratio)) {
      entry.create_cache_ratio = price.official_create_cache_ratio
    }
    // Visual/long-cache/audio dimensions of the tiered expression must travel
    // with the same channel basis. The preset catalogues do not carry these
    // ratios, so without this overlay the card showed a complete Uter price
    // but a "-" official price and no discount badge for img_o/cc1h/audio.
    if (finiteRatio(price.official_image_ratio)) {
      entry.image_ratio = price.official_image_ratio
    }
    if (finiteRatio(price.official_image_output_ratio)) {
      entry.image_output_ratio = price.official_image_output_ratio
    }
    if (finiteRatio(price.official_image_cache_ratio)) {
      entry.image_cache_ratio = price.official_image_cache_ratio
    }
    if (finiteRatio(price.official_create_cache_1h_ratio)) {
      entry.create_cache_1h_ratio = price.official_create_cache_1h_ratio
    }
    if (finiteRatio(price.official_create_cache_12h_ratio)) {
      entry.create_cache_12h_ratio = price.official_create_cache_12h_ratio
    }
    if (finiteRatio(price.official_audio_ratio)) {
      entry.audio_ratio = price.official_audio_ratio
    }
    if (finiteRatio(price.official_audio_completion_ratio)) {
      entry.audio_completion_ratio = price.official_audio_completion_ratio
    }
  }
  if (positiveRatio(price.official_model_price)) {
    entry.model_price = price.official_model_price
    // 按张计费同时支持 model_price（卡片）与 official_price_per_image（表格）；
    // 只有第一手官方快照才带 official_unit，普通渠道报价不得伪造按张官方价。
    if (price.official_unit?.toLowerCase() === 'per_image') {
      entry.official_price_per_image = price.official_model_price
    }
  }
  if (positiveRatio(price.official_per_second_usd)) {
    entry.official_price_per_second = price.official_per_second_usd
  }
  return entry
}
