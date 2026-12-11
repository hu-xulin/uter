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

import { DiscountBadge } from '@/components/ui/discount-badge'

import { usePricingComparisonResult } from '../hooks/use-pricing-comparison-hooks'
import { backendBadgeViewFromResult } from '../lib/backend-comparison'
import type { PricingComparisonResult, PricingModel } from '../types'

export type DiscountTagProps = {
  model: PricingModel
  /** 仅用于测试注入或服务端预取；生产链路统一从后端比较结果上下文读取。 */
  comparison?: PricingComparisonResult
  officialPrices?: Record<string, Record<string, number>>
  selectedGroup?: string
  /**
   * 旧调用保留字段。分时档位已由统一比较 API 的 at 参数冻结，组件不再本地求值。
   */
  now?: Date
  className?: string
}

/**
 * 模型名后的价格对比角标，唯一公式是「⑥优特售价 ÷ ③优特原价」。倍率文本
 * 与配色都来自后端统一比较 API，前端只消费结果、不做本地计算：
 *
 * - **折扣**：平台价低于官方价 → 绿色 `x0.6`。
 * - **溢价**：平台价高于官方价 → 红色 `x1.05`。
 * - **持平**：价差两位小数取整回 1 → 中性灰 `x1.0`（用户 2026-11-02 裁定）。
 *
 * 后端未返回 badge、接口失败或明确 NOT_COMPARABLE 时保持静默。这里不存在
 * 本地算法回退：同一张卡片不能一边显示后端角标、一边用另一套规则造价差。
 */
export const DiscountTag = memo(function DiscountTag(props: DiscountTagProps) {
  const fetched = usePricingComparisonResult(props.model, props.selectedGroup)
  const badge = backendBadgeViewFromResult(props.comparison ?? fetched)
  if (!badge) return null

  return (
    <DiscountBadge
      ratio={badge.ratio}
      className={props.className}
      title={badge.title}
    >
      x{badge.text}
    </DiscountBadge>
  )
})
