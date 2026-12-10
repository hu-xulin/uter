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
import { useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'

import { fetchChannelModelSubstitutions } from '../api'
import { normalizeModelName } from '../lib'

/**
 * 读取某渠道已被真实网关计费流量证实的模型替换事实。只读，不发起上游探测，
 * 因此不会消耗 token；草稿渠道（无 id）返回空集合。
 *
 * 替换事实是「被替换」标注的唯一来源：对外品牌渠道（1001/1002/1003/1004/1005）据此
 * 在获取模型步骤禁选该模型，自动更新排除，定价页不展示。
 */
export function useChannelModelSubstitutions(
  channelId: number | null | undefined,
  enabled = true
) {
  const { data: substitutions = [] } = useQuery({
    queryKey: ['channel-setting-channel-model-substitutions', channelId ?? 0],
    queryFn: () => fetchChannelModelSubstitutions(channelId ?? 0),
    enabled: enabled && channelId != null && channelId > 0,
    retry: false,
    meta: { errorToast: false },
  })

  const substitutionMap = useMemo(() => {
    const map: Record<string, string> = {}
    for (const item of substitutions) {
      const key = normalizeModelName(item.requested_model)
      if (key && item.returned_model) map[key] = item.returned_model
    }
    return map
  }, [substitutions])

  return { substitutions, substitutionMap }
}
