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
import { api } from '@/lib/api'

import type { PricingComparisonResult, PricingData } from './types'

// ----------------------------------------------------------------------------
// Pricing APIs
// ----------------------------------------------------------------------------

// Get model pricing data
export async function getPricing(): Promise<PricingData> {
  const res = await api.get('/api/pricing')
  return res.data
}

export type GetPricingComparisonParams = {
  model: string
  channelId?: number
  group?: string
  dimension?: string
  at?: Date
}

/** 后端唯一比较结果；影子阶段前端仍用本地算法渲染，只消费此结果做比对。 */
export async function getPricingComparison(
  params: GetPricingComparisonParams
): Promise<PricingComparisonResult> {
  const query = new URLSearchParams({ model: params.model })
  if (params.channelId && params.channelId > 0) {
    query.set('channel_id', String(params.channelId))
  }
  if (params.group) query.set('group', params.group)
  if (params.dimension) query.set('dimension', params.dimension)
  if (params.at) query.set('at', params.at.toISOString())
  const res = await api.get(`/api/pricing/comparison?${query.toString()}`)
  return res.data?.data
}

export type PricingComparisonShadowReport = {
  model: string
  channel_id?: number
  group: string
  verdict: 'match' | 'mismatch' | 'skipped'
  // 方案 §8.1：比例按十进制字符串序列化，避免 JSON number 的浮点近似。
  local_ratio: string | null
  backend_ratio: string | null
  reason: string
  observed_at: number
}

/** 阶段一影子比对结论上报：只记录差异供阶段二判据使用，不改变展示结果。 */
export async function reportPricingComparisonShadow(
  report: PricingComparisonShadowReport
): Promise<boolean> {
  const res = await api.post('/api/pricing/comparison/shadow', report)
  return res.data?.success === true
}

// Full locale copies are deliberately split out of the first response: the
// plaza only needs the visitor's single localized description to paint, and a
// language switch can hydrate the rest without refetching every price.
export async function getPricingDescriptions(): Promise<
  Record<string, Record<string, string>>
> {
  const res = await api.get('/api/pricing/descriptions')
  if (!res.data?.success) return {}
  return res.data.data ?? {}
}
