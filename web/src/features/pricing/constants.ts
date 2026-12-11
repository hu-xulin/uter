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

import {
  CARD_BILLING_GROUPS,
  CARD_BILLING_KINDS,
} from './lib/card-billing-kinds'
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
 * 定价类型筛选项：直接使用 12 种卡片计费种类（2026-12-11 用户决策）。
 *
 * 筛选值即 `CardBillingKind` 的字面量，与卡片徽标共用
 * `CARD_BILLING_KINDS` 真源表：侧栏选项、计数、列表过滤与徽标标签
 * 全部按同一个计费种类判定，杜绝旧「任务计费」桶与徽标不一致。
 *
 * 改名后同名的种类合在一起：侧栏实际展示 9 项（见
 * `QUOTA_TYPE_FILTER_VALUES`），「按秒收费」= 图像/视频/音频按秒，
 * 「按次收费」= 视频/音频按次；组内成员共同参与计数与过滤。
 *
 * 旧 URL 值仍保留兼容（仅接收，不再作为可选项展示）：
 *   - `token` / `request` / `image` / `second` / `time-tiered` 是旧的
 *     计量口径桶，按 `LEGACY_QUOTA_TYPE_KINDS` 展开为对应的新计费种类集合；
 *   - `task` 是历史聚合桶，展开为 image/videoSecond/audioSecond 三者并集；
 *   - `videoSecond` / `audioSecond` 是旧按秒字面量，归一化到「按秒收费」组。
 */
export const QUOTA_TYPES = {
  ALL: 'all',
  TOKEN_SINGLE: 'token_single',
  TOKEN_CONTEXT: 'token_context',
  TOKEN_TIME_GATED: 'token_time_gated',
  TOKEN_RATIO: 'token_ratio',
  IMAGE_TOKEN: 'image_token',
  IMAGE_CALL: 'image_call',
  IMAGE_SECOND: 'image_second',
  VIDEO_SECOND: 'video_second',
  VIDEO_CALL: 'video_call',
  AUDIO_SECOND: 'audio_second',
  AUDIO_CALL: 'audio_call',
  TOKEN_CALL: 'token_call',
  /** 旧 URL 兼容值：按量计量桶。 */
  TOKEN: 'token',
  /** 旧 URL 兼容值：按次计量桶。 */
  REQUEST: 'request',
  /** 旧 URL 兼容值：按张计量桶。 */
  IMAGE: 'image',
  /** 旧 URL 兼容值：按秒计量桶（视频+音频合并）。 */
  SECOND: 'second',
  /** 旧 URL 兼容值：分时计量桶。 */
  TIME_TIERED: 'time-tiered',
  /** 旧 URL 兼容值：历史聚合筛选桶。 */
  TASK: 'task',
  /** 旧 URL 兼容值：按秒视频字面量。 */
  LEGACY_VIDEO_SECOND: 'videoSecond',
  /** 旧 URL 兼容值：按秒音频字面量。 */
  LEGACY_AUDIO_SECOND: 'audioSecond',
} as const

export type QuotaTypeOption = (typeof QUOTA_TYPES)[keyof typeof QUOTA_TYPES]

/**
 * 旧 URL 值 → 新计费种类集合。
 *
 * 旧链接打开时必须仍能筛出对应的模型集合，而不是落空。
 */
export const LEGACY_QUOTA_TYPE_KINDS: Readonly<
  Record<string, readonly string[]>
> = {
  [QUOTA_TYPES.TOKEN]: ['token_single', 'token_context', 'token_ratio'],
  [QUOTA_TYPES.REQUEST]: ['token_call'],
  [QUOTA_TYPES.IMAGE]: ['image_call'],
  [QUOTA_TYPES.SECOND]: ['video_second', 'audio_second', 'image_second'],
  [QUOTA_TYPES.TIME_TIERED]: ['token_time_gated'],
  [QUOTA_TYPES.TASK]: ['image_call', 'video_second', 'audio_second'],
  [QUOTA_TYPES.LEGACY_VIDEO_SECOND]: ['video_second'],
  [QUOTA_TYPES.LEGACY_AUDIO_SECOND]: ['audio_second'],
}

/** Quota type labels */
export function getQuotaTypeLabels(
  t: TFunction
): Record<QuotaTypeOption, string> {
  // 12 种计费种类的文案直接取自真源表，与卡片徽标完全一致。
  const kindLabels: Record<string, string> = {}
  for (const info of CARD_BILLING_KINDS) {
    kindLabels[info.kind] = t(info.labelKey)
  }
  return {
    // 命名与「端点类型」分区的「所有类型」对齐：这一分区的选项是**计费方式**
    // （按量 / 按次 / 按张 / 按秒 / 分时），不是模型，所以「所有…」不能叫「所有模型」。
    [QUOTA_TYPES.ALL]: t('All Types'),
    [QUOTA_TYPES.TOKEN_SINGLE]: kindLabels.token_single,
    [QUOTA_TYPES.TOKEN_CONTEXT]: kindLabels.token_context,
    [QUOTA_TYPES.TOKEN_TIME_GATED]: kindLabels.token_time_gated,
    [QUOTA_TYPES.TOKEN_RATIO]: kindLabels.token_ratio,
    [QUOTA_TYPES.IMAGE_TOKEN]: kindLabels.image_token,
    [QUOTA_TYPES.IMAGE_CALL]: kindLabels.image_call,
    [QUOTA_TYPES.IMAGE_SECOND]: kindLabels.image_second,
    [QUOTA_TYPES.VIDEO_SECOND]: kindLabels.video_second,
    [QUOTA_TYPES.VIDEO_CALL]: kindLabels.video_call,
    [QUOTA_TYPES.AUDIO_SECOND]: kindLabels.audio_second,
    [QUOTA_TYPES.AUDIO_CALL]: kindLabels.audio_call,
    [QUOTA_TYPES.TOKEN_CALL]: kindLabels.token_call,
    // 旧 URL 兼容值没有独立文案：旧链接会被归一化到对应的新计费种类，
    // 侧栏只展示新种类，因此这些值不参与渲染（详见 normalizeQuotaType）。
    [QUOTA_TYPES.TOKEN]: kindLabels.token_single,
    [QUOTA_TYPES.REQUEST]: kindLabels.token_call,
    [QUOTA_TYPES.IMAGE]: kindLabels.image_call,
    [QUOTA_TYPES.SECOND]: kindLabels.video_second,
    [QUOTA_TYPES.TIME_TIERED]: kindLabels.token_time_gated,
    [QUOTA_TYPES.TASK]: kindLabels.image_call,
    [QUOTA_TYPES.LEGACY_VIDEO_SECOND]: kindLabels.video_second,
    [QUOTA_TYPES.LEGACY_AUDIO_SECOND]: kindLabels.audio_second,
  }
}

/**
 * 侧栏展示的定价类型选项顺序（2026-12-11 用户决策）：
 * 12 种计费种类改名后「同名的合在一起」，按展示文案键聚合成 9 个显示组，
 * 取组代表 kind 作为筛选值；组内成员共同参与计数与过滤，旧桶不展示。
 */
export const QUOTA_TYPE_FILTER_VALUES: readonly QuotaTypeOption[] =
  CARD_BILLING_GROUPS.map((group) => group.representative)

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
