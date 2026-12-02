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
 * Select the price shown for one channel filter. The model list keeps the
 * cheapest comparable channel price for the all-channels view; a specific
 * channel must show its own configured price and official basis instead.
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
    return { models, officialPrices: officialPrices ?? {} }
  }
  const numericID = resolveNumericChannelID(channelFilter, channelIdByName)
  const official: OfficialPrices = { ...officialPrices }
  const viewed = models.map((model) => {
    const byID = numericID
      ? findPriceByChannelID(model, numericID)
      : undefined
    const legacyName = numericID ? byID?.name : channelFilter
    const channelPrice = byID ?? model.channel_prices?.[legacyName ?? channelFilter]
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
  if (price.comparison_scope) merged.price_comparison_scope = price.comparison_scope

  // official_only / needs_review rows carry no billable price. Keep the
  // catalogue price untouched and only surface the review status/basis.
  if (price.quota_type < 0) {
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
    return merged
  }

  if (price.quota_type === 2) {
    merged.quota_type = 2
    merged.channel_internal_per_second_usd = price.per_second_usd
    merged.model_ratio = 0
    merged.model_price = 0
    merged.billing_expr = ''
    merged.billing_mode = ''
    return merged
  }
  if (price.quota_type === 3) {
    merged.quota_type = 3
    merged.model_ratio = 0
    merged.model_price = 0
    merged.billing_expr = ''
    merged.billing_mode = ''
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
  return merged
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
  }
  if (positiveRatio(price.official_per_second_usd)) {
    entry.official_price_per_second = price.official_per_second_usd
  }
  return entry
}
