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
import { useEffect, useRef, useState } from 'react'

export type HydratedEntityKey = string | number | null | undefined

export type UseHydratedValueOptions<TData, TValue> = {
  /** 实体标识。变化即重置 hydration 状态（切换渠道/模型等）。 */
  entityKey: HydratedEntityKey
  /** 服务端查询返回的数据。undefined 表示尚未拿到。 */
  data: TData | undefined
  /** 把服务端数据归一化为表单/展示值。 */
  normalize: (data: TData | undefined) => TValue
  /** 采纳数据时调用，通常是 form.reset(value) 或 setState(value)。 */
  onAdopt: (value: TValue) => void
  /** 本地是否已有未提交编辑。为 true 时拒绝采纳，保护用户输入。 */
  dirty: boolean
  /** 查询是否成功。无数据但查询成功表示"无保存基线"，仍应置位避免反复等待。 */
  querySucceeded: boolean
  /** 可选的数据校验。返回 false 的数据不采纳，避免脏数据进入表单。 */
  isValid?: (data: TData) => boolean
}

/**
 * 内容回显的统一仲裁内核。
 *
 * 规则（每个实体仅一次）：
 * 1. entityKey 变化 → 重置 hydrated 状态；
 * 2. 未查询成功 → 不动作；
 * 3. 已 hydrate 过该实体 → 不动作（refetch 不覆盖）；
 * 4. dirty 为 true → 置位锁定但不采纳（本地编辑优先，且后续 refetch
 *    不再进入仲裁；与 panel 原 lastHydratedChannelRef 的 dirty 语义等价）；
 * 5. 有数据且校验通过 → normalize 后调用 onAdopt 并置位；
 * 6. 无数据但查询成功 → 直接置位（无保存基线，保留默认值）。
 *
 * 返回是否已对该实体完成 hydration，供调用方做条件渲染/保险守卫。
 */
export function useHydratedValue<TData, TValue>({
  entityKey,
  data,
  normalize,
  onAdopt,
  dirty,
  querySucceeded,
  isValid,
}: UseHydratedValueOptions<TData, TValue>): boolean {
  const [hydrated, setHydrated] = useState(false)
  const hydratedKeyRef = useRef<HydratedEntityKey>(undefined)
  const onAdoptRef = useRef(onAdopt)
  const normalizeRef = useRef(normalize)
  const isValidRef = useRef(isValid)

  useEffect(() => {
    onAdoptRef.current = onAdopt
    normalizeRef.current = normalize
    isValidRef.current = isValid
  })

  useEffect(() => {
    if (hydratedKeyRef.current !== entityKey) {
      hydratedKeyRef.current = entityKey
      setHydrated(false)
    }
  }, [entityKey])

  useEffect(() => {
    if (entityKey == null) return
    if (!querySucceeded) return
    if (hydratedKeyRef.current !== entityKey || hydrated) return

    // 这里的 setState 是仲裁状态机的显式状态转移，而非派生状态冗余更新：
    // hydrated 必须触发一次重渲染，让返回值与 effect 内的「已处理」门禁保持
    // 同步，否则同一批数据会在下一次 refetch 时被重复仲裁。无法在渲染期派生。
    // 本地已有编辑：置位锁定但不采纳。后续 refetch 被「已 hydrate」拦下，
    // 不再反复进入仲裁；这与原手写守卫「dirty 时也置位」的行为等价。
    if (dirty) {
      // oxlint-disable-next-line react/set-state-in-effect
      setHydrated(true)
      return
    }

    if (data !== undefined) {
      if (isValidRef.current && !isValidRef.current(data)) return
      onAdoptRef.current(normalizeRef.current(data))
    }
    // 无论有无数据，查询成功即置位：无保存基线的实体沿用默认值，
    // 不应让后续 refetch 反复进入仲裁。
    // oxlint-disable-next-line react/set-state-in-effect
    setHydrated(true)
  }, [entityKey, data, dirty, querySucceeded, hydrated])

  return hydrated
}
