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
import { isUterCustomWizardChannel } from '../constants'

/**
 * 渠道「选择模型」下拉框候选的唯一生成契约。
 *
 * 背景（2026-12-08 用户报告）：编辑优特-Bailian（1005）渠道时，下拉框来自全局
 * `/api/models`，能选到 `gpt-6-astra` 这类只属于其它渠道的模型。用户添加后该
 * 模型在本渠道无价格行，更新渠道被 PRICE_MISSING 拦截、渠道被 park 成 PENDING。
 * 系统虽已 fail-closed，但「跨渠道获取模型」本身是错误边界。
 *
 * 规则：
 * - Uter 六步向导渠道（1001-1005，对外品牌渠道）：候选只允许本渠道上游目录
 *   （upstreamModels / detectedModels）、当前已选、插件扩展与已配置的重定向
 *   目标。绝不并入全局 allModels，其他渠道的模型不得出现在候选里。
 * - 其他渠道类型保持 new-api 通用行为：全局 allModels + 当前已选 + 插件扩展。
 *
 * 手动输入自定义模型（allowCreate）是用户主动行为，不属于「从列表跨渠道获取」，
 * 仍由 MultiSelect 保留；本契约只约束候选列表。
 */
export type BuildChannelModelOptionsInput = {
  channelType: number | null | undefined
  /** 全局 /api/models 的模型 id（new-api 通用候选来源） */
  allModels: readonly string[]
  /** 本渠道从上游获取/检测到的目录模型（正规模型边界） */
  upstreamModels: readonly string[]
  /** 服务端 settings 里持久化的上游检测模型（编辑态 fallback） */
  detectedModels?: readonly string[]
  /** 当前已选模型（必须保留，否则已选项无法回显） */
  selectedModels: readonly string[]
  /** 插件扩展模型（本渠道合法模型） */
  pluginModels?: readonly string[]
  /** 已配置的重定向目标模型（保留，避免编辑时丢失既有映射） */
  mappingTargets?: readonly string[]
}

function dedupe(models: readonly (string | undefined)[]): string[] {
  const seen = new Set<string>()
  const result: string[] = []
  for (const raw of models) {
    const model = typeof raw === 'string' ? raw.trim() : ''
    if (!model || seen.has(model)) continue
    seen.add(model)
    result.push(model)
  }
  return result
}

export function buildChannelModelOptions(
  input: BuildChannelModelOptionsInput
): string[] {
  const scoped = isUterCustomWizardChannel(input.channelType)
  if (scoped) {
    return dedupe([
      ...input.upstreamModels,
      ...(input.detectedModels ?? []),
      ...input.selectedModels,
      ...(input.pluginModels ?? []),
      ...(input.mappingTargets ?? []),
    ])
  }
  return dedupe([
    ...input.allModels,
    ...input.selectedModels,
    ...(input.pluginModels ?? []),
  ])
}
