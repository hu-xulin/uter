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
import type { DiscountInfo } from './price'
import type { PricingComparisonResult } from '../types'

export type ShadowBadgeComparison = {
  verdict: 'match' | 'mismatch' | 'skipped'
  reason: string
  localRatio: number | null
  backendRatio: number | null
}

function roundedRatio(ratio: number | null): number | null {
  if (ratio == null || !Number.isFinite(ratio)) return null
  return Math.round(ratio * 100) / 100
}

/**
 * 影子阶段只比较角标倍数（展示口径两位小数），不修改渲染结果。
 * 后端标记 NOT_COMPARABLE 时记为 skipped：这类表达式尚未被后端独立归因，
 * 不能把「后端明确拒绝比价」当成一次通过，也不能误报为价格差异。
 */
export function compareShadowBadge(
  local: DiscountInfo,
  backend: PricingComparisonResult
): ShadowBadgeComparison {
  const localRatio = roundedRatio(local.ratio)
  if (backend.badge?.basis === 'NOT_COMPARABLE' || !backend.badge?.visible) {
    return {
      verdict: 'skipped',
      reason: backend.badge?.basis || 'NOT_COMPARABLE',
      localRatio,
      backendRatio: null,
    }
  }
  const parsed = Number(backend.badge.ratio)
  const backendRatio = roundedRatio(Number.isFinite(parsed) ? parsed : null)
  const verdict = localRatio === backendRatio ? 'match' : 'mismatch'
  return {
    verdict,
    reason: verdict === 'match' ? backend.badge.basis || 'MATCH' : 'BADGE_RATIO_DIFFERS',
    localRatio,
    backendRatio,
  }
}

/** 影子比对只在开发环境且用户显式开启时运行，避免给访客增加无谓请求。 */
export function comparisonShadowEnabled(): boolean {
  if (!import.meta.env.DEV || typeof window === 'undefined') return false
  try {
    return window.localStorage.getItem('uter.pricing.comparisonShadow') === '1'
  } catch {
    return false
  }
}

export function comparisonChannelID(model: {
  channel_ids?: number[]
  channel_prices_by_id?: Record<string, unknown>
}): number | undefined {
  const first = model.channel_ids?.find((id) => Number.isInteger(id) && id > 0)
  if (first) return first
  const key = Object.keys(model.channel_prices_by_id || {}).find((id) =>
    /^\d+$/.test(id)
  )
  return key ? Number(key) : undefined
}
