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

import { applyChannelView, buildChannelIdByName } from '../lib/channel-view'
import { filterByChannel } from '../lib/filters'
import type { PricingChannel, PricingModel } from '../types'

const ALL = 'all'

function model(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'text-model',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 2,
    enable_groups: ['default'],
    channels: ['共享渠道名'],
    ...overrides,
  }
}

describe('applyChannelView stable channel identity', () => {
  it('prefers the ID-keyed price over the legacy name-keyed price', () => {
    const input = [
      model({
        channel_prices: {
          共享渠道名: {
            name: '共享渠道名',
            channel_id: 202,
            quota_type: 0,
            model_ratio: 9,
          },
        },
        channel_prices_by_id: {
          '101': {
            name: '共享渠道名',
            channel_id: 101,
            quota_type: 0,
            model_ratio: 1,
          },
        },
      }),
    ]
    const result = applyChannelView(input, '共享渠道名', {}, ALL, {
      共享渠道名: 101,
    })
    expect(result.models[0].model_ratio).toBe(1)
  })

  it('falls back to the name-keyed price when no ID mapping exists', () => {
    const input = [
      model({
        channel_prices: {
          共享渠道名: { name: '共享渠道名', quota_type: 0, model_ratio: 5 },
        },
      }),
    ]
    const result = applyChannelView(input, '共享渠道名', {}, ALL)
    expect(result.models[0].model_ratio).toBe(5)
  })

  it('binds the price to the selected channel ID after a rename', () => {
    const input = [
      model({
        channels: ['新名称'],
        channel_prices_by_id: {
          '7': { name: '新名称', channel_id: 7, quota_type: 0, model_ratio: 3 },
        },
      }),
    ]
    const result = applyChannelView(input, '新名称', {}, ALL, { 新名称: 7 })
    expect(result.models[0].model_ratio).toBe(3)
  })

  it('selects one of two same-named channels by numeric ID without a name map', () => {
    const input = [
      model({
        channels: ['共享渠道名', '共享渠道名'],
        channel_ids: [101, 202],
        channel_prices_by_id: {
          '101': {
            name: '共享渠道名',
            channel_id: 101,
            quota_type: 0,
            model_ratio: 1,
          },
          '202': {
            name: '共享渠道名',
            channel_id: 202,
            quota_type: 0,
            model_ratio: 9,
          },
        },
      }),
    ]
    expect(applyChannelView(input, '202', {}, ALL).models[0].model_ratio).toBe(
      9
    )
    expect(applyChannelView(input, '101', {}, ALL).models[0].model_ratio).toBe(
      1
    )
  })

  it('does not let a non-billable same-name row shadow the configured row', () => {
    const input = [
      model({
        channels: ['共享渠道名', '共享渠道名'],
        channel_ids: [101, 202],
        channel_prices_by_id: {
          '101': {
            name: '共享渠道名',
            quota_type: -1,
            status: 'needs_review',
            model_ratio: 0,
          },
          '202': {
            name: '共享渠道名',
            quota_type: 0,
            billing_expr: 'p * 3.2',
          },
        },
      }),
    ]
    const billable = applyChannelView(input, '202', {}, ALL).models[0]
    expect(billable.billing_expr).toBe('p * 3.2')
    expect(billable.quota_type).toBe(0)

    const review = applyChannelView(input, '101', {}, ALL).models[0]
    expect(review.billing_expr).toBeUndefined()
    expect(review.channel_pricing_status).toBe('needs_review')
  })

  it('maps a legacy channel name to the billable same-name ID', () => {
    const input = [
      model({
        channels: ['共享渠道名', '共享渠道名'],
        channel_ids: [101, 202],
        channel_prices_by_id: {
          '101': { name: '共享渠道名', quota_type: -1 },
          '202': {
            name: '共享渠道名',
            quota_type: 0,
            billing_expr: 'p * 3.2',
          },
        },
      }),
    ]
    const channels: PricingChannel[] = [
      { id: 101, name: '共享渠道名', type: 1004 },
      { id: 202, name: '共享渠道名', type: 1004 },
    ]
    expect(buildChannelIdByName(input, channels)).toEqual({
      共享渠道名: 202,
    })
  })

  it('falls back to the full identity map when a channel serves two regions', () => {
    const input = [
      model({
        channel_prices: {
          区域渠道: {
            name: '区域渠道',
            channel_id: 77,
            quota_type: 0,
            model_ratio: 9,
          },
        },
        channel_prices_by_identity: {
          '77|test|cn-beijing|': {
            name: '区域渠道',
            channel_id: 77,
            quota_type: 0,
            model_ratio: 1,
            region: 'cn-beijing',
            comparison_scope: 'USD per_1m_token region=cn-beijing',
          },
          '77|test|ap-southeast-1|d2': {
            name: '区域渠道',
            channel_id: 77,
            quota_type: 0,
            model_ratio: 3,
            region: 'ap-southeast-1',
            deployment_id: 'd2',
          },
        },
      }),
    ]
    const result = applyChannelView(input, '77', {}, ALL)
    expect(result.models[0].model_ratio).toBe(1)
    expect(result.models[0].price_comparison_scope).toContain(
      'region=cn-beijing'
    )
  })

  it('filters models by numeric channel ID and keeps legacy name filtering', () => {
    const input = [
      model({ channel_ids: [101], channels: ['旧名称'] }),
      model({
        id: 2,
        model_name: 'other',
        channel_ids: [202],
        channels: ['其他'],
      }),
    ]
    expect(
      filterByChannel(input, '101').map((item) => item.model_name)
    ).toEqual(['text-model'])
    expect(
      filterByChannel(input, '其他').map((item) => item.model_name)
    ).toEqual(['other'])
  })
})

describe('applyChannelView all-channels expands one card per channel', () => {
  it('keeps both channels with their own sale price and never compares them', () => {
    const input = [
      model({
        model_name: 'MiniMax-M2.5',
        model_ratio: 0.1575,
        channel_ids: [1402, 1403],
        channels: ['优特-精选', '优特-百炼'],
        channel_prices_by_id: {
          '1402': {
            name: '优特-精选',
            channel_id: 1402,
            quota_type: 0,
            model_ratio: 0.1575,
            completion_ratio: 4,
            official_model_ratio: 0.15,
          },
          '1403': {
            name: '优特-百炼',
            channel_id: 1403,
            quota_type: 0,
            model_ratio: 0.125937,
            completion_ratio: 4,
          },
        },
      }),
    ]
    const globalOfficial = { 'MiniMax-M2.5': { model_ratio: 0.15 } }
    const result = applyChannelView(input, ALL, globalOfficial, ALL)

    expect(result.models).toHaveLength(2)
    expect(result.models.map((m) => m.channel_price_name)).toEqual([
      '优特-精选',
      '优特-百炼',
    ])
    expect(result.models[0].model_ratio).toBe(0.1575)
    expect(result.models[1].model_ratio).toBe(0.125937)
    // One channel per card: no cross-channel collapse.
    expect(result.models[0].channel_ids).toEqual([1402])
    expect(result.models[1].channel_ids).toEqual([1403])
    // The badge denominator stays the single global official price.
    expect(result.officialPrices['MiniMax-M2.5'].model_ratio).toBe(0.15)
  })

  it('keeps legacy single-channel models unchanged', () => {
    const input = [model({ model_name: 'solo', channel_ids: [7] })]
    const result = applyChannelView(input, ALL, {}, ALL)
    expect(result.models).toHaveLength(1)
    expect(result.models[0].model_name).toBe('solo')
  })
})
