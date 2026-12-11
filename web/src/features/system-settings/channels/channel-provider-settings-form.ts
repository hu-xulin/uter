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
import {
  isMaskedSecret,
  maskMultilineSecret,
  sanitizeSecretValue,
} from '@/lib/secret'

import { shouldSkipSecretWrite } from '../lib/secret-field-guard'
import type {
  ChannelProviderSettings,
  SystemOption,
  UpdateOptionRequest,
} from '../types'
import {
  buildChannelProviderCredentialSlotUpdates,
  channelProviderSlotAPIKeyOption,
  readChannelProviderCredentialSlots,
  type ChannelProviderCredentialSlot,
} from './channel-provider-credential-slots'

export type ChannelProviderPrefix =
  | 'featured'
  | 'subscription'
  | 'uterclaude'
  | 'utergpt'
  | 'uterbailian'

export const CHANNEL_PROVIDER_PREFIXES = [
  'featured',
  'subscription',
  'uterclaude',
  'utergpt',
  'uterbailian',
] as const

// 与后端 operation_setting.DefaultUterAPICreditPurchaseCostRate 保持一致。
export const DEFAULT_CREDIT_PURCHASE_COST_RATE = '1.0304'

// 与后端 operation_setting.DefaultUterRouteCreditPurchaseCostRate 保持一致。
// Uter-Router（优特精选）：实测充值 ¥68.86 到账 $10 额度美元。
export const DEFAULT_UTER_ROUTE_CREDIT_PURCHASE_COST_RATE = '6.886'

// 与后端 operation_setting.DefaultUterClaudeCreditPurchaseCostRate 保持一致。
export const DEFAULT_UTER_CLAUDE_CREDIT_PURCHASE_COST_RATE = '1.0304'

// 与后端 operation_setting.DefaultUterGPTCreditPurchaseCostRate 保持一致。
export const DEFAULT_UTER_GPT_CREDIT_PURCHASE_COST_RATE = '1.0304'

// 与后端 operation_setting.DefaultUterBailianCreditPurchaseCostRate 保持一致。
// 68 上游以人民币计价，充值 ¥1 得 ¥1 额度，因此折算系数为 1.0。
export const DEFAULT_UTER_BAILIAN_CREDIT_PURCHASE_COST_RATE = '1'

// 充值成本率 option key 按价格身份映射：Uter-API 用优特-API 键，Uter-Router 用
// 优特精选键。两个 provider 独立持有成本率，绝不共用同一个全局值。
const CREDIT_PURCHASE_COST_RATE_OPTION: Partial<
  Record<ChannelProviderPrefix, string>
> = {
  subscription: 'UterAPICreditPurchaseCostRate',
  featured: 'UterRouteCreditPurchaseCostRate',
  uterclaude: 'UterClaudeCreditPurchaseCostRate',
  utergpt: 'UterGPTCreditPurchaseCostRate',
  uterbailian: 'UterBailianCreditPurchaseCostRate',
}

export function creditPurchaseCostRateOptionKey(
  prefix: ChannelProviderPrefix
): string | undefined {
  return CREDIT_PURCHASE_COST_RATE_OPTION[prefix]
}

export function defaultCreditPurchaseCostRateForPrefix(
  prefix: ChannelProviderPrefix
): string {
  switch (prefix) {
    case 'featured':
      return DEFAULT_UTER_ROUTE_CREDIT_PURCHASE_COST_RATE
    case 'uterclaude':
      return DEFAULT_UTER_CLAUDE_CREDIT_PURCHASE_COST_RATE
    case 'utergpt':
      return DEFAULT_UTER_GPT_CREDIT_PURCHASE_COST_RATE
    case 'uterbailian':
      return DEFAULT_UTER_BAILIAN_CREDIT_PURCHASE_COST_RATE
    default:
      return DEFAULT_CREDIT_PURCHASE_COST_RATE
  }
}

/** 与后端渠道类型常量一一对应，供凭据分组查询各自的目录地址。 */
export function channelTypeForChannelProviderPrefix(
  prefix: ChannelProviderPrefix
): number {
  switch (prefix) {
    case 'uterclaude':
      return 66
    case 'utergpt':
      return 67
    case 'featured':
      return 65
    case 'uterbailian':
      return 68
    default:
      return 64
  }
}

/**
 * 充值成本率只接受正数有限值。空白、0、负数、NaN、Infinity、超长数值和
 * 带分隔符的文本一律拒绝，避免把优特进价算成 0/负数。
 */
export function parseCreditPurchaseCostRate(
  raw: string | undefined
): number | null {
  const trimmed = (raw ?? '').trim()
  if (!trimmed) return null
  const parsed = Number(trimmed)
  if (!Number.isFinite(parsed) || parsed <= 0) return null
  return parsed
}

/**
 * 优特-API（Uter-API）与优特精选（Uter-Router）各自保存充值成本率到独立
 * option key；百炼及表单残留字段不写。值未变化时不写，避免自动保存反复
 * 触发无意义更新。
 */
export function buildCreditPurchaseCostRateUpdates(
  prefix: ChannelProviderPrefix,
  values: ChannelProviderFormValues,
  defaults: ChannelProviderFormValues
): UpdateOptionRequest[] {
  const optionKey = creditPurchaseCostRateOptionKey(prefix)
  if (!optionKey) return []
  const raw = (values.creditPurchaseCostRate ?? '').trim()
  const previous = (defaults.creditPurchaseCostRate ?? '').trim()
  if (!raw || raw === previous) return []
  if (parseCreditPurchaseCostRate(raw) === null) return []
  return [{ key: optionKey, value: raw }]
}

export function buildUterAPIFamilyCreditPurchaseCostRateUpdates(
  prefix: ChannelProviderPrefix,
  values: ChannelProviderFormValues,
  defaults: ChannelProviderFormValues
): UpdateOptionRequest[] {
  return buildCreditPurchaseCostRateUpdates(prefix, values, defaults)
}

export function creditPurchaseCostRateFieldsForPrefix(
  prefix: ChannelProviderPrefix
): Array<'creditPurchaseCostRate'> {
  return creditPurchaseCostRateOptionKey(prefix)
    ? ['creditPurchaseCostRate']
    : []
}

export type ChannelProviderFormValues = {
  // Console sign-in page for WorkBuddy's secondary cross-check only.
  loginUrl: string
  username: string
  password: string
  apiKey: string
  // Independent API address used to fetch model catalogue and prices. It is
  // never derived from loginUrl.
  apiUrl: string
  // Alibaba Bailian only: RAM AccessKey pair for Model Studio OpenAPI.
  accessKeyId?: string
  accessKeySecret?: string
  // Managed Uter providers: real recharge cost per credit dollar.
  creditPurchaseCostRate?: string
  slots: ChannelProviderCredentialSlot[]
}

type ChannelProviderBaseField =
  | 'loginUrl'
  | 'username'
  | 'password'
  | 'apiKey'
  | 'apiUrl'
  | 'accessKeyId'
  | 'accessKeySecret'

const OPTION_SUFFIX: Record<ChannelProviderBaseField, string> = {
  loginUrl: 'login_url',
  username: 'username',
  password: 'password',
  apiKey: 'api_key',
  apiUrl: 'api_url',
  accessKeyId: 'access_key_id',
  accessKeySecret: 'access_key_secret',
}

export function channelProviderOptionKey(
  prefix: ChannelProviderPrefix,
  field: ChannelProviderBaseField
) {
  return `channel_provider.${prefix}.${OPTION_SUFFIX[field]}`
}

type ChannelProviderSlotMask = {
  id?: string
  api_key?: string
}

type ChannelProviderMaskGroup = {
  password?: string
  api_key?: string
  access_key_secret?: string
  slots?: ChannelProviderSlotMask[]
}

type ChannelProviderMaskView = Partial<
  Record<ChannelProviderPrefix, ChannelProviderMaskGroup>
>

const SLOT_OPTION_PATTERN =
  /^channel_provider\.(featured|subscription|uterclaude|utergpt|uterbailian)\.slot_([A-Za-z0-9_-]{1,64})_api_key$/

/**
 * Recover credential-slot metadata from the raw option list when it is missing
 * or stale. A save bug could leave every provider's `credential_slots` pointing
 * at one slot id while the actual keys live under other ids; the form then
 * showed no keys at all even though they were still stored. Rebuild the
 * metadata from the authoritative `slot_<id>_api_key` option keys, preserving
 * group/mode/strategy from any metadata entry that already exists.
 */
function recoverCredentialSlotMetadata(
  prefix: ChannelProviderPrefix,
  metadata: string | undefined,
  rawByKey: Map<string, string | undefined>
): string | undefined {
  const discovered = new Map<
    string,
    { id: string; group: string; label: string; mode: string; strategy: string }
  >()
  if (metadata) {
    try {
      const parsed: unknown = JSON.parse(metadata)
      if (Array.isArray(parsed)) {
        for (const item of parsed) {
          if (!item || typeof item !== 'object') continue
          const slot = item as Record<string, unknown>
          if (typeof slot.id !== 'string' || !slot.id) continue
          discovered.set(slot.id, {
            id: slot.id,
            group: typeof slot.group === 'string' ? slot.group : '',
            label: typeof slot.label === 'string' ? slot.label : '',
            mode:
              typeof slot.mode === 'string' &&
              ['single', 'batch', 'multi_to_single'].includes(slot.mode)
                ? slot.mode
                : 'single',
            strategy:
              slot.strategy === 'polling' || slot.strategy === 'random'
                ? slot.strategy
                : 'random',
          })
        }
      }
    } catch {
      // Fall through: discovered stays empty and keys below are rebuilt.
    }
  }

  let changed = false
  for (const [key] of rawByKey) {
    const match = SLOT_OPTION_PATTERN.exec(key)
    if (!match || match[1] !== prefix) continue
    const id = match[2]
    if (!discovered.has(id)) {
      discovered.set(id, {
        id,
        group: '',
        label: '',
        mode: 'single',
        strategy: 'random',
      })
      changed = true
    }
  }
  if (!changed) return metadata
  return JSON.stringify([...discovered.values()])
}

/**
 * Replace whole-string option masks with the backend's per-line masks.
 *
 * GET /api/option/ masks each secret as one value, which loses the newlines of
 * a multiline API key. The derived view keeps one mask per saved line; falling
 * back to the raw option value keeps the form usable on older backends.
 */
export function applyChannelProviderMaskView(
  settings: ChannelProviderSettings,
  raw: SystemOption[] | undefined
): ChannelProviderSettings {
  const encoded = raw?.find(
    (option) => option.key === 'ChannelProviderCredentialMasks'
  )?.value
  let view: unknown = null
  if (encoded) {
    try {
      view = JSON.parse(encoded)
    } catch {
      view = null
    }
  }
  const hasDerivedView =
    view !== null && typeof view === 'object' && !Array.isArray(view)
  const rawByKey = new Map(raw?.map((option) => [option.key, option.value]))
  const hasRawSlotData = raw?.some(
    (option) =>
      option.key.endsWith('.credential_slots') ||
      /^channel_provider\.(featured|subscription|uterclaude|utergpt|uterbailian)\.slot_[^_]+_api_key$/.test(
        option.key
      )
  )
  // Without either source there is nothing to restore; keep the original
  // reference so existing callers and tests see an unchanged settings object.
  if (!hasDerivedView && !hasRawSlotData) return settings

  const parsed = hasDerivedView ? (view as ChannelProviderMaskView) : null
  const next = { ...settings }

  // getOptionValue only keeps keys declared in defaultSettings, so the dynamic
  // per-provider credential-slot keys never survive it. Without the metadata
  // option, readChannelProviderCredentialSlots() returns [] after every save
  // refetch and useResetForm wipes the operator's groups. Restore the metadata
  // verbatim from the raw options here (this resolver is the only channel
  // settings hook that sees them).
  for (const prefix of CHANNEL_PROVIDER_PREFIXES) {
    const metadataKey = `channel_provider.${prefix}.credential_slots`
    const recovered = recoverCredentialSlotMetadata(
      prefix,
      rawByKey.get(metadataKey) || settings[metadataKey],
      rawByKey
    )
    if (typeof recovered === 'string' && recovered) {
      next[metadataKey] = recovered
    }
  }

  for (const prefix of CHANNEL_PROVIDER_PREFIXES) {
    const group = parsed?.[prefix]
    if (!group || typeof group !== 'object') continue
    if (typeof group.password === 'string') {
      next[`channel_provider.${prefix}.password`] = group.password
    }
    if (typeof group.api_key === 'string') {
      next[`channel_provider.${prefix}.api_key`] = group.api_key
    }
    if (
      prefix === 'uterbailian' &&
      typeof group.access_key_secret === 'string'
    ) {
      next[`channel_provider.${prefix}.access_key_secret`] =
        group.access_key_secret
    }
    for (const slot of group.slots ?? []) {
      if (
        !slot ||
        typeof slot.id !== 'string' ||
        typeof slot.api_key !== 'string'
      ) {
        continue
      }
      const optionKey = channelProviderSlotAPIKeyOption(prefix, slot.id)
      if (optionKey) next[optionKey] = slot.api_key
    }
  }

  // Older/partial backends may not emit ChannelProviderCredentialMasks. The
  // option list itself already masks secret values, so restore each saved slot
  // from that mask; if an unmasked value ever reaches here, mask it locally
  // before it can enter form state. Never write these display values back.
  for (const prefix of CHANNEL_PROVIDER_PREFIXES) {
    for (const slot of readChannelProviderCredentialSlots(next, prefix)) {
      const optionKey = channelProviderSlotAPIKeyOption(prefix, slot.slotId)
      if (!optionKey || next[optionKey]) continue
      const rawValue = rawByKey.get(optionKey)
      if (typeof rawValue !== 'string' || !rawValue) continue
      next[optionKey] = isMaskedSecret(rawValue)
        ? rawValue
        : maskMultilineSecret(rawValue)
    }
  }
  return next
}

/**
 * Build the minimal option update set for one provider group.
 *
 * Secret fields arrive as backend masks in display mode. A mask must never be
 * written back, otherwise it would replace the real stored credential. Empty
 * values are also skipped: SecretInput restores the saved value when the user
 * focuses and leaves without typing.
 */
export function buildChannelProviderUpdates(
  prefix: ChannelProviderPrefix,
  values: ChannelProviderFormValues,
  defaults: ChannelProviderFormValues
): UpdateOptionRequest[] {
  const updates: UpdateOptionRequest[] = []
  const fields: ChannelProviderBaseField[] = [
    'loginUrl',
    'username',
    'password',
    'apiKey',
    'apiUrl',
    'accessKeyId',
    'accessKeySecret',
  ]

  for (const field of fields) {
    // L1 私密凭证：AccessKey ID 与 Secret 成对，同属敏感凭证。
    // 空值/掩码一律跳过，避免清空输入框时把空串写入并覆盖已存凭证。
    const secret =
      field === 'password' ||
      field === 'apiKey' ||
      field === 'accessKeyId' ||
      field === 'accessKeySecret'
    // 密钥粘贴时可能混入界面翻译标签（如 zh 的 t('Key') = 「密钥」）；
    // 保存前剥离，避免脏前缀落库。非密钥字段（URL/用户名）原样保留。
    const raw = (values[field] ?? '').trim()
    const next = secret ? sanitizeSecretValue(raw) : raw
    const previous = (defaults[field] ?? '').trim()
    if (next === previous) continue

    if (secret && shouldSkipSecretWrite(next)) continue

    updates.push({
      key: channelProviderOptionKey(prefix, field),
      value: next,
    })
  }

  updates.push(
    ...buildChannelProviderCredentialSlotUpdates(
      prefix,
      values.slots ?? [],
      defaults.slots ?? []
    )
  )
  return updates
}
