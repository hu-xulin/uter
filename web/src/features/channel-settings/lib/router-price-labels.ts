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
import { CHANNEL_TYPE_UTER_ROUTE } from '../constants'

/**
 * 六价基准的统一 i18n key（2026-12-10 三品牌全渠道统一命名）。
 *
 * 官网原价 / 渠道原价 / 优特原价 / 渠道售价 / 优特进价 / 优特售价
 * 对应价格来源：
 *   official         ① 官网原价（从大模型官网直接获取的官方价）
 *   channel_original ② 渠道原价（billing_expr 首档系数原值，factor=1，不含分组倍率）
 *   uter_official    ③ 优特原价（= ②，不计算充值成本率/汇率）
 *   channel          ④ 渠道售价（按渠道口径换算；Uter-Router 为 ② × group_ratio，不除汇率）
 *   purchase         ⑤ 优特进价（④ × 充值成本率）
 *   current          ⑥ 优特售价（定价规则产物）
 *
 * 基准身份（basis）不因改名改变：这里只换显示名，绝不参与计算或落库。
 */
export type PriceBasis =
  | 'official'
  | 'uter_official'
  | 'channel_original'
  | 'channel'
  | 'purchase'
  | 'current'

const SIX_PRICE_KEYS: Record<PriceBasis, string> = {
  official: 'Vendor official price',
  channel_original: 'Channel original price',
  uter_official: 'Uter original price',
  channel: 'Channel sale price',
  purchase: 'Uter purchase price',
  current: 'Uter sale price',
}

/**
 * 返回六价基准的展示 key。channelType 仅为兼容既有调用点保留：
 * 优特-Claude / 优特-GPT / 优特-Router 现在共用同一套命名。
 */
export function priceBasisI18nKey(
  basis: PriceBasis,
  _channelType?: number | null
): string {
  return SIX_PRICE_KEYS[basis]
}

/** 六价预览表的列标签 i18n key。 */
export function sixPriceColumnI18nKey(
  column:
    | 'official'
    | 'uter_official'
    | 'channel_original'
    | 'channel'
    | 'purchase'
): string {
  return SIX_PRICE_KEYS[column]
}

/** 是否使用优特-Router 专属六列预览布局（五类价格 + 渠道折扣；只影响列顺序，不影响命名）。 */
export function usesRouterPriceNames(channelType?: number | null): boolean {
  return channelType === CHANNEL_TYPE_UTER_ROUTE
}
