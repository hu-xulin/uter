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

import { getDiscountInfo } from '../lib/price'
import type { PricingModel, PricingOfficialTier } from '../types'

/**
 * 多档任务计费（百炼 official-image-2tier / bailian-video）的折扣角标。
 *
 * 这些模型的渠道价写在多档三元表达式里：
 *   tier("official-image-2tier", u("image_count") *
 *     (u("output_image_type") == "qima_output_2k" ? 0.0600600601 : 0.03003003))
 *   tier("bailian-video", u("seconds") *
 *     (u("resolution") == "720P" ? 0.0720720721 : 0.1201201201))
 * 单档正则（`u("image_count") * <数字>` / `duration * <数字>`）解析不了，
 * 卡片标题过去静默无角标，而行内价格仍算出 -20%（2026-12-03 用户反馈）。
 *
 * 角标口径（2026-12-03 用户确认）：**按价格表第一个档位**比价，不再要求
 * 各档折扣一致。但第一个档位必须按条件值匹配到同档官方价，不能按官方数组
 * 下标 0 对齐——`getTaskPricingDisplayTiers` 会重排档位（happyhorse-1.1-i2v
 * 实测 720P/1080P/480P），官方数组却是 480P/720P/1080P，同下标会得出假溢价。
 *
 * 矩阵覆盖：表达式形态 × 官方档位形态 × 比例方向 × 分组倍率 × 按秒兜底。
 */

type Case = {
  name: string
  billingExpr: string
  schema: Record<string, unknown>
  officialTiers: PricingOfficialTier[] | undefined
  groupRatio?: number
  expected: {
    ratio: number | null
    zhe: number
    hasDiscount: boolean
    markup: number | null
  }
}

const imageSchema = {
  image_count: { type: 'number', unit: 'count' },
  output_image_type: { enum: ['qima_output_1k', 'qima_output_2k'] },
}
const videoSchema = {
  resolution: { enum: ['720P', '1080P'] },
  seconds: { type: 'number', unit: 'second' },
}

const imageTiers = (oneK: number, twoK: number): PricingOfficialTier[] => [
  { label: '1k', usd: oneK, dimension: 'output_image' },
  { label: '2k', usd: twoK, dimension: 'output_image' },
]
const videoTiers = (sevenTwenty: number, tenEighty: number) => [
  { label: '720P', usd: sevenTwenty },
  { label: '1080P', usd: tenEighty },
]

const image2TierSame = 'tier("official-image-2tier", u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.0216216216 : 0.0216216216))'
const image2TierDiff = 'tier("official-image-2tier", u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.0600600601 : 0.03003003))'
const video2Tier = 'tier("bailian-video", u("seconds") * (u("resolution") == "720P" ? 0.0720720721 : 0.1201201201))'
const video3Tier = 'tier("bailian-video", u("seconds") * (u("resolution") == "480P" ? 0.0540540541 : u("resolution") == "720P" ? 0.1081081081 : 0.1441441441))'

const cases: Case[] = [
  {
    name: '同价双档图片：第一个档位 1k 八折',
    billingExpr: image2TierSame,
    schema: imageSchema,
    officialTiers: imageTiers(0.027027027027027025, 0.027027027027027025),
    expected: { ratio: 0.8, zhe: 8, hasDiscount: true, markup: null },
  },
  {
    name: '异价双档图片：第一个档位 1k 八折',
    billingExpr: image2TierDiff,
    schema: imageSchema,
    officialTiers: imageTiers(0.03753753753753754, 0.07507507507507508),
    expected: { ratio: 0.8, zhe: 8, hasDiscount: true, markup: null },
  },
  {
    name: '双档视频：第一个档位 720P 八折',
    billingExpr: video2Tier,
    schema: videoSchema,
    officialTiers: videoTiers(0.09009009009009009, 0.15015015015015015),
    expected: { ratio: 0.8, zhe: 8, hasDiscount: true, markup: null },
  },
  {
    name: '三档视频（解析顺序 720P/1080P/480P，官方顺序 480P/720P/1080P）：按第一个档位 720P 八折，不按下标错配',
    billingExpr: video3Tier,
    schema: videoSchema,
    officialTiers: [
      { label: '480P', usd: 0.06756756756756757 },
      { label: '720P', usd: 0.13513513513513514 },
      { label: '1080P', usd: 0.18018018018018017 },
    ],
    expected: { ratio: 0.8, zhe: 8, hasDiscount: true, markup: null },
  },
  {
    name: '双档图片：第一个档位持平',
    billingExpr: image2TierDiff,
    schema: imageSchema,
    officialTiers: imageTiers(0.03003003, 0.0600600601),
    expected: { ratio: 1, zhe: 10, hasDiscount: false, markup: null },
  },
  {
    name: '双档视频：第一个档位溢价 1.25',
    billingExpr: video2Tier,
    schema: videoSchema,
    officialTiers: videoTiers(0.0576576576, 0.096096096),
    expected: { ratio: 1.25, zhe: 10, hasDiscount: false, markup: 1.25 },
  },
  {
    name: '双档图片：官方只公布一档，第一个档位仍可比价',
    billingExpr: image2TierDiff,
    schema: imageSchema,
    officialTiers: imageTiers(0.03753753753753754, 0.03753753753753754).slice(0, 1),
    expected: { ratio: 0.8, zhe: 8, hasDiscount: true, markup: null },
  },
  {
    name: '双档图片：官方多一档，第一个档位仍可比价',
    billingExpr: image2TierDiff,
    schema: imageSchema,
    officialTiers: [
      ...imageTiers(0.03753753753753754, 0.07507507507507508),
      { label: '4k', usd: 0.15, dimension: 'output_image' },
    ],
    expected: { ratio: 0.8, zhe: 8, hasDiscount: true, markup: null },
  },
  {
    name: '双档图片：无官方档位 → 静默',
    billingExpr: image2TierDiff,
    schema: imageSchema,
    officialTiers: undefined,
    expected: { ratio: null, zhe: 10, hasDiscount: false, markup: null },
  },
  {
    name: '双档视频：逐档折扣不一致时仍按第一个档位出角标',
    billingExpr: video2Tier,
    schema: videoSchema,
    officialTiers: videoTiers(0.09009009009009009, 0.12012012012012012),
    expected: { ratio: 0.8, zhe: 8, hasDiscount: true, markup: null },
  },
  {
    name: '双档视频：官方档位混入 input_image 维度，按 output 侧第一个档位八折',
    billingExpr: video2Tier,
    schema: videoSchema,
    officialTiers: [
      { label: '720P', usd: 0.09009009009009009 },
      { label: '1080P', usd: 0.15015015015015015 },
      { label: 'prompt', usd: 0.5, dimension: 'input_image' },
    ],
    expected: { ratio: 0.8, zhe: 8, hasDiscount: true, markup: null },
  },
  {
    name: '双档视频：分组倍率 0.9 → 0.72',
    billingExpr: video2Tier,
    schema: videoSchema,
    officialTiers: videoTiers(0.09009009009009009, 0.15015015015015015),
    groupRatio: 0.9,
    expected: { ratio: 0.72, zhe: 7.2, hasDiscount: true, markup: null },
  },
  {
    name: '双档图片：第一个档位条件值匹配不到官方 label → 静默',
    billingExpr: image2TierDiff,
    schema: imageSchema,
    officialTiers: [
      { label: 'hd', usd: 0.03753753753753754, dimension: 'output_image' },
      { label: 'uhd', usd: 0.07507507507507508, dimension: 'output_image' },
    ],
    expected: { ratio: null, zhe: 10, hasDiscount: false, markup: null },
  },
]

function buildModel(item: Case): PricingModel {
  return {
    id: 1,
    model_name: `task-tier-${item.name}`,
    quota_type: 0,
    model_ratio: 0,
    completion_ratio: 0,
    enable_groups: ['default'],
    group_ratio: { default: item.groupRatio ?? 1 },
    billing_expr: item.billingExpr,
    billing_usage_schema: item.schema,
    channel_official_tiers: item.officialTiers,
  } as unknown as PricingModel
}

describe('multi-tier task pricing badge (first tier)', () => {
  it.each(cases)('$name', (item) => {
    const info = getDiscountInfo(buildModel(item), {}, 'default')
    if (item.expected.ratio == null) {
      expect(info.ratio).toBeNull()
    } else {
      expect(info.ratio).not.toBeNull()
      expect(info.ratio as number).toBeCloseTo(item.expected.ratio, 6)
    }
    expect(info.hasDiscount).toBe(item.expected.hasDiscount)
    expect(info.zhe).toBeCloseTo(item.expected.zhe, 6)
    expect(info.markup).toBe(item.expected.markup)
  })
})

/**
 * `quota_type=2` 且没有 billing_expr 的按秒模型（wan2.2-s2v）：售价与官方价
 * 都直接以「美元/秒」落库，只能走 channel_internal_per_second_usd。过去只认
 * 表达式系数，这类模型两边都有秒价却算不出比例。
 */
const perSecondFallbackCases = [
  {
    name: '渠道秒价 0.06006 / 官方 0.075075 → 0.8 折',
    internal: 0.0600600601,
    official: 0.07507507507507508,
    expected: 0.8,
  },
  {
    name: '渠道秒价等于官方秒价 → 持平',
    internal: 0.07507507507507508,
    official: 0.07507507507507508,
    expected: 1,
  },
  {
    name: '渠道秒价高于官方秒价 1.2 倍 → 溢价',
    internal: 0.09009009009009009,
    official: 0.07507507507507508,
    expected: 1.2,
  },
]

describe('per-second channel sale price fallback', () => {
  it.each(perSecondFallbackCases)('$name', (item) => {
    const model = {
      id: 2,
      model_name: 'wan2.2-s2v',
      quota_type: 2,
      model_ratio: 0,
      completion_ratio: 0,
      enable_groups: ['default'],
      group_ratio: { default: 1 },
      billing_expr: '',
      channel_internal_per_second_usd: item.internal,
      channel_official_per_second_usd: item.official,
    } as unknown as PricingModel
    const info = getDiscountInfo(model, {}, 'default')
    expect(info.ratio).not.toBeNull()
    expect(info.ratio as number).toBeCloseTo(item.expected, 6)
    if (item.expected < 1) {
      expect(info.hasDiscount).toBe(true)
      expect(info.markup).toBeNull()
    } else if (item.expected === 1) {
      expect(info.hasDiscount).toBe(false)
      expect(info.markup).toBeNull()
    } else {
      expect(info.hasDiscount).toBe(false)
      expect(info.markup).toBeCloseTo(item.expected, 2)
    }
  })

  it('缺少官方秒价时不凭空造比例', () => {
    const model = {
      id: 3,
      model_name: 'wan2.2-s2v',
      quota_type: 2,
      model_ratio: 0,
      completion_ratio: 0,
      enable_groups: ['default'],
      group_ratio: { default: 1 },
      billing_expr: '',
      channel_internal_per_second_usd: 0.0600600601,
    } as unknown as PricingModel
    const info = getDiscountInfo(model, {}, 'default')
    expect(info.ratio).toBeNull()
    expect(info.hasDiscount).toBe(false)
    expect(info.markup).toBeNull()
  })
})

/**
 * 一档里出现多个计价单位（图片单价 + 输入图单价）时不得猜维度：这条表达式
 * 属于「按张单价 + 附加费」的复合形态，统一折扣无从定义，必须静默。
 */
describe('composite task expression stays silent', () => {
  it('图片单价与输入图单价并存时不产生角标', () => {
    const model = {
      id: 4,
      model_name: 'qwen-image-3.0-pro-composite',
      quota_type: 0,
      // 渠道行的真实售价在表达式里，model_ratio 为 0（不是全局兜底 37.5）。
      model_ratio: 0,
      completion_ratio: 0,
      enable_groups: ['default'],
      group_ratio: { default: 1 },
      billing_expr:
        'tier("qwen-image-3-pro", u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.074962518741 : 0.03748125937) + u("input_image_count") * 0.00299850075)',
      billing_usage_schema: {
        image_count: { type: 'number', unit: 'count' },
        input_image_count: { type: 'number', unit: 'count' },
        output_image_type: { enum: ['qima_output_1k', 'qima_output_2k'] },
      },
      channel_official_tiers: imageTiers(0.03753753753753754, 0.07507507507507508),
    } as unknown as PricingModel
    const info = getDiscountInfo(
      model,
      {
        'qwen-image-3.0-pro-composite': {
          model_ratio: 0.0015015015015015015,
          official_price_per_image: 0.003003003003003003,
        },
      },
      'default'
    )
    expect(info.ratio).toBeNull()
    expect(info.markup).toBeNull()
  })
})
