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
import type {
  ChannelInternalPricingView,
  ChannelOfficialPricingTier,
  ChannelOfficialPricingView,
} from '../types'

/**
 * Resolve the price tier a channel-management view may display as the
 * upstream official/reference price.
 *
 * `channel_price_tiers` is the upstream channel quote, not the vendor list
 * price. Bailian publishes vendor list prices only for Alibaba-owned models;
 * third-party models resold by Bailian publish a channel price and must leave
 * `tiers` empty. Never fall back to `channel_price_tiers` here.
 */
export function resolveOfficialDisplayTier(
  official: ChannelOfficialPricingView | undefined | null
): ChannelOfficialPricingTier | undefined {
  if (!official) return undefined
  return official.tiers?.[0]
}

type PerUnitTier = Pick<ChannelOfficialPricingTier, 'unit'> & {
  per_unit_usd?: number
  raw_components?: Array<{ normalized_usd?: number }>
}

/**
 * Resolve the per-second / per-image / per-call / per-minute amount a preview
 * table may display.
 *
 * Multi-resolution catalog rows (video 720P/1080P, image 1K/2K) keep their
 * authoritative amount in `raw_components[].normalized_usd` after the sync
 * clears `per_unit_usd` when more than one resolution is present. Reading only
 * `per_unit_usd` therefore renders a valid catalog price as "— · per second".
 * This is a display-only fallback over already-normalized data: it never
 * touches the billable internal price or the needs_review gate.
 */
export function resolveDisplayPerUnitUSD(
  tier: PerUnitTier | undefined | null
): number | undefined {
  if (!tier) return undefined
  if (
    typeof tier.per_unit_usd === 'number' &&
    Number.isFinite(tier.per_unit_usd)
  ) {
    return tier.per_unit_usd
  }
  const components = tier.raw_components ?? []
  for (const component of components) {
    if (
      typeof component.normalized_usd === 'number' &&
      Number.isFinite(component.normalized_usd) &&
      component.normalized_usd > 0
    ) {
      return component.normalized_usd
    }
  }
  return undefined
}

/** True when the tier uses one of the flat per-unit billing dimensions. */
export function isPerUnitTier(tier: PerUnitTier | undefined | null): boolean {
  if (!tier) return false
  return (
    tier.unit === 'per_call' ||
    tier.unit === 'per_second' ||
    tier.unit === 'per_minute' ||
    tier.unit === 'per_image'
  )
}

/**
 * 官方价不可用的原因，供运营区分「没有价格」和「系统没拿到价格」。
 * 纯展示分类：不参与 price_supported、needs_review 或任何计费判定。
 */
export type OfficialUnavailableReason =
  | 'officially-verified'
  | 'reference-stale'
  | 'reference-missing'
  | 'expression-only'
  | 'awaiting-verification'
  | 'no-data'

/**
 * 判断官方价缺失的具体原因。顺序即优先级：先确认是否已有可展示的官方价，
 * 再按新鲜度、来源、表达式证据、验证状态逐级降级；任何判断只看展示字段，
 * 绝不从渠道价或表达式系数回填官方价。
 */
export function resolveOfficialUnavailableReason(
  official: ChannelOfficialPricingView | undefined | null
): OfficialUnavailableReason {
  if (!official) return 'no-data'
  if (resolveOfficialDisplayTier(official)) return 'officially-verified'
  if (official.freshness_state === 'STALE') return 'reference-stale'
  if (official.official_reference) return 'awaiting-verification'
  if (official.billing_expr && official.expression_status === 'EXECUTABLE') {
    return 'expression-only'
  }
  return 'reference-missing'
}

/**
 * 不可用原因的 i18n 键。创建与编辑两处共用，保证同一状态在不同页面
 * 显示一致；调用方只需把返回的键交给 t()。纯展示，不改变价格身份。
 */
export function officialUnavailableI18nKey(
  official: ChannelOfficialPricingView | undefined | null
): string {
  switch (resolveOfficialUnavailableReason(official)) {
    case 'reference-stale':
      return 'Official reference is stale'
    case 'expression-only':
      return 'Upstream expression only, no verified official source'
    case 'awaiting-verification':
      return 'Official source awaiting verification'
    // 没有表达式也没有明确来源状态时，沿用既有「不可用」文案，
    // 避免改变未接入新契约的历史行的展示语义。
    case 'reference-missing':
    case 'no-data':
    default:
      return 'Not available'
  }
}

/** 一条从计费表达式中解析出的计费维度，仅用于展示，不含价格身份。 */
export interface ExpressionDimensionDisplay {
  label: string
  coefficient: number
}

export interface BillingExpressionDisplay {
  status: 'executable' | 'unsupported' | 'missing'
  expression: string
  hash: string
  dimensions: ExpressionDimensionDisplay[]
}

// 顺序敏感：带后缀的标识符必须先于其前缀匹配，否则 `\bcc\b` 会在
// `cc12h * 6` 上误命中，`\bimg\b` 会在 `img_o * 30` 上误命中。
// 这些 label 全部复用 en.json 既有的首字母大写文案（t() 使用英文源串key）。
const EXPRESSION_DIMENSION_LABELS: Array<[RegExp, string]> = [
  [/\bcr\b/, 'cache read'],
  [/\bcc1h\b/, 'cache write 1h'],
  [/\bcc12h\b/, 'cache write 12h'],
  [/\bcc\b/, 'cache write'],
  [/\bimg_cr\b/, 'image cache'],
  [/\bimg_o\b/, 'image output'],
  [/\bimg\b/, 'image input'],
  [/\bai\b/, 'audio input'],
  [/\bao\b/, 'audio output'],
  [/\bc\b/, 'completion'],
  [/\bp\b/, 'input'],
]

/**
 * 独立解析上游计费表达式用于展示。
 *
 * 边界（不可放宽）：本函数只读 billing_expr / expression_status，从不写回
 * official.tiers、渠道价、内部售价、采购成本或任何扣费路径。表达式系数是
 * 上游计费规则，不是厂商官方标价，即使 factor=1 也不得晋升为官方价。
 */
export function resolveBillingExpressionDisplay(
  official: ChannelOfficialPricingView | undefined | null
): BillingExpressionDisplay {
  // T11：后端 JSON 字段可能因历史数据或类型漂移出现非字符串值，
  // 展示层必须安全降级而不能抛错。
  const expression =
    typeof official?.billing_expr === 'string'
      ? official.billing_expr.trim()
      : ''
  const hash =
    typeof official?.expression_hash === 'string'
      ? official.expression_hash.trim()
      : ''
  const status = official?.expression_status
  if (!expression) {
    return { status: 'missing', expression: '', hash, dimensions: [] }
  }
  if (status !== 'EXECUTABLE') {
    return { status: 'unsupported', expression, hash, dimensions: [] }
  }
  return {
    status: 'executable',
    expression,
    hash,
    dimensions: parseExpressionDimensions(expression),
  }
}

function parseExpressionDimensions(
  expression: string
): ExpressionDimensionDisplay[] {
  const dimensions: ExpressionDimensionDisplay[] = []
  for (const [pattern, label] of EXPRESSION_DIMENSION_LABELS) {
    const match = expression.match(
      new RegExp(`${pattern.source}\\s*\\*\\s*(\\d+(?:\\.\\d+)?)`, 'i')
    )
    if (match) {
      dimensions.push({ label, coefficient: Number(match[1]) })
    }
  }
  return dimensions
}

/**
 * 解析渠道销售价的计费表达式用于展示。
 *
 * 销售价结构没有 expression_status 字段：批量规则写入 billing_expr 前已由
 * Uter 计费引擎校验，mode=tiered_expr 即代表可执行表达式。本函数只读展示，
 * 不写回任何定价或扣费路径，也不改变销售价的 mode / billing_expr。
 */
export function resolveInternalExpressionDisplay(
  internal:
    | Pick<ChannelInternalPricingView, 'mode' | 'billing_expr'>
    | undefined
    | null
): BillingExpressionDisplay {
  const expression =
    typeof internal?.billing_expr === 'string'
      ? internal.billing_expr.trim()
      : ''
  if (!expression) {
    return { status: 'missing', expression: '', hash: '', dimensions: [] }
  }
  if (internal?.mode !== 'tiered_expr') {
    return { status: 'unsupported', expression, hash: '', dimensions: [] }
  }
  return {
    status: 'executable',
    expression,
    hash: '',
    dimensions: parseExpressionDimensions(expression),
  }
}
