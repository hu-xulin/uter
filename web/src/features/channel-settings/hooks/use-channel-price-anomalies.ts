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

import { getChannelModelPricing } from '../api'
import { modelPriceAnomalies } from '../lib'

/**
 * 读取某渠道已被价格同步确认为"无官方价/无渠道价"的模型标注。
 * 只读，不触发同步、不消耗 token；草稿渠道（无 id）返回空集合。
 * 这是上游模型选择唯一仍参与可选性判断的标注来源；替换事实只进入审计。
 */
export function useChannelPriceAnomalies(
  channelId: number | null | undefined,
  enabled = true,
  modelMapping?: string
): Record<string, string[]> {
  const { data } = useQuery({
    queryKey: ['channel-setting-channel-price-anomalies', channelId ?? 0],
    queryFn: () => getChannelModelPricing(channelId ?? 0),
    enabled: enabled && channelId != null && channelId > 0,
    retry: false,
    meta: { errorToast: false },
  })

  return useMemo(
    () => modelPriceAnomalies(data?.data?.items ?? [], modelMapping),
    [data, modelMapping]
  )
}
