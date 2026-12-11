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
import type {
  ChannelModelPricingRecord,
  ChannelUpstreamQuoteView,
} from '../types'

/**
 * 唯一权威的"渠道价"来源白名单。
 *
 * upstream_quote 历史上被四种语义不同的来源填充：
 *   - CHANNEL_CATALOG  / CHANNEL_DISCOUNT : 上游真实渠道报价，可展示
 *   - DERIVED_FROM_RATIOS                 : 由 model_ratio 推算，仅供参考
 *   - OFFICIAL_REFERENCE                  : 官方标价，不是渠道价
 *
 * 后端仍会保留全部 basis 供审计，但展示侧只允许白名单内、且未被标记待审的
 * 报价显示为"渠道价"。这样即便后端新增 fallback 分支，也不会再把非渠道价
 * 冒充渠道价——判定收敛到这一处，避免反复打补丁。
 */
export const AUTHORITATIVE_CHANNEL_PRICE_BASES = new Set([
  'CHANNEL_CATALOG',
  'CHANNEL_DISCOUNT',
])

/**
 * 倍率推导的渠道报价可以展示，但身份必须保持 DERIVED_FROM_RATIOS：
 * 它既不是厂商官方绝对价，也不是已验证采购成本。
 * 它不进入 AUTHORITATIVE_CHANNEL_PRICE_BASES，避免被当作真实目录报价。
 */
export const DERIVED_CHANNEL_PRICE_BASIS = 'DERIVED_FROM_RATIOS'

export function isDerivedChannelQuote(
  quote: ChannelUpstreamQuoteView | undefined | null
): boolean {
  return quote?.price_basis === DERIVED_CHANNEL_PRICE_BASIS
}

/**
 * Bailian is both the official seller and the channel: the price published on
 * help.aliyun.com/model-pricing is the real channel quote (for Alibaba-owned
 * models it is simultaneously the list price, for third-party models hosted
 * there it is the channel's own quote). The backend rebuilds that catalog price
 * into a CHANNEL_CATALOG basis tagged with this source.
 *
 * The tag is what distinguishes a real Bailian catalog quote from the
 * OFFICIAL_REFERENCE fallback used for unrelated providers (e.g. Uter-Router's
 * claude-fable-5), which must keep showing "Not available" when needs_review.
 */
export const BAILIAN_CATALOG_QUOTE_SOURCE = 'aliyun-help-center-catalog'
const HELPDOC_CATALOG_HOST = 'help.aliyun.com'

/**
 * Uter-Router 的 ChannelPrice 是上游目录按分组倍率算出的真实渠道报价，
 * source 跟随该价格行自身的官方状态。needs_review 只表示参考价未被授权
 * 自动计费，不代表渠道折扣报价不存在，因此这些 source 必须可展示。
 * "uterroute-official" 是倍率推导回落，不是权威 ChannelPrice，不能放行。
 */
const UTERROUTE_CHANNEL_QUOTE_SOURCES = new Set([
  'uterroute-expression',
  'uterroute-ratio-reference',
  'uterroute-historical-snapshot',
  'uterroute-official-api',
])

export function isUterRouteChannelQuote(
  quote: ChannelUpstreamQuoteView | undefined | null
): boolean {
  if (!quote) return false
  // Uter-Router 的真实渠道报价会以两种 basis 下发，取决于该行是否带
  // channel_price_tiers：
  //   - 有 tiers（含 gemini-3.1-flash-lite 等 needs_review 分组行）：后端
  //     channelUpstreamQuote 走 quoteFromTier，basis=CHANNEL_CATALOG；
  //   - 无 tiers 的单档行：basis=CHANNEL_DISCOUNT。
  // 两者都代表上游按分组倍率算出的真实 ChannelPrice，needs_review 只表示
  // 计费授权未定，不代表报价不存在；若只认 CHANNEL_DISCOUNT，这类行会在
  // ④渠道售价显示「不可用」而⑤优特进价仍有值，造成同列不一致。
  // 必须叠加 source 白名单，避免把普通供应商的 CHANNEL_CATALOG 误放行。
  if (
    quote.price_basis !== 'CHANNEL_DISCOUNT' &&
    quote.price_basis !== 'CHANNEL_CATALOG'
  ) {
    return false
  }
  return UTERROUTE_CHANNEL_QUOTE_SOURCES.has(
    (quote.source ?? '').trim().toLowerCase()
  )
}

/** 该报价是否来自上游真实渠道报价（而非推算或官方标价回落）。 */
export function isAuthoritativeChannelQuote(
  quote: ChannelUpstreamQuoteView | undefined | null
): boolean {
  if (!quote) return false
  return AUTHORITATIVE_CHANNEL_PRICE_BASES.has(quote.price_basis)
}

/**
 * 报价是否为百炼帮助页目录价——真实渠道价。
 *
 * 两种等价来源都会出现：
 * - 后端 `channelUpstreamQuote` 从 channel_price_tiers 生成时，source 直接是
 *   help 页 URL（第三方模型 deepseek-v4-pro 等）；
 * - 后端 display-only 富化把 OFFICIAL_REFERENCE 重建时，source 是专用标记
 *   （阿里系模型 happyhorse / qwen-image 等）。
 * 两者都是 help.aliyun.com 目录价，needs_review 只表示多价格档待人工复核，
 * 不代表没有渠道价。
 */
export function isBailianCatalogQuote(
  quote: ChannelUpstreamQuoteView | undefined | null
): boolean {
  if (!quote || quote.price_basis !== 'CHANNEL_CATALOG') return false
  const source = (quote.source ?? '').toLowerCase()
  return (
    source === BAILIAN_CATALOG_QUOTE_SOURCE ||
    source.includes(HELPDOC_CATALOG_HOST)
  )
}

/**
 * 该行的"渠道价"是否可展示。
 *
 * needs_review 行通常没有可信的渠道采购价；即便后端用 OFFICIAL_REFERENCE
 * 填了 upstream_quote，也必须在界面上显示待审，绝不把官方标价渲染成渠道价。
 * 两类例外：百炼帮助页目录价（阿里百炼既是官方又是渠道）与 Uter-Router
 * 按分组倍率生成的真实 ChannelPrice。它们的 needs_review 仅表示计费授权或
 * 多价格档待人工复核，不代表渠道报价不存在。后端用专用 source 标记这两类
 * 报价，据此精确放行；OFFICIAL_REFERENCE 与倍率推导回落仍不放行。
 *
 * official_only 不在此列：绝对供应商可能只有官方目录价而无 Uter 销售价，
 * 此时 CHANNEL_CATALOG 就是它的真实上游报价，仍然可展示。
 */
export function canDisplayChannelPrice(
  item: Pick<ChannelModelPricingRecord, 'pricing_status' | 'official'> & {
    upstream_quote?: ChannelUpstreamQuoteView
  }
): boolean {
  // item.official 刻意不参与判定：官方价缺失或存在都不能替代渠道报价。
  const quote = item.upstream_quote
  if (!quote) return false
  const authoritative = isAuthoritativeChannelQuote(quote)
  const derived = isDerivedChannelQuote(quote)
  if (!authoritative && !derived) return false
  if (item.pricing_status === 'needs_review') {
    return (
      authoritative &&
      (isBailianCatalogQuote(quote) || isUterRouteChannelQuote(quote))
    )
  }
  return true
}
