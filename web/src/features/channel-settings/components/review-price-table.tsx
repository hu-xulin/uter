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
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { cn } from '@/lib/utils'

import { getChannelModelPricing } from '../api'
import { canDisplayChannelPrice } from '../lib/channel-price-display'
import {
  amountsFromInternal,
  amountsFromQuote,
  amountsFromTier,
  multiplierLabel,
} from '../lib/discount-display'
import {
  filterPricingRowsToSelectedModels,
  remapPricingRowsForPreview,
} from '../lib/model-mapping-validation'
import {
  isPerUnitTier,
  resolveDisplayPerUnitUSD,
} from '../lib/official-price-display'
import { reviewPricingRow } from '../lib/price-review'
import type {
  ChannelModelPricingRecord,
  ChannelOfficialPricingTier,
  ChannelUpstreamQuoteView,
} from '../types'

type ReviewPriceTableProps = {
  channelId: number
  models?: string[]
  modelMapping?: string
  /**
   * Create-mode read-only catalogue rows. Uter-Claude/GPT do not auto-provision
   * a draft channel, so the saved-channel endpoint has no id to query; the
   * confirmation review must consume the same preview rows shown in the
   * pricing step instead of appearing empty.
   */
  previewItems?: ChannelModelPricingRecord[]
}

function formatUsd(value: number | undefined): string {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  return `$${value.toFixed(value > 0 && value < 0.01 ? 6 : 4)}`
}

function unitLabel(
  unit: string | undefined,
  t: (key: string) => string
): string {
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
      return unit ?? ''
  }
}

/** 与原价 / 售价列共用的金额格式：per-unit 单值，token 模型 input / output。 */
function amountLabel(
  tier: ChannelOfficialPricingTier | ChannelUpstreamQuoteView | undefined,
  t: (key: string) => string
): string {
  if (!tier) return t('Not available')
  if (isPerUnitTier(tier)) {
    return `${formatUsd(resolveDisplayPerUnitUSD(tier))} · ${unitLabel(tier.unit, t)}`
  }
  return `${formatUsd(tier.input_per_million_usd)} / ${formatUsd(tier.output_per_million_usd)}`
}

/**
 * 「其他与确认 → 确认」区块下方的价格复核表（五个优特自建渠道共用）。
 *
 * 逐模型展示六列：渠道原价 / 渠道售价 / 渠道折扣 / 优特原价 / 优特售价 /
 * 优特折扣、复核状态。折扣统一用 x0.5 倍率口径：
 *   渠道折扣 = 渠道售价 ÷ 渠道原价
 *   优特折扣 = 优特售价 ÷ 优特原价
 * 两列折扣都只展示首个倍率：同一分组的 input/output 倍率相同，重复显示
 * `x0.15 / x0.15` 是冗余；只收敛展示口径，复核判定仍逐维进行。
 * 复核状态优先消费后端 self_check_state：Uter-Router 行的卡片原价、渠道
 * 原价、渠道售价、优特售价逐维算术一致性由后端统一裁定；没有后端结论时
 * 才回退到 lib/price-review 的本地只读判定。表头在任何数据状态下都渲染；
 * 没有同步到价格时只显示空表头与提示。
 */
export function ReviewPriceTable(props: ReviewPriceTableProps) {
  const { t } = useTranslation()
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
    enabled: props.channelId > 0,
    retry: false,
    meta: { errorToast: false },
  })
  const items = useMemo(() => {
    const sourceRows =
      props.channelId > 0
        ? (query.data?.data?.items ?? [])
        : (props.previewItems ?? [])
    const remapped = remapPricingRowsForPreview(
      sourceRows,
      props.modelMapping ?? '',
      props.models ?? []
    )
    return filterPricingRowsToSelectedModels(remapped, props.models ?? [])
  }, [
    props.channelId,
    props.previewItems,
    query.data?.data?.items,
    props.modelMapping,
    props.models,
  ])

  const columns =
    'grid grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,0.8fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,0.8fr)_minmax(0,0.7fr)]'
  return (
    <section className='space-y-2' data-channel-form-stack='review-price'>
      <div>
        <p className='font-medium'>{t('Price review')}</p>
        <p className='text-muted-foreground text-sm'>
          {t('Review the channel discount and Uter discount for every model.')}
        </p>
      </div>
      <div className='max-h-80 overflow-y-auto rounded-md border text-sm'>
        <div
          className={`${columns} bg-muted sticky top-0 z-10 gap-2 border-b px-3 py-2 font-medium`}
        >
          <span>{t('Model')}</span>
          <span>{t('Channel original price')}</span>
          <span>{t('Channel sale price')}</span>
          <span>{t('Channel discount')}</span>
          <span>{t('Uter original price')}</span>
          <span>{t('Uter sale price')}</span>
          <span>{t('Uter discount')}</span>
          <span>{t('Review status')}</span>
        </div>
        {items.length === 0 ? (
          <p className='text-muted-foreground px-3 py-4 text-sm'>
            {props.channelId > 0
              ? t(
                  'No channel pricing records yet. Sync the channel catalog first.'
                )
              : t('Create a draft channel to fetch prices.')}
          </p>
        ) : (
          items.map((item: ChannelModelPricingRecord) => {
            const channelOriginal = item.official?.channel_original_price
            const uterOriginal = item.official?.card_original_price
            const channelSaleVisible = canDisplayChannelPrice(item)
            const channelAmounts = amountsFromQuote(item.upstream_quote)
            const channelDiscount = channelSaleVisible
              ? multiplierLabel(
                  channelAmounts,
                  amountsFromTier(channelOriginal),
                  true
                )
              : '—'
            const uterAmounts = amountsFromInternal(item.internal)
            const uterDiscount = multiplierLabel(
              uterAmounts,
              amountsFromTier(uterOriginal),
              true
            )
            const review = reviewPricingRow(item)
            return (
              <div
                key={item.model_name}
                className={`${columns} items-center gap-2 border-b px-3 py-2 last:border-b-0`}
              >
                <span className='font-mono break-words'>{item.model_name}</span>
                <span className='tabular-nums'>
                  {amountLabel(channelOriginal, t)}
                </span>
                <span className='tabular-nums'>
                  {channelSaleVisible
                    ? amountLabel(item.upstream_quote, t)
                    : t('Not available')}
                </span>
                <span className='tabular-nums'>{channelDiscount}</span>
                <span className='tabular-nums'>
                  {amountLabel(uterOriginal, t)}
                </span>
                <span className='tabular-nums'>
                  {item.internal
                    ? internalAmountLabel(item, t)
                    : t('Not configured')}
                </span>
                <span className='tabular-nums'>{uterDiscount}</span>
                <span
                  className={cn(
                    'tabular-nums',
                    review.status === 'error'
                      ? 'text-destructive'
                      : 'text-success'
                  )}
                  title={reviewReasonText(review.codes, t)}
                >
                  {review.status === 'error' ? t('Incorrect') : t('Correct')}
                </span>
              </div>
            )
          })
        )}
      </div>
    </section>
  )
}

/**
 * 复核失败原因码 → 七语言可读提示。原因码来自 lib/price-review 的二值判定，
 * 只描述本地自洽性问题；真值是否等于上游账号报价仍需人工登录核对。
 */
function reviewReasonText(
  codes: Array<keyof ReturnType<typeof reviewPricingRow>['reasons']>,
  t: (key: string) => string
): string {
  const labels: Record<string, string> = {
    untrustedChannelQuote: t('Channel sale price source is not authoritative'),
    channelDiscountInvalid: t(
      'Channel discount must be a positive finite number'
    ),
    uterDiscountInvalid: t('Uter discount must be a positive finite number'),
    missingDimension: t('Required price dimension is missing'),
    backendSelfCheckFailed: t('Backend pricing self-check failed'),
  }
  return codes.map((code) => labels[code] ?? code).join(' · ')
}

/** 优特售价列：tiered_expr 用首档系数展示，其余按计费金额展示。 */
function internalAmountLabel(
  item: ChannelModelPricingRecord,
  t: (key: string) => string
): string {
  const amounts = amountsFromInternal(item.internal)
  if (amounts.perUnit !== undefined) {
    return `${formatUsd(amounts.perUnit)} · ${unitLabel(amounts.unit, t)}`
  }
  if (amounts.input !== undefined || amounts.output !== undefined) {
    return `${formatUsd(amounts.input)} / ${formatUsd(amounts.output)}`
  }
  return t('Not configured')
}
