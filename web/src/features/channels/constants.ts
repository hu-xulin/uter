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

// Uter-API is a New API-compatible relay with its own channel type number so
// it never shares an identifier with Uter.ai (type 60).
export const CHANNEL_TYPE_UTER_API = 64
export const CHANNEL_TYPE_UTER_ROUTE = 65
export const CHANNEL_TYPE_UTER_CLAUDE = 66
export const CHANNEL_TYPE_UTER_GPT = 67
// Independent Uter-Bailian brand (68): Alibaba Bailian catalogue kernel with
// its own channel type, credential group and display identity.
export const CHANNEL_TYPE_UTER_BAILIAN = 68

/**
 * Uter-owned custom channels (64-68) that use the dedicated six-step creation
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
 * channel sale / discount rate / billing expression) instead of the legacy
 * four-column table.
 *
 * Uter-Router (65) writes the same six price identities as Uter-Claude (66)
 * and Uter-GPT (67) on the backend (`setBrandedCardOriginalPrice` with the
 * `uterroute` provider identity), so it must render the same grid. Uter-Bailian
 * (68) publishes the same five display prices from its own help-center catalog.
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
 * Legacy name for the New API-compatible relay channel type (64).
 * @alias CHANNEL_TYPE_UTER_API
 */
export const CHANNEL_TYPE_NEW_API = CHANNEL_TYPE_UTER_API

/**
 * Uter relay protocol channels (60/64/65) whose upstream gateway can host task
 * plugins. This is the semantic meaning of the set historically named
 * NEW_API_COMPATIBLE_CHANNEL_TYPES. It is NOT the "New API channel" concept:
 * on the backend IsNewAPICompatibleChannelType matches ONLY type 60, whereas
 * this family also includes the dedicated Uter-API (64) and Uter-Router (65)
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

/** Alibaba Bailian catalogue family: legacy Ali (17) + Uter-Bailian brand (68). */
export function isBailianFamilyChannelType(type: number): boolean {
  return type === CHANNEL_TYPE_ALI || type === CHANNEL_TYPE_UTER_BAILIAN
}

/**
 * Whether a channel uses the Uter-specific Bailian custom wizard (dedicated
 * panel, official catalog sync, draft auto-provision). Only the Uter-Bailian
 * brand (68) keeps this Uter customization. Legacy Ali (17) was reverted to the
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
  0: 'Unknown',
  1: 'OpenAI',
  2: 'MjProxy',
  3: 'Azure',
  4: 'Ollama',
  5: 'MjProxyPlus',
  // 6: 'OpenAIMax',
  7: 'OhMyGPT',
  // 9: 'AILS',
  // 10: 'AI Proxy',
  // 11: 'PaLM',
  // 12: 'API2GPT',
  // 13: 'AIGC2D',
  14: 'Anthropic',
  15: 'Baidu',
  16: 'Zhipu',
  17: 'Ali',
  18: 'Xunfei',
  19: '360',
  20: 'OpenRouter',
  // 21: 'AI Proxy Library',
  22: 'FastGPT',
  23: 'Tencent',
  24: 'Gemini',
  25: 'Moonshot',
  26: 'Zhipu GLM',
  27: 'Perplexity',
  31: 'LingYiWanWu',
  33: 'AWS',
  34: 'Cohere',
  35: 'MiniMax',
  36: 'SunoAPI',
  37: 'Dify',
  38: 'Jina',
  39: 'Cloudflare',
  40: 'SiliconFlow',
  41: 'Vertex AI',
  42: 'Mistral',
  43: 'DeepSeek',
  44: 'MokaAI',
  45: 'VolcEngine',
  46: 'Baidu V2',
  47: 'Xinference',
  48: 'xAI',
  49: 'Coze',
  50: 'Kling',
  51: 'Jimeng',
  52: 'Vidu',
  53: 'Submodel',
  54: 'Doubao',
  55: 'Sora',
  56: 'Replicate',
  57: 'ChatGPT Subscription (Codex)',
  58: 'Advanced Custom',
  59: 'Sub2API',
  60: 'Uter',
  61: 'Task Plugin',
  62: 'vLLM',
  63: 'SGLang',
  64: 'Uter-API',
  65: 'Uter-Router',
  66: 'Uter-Claude',
  67: 'Uter-GPT',
  68: 'Uter-Bailian',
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
  1: { descriptionKey: 'Connect to the OpenAI API or compatible services' },
  2: { descriptionKey: 'Generate Midjourney images through MjProxy' },
  3: { descriptionKey: 'Connect to OpenAI models deployed on Azure' },
  4: { descriptionKey: 'Connect to local or self-hosted Ollama models' },
  5: { descriptionKey: 'Generate Midjourney images through MjProxyPlus' },
  7: { descriptionKey: 'Access model services through the OhMyGPT gateway' },
  14: { descriptionKey: 'Connect to the Anthropic API or compatible services' },
  15: { descriptionKey: 'Access Baidu Qianfan models through the legacy API' },
  16: { descriptionKey: 'Access Zhipu models through the legacy API' },
  17: { descriptionKey: 'Connect to Alibaba Cloud Bailian model services' },
  18: { descriptionKey: 'Connect to iFlytek Spark model services' },
  19: { descriptionKey: 'Connect to 360 model services' },
  20: {
    descriptionKey: 'Access models from multiple providers through OpenRouter',
  },
  22: { descriptionKey: 'Connect to FastGPT applications' },
  23: { descriptionKey: 'Connect to Tencent Hunyuan model services' },
  24: { descriptionKey: 'Connect to models through the Google Gemini API' },
  25: { descriptionKey: 'Connect to Moonshot AI model services' },
  26: { descriptionKey: 'Access Zhipu models through the V4 API' },
  27: { descriptionKey: 'Connect to Perplexity model services' },
  31: { descriptionKey: 'Connect to LingYiWanWu model services' },
  33: { descriptionKey: 'Access models through Amazon Bedrock' },
  34: { descriptionKey: 'Connect to Cohere model services' },
  35: { descriptionKey: 'Connect to MiniMax model services' },
  36: { descriptionKey: 'Generate music and lyrics through SunoAPI' },
  37: { descriptionKey: 'Connect to Dify applications and workflows' },
  38: { descriptionKey: 'Connect to Jina embedding and reranking services' },
  39: { descriptionKey: 'Access models through Cloudflare Workers AI' },
  40: { descriptionKey: 'Connect to SiliconFlow model inference services' },
  41: { descriptionKey: 'Access models through Google Cloud Vertex AI' },
  42: { descriptionKey: 'Connect to Mistral AI model services' },
  43: { descriptionKey: 'Connect to DeepSeek model services' },
  44: { descriptionKey: 'Access model services through MokaAI' },
  45: { descriptionKey: 'Connect to Volcengine Ark model services' },
  46: { descriptionKey: 'Access Baidu Qianfan models through the V2 API' },
  47: { descriptionKey: 'Connect to self-hosted models served by Xinference' },
  48: { descriptionKey: 'Connect to xAI Grok model services' },
  49: { descriptionKey: 'Connect to Coze bots' },
  50: { descriptionKey: 'Connect to Kling video generation services' },
  51: {
    descriptionKey: 'Connect to Jimeng image and video generation services',
  },
  52: { descriptionKey: 'Connect to Vidu video generation services' },
  53: { descriptionKey: 'Connect to Submodel model services' },
  54: {
    descriptionKey: 'Generate Doubao Seedance videos through Volcengine Ark',
  },
  55: { descriptionKey: 'Connect to OpenAI Sora video generation services' },
  56: { descriptionKey: 'Access hosted model predictions through Replicate' },
  57: { descriptionKey: 'Access Codex using ChatGPT subscription credentials' },
  58: {
    descriptionKey:
      'Configure endpoint routing, authentication and protocol conversion for different upstream services',
    detailKey:
      "Uter's flexible channel lets you configure upstream addresses and authentication per endpoint, choose native forwarding or supported protocol conversions, and configure model listing and balance queries independently",
    badge: { labelKey: 'Flexible integration', tone: 'primary' },
  },
  59: { descriptionKey: 'Connect to model services through a Sub2API gateway' },
  60: {
    descriptionKey: 'Connect to model services from another Uter instance',
  },
  62: {
    descriptionKey: 'Connect to self-hosted models served by vLLM',
  },
  63: {
    descriptionKey: 'Connect to self-hosted models served by SGLang',
  },
  64: {
    descriptionKey: 'Connect to model services through the Uter-API gateway',
  },
  65: {
    descriptionKey: 'Connect to model services through the Uter-Router gateway',
  },
  66: {
    descriptionKey: 'Connect to model services through the Uter-Claude gateway',
  },
  67: {
    descriptionKey: 'Connect to model services through the Uter-GPT gateway',
  },
  68: {
    descriptionKey:
      'Connect to model services through the Uter-Bailian gateway',
  },
} satisfies Record<
  Exclude<keyof typeof CHANNEL_TYPES, 0 | typeof CHANNEL_TYPE_TASK_PLUGIN>,
  ChannelProviderPresentation
>

const CHANNEL_TYPE_DISPLAY_ORDER: number[] = [
  1, 14, 24, 33, 43, 3, 41, 17, 45, 25, 26, 23, 48, 60, 58, 59, 61, 42, 34, 20,
  4, 40, 27, 15, 46, 18, 31, 35, 49, 19, 47, 37, 38, 39, 11, 57, 22, 21, 44, 2,
  5, 36, 50, 51, 52, 53, 54, 55, 56,
]

export const CHANNEL_TYPE_OPTIONS: { value: number; label: string }[] = (() => {
  const ordered: { value: number; label: string }[] = []
  const seen = new Set<number>()
  for (const id of CHANNEL_TYPE_DISPLAY_ORDER) {
    const label = CHANNEL_TYPES[id as keyof typeof CHANNEL_TYPES]
    if (label) {
      ordered.push({ value: id, label })
      seen.add(id)
    }
  }
  for (const [key, label] of Object.entries(CHANNEL_TYPES)) {
    const id = Number(key)
    if (id !== 0 && !seen.has(id)) {
      ordered.push({ value: id, label })
    }
  }
  return ordered
})()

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
  64: 'Enter API key for this channel',
  62: 'vLLM API key, or EMPTY if authentication is disabled',
  63: 'SGLang API key, or EMPTY if authentication is disabled',
}

export const CHANNEL_TYPE_WARNINGS: Record<number, string> = {
  3: 'For channels added after May 10, 2025, no need to remove "." from model names during deployment',
  37: 'Dify channels only support chatflow and agent, and agent does not support images',
}
