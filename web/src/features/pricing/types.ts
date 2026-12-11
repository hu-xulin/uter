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
// ----------------------------------------------------------------------------
// Pricing Types
// ----------------------------------------------------------------------------

export type PricingVendor = {
  id: number
  name: string
  icon?: string
  description?: string
  /**
   * 关联模型数，口径与管理页「关联模型数」完全一致
   * (model.GetEffectiveVendorModelCounts：models 表计数 + 按名称规则归因的
   * 合成默认品牌)。后端在定价端点 `updatePricing` 中通过
   * `syncVendorModelCounts` 填充，前端侧边栏优先采用该值，确保定价页与管理页
   * 的供应商模型数一一对应。旧载荷缺失时回落到本地从 models 数组重算。
   */
  model_count?: number
}

export type BillingUsageUnit = 'second' | 'count' | 'token' | 'credit'

export type BillingUsageFieldSchema = {
  // Backend jsplugin.UsageFieldSchema.Type is an unconstrained string on the
  // wire. Enum fields may explicitly declare `string`; every consumer treats
  // non-number/non-boolean fields as enum fields, so this stays exhaustive.
  type?: 'number' | 'boolean' | 'string'
  unit?: BillingUsageUnit
  unitLabel?: string | Record<string, string>
  enum?: string[]
  enumLabels?: Record<string, string | Record<string, string>>
  description?: string | Record<string, string>
}

export type BillingUsageSchema = Record<string, BillingUsageFieldSchema>

export type BillingUsageExample = {
  label: string
  facts: Record<string, string | number>
}

export type BillingPluginVariant = {
  plugin_key: string
  plugin_name: string
  icon?: string
  billing_expr: string
  billing_mode?: 'ratio' | 'tiered_expr'
  billing_usage_schema: BillingUsageSchema
  billing_usage_examples?: BillingUsageExample[]
}

/** One official price tier of a channel model (e.g. 720P/1080P/2K). */
export type PricingOfficialTier = {
  label: string
  usd: number
  /** Price dimension: output_image (generation) vs input_image (prompt). */
  dimension?: string
  /** Currency of the raw amount; USD means vendor-published, other values are FX-converted. */
  currency?: string
  /** Where the amount came from (e.g. bailian-channel). */
  source?: string
  /** Deployment region of the published price. */
  region?: string
  /** §10.7: stable evidence identity; never infer conditions from the label. */
  evidence_key?: string
  tier_key?: string
  deployment?: string
  service_tier?: string
  billing_unit?: string
  condition_key?: string
  source_url?: string
  source_type?: string
  verification_status?: string
}

/** Uter-Claude / Uter-GPT 六价的原始档位金额（后端 Money 序列化为数字）。 */
export type PricingSixPriceTier = {
  range_name?: string
  unit?: string
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  create_cache_per_million_usd?: number
  create_cache_1h_per_million_usd?: number
  create_cache_12h_per_million_usd?: number
  image_input_per_million_usd?: number
  image_output_per_million_usd?: number
  image_cache_per_million_usd?: number
  audio_input_per_million_usd?: number
  audio_output_per_million_usd?: number
  per_unit_usd?: number
}

export type PricingChannelPrice = {
  /** Stable channel identity. Name is mutable; ID is authoritative. */
  channel_id?: number
  name: string
  model_ratio?: number
  completion_ratio?: number
  model_price?: number
  per_second_usd?: number
  per_minute_usd?: number
  billing_mode?: string
  billing_expr?: string
  cache_ratio?: number
  create_cache_ratio?: number
  audio_ratio?: number
  audio_completion_ratio?: number
  status?: string
  official_model_ratio?: number
  official_completion_ratio?: number
  official_cache_ratio?: number
  official_create_cache_ratio?: number
  official_model_price?: number
  official_per_second_usd?: number
  /** Unit and first-hand verification of the official basis. */
  official_unit?: string
  official_verified?: boolean
  /** 第一手官方价证据来源；百炼帮助中心对第三方模型只是渠道报价。 */
  official_source?: string
  /** 官方价证据验证状态：VERIFIED / STALE / NEEDS_REVIEW / UNVERIFIED。 */
  official_verification_status?: string
  /** 官方价新鲜度：CURRENT_VERIFIED / LAST_KNOWN_GOOD / STALE。 */
  official_freshness_state?: string
  /** Official visual/long-cache ratios from the channel's own basis. */
  official_image_ratio?: number
  official_image_output_ratio?: number
  official_image_cache_ratio?: number
  official_create_cache_1h_ratio?: number
  official_create_cache_12h_ratio?: number
  official_audio_ratio?: number
  official_audio_completion_ratio?: number
  /** Every official tier with its own label and USD, for per-tier rendering. */
  official_tiers?: PricingOfficialTier[]
  /** ②卡片原价 / ③渠道原价，只对 Uter-Claude / Uter-GPT 写入。 */
  card_original_price?: PricingSixPriceTier
  channel_original_price?: PricingSixPriceTier
  /** ②优特原价的完整分档真值（每档来自上游表达式原文）。划线行按此逐档对齐显示。 */
  card_original_tiers?: PricingOfficialTier[]
  /** Upstream identity of this price row; required for same-ID multi-region channels. */
  region?: string
  deployment_id?: string
  /** Currency/unit/dimension/tier/region/deployment of the displayed amount. */
  comparison_scope?: string
  quota_type: number
}

export type PricingExpressionSummary = {
  status: string
  expression_hash?: string
  billing_unit?: string
  tier_labels?: string[]
  variables?: string[]
  usage_keys?: string[]
  has_request_rules: boolean
  has_fixed_price: boolean
  has_task_usage: boolean
  comparable: boolean
  comparison_reason?: string
}

export type PricingModel = {
  billing_plugin_variants?: BillingPluginVariant[]
  id: number
  model_name: string
  /**
   * 已按访客语言解析好的描述（后端 `localizePricingDescriptions` 的产物）。
   */
  description?: string
  /**
   * 全语种描述副本（locale -> 文本），后端随定价接口一起下发。
   * 切换界面语言时前端据此在本地重绘，无需为每种语言重新请求；
   * 缺失的语种由 `resolveLocalizedText` 沿 zh-TW → zh → en 回退。
   */
  descriptions?: Record<string, string>
  icon?: string
  vendor_id?: number
  vendor_name?: string
  vendor_icon?: string
  vendor_description?: string
  quota_type: number
  model_ratio: number
  completion_ratio: number
  model_price?: number
  cache_ratio?: number | null
  create_cache_ratio?: number | null
  image_ratio?: number | null
  audio_ratio?: number | null
  audio_completion_ratio?: number | null
  enable_groups: string[]
  /** 承载该模型的启用渠道展示名（管理-渠道的 name，旧契约）。 */
  channels?: string[]
  /** Stable channel IDs of the same enabled channels; authoritative for filtering. */
  channel_ids?: number[]
  /**
   * Display name of the channel whose price this card shows. Set when the plaza
   * expands one card per channel: channels are isolated, so every card must say
   * which channel its sale price belongs to.
   */
  channel_price_name?: string
  /**
   * Provider identity of the channel whose price this card shows (e.g.
   * `uterroute`). Used only to pick a display rule — 优特-Router hides a
   * dimension when its Router sale price has no value — never to compute a price.
   */
  channel_price_provider?: string
  /** Currency/unit/dimension scope of the displayed lowest comparable price. */
  price_comparison_scope?: string
  tags?: string
  /**
   * API-reference capability group (audio/chat/completions/embeddings/image/
   * model/moderation/realtime/rerank/video) assigned by the backend. Drives
   * the sidebar's "Model Tags" filter independently of capability badges.
   */
  category?: string
  supported_endpoint_types?: string[]
  key?: string
  group_ratio?: Record<string, number>
  /** Billing mode (e.g. "tiered_expr") used to flag dynamic pricing */
  billing_mode?: string
  /** Raw expression describing dynamic / tiered billing */
  billing_expr?: string
  /**
   * 卡片计费种类（后端权威判定）：同时表达「按什么单位计量」与「以什么
   * 形态计费」。缺字段时前端按真实字段本地推导（见 lib/card-billing-kind）。
   */
  card_billing_kind?: string
  /** Backend compile status of the expression: EXECUTABLE / UNSUPPORTED / MISSING. */
  expression_status?: string
  /** AST-derived summary; the frontend must render from this, not a regex-extracted coefficient. */
  expression_summary?: PricingExpressionSummary
  /** Channel-configured per-second sale price (media/task models). */
  channel_internal_per_second_usd?: number
  /** Same channel's official per-second list price for comparison. */
  channel_official_per_second_usd?: number
  /** Unit and first-hand verification of the channel official basis. */
  channel_official_unit?: string
  channel_official_verified?: boolean
  /** 方案 §13.3：官方价来源状态与生效时间，来自同一条官方价证据链。 */
  channel_official_verification_status?: string
  channel_official_freshness_state?: string
  channel_official_effective_from?: number
  channel_official_source_url?: string
  /** Every official tier of the selected channel (e.g. 720P/1080P/2K). */
  channel_official_tiers?: PricingOfficialTier[]
  /** ②卡片原价 / ③渠道原价；与后端 channelPriceDisplayView 同源。 */
  card_original_price?: PricingSixPriceTier
  channel_original_price?: PricingSixPriceTier
  /** ②优特原价完整分档，划线行逐档对齐显示；无值时回退单档 card_original_price。 */
  card_original_tiers?: PricingOfficialTier[]
  /** Per-channel configured sale prices keyed by channel display name.
   * Legacy contract; prefer channel_prices_by_id for stable identity. */
  channel_prices?: Record<string, PricingChannelPrice>
  /** Per-channel configured sale prices keyed by stable channel ID. */
  channel_prices_by_id?: Record<string, PricingChannelPrice>
  /** Full upstream identity (ID|provider|region|deployment) keyed sale prices. */
  channel_prices_by_identity?: Record<string, PricingChannelPrice>
  /** When the selected channel has a price row that is not billable. */
  channel_pricing_status?: string
  /**
   * Upstream name replaced by a channel's batch redirect alias. The row stays
   * in the payload for billing/schema consumers; the pricing plaza hides it.
   */
  hidden_by_redirect?: boolean
  /** Task-plugin usage facts and their billing units. */
  billing_usage_schema?: BillingUsageSchema
  /** Display-only labeled usage vectors for pricing examples. */
  billing_usage_examples?: BillingUsageExample[]
  /** Pricing version returned by backend, useful for cache busting */
  pricing_version?: string
  /**
   * Optional model metadata fields reserved for backend-provided catalog data.
   * Keep them data-driven; do not synthesize display values on the client.
   */
  context_length?: number
  max_output_tokens?: number
  knowledge_cutoff?: string
  release_date?: string
  parameter_count?: string
  input_modalities?: Modality[]
  output_modalities?: Modality[]
  capabilities?: ModelCapability[]
}

/** Input/output modalities supported by a model. */
export type Modality = 'text' | 'image' | 'audio' | 'video' | 'file'

/** Functional capabilities a model exposes. */
export type ModelCapability =
  | 'function_calling'
  | 'streaming'
  | 'vision'
  | 'json_mode'
  | 'structured_output'
  | 'reasoning'
  | 'tools'
  | 'system_prompt'
  | 'web_search'
  | 'code_interpreter'
  | 'caching'
  | 'embeddings'

/** Per-section model sets used to build faceted filter options. */
export type PricingFacetModels = {
  channel: PricingModel[]
  vendor: PricingModel[]
  tag: PricingModel[]
  quotaType: PricingModel[]
  endpointType: PricingModel[]
}

export type PricingChannel = {
  /** Stable channel ID; use this to bind prices, never the mutable name. */
  id?: number
  name: string
  type: number
  /** Per-channel branding whitelist from channels.settings (never raw settings). */
  display_name?: string
  logo?: string
  logo_dark?: string
}

export type PricingComparisonDimension = {
  official: string
  uter: string
  ratio?: string
  status: string
  source_type?: string
}

export type PricingComparisonBadge = {
  visible: boolean
  ratio?: string
  basis?: string
}

/**
 * 后端返回的规范化价格条件身份（施工单 §4.9/§4.11）。前端缓存键必须使用
 * identity_key，禁止只用模型名+渠道 ID 拼装，否则不同 Region/Deployment/
 * ServiceTier/Batch/LongContext 的价格会共用同一份比较结果。
 * 未声明的维度由后端留空表示 UNKNOWN，前端不得补默认值。
 */
export type PricingComparisonIdentity = {
  model_name: string
  channel_id: number
  provider?: string
  region?: string
  deployment_id?: string
  service_tier?: string
  condition_key?: string
  batch?: boolean
  long_context?: boolean
  unit?: string
  currency?: string
  price_dimension?: string
  min_input_tokens?: number
  max_input_tokens?: number
  time_band?: string
  identity_key: string
  dimension_status?: string
  dimension_mismatch?: string
}

export type PricingComparisonBasis = {
  tier_label?: string
  timezone?: string
  effective_at?: string
  source_versions?: Record<string, string>
}

/** 后端统一比较结果（方案 §8.1），是定价页角标与折扣排序的唯一真源。 */
export type PricingComparisonResult = {
  model: string
  channel_id?: number
  group?: string
  dimension?: string
  at?: string
  dimensions: Record<string, PricingComparisonDimension>
  badge: PricingComparisonBadge
  basis?: PricingComparisonBasis
  verification_status: string
  freshness_status: string
  pricing_version?: string
  /** P0 完整价格条件身份；缓存键与适用范围展示的唯一真源。 */
  identity?: PricingComparisonIdentity
}

/** 按「模型 + 渠道 + 分组 + 价格版本」索引的后端统一比较结果缓存。 */
export type PricingComparisonResults = Record<
  string,
  PricingComparisonResult | undefined
>

export type PricingData = {
  success: boolean
  message?: string
  data: PricingModel[]
  vendors: PricingVendor[]
  channels?: PricingChannel[]
  group_ratio: Record<string, number>
  usable_group: Record<string, { desc: string; ratio: number }>
  supported_endpoint: Record<string, string>
  auto_groups: string[]
  /** Which reference price the model plaza shows: "official" | "models.dev" | "channel" */
  pricing_source?: string
  /** Per-model official reference ratios keyed by model name then price type */
  official_prices?: Record<string, Record<string, number>>
}

export type TokenUnit = 'M' | 'K'
export type PriceType =
  | 'input'
  | 'output'
  | 'cache'
  | 'create_cache'
  | 'create_cache_1h'
  | 'create_cache_12h'
  | 'image'
  | 'image_output'
  | 'image_cache'
  | 'audio_input'
  | 'audio_output'
// 0: token-based, 1: per-request
