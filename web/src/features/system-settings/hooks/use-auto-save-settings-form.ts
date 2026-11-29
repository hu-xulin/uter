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
import { useEffect, useRef } from 'react'
import type { FieldPath, FieldValues, UseFormReturn } from 'react-hook-form'

import { isSecretOptionKey } from '@/lib/secret-option-keys'

import { beginAutoSave, endAutoSave, isAutoSaving } from './auto-save-state'

type AutoSaveOptions = {
  /** 默认开启；有额外确认/副作用的表单可显式关闭。 */
  enabled?: boolean
  /** 停止输入后多久落库，默认 700ms。 */
  delay?: number
}

/**
 * 系统设置表单的通用自动保存。
 *
 * 设计约束：
 * - 复用表单已有的 `onSubmit`，不另写一套序列化/校验，避免与手动保存分叉；
 * - 只收集本次真正变脏的字段（按字段名读取 RHF 的字段脏状态）；
 * - 密钥字段整单跳过，继续走显式保存与验证揭示；
 * - 同一批脏值只保存一次；保存过程中的 option 成功提示静默，避免刷屏；
 * - 页面卸载或表单重挂载时清理定时器与订阅。
 *
 * 用法：在 `onSubmit` 定义之后调用 `useAutoSaveSettingsForm(form, onSubmit)`。
 */
export function useAutoSaveSettingsForm<
  TFieldValues extends FieldValues,
  TTransformedValues = TFieldValues,
>(
  form: UseFormReturn<TFieldValues, unknown, TTransformedValues>,
  onSubmit: (data: TTransformedValues) => Promise<void> | void,
  options: AutoSaveOptions = {}
) {
  const { enabled = true, delay = 700 } = options
  const timerRef = useRef<number | null>(null)
  const pendingKeysRef = useRef<Set<string>>(new Set())
  const lastSignatureRef = useRef<string | null>(null)

  useEffect(() => {
    if (!enabled) return

    const clearTimer = () => {
      if (timerRef.current !== null) {
        window.clearTimeout(timerRef.current)
        timerRef.current = null
      }
    }
    const pendingKeys = pendingKeysRef.current

    const subscription = form.watch((_values, meta) => {
      if (!meta.name || form.formState.isSubmitting || isAutoSaving()) return
      const name = meta.name as string
      if (!form.getFieldState(name as FieldPath<TFieldValues>).isDirty) {
        return
      }

      pendingKeys.add(name)
      const keys = [...pendingKeys].sort()
      if (keys.some(isSecretOptionKey)) {
        clearTimer()
        return
      }

      const signature = JSON.stringify(keys)
      if (signature === lastSignatureRef.current) return

      clearTimer()
      timerRef.current = window.setTimeout(() => {
        timerRef.current = null
        if (form.formState.isSubmitting || isAutoSaving()) return

        const currentKeys = [...pendingKeys].sort()
        if (currentKeys.length === 0) return
        if (currentKeys.some(isSecretOptionKey)) return

        lastSignatureRef.current = JSON.stringify(currentKeys)
        beginAutoSave()
        void form
          .handleSubmit(async (data) => {
            await onSubmit(data)
          })()
          .finally(() => {
            endAutoSave()
            pendingKeys.clear()
          })
      }, delay)
    })

    return () => {
      subscription.unsubscribe()
      clearTimer()
      pendingKeys.clear()
    }
  }, [enabled, delay, form, onSubmit])
}
