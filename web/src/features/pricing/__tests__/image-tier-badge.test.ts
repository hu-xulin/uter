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

import { getDiscountInfo } from '../lib/price'
import type { PricingModel } from '../types'

/**
 * Bailian qwen-image-3.0-pro is billed per image (image_count / input_image_count
 * unitPrices) even though quota_type is 0. Its storefront `model_ratio` (37.5)
 * is a nominal fallback, not the effective price. Comparing it against the
 * preset's token ratio (0.0015) used to render an absurd x24975 markup badge.
 */
const perImageModel = {
  id: 1,
  model_name: 'qwen-image-3.0-pro',
  quota_type: 0,
  model_ratio: 37.5,
  completion_ratio: 0,
  enable_groups: ['default'],
  group_ratio: { default: 1 },
  billing_plugin_variants: [
    {
      plugin_key: 'alibaba',
      plugin_name: 'Alibaba Bailian',
      billing_expr:
        'tier("qwen-image-3-pro", u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.074962518741 : 0.03748125937) + u("input_image_count") * 0.00299850075)',
      billing_mode: 'tiered_expr',
      billing_usage_schema: {
        image_count: { type: 'number', unit: 'count' },
        input_image_count: { type: 'number', unit: 'count' },
        output_image_type: {
          enum: ['qima_output_1k', 'qima_output_2k'],
        },
      },
    },
  ],
} as unknown as PricingModel

describe('per-image dynamic pricing badge', () => {
  it('does not render an absurd markup from nominal model_ratio', () => {
    const info = getDiscountInfo(
      perImageModel,
      {
        'qwen-image-3.0-pro': {
          model_ratio: 0.0015015015015015015,
          official_price_per_image: 0.003003003003003003,
        },
      },
      'default'
    )
    expect(info.markup).toBeNull()
    expect(info.ratio).toBeNull()
  })
})


describe('non-configured channel price badge', () => {
  it.each(['needs_review', 'official_only'])(
    'does not derive markup from the global fallback ratio when status=%s',
    (status) => {
      const model = {
        id: 2,
        model_name: 'qwen3.7-flash-2026-07-15',
        quota_type: 0,
        model_ratio: 37.5,
        completion_ratio: 0,
        enable_groups: ['default'],
        group_ratio: { default: 1 },
        channel_pricing_status: status,
      } as unknown as PricingModel
      const info = getDiscountInfo(
        model,
        {
          'qwen3.7-flash-2026-07-15': {
            model_ratio: 0.015015015015015015,
            completion_ratio: 4,
          },
        },
        'default'
      )
      expect(info.markup).toBeNull()
      expect(info.ratio).toBeNull()
    }
  )

  it('does not derive markup from billing_expr when status is needs_review', () => {
    const model = {
      id: 3,
      model_name: 'qwen-plus',
      quota_type: 0,
      model_ratio: 37.5,
      completion_ratio: 0,
      enable_groups: ['default'],
      group_ratio: { default: 1 },
      channel_pricing_status: 'needs_review',
      billing_expr:
        'param("enable_thinking") == true ? tier("thinking_0_256k", p * 0.4 + cr * 0.08) : tier("normal", p * 0.4 + cr * 0.08)',
    } as unknown as PricingModel
    const info = getDiscountInfo(
      model,
      { 'qwen-plus': { model_ratio: 0.4, completion_ratio: 2.5 } },
      'default'
    )
    expect(info.markup).toBeNull()
    expect(info.ratio).toBeNull()
  })
})

describe('unselected channel with non-billable rows', () => {
  it.each(['official_only', 'needs_review'])(
    'does not derive markup from the global fallback when the only row is %s',
    (status) => {
      const model = {
        id: 4,
        model_name: 'qwen3.7-flash-2026-07-15',
        quota_type: 0,
        model_ratio: 37.5,
        completion_ratio: 0,
        enable_groups: ['default'],
        group_ratio: { default: 1 },
        channel_prices: {
          '\u963f\u91cc\u767e\u7ec3': {
            name: '\u963f\u91cc\u767e\u7ec3',
            status,
            quota_type: -1,
            official_model_ratio: 0.015015015015015015,
          },
        },
      } as unknown as PricingModel
      const info = getDiscountInfo(
        model,
        {
          'qwen3.7-flash-2026-07-15': {
            model_ratio: 0.1,
            completion_ratio: 4,
          },
        },
        'default'
      )
      expect(info.markup).toBeNull()
      expect(info.ratio).toBeNull()
    }
  )
})
