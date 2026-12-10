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
 * 六价基准的 i18n key（2026-12-09 优特-Router 重命名）。
 *
 * 优特-Router（类型 1002）用新名字，且不再出现旧名字：
 *   ①官网官方价 ②Router官方价 ③Dreamrouter目录价
 *   ④Dreamrouter销售价 ⑤Router采购价 ⑥Router销售价
 * 其他渠道（含 Uter.api / Uter-Claude / Uter-GPT）保持原有 key 不变。
 *
 * 基准身份（basis）不因改名改变：official/uter_official/channel_original/
 * channel/current 仍是同一组价格来源，这里只换显示名，绝不参与计算或落库。
 */
export type PriceBasis =
  | 'official'
  | 'uter_official'
  | 'channel_original'
  | 'channel'
  | 'current'

const OLD_KEYS: Record<PriceBasis, string> = {
  official: 'Vendor official price',
  uter_official: 'Uter official price',
  channel_original: 'Channel original price',
  channel: 'Channel sale price',
  current: 'Uter sale price',
}

const ROUTER_KEYS: Record<PriceBasis, string> = {
  official: 'Vendor official price',
  uter_official: 'Router official price',
  channel_original: 'Dreamrouter catalogue price',
  channel: 'Dreamrouter sale price',
  current: 'Router sale price',
}

export function priceBasisI18nKey(
  basis: PriceBasis,
  channelType?: number | null
): string {
  return channelType === CHANNEL_TYPE_UTER_ROUTE
    ? ROUTER_KEYS[basis] ?? OLD_KEYS[basis]
    : OLD_KEYS[basis]
}

/** 六价预览表的列标签 i18n key，按渠道类型选择新旧命名。 */
export function sixPriceColumnI18nKey(
  column: 'official' | 'uter_official' | 'channel_original' | 'channel',
  channelType?: number | null
): string {
  return priceBasisI18nKey(column, channelType)
}

/** 优特-Router 是否使用新六价命名。 */
export function usesRouterPriceNames(channelType?: number | null): boolean {
  return channelType === CHANNEL_TYPE_UTER_ROUTE
}
