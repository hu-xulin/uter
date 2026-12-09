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

import { applyChannelView } from '../lib/channel-view'
import type { PricingModel } from '../types'

const ALL = 'all'

function model(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'text-model',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 2,
    enable_groups: ['default'],
    channels: ['阿里百炼', '优特渠道'],
    ...overrides,
  }
}

describe('applyChannelView', () => {
  it('keeps the aggregated view when no channel is selected', () => {
    const input = [model()]
    const result = applyChannelView(input, ALL, {}, ALL)
    expect(result.models).toBe(input)
  })

  it('uses the selected channel token price, cache and audio ratios', () => {
    const input = [
      model({
        channel_prices: {
          阿里百炼: {
            name: '阿里百炼',
            quota_type: 0,
            model_ratio: 0.15,
            completion_ratio: 5,
            cache_ratio: 0.1,
            audio_ratio: 8,
            audio_completion_ratio: 4,
            official_model_ratio: 0.25,
            official_completion_ratio: 5,
            official_cache_ratio: 0.1,
            official_verified: true,
            official_verification_status: 'VERIFIED',
            official_freshness_state: 'CURRENT_VERIFIED',
          },
        },
      }),
    ]
    const result = applyChannelView(input, '阿里百炼', {}, ALL)
    const viewed = result.models[0]
    expect(viewed.model_ratio).toBe(0.15)
    expect(viewed.completion_ratio).toBe(5)
    expect(viewed.cache_ratio).toBe(0.1)
    expect(viewed.audio_ratio).toBe(8)
    expect(viewed.audio_completion_ratio).toBe(4)
    expect(viewed.channel_prices).toBeUndefined()
    expect(result.officialPrices['text-model']).toMatchObject({
      model_ratio: 0.25,
      completion_ratio: 5,
    })
  })

  it('keeps a channel tiered expression but the global official basis', () => {
    const expr =
      'len <= 131072 ? tier("short", p * 1 + c * 2) : tier("long", p * 3)'
    const input = [
      model({
        billing_expr: 'global expression',
        billing_mode: 'tiered_expr',
        channel_prices: {
          阿里百炼: {
            name: '阿里百炼',
            quota_type: 0,
            billing_mode: 'tiered_expr',
            billing_expr: expr,
            // 渠道官方行与全局 $9 不同基准：不得覆盖角标分母。
            official_model_ratio: 1,
            official_completion_ratio: 2,
            official_cache_ratio: 0.1,
            official_create_cache_ratio: 0.5,
            official_verified: true,
            official_verification_status: 'VERIFIED',
            official_freshness_state: 'CURRENT_VERIFIED',
          },
        },
      }),
    ]
    const result = applyChannelView(
      input,
      '阿里百炼',
      { 'text-model': { model_ratio: 9, completion_ratio: 18 } },
      ALL
    )
    expect(result.models[0].billing_expr).toBe(expr)
    expect(result.models[0].quota_type).toBe(0)
    expect(result.models[0].billing_mode).toBe('tiered_expr')
    expect(result.models[0].model_ratio).toBe(0)
    // 销售表达式跟渠道走；官方价仍由全局唯一基准提供。
    expect(result.officialPrices['text-model']).toEqual({
      model_ratio: 9,
      completion_ratio: 18,
    })
  })

  it('shows a per-second channel price and its official basis', () => {
    const input = [
      model({
        quota_type: 1,
        model_price: 99,
        channel_prices: {
          阿里百炼: {
            name: '阿里百炼',
            quota_type: 2,
            per_second_usd: 0.05,
            official_per_second_usd: 0.08,
            official_verified: true,
            official_verification_status: 'VERIFIED',
            official_freshness_state: 'CURRENT_VERIFIED',
          },
        },
      }),
    ]
    const result = applyChannelView(input, '阿里百炼', {}, ALL)
    expect(result.models[0].quota_type).toBe(2)
    expect(result.models[0].model_price).toBe(0)
    expect(result.models[0].model_ratio).toBe(0)
    expect(result.models[0].channel_internal_per_second_usd).toBe(0.05)
    expect(result.officialPrices['text-model']).toEqual({
      official_price_per_second: 0.08,
    })
  })

  it('keeps global token dimensions that the channel row does not carry', () => {
    // 回归：gemini-4-neon 全局有 audio_ratio=1（Audio Input 维度），但渠道价格行
    // 只带 token/cache 价。计费侧在渠道维度缺失时回落到全局 ratio，卡片过去却
    // 把 audio_ratio 覆盖成 undefined，导致 Audio Input 维度整列消失。
    const input = [
      model({
        model_name: 'gemini-4-neon',
        audio_ratio: 1,
        cache_ratio: 0.05,
        create_cache_ratio: 1.25,
        channel_prices: {
          '优特-精选': {
            name: '优特-精选',
            quota_type: 0,
            model_ratio: 1.05,
            completion_ratio: 5,
            cache_ratio: 0.05,
            create_cache_ratio: 1.25,
            // 渠道行没有 audio_ratio —— 必须保留全局值
          },
        },
      }),
    ]
    const result = applyChannelView(input, '优特-精选', {}, ALL)
    const viewed = result.models[0]
    expect(viewed.audio_ratio).toBe(1)
    expect(viewed.cache_ratio).toBe(0.05)
    expect(viewed.create_cache_ratio).toBe(1.25)
  })

  it('fills only missing global dimensions from a same-basis channel row', () => {
    // 回归：gemini-3.6-flash 全局官方价有 create_cache_ratio，但渠道官方条目
    // 只带 model/completion/cache 价。只有同基准行才能补缺失维度，且不得覆盖
    // 全局已有的 create_cache_ratio；过去用 `?? 0` 填充会让 Cache Write 消失。
    const globalOfficial = {
      'gemini-3.6-flash': {
        model_ratio: 0.1875,
        completion_ratio: 5,
        cache_ratio: 0.1,
        create_cache_ratio: 0.0555,
      },
    }
    const input = [
      model({
        model_name: 'gemini-3.6-flash',
        channel_prices: {
          '优特-精选': {
            name: '优特-精选',
            quota_type: 0,
            model_ratio: 0.2625,
            completion_ratio: 5,
            cache_ratio: 0.1,
            // 与全局同基准，才允许补 cache_ratio；仍有 create_cache 留给全局。
            official_model_ratio: 0.1875,
            official_completion_ratio: 5,
            official_cache_ratio: 0.1,
            official_verified: true,
            official_verification_status: 'VERIFIED',
            official_freshness_state: 'CURRENT_VERIFIED',
          },
        },
      }),
    ]
    const result = applyChannelView(input, '优特-精选', globalOfficial, ALL)
    expect(result.officialPrices['gemini-3.6-flash']).toMatchObject({
      model_ratio: 0.1875,
      completion_ratio: 5,
      cache_ratio: 0.1,
      create_cache_ratio: 0.0555,
    })
  })

  it('marks a channel model without any price row as missing', () => {
    const result = applyChannelView([model()], '阿里百炼', {}, ALL)
    expect(result.models[0].channel_pricing_status).toBe('missing')
    expect(result.models[0].model_ratio).toBe(1)
  })

  it('surfaces a review-only row without pretending the global price is the channel price', () => {
    const input = [
      model({
        channel_prices: {
          阿里百炼: {
            name: '阿里百炼',
            quota_type: -1,
            status: 'needs_review',
            official_model_ratio: 3,
            official_completion_ratio: 2,
            official_verified: true,
            official_verification_status: 'VERIFIED',
            official_freshness_state: 'CURRENT_VERIFIED',
          },
        },
      }),
    ]
    const result = applyChannelView(input, '阿里百炼', {}, ALL)
    expect(result.models[0].channel_pricing_status).toBe('needs_review')
    expect(result.officialPrices['text-model']).toMatchObject({
      model_ratio: 3,
      completion_ratio: 2,
    })
  })
})

it('keeps the catalogue official price when a channel row has no official basis', () => {
  const input = [
    model({
      channel_prices: {
        阿里百炼: {
          name: '阿里百炼',
          quota_type: -1,
          status: 'needs_review',
        },
      },
    }),
  ]
  const preset = { 'text-model': { model_ratio: 1.5, completion_ratio: 3 } }
  const result = applyChannelView(input, '阿里百炼', preset, ALL)
  expect(result.officialPrices['text-model']).toEqual(preset['text-model'])
})

it('fills a missing visual dimension only from a verified same-basis row', () => {
  // gemini-nano-banana-2.1 / gemini-3.1-flash-image publish img_o in the tiered
  // expression. The preset catalogue has no image_output_ratio, so a verified
  // channel row with the SAME official basis may fill it. A different-basis
  // row must not graft its visual ratio onto the global denominator.
  const input = [
    model({
      model_name: 'gemini-nano-banana-2.1',
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("base", p * 0.75 + c * 3.75 + img_o * 15)',
      channel_prices: {
        优特精选: {
          name: '优特精选',
          quota_type: 0,
          billing_mode: 'tiered_expr',
          billing_expr: 'tier("base", p * 0.75 + c * 3.75 + img_o * 15)',
          official_model_ratio: 0.375,
          official_completion_ratio: 5,
          official_image_output_ratio: 20,
          official_verified: true,
          official_verification_status: 'VERIFIED',
          official_freshness_state: 'CURRENT_VERIFIED',
        },
      },
    }),
  ]
  const preset = {
    'gemini-nano-banana-2.1': { model_ratio: 0.375, completion_ratio: 5 },
  }
  const result = applyChannelView(input, '优特精选', preset, ALL)
  expect(result.officialPrices['gemini-nano-banana-2.1']).toMatchObject({
    model_ratio: 0.375,
    completion_ratio: 5,
    image_output_ratio: 20,
  })
})

it('does not let a different-basis channel row override the global preset basis', () => {
  // 官方价全局唯一：切换渠道只应改变销售价。即便渠道行携带更低的官方倍率
  // 和视觉维度，只要与全局价不同基准，就不能改变角标分母或补进视觉维度。
  const input = [
    model({
      channel_prices: {
        阿里百炼: {
          name: '阿里百炼',
          quota_type: 0,
          model_ratio: 0.2,
          official_model_ratio: 0.25,
          official_image_output_ratio: 8,
          official_verified: true,
          official_verification_status: 'VERIFIED',
          official_freshness_state: 'CURRENT_VERIFIED',
        },
      },
    }),
  ]
  const preset = {
    'text-model': { model_ratio: 1.5, image_output_ratio: 40 },
  }
  const result = applyChannelView(input, '阿里百炼', preset, ALL)
  expect(result.models[0].model_ratio).toBe(0.2)
  expect(result.officialPrices['text-model']).toEqual({
    model_ratio: 1.5,
    image_output_ratio: 40,
  })
})

it('does not fill global official dimensions from an unverified channel row', () => {
  const input = [
    model({
      channel_prices: {
        优特精选: {
          name: '优特精选',
          quota_type: 0,
          official_model_ratio: 1.5,
          official_cache_ratio: 0.5,
          official_verified: false,
        },
      },
    }),
  ]
  const preset = { 'text-model': { model_ratio: 1.5 } }
  const result = applyChannelView(input, '优特精选', preset, ALL)
  expect(result.officialPrices['text-model']).toEqual({ model_ratio: 1.5 })
})

it('does not let Bailian help-center quotes seed a third-party official price', () => {
  const input = [
    model({
      model_name: 'gpt-4o',
      channel_prices: {
        阿里百炼: {
          name: '阿里百炼',
          quota_type: 0,
          official_model_ratio: 0.5,
          official_verified: true,
          official_verification_status: 'VERIFIED',
          official_freshness_state: 'CURRENT_VERIFIED',
          official_source:
            'https://help.aliyun.com/zh/model-studio/model-pricing',
        },
      },
    }),
  ]
  const result = applyChannelView(input, '阿里百炼', {}, ALL)
  expect(result.officialPrices['gpt-4o']).toBeUndefined()
})

it('keeps Bailian help-center prices as official for Alibaba-owned models', () => {
  const input = [
    model({
      model_name: 'qwen3-max',
      channel_prices: {
        阿里百炼: {
          name: 'qwen',
          quota_type: 0,
          official_model_ratio: 0.5,
          official_verified: true,
          official_verification_status: 'VERIFIED',
          official_freshness_state: 'CURRENT_VERIFIED',
          official_source:
            'https://help.aliyun.com/zh/model-studio/model-pricing',
        },
      },
    }),
  ]
  const result = applyChannelView(input, '阿里百炼', {}, ALL)
  expect(result.officialPrices['qwen3-max']).toEqual({ model_ratio: 0.5 })
})

it('maps a verified per-image official basis to both card and table keys', () => {
  const input = [
    model({
      channel_prices: {
        阿里百炼: {
          name: '阿里百炼',
          quota_type: 1,
          model_price: 0.00045,
          official_model_price: 0.0006,
          official_unit: 'per_image',
          official_verified: true,
          official_verification_status: 'VERIFIED',
          official_freshness_state: 'CURRENT_VERIFIED',
        },
      },
    }),
  ]
  const result = applyChannelView(input, '阿里百炼', {}, ALL)
  expect(result.officialPrices['text-model']).toEqual({
    model_price: 0.0006,
    official_price_per_image: 0.0006,
  })
})

// Regression: wan3.0-video / wan3.0-video-prime (2026-12-02). The plaza card
// mixes two different channel rows after filtering. The top-level card keeps
// the cheapest comparable channel (优特-精选 / Uter-Router, id 1402) whose
// normalized_pricing carries only a single `base` official tier, while the
// 优特-百炼 row (id 1403) carries the authoritative three resolution tiers.
// When the visitor filters to 优特-百炼, applyChannelPrice replaces the sale
// billing_expr with 1403's three-tier expression but leaves the top-level
// channel_official_tiers (1402 base) and channel_official_per_second_usd
// untouched. Result: the card shows 1403's Uter prices (480P $0.053973) next
// to 1402's single base official ($0.134328) and a bogus x1.61 markup. The
// official basis must travel with the selected channel row, exactly like the
// sale price and the token/visual official ratios already do.
describe('applyChannelView official tiers follow the selected channel', () => {
  const makeVideoModel = (): PricingModel =>
    model({
      model_name: 'wan3.0-video-prime',
      billing_mode: 'tiered_expr',
      // Top-level (cheapest) row: Uter-Router, single base official tier.
      channel_official_per_second_usd: 0.1343284,
      channel_official_tiers: [{ label: 'base', usd: 0.1343284 }],
      billing_expr: 'tier("480p", u("seconds") * 0.04701494)',
      channel_prices_by_id: {
        '1403': {
          channel_id: 1403,
          name: '优特-百炼',
          quota_type: 0,
          status: 'configured',
          billing_mode: 'tiered_expr',
          billing_expr: 'tier("480p", u("seconds") * 0.0539730135)',
          // Authoritative official three resolution tiers of this row.
          official_per_second_usd: 0.06736526946107785,
          official_verified: true,
          official_verification_status: 'VERIFIED',
          official_freshness_state: 'CURRENT_VERIFIED',
          official_tiers: [
            { label: '480P', usd: 0.06736526946107785 },
            { label: '720P', usd: 0.1347305389221557 },
            { label: '1080P', usd: 0.2694610778443114 },
          ],
        },
      },
    })

  it('replaces the top-level single base official tier with the selected channel three-tier basis', () => {
    const result = applyChannelView([makeVideoModel()], '1403', {}, ALL, {
      '优特-百炼': 1403,
    })
    const viewed = result.models[0]
    expect(viewed.billing_expr).toContain('0.0539730135')
    expect(viewed.channel_official_per_second_usd).toBeCloseTo(
      0.06736526946107785,
      10
    )
    expect(viewed.channel_official_tiers).toEqual([
      { label: '480P', usd: 0.06736526946107785 },
      { label: '720P', usd: 0.1347305389221557 },
      { label: '1080P', usd: 0.2694610778443114 },
    ])
  })

  it('drops a stale single base official basis when the selected channel has no official tier', () => {
    // Fail-closed mirror: a channel row with no official quote must not inherit
    // an unrelated channel's base price just because it was the top-level row.
    const input = [
      model({
        channel_official_per_second_usd: 0.1343284,
        channel_official_tiers: [{ label: 'base', usd: 0.1343284 }],
        channel_prices_by_id: {
          '1404': {
            channel_id: 1404,
            name: '无官方价渠道',
            quota_type: 0,
            status: 'configured',
            billing_mode: 'tiered_expr',
            billing_expr: 'tier("base", u("seconds") * 0.05)',
          },
        },
      }),
    ]
    const result = applyChannelView(input, '1404', {}, ALL, {
      无官方价渠道: 1404,
    })
    const viewed = result.models[0]
    expect(viewed.channel_official_tiers).toBeUndefined()
    expect(viewed.channel_official_per_second_usd).toBeUndefined()
  })
})

describe('filtered channel discount badge uses the same-row official basis', () => {
  it('shows a -20% discount (not a bogus x1.61 markup) after filtering to the Bailian row', () => {
    // End-to-end for the 2026-12-02 report. Before the fix, filtering to
    // 优特-百炼 (1403) replaced the Uter expression with its 0.8× sale prices
    // but kept the top-level Uter-Router (1402) single base official price
    // ($0.134328). getDiscountInfo then compared the 720P-tier Uter price
    // ($0.107946) against that unrelated base and rendered an x1.61 markup.
    // After applyChannelView binds 1403's own official basis, the comparison
    // is same-row: 0.107946 / 0.134730 = 0.80 -> -20% discount.
    const input = [
      model({
        model_name: 'wan3.0-video-prime',
        billing_mode: 'tiered_expr',
        channel_official_per_second_usd: 0.1343284,
        channel_official_tiers: [{ label: 'base', usd: 0.1343284 }],
        billing_expr:
          'tier("1080p", (duration > 0 ? duration : 5) * 0.18805969) : tier("480p", (duration > 0 ? duration : 5) * 0.04701494) : tier("720p", (duration > 0 ? duration : 5) * 0.09402988)',
        channel_prices_by_id: {
          '1403': {
            channel_id: 1403,
            name: '优特-百炼',
            quota_type: 0,
            status: 'configured',
            billing_mode: 'tiered_expr',
            billing_expr:
              'tier("1080p", (duration > 0 ? duration : 5) * 0.215892054) : tier("480p", (duration > 0 ? duration : 5) * 0.0539730135) : tier("720p", (duration > 0 ? duration : 5) * 0.107946027)',
            official_per_second_usd: 0.06736526946107785,
            official_verified: true,
            official_verification_status: 'VERIFIED',
            official_freshness_state: 'CURRENT_VERIFIED',
            official_tiers: [
              { label: '480P', usd: 0.06736526946107785 },
              { label: '720P', usd: 0.1347305389221557 },
              { label: '1080P', usd: 0.2694610778443114 },
            ],
          },
        },
      }),
    ]
    const result = applyChannelView(input, '1403', {}, ALL, {
      '优特-百炼': 1403,
    })
    const viewed = result.models[0]
    // Both sides now come from row 1403: 720P-tier Uter price / 720P official.
    const uterPerSecond = 0.107946027 // last duration term of 1403 expression
    const officialPerSecond = viewed.channel_official_tiers?.[1].usd ?? 0 // 720P
    expect(officialPerSecond).toBeCloseTo(0.1347305389221557, 10)
    const ratio = uterPerSecond / officialPerSecond
    expect(ratio).toBeGreaterThan(0.79)
    expect(ratio).toBeLessThan(0.81)
    expect(Math.round((1 - ratio) * 100)).toBe(20)
  })
})

describe('official basis stays identical across channels', () => {
  const globalOfficial = {
    'shared-model': { model_ratio: 2, completion_ratio: 2 },
  }
  const input = [
    model({
      model_name: 'shared-model',
      channel_prices_by_id: {
        '101': {
          channel_id: 101,
          name: 'GPT-Pro',
          quota_type: 0,
          model_ratio: 1.9,
          official_model_ratio: 0.5,
          official_verified: true,
          official_verification_status: 'VERIFIED',
          official_freshness_state: 'CURRENT_VERIFIED',
        },
        '1402': {
          channel_id: 1402,
          name: '优特-精选',
          quota_type: 0,
          model_ratio: 1.8,
          official_model_ratio: 1,
          official_verified: true,
          official_verification_status: 'VERIFIED',
          official_freshness_state: 'CURRENT_VERIFIED',
        },
        '1403': {
          channel_id: 1403,
          name: '优特-百炼',
          quota_type: 0,
          model_ratio: 1.6,
          official_model_ratio: 2.2,
          official_verified: true,
          official_verification_status: 'VERIFIED',
          official_freshness_state: 'CURRENT_VERIFIED',
        },
      },
    }),
  ]

  it.each([
    ['101', 1.9],
    ['1402', 1.8],
    ['1403', 1.6],
  ])(
    'keeps the same official denominator for channel %s',
    (channelID, saleRatio) => {
      const result = applyChannelView(input, channelID, globalOfficial, ALL)
      expect(result.models[0].model_ratio).toBe(saleRatio)
      expect(result.officialPrices['shared-model']).toEqual(
        globalOfficial['shared-model']
      )
      // 全局 map 是共享缓存条目，不能被任一渠道就地改写。
      expect(globalOfficial['shared-model']).toEqual({
        model_ratio: 2,
        completion_ratio: 2,
      })
    }
  )
})

describe('当前有效官方价门禁', () => {
  type EvidenceState = {
    name: string
    verification?: string
    freshness?: string
  }

  const rejectedStates: EvidenceState[] = [
    {
      name: 'STALE + LAST_KNOWN_GOOD',
      verification: 'STALE',
      freshness: 'LAST_KNOWN_GOOD',
    },
    { name: 'VERIFIED + STALE', verification: 'VERIFIED', freshness: 'STALE' },
    { name: '缺失状态', verification: undefined, freshness: undefined },
    { name: 'NEEDS_REVIEW', verification: 'NEEDS_REVIEW', freshness: 'STALE' },
    { name: 'UNVERIFIED', verification: 'UNVERIFIED', freshness: 'STALE' },
    { name: '未知状态', verification: 'VALIDATED', freshness: 'FRESH' },
  ]

  const evidenceOf = (state: EvidenceState) => ({
    name: '优特精选',
    quota_type: 0,
    official_verified: true,
    official_verification_status: state.verification,
    official_freshness_state: state.freshness,
  })

  it('does not seed official price from LAST_KNOWN_GOOD', () => {
    const input = [
      model({
        channel_prices: {
          优特精选: {
            name: '优特精选',
            quota_type: 0,
            official_model_ratio: 0.5,
            official_cache_ratio: 0.25,
            official_verified: true,
            official_verification_status: 'STALE',
            official_freshness_state: 'LAST_KNOWN_GOOD',
          },
        },
      }),
    ]

    const result = applyChannelView(input, '优特精选', {}, ALL)

    expect(result.officialPrices['text-model']).toBeUndefined()
  })

  it('does not seed official price when verification is VERIFIED but freshness is STALE', () => {
    const input = [
      model({
        channel_prices: {
          优特精选: {
            name: '优特精选',
            quota_type: 0,
            official_model_ratio: 0.5,
            official_verified: true,
            official_verification_status: 'VERIFIED',
            official_freshness_state: 'STALE',
          },
        },
      }),
    ]

    const result = applyChannelView(input, '优特精选', {}, ALL)

    expect(result.officialPrices['text-model']).toBeUndefined()
  })

  it('does not seed official price when evidence status is missing', () => {
    const input = [
      model({
        channel_prices: {
          优特精选: {
            name: '优特精选',
            quota_type: 0,
            official_model_ratio: 0.5,
            official_verified: true,
          },
        },
      }),
    ]

    const result = applyChannelView(input, '优特精选', {}, ALL)

    expect(result.officialPrices['text-model']).toBeUndefined()
  })

  it('accepts only VERIFIED and CURRENT_VERIFIED official channel basis', () => {
    const input = [
      model({
        channel_prices: {
          优特精选: {
            name: '优特精选',
            quota_type: 0,
            official_model_ratio: 0.5,
            official_verified: true,
            official_verification_status: 'VERIFIED',
            official_freshness_state: 'CURRENT_VERIFIED',
          },
        },
      }),
    ]

    const result = applyChannelView(input, '优特精选', {}, ALL)

    expect(result.officialPrices['text-model']).toEqual({
      model_ratio: 0.5,
    })
  })

  it.each(rejectedStates)(
    '$name 不得在无全局官方价时建立 token 比较基准',
    (state) => {
      const input = [
        model({
          channel_prices: {
            优特精选: {
              ...evidenceOf(state),
              official_model_ratio: 0.5,
              official_completion_ratio: 3,
              official_cache_ratio: 0.25,
            },
          },
        }),
      ]
      const result = applyChannelView(input, '优特精选', {}, ALL)
      expect(result.officialPrices['text-model']).toBeUndefined()
    }
  )

  it.each(rejectedStates)('$name 不得给全局官方价补缺维度', (state) => {
    const input = [
      model({
        channel_prices: {
          优特精选: {
            ...evidenceOf(state),
            official_model_ratio: 1.5,
            official_cache_ratio: 0.5,
          },
        },
      }),
    ]
    const result = applyChannelView(
      input,
      '优特精选',
      { 'text-model': { model_ratio: 1.5 } },
      ALL
    )
    expect(result.officialPrices['text-model']).toEqual({ model_ratio: 1.5 })
  })

  it.each(rejectedStates)('$name 不得让多档与按秒官方价绕过门禁', (state) => {
    const input = [
      model({
        channel_prices_by_id: {
          '1410': {
            ...evidenceOf(state),
            channel_id: 1410,
            quota_type: 0,
            billing_mode: 'tiered_expr',
            billing_expr: 'tier("base", u("seconds") * 0.05)',
            official_per_second_usd: 0.08,
            official_tiers: [{ label: '720P', usd: 0.25 }],
          },
        },
      }),
    ]
    const result = applyChannelView(input, '1410', {}, ALL)
    expect(result.models[0].channel_official_tiers).toBeUndefined()
    expect(result.models[0].channel_official_per_second_usd).toBeUndefined()
    expect(result.officialPrices['text-model']).toBeUndefined()
  })

  it.each(rejectedStates)('$name 不得让按张官方价绕过门禁', (state) => {
    const input = [
      model({
        channel_prices: {
          优特精选: {
            ...evidenceOf(state),
            quota_type: 1,
            model_price: 0.00045,
            official_model_price: 0.0006,
            official_unit: 'per_image',
          },
        },
      }),
    ]
    const result = applyChannelView(input, '优特精选', {}, ALL)
    expect(result.officialPrices['text-model']).toBeUndefined()
  })

  it.each(rejectedStates)('$name 不得让视觉维度绕过门禁', (state) => {
    const input = [
      model({
        channel_prices: {
          优特精选: {
            ...evidenceOf(state),
            official_model_ratio: 0.375,
            official_image_output_ratio: 20,
            official_audio_ratio: 8,
          },
        },
      }),
    ]
    const preset = { 'text-model': { model_ratio: 0.375 } }
    const result = applyChannelView(input, '优特精选', preset, ALL)
    expect(result.officialPrices['text-model']).toEqual({ model_ratio: 0.375 })
  })

  it.each([
    {
      name: 'VERIFIED + CURRENT_VERIFIED',
      verification: 'VERIFIED',
      freshness: 'CURRENT_VERIFIED',
    },
    {
      name: '大小写与空格归一化',
      verification: ' verified ',
      freshness: 'current_verified',
    },
  ])('$name 才可建立 token 比较基准', (state) => {
    const input = [
      model({
        channel_prices: {
          优特精选: { ...evidenceOf(state), official_model_ratio: 0.5 },
        },
      }),
    ]
    const result = applyChannelView(input, '优特精选', {}, ALL)
    expect(result.officialPrices['text-model']).toEqual({ model_ratio: 0.5 })
  })
})

it('does not build a task-tier badge from an unverified channel quote', () => {
  const input = [
    model({
      model_name: 'unverified-video',
      billing_mode: 'tiered_expr',
      channel_prices_by_id: {
        '1406': {
          channel_id: 1406,
          name: '未验证渠道',
          quota_type: 0,
          billing_mode: 'tiered_expr',
          billing_expr: 'tier("base", u("seconds") * 0.05)',
          official_per_second_usd: 0.1,
          official_tiers: [{ label: 'base', usd: 0.1 }],
          official_verified: false,
        },
      },
    }),
  ]
  const result = applyChannelView(input, '1406', {}, ALL, {
    未验证渠道: 1406,
  })
  const viewed = result.models[0]
  expect(viewed.billing_expr).toContain('0.05')
  expect(viewed.channel_official_tiers).toBeUndefined()
  expect(viewed.channel_official_per_second_usd).toBeUndefined()
  expect(result.officialPrices['unverified-video']).toBeUndefined()
})

it('binds card/channel original prices to the selected channel only', () => {
  const card = { unit: 'per_1m_token', input_per_million_usd: 2 }
  const channelOriginal = {
    unit: 'per_1m_token',
    input_per_million_usd: 2.0608,
  }
  const input = [
    model({
      channel_prices_by_id: {
        '66': {
          channel_id: 66,
          name: 'Uter-Claude',
          quota_type: 0,
          model_ratio: 0.9,
          card_original_price: card,
          channel_original_price: channelOriginal,
        },
        '67': {
          channel_id: 67,
          name: 'Uter-GPT',
          quota_type: 0,
          model_ratio: 0.8,
        },
      },
    }),
  ]
  const claude = applyChannelView(input, '66', {}, ALL).models[0]
  expect(claude.card_original_price).toEqual(card)
  expect(claude.channel_original_price).toEqual(channelOriginal)

  const gpt = applyChannelView(input, '67', {}, ALL).models[0]
  expect(gpt.card_original_price).toBeUndefined()
  expect(gpt.channel_original_price).toBeUndefined()
  expect(gpt.model_ratio).toBe(0.8)
})
