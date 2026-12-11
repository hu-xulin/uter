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
import { pricingRowIdentityKey } from '../lib/model-mapping-validation'
import type { ChannelModelPricingRecord } from '../types'

/** 记录级身份：同名的不同 Provider / Region / Deployment / 上游分组是不同价格记录。 */
export function channelModelPricingIdentityKey(
  item: ChannelModelPricingRecord
): string {
  return pricingRowIdentityKey(item)
}

/**
 * 批量定价预览回传版本键，字段顺序必须与后端
 * `service/channel_batch_pricing.go#batchPricingIdentityKey` 完全一致。
 * Uter-Router 同模型每个上游分组都有独立价格行，漏掉 condition_key 会让
 * 多组版本互相覆盖，Apply 时误校验到另一组的旧版本。
 */
export function channelBatchPricingVersionKey(item: {
  model_name: string
  provider?: string
  region?: string
  deployment_id?: string
  condition_key?: string
}): string {
  return [
    item.model_name,
    item.provider ?? '',
    item.region ?? '',
    item.deployment_id ?? '',
    item.condition_key ?? '',
  ].join('|')
}

/** 按完整价格身份统计，禁止把同名模型的多个身份合并成一个状态。 */
export function summarizePricingByIdentity(
  items: ChannelModelPricingRecord[]
): { total: number; configured: number; review: number; officialOnly: number } {
  const rank = (status: string) => {
    if (status === 'needs_review') return 2
    if (status === 'configured') return 1
    return 0
  }
  const byIdentity = new Map<string, string>()
  for (const item of items) {
    const key = channelModelPricingIdentityKey(item)
    const previous = byIdentity.get(key)
    if (previous === undefined || rank(item.pricing_status) > rank(previous)) {
      byIdentity.set(key, item.pricing_status)
    }
  }
  let configured = 0
  let review = 0
  for (const status of byIdentity.values()) {
    if (status === 'configured') configured++
    else if (status === 'needs_review') review++
  }
  return {
    total: byIdentity.size,
    configured,
    review,
    officialOnly: byIdentity.size - configured - review,
  }
}
