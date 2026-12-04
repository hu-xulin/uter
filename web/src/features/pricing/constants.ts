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
import type { TFunction } from 'i18next'

import type { TokenUnit } from './types'

// ----------------------------------------------------------------------------
// Pricing Constants
// ----------------------------------------------------------------------------

/** Sort options for pricing models */
export const SORT_OPTIONS = {
  // 默认排序：折扣从低到高（2 折排在 3 折之前），再按发布时间/名称/版本逐级细分。
  DISCOUNT_LOW_TO_HIGH: 'discount-low-to-high',
  DISCOUNT_HIGH_TO_LOW: 'discount-high-to-low',
  TIME_NEWEST_TO_OLDEST: 'time-newest-to-oldest',
  TIME_OLDEST_TO_NEWEST: 'time-oldest-to-newest',
  NAME: 'name',
  NAME_DESC: 'name-desc',
  INPUT_PRICE_LOW: 'input-price-low',
  INPUT_PRICE_HIGH: 'input-price-high',
  OUTPUT_PRICE_LOW: 'output-price-low',
  OUTPUT_PRICE_HIGH: 'output-price-high',
  REQUEST_PRICE_LOW: 'request-price-low',
  REQUEST_PRICE_HIGH: 'request-price-high',
} as const

export type SortOption = (typeof SORT_OPTIONS)[keyof typeof SORT_OPTIONS]

/** 打开定价页（URL 无 sort 参数）时的默认排序。 */
export const DEFAULT_SORT_OPTION: SortOption = SORT_OPTIONS.DISCOUNT_LOW_TO_HIGH

/** Filter values */
export const FILTER_ALL = 'all'

/**
 * 定价页首次打开（URL 没有 channel 参数）时默认选中的渠道。
 * 侧栏的展示顺序另见 PINNED_CHANNEL_ORDER，两者互相独立。
 */
export const DEFAULT_CHANNEL_FILTER = 'Claude-Basic'

/**
 * 定价类型筛选项（方案 B，2026-12-03 用户决策）。
 *
 * 筛选值直接复用 BillingMeteringKind 的字面量，使「侧栏选项 / 计数 / 列表过滤」
 * 与卡片徽标共用同一套计量口径判定，杜绝旧「任务计费」桶与徽标不一致。
 *
 * 按视频/音频按秒合并为单一「按秒收费」（2026-12-03 用户决策）：
 *   - 侧栏只展示 `second` 一个选项，计数/过滤都是 videoSecond+audioSecond 并集；
 *   - `videoSecond` / `audioSecond` 字面量保留兼容旧 URL，侧栏不再单独展示。
 *
 * 分时收费单独成类（2026-12-03 用户决策）：
 *   - `time-tiered` 命中 isTimePricing 的模型，与按量/按次/按张/按秒互斥；
 *   - 分时模型的计量口径恒为 token，故 token 分类需排除分时模型，避免
 *     一个模型同时计入「按量收费」与「分时收费」两栏、而徽标只显示一个。
 *
 * 其他旧 URL 值仍保留兼容：
 *   - `token` / `request` 字面量与计量口径同名，语义自动对齐；
 *   - `task` 是历史聚合桶，仅作兼容接收，过滤时展开为 image/videoSecond/
 *     audioSecond 三者并集，侧栏不再把它作为可选项展示。
 */
export const QUOTA_TYPES = {
  ALL: 'all',
  TOKEN: 'token',
  REQUEST: 'request',
  IMAGE: 'image',
  /** 按秒收费（视频+音频合并），侧栏唯一按秒选项。 */
  SECOND: 'second',
  /** 分时收费（峰谷时段分档），与计量口径分类互斥。 */
  TIME_TIERED: 'time-tiered',
  /** 旧 URL 兼容值，侧栏不再单独展示。 */
  VIDEO_SECOND: 'videoSecond',
  /** 旧 URL 兼容值，侧栏不再单独展示。 */
  AUDIO_SECOND: 'audioSecond',
  /** 历史聚合筛选值，仅兼容旧 URL，不在侧栏展示。 */
  TASK: 'task',
} as const

export type QuotaTypeOption = (typeof QUOTA_TYPES)[keyof typeof QUOTA_TYPES]

/** Quota type labels */
export function getQuotaTypeLabels(
  t: TFunction
): Record<QuotaTypeOption, string> {
  return {
    // 命名与「端点类型」分区的「所有类型」对齐：这一分区的选项是**计费方式**
    // （按量 / 按次 / 按张 / 按秒 / 分时），不是模型，所以「所有…」不能叫「所有模型」。
    [QUOTA_TYPES.ALL]: t('All Types'),
    [QUOTA_TYPES.TOKEN]: t('Token metering'),
    [QUOTA_TYPES.REQUEST]: t('Request metering'),
    [QUOTA_TYPES.IMAGE]: t('Image metering'),
    [QUOTA_TYPES.SECOND]: t('Second metering'),
    [QUOTA_TYPES.TIME_TIERED]: t('Time-tiered'),
    [QUOTA_TYPES.VIDEO_SECOND]: t('Second metering (video)'),
    [QUOTA_TYPES.AUDIO_SECOND]: t('Second metering (audio)'),
    [QUOTA_TYPES.TASK]: t('Task billing'),
  }
}

/**
 * 侧栏展示的定价类型选项顺序（2026-12-03 用户指定）：
 * 按量收费 → 分时收费 → 按次收费 → 按张收费 → 按秒收费。
 * 按秒视频/音频合并为单一 SECOND；旧聚合桶 `task` 与旧按秒字面量不在其中。
 */
export const QUOTA_TYPE_FILTER_VALUES = [
  QUOTA_TYPES.TOKEN,
  QUOTA_TYPES.TIME_TIERED,
  QUOTA_TYPES.REQUEST,
  QUOTA_TYPES.IMAGE,
  QUOTA_TYPES.SECOND,
] as const

/** Endpoint type options */
export const ENDPOINT_TYPES = {
  ALL: 'all',
  OPENAI: 'openai',
  OPENAI_RESPONSE: 'openai-response',
  ANTHROPIC: 'anthropic',
  GEMINI: 'gemini',
  JINA_RERANK: 'jina-rerank',
  IMAGE_GENERATION: 'image-generation',
  EMBEDDINGS: 'embeddings',
  OPENAI_VIDEO: 'openai-video',
} as const

export type EndpointTypeOption =
  (typeof ENDPOINT_TYPES)[keyof typeof ENDPOINT_TYPES]

/** Endpoint type labels */
export function getEndpointTypeLabels(
  t: TFunction
): Record<EndpointTypeOption, string> {
  return {
    [ENDPOINT_TYPES.ALL]: t('All Types'),
    [ENDPOINT_TYPES.OPENAI]: 'Chat',
    [ENDPOINT_TYPES.OPENAI_RESPONSE]: 'Response',
    [ENDPOINT_TYPES.ANTHROPIC]: 'Anthropic',
    [ENDPOINT_TYPES.GEMINI]: 'Gemini',
    [ENDPOINT_TYPES.JINA_RERANK]: 'Rerank',
    [ENDPOINT_TYPES.IMAGE_GENERATION]: t('Image'),
    [ENDPOINT_TYPES.EMBEDDINGS]: t('Embeddings'),
    [ENDPOINT_TYPES.OPENAI_VIDEO]: t('Video'),
  }
}

/**
 * Model capability groups for the sidebar's "Model Tags" filter. Values mirror
 * the backend category constants and the API reference's capability groups, so a
 * model classified on the server lands in the same bucket a reader finds in
 * the API reference.
 */
export const MODEL_CATEGORIES = {
  ALL: 'all',
  AUDIO: 'audio',
  CHAT: 'chat',
  CODE: 'code',
  COMPLETIONS: 'completions',
  EMBEDDINGS: 'embeddings',
  IMAGE: 'image',
  MODEL: 'model',
  MODERATION: 'moderation',
  REALTIME: 'realtime',
  RERANK: 'rerank',
  VIDEO: 'video',
} as const

export type ModelCategoryOption =
  (typeof MODEL_CATEGORIES)[keyof typeof MODEL_CATEGORIES]

export const MODEL_CATEGORY_VALUES: ModelCategoryOption[] =
  Object.values(MODEL_CATEGORIES)

/** Labels for the API-reference capability groups. */
export function getModelCategoryLabels(
  t: TFunction
): Record<ModelCategoryOption, string> {
  return {
    [MODEL_CATEGORIES.ALL]: t('All Tags'),
    [MODEL_CATEGORIES.AUDIO]: t('Audio'),
    [MODEL_CATEGORIES.CHAT]: t('Chat'),
    [MODEL_CATEGORIES.CODE]: t('Code'),
    [MODEL_CATEGORIES.COMPLETIONS]: t('Completions'),
    [MODEL_CATEGORIES.EMBEDDINGS]: t('Embeddings'),
    [MODEL_CATEGORIES.IMAGE]: t('Image'),
    [MODEL_CATEGORIES.MODEL]: t('Model'),
    [MODEL_CATEGORIES.MODERATION]: t('Moderation'),
    [MODEL_CATEGORIES.REALTIME]: t('Realtime'),
    [MODEL_CATEGORIES.RERANK]: t('Rerank'),
    [MODEL_CATEGORIES.VIDEO]: t('Video'),
  }
}

/**
 * Context-window size labels, e.g. `8K`, `200K`, `1M`, `1.1M`, `204.8K`.
 * They describe a model's input limit rather than a capability, so they are
 * hidden from the tag filter and never counted as a tag. The pattern is
 * anchored and requires a bare number plus a single K/M suffix, so real
 * capability tags such as `推理` or `PDF` are never affected.
 */
export const CONTEXT_SIZE_TAG_PATTERN = /^\d+(?:\.\d+)?[kKmM]$/

/** Excluded groups */
export const EXCLUDED_GROUPS = ['', 'auto']

/** Quota type values */
export const QUOTA_TYPE_VALUES = {
  TOKEN: 0,
  REQUEST: 1,
} as const

/** Token unit divisors */
export const TOKEN_UNIT_DIVISORS = {
  M: 1,
  K: 1000,
} as const

/** Default token unit for pricing display */
export const DEFAULT_TOKEN_UNIT: TokenUnit = 'M'

/** View mode options */
export const VIEW_MODES = {
  CARD: 'card',
  TABLE: 'table',
} as const

export type ViewMode = (typeof VIEW_MODES)[keyof typeof VIEW_MODES]

/** Default page size for pricing table */
export const DEFAULT_PRICING_PAGE_SIZE = 20
