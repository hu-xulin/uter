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
export const CHANNEL_PRIORITY_GUIDE_KEYS = {
  card: 'channels:priority-drag-guide:card:v1',
  table: 'channels:priority-drag-guide:v1',
} as const
// ============================================================================
// Channel Types (from constant/channel.go)
// All label/name values are i18n keys; use t(value) when displaying.
// ============================================================================

// Standard built-in channel type aliases used by classification guards and
// their tests. Keep numeric values aligned with constant/channel.go.
export const CHANNEL_TYPE_OPENAI = 1
export const CHANNEL_TYPE_ADVANCED_CUSTOM = 58

export const CHANNEL_TYPE_UTER = 60

// Uter-owned branded channels live in a dedicated 1001-1005 block. The legacy
// 64-68 numbers looked identical to channel IDs in the admin Channels page, so
// operators could not tell "type 64" from "channel #64". Built-in channel
// types still stop at 63; keep this block for the five managed wizards only.
export const CHANNEL_TYPE_UTER_API = 1001
export const CHANNEL_TYPE_UTER_ROUTE = 1002
export const CHANNEL_TYPE_UTER_CLAUDE = 1003
export const CHANNEL_TYPE_UTER_GPT = 1004
// Independent Uter-Bailian brand (1005): Alibaba Bailian catalogue kernel with
// its own channel type, credential group and display identity.
export const CHANNEL_TYPE_UTER_BAILIAN = 1005

/**
 * Uter-owned custom channels (1001-1005) that use the dedicated six-step creation
 * wizard: connect channel → fetch models → fetch prices → configure prices →
 * automatic updates → other settings.
 *
 * Every other channel type (including all upstream new-api built-ins) must keep
 * the upstream four-step configuration UI. This set is the single source of
 * truth for that split — do not inline the literal range at call sites.
 */
export const UTER_CUSTOM_WIZARD_CHANNEL_TYPES: ReadonlySet<number> = new Set([
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_BAILIAN,
])

/** Whether a channel type uses the Uter-specific six-step creation wizard. */
export function isUterCustomWizardChannel(type: number | null | undefined) {
  return type != null && UTER_CUSTOM_WIZARD_CHANNEL_TYPES.has(type)
}

/**
 * Uter-owned branded channels whose "fetch prices" preview shows the full
 * six-price grid (vendor official / Uter official / channel original /
 * channel sale / Uter purchase price / channel discount) instead of the legacy
 * four-column table.
 *
 * Uter-Router (1002) writes the same six price identities as Uter-Claude (1003)
 * and Uter-GPT (1004) on the backend (`setBrandedCardOriginalPrice` with the
 * `uterroute` provider identity), so it must render the same grid. Uter-Bailian
 * (1005) publishes the same five display prices from its own help-center catalog.
 * This set is the single source of truth — do not inline the type list at call
 * sites.
 */
export const SIX_PRICE_PREVIEW_CHANNEL_TYPES: ReadonlySet<number> = new Set([
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_BAILIAN,
])

/** Whether a channel's fetch-price preview uses the six-price grid. */
export function usesSixPricePreview(type: number | null | undefined) {
  return type != null && SIX_PRICE_PREVIEW_CHANNEL_TYPES.has(type)
}

/**
 * Legacy name for the dedicated Uter-API relay channel type (1001).
 * @alias CHANNEL_TYPE_UTER_API
 */
export const CHANNEL_TYPE_NEW_API = CHANNEL_TYPE_UTER_API

/**
 * Uter relay protocol channels (60/1001/1002) whose upstream gateway can host task
 * plugins. This is the semantic meaning of the set historically named
 * NEW_API_COMPATIBLE_CHANNEL_TYPES. It is NOT the "New API channel" concept:
 * on the backend IsNewAPICompatibleChannelType matches ONLY type 60, whereas
 * this family also includes the dedicated Uter-API (1001) and Uter-Router (1002)
 * channels. Use this name for task-plugin extension UI/binding so maintainers
 * never mistake it as permission to route these custom channels through the
 * New API catalogue or /api/pricing endpoints.
 */
export const UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES: ReadonlySet<number> =
  new Set([
    CHANNEL_TYPE_UTER,
    CHANNEL_TYPE_UTER_API,
    CHANNEL_TYPE_UTER_ROUTE,
    CHANNEL_TYPE_UTER_CLAUDE,
    CHANNEL_TYPE_UTER_GPT,
  ])

/**
 * @deprecated Use UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES. The old name incorrectly
 * implies Uter-API and Uter-Router are New API channels; they are Uter-owned
 * custom channels with dedicated catalogue and pricing logic. Kept as an alias
 * so any outstanding imports keep working.
 *
 * Expressed as a re-export (rather than `const B = A`) so dead-code analysis
 * recognises it as an intentional alias instead of a duplicate export.
 */
export { UTER_RELAY_TASK_PLUGIN_CHANNEL_TYPES as NEW_API_COMPATIBLE_CHANNEL_TYPES }

export const CHANNEL_TYPE_TASK_PLUGIN = 61

// Channel type constants aligned with the Go backend (constant/channel.go).
// Standard channel numbers adopt new-api's numbering as-is (OLLAMA/SUB2API/
// VLLM/SGLang).
export const CHANNEL_TYPE_OLLAMA = 4
// Legacy Ali (type 17) is a built-in new-api channel: it keeps only the
// upstream Ali adapter contract and no longer uses the Uter-Bailian panel,
// official catalog sync or draft auto-provision.
export const CHANNEL_TYPE_ALI = 17

/** Alibaba Bailian catalogue family: legacy Ali (17) + Uter-Bailian brand (1005). */
export function isBailianFamilyChannelType(type: number): boolean {
  return type === CHANNEL_TYPE_ALI || type === CHANNEL_TYPE_UTER_BAILIAN
}

/**
 * Whether a channel uses the Uter-specific Bailian custom wizard (dedicated
 * panel, official catalog sync, draft auto-provision). Only the Uter-Bailian
 * brand (1005) keeps this Uter customization. Legacy Ali (17) was reverted to the
 * upstream new-api four-step flow, so it is deliberately excluded even though
 * it remains a member of the Bailian catalogue family for billing identity.
 */
export function usesBailianCustomWizard(
  type: number | null | undefined
): boolean {
  return type === CHANNEL_TYPE_UTER_BAILIAN
}
export const CHANNEL_TYPE_SUB2API = 59
export const CHANNEL_TYPE_VLLM = 62
export const CHANNEL_TYPE_SGLANG = 63

export const CHANNEL_TYPES = {
  1001: 'Uter-API',
  1002: 'Uter-Router',
  1003: 'Uter-Claude',
  1004: 'Uter-GPT',
  1005: 'Uter-Bailian',
} as const

export type ChannelProviderPresentation = {
  descriptionKey: string
  detailKey?: string
  badge?: { labelKey: string; tone: 'warning' | 'primary' }
}

// Display copy only; channel routing, availability and ordering remain independent.
export const CHANNEL_PROVIDER_PRESENTATION: Partial<
  Record<number, ChannelProviderPresentation>
> = {
  1001: {
    descriptionKey: 'Connect to model services through the Uter-API gateway',
  },
  1002: {
    descriptionKey: 'Connect to model services through the Uter-Router gateway',
  },
  1003: {
    descriptionKey: 'Connect to model services through the Uter-Claude gateway',
  },
  1004: {
    descriptionKey: 'Connect to model services through the Uter-GPT gateway',
  },
  1005: {
    descriptionKey:
      'Connect to model services through the Uter-Bailian gateway',
  },
} satisfies Record<
  Exclude<keyof typeof CHANNEL_TYPES, 0 | typeof CHANNEL_TYPE_TASK_PLUGIN>,
  ChannelProviderPresentation
>

const CHANNEL_TYPE_DISPLAY_ORDER: number[] = [1001, 1002, 1003, 1004, 1005]

export const CHANNEL_TYPE_OPTIONS: { value: number; label: string }[] =
  CHANNEL_TYPE_DISPLAY_ORDER.flatMap((id) => {
    const label = CHANNEL_TYPES[id as keyof typeof CHANNEL_TYPES]
    return label ? [{ value: id, label }] : []
  })

export function channelTypeOptionsForTaskPluginBind(
  canBindTaskPlugin: boolean
): { value: number; label: string }[] {
  if (canBindTaskPlugin) {
    return CHANNEL_TYPE_OPTIONS
  }
  return CHANNEL_TYPE_OPTIONS.filter(
    (option) => option.value !== CHANNEL_TYPE_TASK_PLUGIN
  )
}

// ============================================================================
// Channel Status (label values are i18n keys; use t(config.label) in components)
// ============================================================================

export const CHANNEL_STATUS = {
  UNKNOWN: 0,
  ENABLED: 1,
  MANUAL_DISABLED: 2,
  AUTO_DISABLED: 3,
} as const

export const CHANNEL_STATUS_LABELS = {
  [CHANNEL_STATUS.UNKNOWN]: 'Unknown',
  [CHANNEL_STATUS.ENABLED]: 'Enabled',
  [CHANNEL_STATUS.MANUAL_DISABLED]: 'Disabled',
  [CHANNEL_STATUS.AUTO_DISABLED]: 'Auto Disabled',
} as const

export const CHANNEL_STATUS_OPTIONS = [
  { value: 'all', label: 'All Status' },
  { value: 'enabled', label: 'Enabled' },
  { value: 'disabled', label: 'Disabled' },
] as const

export const CHANNEL_STATUS_CONFIG = {
  [CHANNEL_STATUS.UNKNOWN]: {
    variant: 'neutral' as const,
    label: 'Unknown',
  },
  [CHANNEL_STATUS.ENABLED]: {
    variant: 'success' as const,
    label: 'Enabled',
  },
  [CHANNEL_STATUS.MANUAL_DISABLED]: {
    variant: 'danger' as const,
    label: 'Disabled',
  },
  [CHANNEL_STATUS.AUTO_DISABLED]: {
    variant: 'warning' as const,
    label: 'Auto Disabled',
  },
}

// ============================================================================
// Multi-Key Status
// ============================================================================

export const MULTI_KEY_STATUS = {
  ENABLED: 1,
  MANUAL_DISABLED: 2,
  AUTO_DISABLED: 3,
} as const

export const MULTI_KEY_STATUS_CONFIG = {
  [MULTI_KEY_STATUS.ENABLED]: {
    variant: 'success' as const,
    label: 'Enabled',
  },
  [MULTI_KEY_STATUS.MANUAL_DISABLED]: {
    variant: 'neutral' as const,
    label: 'Manual Disabled',
  },
  [MULTI_KEY_STATUS.AUTO_DISABLED]: {
    variant: 'danger' as const,
    label: 'Auto Disabled',
  },
}

// ============================================================================
// Multi-Key Modes
// ============================================================================

export const ADD_MODE_OPTIONS = [
  { value: 'single', label: 'Single Key' },
  { value: 'batch', label: 'Batch Add (one key per line)' },
  {
    value: 'multi_to_single',
    label: 'Multi-Key Mode (multiple keys, one channel)',
  },
] as const

// ============================================================================
// Multi-Key Management
// ============================================================================

export const MULTI_KEY_FILTER_OPTIONS = [
  { value: 'all', label: 'All Status' },
  { value: '1', label: 'Enabled' },
  { value: '2', label: 'Manual Disabled' },
  { value: '3', label: 'Auto Disabled' },
] as const

export const MULTI_KEY_CONFIRM_MESSAGES = {
  DELETE:
    'Are you sure you want to delete this key? This action cannot be undone.',
  ENABLE: 'Enable this key?',
  DISABLE: 'Disable this key?',
  ENABLE_ALL: 'Are you sure you want to enable all keys?',
  DISABLE_ALL: 'Are you sure you want to disable all enabled keys?',
  DELETE_DISABLED:
    'Are you sure you want to delete all auto-disabled keys? This action cannot be undone.',
} as const

// ============================================================================
// Auto Ban Options
// ============================================================================

// ============================================================================
// Error / Success Messages (i18n keys: use t(ERROR_MESSAGES.xxx) when displaying)
// ============================================================================

export const ERROR_MESSAGES = {
  REQUIRED_NAME: 'Channel name is required',
  NAME_TOO_LONG: 'Channel name must not exceed 100 characters',
  REQUIRED_TYPE: 'Channel type is required',
  REQUIRED_KEY: 'API key is required',
  REQUIRED_MODELS: 'Models are required',
  REQUIRED_GROUP: 'Group is required',
  INVALID_JSON: 'Invalid JSON format',
  INVALID_MODEL_MAPPING: 'Invalid model mapping format',
  INVALID_PROXY:
    'Proxy address must use HTTP, HTTPS, SOCKS5, or SOCKS5H and include a valid host',
  INVALID_HTTP_PROTOCOL: 'HTTP protocol must be Auto or HTTP/1.1',
  INVALID_HTTP2_CONNECTION_SHARDS:
    'HTTP/2 connection shards must be between 1 and 8',
  INVALID_HTTP1_WITH_SHARDS:
    'HTTP/2 connection shards must be 1 when HTTP/1.1 is selected',
  CREATE_FAILED: 'Failed to create channel',
  UPDATE_FAILED: 'Failed to update channel',
  DELETE_FAILED: 'Failed to delete channel',
  TEST_FAILED: 'Failed to test channel',
  BALANCE_QUERY_FAILED: 'Failed to query balance',
  FETCH_MODELS_FAILED: 'Failed to fetch models',
} as const

export const SUCCESS_MESSAGES = {
  CREATED: 'Channel created successfully',
  UPDATED: 'Channel updated successfully',
  DELETED: 'Channel deleted successfully',
  ENABLED: 'Channel enabled successfully',
  DISABLED: 'Channel disabled successfully',
  TESTED: 'Channel test completed',
  BALANCE_QUERIED: 'Balance queried successfully',
  MODELS_FETCHED: 'Models fetched successfully',
  COPIED: 'Channel copied successfully',
  TAG_SET: 'Tag set successfully',
  BATCH_DELETED: 'Channels deleted successfully',
} as const

// ============================================================================
// Default Values
// ============================================================================

export const DEFAULT_PAGE_SIZE = 20

// ============================================================================
// Table Configuration
// ============================================================================

// ============================================================================
// Sort Options (label values are i18n keys)
// ============================================================================

// ============================================================================
// Balance Display
// ============================================================================

// ============================================================================
// Response Time Thresholds (in ms)
// ============================================================================

export const RESPONSE_TIME_THRESHOLDS = {
  EXCELLENT: 500,
  GOOD: 1000,
  FAIR: 2000,
  POOR: 5000,
} as const

export const RESPONSE_TIME_CONFIG = {
  EXCELLENT: { variant: 'success' as const, label: 'Excellent' },
  GOOD: { variant: 'success' as const, label: 'Good' },
  FAIR: { variant: 'warning' as const, label: 'Fair' },
  POOR: { variant: 'danger' as const, label: 'Poor' },
  UNKNOWN: { variant: 'neutral' as const, label: 'Not tested' },
} as const

// ============================================================================
// Field Hints and Placeholders (i18n keys; use t() when displaying)
// ============================================================================

export const FIELD_PLACEHOLDERS = {
  NAME: 'e.g., OpenAI GPT-4 Production',
  BASE_URL: 'Leave empty to use default',
  KEY: 'API Key (one per line for batch mode)',
  MODELS: 'Comma-separated model names, e.g., gpt-4,gpt-3.5-turbo',
  GROUP: 'Please Select user groups that can access this channel.',
  MODEL_MAPPING: '{"request_model": "actual_model"}',
  TEST_MODEL: 'Model to use for testing',
  TAG: 'Optional tag for grouping channels',
  REMARK: 'Optional notes about this channel',
  PARAM_OVERRIDE: '{"temperature": 0.7}',
  HEADER_OVERRIDE: '{"X-Custom-Header": "value"}',
  STATUS_CODE_MAPPING: '{"400": "500"}',
} as const

export const FIELD_DESCRIPTIONS = {
  NAME: 'Friendly name to identify this channel',
  TYPE: 'Provider type (OpenAI, Anthropic, etc.)',
  BASE_URL: 'Custom API base URL. Leave empty to use provider default.',
  KEY: 'API key from the provider',
  MODELS:
    'List of models supported by this channel. Use comma to separate multiple models.',
  GROUP: 'User groups that can access this channel. ',
  MODEL_MAPPING:
    'For this channel, map the model name in client requests to the model name sent upstream.',
  PRIORITY: 'Higher priority channels are selected first',
  WEIGHT: 'Used for load balancing. Higher weight = more requests',
  TEST_MODEL: 'Model to use when testing channel connectivity',
  AUTO_BAN: 'Automatically disable channel on repeated failures',
  STATUS_CODE_MAPPING: 'Map response status codes (JSON format)',
  TAG: 'Group channels by tag for batch operations',
  REMARK: 'Internal notes (not shown to users)',
  SETTING: 'Channel-specific settings (JSON format)',
  PARAM_OVERRIDE: 'Override request parameters (JSON format)',
  HEADER_OVERRIDE: 'Override request headers (JSON format)',
  MULTI_KEY_MODE: 'How to select keys: random or sequential polling',
  BATCH_ADD: 'Create multiple channels from multiple keys',
  OPENAI_ORG: 'OpenAI Organization ID (optional)',
} as const

// ============================================================================
// Channel Type Specific Configurations
// ============================================================================

export const MODEL_FETCHABLE_TYPES = new Set([
  1,
  4,
  14,
  17,
  20,
  23,
  24,
  25,
  26,
  27,
  31,
  34,
  35,
  40,
  42,
  43,
  47,
  48,
  57,
  58,
  59,
  60,
  62,
  63,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_BAILIAN,
])

export const FIELD_PASSTHROUGH_TYPES = new Set([
  1,
  14,
  57,
  58,
  59,
  CHANNEL_TYPE_UTER,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
])

export const OPENAI_FIELD_PASSTHROUGH_TYPES = new Set([
  1,
  57,
  58,
  59,
  CHANNEL_TYPE_UTER,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
])

export const CLAUDE_FIELD_PASSTHROUGH_TYPES = new Set([
  14,
  58,
  59,
  CHANNEL_TYPE_UTER,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
])

// Channel types without a public balance API. The row action is hidden so an
// operator does not hit a predictable "not implemented" error.
export const BALANCE_QUERY_UNSUPPORTED_TYPES = new Set<number>()

export const TYPE_TO_KEY_PROMPT: Record<number, string> = {
  15: 'Format: APIKey|SecretKey',
  18: 'Format: APPID|APISecret|APIKey',
  22: 'Format: APIKey-AppId, e.g., fastgpt-0sp2gtvfdgyi4k30jwlgwf1i-64f335d84283f05518e9e041',
  23: 'Format: TokenHub API Key, or legacy AppId|SecretId|SecretKey',
  33: 'Format: Ak|Sk|Region',
  50: 'Format: AccessKey|SecretKey (or just ApiKey if upstream is Uter)',
  51: 'Format: Access Key ID|Secret Access Key',
  57: 'Paste Codex OAuth JSON credential (access_token / refresh_token / account_id)',
  59: 'Enter API key for this channel',
  60: 'Enter API key for this channel',
  1001: 'Enter API key for this channel',
  62: 'vLLM API key, or EMPTY if authentication is disabled',
  63: 'SGLang API key, or EMPTY if authentication is disabled',
}

export const CHANNEL_TYPE_WARNINGS: Record<number, string> = {
  3: 'For channels added after May 10, 2025, no need to remove "." from model names during deployment',
  37: 'Dify channels only support chatflow and agent, and agent does not support images',
}
