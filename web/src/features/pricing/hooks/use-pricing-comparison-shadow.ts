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
import { useEffect } from 'react'

import type { PricingModel } from '../types'

/**
 * 影子比对已停用。官方价、渠道价、优特价与所有倍率展示现在统一由后端
 * 比较 API 产出；前端不再保留本地角标算法。
 *
 * 保留此入口只为兼容既有调用与测试签名；它不发起请求、不修改展示状态。
 */
export function usePricingComparisonShadow(
  models: PricingModel[],
  officialPrices: Record<string, Record<string, number>>,
  group: string,
  enabled: boolean = true
): void {
  useEffect(() => {
    void models
    void officialPrices
    void group
    void enabled
  }, [models, officialPrices, group, enabled])
}
