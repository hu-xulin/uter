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
import {
  backendDiscountPercent,
  backendMarkupText,
  backendRatioTitle,
  backendVerifiedDimensionRatio,
} from '../lib/backend-comparison'
import {
  formatOfficialPrice,
  formatOfficialRequestPrice,
  formatPrice,
  formatRequestPrice,
  formatUSDRequestPrice,
  formatUSDTokenPrice,
  getOfficialPresetRequestUSD,
  getOfficialPresetTokenUSD,
} from '../lib/price'
import type {
  PricingComparisonResult,
  PricingModel,
  PriceType,
  TokenUnit,
} from '../types'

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
  /** 后端统一比较结果；价格行折扣/溢价只从它读取，禁止本地重算。 */
  comparison?: PricingComparisonResult
  /** Show verification/freshness metadata; compact table cells should opt out. */
  showOfficialMeta?: boolean
  /** Render only one side when the caller splits official and Uter prices. */
  side?: 'both' | 'uter' | 'official'
  /**
   * The caller declares the unit once in the column header, so this metric must
   * not repeat it beside the value (nor on the `Original:` line).
   */
  hideUnit?: boolean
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

function officialEffectiveDate(
  t: (key: string) => string,
  from?: number
): string {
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

  const presetUSD =
    props.type === 'request'
      ? getOfficialPresetRequestUSD(props.officialPreset)
      : getOfficialPresetTokenUSD(props.officialPreset, props.type)
  const hasPresetUSD = Number.isFinite(presetUSD)
  // 官方价来源唯一：preset 有该模型条目却缺这个维度时，官方价无从比较。
  // 缺维度必须显示 "-"，不能拿平台自己 ratio=1 的价冒充官方价。
  // 仅当整个模型都没有 preset 条目时才沿用 ratio=1 的平台价回退。
  const hasPresetEntry = props.officialPreset !== undefined
  const officialComparable = hasPresetUSD || !hasPresetEntry

  // 折扣/溢价只消费后端统一比较结果；API 失败、NOT_COMPARABLE 或未验证
  // 维度一律没有 ratio，价格行保持静默，不再存在第二套本地算法。
  const comparisonRatio = backendVerifiedDimensionRatio(
    props.comparison,
    props.type
  )
  const discountPercent = backendDiscountPercent(comparisonRatio)
  const markup = backendMarkupText(comparisonRatio)
  const freshnessState = props.model.channel_official_freshness_state
  let freshnessLabel = ''
  if (freshnessState === 'LAST_KNOWN_GOOD') {
    freshnessLabel = ` · ${t('Last known good')}`
  } else if (freshnessState === 'STALE') {
    freshnessLabel = ` · ${t('Stale')}`
  }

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

  if (props.side === 'official') {
    return (
      <div className={cn('flex min-w-0 flex-col gap-1', props.className)}>
        <span className='text-muted-foreground text-sm'>{props.label}</span>
        <span className='flex flex-wrap items-baseline gap-x-1 text-sm font-semibold tabular-nums'>
          <span data-testid='official-price-value'>{official}</span>
          {!props.hideUnit && (
            <span className='text-muted-foreground text-sm font-normal whitespace-nowrap'>
              {' '}
              {props.unit}
            </span>
          )}
        </span>
      </div>
    )
  }

  if (props.side === 'uter') {
    return (
      <div className={cn('flex min-w-0 flex-col gap-1', props.className)}>
        <span className='text-muted-foreground text-sm'>{props.label}</span>
        <span className='flex flex-wrap items-baseline gap-x-1 text-sm font-semibold tabular-nums'>
          <span>{current}</span>
          {!props.hideUnit && (
            <span className='text-muted-foreground text-sm font-normal whitespace-nowrap'>
              {' '}
              {props.unit}
            </span>
          )}
          {discountPercent != null && (
            <span className='text-success-soft-foreground text-sm font-bold'>
              · -{discountPercent}%
            </span>
          )}
          {markup != null && (
            <span
              className='text-warning-soft-foreground text-sm font-bold'
              title={backendRatioTitle(comparisonRatio) ?? undefined}
            >
              · x{markup}
            </span>
          )}
        </span>
      </div>
    )
  }

  return (
    <div className={cn('flex min-w-0 flex-col gap-1', props.className)}>
      <span className='text-muted-foreground text-sm'>{props.label}</span>
      <span className='flex flex-wrap items-baseline gap-x-1 text-sm font-semibold tabular-nums'>
        <span>{current}</span>
        {!props.hideUnit && (
          <span className='text-muted-foreground text-sm font-normal whitespace-nowrap'>
            {' '}
            {props.unit}
          </span>
        )}
        {discountPercent != null && (
          <span className='text-success-soft-foreground text-sm font-bold'>
            · -{discountPercent}%
          </span>
        )}
        {markup != null && (
          <span
            className='text-warning-soft-foreground text-sm font-bold'
            title={backendRatioTitle(comparisonRatio) ?? undefined}
          >
            · x{markup}
          </span>
        )}
      </span>
      <span className='text-muted-foreground text-sm tabular-nums'>
        {t('Pricing short original')}:{' '}
        {/* 官方价行始终划线：officialComparable 已保证官方价有效且可比
            （缺维度时为 false、official 显示 '-'），与折扣方向无关。 */}
        <span
          data-testid='official-price-value'
          className={cn(officialComparable && 'line-through')}
        >
          {official}
        </span>
        {!props.hideUnit && <> {props.unit}</>}
      </span>
      {props.showOfficialMeta !== false &&
        officialComparable &&
        official !== '-' && (
          <span
            className='text-muted-foreground text-xs'
            data-testid='official-price-meta'
          >
            {t('Official price status')}:{' '}
            {officialStatusLabel(
              t,
              props.model.channel_official_verification_status
            )}
            {freshnessLabel}
            {(() => {
              const effective = officialEffectiveDate(
                t,
                props.model.channel_official_effective_from
              )
              return effective ? ` · ${effective}` : ''
            })()}
          </span>
        )}
    </div>
  )
})
