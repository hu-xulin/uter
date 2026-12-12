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
import { getGroups as getUserGroups } from '@/features/users/api'
import { api, type ApiRequestConfig } from '@/lib/api'
import { requireServerSuccess } from '@/lib/server-error-message'

import type { PriorityMove, PriorityOrder } from './lib/channel-priority-order'
import type { InferenceStatus } from './lib/inference-status'
import { sortModelsByVersionDesc } from './lib/model-version-sort'
import type {
  AddChannelRequest,
  BatchDeleteParams,
  BatchSetTagParams,
  Channel,
  ChannelBalanceResponse,
  ChannelInternalPricingView,
  ChannelModelPricingListResponse,
  ChannelModelPricingRecord,
  ChannelModelPricingUpdateResponse,
  ChannelOpsResponse,
  ChannelTestResponse,
  CopyChannelParams,
  CopyChannelResponse,
  FetchModelsResponse,
  GetChannelResponse,
  GetChannelsParams,
  GetChannelsResponse,
  MultiKeyManageParams,
  MultiKeyStatusResponse,
  SearchChannelsParams,
  SearchChannelsResponse,
  TagOperationParams,
} from './types'

/**
 * Upstream catalogs return models in their own order (often alphabetical),
 * which buries the newest versions and dated releases deep in the picker.
 * Sort the fetched list newest-first at the source so every caller — channel
 * create, edit and the fetch dialogs — offers the latest models up front.
 * Locally supplied lists (e.g. a channel's existing models) are untouched.
 */
function withNewestModelsFirst(
  response: FetchModelsResponse
): FetchModelsResponse {
  if (!response.data) return response
  return { ...response, data: sortModelsByVersionDesc(response.data) }
}

export type ChannelUpdatePayload = Partial<Channel> & {
  mode?: AddChannelRequest['mode']
  multi_key_mode?: AddChannelRequest['multi_key_mode']
  upstream_billing_group?: string
}

const channelActionConfig = (
  config: ApiRequestConfig = {}
): ApiRequestConfig => ({
  ...config,
  skipBusinessError: true,
  skipErrorHandler: true,
})

export async function getChannelPriorityOrder(): Promise<PriorityOrder> {
  const response = await api.get<{ success: boolean; data: PriorityOrder }>(
    '/api/channel-setting/priority/order',
    { disableDuplicate: true }
  )
  return requireServerSuccess(response.data).data
}

export async function reorderChannelPriority(
  move: PriorityMove
): Promise<PriorityOrder> {
  const response = await api.post<{ success: boolean; data: PriorityOrder }>(
    '/api/channel-setting/priority/reorder',
    move
  )
  return requireServerSuccess(response.data).data
}

export async function getInferenceStatus(
  channelId: number,
  provider: 'vllm' | 'sglang',
  signal?: AbortSignal
): Promise<InferenceStatus> {
  const response = await api.get<{ success: boolean; data: InferenceStatus }>(
    `/api/channel-setting/${channelId}/${provider}/status`,
    { signal, disableDuplicate: true }
  )
  return requireServerSuccess(response.data).data
}

export type TaskPluginOption = {
  sortPriority?: number
  website?: string
  key: string
  name: string
  description?: Record<string, string> | null
  icon?: string
  hasIcon?: boolean
  baseUrl?: string
  models: string[]
  channelTypes?: number[] | null
  upstreams?: string[] | null
  /** The schema of a request processing instance's config. */
  configSchema?: Record<string, unknown> | null
  /** The schema of the channel plugin config, as the plugin declares it. */
  channelConfig?: Record<string, unknown> | null
  /** Hint and example of the channel key field, localized. */
  keyHint?: Record<string, string> | null
}

export async function getTaskPluginOptions(): Promise<TaskPluginOption[]> {
  const response = await api.get<{
    success: boolean
    data: TaskPluginOption[]
  }>('/api/task_plugin_options')
  // Go marshals a nil slice as JSON null. Plugins that declare no models are
  // still listed (so they can be bound and configured), so normalise the field
  // once here instead of letting every consumer dereference null.
  return requireServerSuccess(response.data).data.map((plugin) => ({
    ...plugin,
    models: plugin.models ?? [],
  }))
}

export type CodexUsageResponse = {
  success: boolean
  message?: string
  upstream_status?: number
  data?: Record<string, unknown>
}

export type CodexResetCreditsResponse = CodexUsageResponse

export type CodexUsageResetResponse = CodexUsageResponse

export type CodexCredentialRefreshResponse = {
  success: boolean
  message?: string
  data?: {
    expires_at?: string
    last_refresh?: string
    account_id?: string
    email?: string
    channel_id?: number
    channel_type?: number
    channel_name?: string
  }
}

// ============================================================================
// Base Channel CRUD Operations
// ============================================================================

/**
 * Get paginated list of channels
 */
export async function getChannels(
  params: GetChannelsParams = {}
): Promise<GetChannelsResponse> {
  const res = await api.get('/api/channel-setting', { params })
  return res.data
}

/**
 * Search channels with filters
 */
export async function searchChannels(
  params: SearchChannelsParams
): Promise<SearchChannelsResponse> {
  const res = await api.get('/api/channel-setting/search', { params })
  return res.data
}

/**
 * Get single channel by ID
 */
export async function getChannel(id: number): Promise<GetChannelResponse> {
  const res = await api.get(`/api/channel-setting/${id}`)
  return res.data
}

/**
 * Get channel operations summary for administrators
 */
export async function getChannelOps(
  autoBan?: boolean
): Promise<ChannelOpsResponse> {
  // Keep the config in a single `ApiRequestConfig`-typed binding: passing the
  // object literal straight to `api.get` lets axios infer the query-params
  // generic from `{ auto_ban }`, which then rejects the spread helper config.
  const config: ApiRequestConfig = {
    ...channelActionConfig(),
    params: autoBan === undefined ? undefined : { auto_ban: autoBan },
  }
  const res = await api.get('/api/channel-setting/ops', config)
  return res.data
}

export async function getChannelDefaultBaseURLs(): Promise<
  Partial<Record<number, string>>
> {
  const response = await api.get<{
    success: boolean
    data: Partial<Record<number, string>>
  }>('/api/channel-setting/default_base_urls')
  return requireServerSuccess(response.data).data
}

/**
 * Create new channel(s)
 * Supports single, batch, and multi-key modes
 */
export async function createChannel(data: AddChannelRequest): Promise<{
  success: boolean
  message?: string
  data?: { id?: number; ids?: number[] }
}> {
  const res = await api.post(
    '/api/channel-setting',
    data,
    channelActionConfig()
  )
  return res.data
}

export type UterAPIChannelResult = {
  channel_id?: number
  name: string
  type?: number
  base_url?: string
  models?: string[]
  pricing_written?: number
  pricing_error?: string
  keys_total?: number
  keys_usable?: number
  key_warning?: string
  error?: string
}

export type UterAPICreateResult = {
  success: boolean
  message?: string
  data?: { channels: UterAPIChannelResult[]; created: number }
}

/**
 * Create one channel per uterapi key. The Claude key only enables the Claude
 * models it can access and the GPT key only the GPT models, so a single channel
 * never rotates across pools.
 */
export type UterAPIKeySlot = {
  name: string
  group: string
  keys: string[]
}

export type ProviderCreatePricingRule = {
  basis: ChannelBatchPricingBasis
  base_price_kind?: SalePriceBaseKind
  mode: string
  value: number
  dimensions?: string[]
  dimension_values?: Record<string, number>
}

export async function createUterAPIChannels(payload: {
  /** 1001 = Uter-API, 1002 = Uter-Router, 1003 = Uter-Claude, 1004 = Uter-GPT. */
  type?: number
  slots: UterAPIKeySlot[]
  group?: string
  /** Operator-visible name; required for the single-channel Uter-Router flow. */
  name?: string
  /** Uter-Router must use the configured endpoint; other brands ignore it. */
  base_url?: string
  /** Uter-Router applies this rule before activation, exactly like Uter-Claude. */
  pricing_rule?: ProviderCreatePricingRule
  /** Exact Configure-prices panel state persisted with the created channel. */
  batch_pricing_config?: ChannelBatchPricingConfig
  /** Deferred Automatic updates state committed with the created channel id. */
  pricing_schedule?: ChannelPricingSchedule
  /** Request names selected in the wizard, including redirect aliases. */
  models?: string
  /** Redirect mapping that turns those aliases into upstream model names. */
  model_mapping?: string
  /** Stable per-wizard key so a retried submit reuses the created channels. */
  idempotency_key?: string
  /**
   * Operator-visible branding for every created channel. The wizard pre-fills
   * the group's built-in logo but lets the operator replace it; an explicitly
   * supplied value must win over the server-side default.
   */
  branding?: { logo?: string; logo_dark?: string }
}): Promise<UterAPICreateResult> {
  const res = await api.post(
    '/api/channel-setting/uterapi',
    payload,
    channelActionConfig()
  )
  return res.data
}

export type UterAPIPricingGroup = { key: string; name: string; ratio: number }

/**
 * Billing groups published by the uterapi pricing document.
 * @public Kept as the typed client surface for the live
 * `GET /api/channel-setting/uterapi/groups` backend endpoint; not yet wired into a UI.
 */
export async function getUterAPIPricingGroups(channelType?: number): Promise<{
  success: boolean
  data?: { groups: UterAPIPricingGroup[] }
}> {
  const res = await api.get('/api/channel-setting/uterapi/groups', {
    params: channelType ? { type: channelType } : undefined,
  })
  return res.data
}

export type UterAPIPricePreview = {
  group: string
  group_name: string
  ratio: number
  currency: string
  fetched_at: number
  authenticated: boolean
  items: ChannelModelPricingRecord[]
}

/**
 * Read-only official and channel prices for a Uter-API billing group, derived
 * from the public catalogue before a channel exists. Nothing is written.
 */
export async function getUterAPIPricePreview(
  group: string,
  channelType?: number
): Promise<{ success: boolean; data?: UterAPIPricePreview }> {
  const res = await api.get('/api/channel-setting/uterapi/price-preview', {
    params: channelType ? { group, type: channelType } : { group },
  })
  return res.data
}

/**
 * Materialize the read-only Uter-API preview into the draft channel so batch
 * pricing can preview and apply rules before the authoritative create-time
 * sync. Without persisted rows the batch endpoint updates zero models.
 */
export async function seedUterAPIPricePreview(
  channelId: number,
  group: string,
  models?: string[]
): Promise<{
  success: boolean
  message?: string
  data?: { channel_id: number; seeded: number }
}> {
  const res = await api.post(
    `/api/channel-setting/${channelId}/uterapi/price-preview/seed`,
    { group, ...(models === undefined ? {} : { models }) },
    channelActionConfig()
  )
  return res.data
}

/**
 * Update existing channel
 */
export async function updateChannel(
  id: number,
  data: ChannelUpdatePayload
): Promise<{
  success: boolean
  message?: string
  data?: Channel
  pricing_verification_pending?: boolean
  pricing_verification_status?: string
}> {
  const res = await api.put(
    '/api/channel-setting/',
    { id, ...data },
    channelActionConfig()
  )
  return res.data
}

/**
 * Update channel enabled/disabled status.
 */
export async function updateChannelStatus(
  id: number,
  status: number
): Promise<{ success: boolean; message?: string; data?: boolean }> {
  const res = await api.post(
    `/api/channel-setting/${id}/status`,
    { status },
    channelActionConfig()
  )
  return res.data
}

/**
 * Batch update channel enabled/disabled status.
 */
export async function batchUpdateChannelStatus(
  ids: number[],
  status: number
): Promise<{ success: boolean; message?: string; data?: number }> {
  const res = await api.post(
    '/api/channel-setting/status/batch',
    { ids, status },
    channelActionConfig()
  )
  return res.data
}

/**
 * Delete single channel
 */
export async function deleteChannel(
  id: number
): Promise<{ success: boolean; message?: string }> {
  const res = await api.delete(
    `/api/channel-setting/${id}`,
    channelActionConfig()
  )
  return res.data
}

/**
 * Batch delete channels
 */
export async function batchDeleteChannels(
  data: BatchDeleteParams
): Promise<{ success: boolean; message?: string; data?: number }> {
  const res = await api.post(
    '/api/channel-setting/batch',
    data,
    channelActionConfig()
  )
  return res.data
}

/**
 * Batch set tag for channels
 */
export async function batchSetChannelTag(
  data: BatchSetTagParams
): Promise<{ success: boolean; message?: string; data?: number }> {
  const res = await api.post(
    '/api/channel-setting/batch/tag',
    data,
    channelActionConfig()
  )
  return res.data
}

// ============================================================================
// Channel Operations
// ============================================================================

/**
 * Test channel connectivity
 */
export async function testChannel(
  id: number,
  params?: { model?: string; endpoint_type?: string; stream?: boolean }
): Promise<ChannelTestResponse> {
  const res = await api.get(
    `/api/channel-setting/test/${id}`,
    channelActionConfig({ params })
  )
  return res.data
}

/**
 * Update channel balance
 */
export async function updateChannelBalance(
  id: number
): Promise<ChannelBalanceResponse> {
  const res = await api.get(
    `/api/channel-setting/update_balance/${id}`,
    channelActionConfig()
  )
  return res.data
}

/**
 * Fetch available models from upstream provider
 */
export async function fetchUpstreamModels(
  id: number
): Promise<FetchModelsResponse> {
  const res = await api.get(
    `/api/channel-setting/fetch_models/${id}`,
    channelActionConfig()
  )
  return withNewestModelsFirst(res.data)
}

/** 某渠道的模型替换事实，来源可以是真实计费日志，也可以是操作员显式探测。 */
export type ModelSubstitution = {
  channel_id: number
  requested_model: string
  returned_model: string
  source_request_id?: string
}

export async function fetchChannelModelSubstitutions(
  id: number
): Promise<ModelSubstitution[]> {
  const res = await api.get<{
    success: boolean
    data: { channel_id: number; substitutions: ModelSubstitution[] }
  }>(`/api/channel-setting/${id}/model_substitutions`, channelActionConfig())
  return requireServerSuccess(res.data).data.substitutions ?? []
}

/** 显式探测结果：上游响应声明的模型与请求模型不一致时才算被替换。 */
export type ModelSubstitutionProbeResult = {
  requested_model: string
  upstream_model?: string
  returned_model?: string
  status?: number
  substituted: boolean
  error?: string
}

export type ModelSubstitutionProbeReport = {
  checked: number
  substitutions: ModelSubstitution[]
  results: ModelSubstitutionProbeResult[]
}

/**
 * 用户主动点击时才调用：每个模型一次极小上游请求，服务端限制并发与 token。
 * 草稿渠道传 base_url/key/channel_type；已保存渠道传 channel_id，密钥由服务端读取。
 */
export async function probeChannelModelSubstitutions(payload: {
  channel_id?: number
  key_index?: number
  base_url?: string
  key?: string
  protocol?: string
  channel_type?: number
  model_mapping?: string
  models: string[]
}): Promise<ModelSubstitutionProbeReport> {
  const res = await api.post<{
    success: boolean
    data: ModelSubstitutionProbeReport
  }>(
    '/api/channel-setting/model_substitutions/probe',
    payload,
    channelActionConfig()
  )
  return requireServerSuccess(res.data).data
}

export async function getChannelModelPricing(
  id: number
): Promise<ChannelModelPricingListResponse> {
  const res = await api.get<ChannelModelPricingListResponse>(
    `/api/channel-setting/${id}/model_pricing`
  )
  return res.data
}

export async function seedChannelModelPricing(
  id: number,
  overwrite = false
): Promise<{
  success: boolean
  message?: string
  data?: { channel_id: number; seeded: number; skipped: number }
}> {
  const res = await api.post(
    `/api/channel-setting/${id}/model_pricing/seed`,
    { overwrite },
    channelActionConfig()
  )
  return res.data
}

/**
 * Read the upstream billing group bound to a channel (Uter-API / generic
 * upstream). Empty group means the channel was never assigned one.
 */
export async function getChannelUpstreamBillingGroup(id: number): Promise<{
  success: boolean
  message?: string
  data?: { channel_id: number; group: string }
}> {
  const res = await api.get(`/api/channel-setting/${id}/upstream_billing_group`)
  return res.data
}

/** Persist the selected upstream billing group for an existing channel. */
export async function setChannelUpstreamBillingGroup(
  id: number,
  group: string
): Promise<{
  success: boolean
  message?: string
  data?: { channel_id: number; group: string }
}> {
  const res = await api.put(
    `/api/channel-setting/${id}/upstream_billing_group`,
    { group },
    channelActionConfig()
  )
  return res.data
}

export type BillingPriceSnapshot = {
  id: number
  request_id: string
  task_id?: string
  model_name: string
  channel_id: number
  provider?: string
  region?: string
  deployment_id?: string
  pricing_version?: string
  purchase_version?: string
  billing_mode?: string
  billing_expression_hash?: string
  group_ratio?: number
  currency?: string
  fx_rate?: number
  created_at: number
}

export async function getChannelBillingSnapshots(
  channelId: number,
  limit = 20
): Promise<BillingPriceSnapshot[]> {
  const res = await api.get<{
    success: boolean
    data?: { items?: BillingPriceSnapshot[] }
  }>(`/api/channel-setting/${channelId}/billing_snapshots`, {
    params: { limit },
  })
  return requireServerSuccess(res.data).data?.items ?? []
}

export async function setChannelModelPricing(
  id: number,
  modelName: string,
  pricing: ChannelInternalPricingView,
  identity?: {
    provider?: string
    region?: string
    deploymentId?: string
    conditionKey?: string
    upstreamGroup?: string
  },
  purchase?: {
    pricing: ChannelInternalPricingView
    verified: boolean
    note?: string
  },
  clearPurchase?: boolean
): Promise<ChannelModelPricingUpdateResponse> {
  const res = await api.put<ChannelModelPricingUpdateResponse>(
    `/api/channel-setting/${id}/model_pricing`,
    {
      model_name: modelName,
      provider: identity?.provider ?? '',
      region: identity?.region ?? '',
      deployment_id: identity?.deploymentId ?? '',
      condition_key: identity?.conditionKey,
      upstream_group: identity?.upstreamGroup,
      pricing,
      purchase,
      purchase_clear: clearPurchase || undefined,
    },
    channelActionConfig()
  )
  return res.data
}

/**
 * Copy/clone a channel
 */
export async function copyChannel(
  id: number,
  params: CopyChannelParams = {}
): Promise<CopyChannelResponse> {
  const res = await api.post(
    `/api/channel-setting/copy/${id}`,
    null,
    channelActionConfig({ params })
  )
  return res.data
}

/**
 * Fix channel abilities
 */
export async function fixChannelAbilities(): Promise<{
  success: boolean
  message?: string
  data?: { success: number; fails: number }
}> {
  const res = await api.post(
    '/api/channel-setting/fix',
    undefined,
    channelActionConfig()
  )
  return res.data
}

/**
 * Delete all disabled channels
 */
export async function deleteDisabledChannels(): Promise<{
  success: boolean
  message?: string
  data?: number
}> {
  const res = await api.delete(
    '/api/channel-setting/disabled',
    channelActionConfig()
  )
  return res.data
}

/**
 * Get channel key (requires 2FA verification)
 */
export async function getChannelKey(
  id: number,
  proofToken: string,
  signal?: AbortSignal
): Promise<{ success: boolean; message?: string; data?: { key: string } }> {
  const res = await api.post(
    `/api/channel-setting/${id}/key`,
    undefined,
    channelActionConfig({
      headers: { 'X-Security-Proof': proofToken },
      signal,
    })
  )
  return res.data
}

// ============================================================================
// Codex Channel Operations
// ============================================================================

export async function refreshCodexCredential(
  channelId: number
): Promise<CodexCredentialRefreshResponse> {
  const res = await api.post(
    `/api/channel-setting/${channelId}/codex/refresh`,
    {},
    channelActionConfig()
  )
  return res.data
}

export async function getCodexUsage(
  channelId: number
): Promise<CodexUsageResponse> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/codex/usage`,
    channelActionConfig({ disableDuplicate: true })
  )
  return res.data
}

export async function getCodexResetCredits(
  channelId: number
): Promise<CodexResetCreditsResponse> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/codex/usage/reset-credits`,
    channelActionConfig({ disableDuplicate: true })
  )
  return res.data
}

export async function resetCodexUsage(
  channelId: number
): Promise<CodexUsageResetResponse> {
  const res = await api.post(
    `/api/channel-setting/${channelId}/codex/usage/reset`,
    {},
    channelActionConfig({ disableDuplicate: true })
  )
  return res.data
}

// ============================================================================
// Multi-Key Management
// ============================================================================

/**
 * Manage multi-key channel operations
 */
export async function manageMultiKeys(
  params: MultiKeyManageParams
): Promise<MultiKeyStatusResponse | { success: boolean; message?: string }> {
  const res = await api.post(
    '/api/channel-setting/multi_key/manage',
    params,
    channelActionConfig()
  )
  return res.data
}

/**
 * Get key status for multi-key channel
 */
export async function getMultiKeyStatus(
  channelId: number,
  page = 1,
  pageSize = 50,
  status?: number
): Promise<MultiKeyStatusResponse> {
  return manageMultiKeys({
    channel_id: channelId,
    action: 'get_key_status',
    page,
    page_size: pageSize,
    status,
  }) as Promise<MultiKeyStatusResponse>
}

/**
 * Enable a specific key in multi-key channel
 */
export async function enableMultiKey(
  channelId: number,
  keyIndex: number
): Promise<{ success: boolean; message?: string }> {
  return manageMultiKeys({
    channel_id: channelId,
    action: 'enable_key',
    key_index: keyIndex,
  }) as Promise<{ success: boolean; message?: string }>
}

/**
 * Disable a specific key in multi-key channel
 */
export async function disableMultiKey(
  channelId: number,
  keyIndex: number
): Promise<{ success: boolean; message?: string }> {
  return manageMultiKeys({
    channel_id: channelId,
    action: 'disable_key',
    key_index: keyIndex,
  }) as Promise<{ success: boolean; message?: string }>
}

/**
 * Delete a specific key in multi-key channel
 */
export async function deleteMultiKey(
  channelId: number,
  keyIndex: number
): Promise<{ success: boolean; message?: string }> {
  return manageMultiKeys({
    channel_id: channelId,
    action: 'delete_key',
    key_index: keyIndex,
  }) as Promise<{ success: boolean; message?: string }>
}

/**
 * Enable all keys in multi-key channel
 */
export async function enableAllMultiKeys(
  channelId: number
): Promise<{ success: boolean; message?: string }> {
  return manageMultiKeys({
    channel_id: channelId,
    action: 'enable_all_keys',
  }) as Promise<{ success: boolean; message?: string }>
}

/**
 * Disable all keys in multi-key channel
 */
export async function disableAllMultiKeys(
  channelId: number
): Promise<{ success: boolean; message?: string }> {
  return manageMultiKeys({
    channel_id: channelId,
    action: 'disable_all_keys',
  }) as Promise<{ success: boolean; message?: string }>
}

/**
 * Delete all disabled keys in multi-key channel
 */
export async function deleteDisabledMultiKeys(
  channelId: number
): Promise<{ success: boolean; message?: string; data?: number }> {
  return manageMultiKeys({
    channel_id: channelId,
    action: 'delete_disabled_keys',
  }) as Promise<{ success: boolean; message?: string; data?: number }>
}

// ============================================================================
// Tag Operations
// ============================================================================

/**
 * Enable all channels with a specific tag
 */
export async function enableTagChannels(
  tag: string
): Promise<{ success: boolean; message?: string }> {
  const res = await api.post(
    '/api/channel-setting/tag/enabled',
    { tag },
    channelActionConfig()
  )
  return res.data
}

/**
 * Disable all channels with a specific tag
 */
export async function disableTagChannels(
  tag: string
): Promise<{ success: boolean; message?: string }> {
  const res = await api.post(
    '/api/channel-setting/tag/disabled',
    { tag },
    channelActionConfig()
  )
  return res.data
}

/**
 * Edit all channels with a specific tag
 */
export async function editTagChannels(
  params: TagOperationParams
): Promise<{ success: boolean; message?: string }> {
  const res = await api.put(
    '/api/channel-setting/tag',
    params,
    channelActionConfig()
  )
  return res.data
}

/**
 * Get models for a specific tag
 */
export async function getTagModels(
  tag: string
): Promise<{ success: boolean; message?: string; data?: string }> {
  const res = await api.get('/api/channel-setting/tag/models', {
    params: { tag },
  })
  return res.data
}

// ============================================================================
// Utility Functions
// ============================================================================

/**
 * Fetch models from the current unsaved channel form configuration.
 */
export async function fetchModels(data: {
  base_url: string
  type: number
  /** 渠道展示名，服务端据此过滤模型族（如「优特-Claude」只返回 claude-*）。 */
  name?: string
  /** 托管渠道创建态选中的上游计费分组 key，必须与创建接口使用同一分组。 */
  upstream_group?: string
  key?: string
  channel_id?: number
  advanced_custom?: string
  header_override?: string
  proxy?: string
}): Promise<FetchModelsResponse> {
  const res = await api.post(
    '/api/channel-setting/fetch_models',
    data,
    channelActionConfig()
  )
  return withNewestModelsFirst(res.data)
}

/**
 * Delete an Ollama model from a channel
 */
export async function deleteOllamaModel(params: {
  channel_id: number
  model_name: string
}): Promise<{ success: boolean; message?: string }> {
  const res = await api.delete(
    '/api/channel-setting/ollama/delete',
    channelActionConfig({ data: params })
  )
  return res.data
}

/**
 * Test all enabled channels
 */
export async function testAllChannels(): Promise<{
  success: boolean
  message?: string
}> {
  const res = await api.get('/api/channel-setting/test', channelActionConfig())
  return res.data
}

/**
 * Update balance for all enabled channels
 */
export async function updateAllChannelsBalance(): Promise<{
  success: boolean
  message?: string
}> {
  const res = await api.get(
    '/api/channel-setting/update_balance',
    channelActionConfig()
  )
  return res.data
}

/**
 * Get all available models
 */
export async function getAllModels(): Promise<{
  success: boolean
  message?: string
  data?: Array<{ id: string; [key: string]: unknown }>
}> {
  const res = await api.get('/api/channel-setting/models')
  return res.data
}

/**
 * Get all enabled models
 */
export async function getEnabledModels(): Promise<{
  success: boolean
  message?: string
  data?: string[]
}> {
  const res = await api.get('/api/channel-setting/models_enabled')
  return res.data
}

// ============================================================================
// Ollama Utilities
// ============================================================================

// ============================================================================
// Group Management
// ============================================================================

/**
 * Get all available groups (re-exported from users API for convenience)
 */
export const getGroups = getUserGroups

// ============================================================================
// Prefill Groups (Model Groups)
// ============================================================================

/**
 * Get prefill groups for quick model selection
 */
export async function getPrefillGroups(
  type: 'model' | 'group' = 'model'
): Promise<{
  success: boolean
  message?: string
  data?: Array<{ id: number; name: string; items: string | string[] }>
}> {
  const res = await api.get('/api/prefill_group', { params: { type } })
  return res.data
}

// ============================================================================
// Task Plugin Channel Credentials
// ============================================================================

export type PluginCredentialView = {
  index: number
  label: string
  account_id: string
  expires_at: number
  needs_login: boolean
}

export type PluginLoginField = {
  name: string
  label: Record<string, string>
  type: string
  required: boolean
  placeholder?: Record<string, string>
  description?: Record<string, string>
}

export type PluginLoginStep = {
  type: string
  url?: string
  hint?: Record<string, string>
  user_code?: string
  verification_uri?: string
  verification_uri_complete?: string
  interval?: number
  expires_at?: number
  fields?: PluginLoginField[]
  credential?: PluginCredentialView
}

export type PluginLoginResponse = {
  success: boolean
  message?: string
  data?: {
    flow?: string
    step?: PluginLoginStep
    channel_id?: number
  }
}

export async function getPluginCredentials(
  channelId: number
): Promise<PluginCredentialView[]> {
  const res = await api.get<{
    success: boolean
    data: { items: PluginCredentialView[] }
  }>(
    `/api/channel-setting/${channelId}/plugin_credentials`,
    channelActionConfig()
  )
  return requireServerSuccess(res.data).data.items
}

export async function startPluginLogin(
  channelId: number,
  body: { key_index?: number; add?: boolean }
): Promise<PluginLoginResponse> {
  const res = await api.post<PluginLoginResponse>(
    `/api/channel-setting/${channelId}/plugin_login`,
    body,
    channelActionConfig()
  )
  return requireServerSuccess(res.data)
}

export async function continuePluginLogin(
  channelId: number,
  body: {
    flow: string
    input: {
      callback_url?: string
      fields?: Record<string, string>
      poll?: boolean
    }
  }
): Promise<PluginLoginResponse> {
  const res = await api.post<PluginLoginResponse>(
    `/api/channel-setting/${channelId}/plugin_login/continue`,
    body,
    channelActionConfig()
  )
  return requireServerSuccess(res.data)
}

export type BailianSyncStatus = {
  channel_id: number
  started_at?: string
  finished_at?: string
  state?: string
  failure_step?: string
  failure_reason?: string
  actual_models?: number
  catalog_models?: number
  matched_models?: number
  reference_prices?: number
  pricing_records?: number
  metadata_created?: number
  metadata_updated?: number
  unmatched_models?: string[]
  steps?: Record<
    string,
    { status: string; message?: string; finished_at?: string }
  >
}

export type BailianScheduledStatus = {
  started_at?: string
  finished_at?: string
  success: boolean
  state?: string
  failed_step?: string
  models: number
  channels: number
  written: number
  scheduled: number
  reviews: number
  due_channels: number
  changes: number
  errors?: string[]
}

export type BailianSyncStatusResponse = {
  synced?: boolean
  post_create?: BailianSyncStatus
  scheduled?: BailianScheduledStatus
  channel_id?: number
}

export type BailianRegionSpec = {
  region: string
  host: string
  workspace_scoped: boolean
  dashscope_host?: string
}

export async function getBailianRegions(): Promise<BailianRegionSpec[]> {
  const res = await api.get('/api/ratio_sync/bailian/regions')
  return requireServerSuccess(res.data).data?.regions ?? []
}

export async function getBailianSyncStatus(
  channelId?: number | null
): Promise<BailianSyncStatusResponse> {
  const params =
    channelId != null && channelId > 0 ? { channel_id: channelId } : undefined
  const res = await api.get('/api/ratio_sync/bailian/status', { params })
  return res.data?.data ?? { synced: false }
}

export async function refreshBailianCatalog(channelId: number) {
  const res = await api.post('/api/ratio_sync/bailian/catalog/refresh', {
    channel_id: channelId,
  })
  // A HTTP 200 with success=false is a failed sync. Returning res.data raw
  // used to let the caller show "Synced" after a rejected catalog pull.
  return requireServerSuccess(res.data).data
}

export async function applyBailianCatalog(channelId: number) {
  const res = await api.post('/api/ratio_sync/bailian/catalog/apply', {
    channel_id: channelId,
  })
  // A failed price write is reported with success:false even though metadata
  // was applied. Callers must surface that instead of showing "Synced".
  return requireServerSuccess(res.data).data
}

export type UterRouteUpstreamSummary = {
  provider_id: string
  fetched_at: string
  pricing_version?: string
  source_endpoint: string
  price_basis: string
  models: number
  groups: number
  group_overrides: number
  auto_groups: number
  official_prices: string
  discounted_prices: string
  channel_id?: number
  channel_pricing_written?: number
  changes?: number
}

export type UterRouteUpstreamSnapshot =
  | { synced: false }
  | {
      synced: true
      summary: UterRouteUpstreamSummary
      models: Array<Record<string, unknown>>
      discount_group?: string
      discount_groups?: string[]
    }

export type UterRouteSyncResult = UterRouteUpstreamSummary & {
  discount_group?: string
  discount_groups?: string[]
}

export type UterRouteEndpoint = { base_url: string; host: string }

export async function getUterRouteEndpoint(): Promise<UterRouteEndpoint> {
  const res = await api.get('/api/upstream/uterroute/endpoint')
  return requireServerSuccess(res.data).data as UterRouteEndpoint
}

export async function getUterRouteUpstreamSnapshot(
  channelId?: number
): Promise<UterRouteUpstreamSnapshot> {
  const res = await api.get('/api/upstream/uterroute/snapshot', {
    params: channelId ? { channel_id: channelId } : undefined,
  })
  return requireServerSuccess(res.data).data ?? { synced: false }
}

export async function syncUterRouteUpstream(
  channelId: number,
  baseUrl?: string,
  discountGroup?: string
): Promise<UterRouteSyncResult> {
  const res = await api.post<{
    success: boolean
    data: UterRouteSyncResult
  }>('/api/upstream/uterroute/sync', {
    channel_id: channelId,
    base_url: baseUrl,
    discount_group: discountGroup,
  })
  return requireServerSuccess(res.data).data
}

export type ChannelBatchPricingTier = {
  range_name: string
  time_band?: string
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  unit: string
  /** 命中的档位规则选择器：base / global / range=... time_band=... */
  matched_rule_selector?: string
  rule_mode?: string
  rule_value?: number
  dimension_values?: Record<string, number>
}

export type ChannelBatchPricingItem = {
  model_name: string
  provider?: string
  region?: string
  deployment_id?: string
  condition_key?: string
  upstream_group?: string
  mode: 'per_1m_token' | 'per_call' | 'per_second' | 'per_minute' | string
  input_per_million_usd?: number
  output_per_million_usd?: number
  cache_per_million_usd?: number
  create_cache_per_million_usd?: number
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
  billing_expr?: string
  version?: string
  purchase_usd?: number
  previous_usd?: number
  change_percent?: number
  margin_usd?: number
  margin_rate?: number
  dimension_margins?: {
    dimension: string
    purchase_usd?: number
    sale_usd?: number
    margin_usd?: number
    margin_rate?: number
    issue?: string
  }[]
  margin_verified?: boolean
  protection_state?: string
  tiers?: ChannelBatchPricingTier[]
}

export type ChannelBatchPricingResult = {
  basis: ChannelBatchPricingBasis
  mode: string
  value: number
  dry_run: boolean
  updated: number
  items: ChannelBatchPricingItem[]
  skipped: Array<{ model_name: string; reason: string }>
  conflicts?: string[]
  dimensions?: string[]
  blocked?: number
  protection?: string
  /** 本次结果对应的规则指纹；正式执行时通过 expected_rule_hash 回传。 */
  rule_hash?: string
}

/**
 * 批量档位规则：前端解析函数与批量请求共用同一类型，避免字段不同步。
 * 结构校验在前端完成，模式/倍率范围/discount_plus 限制及真实档位冲突以
 * Go 后端为权威。
 */
export type BatchTierRuleConfig = {
  range_name?: string
  time_band?: string
  mode: string
  value: number
  /** §6.4 逐维度倍率：未声明的维度沿用 value。 */
  dimension_values?: Record<string, number>
}

export async function batchChannelModelPricing(
  channelId: number,
  body: {
    models?: string[]
    model_prefixes?: string[]
    model_categories?: string[]
    providers?: string[]
    regions?: string[]
    deployments?: string[]
    pricing_sources?: string[]
    modes?: string[]
    tier_rules?: BatchTierRuleConfig[]
    basis: ChannelBatchPricingBasis
    /** §6.2 显式基准声明；后端对缺失值走 legacy basis 映射。 */
    base_price_kind?: SalePriceBaseKind
    /** §6.4 逐维度倍率：未声明的维度沿用 value。 */
    dimension_values?: Record<string, number>
    mode: string
    value: number
    dry_run: boolean
    overwrite_manual?: boolean
    /** 预览返回的规则指纹；正式执行必须原样回传，否则后端拒绝写入。 */
    expected_rule_hash?: string
    versions?: Record<string, string>
    dimensions?: string[]
    min_margin_rate?: number
    protection_mode?: 'strict' | 'partial' | 'approval'
    approval_note?: string
  }
): Promise<ChannelBatchPricingResult> {
  const res = await api.post(
    `/api/channel-setting/${channelId}/model_pricing/batch`,
    body
  )
  return requireServerSuccess(res.data).data as ChannelBatchPricingResult
}

/** Operator's manual batch-pricing rule, persisted on the channel so the
 * pricing step can restore every control when the edit drawer is reopened. */
/** 批量定价基准：①官网官方价 / ②优特官方价 / ③渠道原价 / ④渠道销售价 / 优特销售价。 */
export type ChannelBatchPricingBasis =
  | 'official'
  | 'uter_official'
  | 'channel'
  | 'channel_original'
  | 'current'

export type SalePriceBaseKind =
  | 'OFFICIAL_PRICE'
  | 'UTER_OFFICIAL_PRICE'
  | 'UPSTREAM_QUOTE'
  | 'CHANNEL_ORIGINAL_PRICE'
  | 'PURCHASE_COST'
  | 'MANUAL_BASE_PRICE'
  | 'UNSPECIFIED'

export type ChannelBatchPricingConfig = {
  basis: ChannelBatchPricingBasis
  /**
   * 方案 §6.2：销售价规则必须显式声明基准价格类型。
   * 后端对缺失值走 legacy basis 映射，但新保存的规则必须携带该字段，
   * 使「基准价缺失时不切换」的 fail-closed 校验真正生效。
   */
  base_price_kind: SalePriceBaseKind
  mode: string
  value: string
  scope: 'all' | 'prefix' | 'category' | 'models'
  prefixes: string
  category: string
  selected_models: string[]
  filter_providers: string
  filter_regions: string
  filter_deployments: string
  filter_sources: string
  filter_modes: string
  dimensions: string[]
  /** §6.4 逐维度倍率：未声明的维度沿用 value。 */
  dimension_values: Record<string, number>
  /** §4.3 四层倍率声明；缺省表示历史配置，后端按 1 处理。 */
  upstream_group_ratio?: number
  user_group_ratio?: number
  account_discount_ratio?: number
  uter_sale_multiplier?: number
  tier_rules_text: string
  overwrite_manual: boolean
  min_margin_percent: string
  protection_mode: 'strict' | 'partial' | 'approval'
  approval_note: string
}

export async function getChannelBatchPricingConfig(
  channelId: number
): Promise<ChannelBatchPricingConfig | null> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/model_pricing/batch_config`,
    channelActionConfig()
  )
  return (requireServerSuccess(res.data).data?.config ??
    null) as ChannelBatchPricingConfig | null
}

export async function saveChannelBatchPricingConfig(
  channelId: number,
  config: ChannelBatchPricingConfig
): Promise<void> {
  const res = await api.put(
    `/api/channel-setting/${channelId}/model_pricing/batch_config`,
    config,
    channelActionConfig()
  )
  requireServerSuccess(res.data)
}

export type ChannelPricingSchedule = {
  enabled: boolean
  basis: ChannelBatchPricingBasis
  mode: string
  value: number
  apply_on_sync: boolean
  interval_minutes: number
  review_mode: 'auto' | 'manual'
  threshold_percent: number
  model_sync_interval_minutes: number
  official_sync_interval_minutes: number
  channel_sync_interval_minutes: number
  /** Per-channel detection cadence in minutes; 0 inherits the global task interval. */
  detection_interval_minutes: number
  /**
   * manual: never add models outside the selection but remove upstream-missing
   * selections; upstream: mirror additions and removals; review: stage only.
   */
  model_list_mode: 'manual' | 'upstream' | 'review'
}

export type ChannelPricingSyncSummary = {
  channel_id: number
  last_sync_at: number
  pricing_version?: string
  model_added: string[]
  model_removed: string[]
  price_changes: {
    model_name: string
    old_input_usd?: number
    new_input_usd?: number
    old_output_usd?: number
    new_output_usd?: number
    changed_at: number
    source?: string
  }[]
}

export async function getChannelPricingSyncSummary(
  channelId: number
): Promise<ChannelPricingSyncSummary> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/model_pricing/sync-summary`
  )
  return requireServerSuccess(res.data).data
}

export interface PriceUpdateOverview {
  last_run_at: number
  pending_runs: number
  running_runs: number
  awaiting_approval: number
  failed_runs: number
  blocked_runs: number
  invalidated_runs: number
  completed_runs: number
  status_counts: Record<string, number>
  cache_invalidation_pending: number
  generated_at: number
}

export interface PriceUpdateRun {
  run_id: string
  channel_id: number
  task_id: string
  status: string
  triggered_by: string
  trigger_reason: string
  config_hash: string
  failed_stage: string
  error_code: string
  error_message: string
  attempt_count: number
  created_at: number
  updated_at: number
}

export async function getPriceUpdateOverview(): Promise<PriceUpdateOverview> {
  const res = await api.get('/api/channel-setting/price_update/overview')
  return requireServerSuccess(res.data).data
}

export async function getChannelPriceUpdateRuns(
  channelId: number
): Promise<{ channel_id: number; items: PriceUpdateRun[] }> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/model_pricing/runs`
  )
  return requireServerSuccess(res.data).data
}

export interface PriceUpdateSnapshotView {
  run_id: string
  channel_id: number
  model_scope_version: string
  channel_account_version: string
  official_price_policy_version: string
  channel_price_policy_version: string
  pricing_rule_version: string
  exchange_rate_version: string
  model_selection_mode: string
  billing_dimensions_version: string
  started_at: number
  config_hash: string
}

export interface PriceUpdateChange {
  run_id?: string
  model_id: string
  dimension: string
  condition_key?: string
  old_value?: string
  new_value?: string
  change_type: string
  change_ratio?: string
  requires_approval?: boolean
}

export interface PriceUpdateEvidenceView {
  model_id: string
  dimension_key: string
  official_evidence_id?: string
  official_dimension?: string
  official_tier_key?: string
  official_source_type?: string
  official_source_url?: string
  official_raw_hash?: string
  official_fetched_at?: number
  official_status?: string
  has_official_evidence: boolean
  purchase_evidence_id?: string
  purchase_evidence_hash?: string
  purchase_status?: string
  purchase_source?: string
  purchase_verified_at?: number
  has_purchase_evidence: boolean
  official_verification_status?: string
}

export interface PriceUpdateCalculationView {
  model_id: string
  dimension_key: string
  currency?: string
  unit?: string
  official_input_usd?: string
  official_output_usd?: string
  channel_input_usd?: string
  channel_output_usd?: string
  sale_input_usd?: string
  sale_output_usd?: string
  purchase_input_usd?: string
  purchase_output_usd?: string
  rule_version?: string
  pricing_version?: string
  sale_source?: string
}

export interface PriceUpdateRunDetail {
  run: PriceUpdateRun
  snapshot?: PriceUpdateSnapshotView
  changes: PriceUpdateChange[]
  evidence: PriceUpdateEvidenceView[]
  calculation: PriceUpdateCalculationView[]
  impacted_models: string[]
  risks: string[]
}

export async function getPriceUpdateRunDetail(
  runId: string
): Promise<PriceUpdateRunDetail> {
  const res = await api.get(
    `/api/channel-setting/price_update/runs/${encodeURIComponent(runId)}`
  )
  return requireServerSuccess(res.data).data
}

export async function getChannelPricingSchedule(channelId: number): Promise<{
  channel_id: number
  enabled: boolean
  schedule: ChannelPricingSchedule
}> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/model_pricing/schedule`
  )
  return requireServerSuccess(res.data).data
}

export async function setChannelPricingSchedule(
  channelId: number,
  schedule: ChannelPricingSchedule
) {
  const res = await api.put(
    `/api/channel-setting/${channelId}/model_pricing/schedule`,
    schedule
  )
  return requireServerSuccess(res.data).data
}

export async function runChannelPricingUpdateNow(channelId: number) {
  const res = await api.post(
    `/api/channel-setting/${channelId}/model_pricing/schedule/run`
  )
  return requireServerSuccess(res.data).data as {
    channel_id: number
    provider: string
    written?: number
    repriced?: number
    reviews?: number
    changes?: number
  }
}

export type ChannelPricePreviewRule = {
  basis: string
  base_price_kind?: string
  mode: string
  value: number
  dimensions?: string[]
  dimension_values?: Record<string, number>
}

export type ChannelPricePreviewInput = {
  type: number
  base_url?: string
  key?: string
  group?: string
  discount_group?: string
  models?: string[]
  model_mapping?: string
  /** 当前向导定价规则；后端只读套用后返回可展示的优特售价，不写库。 */
  pricing_rule?: ChannelPricePreviewRule
}

/**
 * Read-only official/channel price preview for an unsaved channel. The create
 * wizard needs real prices before it can configure pricing, and it must not
 * persist a draft row just to read them. Nothing is written server-side.
 */
export async function previewChannelPrices(
  input: ChannelPricePreviewInput
): Promise<ChannelModelPricingRecord[]> {
  const res = await api.post('/api/channel-setting/price-preview', input)
  return requireServerSuccess(res.data).data?.items ?? []
}

/**
 * Read-only official/channel price preview for a saved channel being edited.
 * The browser only holds a masked key, so the server resolves the saved
 * credentials itself. Nothing is written: no pricing row, no version, and the
 * edit form's uncommitted state is never touched.
 */
export async function previewSavedChannelPrices(
  channelId: number,
  models: string[]
): Promise<ChannelModelPricingRecord[]> {
  const res = await api.post(
    `/api/channel-setting/${channelId}/price-preview`,
    {
      models,
    }
  )
  return requireServerSuccess(res.data).data?.items ?? []
}

export async function createChannelDraft(payload: {
  name?: string
  type: number
  base_url?: string
  key?: string
  models?: string
  group?: string
  mode?: 'single' | 'batch' | 'multi_to_single'
  multi_key_mode?: 'random' | 'polling'
  idempotency_key?: string
}): Promise<{ success: boolean; message?: string; data?: { id: number } }> {
  const res = await api.post(
    '/api/channel-setting/draft',
    payload,
    channelActionConfig()
  )
  return res.data
}

export async function publishChannelDraft(
  channelId: number
): Promise<{ success: boolean; message?: string; data?: { id: number } }> {
  const res = await api.post(
    `/api/channel-setting/draft/${channelId}/publish`,
    {},
    channelActionConfig()
  )
  return res.data
}

export type ChannelPricingHistoryEntry = {
  id?: number
  channel_id: number
  model_name: string
  source: string
  old_pricing?: {
    mode: string
    input_per_million_usd?: number
    output_per_million_usd?: number
    per_call_usd?: number
  }
  new_pricing?: {
    mode: string
    input_per_million_usd?: number
    output_per_million_usd?: number
    per_call_usd?: number
  }
  changed_at: string
}

export async function getChannelPricingHistory(
  channelId: number
): Promise<{ channel_id: number; items: ChannelPricingHistoryEntry[] }> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/model_pricing/history`
  )
  return requireServerSuccess(res.data).data
}

export type ChannelPricingReview = {
  channel_id: number
  model_name: string
  field: string
  old: number
  new: number
  percent: number
  status?: string
  reviewer?: string
  note?: string
  decided_at?: number
  created_at: string
}

export async function getChannelPricingReviews(
  channelId: number
): Promise<{ channel_id: number; items: ChannelPricingReview[] }> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/model_pricing/reviews`
  )
  return requireServerSuccess(res.data).data
}

export async function approveChannelPricingReviews(channelId: number) {
  const res = await api.post(
    `/api/channel-setting/${channelId}/model_pricing/reviews/approve`,
    {},
    channelActionConfig()
  )
  return requireServerSuccess(res.data).data
}

export async function rejectChannelPricingReviews(channelId: number) {
  const res = await api.post(
    `/api/channel-setting/${channelId}/model_pricing/reviews/reject`,
    {},
    channelActionConfig()
  )
  return requireServerSuccess(res.data).data
}

export async function rollbackChannelPricingHistory(
  channelId: number,
  historyId: number
) {
  const res = await api.post(
    `/api/channel-setting/${channelId}/model_pricing/history/${historyId}/rollback`,
    {},
    channelActionConfig()
  )
  return requireServerSuccess(res.data).data
}

export type ChannelPricingAuditModel = {
  model_name: string
  legacy_status?: string
  channel_status?: string
  billing_source: string
  billable: boolean
  conflict: boolean
}

export type ChannelPricingAuditConflict = {
  model_name: string
  legacy_status: string
  channel_status: string
  billing_source: string
  reason: string
}

export type ChannelPricingAudit = {
  channel_id: number
  channel_name: string
  authority: string
  models: ChannelPricingAuditModel[]
  conflicts: ChannelPricingAuditConflict[]
  warnings?: string[]
}

export async function getChannelPricingAudit(
  channelId: number
): Promise<ChannelPricingAudit> {
  const res = await api.get(`/api/channel-setting/${channelId}/pricing_audit`)
  return requireServerSuccess(res.data).data as ChannelPricingAudit
}

export type UpstreamCapabilityStatus =
  | 'SUPPORTED'
  | 'PARTIAL'
  | 'UNSUPPORTED'
  | 'MANUAL_ONLY'
  | 'NEEDS_CONFIGURATION'

export type UpstreamProviderCapability = {
  status: UpstreamCapabilityStatus
  detail?: string
}

export type UpstreamProviderCapabilities = {
  model_discovery: UpstreamProviderCapability
  model_metadata: UpstreamProviderCapability
  official_pricing: UpstreamProviderCapability
  channel_pricing: UpstreamProviderCapability
  discount_information: UpstreamProviderCapability
  region_pricing: UpstreamProviderCapability
  tiered_pricing: UpstreamProviderCapability
  media_pricing: UpstreamProviderCapability
  scheduled_sync: UpstreamProviderCapability
  token_pricing: UpstreamProviderCapability
  image_pricing: UpstreamProviderCapability
  video_pricing: UpstreamProviderCapability
  audio_pricing: UpstreamProviderCapability
  per_call_pricing: UpstreamProviderCapability
  per_second_pricing: UpstreamProviderCapability
  per_minute_pricing: UpstreamProviderCapability
  deployment_pricing: UpstreamProviderCapability
}

export type ChannelSyncCapabilities = {
  channel_id: number
  base_url: string
  provider: {
    id: string
    name: string
    auth_type: string
    capabilities: UpstreamProviderCapabilities
    source_documentation?: string
    sync_frequency?: string
    last_verified_at?: number
  }
}

export async function getChannelSyncCapabilities(
  channelId: number
): Promise<ChannelSyncCapabilities> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/sync_capabilities`
  )
  return requireServerSuccess(res.data).data as ChannelSyncCapabilities
}

export type ChannelSyncDiagnosticCheck = {
  status: string
  code?: string
  source?: string
  count: number
  message?: string
  error?: string
  fetched_at?: number
  duration_ms?: number
  details?: Record<string, unknown>
}

export type ChannelSyncDiagnostics = {
  channel_id: number
  channel_name: string
  checked_at: number
  models: ChannelSyncDiagnosticCheck
  official_pricing: ChannelSyncDiagnosticCheck
  official_resolution?: ChannelSyncDiagnosticCheck
  channel_pricing: ChannelSyncDiagnosticCheck
  warnings?: string[]
  warning_codes?: string[]
}

export async function runChannelSyncDiagnostics(
  channelId: number
): Promise<ChannelSyncDiagnostics> {
  const res = await api.post(
    `/api/channel-setting/${channelId}/sync_diagnostics`,
    {},
    channelActionConfig()
  )
  return requireServerSuccess(res.data).data as ChannelSyncDiagnostics
}

export type ChannelUpstreamPriceSync = {
  channel_id: number
  written: number
  models: string[]
  models_added: number
}

// Secondary console-login discovery. Result is a READ-ONLY cross-check source;
// the primary API Key + base_url path remains the source of truth, and is used
// unchanged when status is not "success".
export type UpstreamConsolePrice = {
  model: string
  input_price?: number
  output_price?: number
  currency?: string
  raw?: unknown
}

export type UpstreamConsoleCatalog = {
  status: 'success' | 'not_configured' | 'login_failed' | 'unsupported'
  login_succeeded: boolean
  fallback_primary: boolean
  models: string[]
  prices: UpstreamConsolePrice[]
  warnings?: string[]
}

export async function fetchChannelUpstreamConsoleCatalog(
  channelId: number
): Promise<UpstreamConsoleCatalog> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/upstream_console/catalog`,
    channelActionConfig()
  )
  return requireServerSuccess(res.data).data as UpstreamConsoleCatalog
}

/**
 * Persist console-login credentials on an existing channel row so the create
 * wizard's later steps (cross-check, upstream discovery) can log in before the
 * whole channel is saved. The password is encrypted server-side; a blank
 * password keeps the stored one. Only the console block of settings changes.
 */
export async function saveChannelUpstreamConsoleCredentials(
  channelId: number,
  credentials: { login_url: string; username: string; password?: string }
): Promise<{ id: number; configured: boolean }> {
  const res = await api.post(
    `/api/channel-setting/${channelId}/upstream_console/credentials`,
    credentials,
    channelActionConfig()
  )
  return (requireServerSuccess(res.data).data ?? {}) as {
    id: number
    configured: boolean
  }
}

export async function syncChannelUpstreamPrices(
  channelId: number
): Promise<ChannelUpstreamPriceSync> {
  const res = await api.post(
    `/api/channel-setting/${channelId}/upstream/prices/sync`,
    {},
    channelActionConfig()
  )
  return requireServerSuccess(res.data).data as ChannelUpstreamPriceSync
}

export type UpstreamParityDimension = {
  name: string
  official_usd?: string
  expected_channel_usd?: string
  channel_usd?: string
  purchase_usd?: string
  expected_sale_usd?: string
  sale_usd?: string
  mismatch?: boolean
  reason?: string
}

export type UpstreamParityModel = {
  model_name: string
  provider?: string
  region?: string
  deployment_id?: string
  status: string
  lifecycle_status?: string
  pricing_status: string
  pricing_source?: string
  price_kind?: string
  currency?: string
  unit?: string
  discount_group?: string
  discount_ratio?: number
  fetched_at?: number
  has_official: boolean
  has_official_estimate?: boolean
  has_channel_price: boolean
  has_internal_price: boolean
  has_purchase_cost?: boolean
  purchase_verified?: boolean
  expression_status?: string
  expression_hash?: string
  stale: boolean
  dimensions?: UpstreamParityDimension[]
  reasons?: string[]
}

export type UpstreamParityReport = {
  channel_id: number
  channel_name: string
  generated_at: number
  catalog_compared?: boolean
  catalog_error?: string
  upstream_model_count?: number
  purchase_unverified?: number
  summary: Record<string, number>
  models: UpstreamParityModel[]
}

export async function getChannelUpstreamParity(
  channelId: number
): Promise<UpstreamParityReport> {
  const res = await api.get(`/api/channel-setting/${channelId}/upstream_parity`)
  return requireServerSuccess(res.data).data as UpstreamParityReport
}

export type UpstreamReconciliationScenario = {
  name: string
  quota?: number
  before_group?: number
  tier?: string
  executed: boolean
  error?: string
}

export type UpstreamReconciliationModel = {
  model_name: string
  pricing_status: string
  expression_hash?: string
  status: string
  scenarios?: UpstreamReconciliationScenario[]
  error?: string
}

export type UpstreamReconciliationReport = {
  channel_id: number
  generated_at: number
  status: string
  models: UpstreamReconciliationModel[]
  summary: Record<string, number>
  price_change_count: number
  upstream_invoice: string
  blocked_reason?: string
}

export async function getChannelUpstreamReconciliation(
  channelId: number
): Promise<UpstreamReconciliationReport> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/upstream_reconciliation`
  )
  return requireServerSuccess(res.data).data as UpstreamReconciliationReport
}

export type UpstreamInvoiceRow = {
  model_name: string
  input_tokens?: number
  output_tokens?: number
  cache_read_tokens?: number
  cache_creation_tokens?: number
  image_count?: number
  duration_seconds?: number
  upstream_cost_usd: number
  status: string
  uter_cost_usd: number
  difference_usd: number
  difference_pct: number
  reason?: string
}

export type UpstreamInvoice = {
  id: number
  channel_id: number
  provider?: string
  period?: string
  currency?: string
  source?: string
  note?: string
  total_upstream_usd: number
  total_uter_usd: number
  matched: number
  mismatched: number
  unmatched: number
  unsupported: number
  rows: string
  created_at: number
}

export type UpstreamInvoiceImportResult = {
  invoice: UpstreamInvoice
  rows: UpstreamInvoiceRow[]
  summary: Record<string, number>
}

export async function importChannelUpstreamInvoice(
  channelId: number,
  body: {
    period?: string
    currency?: string
    source?: string
    note?: string
    rows: Array<{
      model_name: string
      input_tokens?: number
      output_tokens?: number
      cache_read_tokens?: number
      cache_creation_tokens?: number
      image_count?: number
      duration_seconds?: number
      upstream_cost_usd: number
    }>
  }
): Promise<UpstreamInvoiceImportResult> {
  const res = await api.post(
    `/api/channel-setting/${channelId}/upstream_invoices`,
    body
  )
  return requireServerSuccess(res.data).data as UpstreamInvoiceImportResult
}

export async function getChannelUpstreamInvoices(
  channelId: number,
  limit = 20
): Promise<UpstreamInvoice[]> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/upstream_invoices`,
    {
      params: { limit },
    }
  )
  const data = requireServerSuccess(res.data).data as
    | { items?: UpstreamInvoice[] }
    | undefined
  return data?.items ?? []
}

export type BailianCoverageModel = {
  model_name: string
  in_catalog: boolean
  priced_by_official_page?: boolean
  lifecycle_status?: string
  pricing_status?: string
  has_manual_price: boolean
  action:
    | 'IN_CATALOG'
    | 'OFFICIAL_PRICE_AVAILABLE'
    | 'KEEP_MANUAL'
    | 'REVIEW_REQUIRED'
    | string
}

export type BailianCatalogCoverage = {
  channel_id: number
  catalog_models: number
  channel_models: number
  matched: number
  unmatched: number
  models: BailianCoverageModel[]
}

export async function getBailianCatalogCoverage(
  channelId: number
): Promise<BailianCatalogCoverage> {
  const res = await api.get(
    `/api/channel-setting/${channelId}/bailian/coverage`
  )
  return requireServerSuccess(res.data).data as BailianCatalogCoverage
}
