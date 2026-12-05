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
import { useEffect } from 'react'

import { getPricingComparisonBatch, reportPricingComparisonShadow } from '../api'
import {
  comparisonChannelID,
  comparisonShadowEnabled,
  compareShadowBadge,
} from '../lib/comparison-shadow'
import { getDiscountInfo } from '../lib/price'
import type { PricingModel } from '../types'

// 阶段二判据要求至少 SHADOW_PHASE_TWO_MIN_COMPARABLE_SAMPLES 个可比样本且
// 零角标差异；30 条采样上限会让分母永远不达标。提升到 200 覆盖完整定价页，
// 仍保留显式开关门控避免给访客增加请求（审计 §3.4）。
const SHADOW_MODEL_LIMIT = 200

/**
 * D4 阶段一：前端继续用本地算法渲染，同时把可见模型的角标与后端统一比较
 * API 做逐模型比对，差异写入控制台事件。此处不修改任何展示状态。
 */
export function usePricingComparisonShadow(
  models: PricingModel[],
  officialPrices: Record<string, Record<string, number>>,
  group: string,
  enabled: boolean = comparisonShadowEnabled()
): void {
  useEffect(() => {
    if (!enabled || models.length === 0) return
    let disposed = false
    const at = new Date()

    const targets = models.slice(0, SHADOW_MODEL_LIMIT)
    // 后端比较结果一次批量取回；逐模型 GET 会与定价页自身请求叠加打满
    // 全局 API 限流。审计上报仍逐条写入，保持 verdict 与模型一一对应。
    void getPricingComparisonBatch({
      targets: targets.map((model) => ({
        modelName: model.model_name,
        channelId: comparisonChannelID(model),
      })),
      group,
      at,
    })
      .then((batch) => {
        if (disposed) return
        targets.forEach((model, index) => {
          const backend = batch[index]
          if (
            !backend ||
            backend.model_name !== model.model_name ||
            backend.channel_id !== (comparisonChannelID(model) ?? 0)
          ) {
            return
          }
          const result = compareShadowBadge(
            getDiscountInfo(model, officialPrices, group, at),
            backend.result
          )
          // 所有结论都要上报：阶段二判据需要可比样本总数作为分母，
          // 只报差异会无法区分「零差异」与「没有观测」。
          void reportPricingComparisonShadow({
            model: model.model_name,
            channel_id: comparisonChannelID(model),
            group,
            verdict: result.verdict,
            local_ratio: result.localRatio == null ? null : String(result.localRatio),
            backend_ratio: result.backendRatio == null ? null : String(result.backendRatio),
            reason: result.reason,
            observed_at: at.getTime(),
          }).catch((error) => {
            if (disposed) return
            console.warn('[pricing-comparison-shadow] report failed', {
              model: model.model_name,
              error,
            })
          })
          if (result.verdict === 'mismatch') {
            console.warn('[pricing-comparison-shadow] mismatch', {
              model: model.model_name,
              channelId: comparisonChannelID(model),
              localRatio: result.localRatio,
              backendRatio: result.backendRatio,
              reason: result.reason,
            })
          }
        })
      })
      .catch((error) => {
        if (disposed) return
        console.warn('[pricing-comparison-shadow] batch request failed', { error })
      })
    return () => {
      disposed = true
    }
  }, [models, officialPrices, group, enabled])
}
