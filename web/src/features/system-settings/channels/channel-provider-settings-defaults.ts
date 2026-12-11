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
import type { ChannelProviderSettings } from '../types'
import {
  DEFAULT_CREDIT_PURCHASE_COST_RATE,
  DEFAULT_UTER_BAILIAN_CREDIT_PURCHASE_COST_RATE,
  DEFAULT_UTER_CLAUDE_CREDIT_PURCHASE_COST_RATE,
  DEFAULT_UTER_GPT_CREDIT_PURCHASE_COST_RATE,
  DEFAULT_UTER_ROUTE_CREDIT_PURCHASE_COST_RATE,
} from './channel-provider-settings-form'

// getOptionValue only keeps keys declared here. Every provider field that must
// survive a page reload has to be listed, including the independent API address.
export const defaultChannelProviderSettings: ChannelProviderSettings = {
  ChannelProviderCredentialMasks: '{}',
  'channel_provider.featured.login_url': '',
  'channel_provider.featured.username': '',
  'channel_provider.featured.password': '',
  'channel_provider.featured.api_key': '',
  'channel_provider.featured.api_url': '',
  'channel_provider.subscription.login_url': '',
  'channel_provider.subscription.username': '',
  'channel_provider.subscription.password': '',
  'channel_provider.subscription.api_key': '',
  'channel_provider.subscription.api_url': '',
  // 历史 subscription 分组保留用于既有 64 渠道；66/67 使用下面独立分组。
  'channel_provider.uterclaude.login_url': '',
  'channel_provider.uterclaude.username': '',
  'channel_provider.uterclaude.password': '',
  'channel_provider.uterclaude.api_key': '',
  'channel_provider.uterclaude.api_url': '',
  'channel_provider.utergpt.login_url': '',
  'channel_provider.utergpt.username': '',
  'channel_provider.utergpt.password': '',
  'channel_provider.utergpt.api_key': '',
  'channel_provider.utergpt.api_url': '',
  // Uter-Bailian (68) 独立凭据分组，不共用 bailian 分组。
  'channel_provider.uterbailian.login_url': '',
  'channel_provider.uterbailian.username': '',
  'channel_provider.uterbailian.password': '',
  'channel_provider.uterbailian.api_key': '',
  'channel_provider.uterbailian.api_url': '',
  'channel_provider.uterbailian.access_key_id': '',
  'channel_provider.uterbailian.access_key_secret': '',
  // Uter-API 充值成本率：优特进价 = 渠道原价 × 分组倍率 × 该系数 ÷ 实时汇率。
  // 默认值与后端 operation_setting.DefaultUterAPICreditPurchaseCostRate 一致。
  UterAPICreditPurchaseCostRate: DEFAULT_CREDIT_PURCHASE_COST_RATE,
  // Uter-Router 充值成本率：实测充值 ¥68.86 到账 $10 额度美元。
  // 默认值与后端 operation_setting.DefaultUterRouteCreditPurchaseCostRate 一致。
  UterRouteCreditPurchaseCostRate: DEFAULT_UTER_ROUTE_CREDIT_PURCHASE_COST_RATE,
  // Uter-Claude / Uter-GPT 各自独立，默认均为 1.0304。
  UterClaudeCreditPurchaseCostRate:
    DEFAULT_UTER_CLAUDE_CREDIT_PURCHASE_COST_RATE,
  UterGPTCreditPurchaseCostRate: DEFAULT_UTER_GPT_CREDIT_PURCHASE_COST_RATE,
  // Uter-Bailian 上游以人民币计价，充值 ¥1 得 ¥1 额度，独立默认系数 1.0。
  UterBailianCreditPurchaseCostRate:
    DEFAULT_UTER_BAILIAN_CREDIT_PURCHASE_COST_RATE,
}
