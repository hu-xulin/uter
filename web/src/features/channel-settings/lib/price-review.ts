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
import type { ChannelModelPricingRecord } from '../types'
import { canDisplayChannelPrice } from './channel-price-display'
import {
  amountsFromInternal,
  amountsFromQuote,
  amountsFromTier,
  type DiscountAmounts,
} from './discount-display'

/**
 * 价格复核状态（展示层只读）：二值「正确 / 错误」，不改计费契约。
 *
 * 这是**本地自洽复核**，判定的是同一行内三个字段之间的算术与来源关系，
 * 不是与上游账号真实报价的真值比对。真值比对必须登录上游账号人工完成，
 * 本模块不访问网络、不接触凭据。
 *
 * 后端已经给出 self_check_state 时，前端只消费后端结论，不再用本地口径
 * 重复判定；没有后端结论的历史/特殊渠道才回退到本地只读自洽检查。
 *
 * 判定口径（逐维度：per-unit 单值 / token input+output 双维）：
 * 1. 渠道售价来源必须可信（canDisplayChannelPrice）——官方参考价、倍率推导
 *    回落等判错误，禁止把非渠道价冒充渠道售价。
 * 2. 渠道折扣 = 渠道售价 ÷ 渠道原价，优特折扣 = 优特售价 ÷ 优特原价。
 *    分母与倍率必须为正有限值；倍率 ≥1 是合法加价（如折扣加点 ⑥=④+0.1×②
 *    与高倍率分组），与定价引擎口径一致，不判错误。
 * 3. 关键维度缺失或不可判定一律 fail-closed 判错误，不允许静默显示正确。
 *    优特售价「未配置」是合法未定价状态，不判错。
 *
 * 状态流：任一否决条件命中即 error；其余 correct。
 */
export type PriceReviewStatus = 'correct' | 'error'

export type PriceReviewReasons = {
  /** 渠道售价来源不可信（非白名单渠道报价）。 */
  untrustedChannelQuote: boolean
  /** 渠道原价非正/非有限，或渠道折扣非正/非有限。 */
  channelDiscountInvalid: boolean
  /** 优特原价非正/非有限，或已配置优特折扣非正/非有限。 */
  uterDiscountInvalid: boolean
  /** 缺少必要维度，无法自动判定（fail-closed）。 */
  missingDimension: boolean
  /** 后端统一核验判定该行算术或价格来源不自洽。 */
  backendSelfCheckFailed: boolean
}

export type PriceReviewVerdict = {
  status: PriceReviewStatus
  reasons: PriceReviewReasons
  /** 命中的原因码，供 UI 展示具体错误原因。 */
  codes: Array<keyof PriceReviewReasons>
}

function hasConfiguredValue(amounts: DiscountAmounts): boolean {
  return (
    amounts.perUnit !== undefined ||
    amounts.input !== undefined ||
    amounts.output !== undefined
  )
}

type PairCheck = { valid: boolean; missing: boolean }

/** 逐维判断一对金额是否构成合法折扣（售价/原价为正的有限值）。 */
function discountValid(
  numerator: DiscountAmounts,
  denominator: DiscountAmounts
): PairCheck {
  const usePerUnit =
    numerator.perUnit !== undefined || denominator.perUnit !== undefined
  if (usePerUnit) {
    return checkPair(numerator.perUnit, denominator.perUnit)
  }
  const pairs: PairCheck[] = [
    checkPair(numerator.input, denominator.input),
    checkPair(numerator.output, denominator.output),
  ]
  // 两边都无值时视为缺失；单边有值即进入逐维校验。
  if (pairs.every((pair) => pair.missing)) {
    return { valid: false, missing: true }
  }
  return {
    valid: pairs.every((pair) => pair.valid),
    missing: pairs.some((pair) => pair.missing),
  }
}

function checkPair(
  sale: number | undefined,
  original: number | undefined
): PairCheck {
  // 单维度计费模型（按张/按秒）的 token 双维里，未参与的维度两侧都是
  // 0/缺失——这是合法形态，不是缺价；只有单边有值或存在非法正值才判问题。
  const saleAbsent = sale === undefined || sale === 0
  const originalAbsent = original === undefined || original === 0
  if (saleAbsent && originalAbsent) {
    return { valid: true, missing: false }
  }
  if (sale === undefined || original === undefined) {
    return { valid: false, missing: true }
  }
  if (
    !Number.isFinite(sale) ||
    !Number.isFinite(original) ||
    original <= 0 ||
    sale <= 0
  ) {
    return { valid: false, missing: false }
  }
  return { valid: true, missing: false }
}

/**
 * 复核一行价格是否自洽。仅依赖该行已下发的字段，不访问上游账号、不发请求。
 */
export function reviewPricingRow(
  item: ChannelModelPricingRecord
): PriceReviewVerdict {
  const emptyReasons: PriceReviewReasons = {
    untrustedChannelQuote: false,
    channelDiscountInvalid: false,
    uterDiscountInvalid: false,
    missingDimension: false,
    backendSelfCheckFailed: false,
  }
  if (item.self_check_state === 'INCORRECT') {
    const reasons: PriceReviewReasons = {
      ...emptyReasons,
      backendSelfCheckFailed: true,
    }
    return { status: 'error', reasons, codes: ['backendSelfCheckFailed'] }
  }
  if (item.self_check_state === 'CORRECT') {
    return { status: 'correct', reasons: emptyReasons, codes: [] }
  }

  const channelOriginal = amountsFromTier(item.official?.channel_original_price)
  const uterOriginal = amountsFromTier(item.official?.card_original_price)
  const channelSale = amountsFromQuote(item.upstream_quote)
  const uterSale = amountsFromInternal(item.internal)

  const untrustedChannelQuote = !canDisplayChannelPrice(item)
  const channelCheck = discountValid(channelSale, channelOriginal)
  const uterConfigured = hasConfiguredValue(uterSale)
  const uterCheck = discountValid(uterSale, uterOriginal)

  const reasons: PriceReviewReasons = {
    untrustedChannelQuote,
    channelDiscountInvalid: !channelCheck.valid && !channelCheck.missing,
    uterDiscountInvalid:
      uterConfigured && !uterCheck.valid && !uterCheck.missing,
    missingDimension:
      channelCheck.missing || (uterConfigured && uterCheck.missing),
    backendSelfCheckFailed: false,
  }

  const codes = (
    Object.keys(reasons) as Array<keyof PriceReviewReasons>
  ).filter((code) => reasons[code])

  return {
    status: codes.length === 0 ? 'correct' : 'error',
    reasons,
    codes,
  }
}
