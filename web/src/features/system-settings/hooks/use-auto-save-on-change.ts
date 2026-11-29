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

import { beginAutoSave, endAutoSave, isAutoSaving } from './auto-save-state'

type AutoSaveOnChangeOptions = {
  enabled?: boolean
  delay?: number
}

/**
 * 自定义设置编辑器的通用自动保存。
 *
 * 这些编辑器不用 react-hook-form 管理整块数据，而是把草稿放在本地 state，
 * 由各自的 Save 函数序列化后写 option。调用方传入「能代表当前草稿的签名」，
 * 签名变化时复用同一个 Save 函数落库；签名不变或 enabled=false 时不触发。
 */
export function useAutoSaveOnChange(
  save: () => Promise<void> | void,
  signature: string,
  options: AutoSaveOnChangeOptions = {}
) {
  const { enabled = true, delay = 700 } = options
  const lastSignatureRef = useRef<string | null>(null)
  const timerRef = useRef<number | null>(null)

  useEffect(() => {
    if (!enabled) return

    if (lastSignatureRef.current === null) {
      lastSignatureRef.current = signature
      return
    }
    if (lastSignatureRef.current === signature) return

    lastSignatureRef.current = signature
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current)
      timerRef.current = null
    }

    timerRef.current = window.setTimeout(() => {
      timerRef.current = null
      if (isAutoSaving()) return
      beginAutoSave()
      void Promise.resolve(save()).finally(() => {
        endAutoSave()
      })
    }, delay)

    return () => {
      if (timerRef.current !== null) {
        window.clearTimeout(timerRef.current)
        timerRef.current = null
      }
    }
  }, [save, signature, enabled, delay])
}
