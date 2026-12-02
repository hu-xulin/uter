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

  it('keeps a channel tiered expression and its own official basis', () => {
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
            official_model_ratio: 1,
            official_completion_ratio: 2,
            official_cache_ratio: 0.1,
            official_create_cache_ratio: 0.5,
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
    expect(result.officialPrices['text-model']).toEqual({
      model_ratio: 1,
      completion_ratio: 2,
      cache_ratio: 0.1,
      create_cache_ratio: 0.5,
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

  it('merges the channel official basis onto the global one instead of dropping dimensions', () => {
    // 回归：gemini-3.6-flash 全局官方价有 create_cache_ratio，但渠道官方条目
    // 只带 model/completion/cache 价。过去 officialEntry 用 `?? 0` 填充缺失的
    // create_cache_ratio，price.ts 的 ratioOf 过滤掉 0，Cache Write 官方维度消失。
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
            official_model_ratio: 0.375,
            official_completion_ratio: 5,
            official_cache_ratio: 0.1,
            // 渠道行没有 official_create_cache_ratio —— 保留全局值
          },
        },
      }),
    ]
    const result = applyChannelView(input, '优特-精选', globalOfficial, ALL)
    expect(result.officialPrices['gemini-3.6-flash']).toMatchObject({
      model_ratio: 0.375,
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

it('carries the channel official visual dimensions into the filtered official price', () => {
  // gemini-nano-banana-2.1 / gemini-3.1-flash-image publish img_o in the tiered
  // expression. The preset catalogue has no image_output_ratio, so the only way
  // the plaza card can show an official image-output price is through the
  // channel row's own official basis. Missing this made the card render "Uter
  // $15 / Official -" with no discount badge.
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
          official_model_ratio: 0.75,
          official_completion_ratio: 5,
          official_image_output_ratio: 20,
        },
      },
    }),
  ]
  const preset = {
    'gemini-nano-banana-2.1': { model_ratio: 0.375, completion_ratio: 5 },
  }
  const result = applyChannelView(input, '优特精选', preset, ALL)
  expect(result.officialPrices['gemini-nano-banana-2.1']).toMatchObject({
    model_ratio: 0.75,
    completion_ratio: 5,
    image_output_ratio: 20,
  })
})

it('lets the selected channel visual ratio override the global preset basis', () => {
  // In the channel-filtered view the channel's own official basis is
  // authoritative for every dimension (token dimensions already behave this
  // way). Visual dimensions must follow the same rule so the discount badge
  // compares the sale price against this channel's official price, not an
  // unrelated catalogue value.
  const input = [
    model({
      channel_prices: {
        阿里百炼: {
          name: '阿里百炼',
          quota_type: 0,
          official_model_ratio: 0.25,
          official_image_output_ratio: 8,
        },
      },
    }),
  ]
  const preset = {
    'text-model': { model_ratio: 1.5, image_output_ratio: 40 },
  }
  const result = applyChannelView(input, '阿里百炼', preset, ALL)
  expect(result.officialPrices['text-model'].model_ratio).toBe(0.25)
  expect(result.officialPrices['text-model'].image_output_ratio).toBe(8)
})
