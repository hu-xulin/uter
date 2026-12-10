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
import type { SystemOption } from '@/features/system-settings/types'

import {
  findProviderAPIKeySourceForGroup,
  readChannelProviderConnection,
  resolveProviderAPIKeySources,
  type ChannelProviderGroup,
  type ProviderAPIKeySource,
} from './channel-provider-prefill'

/**
 * 一个上游凭证分组的可回显默认值：分组名 + 该分组在渠道管理里保存的密钥来源。
 * 密钥来源带 optionKey，明文必须经二次验证揭示，绝不在这里内联明文。
 */
export type ProviderCredentialGroupDefault = {
  /** 上游分组名（向导分组下拉的 value，如 Uter-API-Claude-kiro）。 */
  groupName: string
  /** 渠道管理里保存的该分组密钥来源；无已存密钥时为 null。 */
  keySource: ProviderAPIKeySource | null
}

/** 从渠道管理对应分区读出的默认填入项（明文 + 分组 + 密钥来源）。 */
export type ProviderDefaults = {
  /** 独立的 API 地址（仅它用于取模型/价格；绝不用控制台登录地址）。 */
  apiUrl: string
  /** 控制台登录地址（可选区块，仅用于 WorkBuddy 二次核对）。 */
  loginUrl: string
  /** 控制台登录用户名。 */
  username: string
  /**
   * 按上游计费分组排序后的凭证分组默认值。Uter-API 家族可能有多组，
   * 其余托管渠道只有一个默认分组（groupName 为空）。
   */
  groups: ProviderCredentialGroupDefault[]
}

const CREDENTIAL_SLOTS_SUFFIX = '.credential_slots'

type SlotMeta = { id?: string; group?: string }

/**
 * 读取渠道管理里保存的凭证分组槽位（非机密元数据），按保存顺序返回分组 key。
 * 槽位元数据损坏时返回空，绝不猜测分组归属（fail-closed）。
 */
export function readSavedCredentialSlotGroups(
  options: SystemOption[] | undefined,
  group: ChannelProviderGroup
): string[] {
  const raw = options?.find(
    (option) =>
      option.key === `channel_provider.${group}${CREDENTIAL_SLOTS_SUFFIX}`
  )?.value
  if (!raw) return []
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    return []
  }
  if (!Array.isArray(parsed)) return []
  const groups: string[] = []
  for (const item of parsed) {
    if (!item || typeof item !== 'object') continue
    const slot = item as SlotMeta
    if (typeof slot.group !== 'string' || !slot.group.trim()) continue
    if (!groups.includes(slot.group)) groups.push(slot.group)
  }
  return groups
}

/**
 * 从渠道管理对应分区构造默认填入项。
 *
 * 只读明文 option 与密钥掩码元数据；密钥明文不在此解析——调用方必须经
 * 二次验证揭示 keySource.optionKey 后才能写入表单。
 *
 * 分组顺序契约：
 *  - 上游计费分组（billingGroups）是顺序真值，逐组匹配渠道管理里保存的
 *    同分组密钥；匹配不到的分组仍保留，keySource 为 null（后端按既有契约
 *    使用已存密钥，不猜测跨分组密钥）。
 *  - 渠道管理未保存任何分组槽位时，退化为单个默认分组（groupName 为空），
 *    使用顶层 api_key 掩码；这覆盖 Router / Bailian 这类不分组的渠道。
 */
export function computeProviderDefaults(
  options: SystemOption[] | undefined,
  group: ChannelProviderGroup,
  billingGroups: readonly { name: string; group: string }[]
): ProviderDefaults {
  const connection = readChannelProviderConnection(options, group)
  const sources = resolveProviderAPIKeySources(options, group)
  const savedGroups = readSavedCredentialSlotGroups(options, group)

  const groups: ProviderCredentialGroupDefault[] = []
  if (billingGroups.length > 0) {
    // 顶层旧 key 没有分组归属，但后端本来就把它当作所有分组的兜底来源；
    // 只有在没有任何分组槽位密钥时才可以回退到它。有槽位时仍按 group 精确匹配，
    // 绝不拿别的分组密钥填当前分组。
    const legacySource = sources.find((source) => !source.group)
    for (const candidate of billingGroups) {
      groups.push({
        groupName: candidate.name,
        keySource:
          findProviderAPIKeySourceForGroup(sources, candidate.group) ??
          (sources.some((source) => Boolean(source.group))
            ? null
            : (legacySource ?? null)),
      })
    }
  } else {
    // 不分组渠道 / 未配置分组槽位：单个默认分组，使用第一个可用密钥来源
    // （savedGroups 非空时优先取第一个已保存分组对应的来源）。
    const firstSaved = savedGroups[0]
    const keySource = firstSaved
      ? findProviderAPIKeySourceForGroup(sources, firstSaved)
      : (sources[0] ?? null)
    groups.push({ groupName: '', keySource })
  }

  return {
    apiUrl: connection.apiUrl,
    loginUrl: connection.loginUrl,
    username: connection.username,
    groups,
  }
}

/** 取值非空（trim 后）时使用默认值，否则保留当前值。用于「只填空字段」。 */
export function fillIfEmpty(current: string, value: string): string {
  return current.trim() ? current : value
}
