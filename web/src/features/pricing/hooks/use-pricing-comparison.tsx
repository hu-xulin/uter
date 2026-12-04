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
  createContext,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react'

import { getPricingComparison } from '../api'
import { FILTER_ALL } from '../constants'
import { pricingComparisonKey } from '../lib/backend-comparison'
import type {
  PricingComparisonResult,
  PricingComparisonResults,
  PricingModel,
} from '../types'

export type PricingComparisonState = {
  results: PricingComparisonResults
  loading: boolean
  failed: boolean
  group: string
  channelId?: number
}

const EMPTY_STATE: PricingComparisonState = {
  results: {},
  loading: false,
  failed: true,
  group: FILTER_ALL,
}

const PricingComparisonContext =
  createContext<PricingComparisonState>(EMPTY_STATE)

export function PricingComparisonProvider({
  value,
  children,
}: {
  value: PricingComparisonState
  children: ReactNode
}) {
  return (
    <PricingComparisonContext.Provider value={value}>
      {children}
    </PricingComparisonContext.Provider>
  )
}

export function usePricingComparisonState(): PricingComparisonState {
  return useContext(PricingComparisonContext)
}

/** 组件只读取后端统一比较结果；缓存缺失时返回 undefined，绝不算本地兜底价。 */
export function usePricingComparisonResult(
  model: PricingModel,
  group?: string
): PricingComparisonResult | undefined {
  const state = usePricingComparisonState()
  return state.results[
    pricingComparisonKey(model, group ?? state.group, state.channelId)
  ]
}

/**
 * 定价页唯一比较结果数据源。一次模型集合变更冻结一个 at，所有模型共用该
 * 时刻请求后端统一比较 API；失败模型不写入缓存，展示层因此保持静默。
 */
export function usePricingComparisonResults(
  models: PricingModel[],
  group: string = FILTER_ALL,
  channelId?: number
): PricingComparisonState {
  const [state, setState] = useState<PricingComparisonState>({
    ...EMPTY_STATE,
    group,
    channelId,
  })
  const lastSignature = useRef<string | null>(null)
  // 模型数组每次筛选/排序都是新引用；请求只由稳定签名驱动，但执行时读取
  // 当前快照，避免 setState 触发的新数组把未完成的请求误判为过期。
  const modelsRef = useRef(models)
  modelsRef.current = models

  const signature = useMemo(
    () =>
      models
        .map((model) => pricingComparisonKey(model, group, channelId))
        .sort()
        .join('\u0001'),
    [models, group, channelId]
  )

  useEffect(() => {
    const targets = modelsRef.current
    if (targets.length === 0) {
      lastSignature.current = ''
      setState({ ...EMPTY_STATE, group, channelId })
      return
    }
    if (lastSignature.current === signature) return
    lastSignature.current = signature

    let disposed = false
    const at = new Date()
    setState({ results: {}, loading: true, failed: false, group, channelId })

    void Promise.all(
      targets.map(async (model) => {
        const key = pricingComparisonKey(model, group, channelId)
        try {
          const result = await getPricingComparison({
            model: model.model_name,
            channelId,
            group,
            at,
          })
          return [key, result] as const
        } catch {
          return [key, undefined] as const
        }
      })
    ).then((entries) => {
      if (disposed) return
      const results: PricingComparisonResults = {}
      for (const [key, result] of entries) {
        if (result) results[key] = result
      }
      setState({
        results,
        loading: false,
        failed: Object.keys(results).length === 0,
        group,
        channelId,
      })
    })

    return () => {
      disposed = true
    }
  }, [group, channelId, signature])

  return state
}
