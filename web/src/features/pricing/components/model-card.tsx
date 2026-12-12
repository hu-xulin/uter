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
import { Fragment, memo, useMemo, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardFooter, CardHeader } from '@/components/ui/card'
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
import { ChevronRight, ImageOff } from '@/components/ui/hugeicon-adapter'
import { Heading, Text } from '@/design-system'
import type { VisualPrice } from '@/features/pricing/lib/billing-expression/visual'
import {
  officialRequestPriceUSD,
  officialTierVariablePriceUSD,
} from '@/features/system-settings/models/model-pricing-core'
import { getLobeIcon } from '@/lib/lobe-icon'
import { resolveLocalizedText } from '@/lib/localized-text'
import { cn } from '@/lib/utils'
import { useSystemConfigStore } from '@/stores/system-config-store'

import { DEFAULT_TOKEN_UNIT } from '../constants'
import { useBillingTime } from '../hooks/use-billing-time'
import { usePricingComparisonResult } from '../hooks/use-pricing-comparison-hooks'
import {
  backendDiscountPercent,
  backendMarkupText,
  backendRatioTitle,
  backendVerifiedDimensionRatio,
  backendVerifiedTierRatio,
  backendVerifiedVariableRatio,
} from '../lib/backend-comparison'
import { getBillingMetering } from '../lib/billing-mode'
import {
  formatDynamicUnitPrice,
  formatTaskUsageUnitPrice,
  getCardExamplePrice,
  getDynamicDisplayGroupRatio,
  getDynamicPriceUnitLabelKey,
  getDynamicPricingSummary,
  isUnconfiguredTaskUsageModel,
  withInferredUsageSchema,
  type DynamicPriceEntry,
} from '../lib/dynamic-price'
import { parseTags } from '../lib/filters'
import {
  getDisplayGroupRatio,
  isTokenBasedModel,
  pricingModelIconKey,
} from '../lib/model-helpers'
import {
  formatDisplayPriceNumber,
  formatOfficialPrice,
  formatOfficialRequestPrice,
  formatPrice,
  formatRequestPrice,
  formatUSDRequestPrice,
  formatUSDTokenPrice,
  getCardOriginalOfficialPrices,
  getOfficialPerImageUSD,
  getOfficialPerSecondUSD,
  getOfficialPresetRequestUSD,
  getOfficialPresetTokenUSD,
  getTokenPriceUSD,
  hasOnlyNonBillableChannelPrices,
  mergeOfficialDisplayRatios,
} from '../lib/price'
import { getTaskEnumFields, getTaskNumberFields } from '../lib/task-expr'
import { getTaskPricingDisplayTiers } from '../lib/task-matrix-display'
import {
  compactTierDisplayLabel,
  taskEnumLabel,
  taskPriceLabel,
  taskUsageUnitLabel,
} from '../lib/task-price-display'
import type { PricingModel, PriceType, TokenUnit } from '../types'
import { DiscountTag } from './discount-tag'
import { ModelBillingModeBadge } from './model-billing-mode-badge'
import { ModelPerfBadge, type ModelPerfBadgeData } from './model-perf-badge'

/** Shape of the resolution × video-input price matrix rendered for video models. */
export type ResolutionVideoMatrix = {
  resField: string
  videoField: string
  numberField: string
  resFieldLabel: string
  rows: { value: string; label: string }[]
  cols: { value: string; label: string }[]
  cell: (resolution: string, videoInput: string) => string | null
}

/**
 * 档位标签归一化，与 `price.ts#normalizeTierKey` 同口径。百炼图片档在
 * 表达式条件里叫 `qima_output_1k`，官方档位 label 却是 `1k`；严格相等匹配
 * 会让这张卡片既没有 -20% 也没有划线（qwen-image-3.0 / -pro）。
 */
function tierKey(value: string): string {
  return value.toLowerCase().replaceAll(/[^a-z0-9]/g, '')
}

/**
 * 优特-Router（渠道类型 65，provider=uterroute）的维度可见性只由
 * Router销售价决定：该维度没有可显示数值时整列不渲染，包括对应的原价行。
 * 其他渠道继续沿用「平台价或官方价有值即渲染」的双侧判定。
 */
function usesRouterSalePriceOnly(model: PricingModel): boolean {
  return (
    (model.channel_price_provider ?? '').trim().toLowerCase() === 'uterroute'
  )
}

/**
 * 档位名里的尺寸数值（480P → 480、1080P → 1080、1k → 1000、2k → 2000），
 * 用于识别最低档；无法解析时返回 null。
 */
function tierSizeRank(label: string): number | null {
  const match = /(\d+(?:\.\d+)?)\s*([KkMmPp])?/.exec(
    compactTierDisplayLabel(label)
  )
  if (!match) return null
  const value = Number(match[1])
  if (!Number.isFinite(value)) return null
  switch (match[2]?.toUpperCase()) {
    case 'K':
      return value * 1000
    case 'M':
      return value * 1_000_000
    default:
      return value
  }
}

/**
 * 三档价格（480P / 720P / 1080P 这类）在卡片里会挤成两行，最低档又是最少
 * 使用的参考价，所以三档时只展示较高两档。按档位名的尺寸数值定位最低档，
 * 不依赖表达式条件的书写顺序；任一档名无法解析时保守地全部保留。
 */
function visibleTierSlice<T extends { label: string }>(tiers: T[]): T[] {
  if (tiers.length !== 3) return tiers
  const ranks = tiers.map((tier) => tierSizeRank(tier.label))
  if (ranks.some((rank) => rank == null)) return tiers
  const lowestIndex = ranks.indexOf(Math.min(...(ranks as number[])))
  return tiers.filter((_, index) => index !== lowestIndex)
}

/**
 * Compact price matrix shown on a model card for video-generation models with a
 * resolution × video-input usage schema. Mirrors the upstream uterroute
 * layout: one row per resolution, one column per video-input option, cells hold
 * the matched tier's per-unit price.
 */
function ResolutionVideoPriceMatrix(props: {
  className?: string
  matrix: ResolutionVideoMatrix
  tokenUnitLabel: string
}) {
  const { t } = useTranslation()
  const { rows, cols, cell, resFieldLabel } = props.matrix
  return (
    <div className={cn('min-w-0', props.className)}>
      <table className='w-full border-collapse text-sm'>
        <caption className='text-muted-foreground mt-1 text-left text-sm'>
          {t('Prices shown per {{unit}} tokens', {
            unit: props.tokenUnitLabel,
          })}
        </caption>
        <thead>
          <tr>
            <th
              scope='col'
              className='text-muted-foreground py-1 pr-3 text-left font-medium'
            >
              {resFieldLabel}
            </th>
            {cols.map((col) => (
              <th
                key={col.value}
                scope='col'
                className='text-muted-foreground py-1 pl-3 text-right font-medium'
              >
                {col.label}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.value} className='border-border/60 border-t'>
              <th
                scope='row'
                className='py-1.5 pr-3 text-left font-medium whitespace-nowrap'
              >
                {row.label}
              </th>
              {cols.map((col) => {
                const formatted = cell(row.value, col.value)
                return (
                  <td
                    key={col.value}
                    className='py-1.5 pl-3 text-right font-semibold tabular-nums'
                  >
                    {formatted ?? '—'}
                  </td>
                )
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export interface ModelCardProps {
  model: PricingModel
  onClick: (modelName: string) => void
  priceRate?: number
  usdExchangeRate?: number
  tokenUnit?: TokenUnit
  showRechargePrice?: boolean
  selectedGroup?: string
  perf?: ModelPerfBadgeData
  /** Selected plaza pricing source (official / models.dev / channel). */
  pricingSource?: string
  /** Per-model official reference ratios from the selected preset. */
  officialPrices?: Record<string, Record<string, number>>
  /** Whether the viewer is a super administrator (affects source label). */
  isSuperAdmin?: boolean
}

export const ModelCard = memo(function ModelCard(props: ModelCardProps) {
  const { t, i18n } = useTranslation()
  const tokenUnit = props.tokenUnit ?? DEFAULT_TOKEN_UNIT
  const priceRate = props.priceRate ?? 1
  const usdExchangeRate = props.usdExchangeRate ?? 1
  const showRechargePrice = props.showRechargePrice ?? false
  const isTokenBased = isTokenBasedModel(props.model)
  // When the channel row carries no billable sale price, the displayed 优特
  // value is only the global fallback ratio (37.5 on this installation).
  // Comparing it against the preset's token price in a markup badge produced
  // absurd values such as x2497.5. Suppress row-level markups in that case,
  // matching the backend comparison evidence gate in DiscountTag.
  const noBillableSale = hasOnlyNonBillableChannelPrices(props.model)
  const tokenUnitLabel = tokenUnit === 'K' ? '1K' : '1M'
  // 方案 B：徽标与价格行共用同一计量口径判定，单位只由徽标渲染一次。
  const metering = getBillingMetering(withInferredUsageSchema(props.model))
  const hasTaskUnit =
    metering.kind === 'image' ||
    metering.kind === 'videoSecond' ||
    metering.kind === 'audioSecond'
  const tags = parseTags(props.model.tags)
  const tagLabels = tags.map((tag) => t(tag))
  // 描述优先取全语种副本按当前界面语言本地解析，这样切换语言立即生效，
  // 不必为每种语言重新请求定价接口；没有副本时才用后端已解析好的单值。
  const localizedDescription = resolveLocalizedText(
    props.model.descriptions,
    i18n.language
  )
  const groups = props.model.enable_groups || []
  const endpoints = props.model.supported_endpoint_types || []
  // 模型卡片只渲染模型自己的产品 logo，绝不退化为供应商的公司 logo
  // （运营在「模型-供应商」里设置的那个）。方案 §13.3：资源真的缺失时
  // 显示统一的明确缺失状态，不能用首字母占位冒充应当存在的厂商 Logo。
  // GPT/OpenAI 使用透明底 Mono logo，避免 Avatar 的黑色品牌底。
  const modelIconKey = pricingModelIconKey(
    props.model.icon,
    props.model.model_name
  )
  const modelIcon = modelIconKey ? getLobeIcon(modelIconKey, 28) : null
  const isUnconfiguredTaskUsage = isUnconfiguredTaskUsageModel(props.model)
  const billingTime = useBillingTime(props.model.billing_expr)
  const comparison = usePricingComparisonResult(
    props.model,
    props.selectedGroup
  )
  const currency = useSystemConfigStore((state) => state.config.currency)
  const dynamicPriceOptions = useMemo(
    () => ({
      now: billingTime === undefined ? undefined : new Date(billingTime),
      tokenUnit,
      showRechargePrice,
      priceRate,
      usdExchangeRate,
      groupRatioMultiplier: getDynamicDisplayGroupRatio(
        props.model,
        props.selectedGroup
      ),
    }),
    [
      props.model,
      props.selectedGroup,
      billingTime,
      tokenUnit,
      showRechargePrice,
      priceRate,
      usdExchangeRate,
    ]
  )
  const dynamicSummary = useMemo(
    () => getDynamicPricingSummary(props.model, dynamicPriceOptions),
    // Currency is read indirectly by the price formatter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [props.model, dynamicPriceOptions, currency]
  )
  // Official per-tier prices come from the provider variant expression, which
  // carries the authoritative official amounts (the channel model's own
  // billing_expr is the operator sale price). Use it to show every tier on the
  // card's Official row instead of a single min-price reference.
  const officialVariantSummary = useMemo(() => {
    const variant = props.model.billing_plugin_variants?.[0]
    if (!variant?.billing_expr) return null
    return getDynamicPricingSummary(
      {
        ...props.model,
        billing_expr: variant.billing_expr,
        billing_mode: variant.billing_mode || 'tiered_expr',
        billing_usage_schema:
          variant.billing_usage_schema || props.model.billing_usage_schema,
      },
      { ...dynamicPriceOptions, groupRatioMultiplier: 1 }
    )
  }, [props.model, dynamicPriceOptions])
  const officialSummary = useMemo(
    () =>
      getDynamicPricingSummary(props.model, {
        ...dynamicPriceOptions,
        groupRatioMultiplier: 1,
      }),
    // Currency is read indirectly by the price formatter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [props.model, dynamicPriceOptions, currency]
  )
  // 方案 B（2026-12-03 用户决策）：计量单位统一由 ModelBillingModeBadge
  // 渲染，判定只走 getBillingMetering 一处。价格行与表头只保留「是否抑制
  // 重复单位」的语义，不再各自拼后缀文本，避免两套逻辑漂移出矛盾组合。
  // 单位已在徽标给出，所有价格单元格都不再重复写「/ 秒」「/ 张」「按次」。
  const unitShownInBadge = true
  // 用户硬约束（2026-12-03）：官方价始终唯一，只能来自官方价优先级链。
  // 不允许按「最低档 / 当前档 / 峰值档」等规则二次缩放官方价；角标唯一算法
  // 是「优特价 / 官方价」，优特价唯一来源是创建/编辑渠道配置的定价规则。
  const cardExamplePrice = useMemo(
    () => getCardExamplePrice(props.model, dynamicPriceOptions),
    // Currency is read indirectly by the price formatter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [props.model, dynamicPriceOptions, currency]
  )
  // Official preset entry (官方价格) from the selected pricing preset. The
  // platform's own price data may carry an admin-applied discount baked into
  // model_ratio / billing_expr, so the "official" row must derive from the
  // preset's ratio fields — never from the platform's own prices.
  // ②卡片原价存在时，它优先于官网①成为卡片「原价」行与角标分母；没有②的
  // 存量渠道继续读官方价链。但②可能只发布部分维度（Uter-Router 的
  // MiniMax-M2.5 只有 input/output），此时不能用②整份覆盖①而让 cache 列
  // 显示 "-"。按唯一展示契约合并：②的字段（含合法 0）永远优先，①只补②
  // 确实没有的维度；两者都只是读取后端已解析的数据，不在前端推算价格。
  const cardOfficialRatios = getCardOriginalOfficialPrices(
    props.model.card_original_price
  )
  const officialRatios = mergeOfficialDisplayRatios(
    cardOfficialRatios,
    props.officialPrices?.[props.model.model_name]
  )
  const officialFormatOptions = useMemo(
    () => ({ ...dynamicPriceOptions, groupRatioMultiplier: 1 }),
    [dynamicPriceOptions]
  )
  /**
   * Resolution × video-input price matrix for video-generation models whose
   * usage schema exposes exactly two enum fields — a `resolution` axis and a
   * `video_input` axis (e.g. uterroute-style seedance tiers). When present we
   * replace the generic 优特/官方 grid with a compact matrix that mirrors the
   * upstream layout: rows are resolutions, columns are video-input options, and
   * each cell is the matched tier's per-unit price.
   */
  const resolutionVideoMatrix = useMemo((): ResolutionVideoMatrix | null => {
    const schema = props.model.billing_usage_schema
    if (!schema) return null
    const enumFields = getTaskEnumFields(schema)
    if (enumFields.length !== 2) return null
    const resEntry = enumFields.find(([name]) =>
      /^resolution$|^res$/i.test(name)
    )
    const videoEntry = enumFields.find(([name]) => /video/i.test(name))
    if (!resEntry || !videoEntry || resEntry[0] === videoEntry[0]) return null
    const [resField, resDef] = resEntry
    const [videoField, videoDef] = videoEntry
    const resValues = resDef.enum ?? []
    const videoValues = videoDef.enum ?? []
    if (resValues.length === 0 || videoValues.length === 0) return null
    const numberField = getTaskNumberFields(schema)[0]
    if (!numberField) return null
    const tiers = getTaskPricingDisplayTiers(props.model.billing_expr, schema)
    if (tiers.length === 0) return null
    // First-match wins, mirroring the billing expression: the first tier whose
    // conditions are all satisfied by the (resolution, video) combination, or
    // the trailing fallback tier when nothing matches.
    const matchTier = (res: string, video: string) =>
      tiers.find((tier) =>
        tier.conditions.every(
          (condition) =>
            (condition.field === resField && condition.value === res) ||
            (condition.field === videoField && condition.value === video)
        )
      ) ?? null
    const videoColumnLabel = (value: string): string => {
      const normalized = value.toLowerCase()
      if (normalized === 'none' || normalized === 'no') {
        return t('No video input')
      }
      if (
        normalized === 'video' ||
        normalized === 'with_video' ||
        normalized === 'with-video'
      ) {
        return t('With video input')
      }
      return taskEnumLabel(videoDef, value, i18n.language)
    }
    return {
      resField,
      videoField,
      numberField: numberField[0],
      resFieldLabel: taskPriceLabel(
        resDef.description,
        resField,
        i18n.language
      ),
      rows: resValues.map((value) => ({
        value,
        label: taskEnumLabel(resDef, value, i18n.language),
      })),
      cols: videoValues.map((value) => ({
        value,
        label: videoColumnLabel(value),
      })),
      cell: (res: string, video: string): string | null => {
        const tier = matchTier(res, video)
        if (!tier) return null
        const raw = Number(tier.unitPrices[numberField[0]])
        if (!Number.isFinite(raw) || raw <= 0) return null
        return formatTaskUsageUnitPrice(raw, dynamicPriceOptions)
      },
    }
  }, [props.model, dynamicPriceOptions, i18n.language, t])
  /**
   * Official preset USD price behind a dynamic pricing entry, or null when
   * the preset has no counterpart for that dimension (the official cell then
   * renders "—" instead of the platform's own discounted price).
   */
  const presetOfficialUSDFor = (
    entry: DynamicPriceEntry
  ): { usd: number; perRequest: boolean } | null => {
    if (!officialRatios) return null
    if (entry.unit === 'request' || entry.unit === 'image') {
      if (entry.key !== 'fixed' && entry.key !== 'modelPrice') return null
      const requestUSD = officialRequestPriceUSD(officialRatios)
      return requestUSD != null ? { usd: requestUSD, perRequest: true } : null
    }
    // 按秒计费的 tiered_expr 任务模型（MiniMax-H3 / MiniMax-H3-Max、
    // wan3.0-video/prime 在「优特-精选」视图下）：channel_internal_per_second_usd
    // 被清零后走动态分支，其 entry.unit='second'。官方参照价是美元/秒，没有
    // model_ratio。过去这里只认 token 倍率字段，于是官方单元格恒为 "-"，即使
    // official_prices 里明明有 official_price_per_second。补上按秒口径，保证
    // 任何模型都不缺官方价。
    if (entry.unit === 'second') {
      // A channel's own official basis (converted from its authoritative
      // normalized_pricing, e.g. Bailian raw_components.normalized_usd) is
      // more precise than the remote preset's per-second reference. The preset
      // can carry a stale or unconverted amount (CNY 0.9 shown as $0.9/s).
      // Prefer the channel value when present, then fall back to the preset so
      // models without a channel basis keep their official reference price.
      const channelPerSecond = props.model.channel_official_per_second_usd
      if (
        typeof channelPerSecond === 'number' &&
        Number.isFinite(channelPerSecond) &&
        channelPerSecond > 0
      ) {
        return { usd: channelPerSecond, perRequest: false }
      }
      const perSecond = getOfficialPerSecondUSD(officialRatios)
      return perSecond != null ? { usd: perSecond, perRequest: false } : null
    }
    // 按张计费的任务模型（wanx-v1 / qwen-image-2.1-pro 等，schema 缺失时由
    // withInferredUsageSchema 推断出 unit='count'）：优特行显示每张单价，
    // 官方参照取 official_prices 的 official_price_per_image，与折扣角标
    // 同一口径；缺这一支时官方单元格只会输出 "-"，与角标 -20% 自相矛盾。
    if (entry.unit === 'count' && !entry.tierPrices) {
      const perImage = getOfficialPerImageUSD(officialRatios)
      return perImage != null ? { usd: perImage, perRequest: true } : null
    }
    const usd = officialTierVariablePriceUSD(
      officialRatios,
      entry.key as VisualPrice['variable']
    )
    // 官方价只能来自唯一官方价链；禁止按当前档/最低档二次缩放。
    return usd != null ? { usd, perRequest: false } : null
  }
  let priceSummary: ReactNode
  // 按秒计费模型（wan3.0-video / qwen-audio-3.0-asr-flash 等 quota_type=2）
  // 的计价系数是「美元/秒」，与 token 倍率无关。表格视图早已支持这一形态，
  // 卡片视图过去没有对应分支，导致这些模型只显示「尚未配置定价」或 $0。
  // 优特价取 channel_internal_per_second_usd，官方价取 official_prices 的
  // official_price_per_second（与表格视图同一口径）。
  const cardPerSecond = props.model.channel_internal_per_second_usd
  if (typeof cardPerSecond === 'number' && cardPerSecond > 0) {
    // Prefer the channel's authoritative official basis (converted from its
    // normalized_pricing) over the remote preset, which can carry a raw CNY
    // amount mislabelled as USD (e.g. Bailian 0.9 shown as $0.9/s).
    const channelOfficial = props.model.channel_official_per_second_usd
    const cardOriginalPerSecond = cardOfficialRatios
      ? getOfficialPerSecondUSD(cardOfficialRatios)
      : null
    const officialPerSecond =
      cardOriginalPerSecond ??
      (typeof channelOfficial === 'number' &&
      Number.isFinite(channelOfficial) &&
      channelOfficial > 0
        ? channelOfficial
        : getOfficialPerSecondUSD(officialRatios))
    const perSecondRatio = backendVerifiedDimensionRatio(
      comparison,
      'per_second'
    )
    const perSecondDiscount = backendDiscountPercent(perSecondRatio) ?? 0
    const perSecondMarkup = backendMarkupText(perSecondRatio)
    const fmtPerSecond = (value: number) =>
      `$${formatDisplayPriceNumber(value)}`
    // 单位已在计费徽标行给出时，价格本身不再重复「/ 秒」。
    const formatSecondPrice = (value: number) =>
      unitShownInBadge
        ? fmtPerSecond(value)
        : t('{{price}} / second', { price: fmtPerSecond(value) })
    priceSummary = (
      <div className='col-span-full grid min-w-0 grid-cols-2 items-baseline gap-x-4 gap-y-1.5'>
        <span className='text-muted-foreground text-sm'>
          {t('Pricing short sale')}
        </span>
        <span className='text-sm font-semibold tabular-nums'>
          {formatSecondPrice(cardPerSecond)}
        </span>
        <span className='text-muted-foreground text-sm whitespace-nowrap'>
          {t('Pricing short original')}
        </span>
        <span className='text-muted-foreground text-sm tabular-nums'>
          <span className='flex flex-col items-start'>
            {/* 官方价行始终划线：有有效官方秒价即划，与折扣方向无关。 */}
            <span
              className={cn(
                officialPerSecond != null &&
                  Number.isFinite(officialPerSecond) &&
                  officialPerSecond > 0 &&
                  'line-through'
              )}
            >
              {officialPerSecond != null
                ? formatSecondPrice(officialPerSecond)
                : '—'}
            </span>
            {perSecondDiscount > 0 && (
              <span className='text-success-soft-foreground font-semibold'>
                -{perSecondDiscount}%
              </span>
            )}
            {perSecondMarkup != null && (
              <span className='text-warning-soft-foreground font-semibold'>
                x{perSecondMarkup}
              </span>
            )}
          </span>
        </span>
      </div>
    )
  } else if (dynamicSummary) {
    if (dynamicSummary.isSpecialExpression) {
      priceSummary = (
        <div className='col-span-full min-w-0'>
          <span className='text-warning'>
            {t('Special billing expression')}
          </span>
          <code className='text-muted-foreground text-mono-base mt-1 line-clamp-2 block font-mono break-all'>
            {dynamicSummary.rawExpression}
          </code>
        </div>
      )
    } else if (dynamicSummary.entries.length > 0) {
      const dims = dynamicSummary.entries
      const uterLabel = t('Pricing short sale')
      const officialEntries = officialSummary?.entries ?? []
      // 单维度的任务计费（image_count / seconds）单位已由计费徽标给出，
      // 表头只会重复同一个单位，所以不渲染。token 计费的维度名
      // （Input / Output / Cache Read）与多维度分列仍必须保留。
      const showEntryHeader =
        dims.length > 1 ||
        !(dims.length === 1 && dims[0].labelKind === 'schema' && hasTaskUnit)
      const getLabel = (e: DynamicPriceEntry): ReactNode =>
        e.labelKind !== 'schema'
          ? t(e.shortLabel)
          : taskPriceLabel(e.description, e.shortLabel, i18n.language)
      // 档位括号只显示紧凑档位名（1K/2K），不显示 qima_output_1k 这类
      // 技术枚举值，也不显示「1K 输出」这类带描述的长标签，避免溢出。
      // 只改展示：tier.label 仍是原始匹配键，优特/官方按同档对齐不受影响。
      const tierDisplayLabel = (
        tier: NonNullable<DynamicPriceEntry['tierPrices']>[number]
      ): string =>
        compactTierDisplayLabel(
          resolveLocalizedText(tier.labelText, i18n.language) || tier.label
        )
      const officialFor = (key: string) =>
        officialEntries.find((e) => e.key === key)
      // 动态维度的折扣/溢价唯一来自后端 comparison dimension；分组倍率
      // 只用于计算售价，不能当作该维度相对官方价的折扣自行推导角标。
      const backendRatioFor = (entry: DynamicPriceEntry) =>
        !noBillableSale
          ? backendVerifiedVariableRatio(
              comparison,
              entry.variable?.key ?? entry.key
            )
          : undefined
      // 每个价格维度自带计费单位（1K/1M token、request、usage 单位…），
      // 与上游 model-card 的 entry 级 unit label 保持一致：价格与单位相邻渲染。
      const unitLabelFor = (entry: DynamicPriceEntry): string => {
        const unitLabelKey = getDynamicPriceUnitLabelKey(entry)
        return taskUsageUnitLabel(
          entry,
          i18n.language,
          unitLabelKey ? t(unitLabelKey) : tokenUnitLabel
        )
      }
      priceSummary = (
        <>
          <div
            data-testid='card-price-grid'
            className='col-span-full grid w-full min-w-0 items-baseline gap-x-4 gap-y-1.5'
            style={{
              // 价格已统一为固定两位小数 + tabular-nums，文本宽度基本一致。
              // 用等宽列并让表头/价格左对齐，列间可见空白才会真正相等；
              // max-content 列会随标题长短改变列宽，导致空隙忽大忽小。
              gridTemplateColumns: `max-content repeat(${dims.length}, minmax(0, 1fr))`,
            }}
          >
            {/*
             * 列标题只在「多维度」或「单位没写在徽标里」时需要：多维度用来
             * 区分并排的计价列，token 计费用它标明 Input / Output / Cache
             * Read 这类维度。任务计费的单维度（image_count / seconds）则只是
             * 把徽标已经写过的单位再重复一遍（「图片生成单价」对「（/1张 图片）」），
             * 因此整行不渲染。
             */}
            {showEntryHeader && (
              <>
                <span aria-hidden />
                {dims.map((entry) => (
                  <span
                    key={`h-${entry.key}`}
                    className='text-muted-foreground max-w-[64px] min-w-0 text-left text-sm break-words'
                  >
                    {getLabel(entry)}
                  </span>
                ))}
              </>
            )}
            <span className='text-sm font-semibold whitespace-nowrap'>
              {uterLabel}
            </span>
            {dims.map((entry) => (
              <span
                key={`u-${entry.key}`}
                className='text-sm font-semibold tabular-nums'
              >
                {entry.tierPrices && entry.tierPrices.length > 1 ? (
                  <span className='inline-flex flex-wrap gap-x-2 gap-y-0.5'>
                    {visibleTierSlice(entry.tierPrices).map((tier) => (
                      <span key={tier.label} className='whitespace-nowrap'>
                        {tier.formatted}（{tierDisplayLabel(tier)}）
                      </span>
                    ))}
                  </span>
                ) : (
                  (entry.formattedRange ?? entry.formatted)
                )}
              </span>
            ))}
            <span className='text-muted-foreground text-sm whitespace-nowrap'>
              {t('Pricing short original')}
            </span>
            {dims.map((entry) => {
              // ②优特原价多档（B1）：上游 billing_expr 的每档真值，逐档对齐
              // 划线行。这些金额都由后端从上游表达式原文提取、零推算；只有
              // 官方价链拿不到多档（视频按秒模型）时才用，且严格按 label 匹配
              // 优特售价档位，绝不按下标回退、绝不跨档造价。
              const cardOriginalTiers = props.model.card_original_tiers
              if (
                entry.tierPrices &&
                entry.tierPrices.length > 1 &&
                cardOriginalTiers &&
                cardOriginalTiers.length > 1 &&
                !props.model.channel_official_tiers?.length
              ) {
                return (
                  <span
                    key={`o-${entry.key}`}
                    className='text-muted-foreground text-sm tabular-nums'
                  >
                    <span
                      data-testid='card-original-multi-tier-row'
                      className='inline-grid grid-flow-col grid-rows-2 items-baseline gap-x-3 gap-y-0.5'
                    >
                      {visibleTierSlice(cardOriginalTiers).map((tier) => {
                        const matchedSale = entry.tierPrices?.find(
                          (candidate) =>
                            compactTierDisplayLabel(
                              candidate.label
                            ).toUpperCase() ===
                            compactTierDisplayLabel(tier.label).toUpperCase()
                        )
                        // ③优特原价多档分支与②渠道原价多档分支必须同口径：
                        // 逐档折扣只能读后端 tier:* 比较结果。真实 MiniMax-H3
                        // 数据只有 card_original_tiers，过去这里的价格下方
                        // 固定渲染空 span，角标 x0.6 虽正确但每档 -40% 全丢。
                        const cardOriginalTierRatio = !noBillableSale
                          ? backendVerifiedTierRatio(comparison, tier.label)
                          : undefined
                        const cardOriginalTierMarkup = backendMarkupText(
                          cardOriginalTierRatio
                        )
                        const cardOriginalTierDiscount =
                          backendDiscountPercent(cardOriginalTierRatio) ?? 0
                        return (
                          <Fragment key={tier.label}>
                            <span
                              title={`${tier.label} | ${tier.currency ?? 'USD'} | ${tier.source ?? 'billing_expr'}`}
                              className={cn(
                                'whitespace-nowrap',
                                tier.usd > 0 &&
                                  Number.isFinite(tier.usd) &&
                                  'line-through'
                              )}
                            >
                              {formatDynamicUnitPrice(
                                tier.usd,
                                officialFormatOptions
                              )}
                              （
                              {matchedSale
                                ? tierDisplayLabel(matchedSale)
                                : compactTierDisplayLabel(tier.label)}
                              ）
                            </span>
                            <span className='whitespace-nowrap'>
                              {cardOriginalTierDiscount > 0 && (
                                <span className='text-success-soft-foreground font-semibold'>
                                  -{cardOriginalTierDiscount}%
                                </span>
                              )}
                              {cardOriginalTierMarkup != null && (
                                <span className='text-warning-soft-foreground font-semibold'>
                                  x{cardOriginalTierMarkup}
                                </span>
                              )}
                            </span>
                          </Fragment>
                        )
                      })}
                    </span>
                  </span>
                )
              }
              // 后端下发的渠道权威官方多档（如百炼 happyhorse 的 720P/1080P，
              // 由 normalized_pricing.raw_components[].normalized_usd 提升）。
              // 优特价已逐档展示时，官方价必须同档展示，并按相同档位 label
              // 逐档计算倍率；否则会拿最大优特档比单个官方价，出现错误的
              // "+7% x1.07" 角标（0.144144 / 0.135135）。
              const backendOfficialTiers = props.model.channel_official_tiers
              if (
                entry.tierPrices &&
                entry.tierPrices.length > 1 &&
                backendOfficialTiers &&
                backendOfficialTiers.length > 1
              ) {
                return (
                  <span
                    key={`o-${entry.key}`}
                    className='text-muted-foreground text-sm tabular-nums'
                  >
                    <span
                      data-testid='official-multi-tier-row'
                      className='inline-grid grid-flow-col grid-rows-2 items-baseline gap-x-3 gap-y-0.5'
                    >
                      {visibleTierSlice(backendOfficialTiers).map((tier) => {
                        // Match the Uter tier strictly by label. A positional
                        // fallback used to pair official 480P ($0.0676) with
                        // Uter 720P ($0.1081) whenever the Uter side had fewer
                        // tiers, rendering a bogus "（720P）x1.6" badge on the
                        // 480P row and mislabelling it. Keep the intentional
                        // label reuse from the Uter row when a same-label tier
                        // exists (both rows must read the same tier name), but
                        // never fall back by index and never compute a cross-
                        // tier markup.
                        const officialKey = tierKey(tier.label)
                        const uterTier =
                          entry.tierPrices?.find(
                            (candidate) =>
                              candidate.label.toUpperCase() ===
                              tier.label.toUpperCase()
                          ) ??
                          // 条件值是带前缀的技术枚举（qima_output_1k），官方
                          // label 是裸档位（1k）。只做后缀匹配，不按下标回退，
                          // 保持 happyhorse 三档不串档的既有保护。
                          (officialKey.length >= 2
                            ? entry.tierPrices?.find((candidate) =>
                                tierKey(candidate.label).endsWith(officialKey)
                              )
                            : undefined)
                        // §10.7：每档的完整价格身份与来源按证据展示。
                        // 只展示后端下发的真实字段，缺失条件留空，禁止前端
                        // 按 label 猜测档位/单位/条件。
                        const evidenceTitle = [
                          tier.label,
                          tier.billing_unit && `unit=${tier.billing_unit}`,
                          tier.condition_key &&
                            `condition=${tier.condition_key}`,
                          tier.region && `region=${tier.region}`,
                          tier.deployment && `deployment=${tier.deployment}`,
                          tier.service_tier &&
                            `service_tier=${tier.service_tier}`,
                          tier.source_type && `source=${tier.source_type}`,
                          tier.verification_status &&
                            `status=${tier.verification_status}`,
                          tier.source_url,
                        ]
                          .filter(Boolean)
                          .join(' | ')
                        // 行内倍率只允许来自后端 per-tier dimension。后端未下发
                        // 该档位 ratio 时保持静默，禁止用当前行的优特价与官方价
                        // 在前端再算一套倍率。
                        const tierRatio = !noBillableSale
                          ? backendVerifiedTierRatio(comparison, tier.label)
                          : undefined
                        const tierMarkup = backendMarkupText(tierRatio)
                        const tierDiscountPercent =
                          backendDiscountPercent(tierRatio) ?? 0
                        // 列优先网格：每档占一列，价格在上、倍率在下，档位横向
                        // 一排且各列的百分比与自己的价格对齐。过去 flex-wrap
                        // 会把两档挤成上下两行，与参考卡片的一排布局不一致。
                        return (
                          <Fragment key={tier.label}>
                            {/* 划线与单档 preset 分支同口径：本档优特价低于
                                同档官方价就划掉官方价（含档位标签，保持
                                「$0.8（pro）」同一个文本节点，既有价格断言
                                不能因为拆 span 而失效）。 */}
                            <span
                              title={evidenceTitle}
                              className={cn(
                                'whitespace-nowrap',
                                // 官方档价有效即划线，与折扣方向无关。
                                tier.usd > 0 &&
                                  Number.isFinite(tier.usd) &&
                                  'line-through'
                              )}
                            >
                              {formatDynamicUnitPrice(
                                tier.usd,
                                officialFormatOptions
                              )}
                              （
                              {uterTier
                                ? tierDisplayLabel(uterTier)
                                : tier.label}
                              ）
                            </span>
                            <span className='whitespace-nowrap'>
                              {tierDiscountPercent > 0 && (
                                <span className='text-success-soft-foreground font-semibold'>
                                  -{tierDiscountPercent}%
                                </span>
                              )}
                              {tierMarkup != null && (
                                <span className='text-warning-soft-foreground font-semibold'>
                                  x{tierMarkup}
                                </span>
                              )}
                            </span>
                          </Fragment>
                        )
                      })}
                    </span>
                  </span>
                )
              }
              // Multi-tier official prices: render every tier from the
              // provider's authoritative variant expression, aligned with the
              // Uter tier labels shown above. When there is no variant (the
              // Bailian video rows carry their multi-tier amounts directly in
              // the model expression), fall back to the group-ratio-1 summary
              // so the official row is also shown tier-by-tier, never a range.
              // An explicit official preset always wins over that fallback.
              const preset = presetOfficialUSDFor(entry)
              const officialEntry =
                officialVariantSummary?.primaryEntries.find(
                  (candidate) => candidate.field === entry.field
                ) ??
                (preset
                  ? undefined
                  : officialSummary?.primaryEntries.find(
                      (candidate) => candidate.field === entry.field
                    ))
              if (
                entry.tierPrices &&
                entry.tierPrices.length > 1 &&
                officialEntry?.tierPrices &&
                officialEntry.tierPrices.length > 1
              ) {
                return (
                  <span
                    key={`o-${entry.key}`}
                    className='text-muted-foreground text-sm tabular-nums'
                  >
                    <span className='inline-flex flex-wrap items-baseline gap-x-2 gap-y-0.5'>
                      {visibleTierSlice(officialEntry.tierPrices).map(
                        (tier) => {
                          // 与 backendOfficialTiers 分支同一口径：行内倍率只
                          // 读后端 per-tier dimension；缺失时保留价格与划线，
                          // 不显示 -N% / x...。
                          const tierRatio = !noBillableSale
                            ? backendVerifiedTierRatio(comparison, tier.label)
                            : undefined
                          const tierMarkup = backendMarkupText(tierRatio)
                          const tierDiscountPercent =
                            backendDiscountPercent(tierRatio) ?? 0
                          return (
                            <span
                              key={tier.label}
                              className={cn(
                                'whitespace-nowrap',
                                // 官方档价有效即划线，与折扣方向无关。
                                tier.value > 0 &&
                                  Number.isFinite(tier.value) &&
                                  'line-through'
                              )}
                            >
                              {tier.formatted}（{tierDisplayLabel(tier)}）
                              {tierDiscountPercent > 0 && (
                                <span className='text-success-soft-foreground ml-1 font-semibold no-underline'>
                                  -{tierDiscountPercent}%
                                </span>
                              )}
                              {tierMarkup != null && (
                                <span className='text-warning-soft-foreground ml-1 font-semibold no-underline'>
                                  x{tierMarkup}
                                </span>
                              )}
                            </span>
                          )
                        }
                      )}
                    </span>
                  </span>
                )
              }
              if (preset) {
                const offText = preset.perRequest
                  ? formatTaskUsageUnitPrice(preset.usd, officialFormatOptions)
                  : formatDynamicUnitPrice(preset.usd, officialFormatOptions)
                // 动态维度的行内倍率同样只从后端 comparison dimension 读取。
                // 后端未给出该维度 VERIFIED ratio 时，只保留价格与划线。
                const dimRatio = backendRatioFor(entry)
                const dimMarkup = backendMarkupText(dimRatio)
                const dimPercent = backendDiscountPercent(dimRatio) ?? 0
                const dimDiscount = dimPercent > 0
                const dimTitle = backendRatioTitle(dimRatio)
                const dimUnit = unitLabelFor(entry)
                return (
                  <span
                    key={`o-${entry.key}`}
                    className='text-muted-foreground text-sm tabular-nums'
                  >
                    <span className='flex flex-col items-start'>
                      <span>
                        {/* 官方维度价有效即划线，与折扣方向无关。 */}
                        <span
                          className={cn(
                            preset.usd > 0 &&
                              Number.isFinite(preset.usd) &&
                              'line-through'
                          )}
                        >
                          {offText}
                        </span>
                        {!unitShownInBadge && dimUnit !== tokenUnitLabel && (
                          <span className='font-normal'> / {dimUnit}</span>
                        )}
                      </span>
                      {dimDiscount && (
                        <span className='text-success-soft-foreground font-semibold'>
                          -{dimPercent}%
                        </span>
                      )}
                      {dimMarkup != null && (
                        <span
                          className='text-warning-soft-foreground font-semibold'
                          title={dimTitle ?? undefined}
                        >
                          x{dimMarkup}
                        </span>
                      )}
                    </span>
                  </span>
                )
              }
              if (officialRatios) {
                // Preset exists but has no counterpart for this dimension —
                // never fall back to the platform's own (discounted) price.
                return (
                  <span
                    key={`o-${entry.key}`}
                    className='text-muted-foreground text-sm tabular-nums'
                  >
                    -
                  </span>
                )
              }
              const off = officialFor(entry.key)
              const offText = off ? (off.formattedRange ?? off.formatted) : '-'
              const offRatio = backendRatioFor(entry)
              const offPercent = backendDiscountPercent(offRatio) ?? 0
              const offMarkup = backendMarkupText(offRatio)
              const offTitle = backendRatioTitle(offRatio)
              return (
                <span
                  key={`o-${entry.key}`}
                  className='text-muted-foreground text-sm tabular-nums'
                >
                  <span className='flex flex-col items-start'>
                    <span>
                      {/* 官方价有效即划线，与折扣方向无关。 */}
                      <span className={cn(off != null && 'line-through')}>
                        {offText}
                      </span>
                      {off &&
                        !unitShownInBadge &&
                        unitLabelFor(entry) !== tokenUnitLabel && (
                          <span className='font-normal'>
                            {' '}
                            / {unitLabelFor(entry)}
                          </span>
                        )}
                    </span>
                    {offPercent > 0 && (
                      <span className='text-success-soft-foreground font-semibold'>
                        -{offPercent}%
                      </span>
                    )}
                    {offMarkup != null && (
                      <span
                        className='text-warning-soft-foreground font-semibold'
                        title={offTitle ?? undefined}
                      >
                        x{offMarkup}
                      </span>
                    )}
                  </span>
                </span>
              )
            })}
          </div>
          {dynamicSummary.isMixedBilling && (
            <span className='text-muted-foreground col-span-full text-sm'>
              {t('Token or per-call pricing')}
            </span>
          )}
          {cardExamplePrice && (
            <span className='text-muted-foreground col-span-full text-sm break-words'>
              {cardExamplePrice.label} ≈ {cardExamplePrice.formatted}
            </span>
          )}
        </>
      )
    } else {
      priceSummary = (
        <span className='text-muted-foreground col-span-full'>
          {dynamicSummary.hasUnconfiguredProviders
            ? t('Usage-based billing · price not configured')
            : t('Dynamic Pricing')}
        </span>
      )
    }
  } else if (isUnconfiguredTaskUsage) {
    priceSummary = (
      <span className='text-muted-foreground col-span-full'>
        {t('Usage-based billing · price not configured')}
      </span>
    )
  } else if (isTokenBased) {
    const displayRatio = getDisplayGroupRatio(props.model, props.selectedGroup)
    const dimTypes: { type: PriceType; label: string }[] = [
      { type: 'input', label: t('Input') },
      { type: 'output', label: t('Output') },
      { type: 'cache', label: t('Cache Read') },
      { type: 'create_cache', label: t('Cache Write') },
      { type: 'create_cache_1h', label: t('Cache Write (1h)') },
      { type: 'create_cache_12h', label: t('Cache Write (12h)') },
      { type: 'image', label: t('Image') },
      { type: 'image_output', label: t('Image output') },
      { type: 'image_cache', label: t('Image cache') },
      { type: 'audio_input', label: t('Audio Input') },
      { type: 'audio_output', label: t('Audio Output') },
    ]
    const dims = dimTypes
      .map(({ type, label }) => {
        // Official list price comes from the pricing preset when available;
        // the platform's own ratios may carry the admin discount.
        const presetUSD = getOfficialPresetTokenUSD(officialRatios, type)
        const hasPresetUSD = Number.isFinite(presetUSD)
        // preset 有该模型但缺此维度 → 官方价无从比较，必须显示 "-"；
        // 不能回退用平台自己的 ratio=1 价冒充官方价。
        const hasPresetEntry = officialRatios !== undefined
        const officialComparable = hasPresetUSD || !hasPresetEntry
        // 维度可见性沿用原口径：平台价与官方价都没有可显示数值时不渲染该列。
        // 这里只判断是否存在价格，不参与折扣/溢价计算，后者仍唯一来自后端结果。
        const uterVal = getTokenPriceUSD(props.model, type, displayRatio)
        const officialVal = hasPresetUSD
          ? presetUSD
          : getTokenPriceUSD(props.model, type, 1)
        // 优特-Router：Router销售价没有的维度整列不渲染（含原价行）。
        // 其他渠道沿用双侧判定，避免改变既有渠道的展示行为。
        if (usesRouterSalePriceOnly(props.model)) {
          if (!Number.isFinite(uterVal)) {
            return null
          }
        } else if (!Number.isFinite(uterVal) && !Number.isFinite(officialVal)) {
          return null
        }
        // 折扣/溢价只消费后端统一比较结果；未验证或缺维度时保持静默。
        const comparisonRatio = backendVerifiedDimensionRatio(comparison, type)
        const percent = backendDiscountPercent(comparisonRatio) ?? 0
        const markup = backendMarkupText(comparisonRatio)
        let official = formatOfficialPrice(
          props.model,
          type,
          tokenUnit,
          showRechargePrice,
          priceRate,
          usdExchangeRate
        )
        if (hasPresetUSD) {
          official = formatUSDTokenPrice(
            presetUSD,
            tokenUnit,
            showRechargePrice,
            priceRate,
            usdExchangeRate
          )
        } else if (hasPresetEntry) {
          official = '-'
        }
        return {
          type,
          label,
          uter: formatPrice(
            props.model,
            type,
            tokenUnit,
            showRechargePrice,
            priceRate,
            usdExchangeRate,
            props.selectedGroup
          ),
          official,
          isDiscount: percent > 0,
          percent,
          // 官方价行始终划线：officialComparable 已保证官方价有效且可比
          // （缺维度时为 false、official 显示 '-'），与折扣方向无关。
          officialStrikeable: officialComparable,
          markup: !noBillableSale ? markup : null,
          ratioTitle: backendRatioTitle(comparisonRatio),
        }
      })
      .filter((d) => d != null)
    priceSummary = dims.length > 0 && (
      <div
        className='grid min-w-0 items-baseline gap-x-4 gap-y-1.5'
        style={{
          gridTemplateColumns: `max-content repeat(${dims.length}, minmax(64px, 1fr))`,
        }}
      >
        <span aria-hidden />
        {dims.map((d) => (
          <span key={`h-${d.type}`} className='text-muted-foreground text-sm'>
            {d.label}
          </span>
        ))}
        <span className='text-sm font-semibold whitespace-nowrap'>
          {t('Pricing short sale')}
        </span>
        {dims.map((d) => (
          <span
            key={`u-${d.type}`}
            className='text-sm font-semibold tabular-nums'
          >
            {d.uter}
          </span>
        ))}
        <span className='text-muted-foreground text-sm whitespace-nowrap'>
          {t('Pricing short original')}
        </span>
        {dims.map((d) => (
          <span
            key={`o-${d.type}`}
            className='text-muted-foreground text-sm tabular-nums'
          >
            <span className='flex flex-col items-start'>
              <span
                data-testid='official-price-value'
                className={cn(d.officialStrikeable && 'line-through')}
              >
                {d.official}
              </span>
              {d.isDiscount && (
                <span className='text-success-soft-foreground font-semibold'>
                  -{d.percent}%
                </span>
              )}
              {d.markup != null && (
                <span
                  className='text-warning-soft-foreground font-semibold'
                  title={d.ratioTitle ?? undefined}
                >
                  x{d.markup}
                </span>
              )}
            </span>
          </span>
        ))}
      </div>
    )
  } else {
    // Per-request (and non-dynamic task-usage) billing: a single "Per-request"
    // dimension compared against the official list price, using the same
    // 优特/官方 grid as the token & dynamic cards.
    const presetRequestUSD = getOfficialPresetRequestUSD(officialRatios)
    const hasPresetRequest = Number.isFinite(presetRequestUSD)
    const officialVal = hasPresetRequest
      ? presetRequestUSD
      : props.model.model_price || 0
    const requestRatio = backendVerifiedDimensionRatio(comparison, 'request')
    const percent = backendDiscountPercent(requestRatio) ?? 0
    const markup = !noBillableSale ? backendMarkupText(requestRatio) : null
    const uterLabel = t('Pricing short sale')
    const dims = [
      {
        key: 'request',
        label: t('Per-request'),
        uter: formatRequestPrice(
          props.model,
          showRechargePrice,
          priceRate,
          usdExchangeRate,
          props.selectedGroup
        ),
        official: hasPresetRequest
          ? formatUSDRequestPrice(
              presetRequestUSD,
              showRechargePrice,
              priceRate,
              usdExchangeRate
            )
          : formatOfficialRequestPrice(
              props.model,
              showRechargePrice,
              priceRate,
              usdExchangeRate
            ),
        isDiscount: percent > 0,
        percent,
        // 官方价行始终划线：有有效官方价即划，与折扣方向无关。
        officialStrikeable: Number.isFinite(officialVal) && officialVal > 0,
        markup,
        ratioTitle: backendRatioTitle(requestRatio),
      },
    ]
    priceSummary = (
      <div
        className='grid min-w-0 items-baseline gap-x-4 gap-y-1.5'
        style={{
          gridTemplateColumns: `max-content repeat(${dims.length}, minmax(64px, 1fr))`,
        }}
      >
        {metering.kind !== 'request' && (
          <>
            <span aria-hidden />
            {dims.map((d) => (
              <span
                key={`h-${d.key}`}
                className='text-muted-foreground text-sm'
              >
                {d.label}
              </span>
            ))}
          </>
        )}
        <span className='text-sm font-semibold whitespace-nowrap'>
          {uterLabel}
        </span>
        {dims.map((d) => (
          <span
            key={`u-${d.key}`}
            className='text-sm font-semibold tabular-nums'
          >
            {d.uter}
          </span>
        ))}
        <span className='text-muted-foreground text-sm whitespace-nowrap'>
          {t('Pricing short original')}
        </span>
        {dims.map((d) => (
          <span
            key={`o-${d.key}`}
            className='text-muted-foreground text-sm tabular-nums'
          >
            <span className='flex flex-col items-start'>
              <span
                data-testid='official-price-value'
                className={cn(d.officialStrikeable && 'line-through')}
              >
                {d.official}
              </span>
              {d.isDiscount && (
                <span className='text-success-soft-foreground font-semibold'>
                  -{d.percent}%
                </span>
              )}
              {d.markup != null && (
                <span
                  className='text-warning-soft-foreground font-semibold'
                  title={d.ratioTitle ?? undefined}
                >
                  x{d.markup}
                </span>
              )}
            </span>
          </span>
        ))}
      </div>
    )
  }

  // Video-generation models with a resolution × video-input usage schema get a
  // compact matrix instead of the generic 优特/官方 grid.
  if (resolutionVideoMatrix) {
    priceSummary = (
      <ResolutionVideoPriceMatrix
        className='col-span-full'
        matrix={resolutionVideoMatrix}
        tokenUnitLabel={`${tokenUnitLabel} Tokens`}
      />
    )
  }

  return (
    <Card className='hover:ring-foreground/20 h-full min-w-0 gap-3 transition-colors'>
      <CardHeader className='flex flex-row items-start gap-3'>
        <div
          aria-hidden
          className={cn(
            'flex size-10 shrink-0 items-center justify-center rounded-lg',
            // Colored brand logos sit on their own artwork; the muted tile is
            // only needed behind the explicit missing-logo state.
            !modelIcon && 'bg-muted/50'
          )}
        >
          {modelIcon || (
            <span
              data-testid='model-logo-missing'
              title={t('Model logo unavailable')}
              className='text-muted-foreground flex items-center justify-center'
            >
              <ImageOff className='size-4' />
            </span>
          )}
        </div>
        <div className='min-w-0 flex-1'>
          <Heading
            variant='mono-section-title'
            level={3}
            clamp={2}
            className='[overflow-wrap:anywhere]'
            title={props.model.model_name}
          >
            {props.model.model_name}
            <DiscountTag
              model={props.model}
              officialPrices={props.officialPrices}
              selectedGroup={props.selectedGroup}
              now={
                billingTime === undefined ? undefined : new Date(billingTime)
              }
              className='ml-1.5 align-middle'
            />
          </Heading>
          {props.model.vendor_name && (
            <Text
              as='p'
              variant='caption'
              color='secondary'
              className='mt-1 truncate'
              title={props.model.vendor_name}
            >
              {props.model.vendor_name}
            </Text>
          )}
        </div>
        <CopyButton
          value={props.model.model_name}
          tooltip={t('Copy model name')}
          className='size-(--ds-control-sm)'
          iconClassName='size-4'
        />
      </CardHeader>
      <CardContent className='flex flex-1 flex-col gap-3'>
        <div className='flex min-w-0 flex-col gap-1.5'>
          <p className='text-muted-foreground line-clamp-2 text-sm break-words'>
            {/* 回退链必须包含后端已解析好的单值：只有 description、尚无
                多语副本的历史模型全靠它显示，否则会误报「暂无描述」。 */}
            {localizedDescription ||
              props.model.description ||
              t('No description available.')}
          </p>
          {tags.length > 0 && (
            <div
              role='group'
              aria-label={t('Tags')}
              className='text-muted-foreground flex min-w-0 items-baseline gap-1.5 text-sm'
            >
              <span className='shrink-0'>{t('Tags')}</span>
              <span className='truncate' title={tagLabels.join(', ')}>
                {tagLabels.slice(0, 2).join(', ')}
              </span>
              {tags.length > 2 && (
                <span
                  className='shrink-0'
                  title={tagLabels.slice(2).join(', ')}
                >
                  +{tags.length - 2}
                </span>
              )}
            </div>
          )}
        </div>
        <div
          role='group'
          aria-label={t('Pricing')}
          className='mt-auto flex min-w-0 flex-col gap-1.5'
        >
          <div className='flex flex-wrap items-center gap-1.5'>
            <ModelBillingModeBadge model={props.model} appearance='caption' />
          </div>
          {dynamicSummary?.providerCount && !resolutionVideoMatrix && (
            <span className='text-muted-foreground text-sm break-words'>
              {t('{{count}} providers', {
                count: dynamicSummary.providerCount,
              })}
              {dynamicSummary.hasUnconfiguredProviders &&
                ` · ${t('Not configured for some providers')}`}
            </span>
          )}
          <div className='grid grid-cols-[repeat(auto-fit,minmax(88px,1fr))] gap-x-3 gap-y-2'>
            {priceSummary}
          </div>
        </div>
        {(groups.length > 0 || endpoints.length > 0) && (
          <dl
            className={cn(
              'grid min-w-0 grid-cols-2 gap-3 text-sm',
              (groups.length === 0 || endpoints.length === 0) && 'grid-cols-1'
            )}
          >
            {groups.length > 0 && (
              <div className='flex min-w-0 items-baseline gap-1.5'>
                <dt className='text-muted-foreground shrink-0'>
                  {t('Groups')}
                </dt>
                <dd className='flex min-w-0 items-baseline gap-1'>
                  <span className='truncate' title={groups.join(', ')}>
                    {groups[0]}
                  </span>
                  {groups.length > 1 && (
                    <span
                      className='text-muted-foreground shrink-0'
                      title={groups.slice(1).join(', ')}
                    >
                      +{groups.length - 1}
                    </span>
                  )}
                </dd>
              </div>
            )}
            {endpoints.length > 0 && (
              <div className='flex min-w-0 items-baseline gap-1.5'>
                <dt className='text-muted-foreground shrink-0'>
                  {t('Endpoints')}
                </dt>
                <dd className='flex min-w-0 items-baseline gap-1'>
                  <span className='truncate' title={endpoints.join(', ')}>
                    {endpoints.slice(0, 2).join(', ')}
                  </span>
                  {endpoints.length > 2 && (
                    <span
                      className='text-muted-foreground shrink-0'
                      title={endpoints.slice(2).join(', ')}
                    >
                      +{endpoints.length - 2}
                    </span>
                  )}
                </dd>
              </div>
            )}
          </dl>
        )}
      </CardContent>
      <CardFooter className='mt-auto border-0 bg-transparent pt-0'>
        <ModelPerfBadge
          perf={props.perf}
          className='border-border/60 border-t pt-2'
        >
          <Button
            variant='ghost'
            size='sm'
            onClick={() => props.onClick(props.model.model_name || '')}
          >
            {t('Details')}
            <ChevronRight aria-hidden className='size-4.5' />
          </Button>
        </ModelPerfBadge>
      </CardFooter>
    </Card>
  )
})
