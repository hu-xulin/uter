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
import { useQuery } from '@tanstack/react-query'
import { useMemo, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'

import { getChannelModelPricing } from '../api'
import { usesSixPricePreview } from '../constants'
import { canDisplayChannelPrice } from '../lib/channel-price-display'
import {
  filterPricingRowsToSelectedModels,
  remapPricingRowsForPreview,
} from '../lib/model-mapping-validation'
import {
  isPerUnitTier,
  officialUnavailableI18nKey,
  resolveBillingExpressionDisplay,
  resolveDisplayPerUnitUSD,
  resolveOfficialDisplayTier,
} from '../lib/official-price-display'
import { formatPurchaseCost } from '../lib/purchase-cost-display'
import {
  priceBasisI18nKey,
  usesRouterPriceNames,
} from '../lib/router-price-labels'
import type {
  ChannelModelPricingRecord,
  ChannelOfficialPricingTier,
  ChannelOfficialPricingView,
  ChannelUpstreamQuoteView,
} from '../types'

type FetchedPricePreviewProps = {
  channelId: number
  /** 1002/1003/1004/1005 品牌渠道展示多价列；优特-Router 专享五价顺序。 */
  channelType?: number
  modelMapping?: string
  models?: string[]
  setupState?: 'idle' | 'creating' | 'failed'
  setupError?: string | null
  fetchState?: 'idle' | 'running' | 'done' | 'failed'
  onRetrySetup?: () => void
  onRetryFetch?: () => void
}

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

type TokenPriceTierLike = {
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  create_cache_per_million_usd?: number
  create_cache_1h_per_million_usd?: number
  create_cache_12h_per_million_usd?: number
  image_input_per_million_usd?: number
  image_output_per_million_usd?: number
  image_cache_per_million_usd?: number
  audio_input_per_million_usd?: number
  audio_output_per_million_usd?: number
}

/**
 * 六价预览表的 token 价格单元格：input/output 保持原有紧凑格式，只有后端
 * 实际下发额外维度时才追加。这样不会把「上游没报价」伪装成有价，也不会
 * 让历史快照因为新增字段而全表变长。
 */
function tokenPriceLabel(
  tier: TokenPriceTierLike,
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
  add(t('Cache Write (1h)'), tier.create_cache_1h_per_million_usd)
  add(t('Cache Write (12h)'), tier.create_cache_12h_per_million_usd)
  add(t('Image input'), tier.image_input_per_million_usd)
  add(t('Image output'), tier.image_output_per_million_usd)
  add(t('Image cache'), tier.image_cache_per_million_usd)
  add(t('Audio input'), tier.audio_input_per_million_usd)
  add(t('Audio output'), tier.audio_output_per_million_usd)
  return extras.length > 0 ? `${base} · ${extras.join(' · ')}` : base
}

function officialLabel(
  tier: ChannelOfficialPricingTier | undefined,
  t: (key: string) => string
): string {
  if (!tier) return t('Not available')
  if (isPerUnitTier(tier)) {
    return `${formatUsd(resolveDisplayPerUnitUSD(tier))} · ${unitLabel(tier.unit, t)}`
  }
  return tokenPriceLabel(tier, t)
}

function quoteLabel(
  quote: ChannelUpstreamQuoteView | undefined,
  t: (key: string) => string
): string {
  if (!quote) return t('Not available')
  if (isPerUnitTier(quote)) {
    // The quote's own per_unit_usd is often empty for multi-resolution rows;
    // its first tier carries the normalized component amounts.
    const amount =
      resolveDisplayPerUnitUSD(quote) ??
      resolveDisplayPerUnitUSD(quote.tiers?.[0])
    return `${formatUsd(amount)} · ${unitLabel(quote.unit, t)}`
  }
  return tokenPriceLabel(quote, t)
}

/**
 * 渠道折扣 = 渠道价 / 官方价，逐维度计算。比值必须是有限正数；官方价为 0
 * 或字段缺失时无法算折扣，返回不可用而不是 Infinity / NaN。
 */
function formatRatio(
  numerator: number | undefined,
  denominator: number | undefined
): string {
  if (
    typeof numerator !== 'number' ||
    !Number.isFinite(numerator) ||
    typeof denominator !== 'number' ||
    !Number.isFinite(denominator) ||
    denominator <= 0
  ) {
    return '—'
  }
  return (numerator / denominator).toFixed(4)
}

/**
 * 折扣列与官方价 / 渠道价两列共用同一组 tier 解析结果，保证三列口径一致：
 * per-unit 模型只显示单值，token 模型显示 input / output 两个维度。
 * 任一维度缺值时只显示可计算的维度；全部缺值才返回不可用。
 */
function discountLabel(
  officialTier: ChannelOfficialPricingTier | undefined,
  quote: ChannelUpstreamQuoteView | undefined
): string {
  // 折扣是派生列，任何无法计算的情形都显示破折号：既不和「官方价 / 渠道价」
  // 列的 "Not available" 文案混淆，也不会渲染出 Infinity / NaN。
  if (!officialTier || !quote) return '—'

  if (isPerUnitTier(officialTier) || isPerUnitTier(quote)) {
    const officialAmount = resolveDisplayPerUnitUSD(officialTier)
    const quoteAmount =
      resolveDisplayPerUnitUSD(quote) ??
      resolveDisplayPerUnitUSD(quote.tiers?.[0])
    return formatRatio(quoteAmount, officialAmount)
  }

  const input = formatRatio(
    quote.input_per_million_usd,
    officialTier.input_per_million_usd
  )
  const output = formatRatio(
    quote.output_per_million_usd,
    officialTier.output_per_million_usd
  )
  if (input === '—' && output === '—') return '—'
  if (output === '—') return input
  if (input === '—') return output
  return `${input} / ${output}`
}

/** 表达式维度的展示文案：只列系数，不把系数当价格身份。 */
function expressionLabel(
  official: ChannelOfficialPricingView | undefined,
  t: (key: string) => string
): string {
  const parsed = resolveBillingExpressionDisplay(official)
  // 无表达式时留空而非破折号：破折号是折扣列的语义（无法计算），
  // 两列同时出现会误导运营，也会破坏既有的折扣列断言。
  if (parsed.status === 'missing') return ''
  if (parsed.status === 'unsupported') return t('Expression is not executable')
  if (parsed.dimensions.length === 0) return t('Executable expression')
  return parsed.dimensions
    .map((dimension) => `${dimension.label} ×${dimension.coefficient}`)
    .join(', ')
}

/**
 * 折扣比例：渠道销售价 / 优特官方价。中文界面沿用「折」（×10，两位小数，
 * 0.1390 → "1.39折"）；其余语言用百分比（×100，一位小数，→ "13.9%"），
 * 避免在非中文界面漏出中文折扣单位。任一维度缺失返回 '—'，不渲染 Infinity / NaN。
 * 优特官方价是计费表达式首档系数原值，与官网官方价无关。
 */
function discountRateLabel(
  cardTier: ChannelOfficialPricingTier | undefined,
  quote: ChannelUpstreamQuoteView | undefined,
  isChinese: boolean
): string {
  const formatRate = (value: string) => {
    if (value === '—') return '—'
    const rate = Number(value)
    if (!Number.isFinite(rate)) return '—'
    return isChinese
      ? `${(rate * 10).toFixed(2)}折`
      : `${(rate * 100).toFixed(1)}%`
  }
  if (!cardTier || !quote) return '—'
  if (isPerUnitTier(cardTier) || isPerUnitTier(quote)) {
    const base = resolveDisplayPerUnitUSD(cardTier)
    const sale =
      resolveDisplayPerUnitUSD(quote) ??
      resolveDisplayPerUnitUSD(quote.tiers?.[0])
    return formatRate(formatRatio(sale, base))
  }
  const inputRate = formatRatio(
    quote.input_per_million_usd,
    cardTier.input_per_million_usd
  )
  const outputRate = formatRatio(
    quote.output_per_million_usd,
    cardTier.output_per_million_usd
  )
  if (inputRate === '—' && outputRate === '—') return '—'
  if (outputRate === '—') return formatRate(inputRate)
  if (inputRate === '—') return formatRate(outputRate)
  return `${formatRate(inputRate)} / ${formatRate(outputRate)}`
}

type SixPricePreviewTableProps = {
  items: ChannelModelPricingRecord[]
  channelType?: number | null
}

/**
 * 品牌渠道价格预览表。优特-Router 只需要官网原价、渠道原价、优特原价、
 * 渠道售价、优特进价五类价格；其余品牌渠道继续展示原有的多价 + 折扣 + 表达式列。
 */
export function SixPricePreviewTable(props: SixPricePreviewTableProps) {
  const { t, i18n } = useTranslation()
  if (usesRouterPriceNames(props.channelType)) {
    return (
      <UterRoutePricePreviewTable
        items={props.items}
        channelType={props.channelType}
      />
    )
  }
  const columns =
    'grid grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,0.9fr)_minmax(0,1.4fr)]'
  return (
    <div className='max-h-80 overflow-y-auto rounded-md border text-sm'>
      <div
        className={`${columns} bg-muted sticky top-0 z-10 gap-2 border-b px-3 py-2 font-medium`}
      >
        <span>{t('Model')}</span>
        <span>{t(priceBasisI18nKey('official', props.channelType))}</span>
        <span>{t(priceBasisI18nKey('uter_official', props.channelType))}</span>
        <span>
          {t(priceBasisI18nKey('channel_original', props.channelType))}
        </span>
        <span>{t(priceBasisI18nKey('channel', props.channelType))}</span>
        <span>{t('Discount rate')}</span>
        <span>{t('Billing expression')}</span>
      </div>
      {props.items.map((item) => {
        const officialTier = resolveOfficialDisplayTier(item.official)
        const cardTier = item.official?.card_original_price
        const channelOriginalTier = item.official?.channel_original_price
        return (
          <div
            key={item.model_name}
            className={`${columns} items-center gap-2 border-b px-3 py-2 last:border-b-0`}
          >
            <span className='font-mono break-words'>{item.model_name}</span>
            <span className='tabular-nums'>
              {officialTier
                ? officialLabel(officialTier, t)
                : t(officialUnavailableI18nKey(item.official))}
            </span>
            <span className='tabular-nums'>
              {cardTier ? officialLabel(cardTier, t) : t('Not available')}
            </span>
            <span className='tabular-nums'>
              {channelOriginalTier
                ? officialLabel(channelOriginalTier, t)
                : t('Not available')}
            </span>
            <span className='tabular-nums'>
              {canDisplayChannelPrice(item)
                ? quoteLabel(item.upstream_quote, t)
                : t('Not available')}
            </span>
            <span className='tabular-nums'>
              {canDisplayChannelPrice(item)
                ? discountRateLabel(
                    cardTier,
                    item.upstream_quote,
                    Boolean(i18n.language?.startsWith('zh'))
                  )
                : '—'}
            </span>
            <span className='text-muted-foreground break-words'>
              {expressionLabel(item.official, t)}
            </span>
          </div>
        )
      })}
    </div>
  )
}

/**
 * 优特-Router 创建渠道预览专属五价表，按运营口径排列：
 * 官网原价（①）、渠道原价（③）、优特原价（②）、渠道售价（④）、
 * 优特进价（⑤）。折扣比例与计费表达式不属于用户要求的五类价格，
 * 优特销售价（⑥）是定价规则产物，也不在本表展示，避免把规则产物
 * 混成目录价。
 */
function UterRoutePricePreviewTable(props: SixPricePreviewTableProps) {
  const { t } = useTranslation()
  const columns =
    'grid grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)]'
  return (
    <div className='max-h-80 overflow-y-auto rounded-md border text-sm'>
      <div
        className={`${columns} bg-muted sticky top-0 z-10 gap-2 border-b px-3 py-2 font-medium`}
      >
        <span>{t('Model')}</span>
        <span>{t(priceBasisI18nKey('official', props.channelType))}</span>
        <span>
          {t(priceBasisI18nKey('channel_original', props.channelType))}
        </span>
        <span>{t(priceBasisI18nKey('uter_official', props.channelType))}</span>
        <span>{t(priceBasisI18nKey('channel', props.channelType))}</span>
        <span>{t(priceBasisI18nKey('purchase', props.channelType))}</span>
      </div>
      {props.items.map((item) => {
        const officialTier = resolveOfficialDisplayTier(item.official)
        const channelOriginalTier = item.official?.channel_original_price
        const cardTier = item.official?.card_original_price
        return (
          <div
            key={item.model_name}
            className={`${columns} items-center gap-2 border-b px-3 py-2 last:border-b-0`}
          >
            <span className='font-mono break-words'>{item.model_name}</span>
            <span className='tabular-nums'>
              {officialTier
                ? officialLabel(officialTier, t)
                : t(officialUnavailableI18nKey(item.official))}
            </span>
            <span className='tabular-nums'>
              {channelOriginalTier
                ? officialLabel(channelOriginalTier, t)
                : t('Not available')}
            </span>
            <span className='tabular-nums'>
              {cardTier ? officialLabel(cardTier, t) : t('Not available')}
            </span>
            <span className='tabular-nums'>
              {canDisplayChannelPrice(item)
                ? quoteLabel(item.upstream_quote, t)
                : t('Not available')}
            </span>
            <span className='tabular-nums'>
              {formatPurchaseCost(item.purchase, t)}
            </span>
          </div>
        )
      })}
    </div>
  )
}

/**
 * Shared table body for both the saved-channel price preview and the
 * pre-creation catalogue preview. One formatter keeps the two views identical.
 *
 * 官方价 / 渠道价 / 计费表达式三列彼此独立：表达式只展示上游计费规则，
 * 绝不参与官方价或渠道价的判定，也不参与任何内部售价或扣费计算。
 */
export function PricePreviewTable({
  items,
}: {
  items: ChannelModelPricingRecord[]
}) {
  const { t } = useTranslation()
  return (
    <div className='max-h-80 overflow-y-auto rounded-md border text-sm'>
      {/* 表头固定在滚动容器顶部：只滚动下面的价格行，滚动时行不会从半透明
          背景下透出来，所以这里用不透明的 bg-muted。 */}
      <div className='bg-muted sticky top-0 z-10 grid grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,0.8fr)_minmax(0,1.4fr)] gap-2 border-b px-3 py-2 font-medium'>
        <span>{t('Model')}</span>
        <span>{t('Official price')}</span>
        <span>{t('Channel price')}</span>
        <span>{t('Channel discount')}</span>
        <span>{t('Billing expression')}</span>
      </div>
      {items.map((item) => {
        const officialTier = resolveOfficialDisplayTier(item.official)
        return (
          <div
            key={item.model_name}
            className='grid grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,0.8fr)_minmax(0,1.4fr)] items-center gap-2 border-b px-3 py-2 last:border-b-0'
          >
            <span className='font-mono break-words'>{item.model_name}</span>
            <span className='tabular-nums'>
              {officialTier
                ? officialLabel(officialTier, t)
                : t(officialUnavailableI18nKey(item.official))}
            </span>
            <span className='tabular-nums'>
              {canDisplayChannelPrice(item)
                ? quoteLabel(item.upstream_quote, t)
                : t('Not available')}
            </span>
            <span className='tabular-nums'>
              {canDisplayChannelPrice(item)
                ? discountLabel(officialTier, item.upstream_quote)
                : '—'}
            </span>
            <span className='text-muted-foreground break-words'>
              {expressionLabel(item.official, t)}
            </span>
          </div>
        )
      })}
    </div>
  )
}

/**
 * Read-only view of the official and channel prices a catalog sync wrote for
 * this channel. Used by the creation wizard's "fetch prices" step; draft and
 * fetch progress are handled inline so the operator never triggers them.
 */
export function FetchedPricePreview(props: FetchedPricePreviewProps) {
  const { t } = useTranslation()
  const ready = props.channelId > 0
  // Include the model selection in the key: in the edit wizard the operator
  // can reselect models in the previous step, and the pricing rows are only a
  // client-side filter over this cached query. Without the signature the new
  // selection keeps showing stale rows and the newly picked models look
  // permanently unavailable until the channel is reopened.
  // Sort so a pure reordering of the same set does not refetch.
  const modelSignature = (props.models ?? [])
    .map((name) => String(name).trim())
    .filter(Boolean)
    .sort()
    .join(',')
  const query = useQuery({
    queryKey: [
      'channel-setting-channel-model-pricing',
      props.channelId,
      modelSignature,
    ],
    queryFn: () => getChannelModelPricing(props.channelId),
    enabled: ready,
    retry: false,
    meta: { errorToast: false },
  })
  // Order matters: remap first so an unsaved redirect alias inherits its
  // upstream price, then restrict the view to the models this channel serves.
  // Without the second step a catalog sync's historical rows (batch/operator
  // rows are never deleted) show up as unavailable models in the fetch step.
  const items: ChannelModelPricingRecord[] = useMemo(() => {
    const selectedModels = props.models ?? []
    const remapped = remapPricingRowsForPreview(
      query.data?.data?.items ?? [],
      props.modelMapping ?? '',
      selectedModels
    )
    return filterPricingRowsToSelectedModels(remapped, selectedModels)
  }, [query.data?.data?.items, props.modelMapping, props.models])

  let body: ReactNode
  if (props.setupState === 'failed') {
    body = (
      <div className='space-y-2 rounded-lg border border-dashed p-4 text-sm'>
        <p className='text-destructive'>
          {props.setupError || t('Failed to prepare the draft channel')}
        </p>
        {props.onRetrySetup ? (
          <Button
            type='button'
            size='sm'
            variant='outline'
            onClick={props.onRetrySetup}
          >
            {t('Retry')}
          </Button>
        ) : null}
      </div>
    )
  } else if (!ready) {
    // channelId 0 means no draft exists yet. The create wizard deliberately
    // never writes a channel behind the operator's back, so expose that
    // explicit action here; otherwise this step is a dead end with only a
    // permanent "Preparing..." message and no way to proceed.
    body = (
      <div className='space-y-2 rounded-lg border border-dashed p-4 text-sm'>
        <p className='text-muted-foreground'>
          {t('Create a draft channel to fetch prices.')}
        </p>
        {props.onRetrySetup ? (
          <Button
            type='button'
            size='sm'
            variant='outline'
            onClick={props.onRetrySetup}
          >
            {t('Create draft channel')}
          </Button>
        ) : null}
      </div>
    )
  } else if (props.fetchState === 'running') {
    body = <p className='text-muted-foreground text-sm'>{t('Syncing...')}</p>
  } else if (props.fetchState === 'failed') {
    body = (
      <div className='space-y-2 rounded-lg border border-dashed p-4 text-sm'>
        <p className='text-destructive'>
          {t('Failed to fetch prices from the catalog')}
        </p>
        {props.onRetryFetch ? (
          <Button
            type='button'
            size='sm'
            variant='outline'
            onClick={props.onRetryFetch}
          >
            {t('Retry')}
          </Button>
        ) : null}
      </div>
    )
  } else if (query.isLoading) {
    body = <p className='text-muted-foreground text-sm'>{t('Loading...')}</p>
  } else if (items.length === 0) {
    body = (
      <p className='text-muted-foreground rounded-lg border border-dashed p-4 text-sm'>
        {t('No prices fetched yet. Sync the channel catalog first.')}
      </p>
    )
  } else if (usesSixPricePreview(props.channelType)) {
    body = (
      <SixPricePreviewTable items={items} channelType={props.channelType} />
    )
  } else {
    body = <PricePreviewTable items={items} />
  }

  return (
    <section className='space-y-2' aria-live='polite'>
      <div>
        <Label>{t('Fetched prices')}</Label>
        <p className='text-muted-foreground text-sm'>
          {t('Official and channel prices from the synced catalog.')}
        </p>
      </div>
      {body}
    </section>
  )
}
