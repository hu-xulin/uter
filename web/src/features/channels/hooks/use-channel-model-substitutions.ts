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
import type { ModelSubstitution } from '../api'

/**
 * 「被替换」已不再作为模型标注或可选性判断依据。Claude-Basic / Claude-Pro
 * 允许在模型不可用时由同渠道其他模型替代，替换事实只进入运行审计。
 *
 * 保留这个 hook 是为了不破坏旧调用点的导入契约；它不再发起任何网络请求，
 * 因此也不会让渠道/监控表单因为历史替换记录而禁用模型。
 */
export function useChannelModelSubstitutions(
  _channelId: number | null | undefined,
  _enabled = true
) {
  const substitutions: ModelSubstitution[] = []
  const substitutionMap: Record<string, string> = {}
  return { substitutions, substitutionMap }
}
