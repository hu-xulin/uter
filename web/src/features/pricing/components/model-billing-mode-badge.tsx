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

import {
  getBillingMetering,
  type BillingMeteringKind,
} from '../lib/billing-mode'
import type { PricingModel } from '../types'

interface ModelBillingModeBadgeProps {
  model: PricingModel
  appearance?: 'default' | 'caption'
  className?: string
}

/** 计量口径 → i18n 键（方案 B：徽标只表达「按什么单位计费」）。 */
const METERING_LABEL_KEY: Record<BillingMeteringKind, string> = {
  token: 'Token metering',
  request: 'Request metering',
  image: 'Image metering',
  videoSecond: 'Second metering',
  audioSecond: 'Second metering',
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
 * 计费徽标：主标签 = 计费类型 + 单位后缀。
 *
 * 分时计费与按量/按次/按张「同层级」，是互斥的计费类型而非附加子标签：
 * 分时表达式命中时直接把主标签换成「分时计费」，不再并列一个独立徽标。
 * 单位后缀始终按真实计量口径给出（token → / 1M Tokens），因此分时 token
 * 模型显示为「分时计费（/ 1M Tokens）」（2026-12-03 用户要求）。
 *
 * 单位只在此处出现一次，价格行不再重复。所有使用位置（卡片 / 表格列 /
 * 详情页）共用本组件，口径天然一致。
 */
export function ModelBillingModeBadge(props: ModelBillingModeBadgeProps) {
  const { t, i18n } = useTranslation()
  const metering = getBillingMetering(props.model)
  const isCaption = props.appearance === 'caption'
  const isChinese = Boolean(i18n.language?.startsWith('zh'))

  // 分时与计量口径同层级：命中分时表达式时由「分时计费」取代主标签文案，
  // 单位后缀仍按真实计量口径取，避免同时出现两个徽标。
  const labelKey = metering.isTimePricing
    ? 'Time-tiered'
    : METERING_LABEL_KEY[metering.kind]
  const unitSuffix = isChinese
    ? METERING_UNIT_ZH[metering.kind]
    : METERING_UNIT_EN[metering.kind]
  const label = `${t(labelKey)}${unitSuffix}`

  let variant: StatusVariant = 'purple'
  if (metering.kind === 'token') variant = 'info'
  if (
    metering.kind === 'image' ||
    metering.kind === 'videoSecond' ||
    metering.kind === 'audioSecond'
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
