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
// Model Types
// ============================================================================

/**
 * Bound channel information
 */
export interface BoundChannel {
  name: string
  type: number
}

/**
 * Model entity from API
 */
export type ModelSquareState = 'visible' | 'unavailable' | 'hidden' | 'partial'

/**
 * How a model row relates to the `models` metadata table.
 *
 * `has`  — a row exists in the table (`id > 0`).
 * `none` — the row is synthetic: the name is configured on a channel but was
 *          never given metadata, so the API returns it with `id === 0`.
 */
export type ModelMetadataFilter = 'has' | 'none'

/**
 * Whether the official reference price covers a model.
 *
 * `available` — the official price preset carries at least one finite price
 *               dimension for the model, so the Uter price can be expressed as
 *               a discount against it.
 * `missing`   — the official preset has no usable entry, so there is no
 *               reference price to compare against.
 */
export type ModelOfficialPricingFilter = 'available' | 'missing'

/**
 * How a model is priced.
 *
 * `standard`      — ordinary per-token pricing: a `ModelRatio` (plus the
 *                   optional `CompletionRatio`/cache ratios), no expression.
 * `expression`    — a billing expression drives the price: either
 *                   `billing_mode === 'tiered_expr'` with a `billing_expr`,
 *                   or a per-call `ModelPrice` that overrides ratios.
 * `unset`         — neither a ratio nor a price is configured, and the
 *                   built-in fallback does not cover the name either.
 * `unconfigured`  — nothing is configured, but a built-in default exists, so
 *                   the platform would still serve the model at the default
 *                   rate. Distinguishing this from `unset` is what tells an
 *                   admin "this is covered" apart from "this will be
 *                   rejected at relay time".
 */
export type ModelPricingFilter =
  | 'standard'
  | 'dynamic'
  | 'special_expression'
  | 'expression'
  | 'unset'
  | 'unconfigured'
  | 'loading'
  | 'error'

export interface Model {
  square_state?: ModelSquareState
  has_metadata?: boolean
  configured_channel_count?: number
  id: number
  model_name: string
  description?: string
  icon?: string
  tags?: string
  vendor_id?: number
  endpoints?: string
  supported_endpoints?: string[]
  status: number
  sync_official: number
  created_time: number
  updated_time: number
  name_rule: number
  // Runtime fields
  bound_channels?: BoundChannel[]
  enable_groups?: string[]
  quota_types?: number[]
  matched_models?: string[]
  matched_count?: number
}

/**
 * Vendor entity from API
 */
export interface Vendor {
  model_count?: number
  version?: string
  id: number
  name: string
  description?: string
  icon?: string
  status: number
  created_time: number
  updated_time: number
}

/**
 * Prefill group entity
 */
export interface PrefillGroup {
  id: number
  name: string
  type: 'model' | 'tag' | 'endpoint'
  items: string | string[]
  description?: string
}

// ============================================================================
// API Request/Response Types
// ============================================================================

/**
 * Get models list parameters
 */
export interface GetModelsParams {
  square_state?: ModelSquareState
  include_channel_models?: boolean
  p?: number
  page_size?: number
  vendor?: string // vendor ID to filter by
  status?: string // filter by status
  sync_official?: string // filter by sync_official status
}

/**
 * Search models parameters
 */
export interface SearchModelsParams {
  square_state?: ModelSquareState
  include_channel_models?: boolean
  keyword?: string
  vendor?: string // vendor ID to filter by
  status?: string // filter by status
  sync_official?: string // filter by sync_official status
  p?: number
  page_size?: number
}

/**
 * Get models response
 */
export interface GetModelsResponse {
  success: boolean
  message?: string
  data?: {
    items: Model[]
    total: number
    page: number
    page_size: number
    vendor_counts?: Record<string, number>
  }
}

/**
 * Get model detail response
 */
export interface GetModelResponse {
  success: boolean
  message?: string
  data?: Model
}

/**
 * Get vendors response
 */
export interface GetVendorsResponse {
  success: boolean
  message?: string
  data?: {
    items: Vendor[]
    total: number
    page: number
    page_size: number
  }
}

/**
 * Get vendor response
 */
export interface GetVendorResponse {
  success: boolean
  message?: string
  data?: Vendor
}

/**
 * Sync diff data
 */
export type MetadataSyncField =
  | 'description'
  | 'icon'
  | 'tags'
  | 'vendor'
  | 'endpoints'
  | 'name_rule'
  | 'status'
  | 'context_length'
  | 'max_output_tokens'
  | 'knowledge_cutoff'
  | 'release_date'
  | 'input_modalities'
  | 'output_modalities'
export type MetadataSyncValues = {
  description: string
  icon: string
  tags: string
  vendor: string
  endpoints: string
  name_rule: number
  status: number
  /**
   * Catalog specs sourced from models.dev. 0 / '' means the upstream does not
   * publish this fact; the sync diff uses that to decide whether a row differs.
   */
  context_length: number
  max_output_tokens: number
  knowledge_cutoff: string
  release_date: string
  /** Comma-joined modality list; the pricing API splits it into an array. */
  input_modalities: string
  output_modalities: string
}
export type MetadataSyncCandidate = {
  model_name: string
  kind:
    | 'create'
    | 'update'
    | 'unchanged'
    | 'blocked'
    | 'missing_upstream'
    | 'missing_vendor'
  scope: 'site' | 'catalog'
  record_version: string
  fields: Array<{
    field: MetadataSyncField
    local: string | number
    upstream: string | number
  }>
  upstream?: MetadataSyncValues
  vendor_to_create?: string
}
export type MetadataSyncSource = {
  locale: SyncLocale
  models_url: string
  vendors_url: string
  version: string
  /** Second upstream providing catalog specs (context window, modalities, ...). */
  models_dev_url?: string
  /** Populated when the spec source failed; the copy sync still succeeds. */
  models_dev_error?: string
  /** How many site models got spec fields merged from models.dev. */
  spec_match_count: number
}
export type MetadataSyncPreview = {
  source: MetadataSyncSource
  candidates: MetadataSyncCandidate[]
}
export type MetadataSyncSelection = {
  model_name: string
  record_version: string
  create: boolean
  fields: MetadataSyncField[]
}
export type MetadataSyncRequest = {
  locale: SyncLocale
  source_version: string
  selections: MetadataSyncSelection[]
}
export type MetadataSyncResult = {
  created_models: string[]
  updated_models: MetadataSyncSelection[]
  created_vendors: string[]
}
export interface SyncUpstreamResponse {
  success: boolean
  message?: string
  data?: MetadataSyncResult
}
export interface PreviewUpstreamDiffResponse {
  success: boolean
  message?: string
  data?: MetadataSyncPreview
}

/**
 * Missing models response
 */
export interface MissingModelsResponse {
  success: boolean
  message?: string
  data?: string[]
}

/**
 * Prefill groups response
 */
export interface PrefillGroupsResponse {
  success: boolean
  message?: string
  data?: PrefillGroup[]
}

/**
 * One model's usage ranking, as shown by the model square order dialog.
 */
export type ModelSquareUsage = {
  model_name: string
  icon?: string
  vendor_name?: string
  vendor_icon?: string
  requests: number
  tokens: number
}

export interface ModelSquareUsageResponse {
  success: boolean
  message?: string
  data?: ModelSquareUsage[]
}

// ============================================================================
// Form Data Types
// ============================================================================

/**
 * Vendor form schema
 */
export const vendorFormSchema = z.object({
  id: z.number().optional(),
  name: z
    .string()
    .trim()
    .min(1, 'Vendor name is required')
    .max(128, 'Vendor name and icon must not exceed 128 characters.'),
  description: z.string().default(''),
  icon: z
    .string()
    .max(128, 'Vendor name and icon must not exceed 128 characters.')
    .default(''),
  version: z.string().optional(),
})

export type VendorFormValues = z.infer<typeof vendorFormSchema>

/**
 * Prefill group form schema
 */
export const prefillGroupFormSchema = z.object({
  id: z.number().optional(),
  name: z.string().min(1, 'Group name is required'),
  description: z.string().optional(),
  type: z.enum(['model', 'tag', 'endpoint']),
  items: z.union([z.string(), z.array(z.string())]),
})

export type PrefillGroupFormValues = z.infer<typeof prefillGroupFormSchema>

// ============================================================================
// Utility Types
// ============================================================================

/**
 * Name rule type
 */
export type NameRule = 0 | 1 | 2 | 3 // exact, prefix, contains, suffix
// disabled, enabled
// usage-based, per-call

/**
 * Sync locale
 */
export type SyncLocale = 'zh' | 'zh-CN' | 'en' | 'ja'

/**
 * Sync upstream source
 */
export type SyncSource = 'official'

// ============================================================================
// Model Deployments Types
// ============================================================================

/**
 * Model tab type
 */
export type ModelTabCategory =
  | 'metadata'
  | 'vendors'
  | 'deployments'
  | 'channels'

/**
 * Deployment entity from API
 */
export interface Deployment {
  id: string | number
  container_name?: string
  deployment_name?: string
  name?: string
  status?: string
  provider?: string
  /**
   * Human readable string returned by backend, e.g. "2 hour 15 minutes"
   * or "completed".
   */
  time_remaining?: string
  /**
   * Remaining minutes (numeric) returned by backend.
   */
  compute_minutes_remaining?: number
  /**
   * Served minutes (numeric) returned by backend.
   */
  compute_minutes_served?: number
  /**
   * Completed percent (0-100) returned by backend.
   */
  completed_percent?: number
  hardware_info?: string | Record<string, unknown>
  hardware_name?: string
  brand_name?: string
  hardware_quantity?: number
  created_at?: string | number
  updated_at?: string | number
  [key: string]: unknown
}

/**
 * Deployment settings response
 */
export interface DeploymentSettingsResponse {
  success: boolean
  message?: string
  data?: {
    enabled?: boolean
    [key: string]: unknown
  }
}

/**
 * 模型管理页「渠道」标签的只读行：来自渠道设置页 channel_settings，
 * model_count 沿用渠道设置表自身的 models 逗号清单口径。
 */
export interface ModelSettingChannel {
  id: number
  name: string
  type: number
  group: string
  status: number
  models: string
  remark: string
  model_count: number
  created_time: number
}

export interface SearchModelSettingChannelsResponse {
  success: boolean
  message?: string
  data?: {
    items: ModelSettingChannel[]
    total: number
    page?: number
    page_size?: number
  }
}

/**
 * List deployments response
 */
export interface ListDeploymentsResponse {
  success: boolean
  message?: string
  data?: {
    items?: Deployment[]
    total?: number
    page?: number
    page_size?: number
    status_counts?: Record<string, number>
  }
}
