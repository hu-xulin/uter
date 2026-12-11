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
import { useTranslation } from 'react-i18next'

import { StatusBadge, type StatusVariant } from '@/components/status-badge'
import { cn } from '@/lib/utils'

import type { BillingMeteringKind } from '../lib/billing-mode'
import {
  cardBillingKindInfo,
  getCardBilling,
  type CardBillingKind,
} from '../lib/card-billing-kind'
import type { PricingModel } from '../types'

interface ModelBillingModeBadgeProps {
  model: PricingModel
  appearance?: 'default' | 'caption'
  className?: string
}

/**
 * 计费种类 → 计量口径（单位后缀）。
 *
 * 单位后缀由**计费种类**决定，而不是另建一张标签表：12 种计费种类各自
 * 固定对应一种计量口径（token / image / second / request），由真源表
 * `CARD_BILLING_KINDS` 派生，杜绝两处漂移。
 */
const KIND_METERING: Record<CardBillingKind, BillingMeteringKind> = {
  token_single: 'token',
  token_context: 'token',
  token_time_gated: 'token',
  token_ratio: 'token',
  image_token: 'token',
  image_call: 'image',
  image_second: 'videoSecond',
  video_second: 'videoSecond',
  video_call: 'request',
  audio_second: 'audioSecond',
  audio_call: 'request',
  token_call: 'request',
}

/** 计量口径 → 中文单位后缀（与价格行同源，/ 后保留一个空格）。 */
const METERING_UNIT_ZH: Record<BillingMeteringKind, string> = {
  token: '（/ 1M Tokens）',
  request: '（/ 1次）',
  image: '（/ 1张 图片）',
  videoSecond: '（/ 1秒 视频）',
  audioSecond: '（/ 1秒 音频）',
}

/** 非中文单位后缀：用半角括号，避免中文全角括号漏进英文界面。 */
const METERING_UNIT_EN: Record<BillingMeteringKind, string> = {
  token: '(/ 1M Tokens)',
  request: '(/ 1 request)',
  image: '(/ image)',
  videoSecond: '(/s video)',
  audioSecond: '(/s audio)',
}

/**
 * 计费徽标：主标签 = 计费种类 + 单位后缀。
 *
 * 主标签文案直接取自计费种类真源表（`CARD_BILLING_KINDS`），与侧栏
 * 「定价类型」筛选共用同一份 labelKey，不会出现标签与筛选口径不一致。
 * 单位后缀始终按真实计量口径给出（token → / 1M Tokens）。
 *
 * 单位只在此处出现一次，价格行不再重复。所有使用位置（卡片 / 表格列 /
 * 详情页）共用本组件，口径天然一致。
 */
export function ModelBillingModeBadge(props: ModelBillingModeBadgeProps) {
  const { t, i18n } = useTranslation()
  const billing = getCardBilling(props.model)
  const isCaption = props.appearance === 'caption'
  const isChinese = Boolean(i18n.language?.startsWith('zh'))

  // 计费种类决定主标签文案与单位后缀，二者同源于真源表。
  const info = cardBillingKindInfo(billing.kind)
  const labelKey = info?.labelKey ?? 'Token metering'
  const metering = KIND_METERING[billing.kind]
  const unitSuffix = isChinese
    ? METERING_UNIT_ZH[metering]
    : METERING_UNIT_EN[metering]
  const label = `${t(labelKey)}${unitSuffix}`

  let variant: StatusVariant = 'purple'
  if (metering === 'token') variant = 'info'
  if (
    metering === 'image' ||
    metering === 'videoSecond' ||
    metering === 'audioSecond'
  ) {
    variant = 'warning'
  }

  return (
    <span className='inline-flex flex-wrap items-center gap-1.5'>
      <StatusBadge
        label={label}
        variant={variant}
        type={isCaption ? 'text' : undefined}
        copyable={false}
        size='sm'
        className={cn(isCaption && 'text-sm font-normal', props.className)}
      />
    </span>
  )
}
