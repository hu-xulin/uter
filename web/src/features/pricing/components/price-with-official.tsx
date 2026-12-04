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
import { memo } from 'react'
import { useTranslation } from 'react-i18next'

import { cn } from '@/lib/utils'

import { DEFAULT_TOKEN_UNIT } from '../constants'
import { getDisplayGroupRatio } from '../lib/model-helpers'
import {
  formatOfficialPrice,
  formatOfficialRequestPrice,
  formatPrice,
  formatRequestPrice,
  formatUSDRequestPrice,
  formatUSDTokenPrice,
  getMarkupMultiplier,
  getOfficialPresetRequestUSD,
  getOfficialPresetTokenUSD,
  getTokenPriceUSD,
} from '../lib/price'
import type { PricingModel, PriceType, TokenUnit } from '../types'

export type PriceMetricOfficialProps = {
  model: PricingModel
  type: PriceType | 'request'
  label: string
  unit: string
  tokenUnit?: TokenUnit
  showRechargePrice?: boolean
  priceRate?: number
  usdExchangeRate?: number
  selectedGroup?: string
  /**
   * Official preset ratio entry (官方价格) for this model from the selected
   * pricing preset. The platform's own price data may carry an admin-applied
   * discount, so the official reference must derive from the preset's ratio
   * fields — never from the platform's own prices.
   */
  officialPreset?: Record<string, number>
  className?: string
}

// 方案 §13.3：官方价卡片必须显示来源状态与生效时间。状态来自价格证据链，
// 未知值一律按「未验证」展示，禁止把空状态当成已验证。
const OFFICIAL_STATUS_KEYS: Record<string, string> = {
  VERIFIED: 'Verified',
  NEEDS_REVIEW: 'Needs review',
  STALE: 'Stale',
  UNVERIFIED: 'Unverified',
}

function officialStatusLabel(t: (key: string) => string, raw?: string): string {
  const key = OFFICIAL_STATUS_KEYS[String(raw ?? '').toUpperCase()]
  return key ? t(key) : t('Unverified')
}

function officialEffectiveDate(t: (key: string) => string, from?: number): string {
  if (!from || !Number.isFinite(from) || from <= 0) return ''
  const date = new Date(from * 1000)
  if (Number.isNaN(date.getTime())) return ''
  return `${t('Effective from')} ${date.toLocaleDateString()}`
}

/**
 * Renders a single price metric with both the viewer's actual (discounted)
 * price and the official list price as a reference line.
 *
 * When `officialPreset` is provided (preset official price), the discount is
 * computed against that preset price; otherwise it falls back to the standard
 * list price (group_ratio = 1). When the viewer's effective price is lower
 * than the official price, the official price is struck through and a
 * "Save X%" badge is shown.
 */
export const PriceMetricOfficial = memo(function PriceMetricOfficial(
  props: PriceMetricOfficialProps
) {
  const { t } = useTranslation()
  const tokenUnit = props.tokenUnit ?? DEFAULT_TOKEN_UNIT

  const current =
    props.type === 'request'
      ? formatRequestPrice(
          props.model,
          props.showRechargePrice,
          props.priceRate,
          props.usdExchangeRate,
          props.selectedGroup
        )
      : formatPrice(
          props.model,
          props.type,
          tokenUnit,
          props.showRechargePrice,
          props.priceRate,
          props.usdExchangeRate,
          props.selectedGroup
        )

  const displayRatio = getDisplayGroupRatio(props.model, props.selectedGroup)
  const presetUSD =
    props.type === 'request'
      ? getOfficialPresetRequestUSD(props.officialPreset)
      : getOfficialPresetTokenUSD(props.officialPreset, props.type)
  const hasPresetUSD = Number.isFinite(presetUSD)
  // 官方价来源唯一：preset 有该模型条目却缺这个维度时，官方价无从比较。
  // 过去这里回落成「平台自己 ratio=1 的价」，把已打折的平台价冒充官方价，
  // 渲染出 $2.1/$2.1「与官方同价」和虚假折扣。缺维度必须显示 "-"。
  // 仅当**整个模型都没有 preset 条目**时才沿用 ratio=1 的平台价回退。
  const hasPresetEntry = props.officialPreset !== undefined
  const officialComparable = hasPresetUSD || !hasPresetEntry

  const uterVal =
    props.type === 'request'
      ? (props.model.model_price || 0) * displayRatio
      : getTokenPriceUSD(props.model, props.type, displayRatio)
  const fallbackOfficialVal =
    props.type === 'request'
      ? props.model.model_price || 0
      : getTokenPriceUSD(props.model, props.type, 1)
  const officialVal = hasPresetUSD ? presetUSD : fallbackOfficialVal
  const isDiscount =
    officialComparable &&
    Number.isFinite(uterVal) &&
    Number.isFinite(officialVal) &&
    officialVal > 0 &&
    uterVal < officialVal - 1e-12
  const discountPercent = isDiscount
    ? Math.round((1 - uterVal / officialVal) * 100)
    : 0
  // 溢价：Uter 价高于官方价时给 `x1.05`，与模型名后的角标同口径。
  // 缺维度时不可比价，不得拿平台价当官方价算出虚假溢价。
  const markup = officialComparable
    ? getMarkupMultiplier(uterVal, officialVal)
    : null

  const presetOfficialText =
    props.type === 'request'
      ? formatUSDRequestPrice(
          presetUSD,
          props.showRechargePrice,
          props.priceRate,
          props.usdExchangeRate
        )
      : formatUSDTokenPrice(
          presetUSD,
          tokenUnit,
          props.showRechargePrice,
          props.priceRate,
          props.usdExchangeRate
        )
  const fallbackOfficialText =
    props.type === 'request'
      ? formatOfficialRequestPrice(
          props.model,
          props.showRechargePrice,
          props.priceRate,
          props.usdExchangeRate
        )
      : formatOfficialPrice(
          props.model,
          props.type,
          tokenUnit,
          props.showRechargePrice,
          props.priceRate,
          props.usdExchangeRate
        )
  let official = fallbackOfficialText
  if (hasPresetUSD) {
    official = presetOfficialText
  } else if (hasPresetEntry) {
    official = '-'
  }

  return (
    <div className={cn('flex min-w-0 flex-col gap-1', props.className)}>
      <span className='text-muted-foreground text-sm'>{props.label}</span>
      <span className='flex flex-wrap items-baseline gap-x-1 text-sm font-semibold tabular-nums'>
        <span>{current}</span>
        <span className='text-muted-foreground text-sm font-normal whitespace-nowrap'>
          {' '}
          {props.unit}
        </span>
        {isDiscount && (
          <span className='text-success-soft-foreground text-sm font-bold'>
            · -{discountPercent}%
          </span>
        )}
        {markup != null && (
          <span
            className='text-warning-soft-foreground text-sm font-bold'
            title={`+${Math.round((markup - 1) * 100)}%`}
          >
            · x{markup}
          </span>
        )}
      </span>
      <span className='text-muted-foreground text-sm tabular-nums'>
        {t('Official')}:{' '}
        {/* 官方价行始终划线：officialComparable 已保证官方价有效且可比
            （缺维度时为 false、official 显示 '-'），与折扣方向无关。 */}
        <span
          className={cn(officialComparable && 'line-through')}
        >
          {official}
        </span>{' '}
        {props.unit}
      </span>
      {officialComparable && official !== '-' && (
        <span className='text-muted-foreground text-xs' data-testid='official-price-meta'>
          {t('Official price status')}: {officialStatusLabel(t, props.model.channel_official_verification_status)}
          {props.model.channel_official_freshness_state === 'LAST_KNOWN_GOOD'
            ? ` · ${t('Last known good')}`
            : props.model.channel_official_freshness_state === 'STALE'
              ? ` · ${t('Stale')}`
              : ''}
          {(() => {
            const effective = officialEffectiveDate(t, props.model.channel_official_effective_from)
            return effective ? ` · ${effective}` : ''
          })()}
        </span>
      )}
    </div>
  )
})
