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
import { useSyncExternalStore } from 'react'

import { compileBillingExpression } from '../lib/billing-expression/parser'
import { TIME_FUNCTIONS } from '../lib/billing-expression/types'

const listeners = new Set<() => void>()
let timestamp = Date.now()
let timer: ReturnType<typeof setTimeout> | undefined

// 表达式来自模型配置，内容稳定但卡片每次重渲染都会重新编译。编译是纯函数，
// 按表达式文本缓存结果，避免每次渲染重复解析同一条计费表达式。
const compiledExpressionCache = new Map<
  string,
  ReturnType<typeof compileBillingExpression>
>()

function getCompiledExpression(expression: string) {
  let compiled = compiledExpressionCache.get(expression)
  if (!compiled) {
    compiled = compileBillingExpression(expression)
    compiledExpressionCache.set(expression, compiled)
  }
  return compiled
}

function refreshBillingTime(): void {
  timestamp = Date.now()
  listeners.forEach((listener) => listener())
  if (timer) clearTimeout(timer)
  if (listeners.size > 0 && document.visibilityState !== 'hidden') {
    timer = setTimeout(refreshBillingTime, 60000 - (Date.now() % 60000))
  }
}

function subscribeBillingTime(listener: () => void): () => void {
  listeners.add(listener)
  if (listeners.size === 1) {
    document.addEventListener('visibilitychange', refreshBillingTime)
    refreshBillingTime()
  }
  return () => {
    listeners.delete(listener)
    if (listeners.size === 0) {
      if (timer) clearTimeout(timer)
      timer = undefined
      document.removeEventListener('visibilitychange', refreshBillingTime)
    }
  }
}

function getBillingTime(): number {
  return timestamp
}
function subscribeWithoutTime(): () => void {
  return () => {}
}
function getNoTime(): undefined {
  return undefined
}

/** One minute clock for active time-dependent previews; never used by settlement logs. */
export function useBillingTime(
  expression: string | null | undefined,
  enabled = true
): number | undefined {
  const compiled =
    expression && enabled ? getCompiledExpression(expression) : null
  const needsTime =
    compiled?.status === 'ready' &&
    TIME_FUNCTIONS.some((name) => compiled.functions.has(name))
  return useSyncExternalStore(
    needsTime ? subscribeBillingTime : subscribeWithoutTime,
    needsTime ? getBillingTime : getNoTime,
    getNoTime
  )
}
