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
import { useMemo, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { cn } from '@/lib/utils'

import { DEFAULT_TOKEN_UNIT } from '../constants'
import { useBillingTime } from '../hooks/use-billing-time'
import { usePricingComparisonResult } from '../hooks/use-pricing-comparison-hooks'
import { usePriceUnitCaption } from '../hooks/use-price-unit-caption'
import {
  backendDiscountPercent,
  backendMarkupText,
  backendRatioTitle,
  backendVerifiedDimensionRatio,
  backendVerifiedVariableRatio,
} from '../lib/backend-comparison'
import {
  getDynamicDisplayGroupRatio,
  getDynamicPriceUnitLabelKey,
  getDynamicPricingSummary,
  isUnconfiguredTaskUsageModel,
} from '../lib/dynamic-price'
import { isTokenBasedModel } from '../lib/model-helpers'
import {
  formatDisplayPriceNumber,
  getOfficialPresetTokenUSD,
} from '../lib/price'
import { taskUsageUnitLabel } from '../lib/task-price-display'
import type { PricingModel, PriceType, TokenUnit } from '../types'
import { PriceMetricOfficial } from './price-with-official'

export type ModelPriceCellOptions = {
  tokenUnit?: TokenUnit
  priceRate?: number
  usdExchangeRate?: number
  showRechargePrice?: boolean
  selectedGroup?: string
  /** Per-model official reference ratios from the selected preset. */
  officialPrices?: Record<string, Record<string, number>>
  /**
   * Official preset USD prices keyed by visual variable (`p`, `c`, `cr`, ...).
   * When provided, dynamic (expression) pricing renders the Uter/official
   * columns dimension by dimension instead of the group-ratio footnote.
   */
  officialPricesByVariable?: Record<string, number | null>
  /**
   * Comparison layout when official preset prices are available:
   * - 'stacked' (default): each dimension is a column with the official
   *   price rendered underneath the Uter price (table cells).
   * - 'rows': a Uter price row above an aligned official price row
   *   (current-billing summary).
   */
  layout?: 'stacked' | 'rows'
  /**
   * Which side of the official/Uter comparison to render. Model management
   * splits the two prices into separate columns, while the pricing card keeps
   * both sides in one cell.
   */
  side?: 'both' | 'uter' | 'official'
  /**
   * Declare the unit once in the column header instead of repeating it in every
   * cell. Token dimensions drop their `/1M tokens` suffix and the cell footnote
   * (both are covered by the header), while non-token units — `/request`,
   * `/second`, `/image` — stay inline because one header cannot declare them
   * all.
   */
  unitInHeader?: boolean
}

export function ModelPriceCell(props: {
  model: PricingModel
  options?: ModelPriceCellOptions
  showExpression?: boolean
  /** Detailed panels opt in; compact tables omit repeated verification metadata. */
  showOfficialMeta?: boolean
}) {
  const { t, i18n } = useTranslation()
  const options = props.options ?? {}
  const side = options.side ?? 'both'
  const tokenUnit = options.tokenUnit ?? DEFAULT_TOKEN_UNIT
  const tokenUnitLabel = tokenUnit === 'K' ? '1K' : '1M'
  const { currencyLabel, unitCaption } = usePriceUnitCaption(tokenUnit)
  const billingTime = useBillingTime(props.model.billing_expr)
  const comparison = usePricingComparisonResult(
    props.model,
    options.selectedGroup
  )
  const dynamic = useMemo(
    () =>
      getDynamicPricingSummary(props.model, {
        priceRate: options.priceRate,
        usdExchangeRate: options.usdExchangeRate,
        showRechargePrice: options.showRechargePrice,
        now: billingTime === undefined ? undefined : new Date(billingTime),
        tokenUnit,
        showCurrencySymbol: false,
        groupRatioMultiplier: getDynamicDisplayGroupRatio(
          props.model,
          options.selectedGroup
        ),
      }),
    // Currency is read indirectly by the price formatter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [
      props.model,
      tokenUnit,
      options.priceRate,
      options.usdExchangeRate,
      options.showRechargePrice,
      options.selectedGroup,
      billingTime,
      currencyLabel,
    ]
  )
  const officialDynamic = useMemo(
    () =>
      getDynamicPricingSummary(props.model, {
        priceRate: options.priceRate,
        usdExchangeRate: options.usdExchangeRate,
        showRechargePrice: options.showRechargePrice,
        now: billingTime === undefined ? undefined : new Date(billingTime),
        tokenUnit,
        showCurrencySymbol: false,
        groupRatioMultiplier: 1,
      }),
    // Currency is read indirectly by the price formatter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [
      props.model,
      tokenUnit,
      options.priceRate,
      options.usdExchangeRate,
      options.showRechargePrice,
      options.selectedGroup,
      billingTime,
      currencyLabel,
    ]
  )
  let metrics: Array<{
    label: string
    value: string
    variableKey?: string
    rawValue?: number
  }> = []
  let priceNodes: ReactNode | null = null
  const providerCaption = dynamic?.providerCount
    ? t('{{count}} providers', { count: dynamic.providerCount })
    : ''
  const unconfiguredCaption = dynamic?.hasUnconfiguredProviders
    ? t('Not configured for some providers')
    : ''
  // The unit lives either in the cell footnote (pricing card) or in the column
  // header (model table). Only the extras — tiers, providers, scope — remain in
  // the cell when `unitInHeader` is set.
  let priceUnitCaption = unitCaption
  const captionExtras: string[] = []

  if (
    props.model.channel_pricing_status &&
    props.model.channel_pricing_status !== 'configured'
  ) {
    const statusLabel =
      props.model.channel_pricing_status === 'missing'
        ? t('Not listed upstream')
        : t('Needs review')
    const statusHint =
      props.model.channel_pricing_status === 'missing'
        ? t('The upstream catalog has no price for this model.')
        : t('Pricing requires manual review')
    const official = options.officialPrices?.[props.model.model_name]
    const officialRatio = official?.model_ratio
    const officialPrice = official?.model_price
    const officialSecond = official?.official_price_per_second
    let officialLabel = '—'
    if (typeof officialRatio === 'number' && officialRatio > 0) {
      const input = officialRatio * 2
      const output = input * (official?.completion_ratio ?? 1)
      officialLabel = `$${formatDisplayPriceNumber(input)} / $${formatDisplayPriceNumber(output)}`
    } else if (typeof officialPrice === 'number') {
      officialLabel = `$${formatDisplayPriceNumber(officialPrice)}`
    } else if (typeof officialSecond === 'number') {
      officialLabel = t('{{price}} / second', {
        price: `$${formatDisplayPriceNumber(officialSecond)}`,
      })
    }
    return (
      <span className='block w-full max-w-full min-w-0 space-y-1'>
        <span className='text-warning block text-sm font-semibold'>
          {statusLabel}
        </span>
        <span className='text-muted-foreground block text-sm tabular-nums'>
          {t('Pricing short original')}: {officialLabel}
        </span>
        <span className='text-muted-foreground block text-sm'>
          {statusHint}
        </span>
      </span>
    )
  }
  const perSecondPrice = props.model.channel_internal_per_second_usd
  if (typeof perSecondPrice === 'number' && perSecondPrice > 0) {
    const officialPerSecond =
      options.officialPrices?.[props.model.model_name]?.[
        'official_price_per_second'
      ]
    // 按秒行与模型名角标共用后端 per_second 维度；后端未给出 VERIFIED
    // ratio 时只展示价格，不再用本地秒价自算 -N% / x...。
    const perSecondRatio = backendVerifiedDimensionRatio(
      comparison,
      'per_second'
    )
    const perSecondDiscount = backendDiscountPercent(perSecondRatio) ?? 0
    const perSecondMarkup = backendMarkupText(perSecondRatio)
    const fmt = (value: number) => `$${formatDisplayPriceNumber(value)}`
    if (side === 'official') {
      return (
        <span className='block w-full max-w-full min-w-0 space-y-1'>
          <span className='text-sm font-semibold tabular-nums'>
            {typeof officialPerSecond === 'number'
              ? t('{{price}} / second', { price: fmt(officialPerSecond) })
              : '—'}
          </span>
          {!options.unitInHeader && (
            <span className='text-muted-foreground block text-sm'>
              {t('USD / second')}
            </span>
          )}
        </span>
      )
    }
    if (side === 'uter') {
      return (
        <span className='block w-full max-w-full min-w-0 space-y-1'>
          <span className='text-sm font-semibold tabular-nums'>
            {t('{{price}} / second', { price: fmt(perSecondPrice) })}
          </span>
          {!options.unitInHeader && (
            <span className='text-muted-foreground block text-sm'>
              {t('USD / second')}
            </span>
          )}
        </span>
      )
    }
    return (
      <span className='block w-full max-w-full min-w-0 space-y-1.5'>
        <span className='grid grid-cols-2 gap-x-4 gap-y-1'>
          <span className='text-muted-foreground text-sm'>
            {t('Pricing short sale')}
          </span>
          <span className='text-sm font-semibold tabular-nums'>
            {t('{{price}} / second', { price: fmt(perSecondPrice) })}
          </span>
          <span className='text-muted-foreground text-sm'>{t('Pricing short original')}</span>
          <span className='text-muted-foreground text-sm tabular-nums'>
            {typeof officialPerSecond === 'number'
              ? t('{{price}} / second', { price: fmt(officialPerSecond) })
              : '—'}
            {perSecondDiscount > 0 && (
              <span className='text-success ml-1 font-bold'>
                -{perSecondDiscount}%
              </span>
            )}
            {perSecondMarkup != null && (
              <span className='text-warning ml-1 font-bold'>
                x{perSecondMarkup}
              </span>
            )}
          </span>
        </span>
        {!options.unitInHeader && (
          <span className='text-muted-foreground block text-sm'>
            {t('USD / second')}
          </span>
        )}
      </span>
    )
  }
  if (dynamic) {
    if (dynamic.isSpecialExpression) {
      return (
        <span className='block max-w-full min-w-0'>
          <span className='text-muted-foreground block truncate text-sm'>
            {t('Special billing expression')}
          </span>
          {providerCaption && (
            <span className='text-muted-foreground block text-sm'>
              {[providerCaption, unconfiguredCaption]
                .filter(Boolean)
                .join(' · ')}
            </span>
          )}
          {props.showExpression !== false && (
            <code className='text-mono-code text-muted-foreground mt-1 line-clamp-2 block font-mono break-all whitespace-normal'>
              {dynamic.rawExpression}
            </code>
          )}
        </span>
      )
    }
    const allEntries = dynamic.entries
    const hasRequestPrice = allEntries.some(
      (entry) => entry.unit === 'request' || entry.unit === 'image'
    )
    metrics = allEntries.map((entry) => {
      const unit = getDynamicPriceUnitLabelKey(entry)
      const unitLabel = taskUsageUnitLabel(
        entry,
        i18n.language,
        unit ? t(unit) : ''
      )
      let suffix = unitLabel ? `/${unitLabel}` : ''
      if (entry.unit === 'token') {
        // The header already declares `USD / 1M tokens`; repeating it on every
        // dimension is what made the cell unreadable.
        suffix = options.unitInHeader
          ? ''
          : `/${t('{{unit}} tokens', { unit: tokenUnitLabel })}`
      }
      return {
        label:
          entry.labelKind === 'schema' ? entry.shortLabel : t(entry.shortLabel),
        value: `${entry.formattedRange ?? entry.formatted}${suffix}`,
        variableKey: entry.variable?.key,
        rawValue: entry.value,
      }
    })
    if (metrics.length === 0) {
      return (
        <span className='text-muted-foreground text-sm'>
          {dynamic.hasUnconfiguredProviders
            ? t('Not configured')
            : t('Dynamic Pricing')}
          {providerCaption && (
            <span className='block text-sm'>
              {[providerCaption, unconfiguredCaption]
                .filter(Boolean)
                .join(' · ')}
            </span>
          )}
        </span>
      )
    }
    if (dynamic.isTaskUsage || hasRequestPrice) priceUnitCaption = currencyLabel
    if (dynamic.isMixedBilling) {
      captionExtras.push(t('Token or per-call pricing'))
    }
    if (providerCaption) captionExtras.push(providerCaption)
    if (unconfiguredCaption) captionExtras.push(unconfiguredCaption)
    if (dynamic.tierCount > 1) {
      captionExtras.push(
        t('{{count}} tiers', { count: dynamic.tierCount })
      )
    }
  } else {
    if (isUnconfiguredTaskUsageModel(props.model)) {
      return (
        <span className='text-muted-foreground text-sm'>
          {t('Not configured')}
        </span>
      )
    }
    const tokenBased = isTokenBasedModel(props.model)
    if (
      !Number.isFinite(
        tokenBased ? props.model.model_ratio : props.model.model_price
      )
    ) {
      return (
        <span className='text-muted-foreground text-sm'>
          {t('Unset price')}
        </span>
      )
    }
    const officialPreset = options.officialPrices?.[props.model.model_name]
    if (tokenBased) {
      const m = props.model
      const hasRatio = (value?: number | null) =>
        typeof value === 'number' && Number.isFinite(value)
      // 1h/12h 缓存写与图片输出/缓存没有平面标量售价倍率，只有后端下发的
      // 官方价字典或计费表达式能证明维度存在。非表达式分支按官方价维度
      // 白名单展示，缺失时显示 “-”，禁止用 5m / 图像输入倍率顶替。
      const hasOfficialUSD = (type: PriceType) =>
        Number.isFinite(getOfficialPresetTokenUSD(officialPreset, type))
      const tokenDims: Array<{ type: PriceType; label: string }> = [
        { type: 'input', label: t('Input') },
        { type: 'output', label: t('Output') },
      ]
      if (hasRatio(m.cache_ratio)) {
        tokenDims.push({ type: 'cache', label: t('Cache Read') })
      }
      if (hasRatio(m.create_cache_ratio)) {
        tokenDims.push({ type: 'create_cache', label: t('Cache write') })
      }
      if (hasOfficialUSD('create_cache_1h')) {
        tokenDims.push({
          type: 'create_cache_1h',
          label: t('Cache Write (1h)'),
        })
      }
      if (hasOfficialUSD('create_cache_12h')) {
        tokenDims.push({
          type: 'create_cache_12h',
          label: t('Cache Write (12h)'),
        })
      }
      if (hasRatio(m.image_ratio)) {
        tokenDims.push({ type: 'image', label: t('Image input') })
      }
      if (hasOfficialUSD('image_output')) {
        tokenDims.push({ type: 'image_output', label: t('Image output') })
      }
      if (hasOfficialUSD('image_cache')) {
        tokenDims.push({ type: 'image_cache', label: t('Image cache') })
      }
      if (hasRatio(m.audio_ratio)) {
        tokenDims.push({ type: 'audio_input', label: t('Audio input') })
      }
      if (hasRatio(m.audio_ratio) && hasRatio(m.audio_completion_ratio)) {
        tokenDims.push({ type: 'audio_output', label: t('Audio output') })
      }
      priceNodes = (
        <>
          {tokenDims.map((dim) => (
            <PriceMetricOfficial
              key={dim.type}
              model={m}
              type={dim.type}
              label={dim.label}
              unit={tokenUnitLabel}
              hideUnit={options.unitInHeader}
              tokenUnit={tokenUnit}
              showRechargePrice={options.showRechargePrice}
              priceRate={options.priceRate}
              usdExchangeRate={options.usdExchangeRate}
              selectedGroup={options.selectedGroup}
              officialPreset={officialPreset}
              comparison={comparison}
              showOfficialMeta={props.showOfficialMeta ?? false}
              side={side}
            />
          ))}
        </>
      )
    } else {
      priceNodes = (
        <PriceMetricOfficial
          model={props.model}
          type='request'
          label={t('Per-request')}
          unit={t('request')}
          tokenUnit={tokenUnit}
          showRechargePrice={options.showRechargePrice}
          priceRate={options.priceRate}
          usdExchangeRate={options.usdExchangeRate}
          selectedGroup={options.selectedGroup}
          officialPreset={officialPreset}
          comparison={comparison}
          showOfficialMeta={props.showOfficialMeta ?? false}
          side={side}
        />
      )
      priceUnitCaption = `${currencyLabel} / ${t('request')}`
    }
  }
  if (props.model.price_comparison_scope) {
    captionExtras.push(props.model.price_comparison_scope)
  }
  const caption = [priceUnitCaption, ...captionExtras]
    .filter(Boolean)
    .join(' · ')
  // With the unit moved into the column header the cell keeps only the extras;
  // when there are none the footnote disappears entirely.
  const footnote = options.unitInHeader
    ? captionExtras.join(' · ')
    : caption
  const officialByVar = options.officialPricesByVariable
  const hasPresetOfficial =
    Boolean(officialByVar) &&
    metrics.some(
      (metric) =>
        metric.variableKey != null &&
        Number.isFinite(officialByVar?.[metric.variableKey])
    )
  const uterRowLabel = i18n.language?.startsWith('zh') ? '优特' : 'Uter'

  const officialText = (official: number | null | undefined) =>
    official != null && Number.isFinite(official)
      ? formatDisplayPriceNumber(official)
      : '—'

  const renderUterMetrics = () => (
    <span
      className={metrics.length > 1 ? 'grid grid-cols-2 gap-x-4' : 'grid'}
    >
      {metrics.map((metric) => (
        <span
          key={metric.label}
          className='flex min-w-0 flex-col items-start gap-y-0.5 sm:flex-row sm:flex-wrap sm:items-baseline sm:gap-x-1.5'
        >
          <span
            className='text-muted-foreground min-w-0 truncate text-sm font-normal'
            title={metric.label}
          >
            {metric.label}
          </span>
          <span
            className='min-w-0 text-sm break-words whitespace-normal tabular-nums'
            title={metric.value}
          >
            {metric.value}
          </span>
        </span>
      ))}
    </span>
  )

  const renderOfficialMetrics = () => {
    if (!hasPresetOfficial) {
      return <span className='text-muted-foreground text-sm'>—</span>
    }
    return (
      <span
        className='grid min-w-0 items-baseline gap-x-4 gap-y-1'
        style={{
          gridTemplateColumns: `max-content repeat(${metrics.length}, minmax(56px, 1fr))`,
        }}
      >
        <span aria-hidden />
        {metrics.map((metric) => (
          <span
            key={`h-${metric.label}`}
            className='text-muted-foreground text-sm whitespace-nowrap'
            title={metric.label}
          >
            {metric.label}
          </span>
        ))}
        {metrics.map((metric) => {
          const official =
            metric.variableKey != null
              ? officialByVar?.[metric.variableKey]
              : null
          return (
            <span
              key={`o-${metric.label}`}
              className='text-sm font-semibold whitespace-nowrap tabular-nums'
              title={officialText(official)}
            >
              {officialText(official)}
            </span>
          )
        })}
      </span>
    )
  }

  const renderMetricGrid = () => {
    if (side === 'uter') return renderUterMetrics()
    if (side === 'official') return renderOfficialMetrics()
    if (hasPresetOfficial && options.layout === 'rows') {
      // Two aligned rows: Uter prices on top, official prices below.
      return (
        <span
          className='grid min-w-0 items-baseline gap-x-4 gap-y-1'
          style={{
            gridTemplateColumns: `max-content repeat(${metrics.length}, minmax(56px, 1fr))`,
          }}
        >
          <span aria-hidden />
          {metrics.map((metric) => (
            <span
              key={`h-${metric.label}`}
              className='text-muted-foreground text-sm whitespace-nowrap'
              title={metric.label}
            >
              {metric.label}
            </span>
          ))}
          <span className='text-sm font-semibold whitespace-nowrap'>
            {uterRowLabel}
          </span>
          {metrics.map((metric) => (
            <span
              key={`u-${metric.label}`}
              className='text-sm font-semibold whitespace-nowrap tabular-nums'
              title={metric.value}
            >
              {metric.value}
            </span>
          ))}
          <span className='text-muted-foreground text-sm whitespace-nowrap'>
            {t('Pricing short original')}
          </span>
          {metrics.map((metric) => {
            const official =
              metric.variableKey != null
                ? officialByVar?.[metric.variableKey]
                : null
            // 动态维度行与模型名角标共用同一后端维度 ratio；本地价格只用于
            // 展示金额，不参与任何折扣/溢价判定。
            const ratio = backendVerifiedVariableRatio(
              comparison,
              metric.variableKey
            )
            const discountPercent = backendDiscountPercent(ratio) ?? 0
            const isDiscount = discountPercent > 0
            const markup = backendMarkupText(ratio)
            const markupTitle = backendRatioTitle(ratio)
            return (
              <span
                key={`o-${metric.label}`}
                className='text-muted-foreground text-sm whitespace-nowrap tabular-nums'
                title={officialText(official)}
              >
                {/* 官方价行始终划线：表达「这一行是官方参考价」，与优特价
                    高低无关（x0.6/x1.0/x1.05 一致）。仅无有效官方价时不划。 */}
                <span
                  className={cn(
                    official != null &&
                      Number.isFinite(official) &&
                      official > 0 &&
                      'line-through'
                  )}
                >
                  {officialText(official)}
                </span>
                {isDiscount && (
                  <span className='text-success ml-1 font-bold'>
                    -{discountPercent}%
                  </span>
                )}
                {markup != null && (
                  <span
                    className='text-warning ml-1 font-bold'
                    title={markupTitle ?? undefined}
                  >
                    x{markup}
                  </span>
                )}
              </span>
            )
          })}
        </span>
      )
    }
    if (hasPresetOfficial) {
      return (
        <span className='grid grid-cols-2 gap-x-4 gap-y-2'>
          {metrics.map((metric) => {
            const official =
              metric.variableKey != null
                ? officialByVar?.[metric.variableKey]
                : null
            const ratio = backendVerifiedVariableRatio(
              comparison,
              metric.variableKey
            )
            const discountPercent = backendDiscountPercent(ratio) ?? 0
            const isDiscount = discountPercent > 0
            const markup = backendMarkupText(ratio)
            const markupTitle = backendRatioTitle(ratio)
            return (
              <span
                key={metric.label}
                className='flex min-w-0 flex-col gap-y-0.5'
              >
                <span
                  className='text-muted-foreground min-w-0 truncate text-sm font-normal'
                  title={metric.label}
                >
                  {metric.label}
                </span>
                <span
                  className='min-w-0 text-sm font-semibold break-words whitespace-normal tabular-nums'
                  title={metric.value}
                >
                  {metric.value}
                  {isDiscount && (
                    <span className='text-success text-sm font-bold'>
                      {' '}
                      · -{discountPercent}%
                    </span>
                  )}
                  {markup != null && (
                    <span
                      className='text-warning text-sm font-bold'
                      title={markupTitle ?? undefined}
                    >
                      {' '}
                      · x{markup}
                    </span>
                  )}
                </span>
                <span className='text-muted-foreground text-sm font-normal tabular-nums'>
                  {t('Pricing short original')}: {officialText(official)}
                </span>
              </span>
            )
          })}
        </span>
      )
    }
    return renderUterMetrics()
  }
  return (
    <span className='block w-full max-w-full min-w-0 space-y-1.5'>
      {priceNodes ?? renderMetricGrid()}
      {side === 'both' &&
      officialDynamic?.entries.length &&
      !hasPresetOfficial ? (
        <span className='text-muted-foreground block text-sm font-normal tabular-nums'>
          {t('Pricing short original')}:{' '}
          {officialDynamic.entries
            .map((e) =>
              e.labelKind === 'schema'
                ? `${e.shortLabel} ${e.formattedRange ?? e.formatted}`
                : `${t(e.shortLabel)} ${e.formattedRange ?? e.formatted}`
            )
            .join(' · ')}
        </span>
      ) : null}
      {footnote ? (
        <span
          className='text-muted-foreground block text-sm font-normal break-words whitespace-normal sm:truncate'
          title={footnote}
        >
          {footnote}
        </span>
      ) : null}
    </span>
  )
}
