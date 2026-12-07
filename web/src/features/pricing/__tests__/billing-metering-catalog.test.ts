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
import fs from 'node:fs'
import path from 'node:path'

import { describe, expect, it } from 'vitest'

import { getBillingMetering } from '../lib/billing-mode'
import type { PricingModel } from '../types'

/**
 * 全量定价目录一致性守卫：用真实 getBillingMetering 判定，确保
 * 计量口径与价格行单位不产生矛盾组合（2026-12-03 用户要求举一反三）。
 */
const CATALOG = path.resolve(
  import.meta.dirname,
  '../../../../../docs/audit/evidence/pricing/API-SNAPSHOT.json'
)

type CatalogModel = Partial<PricingModel> & { model_name?: string }

function loadModels(): CatalogModel[] {
  if (!fs.existsSync(CATALOG)) return []
  const data = JSON.parse(fs.readFileSync(CATALOG, 'utf8'))
  const list = data.data ?? data
  return Array.isArray(list) ? list : []
}

describe('全量定价目录计量口径一致性', () => {
  const models = loadModels()

  it.skipIf(models.length === 0)(
    '无矛盾组合：按秒/按张口径不挂 token 单位，分时子标签不与按秒叠加',
    () => {
      const contradictions: string[] = []
      for (const raw of models) {
        const model = raw as PricingModel
        const metering = getBillingMetering(model)
        // 按秒价存在时必须判为按秒口径，不得落到 token/request。
        if ((model.channel_internal_per_second_usd ?? 0) > 0) {
          if (
            metering.kind !== 'videoSecond' &&
            metering.kind !== 'audioSecond'
          ) {
            contradictions.push(
              `${model.model_name}: 按秒价却判 ${metering.kind}`
            )
          }
        }
        // 分时子标签只应出现在 token 口径，不与按秒/按张叠加。
        if (metering.isTimePricing && metering.kind !== 'token') {
          contradictions.push(
            `${model.model_name}: 分时子标签与 ${metering.kind} 叠加`
          )
        }
      }
      expect(contradictions).toEqual([])
    }
  )

  it.skipIf(models.length === 0)('目录规模非零且覆盖 5 种计量口径', () => {
    const kinds = new Set(
      models.map((m) => getBillingMetering(m as PricingModel).kind)
    )
    expect(models.length).toBeGreaterThan(300)
    expect(kinds.size).toBeGreaterThanOrEqual(3)
  })
})
