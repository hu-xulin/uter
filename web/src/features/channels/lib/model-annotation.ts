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
 * 模型标注的两类价格缺失。两类都表示"该模型不应被选中出售"：
 * - 无官方价：价格同步已确认官网没有标价；
 * - 无渠道价：价格同步已确认渠道没有可用报价。
 *
 * 「被替换」不再作为模型标注：Claude-Basic / Claude-Pro 允许在模型不可用时
 * 由同渠道其他模型替代，替换事实只作为运行审计，不参与可选性判断。
 *
 * 标注只影响可选性与自动更新，不隐藏模型，也不改动模型映射或价格数据。
 */
export const MODEL_ANNOTATION_NO_OFFICIAL_PRICE =
  PRICE_ANOMALY_OFFICIAL_UNAVAILABLE
export const MODEL_ANNOTATION_NO_CHANNEL_PRICE =
  PRICE_ANOMALY_CHANNEL_UNAVAILABLE

export const MODEL_ANNOTATION_CODES = [
  MODEL_ANNOTATION_NO_OFFICIAL_PRICE,
  MODEL_ANNOTATION_NO_CHANNEL_PRICE,
] as const

export type ModelAnnotationCode = (typeof MODEL_ANNOTATION_CODES)[number]
export type ModelAnnotations = Record<string, ModelAnnotationCode[]>

/**
 * 把已确认的价格缺失合并成统一的 per-模型标注表，key 为归一化模型名，
 * 值去重且顺序稳定。第二个参数仅为兼容旧调用点保留，替换事实不再参与
 * 模型标注或可选性判断。
 *
 * `priceAnomalies` 里未知的代码被忽略——只有已确认的两类之一才算标注。
 */
export function collectModelAnnotations(
  priceAnomalies?: Record<string, string[]>,
  _substitutedModels?: Record<string, string>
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
  return result
}

/** 模型是否带有任一价格标注（两类任一即禁止新选中）。 */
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
