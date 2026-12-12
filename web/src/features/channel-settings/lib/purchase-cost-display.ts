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
import type { ChannelPurchaseCostView } from '../types'

/**
 * 采购价（⑤ 优特进价）展示契约的唯一实现。
 *
 * 创建渠道的价格预览与编辑渠道的逐模型明细必须同构：两处都调用
 * `formatPurchaseCost`，不允许各自维护一套格式化，否则同一个模型的
 * 采购价会在两个界面显示成不同数值。
 *
 * 优特进价由「④渠道售价 × 充值成本率」得出，后端按 `(base) * ratio`
 * 形式下发 billing_expr。表达式系数不是价格身份，所以这里优先读档位表
 * 首档或各计费模式的具体金额；全部缺失时按「未配置」展示，绝不用表达式
 * 系数或渠道售价回填成看起来有价格。
 */
export type PurchasePricingLike = NonNullable<
  ChannelPurchaseCostView['pricing']
>

function formatUsd(value: number | undefined): string {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  return `$${value.toFixed(value > 0 && value < 0.01 ? 6 : 4)}`
}

function unitLabel(unit: string, t: (key: string) => string): string {
  switch (unit) {
    case 'per_call':
      return t('Per call')
    case 'per_image':
      return t('Per image')
    case 'per_second':
      return t('Per second')
    case 'per_minute':
      return t('Per minute')
    case 'per_1m_token':
    case 'per_1m_tokens':
      return t('Per 1M tokens')
    default:
      return unit
  }
}

type TokenPriceLike = {
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  create_cache_per_million_usd?: number
  image_input_per_million_usd?: number
  image_output_per_million_usd?: number
  image_cache_per_million_usd?: number
  audio_input_per_million_usd?: number
  audio_output_per_million_usd?: number
}

/**
 * token 计价单元格：input / output 固定展示，只有后端实际下发额外维度
 * 时才追加，避免把「上游没报价」伪装成有价。
 */
function tokenPriceLabel(
  tier: TokenPriceLike,
  t: (key: string) => string
): string {
  const base = `${formatUsd(tier.input_per_million_usd)} / ${formatUsd(tier.output_per_million_usd)}`
  const extras: string[] = []
  const add = (label: string, value: number | undefined) => {
    if (typeof value === 'number' && Number.isFinite(value)) {
      extras.push(`${label} ${formatUsd(value)}`)
    }
  }
  add(t('Cache Read'), tier.cache_per_million_usd)
  add(t('Cache Write'), tier.create_cache_per_million_usd)
  add(t('Image input'), tier.image_input_per_million_usd)
  add(t('Image output'), tier.image_output_per_million_usd)
  add(t('Image cache'), tier.image_cache_per_million_usd)
  add(t('Audio input'), tier.audio_input_per_million_usd)
  add(t('Audio output'), tier.audio_output_per_million_usd)
  return extras.length > 0 ? `${base} · ${extras.join(' · ')}` : base
}

export function formatPurchaseCost(
  purchase: { pricing?: PurchasePricingLike } | undefined,
  t: (key: string) => string
): string {
  const pricing = purchase?.pricing
  if (!pricing) return t('Not configured')

  const unitAmount = (value: number | undefined, unit: string) =>
    typeof value === 'number' && Number.isFinite(value)
      ? `${formatUsd(value)} · ${unitLabel(unit, t)}`
      : undefined

  const tier = pricing.tiers?.[0]
  if (tier) {
    if (
      tier.unit === 'per_call' ||
      tier.unit === 'per_second' ||
      tier.unit === 'per_minute' ||
      tier.unit === 'per_image'
    ) {
      const amount =
        typeof tier.per_unit_usd === 'number' &&
        Number.isFinite(tier.per_unit_usd)
          ? tier.per_unit_usd
          : undefined
      return amount == null
        ? t('Not configured')
        : `${formatUsd(amount)} · ${unitLabel(tier.unit, t)}`
    }
    return tokenPriceLabel(tier, t)
  }

  const perSecond = unitAmount(pricing.per_second_usd, 'per_second')
  if (perSecond) return perSecond
  const perCall = unitAmount(pricing.per_call_usd, 'per_call')
  if (perCall) return perCall
  const perMinute = unitAmount(pricing.per_minute_usd, 'per_minute')
  if (perMinute) return perMinute

  if (
    pricing.input_per_million_usd == null &&
    pricing.output_per_million_usd == null
  ) {
    return t('Not configured')
  }
  return `${formatUsd(pricing.input_per_million_usd)} / ${formatUsd(pricing.output_per_million_usd)}`
}
