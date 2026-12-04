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
import { describe, expect, it } from 'vitest'

import { QUOTA_TYPES } from '../constants'
import { getBillingMetering } from '../lib/billing-mode'
import { filterByQuotaType } from '../lib/filters'
import type { PricingModel } from '../types'

/**
 * 卡片计费徽标与侧栏「定价类型」分类必须口径一致（2026-12-03 用户反馈）。
 *
 * 用户看到的 bug：doubao-seedance-* 卡片写「按量收费」却被归到「任务计费」；
 * wan2.2-s2v-detect 卡片写「按张收费」却被归到「按量计费」。根因是旧实现里
 * 徽标与分类各用一套判定。二者现已统一到 getBillingMetering。本用例用真实
 * API 数据形态交叉锁定：模型被徽标判成某口径，就必须出现在同名分类筛选结果里，
 * 且不得出现在任何其他口径。
 */
function makeModel(overrides: Partial<PricingModel>): PricingModel {
  return {
    id: 1,
    model_name: 'test-model',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 1,
    model_price: 0,
    enable_groups: ['default'],
    ...overrides,
  } as unknown as PricingModel
}

/** 真实 API 快照：视频生成模型，schema 仅声明式 token 维度，按 /1M Tokens 计价。 */
const seedance25 = makeModel({
  id: 1,
  model_name: 'doubao-seedance-2-5-260628',
  model_ratio: 4.9875,
  category: 'video',
  billing_usage_schema: {
    resolution: { enum: ['480p', '720p', '1080p'] },
    tokens: { type: 'number', unit: 'token' },
    video_input: { enum: ['none', 'video'] },
  },
})

const seedance20 = makeModel({
  id: 2,
  model_name: 'doubao-seedance-2-0-260128',
  model_ratio: 3.46275,
  category: 'video',
  billing_usage_schema: {
    resolution: { enum: ['480p', '720p', '1080p', '4k'] },
    tokens: { type: 'number', unit: 'token' },
    video_input: { enum: ['none', 'video'] },
  },
})

/** 真实 API 快照：无 schema，tiered_expr 以 image_count 计价，按张收费。 */
const wanDetect = makeModel({
  id: 3,
  model_name: 'wan2.2-s2v-detect',
  model_ratio: 0,
  category: 'chat',
  billing_mode: 'tiered_expr',
  billing_expr: 'tier("official-image", u("image_count") * 0.0004804805)',
})

/** 真实 API 快照：分时收费模型，billing_expr 按峰谷时段分档。 */
const timeTieredModel = makeModel({
  id: 4,
  model_name: 'gemini-4-carbon',
  model_ratio: 1,
  category: 'chat',
  billing_mode: 'tiered_expr',
  billing_expr:
    'hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? tier("peak", p * 3) : tier("off_peak", p * 1.5)',
})

const ALL_KINDS = ['token', 'request', 'image', 'videoSecond', 'audioSecond']

/** 徽标判定与分类筛选结果必须互斥且完备：只在自己那一类出现。 */
function expectBadgeMatchesFilter(model: PricingModel, kind: string) {
  const badge = getBillingMetering(model).kind
  expect(badge).toBe(kind)
  for (const candidate of ALL_KINDS) {
    const inCategory = filterByQuotaType([model], candidate).length === 1
    expect(inCategory, `${model.model_name} 分类 ${candidate}`).toBe(
      candidate === kind
    )
  }
  // 旧「任务计费」聚合桶不得吞进按量(token)模型；按张模型仍归任务并集。
  const inTask = filterByQuotaType([model], QUOTA_TYPES.TASK).length === 1
  expect(inTask).toBe(
    kind === 'image' || kind === 'videoSecond' || kind === 'audioSecond'
  )
}

describe('卡片徽标与定价分类口径一致（用户反馈回归）', () => {
  it('doubao-seedance-2-5-260628：按量收费 ↔ 按量计费分类，不再进任务计费', () => {
    expectBadgeMatchesFilter(seedance25, 'token')
  })

  it('doubao-seedance-2-0-260128：按量收费 ↔ 按量计费分类，不再进任务计费', () => {
    expectBadgeMatchesFilter(seedance20, 'token')
  })

  it('wan2.2-s2v-detect：按张收费 ↔ 按张计费分类，不再进按量计费', () => {
    expectBadgeMatchesFilter(wanDetect, 'image')
  })

  it('gemini-4-carbon：分时收费 ↔ 分时收费分类，且不再进按量收费', () => {
    const metering = getBillingMetering(timeTieredModel)
    // 徽标显示「分时收费」，计量口径仍是 token（单位后缀 / 1M Tokens）。
    expect(metering).toEqual({ kind: 'token', isTimePricing: true })
    expect(
      filterByQuotaType([timeTieredModel], QUOTA_TYPES.TIME_TIERED)
    ).toHaveLength(1)
    // 互斥：分时模型不得再计入按量收费。
    expect(
      filterByQuotaType([timeTieredModel], QUOTA_TYPES.TOKEN)
    ).toHaveLength(0)
    // 其他计量口径分类同样不得命中。
    for (const candidate of ['request', 'image', 'second', 'task']) {
      expect(
        filterByQuotaType([timeTieredModel], candidate),
        `分时模型误入 ${candidate}`
      ).toHaveLength(0)
    }
  })
})
