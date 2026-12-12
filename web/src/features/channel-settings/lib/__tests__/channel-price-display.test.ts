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
  ChannelOfficialPricingView,
  ChannelUpstreamQuoteView,
} from '../../types'
import {
  AUTHORITATIVE_CHANNEL_PRICE_BASES,
  BAILIAN_CATALOG_QUOTE_SOURCE,
  canDisplayChannelPrice,
  isAuthoritativeChannelQuote,
  isBailianCatalogQuote,
  isDerivedChannelQuote,
  isUterRouteChannelQuote,
} from '../channel-price-display'

function quote(
  price_basis: string,
  source = 'uterroute-official'
): ChannelUpstreamQuoteView {
  return {
    price_basis,
    currency: 'USD',
    unit: 'per_1m_token',
    input_per_million_usd: 10,
    output_per_million_usd: 50,
    source,
  }
}

function officialPrice(
  input: number,
  output: number
): ChannelOfficialPricingView {
  return {
    currency: 'USD',
    unit: 'per_1m_token',
    tiers: [
      {
        range_name: 'default',
        unit: 'per_1m_token',
        input_per_million_usd: input,
        output_per_million_usd: output,
      },
    ],
    source: 'https://vendor.example/pricing',
    fetched_at: 1730000000,
  }
}

describe('isAuthoritativeChannelQuote', () => {
  test('只接受真实渠道报价 basis', () => {
    for (const basis of AUTHORITATIVE_CHANNEL_PRICE_BASES) {
      expect(isAuthoritativeChannelQuote(quote(basis))).toBe(true)
    }
  })

  test('ratio 推算与官方价回落都不是权威渠道价', () => {
    // 这两条正是历史上"修一个错就掉到另一个"的 fallback 来源。
    expect(isAuthoritativeChannelQuote(quote('DERIVED_FROM_RATIOS'))).toBe(
      false
    )
    expect(isAuthoritativeChannelQuote(quote('OFFICIAL_REFERENCE'))).toBe(false)
    expect(isAuthoritativeChannelQuote(quote('official_reference'))).toBe(false)
  })

  test('空报价不是权威渠道价', () => {
    expect(isAuthoritativeChannelQuote(undefined)).toBe(false)
    expect(isAuthoritativeChannelQuote(null)).toBe(false)
  })

  test('后端未来新增的 basis 默认不可展示（fail-closed）', () => {
    expect(isAuthoritativeChannelQuote(quote('BRAND_NEW_FALLBACK'))).toBe(false)
  })
})

describe('isBailianCatalogQuote', () => {
  test('仅识别百炼目录来源的 CHANNEL_CATALOG 报价', () => {
    expect(
      isBailianCatalogQuote(
        quote('CHANNEL_CATALOG', BAILIAN_CATALOG_QUOTE_SOURCE)
      )
    ).toBe(true)
    // 第三方模型（deepseek-v4-pro）的 quote 直接带 help 页 URL source。
    expect(
      isBailianCatalogQuote(
        quote(
          'CHANNEL_CATALOG',
          'https://help.aliyun.com/zh/model-studio/model-pricing'
        )
      )
    ).toBe(true)
    // 同样是 CHANNEL_CATALOG，但来自 Uter-Router 的报价不算百炼目录价。
    expect(
      isBailianCatalogQuote(quote('CHANNEL_CATALOG', 'uterroute-official'))
    ).toBe(false)
    expect(
      isBailianCatalogQuote(
        quote('OFFICIAL_REFERENCE', BAILIAN_CATALOG_QUOTE_SOURCE)
      )
    ).toBe(false)
    expect(isBailianCatalogQuote(undefined)).toBe(false)
  })
})

describe('isUterRouteChannelQuote', () => {
  test('只识别 Uter-Router 真实 ChannelPrice 的 source', () => {
    for (const source of [
      'uterroute-expression',
      'uterroute-ratio-reference',
      'uterroute-historical-snapshot',
      'uterroute-official-api',
    ]) {
      expect(isUterRouteChannelQuote(quote('CHANNEL_DISCOUNT', source))).toBe(
        true
      )
    }
    // 倍率推导回落与官方参考价不是权威渠道报价。
    expect(
      isUterRouteChannelQuote(quote('CHANNEL_DISCOUNT', 'uterroute-official'))
    ).toBe(false)
    expect(
      isUterRouteChannelQuote(
        quote('OFFICIAL_REFERENCE', 'uterroute-ratio-reference')
      )
    ).toBe(false)
    expect(
      isUterRouteChannelQuote(
        quote('DERIVED_FROM_RATIOS', 'uterroute-ratio-reference')
      )
    ).toBe(false)
    expect(isUterRouteChannelQuote(undefined)).toBe(false)
  })

  test('带 channel_price_tiers 的行以 CHANNEL_CATALOG basis 下发也必须识别', () => {
    // 根因回归：gemini-3.1-flash-lite/gemini-uc 等 needs_review 分组行带
    // channel_price_tiers，后端 channelUpstreamQuote 走 quoteFromTier 生成
    // basis=CHANNEL_CATALOG + source=uterroute-ratio-reference。旧判据只认
    // CHANNEL_DISCOUNT，导致④渠道售价显示「不可用」而⑤优特进价有值。
    for (const source of [
      'uterroute-expression',
      'uterroute-ratio-reference',
      'uterroute-historical-snapshot',
      'uterroute-official-api',
    ]) {
      expect(isUterRouteChannelQuote(quote('CHANNEL_CATALOG', source))).toBe(
        true
      )
    }
    // 倍率推导回落仍是 CHANNEL_CATALOG，但 source 不在白名单，不得放行。
    expect(
      isUterRouteChannelQuote(quote('CHANNEL_CATALOG', 'uterroute-official'))
    ).toBe(false)
    // 普通供应商的 CHANNEL_CATALOG 不因 basis 放开而被误判为 Uter-Router。
    expect(
      isUterRouteChannelQuote(quote('CHANNEL_CATALOG', 'some-other-provider'))
    ).toBe(false)
  })
})

describe('canDisplayChannelPrice', () => {
  test('权威渠道价 + configured 行可展示', () => {
    expect(
      canDisplayChannelPrice({
        pricing_status: 'configured',
        upstream_quote: quote('CHANNEL_DISCOUNT'),
      })
    ).toBe(true)
    // official_only 的绝对供应商，CHANNEL_CATALOG 就是真实上游报价。
    expect(
      canDisplayChannelPrice({
        pricing_status: 'official_only',
        upstream_quote: quote('CHANNEL_CATALOG'),
      })
    ).toBe(true)
  })

  test('needs_review 行即使带权威 basis 也不展示（百炼目录价除外）', () => {
    // 截图里 claude-fable-5 等 6 行属于此类：必须显示"不可用"而非官方价。
    expect(
      canDisplayChannelPrice({
        pricing_status: 'needs_review',
        upstream_quote: quote('CHANNEL_DISCOUNT'),
      })
    ).toBe(false)
    // 非百炼来源的 CHANNEL_CATALOG 仍需人工复核。
    expect(
      canDisplayChannelPrice({
        pricing_status: 'needs_review',
        upstream_quote: quote('CHANNEL_CATALOG', 'some-other-provider'),
      })
    ).toBe(false)
  })

  test('百炼帮助页目录价：needs_review 行也展示渠道价', () => {
    // 阿里百炼既是官方又是渠道，help.aliyun.com 的价格就是真实渠道价。
    // deepseek-v4-pro / qwen-image-3.0 等 needs_review 行因多价格档被标待审，
    // 但渠道价本身有效，必须显示而非"不可用"。
    expect(
      canDisplayChannelPrice({
        pricing_status: 'needs_review',
        upstream_quote: quote('CHANNEL_CATALOG', BAILIAN_CATALOG_QUOTE_SOURCE),
      })
    ).toBe(true)
    expect(
      canDisplayChannelPrice({
        pricing_status: 'configured',
        upstream_quote: quote('CHANNEL_CATALOG', BAILIAN_CATALOG_QUOTE_SOURCE),
      })
    ).toBe(true)
  })

  test('Uter-Router 分组折扣报价：needs_review 行也展示渠道价', () => {
    // MiniMax-M2.5 等倍率推导模型有真实 group_ratio 折扣价，needs_review
    // 只表示未授权自动计费，不能让④渠道销售价显示"不可用"。
    expect(
      canDisplayChannelPrice({
        pricing_status: 'needs_review',
        upstream_quote: quote('CHANNEL_DISCOUNT', 'uterroute-ratio-reference'),
      })
    ).toBe(true)
    expect(
      canDisplayChannelPrice({
        pricing_status: 'needs_review',
        upstream_quote: quote('CHANNEL_DISCOUNT', 'uterroute-expression'),
      })
    ).toBe(true)
    // 真实案例：gemini-3.1-flash-lite/gemini-uc 带 channel_price_tiers，
    // 后端以 CHANNEL_CATALOG + uterroute-ratio-reference 下发，仍需展示④。
    expect(
      canDisplayChannelPrice({
        pricing_status: 'needs_review',
        upstream_quote: quote('CHANNEL_CATALOG', 'uterroute-ratio-reference'),
      })
    ).toBe(true)
    // 无 source 标记的普通 CHANNEL_DISCOUNT 仍然需要人工复核。
    expect(
      canDisplayChannelPrice({
        pricing_status: 'needs_review',
        upstream_quote: quote('CHANNEL_DISCOUNT'),
      })
    ).toBe(false)
    // 非白名单来源的 CHANNEL_CATALOG 仍不得放行（防误伤普通供应商）。
    expect(
      canDisplayChannelPrice({
        pricing_status: 'needs_review',
        upstream_quote: quote('CHANNEL_CATALOG', 'some-other-provider'),
      })
    ).toBe(false)
  })

  test('OFFICIAL_REFERENCE 回落行一律不展示（核心回归）', () => {
    expect(
      canDisplayChannelPrice({
        pricing_status: 'needs_review',
        upstream_quote: quote('OFFICIAL_REFERENCE'),
      })
    ).toBe(false)
    expect(
      canDisplayChannelPrice({
        pricing_status: 'configured',
        upstream_quote: quote('OFFICIAL_REFERENCE'),
      })
    ).toBe(false)
  })

  test('无报价行不展示', () => {
    expect(
      canDisplayChannelPrice({
        pricing_status: 'configured',
        upstream_quote: undefined,
      })
    ).toBe(false)
  })

  test('official reference is never displayed as channel quote', () => {
    expect(
      canDisplayChannelPrice({
        pricing_status: 'configured',
        upstream_quote: quote('OFFICIAL_REFERENCE'),
      })
    ).toBe(false)
  })

  test('derived ratio quote remains explicitly classified', () => {
    const derived = quote('DERIVED_FROM_RATIOS')
    expect(isDerivedChannelQuote(derived)).toBe(true)
    expect(isAuthoritativeChannelQuote(derived)).toBe(false)
    expect(
      canDisplayChannelPrice({
        pricing_status: 'configured',
        upstream_quote: derived,
      })
    ).toBe(true)
  })

  test('missing channel quote never falls back to official price', () => {
    expect(
      canDisplayChannelPrice({
        pricing_status: 'configured',
        official: officialPrice(10, 50),
        upstream_quote: undefined,
      })
    ).toBe(false)
  })
})
