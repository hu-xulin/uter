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
import { normalizeModelName } from './model-mapping-validation'
import {
  PRICE_ANOMALY_CHANNEL_UNAVAILABLE,
  PRICE_ANOMALY_OFFICIAL_UNAVAILABLE,
} from './pricing-readiness'

/**
 * 模型标注的三类。三类都表示"该模型不应被选中出售"：
 * - 被替换：上游实际返回的模型 ID 与请求不一致（计费错配/版本降级）；
 * - 无官方价：价格同步已确认官网没有标价；
 * - 无渠道价：价格同步已确认渠道没有可用报价。
 *
 * 适用渠道 1001/1002/1003/1004/1005（对外品牌渠道）：这三类模型在获取模型步骤
 * 必须标注且恒禁选，自动更新必须排除，定价页不得展示。内部渠道豁免。
 * 标注只影响可选性与自动更新，不改动模型映射或价格数据。
 */
export const MODEL_ANNOTATION_SUBSTITUTED = 'SUBSTITUTED'
export const MODEL_ANNOTATION_NO_OFFICIAL_PRICE =
  PRICE_ANOMALY_OFFICIAL_UNAVAILABLE
export const MODEL_ANNOTATION_NO_CHANNEL_PRICE =
  PRICE_ANOMALY_CHANNEL_UNAVAILABLE

export const MODEL_ANNOTATION_CODES = [
  MODEL_ANNOTATION_SUBSTITUTED,
  MODEL_ANNOTATION_NO_OFFICIAL_PRICE,
  MODEL_ANNOTATION_NO_CHANNEL_PRICE,
] as const

export type ModelAnnotationCode = (typeof MODEL_ANNOTATION_CODES)[number]
export type ModelAnnotations = Record<string, ModelAnnotationCode[]>

/**
 * 把两类标注源（真实计费流量的替换证据 + 已确认的价格缺失）合并成统一的
 * per-模型标注表，key 为归一化模型名，值去重且顺序稳定。
 *
 * `priceAnomalies` 里未知的代码被忽略——只有已确认的三类之一才算标注。
 */
export function collectModelAnnotations(
  priceAnomalies?: Record<string, string[]>,
  substitutedModels?: Record<string, string>
): ModelAnnotations {
  const result: ModelAnnotations = {}
  const add = (rawModel: string, code: ModelAnnotationCode) => {
    const key = normalizeModelName(rawModel)
    if (!key) return
    const codes = result[key] ?? []
    if (!codes.includes(code)) codes.push(code)
    result[key] = codes
  }

  for (const [rawModel, codes] of Object.entries(priceAnomalies ?? {})) {
    for (const code of codes) {
      if (code === PRICE_ANOMALY_OFFICIAL_UNAVAILABLE) {
        add(rawModel, MODEL_ANNOTATION_NO_OFFICIAL_PRICE)
      } else if (code === PRICE_ANOMALY_CHANNEL_UNAVAILABLE) {
        add(rawModel, MODEL_ANNOTATION_NO_CHANNEL_PRICE)
      }
    }
  }
  for (const [rawModel, returned] of Object.entries(substitutedModels ?? {})) {
    if (returned) add(rawModel, MODEL_ANNOTATION_SUBSTITUTED)
  }
  return result
}

/** 模型是否带有任一标注（三类任一即禁止新选中）。 */
export function isModelAnnotated(
  model: string,
  annotations: ModelAnnotations
): boolean {
  return (annotations[normalizeModelName(model)]?.length ?? 0) > 0
}

/**
 * 从模型列表中剔除带标注的模型。用于"全选/全选匹配"批量操作：
 * 标注模型仍然展示，但批量勾选不能把它们带入选中集合。
 */
export function selectableModels(
  models: readonly string[],
  annotations: ModelAnnotations
): string[] {
  return models.filter((model) => !isModelAnnotated(model, annotations))
}
