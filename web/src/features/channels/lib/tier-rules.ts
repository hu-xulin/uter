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
import type { BatchTierRuleConfig } from '../api'

/**
 * parseTierRules 在预览请求发出前完成结构校验：拒绝非数组、非对象条目、
 * 非字符串 selector、非法/非有限倍率、非法逐维倍率及规范化后重复的选择器。
 * 模式合法性、倍率范围、discount_plus 限制和真实档位冲突仍由 Go 后端裁决。
 */
export function parseTierRules(
  raw: string
): BatchTierRuleConfig[] | undefined {
  const text = raw.trim()
  if (!text) return undefined

  const parsed: unknown = JSON.parse(text)
  if (!Array.isArray(parsed)) {
    throw new Error('Tier rules must be a JSON array.')
  }

  const seen = new Set<string>()

  return parsed.map((entry, index) => {
    if (entry === null || typeof entry !== 'object' || Array.isArray(entry)) {
      throw new Error(`Tier rule ${index + 1} must be an object.`)
    }

    const item = entry as Record<string, unknown>

    const rangeName = item.range_name === undefined ? '' : item.range_name
    const timeBand = item.time_band === undefined ? '' : item.time_band

    if (typeof rangeName !== 'string' || typeof timeBand !== 'string') {
      throw new Error(`Tier rule ${index + 1} selectors must be strings.`)
    }

    if (typeof item.mode !== 'string' || item.mode.trim() === '') {
      throw new Error(`Tier rule ${index + 1} mode is required.`)
    }

    if (typeof item.value !== 'number' || !Number.isFinite(item.value)) {
      throw new Error(`Tier rule ${index + 1} value must be a finite number.`)
    }

    const normalizedRange = rangeName.trim().toLowerCase()
    const normalizedTimeBand = timeBand.trim().toLowerCase()
    const key = `${normalizedRange}\u0000${normalizedTimeBand}`

    if (seen.has(key)) {
      throw new Error(`Duplicate tier rule selector at row ${index + 1}.`)
    }
    seen.add(key)

    let dimensionValues: Record<string, number> | undefined

    if (item.dimension_values !== undefined) {
      if (
        item.dimension_values === null ||
        typeof item.dimension_values !== 'object' ||
        Array.isArray(item.dimension_values)
      ) {
        throw new Error(
          `Tier rule ${index + 1} dimension_values must be an object.`
        )
      }

      dimensionValues = {}
      for (const [dimension, value] of Object.entries(
        item.dimension_values as Record<string, unknown>
      )) {
        if (
          dimension.trim() === '' ||
          typeof value !== 'number' ||
          !Number.isFinite(value)
        ) {
          throw new Error(
            `Tier rule ${index + 1} has an invalid dimension value.`
          )
        }
        dimensionValues[dimension] = value
      }
    }

    return {
      range_name: normalizedRange || undefined,
      time_band: normalizedTimeBand || undefined,
      mode: item.mode.trim(),
      value: item.value,
      dimension_values: dimensionValues,
    }
  })
}
