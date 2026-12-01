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
import { resolveModelIconKey } from '@/lib/lobe-icon'

import { EXCLUDED_GROUPS, FILTER_ALL, QUOTA_TYPE_VALUES } from '../constants'
import type { PricingModel } from '../types'
import { canonicalVendorName } from './vendor-normalize'

// ----------------------------------------------------------------------------
// Model Helper Utilities
// ----------------------------------------------------------------------------

/**
 * Plaza-only view of the model list. A channel's batch redirect publishes
 * request aliases in place of raw upstream names; the backend keeps both rows
 * in the payload for billing/schema consumers and flags the stale ones, so
 * only the plaza drops them here.
 */
export function excludeRedirectedUpstreams<T extends object>(models: T[]): T[] {
  return models.filter(
    (model) =>
      !('hidden_by_redirect' in model && model.hidden_by_redirect === true)
  )
}

/**
 * Resolve the product logo rendered on a pricing card.
 *
 * OpenAI ships only an Avatar glyph with a solid brand background, which
 * reads as a black tile on the pricing page. GPT/OpenAI cards use the
 * transparent Mono glyph instead, matching the leaderboard. Other models keep
 * their normal brand-color product logo; an empty key stays empty so the card
 * renders its initial-letter placeholder.
 */
export function pricingModelIconKey(
  modelIcon: string | undefined | null,
  modelName?: string | undefined | null
): string {
  const key = resolveModelIconKey(modelIcon, modelName)
  const base = key.split('.')[0]?.trim().toLowerCase()
  if (base === 'openai') return 'OpenAI.Mono'
  return key
}

/**
 * 定价卡片 Logo 的供应商兜底键。
 *
 * 卡片只渲染「模型自己的产品 logo」，模型目录未登记 icon 时会退化成首字母
 * 占位。阿里百炼（Alibaba / Qwen 家族）的语音/嵌入/重排等模型普遍没有独立
 * 产品 logo，但同属 Qwen 产品线，用 Qwen.Color 兜底比首字母更能表达归属
 * （用户 2026-12-01 裁决：使用 Qwen.Color 兜底）。
 *
 * 边界：只在 icon 为空/纯空白时兜底；只要模型已有 icon（含 Qwen.Color /
 * Wan.Color 等）一律原样保留，绝不覆盖运营已配置的品牌归属。
 */
export function pricingModelIconWithFallback(
  modelIcon: string | undefined | null,
  vendorName?: string | undefined | null
): string {
  const trimmed = typeof modelIcon === 'string' ? modelIcon.trim() : ''
  if (trimmed) return modelIcon as string
  return canonicalVendorName(vendorName) === 'Alibaba' ? 'Qwen.Color' : ''
}

/**
 * Get available groups for a model
 */
export function getAvailableGroups(
  model: PricingModel,
  usableGroup: Record<string, { desc: string; ratio: number }>
): string[] {
  const modelEnableGroups = Array.isArray(model.enable_groups)
    ? model.enable_groups
    : []

  return Object.keys(usableGroup)
    .filter((g) => !EXCLUDED_GROUPS.includes(g))
    .filter((g) => modelEnableGroups.includes(g))
}

/**
 * Read a configured group ratio while preserving valid zero ratios.
 */
export function getConfiguredGroupRatio(
  groupRatio: Record<string, number>,
  group: string
): number {
  const ratio = groupRatio[group]
  return typeof ratio === 'number' && Number.isFinite(ratio) ? ratio : 1
}

/**
 * Resolve the group ratio used by model square summary prices.
 *
 * When no specific group is selected, the model square shows the best price
 * available to the viewer. When a group filter is active, it shows that
 * group's price instead.
 */
export function getDisplayGroupRatio(
  model: PricingModel,
  selectedGroup?: string
): number {
  const modelEnableGroups = Array.isArray(model.enable_groups)
    ? model.enable_groups
    : []
  const groupRatio = model.group_ratio || {}

  if (
    selectedGroup &&
    selectedGroup !== FILTER_ALL &&
    modelEnableGroups.includes(selectedGroup)
  ) {
    return getConfiguredGroupRatio(groupRatio, selectedGroup)
  }

  if (modelEnableGroups.length === 0) {
    return 1
  }

  let minRatio = Number.POSITIVE_INFINITY

  for (const group of modelEnableGroups) {
    const ratio = groupRatio[group]
    if (
      typeof ratio === 'number' &&
      Number.isFinite(ratio) &&
      ratio < minRatio
    ) {
      minRatio = ratio
    }
  }

  return minRatio === Number.POSITIVE_INFINITY ? 1 : minRatio
}

/**
 * Replace model placeholder in endpoint path
 */
export function replaceModelInPath(path: string, modelName: string): string {
  return path.replaceAll('{model}', modelName)
}

/**
 * Check if model is token-based pricing
 */
export function isTokenBasedModel(model: PricingModel): boolean {
  return model.quota_type === QUOTA_TYPE_VALUES.TOKEN
}
