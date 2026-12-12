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
import { formatTimestampToDate } from '@/lib/format'

import {
  BALANCE_QUERY_UNSUPPORTED_TYPES,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPES,
  RESPONSE_TIME_CONFIG,
  RESPONSE_TIME_THRESHOLDS,
  TYPE_TO_KEY_PROMPT,
} from '../constants'
import type { Channel, ChannelSettings, ChannelOtherSettings } from '../types'

// ============================================================================
// Channel Type Utilities
// ============================================================================

/**
 * Get human-readable channel type label
 */
export function getChannelTypeLabel(type: number): string {
  return CHANNEL_TYPES[type as keyof typeof CHANNEL_TYPES] || 'Unknown'
}

/**
 * Get channel type icon name for getLobeIcon
 * Maps channel types to Lobe icon names using type number (language-independent)
 *
 * `Uter*` keys resolve to the custom icons registered in `@/lib/lobe-icon`
 * (`@lobehub/icons` ships no "Uter" brand).
 */
export function supportsBalanceQuery(channelType: number): boolean {
  return !BALANCE_QUERY_UNSUPPORTED_TYPES.has(channelType)
}

export function getChannelTypeIcon(type: number): string {
  const TYPE_TO_ICON: Record<number, string> = {
    // OpenAI family
    1: 'OpenAI', // OpenAI
    6: 'OpenAI', // OpenAIMax
    7: 'OpenAI', // OhMyGPT
    58: 'Uter', // Advanced Custom
    59: 'Sub2API', // Sub2API
    60: 'Uter', // Uter.ai relay
    1001: 'Uter', // Uter-API gateway
    1002: 'Uter', // Uter-Router white-labelled gateway
    1003: 'UterClaude', // Uter-Claude (Anthropic catalogue family)
    1004: 'UterGPT', // Uter-GPT (OpenAI catalogue family)
    3: 'Azure', // Azure

    // Anthropic
    14: 'Claude', // Anthropic

    // Google family
    24: 'Gemini', // Gemini
    11: 'Google', // PaLM
    41: 'Gemini', // Vertex AI

    // Cloud providers
    33: 'Aws', // AWS
    39: 'Cloudflare', // Cloudflare

    // Chinese providers
    15: 'Baidu', // Baidu
    46: 'Baidu', // Baidu V2
    16: 'Zhipu', // Zhipu
    26: 'Zhipu', // Zhipu V4
    17: 'Qwen', // Ali
    1005: 'UterBailian', // Uter-Bailian (Alibaba Bailian catalogue family)
    18: 'Spark', // Xunfei
    23: 'Hunyuan', // Tencent
    19: 'Ai360', // 360
    25: 'Moonshot', // Moonshot
    31: 'Yi', // LingYiWanWu
    35: 'Minimax', // MiniMax
    45: 'Volcengine', // VolcEngine

    // Other AI providers
    4: 'Ollama', // Ollama
    27: 'Perplexity', // Perplexity
    34: 'Cohere', // Cohere
    42: 'Mistral', // Mistral
    43: 'DeepSeek', // DeepSeek
    48: 'XAI', // xAI
    49: 'Coze', // Coze
    40: 'SiliconCloud', // SiliconFlow
    44: 'OpenAI', // MokaAI
    20: 'OpenRouter', // OpenRouter

    // Image/Video generation
    2: 'Midjourney', // MjProxy
    5: 'Midjourney', // MjProxyPlus
    50: 'Kling', // Kling
    51: 'Jimeng', // Jimeng
    52: 'Vidu', // Vidu
    36: 'Suno', // SunoAPI
    55: 'OpenAI', // Sora
    54: 'Doubao', // DoubaoVideo
    56: 'Replicate', // Replicate

    // Tools & Platforms
    37: 'Dify', // Dify
    38: 'Jina', // Jina
    22: 'FastGPT', // FastGPT
    47: 'Xinference', // Xinference
    53: 'OpenAI', // Submodel

    // AI Proxy services
    10: 'OpenAI', // AI Proxy
    21: 'OpenAI', // AI Proxy Library
    12: 'OpenAI', // API2GPT
    13: 'OpenAI', // AIGC2D
    9: 'OpenAI', // AILS
  }

  return TYPE_TO_ICON[type] || 'OpenAI'
}

/**
 * 是否使用 Uter 品牌母版图标（58/60/1001/1002 → `Uter`）。
 *
 * 判断基于 `getChannelTypeIcon` 的映射结果而非硬编码类型号，映射调整时不会
 * 漂移。`UterClaude`/`UterGPT`/`UterBailian`（66/67/68）是各自占满 viewBox
 * 的独立图标，不属于此列。
 */
export function isUterBrandIconType(type: number): boolean {
  return getChannelTypeIcon(type) === 'Uter'
}

/**
 * 渠道筛选栏里 Uter 品牌 logo 的渲染盒子尺寸。
 *
 * 定价页筛选栏中「渠道」与「厂商」两组图标并排展示，必须视觉等高。厂商图标
 * 走 LobeHub Mono（viewBox 24×24、图形高 22，占 91.7%）；由于按钮的
 * `[&_svg:not([class*='size-'])]:size-4.5` 兜底，它实际以 18px 盒子渲染，
 * 可视墨迹高约 18 × 22/24 = 16.5px，几乎顶满 22px 的文字行高。
 *
 * Uter 母版是横向扁环（viewBox 800×800、图形高 566，占 70.7%），要达到同样
 * 的 16.5px 可视墨迹高，盒子需 16.5 ÷ 0.707 ≈ 23.3 → 取 23px。母版几何保持
 * 不变形，仅放大渲染盒子；尺寸通过 inline style 生效（见 IconUter），避免被
 * 按钮兜底吞掉。此补偿只作用于筛选栏图标，不影响 header/sidebar 品牌 logo。
 */
export const UTER_FILTER_ICON_SIZE = 23

// ============================================================================
// Status Utilities
// ============================================================================

/**
 * Check if channel is enabled
 */
export function isChannelEnabled(channel: Channel): boolean {
  return channel.status === 1
}

/**
 * Check if channel is multi-key
 */
export function isMultiKeyChannel(channel: Channel): boolean {
  return channel.channel_info?.is_multi_key || false
}

// ============================================================================
// Key Formatting
// ============================================================================

// ============================================================================
// Model & Group Parsing
// ============================================================================

/**
 * Parse comma-separated models list
 */
export function parseModelsList(models: string): string[] {
  if (!models) {
    return []
  }
  return models
    .split(',')
    .map((m) => m.trim())
    .filter((m) => m.length > 0)
}

/**
 * Parse comma-separated groups list.
 * Sorts with 'default' group first, then locale-sorted alphabetically.
 */
export function parseGroupsList(groups: string): string[] {
  if (!groups) {
    return []
  }
  const list = groups
    .split(',')
    .map((g) => g.trim())
    .filter((g) => g.length > 0)
  return list.sort((a, b) => {
    if (a === 'default') {
      return -1
    }
    if (b === 'default') {
      return 1
    }
    return a.localeCompare(b)
  })
}

// ============================================================================
// Settings Parsing
// ============================================================================

/**
 * Parse channel settings JSON
 */
export function parseChannelSettings(
  settingStr: string | null | undefined
): ChannelSettings {
  if (!settingStr) {
    return {}
  }
  try {
    return JSON.parse(settingStr) as ChannelSettings
  } catch {
    return {}
  }
}

/**
 * Parse channel other settings JSON
 */
export function parseChannelOtherSettings(
  settingsStr: string | null | undefined
): ChannelOtherSettings {
  if (!settingsStr || settingsStr === '{}') {
    return {}
  }
  try {
    return JSON.parse(settingsStr) as ChannelOtherSettings
  } catch {
    return {}
  }
}

/**
 * Effective per-channel display branding (name + logo) rendered instead of the
 * built-in channel-type label/icon.
 *
 * Two editors write into `settings`, and they are mutually exclusive by type:
 *  - `branding`          — every channel type except Advanced Custom (58)
 *  - `advanced_custom`   — Advanced Custom channels (type 58) only
 *
 * The channels list previously read only `advanced_custom` and only for type
 * 58, so a logo configured through the generic branding editor (e.g. type 1001)
 * was persisted but never displayed. Reading both sources here makes the
 * configured logo effective for every channel type.
 *
 * Priority, first non-empty wins so a generic branding value is never shadowed
 * by a stale advanced_custom value:
 *   display name: branding.display_name -> advanced_custom.display_name
 *   light logo:   branding.logo         -> advanced_custom.logo
 *   dark logo:    branding.logo_dark    -> advanced_custom.logo_dark -> light logo
 */
export function getChannelDisplayBranding(
  settings: string | null | undefined,
  isDark: boolean
): { displayName: string; logo: string } {
  const parsed = parseChannelOtherSettings(settings)
  const branding = parsed?.branding
  const advanced = parsed?.advanced_custom
  const displayName =
    branding?.display_name?.trim() || advanced?.display_name?.trim() || ''
  const lightLogo = branding?.logo?.trim() || advanced?.logo?.trim() || ''
  const darkLogo =
    branding?.logo_dark?.trim() || advanced?.logo_dark?.trim() || ''
  const logo = (isDark && darkLogo ? darkLogo : lightLogo) || ''
  return { displayName, logo }
}

// ============================================================================
// Balance Formatting
// ============================================================================

/**
 * Get balance status color
 */
export function getBalanceVariant(
  balance: number
): 'success' | 'warning' | 'danger' | 'neutral' {
  if (balance === 0) {
    return 'neutral'
  }
  if (balance < 1) {
    return 'danger'
  }
  if (balance < 10) {
    return 'warning'
  }
  return 'success'
}

// ============================================================================
// Response Time Utilities
// ============================================================================

/** Optional i18n: (key, options) => string, e.g. useTranslation().t */
type TFunction = (key: string, options?: { value?: number | string }) => string

/**
 * Format response time in milliseconds to human-readable.
 * Pass `t` from useTranslation() for i18n (e.g. "Not tested", "{{value}}ms", "{{value}}s").
 */
export function formatResponseTime(timeMs: number, t?: TFunction): string {
  if (timeMs === 0) {
    return t ? t('Not tested') : 'Not tested'
  }
  if (timeMs < 1000) {
    return t ? t('{{value}}ms', { value: timeMs }) : `${timeMs}ms`
  }
  return t
    ? t('{{value}}s', { value: (timeMs / 1000).toFixed(2) })
    : `${(timeMs / 1000).toFixed(2)}s`
}

/**
 * Get response time performance rating
 */
export function getResponseTimeConfig(timeMs: number) {
  if (timeMs === 0) {
    return RESPONSE_TIME_CONFIG.UNKNOWN
  }
  if (timeMs <= RESPONSE_TIME_THRESHOLDS.EXCELLENT) {
    return RESPONSE_TIME_CONFIG.EXCELLENT
  }
  if (timeMs <= RESPONSE_TIME_THRESHOLDS.GOOD) {
    return RESPONSE_TIME_CONFIG.GOOD
  }
  if (timeMs <= RESPONSE_TIME_THRESHOLDS.FAIR) {
    return RESPONSE_TIME_CONFIG.FAIR
  }
  if (timeMs <= RESPONSE_TIME_THRESHOLDS.POOR) {
    return RESPONSE_TIME_CONFIG.POOR
  }
  return RESPONSE_TIME_CONFIG.POOR
}

// ============================================================================
// Time Formatting
// ============================================================================

/**
 * Format a Unix timestamp (seconds) as a compact, locale-aware relative time.
 * Uses `Intl.RelativeTimeFormat` with the `narrow` style so the label stays
 * short inside table cells, e.g. "4h ago" / "42m ago" (en) or "4 小时前" (zh),
 * instead of the verbose "4 hours ago".
 */
export function formatRelativeTime(
  timestamp: number,
  locale?: Intl.LocalesArgument
): string {
  if (!timestamp || timestamp === 0) {
    return 'Never'
  }

  try {
    const diffSec = timestamp - Date.now() / 1000
    const absSec = Math.abs(diffSec)
    const rtf = new Intl.RelativeTimeFormat(locale, {
      numeric: 'always',
      style: 'narrow',
    })

    const MINUTE = 60
    const HOUR = 60 * MINUTE
    const DAY = 24 * HOUR
    const MONTH = 30 * DAY
    const YEAR = 365 * DAY

    let value: number
    let unit: Intl.RelativeTimeFormatUnit
    if (absSec < MINUTE) {
      value = Math.round(diffSec)
      unit = 'second'
    } else if (absSec < HOUR) {
      value = Math.round(diffSec / MINUTE)
      unit = 'minute'
    } else if (absSec < DAY) {
      value = Math.round(diffSec / HOUR)
      unit = 'hour'
    } else if (absSec < MONTH) {
      value = Math.round(diffSec / DAY)
      unit = 'day'
    } else if (absSec < YEAR) {
      value = Math.round(diffSec / MONTH)
      unit = 'month'
    } else {
      value = Math.round(diffSec / YEAR)
      unit = 'year'
    }

    const formatted = rtf.format(value, unit)
    const primaryLocale = Array.isArray(locale) ? locale[0] : locale
    const language = primaryLocale?.toString()
    if (language?.startsWith('zh')) {
      return formatted.replaceAll(/(\d)([\u4e00-\u9fff])/g, '$1 $2')
    }
    return formatted
  } catch {
    return 'Unknown'
  }
}

/**
 * Format Unix timestamp to date string
 */
export function formatTimestamp(timestamp: number): string {
  if (!timestamp || timestamp === 0) {
    return 'N/A'
  }

  try {
    return formatTimestampToDate(timestamp)
  } catch {
    return 'Invalid date'
  }
}

// ============================================================================
// Quota Formatting
// ============================================================================

// ============================================================================
// Priority & Weight Utilities
// ============================================================================

// ============================================================================
// Validation Utilities
// ============================================================================

// ============================================================================
// Tag Aggregation Utilities
// ============================================================================

/**
 * Tag row type (extends Channel with children)
 */
export type TagRow = Channel & {
  children: Channel[]
}

/**
 * Type guard to check whether a row is a tag aggregate row
 */
export function isTagAggregateRow(row: Channel | TagRow): row is TagRow {
  return Array.isArray((row as TagRow).children)
}

export function getChannelTableRowId(row: Channel | TagRow): string {
  if (isTagAggregateRow(row)) {
    return `tag:${row.tag || ''}`
  }

  return `channel:${row.id}`
}

/**
 * Aggregate channels by tag for tag mode display
 * Converts flat array into tree structure grouped by tag
 */
export function aggregateChannelsByTag(
  channels: Channel[]
): (Channel | TagRow)[] {
  const tagMap = new Map<string, TagRow>()
  const result: (Channel | TagRow)[] = []

  for (const channel of channels) {
    const tag = channel.tag || ''

    if (!tagMap.has(tag)) {
      // Create tag aggregate row
      const tagRow = {
        ...channel,
        key: tag,
        id: tag as unknown as number,
        tag,
        name: tag,
        type: 0,
        status: undefined as unknown as number,
        group: '',
        used_quota: 0,
        response_time: 0,
        priority: -1 as unknown as number | null,
        weight: -1 as unknown as number | null,
        balance: 0,
        test_time: 0,
        created_time: 0,
        balance_updated_time: 0,
        models: '',
        children: [],
      } as TagRow
      tagMap.set(tag, tagRow)
      result.push(tagRow)
    }

    const tagRow = tagMap.get(tag)
    if (!tagRow) {
      continue
    }

    // Add to children
    tagRow.children.push(channel)
    const childCount = tagRow.children.length

    // Aggregate used_quota (sum)
    tagRow.used_quota += channel.used_quota

    // Aggregate response_time (average)
    tagRow.response_time =
      (tagRow.response_time * (childCount - 1) + channel.response_time) /
      childCount

    // Aggregate priority (same value or null if different)
    if (tagRow.priority === -1) {
      tagRow.priority = channel.priority
    } else if (tagRow.priority !== channel.priority) {
      tagRow.priority = null
    }

    // Aggregate weight (same value or null if different)
    if (tagRow.weight === -1) {
      tagRow.weight = channel.weight
    } else if (tagRow.weight !== channel.weight) {
      tagRow.weight = null
    }

    // Aggregate group (concatenate and deduplicate)
    if (tagRow.group === '') {
      tagRow.group = channel.group
    } else {
      const existingGroups = new Set(tagRow.group.split(',').filter(Boolean))
      const newGroups = channel.group.split(',').filter(Boolean)
      newGroups.forEach((g) => {
        if (!existingGroups.has(g)) {
          tagRow.group += `,${g}`
        }
      })
    }

    // Aggregate status (enabled if any child is enabled)
    if (channel.status === 1) {
      tagRow.status = 1
    } else if (tagRow.status === undefined) {
      tagRow.status = channel.status
    }
  }

  return result
}

// ============================================================================
// Key Management Utilities
// ============================================================================

/**
 * Deduplicate keys from a multiline string
 * @param keysText - Text with one key per line
 * @returns Object with deduplicated keys and statistics
 */
export function deduplicateKeys(keysText: string): {
  deduplicatedText: string
  beforeCount: number
  afterCount: number
  removedCount: number
} {
  if (!keysText || keysText.trim() === '') {
    return {
      deduplicatedText: '',
      beforeCount: 0,
      afterCount: 0,
      removedCount: 0,
    }
  }

  // Split by lines
  const keyLines = keysText.split('\n')
  const beforeCount = keyLines.length

  // Use Set for deduplication, maintaining order
  const keySet = new Set<string>()
  const deduplicatedKeys: string[] = []

  keyLines.forEach((line) => {
    const trimmedLine = line.trim()
    if (trimmedLine && !keySet.has(trimmedLine)) {
      keySet.add(trimmedLine)
      deduplicatedKeys.push(trimmedLine)
    }
  })

  const afterCount = deduplicatedKeys.length
  const deduplicatedText = deduplicatedKeys.join('\n')

  return {
    deduplicatedText,
    beforeCount,
    afterCount,
    removedCount: beforeCount - afterCount,
  }
}

/**
 * Get key prompt based on channel type
 */
export function getKeyPromptForType(type: number): string {
  return TYPE_TO_KEY_PROMPT[type] || 'Enter API key for this channel'
}

// Operator-defined tier order for the families that have more than one
// variant. Families not listed here keep the previous alphabetical order.
const UTERAPI_GROUP_TIER_ORDER: Record<string, readonly string[]> = {
  'Claude Code': ['经济', '福利', '标准', '高级'],
  Codex: ['标准', '高级', '企业'],
}

/**
 * 品牌渠道类型 → 该品牌在上游计费目录里专属的模型家族。
 *
 * Uter-GPT 只经营 Codex 家族，Uter-Claude 只经营 Claude Code 家族；
 * Uter-API(1001) 是聚合订阅渠道，消费全部家族，因此不在此映射中。
 * 家族名与 UTERAPI_GROUP_TIER_ORDER / 上游 GroupDisplay.Name 的 `·` 前缀一致。
 */
const UTERAPI_BRAND_FAMILY: Record<number, string> = {
  [CHANNEL_TYPE_UTER_GPT]: 'Codex',
  [CHANNEL_TYPE_UTER_CLAUDE]: 'Claude Code',
}

/**
 * 把上游全量计费分组收窄到品牌渠道专属的模型家族。
 *
 * 三个 Uter 品牌共用同一个上游目录，`getUterAPIPricingGroups` 返回的是全体
 * 家族（Claude Code / Codex / DeepSeek / Gemini / 生图 …）。若不按品牌过滤，
 * Uter-GPT 的下拉会混入 Claude Code 档、Uter-Claude 会混入 Codex 档，且默认值
 * 取自排序后第一项（Claude Code 排在 Codex 之前），导致两个品牌都选错家族。
 *
 * 非品牌渠道（Uter-API / Uter-Router / 其他）原样返回；不修改输入数组。
 */
export function filterUterapiGroupSlotsForChannelType<
  T extends { label: string; group?: string },
>(slots: readonly T[], channelType: number | undefined): T[] {
  const family =
    channelType === undefined ? undefined : UTERAPI_BRAND_FAMILY[channelType]
  if (!family) return [...slots]
  // 家族关键词匹配 display label 与 group key 两处：上游 display name 形如
  // `Codex · 标准（稳定）` / `Claude Code · 经济（不稳定）`，而 group key 形如
  // `Codex Pro` / `Claude-kiro`。任一处出现家族词即归属该家族；其他家族
  // （DeepSeek / Gemini / 生图 / Grok）都不含这些词，天然被排除。
  const keyword = family === 'Codex' ? /\bcodex\b/i : /\bclaude\b/i
  return slots.filter((slot) =>
    keyword.test(`${slot.label} ${slot.group ?? ''}`)
  )
}

/**
 * Resolve the billing-group key used by the create-wizard price preview.
 *
 * The group selector displays slot labels, while the preview endpoint needs
 * the upstream group key. Auto-fill writes the default into the first
 * credential slot; the separate wizard state may still be empty because the
 * operator never touched the selector. Reading only that state made every
 * Uter-API-family channel request a preview with an empty group and show
 * "billing group is required" even though the selector already had a default.
 * Explicit operator selection wins; the first slot is the canonical fallback.
 */
export function resolveUterapiPreviewGroup(
  activeGroupName: string,
  credentialSlots: readonly { groupName?: string }[],
  groupSlots: readonly { name: string; group?: string }[]
): string {
  const candidates = [activeGroupName, credentialSlots[0]?.groupName]
  for (const candidate of candidates) {
    const key = groupSlots
      .find((slot) => slot.name === candidate)
      ?.group?.trim()
    if (key) return key
  }
  return ''
}

/**
 * Sort Uter-API billing groups by model family so every variant of the same
 * model stays together. The family is the text before `·`; labels without the
 * separator are treated as a family of their own. Within Claude Code and Codex
 * the variants follow the operator-defined tier order instead of the label's
 * alphabetical order.
 */
export function sortUterapiGroupSlots<T extends { label: string }>(
  slots: readonly T[]
): T[] {
  const collator = new Intl.Collator('en', {
    sensitivity: 'base',
    numeric: true,
  })
  const familyOf = (label: string) => {
    const separatorIndex = label.indexOf('·')
    const family =
      separatorIndex === -1 ? label : label.slice(0, separatorIndex)
    return family.trim()
  }
  const tierRank = (family: string, label: string): number => {
    const tiers = UTERAPI_GROUP_TIER_ORDER[family]
    if (!tiers) return -1
    const detail = label.slice(label.indexOf('·') + 1).trim()
    const rank = tiers.findIndex((tier) => detail.startsWith(tier))
    return rank === -1 ? tiers.length : rank
  }

  return [...slots].sort((left, right) => {
    const leftFamily = familyOf(left.label)
    const rightFamily = familyOf(right.label)
    const familyOrder = collator.compare(leftFamily, rightFamily)
    if (familyOrder !== 0) return familyOrder
    const rankOrder =
      tierRank(leftFamily, left.label) - tierRank(rightFamily, right.label)
    if (rankOrder !== 0) return rankOrder
    return collator.compare(left.label, right.label)
  })
}
