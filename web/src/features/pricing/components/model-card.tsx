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
import { ChevronRight } from 'lucide-react'
import { Fragment, memo, useMemo, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardFooter, CardHeader } from '@/components/ui/card'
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
import { getBillingModeLabelKey } from '../lib/billing-mode'
import {
  formatDynamicUnitPrice,
  formatTaskUsageUnitPrice,
  getCardExamplePrice,
  getDynamicDisplayGroupRatio,
  getDynamicPriceUnitLabelKey,
  getDynamicPricingSummary,
  getDynamicPricingTiers,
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
  formatOfficialPrice,
  formatOfficialRequestPrice,
  formatPrice,
  formatRequestPrice,
  formatUSDRequestPrice,
  formatUSDTokenPrice,
  getOfficialPerImageUSD,
  getOfficialPerSecondUSD,
  getOfficialPresetRequestUSD,
  getOfficialPresetTokenUSD,
  getMarkupMultiplier,
  getTokenPriceUSD,
  hasOnlyNonBillableChannelPrices,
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
  // matching the DiscountTag guard in getDiscountInfo.
  const noBillableSale = hasOnlyNonBillableChannelPrices(props.model)
  const tokenUnitLabel = tokenUnit === 'K' ? '1K' : '1M'
  // 徽标口径必须与价格行同源：wanx-v1 这类上游 schema=null 的按张图片模型，
  // 价格行走 withInferredUsageSchema 推断出的 count 维度，但徽标过去直接读
  // 原始 schema，判成「Dynamic Pricing (/ 1M Tokens)」造成单位误标。
  const billingMode = getBillingModeLabelKey(
    withInferredUsageSchema(props.model)
  )
  const tokenUnitSuffix = `${tokenUnitLabel} Tokens`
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
  // 模型卡片只渲染模型自己的产品 logo；没有自己的 logo 时显示首字母占位，
  // 绝不退化为供应商的公司 logo（运营在「模型-供应商」里设置的那个）。
  // GPT/OpenAI 使用透明底 Mono logo，避免 Avatar 的黑色品牌底。
  const modelIconKey = pricingModelIconKey(
    props.model.icon,
    props.model.model_name
  )
  const modelIcon = modelIconKey ? getLobeIcon(modelIconKey, 28) : null
  const initial = props.model.model_name?.charAt(0).toUpperCase() || '?'
  const isUnconfiguredTaskUsage = isUnconfiguredTaskUsageModel(props.model)
  const billingTime = useBillingTime(props.model.billing_expr)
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
  /**
   * 计费徽标的单位后缀，跟「按量计费 (/ 1M Tokens)」同一套逻辑：单位只在
   * 徽标里写一次，官方价单元格不再重复。任务/动态计费按价格行的真实计费
   * 维度取单位（image_count → /1张 图片，seconds → /1秒 视频），不像过去
   * 那样按表达式能否识别成 Task billing 来猜——wan2.2-s2v-detect 的表达式
   * 被判为 Dynamic Pricing，却同样是每张图片计价（2026-12-03 用户反馈）。
   */
  const taskEntryUnits = new Set(
    (dynamicSummary?.primaryEntries ?? []).map((entry) => entry.unit)
  )
  const isChinese = Boolean(i18n.language?.startsWith('zh'))
  const taskUnitSuffix = (() => {
    if (taskEntryUnits.has('second')) {
      return isChinese ? '（/1秒 视频）' : '（/s video）'
    }
    if (taskEntryUnits.has('count') || taskEntryUnits.has('image')) {
      return isChinese ? '（/1张 图片）' : '（/ image）'
    }
    return null
  })()
  // 有了任务单位就不能再挂 token 单位后缀，否则「动态计费」会同时显示
  // 「/ 1M Tokens」「/张图片」两个互相矛盾的单位。
  const showTokenSuffix =
    taskUnitSuffix == null &&
    (billingMode === 'Dynamic Pricing' || billingMode === 'Token-based')
  // 徽标已经带单位时，官方价单元格不再重复写「/ 张」「/ 秒」。
  const unitShownInBadge = showTokenSuffix || taskUnitSuffix != null
  /**
   * 分时表达式模型的「当前时段价 ÷ 最低时段价」比例。
   *
   * 官方参照价（`official_prices`）只携带一个基准，后端取的是分时表达式里最便宜
   * 的档（offpeak）。而卡片的优特价按 `now` 取当前档（白天是峰时 peak）。若直接
   * 拿「峰时优特价 ÷ 平时官方价」算溢价，deepseek-v4.x 会得到 x2.2；但平台对
   * 所有时段统一加价 10%，正确倍率恒为 x1.1 —— 角标正是用最低档算的。
   *
   * 让价格行的官方价按同一比例缩放，等价于把「峰时优特价」与「峰时官方价」比较，
   * 于是角标与价格行必然显示同一个倍率，结构上不再分叉。非分时模型比例为 1。
   *
   * 只取 input 维度（角标也只看 input）；各时段 input/output/cache 同比例缩放，
   * 用首档比价即足够，且 `getDynamicInputPriceUSD` 与角标同口径。
   */
  const timeTierScale = useMemo(() => {
    if (!dynamicSummary?.isTimePricing) return 1
    const currentInput = dynamicSummary.entries.find(
      (entry) => entry.key === 'p'
    )?.value
    const cheapestInputs: number[] = []
    for (const tier of getDynamicPricingTiers(props.model)) {
      if ('unitPrices' in tier) continue
      const value = Number(tier.inputPrice)
      if (Number.isFinite(value) && value > 0) cheapestInputs.push(value)
    }
    if (
      typeof currentInput !== 'number' ||
      !Number.isFinite(currentInput) ||
      currentInput <= 0 ||
      cheapestInputs.length === 0
    ) {
      return 1
    }
    const cheapest = Math.min(...cheapestInputs)
    const scale = currentInput / cheapest
    return Number.isFinite(scale) && scale > 0 ? scale : 1
  }, [dynamicSummary, props.model])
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
  const officialRatios = props.officialPrices?.[props.model.model_name]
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
    // 分时官方基准取的是最低档（offpeak）；按当前时段比例缩放后再与优特价
    // 比较，角标（x1.1）和价格行倍率才一致，不会一个 1.1 一个 2.2。
    return usd != null ? { usd: usd * timeTierScale, perRequest: false } : null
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
    const officialPerSecond =
      typeof channelOfficial === 'number' &&
      Number.isFinite(channelOfficial) &&
      channelOfficial > 0
        ? channelOfficial
        : getOfficialPerSecondUSD(officialRatios)
    const perSecondDiscount =
      officialPerSecond != null && cardPerSecond < officialPerSecond
        ? Math.round((1 - cardPerSecond / officialPerSecond) * 100)
        : 0
    const perSecondMarkup = getMarkupMultiplier(
      cardPerSecond,
      officialPerSecond ?? Number.NaN
    )
    const fmtPerSecond = (value: number) => `$${Number(value.toFixed(6))}`
    priceSummary = (
      <div className='col-span-full grid min-w-0 grid-cols-2 items-baseline gap-x-4 gap-y-1.5'>
        <span className='text-muted-foreground text-sm'>
          {i18n.language?.startsWith('zh') ? '优特' : 'Uter'}
        </span>
        <span className='text-sm font-semibold tabular-nums'>
          {t('{{price}} / second', { price: fmtPerSecond(cardPerSecond) })}
        </span>
        <span className='text-muted-foreground text-sm whitespace-nowrap'>
          {t('Official')}
        </span>
        <span className='text-muted-foreground text-sm tabular-nums'>
          <span className='flex flex-col items-start'>
            <span className={cn(perSecondDiscount > 0 && 'line-through')}>
              {officialPerSecond != null
                ? t('{{price}} / second', {
                    price: fmtPerSecond(officialPerSecond),
                  })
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
          <code className='text-muted-foreground text-mono mt-1 line-clamp-2 block font-mono break-all'>
            {dynamicSummary.rawExpression}
          </code>
        </div>
      )
    } else if (dynamicSummary.entries.length > 0) {
      const dims = dynamicSummary.entries
      const groupRatio = getDisplayGroupRatio(props.model, props.selectedGroup)
      const isDiscount = groupRatio > 0 && groupRatio < 1
      const discountPercent = isDiscount
        ? Math.round((1 - groupRatio) * 100)
        : 0
      const uterLabel = i18n.language?.startsWith('zh') ? '优特' : 'Uter'
      const officialEntries = officialSummary?.entries ?? []
      // 单维度的任务计费（image_count / seconds）单位已由计费徽标给出，
      // 表头只会重复同一个单位，所以不渲染。token 计费的维度名
      // （Input / Output / Cache Read）与多维度分列仍必须保留。
      const showEntryHeader =
        dims.length > 1 ||
        !(
          dims.length === 1 &&
          dims[0].labelKind === 'schema' &&
          taskUnitSuffix != null
        )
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
            className='col-span-full grid min-w-0 items-baseline gap-x-4 gap-y-1.5'
            style={{
              gridTemplateColumns: `max-content repeat(${dims.length}, minmax(64px, 1fr))`,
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
                    className='text-muted-foreground text-sm'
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
              {t('Official')}
            </span>
            {dims.map((entry) => {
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
                        const tierUterUSD =
                          uterTier != null
                            ? uterTier.value *
                              (dynamicPriceOptions.groupRatioMultiplier ?? 1)
                            : Number.NaN
                        const tierMarkup =
                          !noBillableSale && tier.usd > 0
                            ? getMarkupMultiplier(tierUterUSD, tier.usd)
                            : null
                        // 折扣档（Uter 低于官方）过去什么都不显示，只有溢价档
                        // 有 x1.05 角标 —— ""倍率对多档位生效" 要求每档都显示
                        // 自己的倍率：折扣显示 -40%，与单档 preset 分支同口径。
                        const tierDiscountPercent =
                          !noBillableSale &&
                          Number.isFinite(tierUterUSD) &&
                          tierUterUSD > 0 &&
                          tier.usd > 0 &&
                          tierUterUSD < tier.usd - 1e-9
                            ? Math.round((1 - tierUterUSD / tier.usd) * 100)
                            : 0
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
                              className={cn(
                                'whitespace-nowrap',
                                tierDiscountPercent > 0 && 'line-through'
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
                      {visibleTierSlice(officialEntry.tierPrices).map((tier) => {
                        const uterTier = entry.tierPrices?.find(
                          (candidate) => candidate.label === tier.label
                        )
                        // 与 backendOfficialTiers 分支、单档 preset 分支同一
                        // 口径：按 label 取同档优特价，便宜就划线并显示 -N%。
                        // 过去这一分支只渲染溢价 x1.05，折扣档连 -20% 都没有，
                        // qwen-image-3.0(-pro) 因此看不到任何折扣标记。
                        const tierUterUSD =
                          uterTier != null
                            ? uterTier.value *
                              (dynamicPriceOptions.groupRatioMultiplier ?? 1)
                            : Number.NaN
                        const tierMarkup =
                          !noBillableSale && tier.value > 0
                            ? getMarkupMultiplier(tierUterUSD, tier.value)
                            : null
                        const tierDiscountPercent =
                          !noBillableSale &&
                          Number.isFinite(tierUterUSD) &&
                          tierUterUSD > 0 &&
                          tier.value > 0 &&
                          tierUterUSD < tier.value - 1e-9
                            ? Math.round((1 - tierUterUSD / tier.value) * 100)
                            : 0
                        return (
                          <span
                            key={tier.label}
                            className={cn(
                              'whitespace-nowrap',
                              tierDiscountPercent > 0 && 'line-through'
                            )}
                          >
                            {tier.formatted}（{tierDisplayLabel(tier)}）
                            {tierDiscountPercent > 0 && (
                              <span className='text-success-soft-foreground no-underline ml-1 font-semibold'>
                                -{tierDiscountPercent}%
                              </span>
                            )}
                            {tierMarkup != null && (
                              <span className='text-warning-soft-foreground no-underline ml-1 font-semibold'>
                                x{tierMarkup}
                              </span>
                            )}
                          </span>
                        )
                      })}
                    </span>
                  </span>
                )
              }
              if (preset) {
                const offText = preset.perRequest
                  ? formatTaskUsageUnitPrice(preset.usd, officialFormatOptions)
                  : formatDynamicUnitPrice(preset.usd, officialFormatOptions)
                const uterUSD =
                  entry.value * (dynamicPriceOptions.groupRatioMultiplier ?? 1)
                const dimDiscount =
                  Number.isFinite(uterUSD) &&
                  uterUSD > 0 &&
                  uterUSD < preset.usd - 1e-9
                const dimPercent = dimDiscount
                  ? Math.round((1 - uterUSD / preset.usd) * 100)
                  : 0
                // 溢价：Uter 价高于官方价时给 `x1.05`，不再什么都不显示。
                const dimMarkup = getMarkupMultiplier(uterUSD, preset.usd)
                const dimUnit = unitLabelFor(entry)
                return (
                  <span
                    key={`o-${entry.key}`}
                    className='text-muted-foreground text-sm tabular-nums'
                  >
                    <span className='flex flex-col items-start'>
                      <span>
                        <span className={cn(dimDiscount && 'line-through')}>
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
                          title={`+${Math.round((dimMarkup - 1) * 100)}%`}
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
              return (
                <span
                  key={`o-${entry.key}`}
                  className='text-muted-foreground text-sm tabular-nums'
                >
                  <span className='flex flex-col items-start'>
                    <span>
                      <span
                        className={cn(
                          off != null && isDiscount && 'line-through'
                        )}
                      >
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
                    {isDiscount && (
                      <span className='text-success-soft-foreground font-semibold'>
                        -{discountPercent}%
                      </span>
                    )}
                  </span>
                </span>
              )
            })}
          </div>
          {dynamicSummary.isTimePricing && (
            <span className='text-muted-foreground col-span-full text-sm'>
              {t('Current period price')}
            </span>
          )}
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
      { type: 'image', label: t('Image') },
      { type: 'audio_input', label: t('Audio Input') },
      { type: 'audio_output', label: t('Audio Output') },
    ]
    const dims = dimTypes
      .map(({ type, label }) => {
        const uterVal = getTokenPriceUSD(props.model, type, displayRatio)
        // Official list price comes from the pricing preset when available;
        // the platform's own ratios may carry the admin discount.
        const presetUSD = getOfficialPresetTokenUSD(officialRatios, type)
        const hasPresetUSD = Number.isFinite(presetUSD)
        // preset 有该模型但缺此维度 → 官方价无从比较，必须显示 "-"；
        // 不能回退用平台自己的 ratio=1 价冒充官方价（会造出 $2.1/$2.1
        // 「与官方同价」和虚假折扣）。仅整个模型都没有 preset 条目时，
        // 才沿用 ratio=1 的平台价作参照。
        const hasPresetEntry = officialRatios !== undefined
        const officialComparable = hasPresetUSD || !hasPresetEntry
        const officialVal = hasPresetUSD
          ? presetUSD
          : getTokenPriceUSD(props.model, type, 1)
        if (!Number.isFinite(uterVal) && !Number.isFinite(officialVal)) {
          return null
        }
        const isDiscount =
          officialComparable &&
          Number.isFinite(uterVal) &&
          Number.isFinite(officialVal) &&
          officialVal > 0 &&
          uterVal < officialVal - 1e-12
        const percent = isDiscount
          ? Math.round((1 - uterVal / officialVal) * 100)
          : 0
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
          isDiscount,
          percent,
          markup:
            officialComparable && !noBillableSale
              ? getMarkupMultiplier(uterVal, officialVal)
              : null,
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
          {i18n.language?.startsWith('zh') ? '优特' : 'Uter'}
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
          {t('Official')}
        </span>
        {dims.map((d) => (
          <span
            key={`o-${d.type}`}
            className='text-muted-foreground text-sm tabular-nums'
          >
            <span className='flex flex-col items-start'>
              <span className={cn(d.isDiscount && 'line-through')}>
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
                  title={`+${Math.round((d.markup - 1) * 100)}%`}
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
    const displayRatio = getDisplayGroupRatio(props.model, props.selectedGroup)
    const uterVal = (props.model.model_price || 0) * displayRatio
    const presetRequestUSD = getOfficialPresetRequestUSD(officialRatios)
    const hasPresetRequest = Number.isFinite(presetRequestUSD)
    const officialVal = hasPresetRequest
      ? presetRequestUSD
      : props.model.model_price || 0
    const isDiscount =
      Number.isFinite(uterVal) &&
      Number.isFinite(officialVal) &&
      officialVal > 0 &&
      uterVal < officialVal - 1e-12
    const percent = isDiscount
      ? Math.round((1 - uterVal / officialVal) * 100)
      : 0
    const uterLabel = i18n.language?.startsWith('zh') ? '优特' : 'Uter'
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
        isDiscount,
        percent,
        markup: !noBillableSale
          ? getMarkupMultiplier(uterVal, officialVal)
          : null,
      },
    ]
    priceSummary = (
      <div
        className='grid min-w-0 items-baseline gap-x-4 gap-y-1.5'
        style={{
          gridTemplateColumns: `max-content repeat(${dims.length}, minmax(64px, 1fr))`,
        }}
      >
        <span aria-hidden />
        {dims.map((d) => (
          <span key={`h-${d.key}`} className='text-muted-foreground text-sm'>
            {d.label}
          </span>
        ))}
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
          {t('Official')}
        </span>
        {dims.map((d) => (
          <span
            key={`o-${d.key}`}
            className='text-muted-foreground text-sm tabular-nums'
          >
            <span className='flex flex-col items-start'>
              <span className={cn(d.isDiscount && 'line-through')}>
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
                  title={`+${Math.round((d.markup - 1) * 100)}%`}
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
        tokenUnitLabel={tokenUnitSuffix}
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
            // only needed behind the initial-letter fallback.
            !modelIcon && 'bg-muted/50'
          )}
        >
          {modelIcon || (
            <span className='text-muted-foreground text-sm font-semibold'>
              {initial}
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
            {showTokenSuffix && (
              <span className='text-muted-foreground text-sm whitespace-nowrap'>
                （/ {tokenUnitSuffix}）
              </span>
            )}
            {taskUnitSuffix && (
              <span className='text-muted-foreground text-sm whitespace-nowrap'>
                {taskUnitSuffix}
              </span>
            )}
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
