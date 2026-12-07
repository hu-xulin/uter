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
} from 'react'

import { getPricingComparisonBatch } from '../api'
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
  /**
   * 逐卡片诊断：值为隐藏原因代码（COMPARISON_API_FAILED / RATE_LIMITED /
   * CHANNEL_NOT_MATCHED 等），绝不伪造角标结果。后端 badge.basis 仍由
   * result 原样透传，二者分层，前端不自行推导价格。
   */
  errors: Record<string, string>
}

export const EMPTY_STATE: PricingComparisonState = {
  results: {},
  loading: false,
  failed: true,
  group: FILTER_ALL,
  errors: {},
}

const MAX_COMPARISON_ATTEMPTS = 3
/** 整批失败后允许的自愈轮次；有限次数，避免服务端持续 429 时无限重试。 */
const MAX_COMPARISON_RECOVERY_ROUNDS = 2
const BASE_RETRY_DELAY_MS = 120
const MAX_RETRY_DELAY_MS = 5000

type ComparisonFailure = {
  response?: {
    status?: number
    headers?: Record<string, string>
    data?: { retry_after?: number; data?: { retry_after?: number } }
  }
}

function comparisonErrorReason(error: unknown): string {
  const status = (error as ComparisonFailure)?.response?.status
  if (status === 429) return 'COMPARISON_API_RATE_LIMITED'
  return 'COMPARISON_API_FAILED'
}

function isRetryableComparisonError(error: unknown): boolean {
  const status = (error as ComparisonFailure)?.response?.status
  // 4xx（除 429）是请求身份/契约错误，重试没有意义；429/5xx/网络错误
  // 才做有限退避重试。
  return status === undefined || status === 429 || status >= 500
}

/**
 * 服务端 429 的 Retry-After 优先于本地退避：后端在 writeRateLimited 同时
 * 下发 HTTP 头与 JSON retry_after 字段（顶层）。两者都读，缺一则用退避。
 * 单位统一为毫秒并设上限，避免服务端给出超大值让界面永久 loading。
 */
function comparisonRetryDelayMs(error: unknown, attempt: number): number {
  const response = (error as ComparisonFailure)?.response
  const header = response?.headers?.['retry-after']
  const field = response?.data?.retry_after ?? response?.data?.data?.retry_after
  const retryAfterSeconds = Number(header ?? field)
  if (Number.isFinite(retryAfterSeconds) && retryAfterSeconds > 0) {
    return Math.min(retryAfterSeconds * 1000, MAX_RETRY_DELAY_MS)
  }
  // 指数退避 + 抖动，避免多个标签页/用户在同一时刻一起重试形成第二次洪峰。
  const exponential = BASE_RETRY_DELAY_MS * 2 ** (attempt - 1)
  const jitter = Math.random() * exponential * 0.3
  return Math.min(exponential + jitter, MAX_RETRY_DELAY_MS)
}

function waitForComparisonRetry(ms: number): Promise<void> {
  return new Promise((resolve) => {
    setTimeout(resolve, ms)
  })
}

export const PricingComparisonContext =
  createContext<PricingComparisonState>(EMPTY_STATE)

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
  // attemptKey = 签名 + 自愈轮次。失败后同一签名必须还能重新发起，否则
  // 一次 429 就会让当前模型集合永久缺失角标（审计报告 P1 明确项）。
  const [retryNonce, setRetryNonce] = useState(0)
  const lastAttemptKey = useRef<string | null>(null)
  const retryCountRef = useRef(0)
  const lastSignatureForRetry = useRef<string | null>(null)
  const recoveryTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  // 模型数组每次筛选/排序都是新引用；请求只由稳定签名驱动，但执行时读取
  // 当前快照，避免 setState 触发的新数组把未完成的请求误判为过期。
  const modelsRef = useRef(models)
  useEffect(() => {
    modelsRef.current = models
  }, [models])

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
      lastAttemptKey.current = ''
      retryCountRef.current = 0
      setState({ ...EMPTY_STATE, group, channelId })
      return
    }

    // 签名变化（筛选/渠道/价格版本/模型集合）重置自愈计数；同一签名的
    // retryNonce 变化只推进自愈轮次，不重置。
    if (lastSignatureForRetry.current !== signature) {
      lastSignatureForRetry.current = signature
      retryCountRef.current = 0
    }
    const attemptKey = `${signature}\u0002${retryNonce}`
    if (lastAttemptKey.current === attemptKey) return
    lastAttemptKey.current = attemptKey

    let disposed = false
    const at = new Date()
    const keys = targets.map((model) =>
      pricingComparisonKey(model, group, channelId)
    )
    setState({
      results: {},
      loading: true,
      failed: false,
      group,
      channelId,
      errors: {},
    })

    // 一次请求取回整批结果，取代逐模型 N+1：定价页模型数越多，旧实现的
    // 并发请求越容易打满按 IP 的全局 API 限流并触发 429。
    // 不制造本地角标，请求失败只写入逐卡片诊断。
    void (async () => {
      for (let attempt = 1; attempt <= MAX_COMPARISON_ATTEMPTS; attempt += 1) {
        try {
          const batch = await getPricingComparisonBatch({
            targets: targets.map((model) => ({
              modelName: model.model_name,
              channelId,
            })),
            group,
            at,
          })
          if (disposed) return
          // 后端按请求顺序回显 model_name/channel_id；同一模型可能被多个价格
          // 行重复引用，按索引消费避免同名模型错配到另一条结果。
          const results: PricingComparisonResults = {}
          const errors: Record<string, string> = {}
          targets.forEach((model, index) => {
            const key = keys[index]
            const item = batch[index]
            if (!item) {
              errors[key] = 'COMPARISON_RESULT_MISSING'
              return
            }
            if (
              item.model_name !== model.model_name ||
              item.channel_id !== (channelId ?? 0)
            ) {
              errors[key] = 'CHANNEL_NOT_MATCHED'
              return
            }
            results[key] = item.result
          })
          setState({
            results,
            loading: false,
            failed: Object.keys(results).length === 0,
            group,
            channelId,
            errors,
          })
          return
        } catch (error) {
          if (disposed) return
          if (
            attempt < MAX_COMPARISON_ATTEMPTS &&
            isRetryableComparisonError(error)
          ) {
            await waitForComparisonRetry(comparisonRetryDelayMs(error, attempt))
            if (disposed) return
            continue
          }

          const reason = comparisonErrorReason(error)
          const errors: Record<string, string> = {}
          for (const key of keys) errors[key] = reason
          setState({
            results: {},
            loading: false,
            failed: true,
            group,
            channelId,
            errors,
          })

          // 可恢复错误（429/5xx/网络）在整批失败后再做有限次自愈：429 优先
          // 按 Retry-After 延迟。4xx 不可恢复错误不排定时器，避免无限重试。
          if (
            isRetryableComparisonError(error) &&
            retryCountRef.current < MAX_COMPARISON_RECOVERY_ROUNDS
          ) {
            retryCountRef.current += 1
            const delay = comparisonRetryDelayMs(error, MAX_COMPARISON_ATTEMPTS)
            recoveryTimerRef.current = setTimeout(() => {
              recoveryTimerRef.current = null
              if (disposed) return
              setRetryNonce((nonce) => nonce + 1)
            }, delay)
          }
          return
        }
      }
    })()

    return () => {
      disposed = true
      if (recoveryTimerRef.current !== null) {
        clearTimeout(recoveryTimerRef.current)
        recoveryTimerRef.current = null
      }
    }
  }, [group, channelId, signature, retryNonce])

  return state
}
