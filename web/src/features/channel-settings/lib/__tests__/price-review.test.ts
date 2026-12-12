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
import { describe, expect, test } from 'vitest'

import type { ChannelModelPricingRecord } from '../../types'
import { reviewPricingRow } from '../price-review'

function makeRow(): ChannelModelPricingRecord {
  return {
    channel_id: 7,
    model_name: 'claude-fable-5',
    provider: 'uterroute',
    region: '',
    deployment_id: '',
    currency: 'USD',
    pricing_source: 'uterroute',
    pricing_status: 'configured',
    pricing_version: 'v1',
    price_supported: true,
    fetched_at: 1,
    updated_at: 2,
    stale: false,
    fetched_age_hours: 0,
    official: {
      currency: 'USD',
      unit: 'per_1m_token',
      tiers: [],
      channel_original_price: {
        range_name: 'channel_original',
        unit: 'per_1m_token',
        input_per_million_usd: 10,
        output_per_million_usd: 50,
      },
      card_original_price: {
        range_name: 'card_original',
        unit: 'per_1m_token',
        input_per_million_usd: 10,
        output_per_million_usd: 50,
      },
      source: 'uterroute-official-api',
      fetched_at: 1,
    },
    upstream_quote: {
      price_basis: 'CHANNEL_DISCOUNT',
      currency: 'USD',
      unit: 'per_1m_token',
      input_per_million_usd: 6,
      output_per_million_usd: 30,
      source: 'uterroute-expression',
    },
    internal: {
      mode: 'per_1m_token',
      input_per_million_usd: 7,
      output_per_million_usd: 35,
      updated_at: 2,
    },
  }
}

describe('价格复核二值判定', () => {
  test('渠道价与优特价折扣均为正有限值：正确', () => {
    expect(reviewPricingRow(makeRow()).status).toBe('correct')
  })

  test.each([
    ['渠道售价为零，折扣 = 0', 0, 0, 'channelDiscountInvalid'],
    ['渠道售价为负，折扣为负', -6, -30, 'channelDiscountInvalid'],
  ] as const)('%s → 错误', (_name, input, output, code) => {
    const row = makeRow()
    const quote = row.upstream_quote
    if (!quote) throw new Error('missing upstream quote')
    quote.input_per_million_usd = input
    quote.output_per_million_usd = output
    const verdict = reviewPricingRow(row)
    expect(verdict.status).toBe('error')
    expect(verdict.codes).toContain(code)
  })

  test('渠道售价高于原价（高倍率分组 x1.2）：合法，不判错', () => {
    const row = makeRow()
    const quote = row.upstream_quote
    if (!quote) throw new Error('missing upstream quote')
    quote.input_per_million_usd = 12
    quote.output_per_million_usd = 60
    expect(reviewPricingRow(row).status).toBe('correct')
  })

  test('优特售价高于原价（折扣加点加价 x1.05）：与定价引擎口径一致', () => {
    const row = makeRow()
    const internal = row.internal
    if (!internal) throw new Error('missing internal pricing')
    internal.input_per_million_usd = 10.5
    internal.output_per_million_usd = 52.5
    expect(reviewPricingRow(row).status).toBe('correct')
  })

  test('官方参考价冒充渠道售价 → 来源不可信错误', () => {
    const row = makeRow()
    const quote = row.upstream_quote
    if (!quote) throw new Error('missing upstream quote')
    quote.price_basis = 'OFFICIAL_REFERENCE'
    const verdict = reviewPricingRow(row)
    expect(verdict.status).toBe('error')
    expect(verdict.codes).toContain('untrustedChannelQuote')
  })

  test('渠道原价缺失：无法判折扣，fail-closed 错误', () => {
    const row = makeRow()
    const official = row.official
    if (!official) throw new Error('missing official pricing')
    delete official.channel_original_price
    const verdict = reviewPricingRow(row)
    expect(verdict.status).toBe('error')
    expect(verdict.codes).toContain('missingDimension')
  })

  test('优特售价未配置：合法的未定价状态，不判错', () => {
    const row = makeRow()
    delete row.internal
    expect(reviewPricingRow(row).status).toBe('correct')
  })

  test('图像模型 output 维度两侧为零：未参与，不判错', () => {
    const row = makeRow()
    const official = row.official
    const quote = row.upstream_quote
    const internal = row.internal
    if (!official || !quote || !internal) {
      throw new Error('missing pricing fields')
    }
    const tier = official.channel_original_price
    const card = official.card_original_price
    if (!tier || !card) throw new Error('missing original tiers')
    tier.output_per_million_usd = 0
    card.output_per_million_usd = 0
    quote.output_per_million_usd = 0
    internal.output_per_million_usd = 0
    expect(reviewPricingRow(row).status).toBe('correct')
  })

  test('per-unit 模型按单一倍率判定', () => {
    const row = makeRow()
    const tier = {
      range_name: 'per_second',
      unit: 'per_second',
      per_unit_usd: 2,
    }
    const official = row.official
    const quote = row.upstream_quote
    if (!official || !quote) throw new Error('missing pricing fields')
    official.channel_original_price = tier
    official.card_original_price = { ...tier, per_unit_usd: 5 }
    quote.unit = 'per_second'
    quote.per_unit_usd = 1
    row.internal = { mode: 'per_second', per_second_usd: 3, updated_at: 2 }
    expect(reviewPricingRow(row).status).toBe('correct')
  })

  test('后端判定正确时，前端不得用本地倍率口径覆盖', () => {
    const row = makeRow()
    const quote = row.upstream_quote
    const internal = row.internal
    if (!quote || !internal) throw new Error('missing pricing fields')
    quote.input_per_million_usd = 12
    quote.output_per_million_usd = 60
    internal.input_per_million_usd = 10.5
    internal.output_per_million_usd = 52.5
    row.self_check_state = 'CORRECT'
    const verdict = reviewPricingRow(row)
    expect(verdict.status).toBe('correct')
    expect(verdict.codes).toEqual([])
  })

  test('后端判定错误时，前端直接显示错误', () => {
    const row = makeRow()
    row.self_check_state = 'INCORRECT'
    row.self_check_reasons = ['uter_sale_formula_mismatch']
    const verdict = reviewPricingRow(row)
    expect(verdict.status).toBe('error')
    expect(verdict.codes).toContain('backendSelfCheckFailed')
  })

  test('per-unit 售价为负 → 错误', () => {
    const row = makeRow()
    const tier = {
      range_name: 'per_second',
      unit: 'per_second',
      per_unit_usd: 2,
    }
    const official = row.official
    const quote = row.upstream_quote
    if (!official || !quote) throw new Error('missing pricing fields')
    official.channel_original_price = tier
    official.card_original_price = { ...tier, per_unit_usd: 5 }
    quote.unit = 'per_second'
    quote.per_unit_usd = -2
    row.internal = { mode: 'per_second', per_second_usd: 3, updated_at: 2 }
    expect(reviewPricingRow(row).codes).toContain('channelDiscountInvalid')
  })
})
