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

import type {
  ChannelInternalPricingView,
  ChannelOfficialPricingView,
} from '../../types'
import {
  officialUnavailableI18nKey,
  resolveBillingExpressionDisplay,
  resolveDisplayPerUnitUSD,
  resolveInternalExpressionDisplay,
  resolveOfficialDisplayTier,
  resolveOfficialUnavailableReason,
} from '../official-price-display'

const tier = (name: string) => ({ range_name: name, unit: 'per_1m_token' })
const officialView = (
  overrides: Partial<ChannelOfficialPricingView>
): ChannelOfficialPricingView => ({
  currency: 'USD',
  unit: 'per_1m_token',
  tiers: [],
  source: 'test',
  fetched_at: 1,
  ...overrides,
})

describe('resolveOfficialDisplayTier', () => {
  test('prefers the authoritative official tier', () => {
    const official = officialView({
      tiers: [tier('official')],
      channel_price_tiers: [tier('catalog')],
    })

    expect(resolveOfficialDisplayTier(official)?.range_name).toBe('official')
  })

  test('does not present a Bailian channel quote as an official price', () => {
    const official = officialView({
      tiers: [],
      channel_price_tiers: [tier('catalog')],
    })

    expect(resolveOfficialDisplayTier(official)).toBeUndefined()
  })

  test('returns undefined when neither tier list has a price', () => {
    expect(resolveOfficialDisplayTier(undefined)).toBeUndefined()
    expect(resolveOfficialDisplayTier(officialView({}))).toBeUndefined()
  })
})

describe('官方价不可用原因（P0 定价数据契约）', () => {
  test('T01 官方 tier 存在时报告已验证，不进入不可用分支', () => {
    const official = officialView({ tiers: [tier('official')] })
    expect(resolveOfficialUnavailableReason(official)).toBe(
      'officially-verified'
    )
    expect(officialUnavailableI18nKey(official)).toBe('Not available')
  })

  test('T02 表达式可执行但无官方 tier → 仅表达式，不回填官方价', () => {
    const official = officialView({
      tiers: [],
      billing_expr: 'tier("standard", p * 4 + cr * 0.2 + c * 20)',
      expression_status: 'EXECUTABLE',
      channel_price: tier('channel'),
    })
    expect(resolveOfficialUnavailableReason(official)).toBe('expression-only')
    expect(officialUnavailableI18nKey(official)).toBe(
      'Upstream expression only, no verified official source'
    )
    // 身份隔离：官方 tier 仍必须为空，绝不能被表达式系数占据
    expect(resolveOfficialDisplayTier(official)).toBeUndefined()
  })

  test('T05 上游自称 official_price 不得晋升官方价', () => {
    const official = officialView({
      tiers: [],
      price_kind: 'CHANNEL_QUOTE',
      billing_expr: 'tier("standard", p * 4)',
      expression_status: 'EXECUTABLE',
      channel_price: tier('channel'),
    })
    expect(resolveOfficialDisplayTier(official)).toBeUndefined()
    expect(resolveOfficialUnavailableReason(official)).toBe('expression-only')
  })

  test('T07 官方缓存过期 → 显示过期原因，不当作新鲜官方价', () => {
    const official = officialView({
      tiers: [],
      freshness_state: 'STALE',
      billing_expr: 'tier("standard", p * 4)',
      expression_status: 'EXECUTABLE',
    })
    expect(resolveOfficialUnavailableReason(official)).toBe('reference-stale')
    expect(officialUnavailableI18nKey(official)).toBe(
      'Official reference is stale'
    )
  })

  test('T08 新模型无任何参考来源 → 无来源原因，不借用相似模型价格', () => {
    expect(resolveOfficialUnavailableReason(officialView({}))).toBe(
      'reference-missing'
    )
    expect(resolveOfficialUnavailableReason(undefined)).toBe('no-data')
  })

  test('T11 API 字段缺失或类型异常时安全降级，不抛错', () => {
    expect(resolveOfficialUnavailableReason(null)).toBe('no-data')
    expect(officialUnavailableI18nKey(undefined)).toBe('Not available')
    expect(resolveBillingExpressionDisplay(undefined).status).toBe('missing')
    expect(
      resolveBillingExpressionDisplay(
        officialView({ billing_expr: 42 as never })
      ).status
    ).toBe('missing')
  })
})

describe('resolveBillingExpressionDisplay（独立表达式展示，不参与计费）', () => {
  test('T12 可执行表达式逐维解析，缓存/图片/音频/思考维度不丢失', () => {
    const parsed = resolveBillingExpressionDisplay(
      officialView({
        billing_expr:
          'tier("standard", p * 4 + cr * 0.2 + cc1h * 8 + cc * 5 + c * 20)',
        billing_mode: 'tiered_expr',
        expression_status: 'EXECUTABLE',
        expression_hash: 'abc123',
      })
    )
    expect(parsed.status).toBe('executable')
    expect(parsed.hash).toBe('abc123')
    expect(parsed.dimensions).toEqual([
      { label: 'cache read', coefficient: 0.2 },
      { label: 'cache write 1h', coefficient: 8 },
      { label: 'cache write', coefficient: 5 },
      { label: 'completion', coefficient: 20 },
      { label: 'input', coefficient: 4 },
    ])
  })

  test('T13 图片输出/图片缓存/音频/12h 缓存写入维度不丢失', () => {
    const parsed = resolveBillingExpressionDisplay(
      officialView({
        billing_expr:
          'tier("standard", p * 4 + img_o * 30 + img_cr * 2 + cc12h * 6 + ai * 8 + ao * 10 + c * 20)',
        billing_mode: 'tiered_expr',
        expression_status: 'EXECUTABLE',
      })
    )
    expect(parsed.status).toBe('executable')
    expect(parsed.dimensions).toEqual([
      { label: 'cache write 12h', coefficient: 6 },
      { label: 'image cache', coefficient: 2 },
      { label: 'image output', coefficient: 30 },
      { label: 'audio input', coefficient: 8 },
      { label: 'audio output', coefficient: 10 },
      { label: 'completion', coefficient: 20 },
      { label: 'input', coefficient: 4 },
    ])
  })

  test('T06 表达式不可执行时不解析出任何维度', () => {
    const parsed = resolveBillingExpressionDisplay(
      officialView({
        billing_expr: 'tier("standard", p * 4)',
        expression_status: 'UNSUPPORTED',
      })
    )
    expect(parsed.status).toBe('unsupported')
    expect(parsed.dimensions).toEqual([])
  })

  test('表达式仅展示系数，不写回官方 tier', () => {
    const official = officialView({
      tiers: [],
      billing_expr: 'tier("standard", p * 4)',
      expression_status: 'EXECUTABLE',
    })
    resolveBillingExpressionDisplay(official)
    expect(resolveOfficialDisplayTier(official)).toBeUndefined()
  })
})

describe('resolveDisplayPerUnitUSD', () => {
  const component = (normalizedUsd: number) => ({
    type: 'video_ratio_720p',
    raw_amount: normalizedUsd * 6.67,
    raw_currency: 'CNY',
    raw_unit: '每秒',
    normalized_usd: normalizedUsd,
    currency_inferred: false,
    price_source: 'bailian-channel',
  })

  test('prefers the explicit per-unit amount', () => {
    expect(
      resolveDisplayPerUnitUSD({
        unit: 'per_second',
        per_unit_usd: 0.09,
        raw_components: [component(0.12)],
      })
    ).toBe(0.09)
  })

  test('falls back to the first normalized component for multi-resolution rows', () => {
    expect(
      resolveDisplayPerUnitUSD({
        unit: 'per_second',
        raw_components: [component(0.13493253373313344), component(0.2)],
      })
    ).toBeCloseTo(0.13493253373313344, 9)
  })

  test('falls back to the first normalized component for per-image rows', () => {
    expect(
      resolveDisplayPerUnitUSD({
        unit: 'per_image',
        raw_components: [component(0.0029985007496251873)],
      })
    ).toBeCloseTo(0.0029985007496251873, 9)
  })

  test('returns undefined when neither the tier nor components carry a price', () => {
    expect(resolveDisplayPerUnitUSD({ unit: 'per_second' })).toBeUndefined()
    expect(
      resolveDisplayPerUnitUSD({
        unit: 'per_second',
        raw_components: [component(0)],
      })
    ).toBeUndefined()
    expect(resolveDisplayPerUnitUSD(undefined)).toBeUndefined()
  })
})

describe('resolveInternalExpressionDisplay（销售价表达式展示，不参与计费）', () => {
  const internalView = (
    overrides: Partial<ChannelInternalPricingView>
  ): ChannelInternalPricingView => ({
    mode: 'per_1m_token',
    updated_at: 1,
    ...overrides,
  })

  test('tiered_expr 销售价逐维展开，含图片输出与 1h 缓存写入', () => {
    const parsed = resolveInternalExpressionDisplay(
      internalView({
        mode: 'tiered_expr',
        billing_expr:
          'tier("standard", p * 0.6 + cr * 0.12 + cc1h * 1.2 + img_o * 9 + c * 6)',
      })
    )
    expect(parsed.status).toBe('executable')
    expect(parsed.dimensions).toEqual([
      { label: 'cache read', coefficient: 0.12 },
      { label: 'cache write 1h', coefficient: 1.2 },
      { label: 'image output', coefficient: 9 },
      { label: 'completion', coefficient: 6 },
      { label: 'input', coefficient: 0.6 },
    ])
  })

  // 按秒计费（视频/音频生成）：duration 表达式必须解析出 Duration 维度，
  // 否则优特售价在表格里被误显示「未配置」。覆盖裸 duration 与钳位两形态。
  test.each([
    {
      name: '裸 duration',
      expr: 'has(lower(param("size")), "2k") ? tier("2k", duration * 0.1194029851) : tier("768p", duration * 0.0746268657)',
      coefficient: 0.1194029851,
    },
    {
      name: '钳位 duration',
      expr: 'has(lower(param("size")), "1080") ? tier("1080p", (duration > 0 ? duration : 5) * 0.1791045) : tier("720p", (duration > 0 ? duration : 5) * 0.0895522)',
      coefficient: 0.1791045,
    },
  ])('按秒表达式解析出首档 Duration 维度：$name', (caseItem) => {
    const parsed = resolveInternalExpressionDisplay(
      internalView({ mode: 'tiered_expr', billing_expr: caseItem.expr })
    )
    expect(parsed.status).toBe('executable')
    expect(parsed.dimensions).toEqual([
      { label: 'Duration', coefficient: caseItem.coefficient },
    ])
  })

  test('最外层分组乘子必须折入每个维度系数', () => {
    const parsed = resolveInternalExpressionDisplay(
      internalView({
        mode: 'tiered_expr',
        billing_expr:
          '(tier("standard", p * 0.7473841555 + cr * 0.0747384155 + c * 3.7369207773)) * 0.9',
      })
    )
    expect(parsed.status).toBe('executable')
    expect(parsed.dimensions).toEqual([
      { label: 'cache read', coefficient: 0.9 * 0.0747384155 },
      { label: 'completion', coefficient: 0.9 * 3.7369207773 },
      { label: 'input', coefficient: 0.9 * 0.7473841555 },
    ])
  })

  test('flat 定价无表达式时返回 missing，不伪造维度', () => {
    const parsed = resolveInternalExpressionDisplay(
      internalView({ mode: 'per_1m_token', input_per_million_usd: 0.3 })
    )
    expect(parsed.status).toBe('missing')
    expect(parsed.dimensions).toEqual([])
  })

  test('表达式存在但 mode 非 tiered_expr 时不展开', () => {
    const parsed = resolveInternalExpressionDisplay(
      internalView({ mode: 'per_1m_token', billing_expr: 'p * 1' })
    )
    expect(parsed.status).toBe('unsupported')
    expect(parsed.dimensions).toEqual([])
  })
})
