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
  ChannelOfficialPricingTier,
  ChannelOfficialPricingView,
} from '../types'

/**
 * Resolve the price tier a channel-management view may display as the
 * upstream official/reference price.
 *
 * `channel_price_tiers` is the upstream channel quote, not the vendor list
 * price. Bailian publishes vendor list prices only for Alibaba-owned models;
 * third-party models resold by Bailian publish a channel price and must leave
 * `tiers` empty. Never fall back to `channel_price_tiers` here.
 */
export function resolveOfficialDisplayTier(
  official: ChannelOfficialPricingView | undefined | null
): ChannelOfficialPricingTier | undefined {
  if (!official) return undefined
  return official.tiers?.[0]
}

type PerUnitTier = Pick<ChannelOfficialPricingTier, 'unit'> & {
  per_unit_usd?: number
  raw_components?: Array<{ normalized_usd?: number }>
}

/**
 * Resolve the per-second / per-image / per-call / per-minute amount a preview
 * table may display.
 *
 * Multi-resolution catalog rows (video 720P/1080P, image 1K/2K) keep their
 * authoritative amount in `raw_components[].normalized_usd` after the sync
 * clears `per_unit_usd` when more than one resolution is present. Reading only
 * `per_unit_usd` therefore renders a valid catalog price as "— · per second".
 * This is a display-only fallback over already-normalized data: it never
 * touches the billable internal price or the needs_review gate.
 */
export function resolveDisplayPerUnitUSD(
  tier: PerUnitTier | undefined | null
): number | undefined {
  if (!tier) return undefined
  if (
    typeof tier.per_unit_usd === 'number' &&
    Number.isFinite(tier.per_unit_usd)
  ) {
    return tier.per_unit_usd
  }
  const components = tier.raw_components ?? []
  for (const component of components) {
    if (
      typeof component.normalized_usd === 'number' &&
      Number.isFinite(component.normalized_usd) &&
      component.normalized_usd > 0
    ) {
      return component.normalized_usd
    }
  }
  return undefined
}

/** True when the tier uses one of the flat per-unit billing dimensions. */
export function isPerUnitTier(tier: PerUnitTier | undefined | null): boolean {
  if (!tier) return false
  return (
    tier.unit === 'per_call' ||
    tier.unit === 'per_second' ||
    tier.unit === 'per_minute' ||
    tier.unit === 'per_image'
  )
}
