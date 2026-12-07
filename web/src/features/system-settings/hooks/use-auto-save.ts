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

export type AutoSaveMode = 'auto' | 'explicit'
export type AutoSaveStatus = 'idle' | 'dirty' | 'saving' | 'saved' | 'failed'

type AutoSaveBaseOptions = {
  /** 默认开启；有额外确认/副作用的表单可显式关闭。 */
  enabled?: boolean
  /** 停止输入后多久落库，默认 700ms；仅 auto 模式生效。 */
  delay?: number
  /**
   * auto：停手后防抖自动写库；explicit：只维护 dirty 状态，
   * 仅在 flush() 被调用时写库。默认 auto 保持既有调用点行为。
   */
  mode?: AutoSaveMode
  /** 写库前校验；返回错误字符串则不落库并标记 failed。 */
  validate?: () => string | null | undefined
  /** 状态回传，供保存按钮禁用、关闭确认与未保存提示共用。 */
  onStatus?: (status: AutoSaveStatus) => void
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
  /** 显式提交当前待保存修订；explicit 模式下唯一的写库入口。 */
  flush: () => void
  /** 当前保存状态。 */
  status: AutoSaveStatus
  /** 是否存在未落库修订。 */
  isDirty: boolean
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
  const {
    enabled = true,
    delay = 700,
    mode = 'auto',
    validate,
    onStatus,
  } = options
  const isFormMode = 'form' in options
  const form = (isFormMode ? options.form : undefined) as AnyForm | undefined
  const onSubmit = isFormMode
    ? (options.onSubmit as (data: unknown) => Promise<void> | void)
    : undefined

  const [formRevision, setFormRevision] = useState(0)
  const formRevisionRef = useRef(0)
  const inFlightRef = useRef(false)
  const [status, setStatus] = useState<AutoSaveStatus>('idle')
  // isDirty 由 state 驱动，不能在 render 期读 pending/saved ref（React
  // Compiler 的 react(refs) 规则会在渲染期访问 ref 时报错并使优化失效）。
  // 所有推进 pending/saved 基线的路径都同步维护它，语义与原
  // `pending !== null && pending !== saved` 完全一致。
  const [isDirty, setIsDirty] = useState(false)
  const validateRef = useRef(validate)
  const onStatusRef = useRef(onStatus)
  const modeRef = useRef(mode)

  useEffect(() => {
    validateRef.current = validate
    onStatusRef.current = onStatus
    modeRef.current = mode
  }, [validate, onStatus, mode])

  const changeStatus = useCallback((next: AutoSaveStatus) => {
    setStatus(next)
    onStatusRef.current?.(next)
  }, [])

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

    // handleSubmit 校验失败时会调用 onInvalid 并 resolve，调用方无法从返回值
    // 区分成功与失败。这里显式抛错，让内核走失败分支：不推进基线、不清 dirty。
    await form.handleSubmit(
      async (data) => {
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
      },
      () => {
        throw new Error('AUTO_SAVE_VALIDATION_FAILED')
      }
    )()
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

  const flushPending = useCallback(
    function flush() {
      if (retryTimerRef.current !== null) {
        window.clearTimeout(retryTimerRef.current)
        retryTimerRef.current = null
      }

      if (isAutoSavePaused() || inFlightRef.current || isAutoSaving()) {
        // 全局互斥：保留待保存修订并排队重试。这是「在途编辑补存」的排队，
        // 不是失败重试；失败不会走到这里，因为失败路径不再排定时器。
        retryTimerRef.current = window.setTimeout(flush, 80)
        return
      }

      const pending = pendingRevisionRef.current
      if (pending === null || pending === savedRevisionRef.current) return

      // 写库前校验：非法值不落库、不推进基线，明确标记 failed。
      const error = validateRef.current?.()
      if (error) {
        changeStatus('failed')
        return
      }

      inFlightRef.current = true
      beginAutoSave()
      changeStatus('saving')
      void Promise.resolve(saveRef.current())
        .then(() => {
          savedRevisionRef.current = pending
          changeStatus('saved')
          if (pendingRevisionRef.current === pending) {
            pendingRevisionRef.current = null
            setIsDirty(false)
            return
          }
          // 保存期间产生了新修订：pending 仍在，dirty 保持 true。
          // 补存只需一条路径。effect 已为这次编辑
          // 排了防抖 timer，先清掉它，再由 flush 的收尾统一补存，避免
          // 80ms retry 与 700ms 防抖各触发一次造成重复 patch。
          if (timerRef.current !== null) {
            window.clearTimeout(timerRef.current)
            timerRef.current = null
          }
        })
        .catch(() => {
          // 失败：不推进基线，保留 pending 供下一次编辑或显式 flush 重试。
          // 关键：这里不排定时器。旧实现在 finally 里无条件补存，错误持续时
          // 每 80ms 重发一次，形成请求风暴与 toast 风暴。
          changeStatus('failed')
        })
        .finally(() => {
          endAutoSave()
          inFlightRef.current = false
          // 仅当本次保存确实成功（基线已推进）且期间产生了新修订时补存。
          // 失败时 savedRevisionRef 未推进，条件不成立，不会自动重试。
          if (
            savedRevisionRef.current === pending &&
            pendingRevisionRef.current !== null &&
            pendingRevisionRef.current !== savedRevisionRef.current &&
            retryTimerRef.current === null
          ) {
            retryTimerRef.current = window.setTimeout(flush, 80)
          }
        })
    },
    [changeStatus]
  )

  useEffect(() => {
    if (!enabled || !shouldSave) return
    if (revision === savedRevisionRef.current) return

    pendingRevisionRef.current = revision
    setIsDirty(true)
    changeStatus('dirty')

    // explicit 模式只维护 dirty 状态，不排定时器；写库只由 flush() 触发。
    if (mode === 'explicit') return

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
  }, [enabled, shouldSave, revision, delay, mode, flushPending, changeStatus])

  // auto 模式：关闭抽屉/切走页面会先卸载组件，防抖定时器来不及触发，
  // 卸载时 flush 最后一批编辑。explicit 模式不能卸载 flush——那会绕过
  // 显式保存按钮，正是本方案要消除的「背后写库」。
  useEffect(
    () => () => {
      if (modeRef.current === 'explicit') return
      if (timerRef.current !== null) window.clearTimeout(timerRef.current)
      if (retryTimerRef.current !== null) {
        window.clearTimeout(retryTimerRef.current)
      }
      if (!shouldSaveRef.current) return
      flushPending()
    },
    [flushPending]
  )

  const markSaved = useCallback(
    (nextRevision: number | string) => {
      savedRevisionRef.current = nextRevision
      if (pendingRevisionRef.current === nextRevision) {
        pendingRevisionRef.current = null
        setIsDirty(false)
      }
      changeStatus('saved')
    },
    [changeStatus]
  )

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
    setIsDirty(false)
    changeStatus('idle')
  }, [form, changeStatus])

  return { markSaved, discardPending, flush: flushPending, status, isDirty }
}
