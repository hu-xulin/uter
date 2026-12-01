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

import { hasOnlyNonBillableChannelPrices } from '../lib/price'
import type { PricingModel } from '../types'

/**
 * qwen3.7-flash-2026-07-15 is official_only: its channel row carries no
 * billable sale price, so the card shows the global fallback model_ratio
 * (37.5). The multi-tier official row used to render x2497.5 / x624.38 by
 * dividing that fallback against the preset token price. The row markup must
 * be suppressed for such non-billable channels, exactly like the title badge.
 */
describe('row markup suppression for non-billable channels', () => {
  const officialOnlyModel = {
    id: 1,
    model_name: 'qwen3.7-flash-2026-07-15',
    quota_type: 0,
    model_ratio: 37.5,
    completion_ratio: 0,
    enable_groups: ['default'],
    group_ratio: { default: 1 },
    channel_prices: {
      '\u963f\u91cc\u767e\u7ec3': {
        name: '\u963f\u91cc\u767e\u7ec3',
        status: 'official_only',
        quota_type: -1,
        official_tiers: [
          { label: '0<Token\u226432K', usd: 0.03003 },
          { label: '32K<Token\u2264256K', usd: 0.12012 },
        ],
      },
    },
  } as unknown as PricingModel

  it('detects the channel as non-billable even without a top-level status', () => {
    expect(hasOnlyNonBillableChannelPrices(officialOnlyModel)).toBe(true)
  })

  it('does not flag a configured channel with a real sale price', () => {
    const configured = {
      ...officialOnlyModel,
      channel_prices: {
        '\u963f\u91cc\u767e\u7ec3': {
          name: '\u963f\u91cc\u767e\u7ec3',
          status: 'configured',
          quota_type: 0,
          model_ratio: 0.012,
          official_model_ratio: 0.015,
        },
      },
    } as unknown as PricingModel
    expect(hasOnlyNonBillableChannelPrices(configured)).toBe(false)
  })
})
