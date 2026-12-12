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
import { z } from 'zod'

// ============================================================================
// Channel Schema & Types
// ============================================================================

export const channelInfoSchema = z.object({
  is_multi_key: z.boolean().default(false),
  multi_key_size: z.number().default(0),
  multi_key_status_list: z.record(z.string(), z.number()).optional(),
  multi_key_disabled_reason: z.record(z.string(), z.string()).optional(),
  multi_key_disabled_time: z.record(z.string(), z.number()).optional(),
  multi_key_polling_index: z.number().default(0),
  multi_key_mode: z.enum(['random', 'polling']).default('random'),
})

export const channelSchema = z.object({
  id: z.number(),
  type: z.number(),
  key: z.string(),
  // Display-only redacted key (one masked line per credential). The plaintext
  // key is never returned here; revealing it requires separate verification.
  masked_key: z.string().optional().default(''),
  openai_organization: z.string().nullish(),
  test_model: z.string().nullish(),
  status: z.number(), // 1: enabled, 0: manual disabled, 2: auto disabled
  name: z.string(),
  weight: z.number().nullish(),
  created_time: z.number(),
  test_time: z.number(),
  response_time: z.number(), // in milliseconds
  base_url: z.string().nullish(),
  other: z.string().default(''),
  balance: z.number().default(0), // in USD
  balance_updated_time: z.number(),
  models: z.string().default(''),
  group: z.string().default('default'),
  used_quota: z.number().default(0),
  model_mapping: z.string().nullish(),
  status_code_mapping: z.string().nullish(),
  priority: z.number().nullish(),
  auto_ban: z.number().nullish(),
  other_info: z.string().default(''),
  tag: z.string().nullish(),
  setting: z.string().nullish(),
  param_override: z.string().nullish(),
  header_override: z.string().nullish(),
  remark: z.string().default(''),
  max_input_tokens: z.number().default(0),
  channel_info: channelInfoSchema.default({
    is_multi_key: false,
    multi_key_size: 0,
    multi_key_polling_index: 0,
    multi_key_mode: 'random',
  }),
  settings: z.string().default('{}'), // other_settings JSON
})

export type Channel = z.infer<typeof channelSchema>

// ============================================================================
// Channel Settings Types
// ============================================================================

export interface ChannelSettings {
  pricing_engine?: 'uter' | 'upstream' | ''
  task_plugin_key?: string
  task_extend_plugin_keys?: string[]
  force_format?: boolean
  thinking_to_content?: boolean
  proxy?: string
  pass_through_body_enabled?: boolean
  responses_websocket_enabled?: boolean
  system_prompt?: string
  system_prompt_override?: boolean
  http_protocol?: 'auto' | 'http1' | string
  http2_connection_shards?: number
  tls_insecure_skip_verify?: boolean
}

export interface ChannelBranding {
  display_name?: string
  logo?: string
  logo_dark?: string
}

export interface ChannelOtherSettings {
  azure_responses_version?: string
  vertex_key_type?: 'json' | 'api_key'
  vertex_project_id?: string
  vertex_api_version?: 'v1' | 'v1beta1'
  openrouter_enterprise?: boolean
  aws_key_type?: 'ak_sk' | 'api_key'
  aws_api_type?: 'invoke_model' | 'mantle'
  allow_service_tier?: boolean
  disable_store?: boolean
  allow_safety_identifier?: boolean
  allow_include_obfuscation?: boolean
  allow_inference_geo?: boolean
  allow_speed?: boolean
  claude_beta_query?: boolean
  ollama_openai_chat?: boolean
  disable_task_polling_sleep?: boolean
  upstream_model_update_check_enabled?: boolean
  upstream_model_update_auto_sync_enabled?: boolean
  upstream_model_update_ignored_models?: string[]
  upstream_model_update_last_check_time?: number
  upstream_model_update_last_detected_models?: string[]
  advanced_custom?: AdvancedCustomConfig
  branding?: ChannelBranding
  plugin_config?: Record<string, unknown>
}

export interface AdvancedCustomConfig {
  advanced_routes?: AdvancedCustomRoute[]
  /**
   * Optional display name shown on channel cards instead of the default
   * "Advanced Custom" type label. Empty = use the default label.
   */
  display_name?: string
  /**
   * Optional logo (image URL or data URL) rendered before the display name.
   * Empty = use the default type icon.
   */
  logo?: string
  /**
   * Optional dark-theme logo. When set, it is rendered instead of `logo` in
   * dark mode so the mark stays visible (e.g. a white-stroke SVG on a dark
   * surface). Empty = fall back to `logo`. We store it explicitly rather than
   * recoloring at render time so the exact SVG the user provided is used.
   */
  logo_dark?: string
}

export interface AdvancedCustomRoute {
  incoming_path?: string
  upstream_path?: string
  converter?: AdvancedCustomConverter
  models?: string[]
  auth?: AdvancedCustomRouteAuth
  pass_through_body_enabled?: boolean
}

export interface AdvancedCustomRouteAuth {
  type?: AdvancedCustomAuthType
  name?: string
  value?: string
}

export type AdvancedCustomConverter =
  | 'none'
  | 'anthropic_messages_to_openai_chat_completions'
  | 'openai_chat_completions_to_anthropic_messages'
  | 'openai_chat_completions_to_openai_responses'
  | 'openai_responses_to_openai_chat_completions'
  | 'openai_responses_to_gemini_generate_content'
  | 'gemini_generate_content_to_openai_chat_completions'
  | 'openai_chat_completions_to_gemini_generate_content'
  | 'claude_messages_to_openai_responses'
  | 'gemini_generate_content_to_openai_responses'

export type AdvancedCustomAuthType = 'none' | 'header' | 'query'

// ============================================================================
// API Response Types
// ============================================================================

export interface GetChannelsResponse {
  success: boolean
  message?: string
  data?: {
    items: Channel[]
    total: number
    page: number
    page_size: number
    type_counts?: Record<string, number>
  }
}

export interface SearchChannelsResponse {
  success: boolean
  message?: string
  data?: {
    items: Channel[]
    total: number
    type_counts?: Record<string, number>
  }
}

export interface GetChannelResponse {
  success: boolean
  message?: string
  data?: Channel
}

export interface ChannelOpsResponse {
  success: boolean
  message?: string
  data?: {
    retry_times: number
    request_policy?: {
      automatic_disable: boolean
      source: string
    }
  }
}

export interface ChannelTestResponse {
  success: boolean
  message?: string
  error_code?: string
  time?: number
  data?: {
    response_time?: number
    error?: string
  }
}

export interface ChannelBalanceResponse {
  success: boolean
  message?: string
  balance?: number
  currency?: string
  raw_response?: string
}

export interface FetchModelsResponse {
  success: boolean
  message?: string
  data?: string[]
}

export interface ChannelPricingRawComponent {
  type: string
  name?: string
  raw_amount: number
  raw_currency: string
  raw_unit: string
  normalized_usd: number
  fx_rate?: number
  fx_source?: string
  fx_timestamp?: number
  currency_inferred: boolean
  price_source: string
  effective_at?: number
}

export interface ChannelOfficialPricingTier {
  range_name: string
  time_band?: string
  min_input_tokens?: number
  max_input_tokens?: number
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  create_cache_per_million_usd?: number
  create_cache_1h_per_million_usd?: number
  create_cache_12h_per_million_usd?: number
  audio_input_per_million_usd?: number
  audio_output_per_million_usd?: number
  image_input_per_million_usd?: number
  image_output_per_million_usd?: number
  image_cache_per_million_usd?: number
  thinking_input_per_million_usd?: number
  thinking_output_per_million_usd?: number
  thinking_cache_per_million_usd?: number
  thinking_create_cache_per_million_usd?: number
  thinking_image_input_per_million_usd?: number
  multi_input_output_per_million_usd?: number
  thinking_multi_input_output_per_million_usd?: number
  per_unit_usd?: number
  unit: string
  raw_price_types?: string[]
  raw_components?: ChannelPricingRawComponent[]
}

export interface ChannelPricingComponentView {
  name?: string
  type?: string
  unit: string
  usd: number
}

export interface ChannelOfficialPricingView {
  currency: string
  fx_rate_to_usd?: number
  unit: string
  tiers: ChannelOfficialPricingTier[]
  /** 优特官方价：billing_expr 首档系数原值（Uter-Claude / Uter-GPT 六价）。 */
  card_original_price?: ChannelOfficialPricingTier
  /** 渠道原始价：优特官方价 × 充值成本率 ÷ USD 汇率（六价）。 */
  channel_original_price?: ChannelOfficialPricingTier
  channel_price?: ChannelOfficialPricingTier
  channel_price_tiers?: ChannelOfficialPricingTier[]
  component_prices?: ChannelPricingComponentView[]
  discount_group?: string
  discount_model_group?: string
  discount_ratio?: number
  source: string
  fetched_at: number
  needs_review?: boolean
  review_reasons?: string[]
  billing_mode?: string
  billing_expr?: string
  expression_hash?: string
  expression_status?: string
  expression_error?: string
  price_kind?: string
  verification_status?: string
  freshness_state?: string
  source_url?: string
  official_reference?: {
    origin?: string
    source_id?: string
    source_url?: string
    content_hash?: string
    fetched_at?: number
    absolute_amounts?: boolean
  }
}

export interface ChannelUpstreamQuoteTier {
  range_name: string
  time_band?: string
  min_input_tokens?: number
  max_input_tokens?: number
  unit: string
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  create_cache_per_million_usd?: number
  create_cache_1h_per_million_usd?: number
  create_cache_12h_per_million_usd?: number
  image_input_per_million_usd?: number
  image_output_per_million_usd?: number
  image_cache_per_million_usd?: number
  thinking_input_per_million_usd?: number
  thinking_output_per_million_usd?: number
  thinking_cache_per_million_usd?: number
  thinking_create_cache_per_million_usd?: number
  thinking_image_input_per_million_usd?: number
  multi_input_output_per_million_usd?: number
  thinking_multi_input_output_per_million_usd?: number
  audio_input_per_million_usd?: number
  audio_output_per_million_usd?: number
  per_unit_usd?: number
  per_call_usd?: number
  raw_components?: ChannelPricingRawComponent[]
}

export interface ChannelUpstreamQuoteView {
  price_basis: string
  currency: string
  unit: string
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  create_cache_per_million_usd?: number
  create_cache_1h_per_million_usd?: number
  create_cache_12h_per_million_usd?: number
  image_input_per_million_usd?: number
  image_output_per_million_usd?: number
  image_cache_per_million_usd?: number
  thinking_input_per_million_usd?: number
  thinking_output_per_million_usd?: number
  thinking_cache_per_million_usd?: number
  thinking_create_cache_per_million_usd?: number
  thinking_image_input_per_million_usd?: number
  multi_input_output_per_million_usd?: number
  thinking_multi_input_output_per_million_usd?: number
  audio_input_per_million_usd?: number
  audio_output_per_million_usd?: number
  per_unit_usd?: number
  per_call_usd?: number
  source: string
  discount_group?: string
  discount_ratio?: number
  tiers?: ChannelUpstreamQuoteTier[]
}

export interface ChannelInternalPricingTierView {
  range_name: string
  time_band?: string
  min_input_tokens?: number
  max_input_tokens?: number
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  create_cache_per_million_usd?: number
  per_unit_usd?: number
  unit: string
}

export interface ChannelInternalPricingView {
  mode:
    | 'per_1m_token'
    | 'per_call'
    | 'per_second'
    | 'per_minute'
    | 'tiered_table'
    | 'tiered_expr'
  billing_expr?: string
  tiers?: ChannelInternalPricingTierView[]
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  create_cache_per_million_usd?: number
  audio_input_per_million_usd?: number
  audio_output_per_million_usd?: number
  image_input_per_million_usd?: number
  thinking_input_per_million_usd?: number
  thinking_output_per_million_usd?: number
  thinking_cache_per_million_usd?: number
  thinking_create_cache_per_million_usd?: number
  thinking_image_input_per_million_usd?: number
  multi_input_output_per_million_usd?: number
  thinking_multi_input_output_per_million_usd?: number
  per_call_usd?: number
  per_second_usd?: number
  per_minute_usd?: number
  note?: string
  source?: string
  discount_group?: string
  discount_model_group?: string
  discount_ratio?: number
  updated_at: number
}

export interface ChannelPurchaseCostView {
  pricing: ChannelInternalPricingView
  verified: boolean
  source?: string
  note?: string
  updated_at?: number
  status?: string
  evidence_id?: string
  evidence_hash?: string
  source_reference?: string
  verified_at?: number
  effective_from?: number
  effective_until?: number
}

/** 第 11 章采购成本真实性展示契约（后端 purchase_truth 投影，只读）。 */
export interface ChannelPurchaseTruthView {
  status: string
  status_label: string
  eligible_for_profit: boolean
  can_auto_update: boolean
  legacy_unverified: boolean
  evidence_id?: string
  evidence_hash?: string
  source_reference?: string
  verified_at?: number
  effective_from?: number
  effective_until?: number
  reason?: string
}

export interface ChannelModelPricingRecord {
  channel_id: number
  model_name: string
  provider: string
  model_provider?: string
  region: string
  deployment_id: string
  /** Uter-Router 多分组价格行身份；空值仅表示历史行未标注分组。 */
  condition_key?: string
  upstream_group?: string
  currency: string
  pricing_source: string
  pricing_status: 'official_only' | 'configured' | 'needs_review' | string
  pricing_version: string
  price_shape?: string
  price_supported: boolean
  fetched_at: number
  updated_at: number
  stale: boolean
  fetched_age_hours: number
  lifecycle_status?:
    | 'ACTIVE'
    | 'UPDATED'
    | 'DEPRECATED'
    | 'DISABLED'
    | 'NOT_FOUND'
    | 'SYNC_FAILED'
    | string
  lifecycle_reason?: string
  last_seen_at?: number
  missing_sync_count?: number
  official?: ChannelOfficialPricingView
  upstream_quote?: ChannelUpstreamQuoteView
  internal?: ChannelInternalPricingView
  purchase?: ChannelPurchaseCostView
  purchase_truth?: ChannelPurchaseTruthView
  price_anomalies?: string[]
  /** 后端统一只读核验结果；预览列表与复核列表必须共用此字段。 */
  self_check_state?: 'CORRECT' | 'INCORRECT' | 'NOT_APPLICABLE' | string
  self_check_reasons?: string[]
  self_check_warnings?: string[]
}

export interface ChannelModelPricingListResponse {
  success: boolean
  message?: string
  data?: {
    channel_id: number
    items: ChannelModelPricingRecord[]
  }
}

export interface ChannelModelPricingUpdateResponse {
  success: boolean
  message?: string
  data?: ChannelModelPricingRecord
}

export interface CopyChannelResponse {
  success: boolean
  message?: string
  data?: {
    id: number
  }
}

// ============================================================================
// Multi-Key Management Types
// ============================================================================

export interface KeyStatus {
  index: number
  status: number // 1: enabled, 2: manual disabled, 3: auto disabled
  disabled_time?: number
  reason?: string
  key_preview?: string
}

export type MultiKeyConfirmAction = {
  type:
    | 'enable'
    | 'disable'
    | 'delete'
    | 'enable-all'
    | 'disable-all'
    | 'delete-disabled'
  keyIndex?: number
}

export interface MultiKeyStatusResponse {
  success: boolean
  message?: string
  data?: {
    keys: KeyStatus[]
    total: number
    page: number
    page_size: number
    total_pages: number
    enabled_count: number
    manual_disabled_count: number
    auto_disabled_count: number
  }
}

// ============================================================================
// API Request Parameters
// ============================================================================

export type ChannelSortBy =
  | 'id'
  | 'name'
  | 'priority'
  | 'balance'
  | 'response_time'
  | 'test_time'

export type ChannelSortOrder = 'asc' | 'desc'

export interface GetChannelsParams {
  p?: number
  page_size?: number
  status?: string // 'enabled', 'disabled', or empty for all
  type?: number
  group?: string
  id_sort?: boolean
  tag_mode?: boolean
  sort_by?: ChannelSortBy
  sort_order?: ChannelSortOrder
}

export interface SearchChannelsParams {
  keyword?: string
  group?: string
  model?: string
  status?: string
  type?: number
  id_sort?: boolean
  tag_mode?: boolean
  sort_by?: ChannelSortBy
  sort_order?: ChannelSortOrder
  p?: number
  page_size?: number
}

export interface CopyChannelParams {
  suffix?: string
  reset_balance?: boolean
}

export interface MultiKeyManageParams {
  channel_id: number
  action:
    | 'get_key_status'
    | 'disable_key'
    | 'enable_key'
    | 'enable_all_keys'
    | 'disable_all_keys'
    | 'delete_key'
    | 'delete_disabled_keys'
  key_index?: number
  page?: number
  page_size?: number
  status?: number // 1=enabled, 2=manual_disabled, 3=auto_disabled
}

export interface BatchDeleteParams {
  ids: number[]
}

export interface BatchSetTagParams {
  ids: number[]
  tag: string | null
}

export interface TagOperationParams {
  tag: string
  new_tag?: string
  priority?: number
  weight?: number
  model_mapping?: string
  models?: string
  groups?: string
}

// ============================================================================
// Form Data Types
// ============================================================================

// ============================================================================
// Add Channel Request (special structure)
// ============================================================================

export interface AddChannelRequest {
  mode: 'single' | 'batch' | 'multi_to_single'
  multi_key_mode?: 'random' | 'polling'
  batch_add_set_key_prefix_2_name?: boolean
  channel: Partial<Channel>
}
