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
import { useCallback, useEffect, useRef, useState } from 'react'
import type { FieldPath, FieldValues, UseFormReturn } from 'react-hook-form'

import { isSecretOptionKey } from '@/lib/secret-option-keys'

import {
  beginAutoSave,
  endAutoSave,
  isAutoSavePaused,
  isAutoSaving,
} from './auto-save-state'

type AutoSaveBaseOptions = {
  /** 默认开启；有额外确认/副作用的表单可显式关闭。 */
  enabled?: boolean
  /** 停止输入后多久落库，默认 700ms。 */
  delay?: number
}

type AutoSaveRevisionOptions = AutoSaveBaseOptions & {
  /**
   * 代表“当前待保存状态”的修订号。值与上次已保存修订号不同即触发保存。
   * 非 RHF 的列表编辑器用序列化草稿作为修订号。
   */
  revision: number | string
  /** 额外门禁，例如“草稿与已保存值一致时不要保存”。 */
  shouldSave?: boolean
  /** 真正执行落库的回调。 */
  save: () => Promise<void> | void
}

type AutoSaveFormOptions<
  TFieldValues extends FieldValues,
  TTransformedValues,
> = AutoSaveBaseOptions & {
  /** 标准 RHF 表单实例。 */
  form: UseFormReturn<TFieldValues, unknown, TTransformedValues>
  /** 复用表单已有的提交回调，自动保存不另写一套序列化逻辑。 */
  onSubmit: (data: TTransformedValues) => Promise<void> | void
}

type AutoSaveHandle = {
  /** 手动保存成功后推进基线，避免下一批编辑被误判成旧修订。 */
  markSaved: (revision: number | string) => void
  /**
   * 对话框局部草稿并入页面草稿后，放弃自动保存待处理修订。
   * 这类草稿由页面显式保存，恢复自动保存时不得把局部草稿补存为旧修订。
   */
  discardPending: () => void
}

type AnyForm = UseFormReturn<FieldValues, unknown, unknown>

type AutoSavePublicOptions =
  | AutoSaveRevisionOptions
  | AutoSaveFormOptions<FieldValues, unknown>

/**
 * 全仓库唯一的自动保存 hook。
 *
 * 两种调用形态共用同一套内核：
 * - RHF 表单：传 `{ form, onSubmit }`，hook 订阅非密钥脏字段并复用提交回调；
 * - 非标准草稿编辑器：传 `{ revision, save }`，由调用方推进修订号。
 *
 * 内核统一负责防抖、去重、全局互斥、失败不推进基线、卸载 flush 和静默提示。
 * L1/L2/L3 凭证字段不触发自动保存，提交前会被还原为默认值，符合
 * UDS8-S19「掩码即未修改」与「单一实现入口」。
 */
export function useAutoSave<
  TFieldValues extends FieldValues,
  TTransformedValues = TFieldValues,
>(
  options: AutoSaveFormOptions<TFieldValues, TTransformedValues>
): AutoSaveHandle
export function useAutoSave(options: AutoSaveRevisionOptions): AutoSaveHandle
export function useAutoSave(options: AutoSavePublicOptions): AutoSaveHandle {
  const { enabled = true, delay = 700 } = options
  const isFormMode = 'form' in options
  const form = (isFormMode ? options.form : undefined) as AnyForm | undefined
  const onSubmit = isFormMode
    ? (options.onSubmit as (data: unknown) => Promise<void> | void)
    : undefined

  const [formRevision, setFormRevision] = useState(0)
  const formRevisionRef = useRef(0)
  const inFlightRef = useRef(false)

  useEffect(() => {
    if (!enabled || !form) return

    const subscription = form.watch((_values, meta) => {
      if (!meta.name) return

      const name = meta.name as string
      if (isSecretOptionKey(name)) return
      if (!form.getFieldState(name as FieldPath<FieldValues>).isDirty) return

      // 保存请求在途时用户继续输入，也必须推进修订号。过去这里用
      // isAutoSaving() / formState.isSubmitting 直接 return，导致在途输入
      // 不产生新修订；保存完成后页面 form.reset 用保存开始时的快照覆盖表单，
      // 用户刚输入的内容被清空。flushPending 已有全局互斥 + 80ms 重试，
      // 重复触发不会并发落库；这里不再吞掉任何一次在途编辑。
      formRevisionRef.current += 1
      setFormRevision(formRevisionRef.current)
    })

    return () => subscription.unsubscribe()
  }, [enabled, form])

  const saveForm = useCallback(async () => {
    if (!form || !onSubmit) return

    await form.handleSubmit(async (data) => {
      const defaults = form.formState.defaultValues as
        | Record<string, unknown>
        | undefined
      const sanitized = { ...(data as Record<string, unknown>) }

      if (defaults) {
        for (const key of Object.keys(sanitized)) {
          if (isSecretOptionKey(key) && key in defaults) {
            sanitized[key] = defaults[key]
          }
        }
      }

      await onSubmit(sanitized)
    })()
  }, [form, onSubmit])

  const revision = isFormMode ? formRevision : options.revision
  const shouldSave = isFormMode ? true : (options.shouldSave ?? true)
  const save = isFormMode ? saveForm : options.save

  const saveRef = useRef(save)
  const shouldSaveRef = useRef(shouldSave)

  // 在 effect 内同步最新回调/门禁，避免在渲染期写 ref（React Compiler 规则）。
  useEffect(() => {
    saveRef.current = save
    shouldSaveRef.current = shouldSave
  }, [save, shouldSave])

  const savedRevisionRef = useRef(revision)
  const pendingRevisionRef = useRef<number | string | null>(null)
  const timerRef = useRef<number | null>(null)
  const retryTimerRef = useRef<number | null>(null)

  const flushPending = useCallback(function flush() {
    if (retryTimerRef.current !== null) {
      window.clearTimeout(retryTimerRef.current)
      retryTimerRef.current = null
    }

    if (isAutoSavePaused() || inFlightRef.current || isAutoSaving()) {
      // 全局自动保存互斥时保留待保存修订，稍后重试，不能静默丢编辑。
      retryTimerRef.current = window.setTimeout(flush, 80)
      return
    }

    const pending = pendingRevisionRef.current
    if (pending === null || pending === savedRevisionRef.current) return

    inFlightRef.current = true
    beginAutoSave()
    void Promise.resolve(saveRef.current())
      .then(() => {
        savedRevisionRef.current = pending
        if (pendingRevisionRef.current === pending) {
          pendingRevisionRef.current = null
          return
        }
        // 保存期间产生了新修订：补存只需一条路径。effect 已为这次编辑
        // 排了防抖 timer，先清掉它，再由 flush 的收尾统一补存，避免
        // 80ms retry 与 700ms 防抖各触发一次造成重复 patch。
        if (timerRef.current !== null) {
          window.clearTimeout(timerRef.current)
          timerRef.current = null
        }
      })
      .catch(() => {
        // 保存失败时不推进基线，保留 pending 供下一次编辑重试。
      })
      .finally(() => {
        endAutoSave()
        inFlightRef.current = false
        // 只有确实存在未保存的新修订时才补存；保存期间没有新编辑则结束。
        if (
          pendingRevisionRef.current !== null &&
          pendingRevisionRef.current !== savedRevisionRef.current &&
          retryTimerRef.current === null
        ) {
          retryTimerRef.current = window.setTimeout(flush, 80)
        }
      })
  }, [])

  useEffect(() => {
    if (!enabled || !shouldSave) return
    if (revision === savedRevisionRef.current) return

    pendingRevisionRef.current = revision
    if (timerRef.current !== null) window.clearTimeout(timerRef.current)
    timerRef.current = window.setTimeout(() => {
      timerRef.current = null
      flushPending()
    }, delay)

    return () => {
      if (timerRef.current !== null) {
        window.clearTimeout(timerRef.current)
        timerRef.current = null
      }
    }
  }, [enabled, shouldSave, revision, delay, flushPending])

  // 关闭抽屉/切走页面会先卸载组件，防抖定时器来不及触发。
  // 卸载时 flush 最后一批编辑，避免“输入了但没保存”。
  useEffect(
    () => () => {
      if (timerRef.current !== null) window.clearTimeout(timerRef.current)
      if (retryTimerRef.current !== null) {
        window.clearTimeout(retryTimerRef.current)
      }
      if (!shouldSaveRef.current) return
      flushPending()
    },
    [flushPending]
  )

  const markSaved = useCallback((nextRevision: number | string) => {
    savedRevisionRef.current = nextRevision
    if (pendingRevisionRef.current === nextRevision) {
      pendingRevisionRef.current = null
    }
  }, [])

  const discardPending = useCallback(() => {
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current)
      timerRef.current = null
    }
    if (retryTimerRef.current !== null) {
      window.clearTimeout(retryTimerRef.current)
      retryTimerRef.current = null
    }
    savedRevisionRef.current = form
      ? formRevisionRef.current
      : (pendingRevisionRef.current ?? savedRevisionRef.current)
    pendingRevisionRef.current = null
  }, [form])

  return { markSaved, discardPending }
}
