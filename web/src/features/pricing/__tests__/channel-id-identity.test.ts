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
    channels: ['共享渠道名'],
    ...overrides,
  }
}

describe('applyChannelView stable channel identity', () => {
  it('prefers the ID-keyed price over the legacy name-keyed price', () => {
    const input = [
      model({
        channel_prices: {
          共享渠道名: { name: '共享渠道名', channel_id: 202, quota_type: 0, model_ratio: 9 },
        },
        channel_prices_by_id: {
          '101': { name: '共享渠道名', channel_id: 101, quota_type: 0, model_ratio: 1 },
        },
      }),
    ]
    const result = applyChannelView(input, '共享渠道名', {}, ALL, { 共享渠道名: 101 })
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
})
