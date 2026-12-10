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
export interface ConsoleCredentialInput {
  console_login_url?: string
  console_username?: string
  console_password?: string
}

/**
 * 本次提交是否携带了新的上游控制台密码。
 *
 * 判断必须与 channel-form.ts#transformChannelFormToSettings 的写入条件一致：
 * 只有 login_url 与 username 同时非空、且密码非空时才算"新增凭据"。
 */
export function isSavingNewConsoleCredentials(
  data: ConsoleCredentialInput
): boolean {
  return Boolean(
    data.console_login_url?.trim() &&
    data.console_username?.trim() &&
    data.console_password
  )
}

function normalizeModelNameSet(models: string[]): Set<string> {
  const set = new Set<string>()
  for (const model of models) {
    const trimmed = model.trim()
    if (trimmed) set.add(trimmed)
  }
  return set
}

function equalNameSets(a: Set<string>, b: Set<string>): boolean {
  if (a.size !== b.size) return false
  for (const name of a) {
    if (!b.has(name)) return false
  }
  return true
}

/**
 * 与后端 normalizeChannelModelMapping 同构：空串、"{}"、解析失败都归为 nil，
 * 键值两端去空白，空键/空值丢弃。后端用 map 比较，因此键顺序无关。
 */
function normalizeModelMapping(mapping: string): Map<string, string> | null {
  const raw = mapping.trim()
  if (!raw || raw === '{}') return null
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    return null
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    return null
  }
  const normalized = new Map<string, string>()
  for (const [source, target] of Object.entries(
    parsed as Record<string, unknown>
  )) {
    if (typeof target !== 'string') return null
    const key = source.trim()
    const value = target.trim()
    if (!key || !value) continue
    normalized.set(key, value)
  }
  return normalized.size > 0 ? normalized : null
}

function equalMappings(
  a: Map<string, string> | null,
  b: Map<string, string> | null
): boolean {
  if (a === null || b === null) return a === b
  if (a.size !== b.size) return false
  for (const [key, value] of a) {
    if (b.get(key) !== value) return false
  }
  return true
}

/**
 * 本次编辑是否改变了「服务模型身份」（渠道服务的模型集合或模型重定向）。
 *
 * 这是后端 controller/channel.go#channelEditPricingIdentityChanged 的前端同构
 * 实现：后端只在它返回 true 时才复用 draftPublishBlockers 拦保存。前端若不做
 * 同一判定，编辑名称、分组、base_url 等与计费无关的属性也会被价格门禁拦下，
 * 而服务端本来会正常保存——用户看到的就是「编辑后无法保存」且没有任何原因。
 *
 * 判据与后端逐条对齐：模型列表按名称集合比较（顺序无关），model_mapping 按
 * 规范化后的键值对比较；空 mapping 与无效 mapping 都视为「未配置」。
 */
export function channelPricingIdentityChangedForEdit(args: {
  currentModels: string[]
  currentModelMapping: string
  initialModels: string[]
  initialModelMapping: string
}): boolean {
  const currentNames = normalizeModelNameSet(args.currentModels)
  const initialNames = normalizeModelNameSet(args.initialModels)
  if (!equalNameSets(currentNames, initialNames)) return true
  return !equalMappings(
    normalizeModelMapping(args.currentModelMapping),
    normalizeModelMapping(args.initialModelMapping)
  )
}

/**
 * 价格 preflight 是否应该拦截本次保存。
 *
 * 两条放行条件都必须成立，缺一即不拦：
 *  1. 保存新凭据时跳过：后端 UpdateChannel 不校验价格，若前端坚持拦截，
 *     就会形成"价格未定不能保存凭据 → 没有凭据无法确定价格"的死锁。
 *  2. 本次提交没有改变服务模型身份时跳过：后端只对
 *     channelEditPricingIdentityChanged 为真的编辑复用 draftPublishBlockers，
 *     其余编辑（名称、分组、base_url、限流等）服务端一律放行。前端在此处
 *     多拦只会制造"服务端能保存、前端却静默返回"的假故障。
 *
 * 两条放行都不降低任何计费安全性：服务端仍有独立的 draftPublishBlockers 与
 * parkChannelForPricingEdit fail-closed 门禁，未定价模型永远不能发布或计费。
 */
export function shouldBlockSubmitForPricing(args: {
  hasPricingData: boolean
  blockingCount: number
  /**
   * 本次提交是否改变了服务模型身份。调用方在新建时必须传 true，
   * 编辑时传 channelPricingIdentityChangedForEdit 的结果。
   */
  pricingIdentityChanged: boolean
  formData: ConsoleCredentialInput
}): boolean {
  if (isSavingNewConsoleCredentials(args.formData)) return false
  if (!args.pricingIdentityChanged) return false
  return args.hasPricingData && args.blockingCount > 0
}
