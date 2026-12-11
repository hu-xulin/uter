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
import type { FieldErrors, FieldPath } from 'react-hook-form'

import {
  CHANNEL_TYPE_NEW_API,
  CHANNEL_TYPE_OLLAMA,
  CHANNEL_TYPE_SGLANG,
  CHANNEL_TYPE_TASK_PLUGIN,
  CHANNEL_TYPE_UTER,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_VLLM,
  CLAUDE_FIELD_PASSTHROUGH_TYPES,
  MODEL_FETCHABLE_TYPES,
  OPENAI_FIELD_PASSTHROUGH_TYPES,
} from '../constants'
import { CHANNEL_TYPE_ADVANCED_CUSTOM } from './advanced-custom'
import type { ChannelFormValues } from './channel-form'
import { supportsResponsesWebSocket } from './responses-websocket'

export type ChannelProviderTarget =
  | { kind: 'builtin'; type: number }
  | { kind: 'plugin'; key: string }
  | { kind: 'uterapi'; type?: number }
  | { kind: 'uterroute' }

/**
 * 把已落库的渠道类型还原为“创建态供应商选择器”使用的 target。
 *
 * 创建时 target 由选择器给出：内置类型 -> builtin，任务插件 -> plugin，
 * Uter-API -> uterapi，Uter-Router -> uterroute。编辑时如果只按 channel.type
 * 反推成 builtin，就会把 1001/1002 这类特殊渠道识别成普通内置渠道，导致编辑态
 * 与创建态走不同的界面分支。编辑与创建共用这一函数，保证任何渠道类型在两条
 * 路径上得到完全相同的 target。
 */
export function providerTargetFromChannelType(
  type: number,
  taskPluginKey?: string
): ChannelProviderTarget {
  if (type === CHANNEL_TYPE_TASK_PLUGIN) {
    return { kind: 'plugin', key: taskPluginKey || '' }
  }
  if (type === CHANNEL_TYPE_UTER_API) {
    return { kind: 'uterapi', type: CHANNEL_TYPE_UTER_API }
  }
  if (type === CHANNEL_TYPE_UTER_CLAUDE) {
    return { kind: 'uterapi', type: CHANNEL_TYPE_UTER_CLAUDE }
  }
  if (type === CHANNEL_TYPE_UTER_GPT) {
    return { kind: 'uterapi', type: CHANNEL_TYPE_UTER_GPT }
  }
  if (type === CHANNEL_TYPE_UTER_ROUTE) {
    return { kind: 'uterroute' }
  }
  return { kind: 'builtin', type }
}

/** 选择器 target 对应的真实渠道类型；Uter 家族用 type 区分 1001/1003/1004。 */
export function channelTypeForProviderTarget(
  target: ChannelProviderTarget | null | undefined
): number | null {
  if (!target) return null
  if (target.kind === 'builtin') return target.type
  if (target.kind === 'uterapi') return target.type ?? CHANNEL_TYPE_UTER_API
  if (target.kind === 'uterroute') return CHANNEL_TYPE_UTER_ROUTE
  return null
}

export type ChannelConfigurationSection =
  | 'connection'
  | 'models'
  | 'pricing'
  | 'pricing_fetch'
  | 'pricing_config'
  | 'auto_update'
  | 'routing'
  | 'request'
  | 'other'
  | 'review'

export type ChannelConfigurationStatus =
  | 'idle'
  | 'configured'
  | 'ready'
  | 'error'

/**
 * The six steps rendered by the channel creation wizard, in order:
 * connection & models, prices & pricing, detection & updates, routing &
 * mapping, request & response, other & confirm.
 */
export const WIZARD_STEP_IDS = [
  'connection',
  'pricing',
  'auto_update',
  'routing',
  'request',
  'other',
] as const satisfies readonly ChannelConfigurationSection[]

export type WizardStepId = (typeof WIZARD_STEP_IDS)[number]

/**
 * Map any internal configuration section onto the six wizard tabs.
 *
 * The drawer keeps its internal section state machine (models / pricing_fetch /
 * pricing_config / review are still used by discovery effects, validation
 * jumps and the submit pipeline) while the wizard renders six steps. Internal
 * price steps collapse to `pricing`, upstream model detection to `auto_update`,
 * and the review summary to `other` (Other & Confirm).
 */
export function toWizardStep(
  section: ChannelConfigurationSection
): WizardStepId {
  if (section === 'routing') return 'routing'
  if (section === 'request') return 'request'
  if (section === 'auto_update') return 'auto_update'
  if (
    section === 'pricing' ||
    section === 'pricing_fetch' ||
    section === 'pricing_config'
  ) {
    return 'pricing'
  }
  if (section === 'other' || section === 'review') return 'other'
  // connection, models and any future section: Connection & Models owns the
  // model picker, so all model-centric steps resolve here.
  return 'connection'
}

/**
 * Whether the read-only price-preview request should run for the create wizard.
 *
 * The wizard writes WIZARD_STEP_IDS values ('connection' / 'pricing' / ...) into
 * configurationSection; the old internal names 'pricing_fetch' / 'pricing_config'
 * are never produced by step navigation. Gating the preview on the literal
 * 'pricing_fetch' therefore left the six-price table permanently empty in the
 * create wizard. Selecting models in "Connection & Models" must make the
 * preview data available immediately, so both the connection and pricing steps
 * are eligible once at least one model is selected.
 */
export function shouldFetchCreatePricePreview(
  section: ChannelConfigurationSection,
  hasModels: boolean
): boolean {
  if (!hasModels) return false
  const step = toWizardStep(section)
  return step === 'connection' || step === 'pricing'
}

/**
 * Whether the read-only saved-channel price-preview request should run in the
 * edit wizard. Edit mode resolves credentials server-side and must only fetch
 * once the operator reaches the pricing step; other steps never preview.
 */
export function shouldFetchSavedPricePreview(
  section: ChannelConfigurationSection
): boolean {
  return toWizardStep(section) === 'pricing'
}

export function isWizardStep(
  section: ChannelConfigurationSection
): section is WizardStepId {
  return (WIZARD_STEP_IDS as readonly string[]).includes(section)
}

const CONFIGURATION_BLOCKS = {
  modelList: { section: 'models', fields: ['models'] },
  modelMapping: { section: 'other', fields: ['model_mapping'] },
  routingStrategy: {
    section: 'other',
    fields: ['priority', 'weight', 'test_model', 'auto_ban'],
  },
  overrideRules: {
    section: 'other',
    fields: ['status_code_mapping', 'param_override', 'header_override'],
  },
  requestProcessing: {
    section: 'other',
    fields: [
      'force_format',
      'thinking_to_content',
      'pass_through_body_enabled',
      'responses_websocket_enabled',
      'ollama_openai_chat',
      'system_prompt',
      'system_prompt_override',
    ],
  },
  fieldPassthrough: {
    section: 'other',
    fields: [
      'allow_service_tier',
      'disable_store',
      'allow_safety_identifier',
      'allow_include_obfuscation',
      'allow_inference_geo',
      'allow_speed',
      'claude_beta_query',
    ],
  },
  extraSettings: {
    section: 'other',
    fields: [
      'proxy',
      'http_protocol',
      'http2_connection_shards',
      'tls_insecure_skip_verify',
      'disable_task_polling_sleep',
    ],
  },
  upstreamModelDetection: {
    section: 'auto_update',
    fields: [
      'upstream_model_update_check_enabled',
      'upstream_model_update_auto_sync_enabled',
      'upstream_model_update_ignored_models',
    ],
  },
  internalNotes: { section: 'other', fields: ['tag', 'remark'] },
} as const satisfies Record<
  string,
  {
    section: ChannelConfigurationSection
    fields: readonly FieldPath<ChannelFormValues>[]
  }
>

export type ChannelConfigurationBlock = keyof typeof CONFIGURATION_BLOCKS

export function getChannelConfigurationSection(
  field: string
): ChannelConfigurationSection {
  for (const block of Object.values(CONFIGURATION_BLOCKS)) {
    if ((block.fields as readonly string[]).includes(field)) {
      return block.section
    }
  }
  return 'connection'
}

function hasConfiguredJson(value: string | undefined): boolean {
  const trimmed = value?.trim()
  if (!trimmed || trimmed === 'null') return false
  try {
    const parsed = JSON.parse(trimmed)
    if (Array.isArray(parsed)) return parsed.length > 0
    if (typeof parsed === 'object') return Object.keys(parsed).length > 0
  } catch {
    // Preserve the presence of invalid input; validation errors take precedence.
  }
  return true
}

// Channel types whose schema requires a non-empty base URL. Mirrors the
// superRefine rule in channel-form.ts so the status tooltip names exactly the
// field the submit validator would reject.
const BASE_URL_REQUIRED_TYPES = new Set<number>([
  3,
  36,
  45,
  CHANNEL_TYPE_NEW_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER,
  CHANNEL_TYPE_TASK_PLUGIN,
  CHANNEL_TYPE_VLLM,
  CHANNEL_TYPE_SGLANG,
])

/**
 * Missing required fields for the `Connection & Models` wizard step, returned
 * as i18n source keys so the UI can translate each name. Kept in lockstep with
 * the submit validator (channel-form.ts) and the `ready` branch below: a field
 * listed here is exactly one that still blocks the step. Managed credentials
 * are exempt from key/base_url because the backend supplies them.
 */
export function getConnectionMissingFields(
  values: ChannelFormValues,
  isEditing: boolean,
  managedCredentials: boolean
): string[] {
  const missing: string[] = []
  if (!values.name?.trim()) missing.push('Name')
  if (!values.group?.length) missing.push('User Group')
  if (!managedCredentials && !isEditing && !values.key?.trim()) {
    missing.push('Key')
  }
  if (
    !managedCredentials &&
    BASE_URL_REQUIRED_TYPES.has(values.type) &&
    !values.base_url?.trim()
  ) {
    missing.push('Base URL')
  }
  return missing
}

export function getChannelConfigurationState(
  values: ChannelFormValues,
  errors: FieldErrors<ChannelFormValues>,
  isEditing: boolean,
  options?: { managedCredentials?: boolean }
) {
  const managedCredentials = options?.managedCredentials === true
  const openaiPassthrough = OPENAI_FIELD_PASSTHROUGH_TYPES.has(values.type)
  const claudePassthrough = CLAUDE_FIELD_PASSTHROUGH_TYPES.has(values.type)
  const configured: Record<ChannelConfigurationBlock, boolean> = {
    modelList: Boolean(values.models.trim()),
    modelMapping: hasConfiguredJson(values.model_mapping),
    routingStrategy: Boolean(
      values.priority ||
      values.weight ||
      values.test_model?.trim() ||
      (values.auto_ban ?? 1) !== 1
    ),
    overrideRules:
      hasConfiguredJson(values.status_code_mapping) ||
      hasConfiguredJson(values.param_override) ||
      hasConfiguredJson(values.header_override),
    requestProcessing: Boolean(
      (values.type === 1 && values.force_format) ||
      values.thinking_to_content ||
      (values.type !== CHANNEL_TYPE_ADVANCED_CUSTOM &&
        values.pass_through_body_enabled) ||
      (supportsResponsesWebSocket(values.type) &&
        values.responses_websocket_enabled) ||
      (values.type === CHANNEL_TYPE_OLLAMA && values.ollama_openai_chat) ||
      values.system_prompt?.trim() ||
      values.system_prompt_override
    ),
    fieldPassthrough: Boolean(
      ((openaiPassthrough || claudePassthrough) &&
        (values.allow_service_tier || values.allow_inference_geo)) ||
      (openaiPassthrough &&
        (values.disable_store ||
          values.allow_safety_identifier ||
          values.allow_include_obfuscation)) ||
      (claudePassthrough &&
        (values.allow_speed ||
          (values.type === 14 && values.claude_beta_query)))
    ),
    extraSettings: Boolean(
      values.proxy?.trim() ||
      (values.http_protocol && values.http_protocol !== 'auto') ||
      (values.http2_connection_shards ?? 1) > 1 ||
      values.tls_insecure_skip_verify ||
      values.disable_task_polling_sleep
    ),
    upstreamModelDetection:
      MODEL_FETCHABLE_TYPES.has(values.type) &&
      Boolean(
        values.upstream_model_update_check_enabled ||
        values.upstream_model_update_auto_sync_enabled ||
        values.upstream_model_update_ignored_models?.trim()
      ),
    internalNotes: Boolean(values.tag?.trim() || values.remark?.trim()),
  }
  const blocks = {} as Record<
    ChannelConfigurationBlock,
    ChannelConfigurationStatus
  >
  const sections: Record<
    ChannelConfigurationSection,
    ChannelConfigurationStatus
  > = {
    connection: 'idle',
    models: 'idle',
    pricing: 'idle',
    pricing_fetch: 'idle',
    pricing_config: 'idle',
    auto_update: 'idle',
    routing: 'idle',
    request: 'idle',
    other: 'idle',
    review: 'idle',
  }
  for (const id of Object.keys(
    CONFIGURATION_BLOCKS
  ) as ChannelConfigurationBlock[]) {
    const block = CONFIGURATION_BLOCKS[id]
    const hasError = block.fields.some((field) => Boolean(errors[field]))
    blocks[id] = configured[id] ? 'configured' : 'idle'
    if (hasError) blocks[id] = 'error'
    if (hasError || (sections[block.section] !== 'error' && configured[id])) {
      sections[block.section] = blocks[id]
    }
  }

  // Connection readiness is driven by the exact fields this step owns, so the
  // indicator updates on every keystroke. The old full-schema `safeParse`
  // check made a filled form look permanently incomplete: `key` has no min(1)
  // in the schema, yet the ready branch required it, and models (owned by a
  // different step) were folded into the connection verdict.
  const missingConnection = getConnectionMissingFields(
    values,
    isEditing,
    managedCredentials
  )
  // Once every required field is present, reflect it as configured even before
  // the step is "ready", so the indicator reacts immediately to input.
  if (missingConnection.length === 0) {
    sections.connection = 'configured'
    if (values.type > 0) {
      sections.connection = 'ready'
    }
  }
  // Field-level errors always win over the value-derived status.
  const hasConnectionFieldError = Object.keys(errors).some((field) => {
    if (managedCredentials && (field === 'key' || field === 'base_url')) {
      return false
    }
    return getChannelConfigurationSection(field) === 'connection'
  })
  if (hasConnectionFieldError) {
    sections.connection = 'error'
  }
  if (sections.models === 'idle' && values.models.trim()) {
    sections.models = 'configured'
  }
  return {
    blocks,
    sections,
    missing: { connection: missingConnection } as Partial<
      Record<WizardStepId, string[]>
    >,
  }
}
