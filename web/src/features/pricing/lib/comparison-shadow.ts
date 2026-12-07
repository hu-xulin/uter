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
/**
 * 影子比对已停用：不再保留本地角标算法与 match/mismatch 判定。
 * 这里只保留比较 API 仍需使用的稳定渠道 ID 解析。
 */
export function comparisonChannelID(model: {
  channel_ids?: number[]
  channel_prices_by_id?: Record<string, unknown>
}): number | undefined {
  const first = model.channel_ids?.find((id) => Number.isInteger(id) && id > 0)
  if (first) return first
  const key = Object.keys(model.channel_prices_by_id || {}).find((id) =>
    /^\d+$/.test(id)
  )
  return key ? Number(key) : undefined
}
