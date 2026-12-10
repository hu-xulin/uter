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
import type { ChannelPurchaseTruthView } from '../types'

/**
 * 采购成本真实性的展示决策（第 11 章 §11.7）。
 *
 * 状态不能只靠颜色表达，因此这里始终返回醒目的文字标识；
 * 估算与未知状态额外给出"禁止参与利润/自动售价"的使用限制文案。
 * 纯函数，不读取 i18n；后端 status_label 已是可直接展示的中文文字标识。
 */
export interface PurchaseTruthBadge {
  text: string
  restriction: string | null
  warning: boolean
}

export function describePurchaseTruth(
  truth: ChannelPurchaseTruthView | undefined
): PurchaseTruthBadge | null {
  if (!truth) return null

  const restriction = truth.eligible_for_profit
    ? null
    : '禁止参与利润计算与自动售价更新'

  const warning =
    truth.legacy_unverified ||
    truth.status === 'CALCULATED_ESTIMATE' ||
    truth.status === 'INFERRED_ESTIMATE' ||
    truth.status === 'UNKNOWN'

  return {
    text: truth.status_label || truth.status,
    restriction,
    warning,
  }
}

/** 是否应在管理端显示采购成本证据详情（需有证据引用）。 */
export function hasPurchaseEvidence(
  truth: ChannelPurchaseTruthView | undefined
): boolean {
  if (!truth) return false
  return Boolean(
    truth.evidence_id || truth.evidence_hash || truth.source_reference
  )
}
