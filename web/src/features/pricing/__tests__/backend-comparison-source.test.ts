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
import { readFileSync } from 'node:fs'

import { describe, expect, it } from 'vitest'

import { FILTER_ALL } from '../constants'
import {
  backendComparisonDimensionKey,
  backendRatioTitle,
  compareBackendRatios,
  formatBackendRatio,
  pricingComparisonKey,
} from '../lib/backend-comparison'
import type { PricingModel } from '../types'

function source(path: string): string {
  return readFileSync(new URL(path, import.meta.url), 'utf8')
}

describe('backend comparison is the only display source', () => {
  it('keeps the local discount algorithm out of every production display path', () => {
    const files = [
      '../components/discount-tag.tsx',
      '../index.tsx',
      '../lib/filters.ts',
      '../hooks/use-pricing-comparison.tsx',
      '../hooks/use-pricing-comparison-hooks.ts',
    ]
    for (const file of files) {
      expect(source(file), file).not.toContain('getDiscountInfo')
    }
    expect(source('../index.tsx')).not.toContain('usePricingComparisonShadow')
    const comparisonHook = source('../hooks/use-pricing-comparison-hooks.ts')
    expect(comparisonHook).toContain('getPricingComparisonBatch(')
    // N+1 逐模型请求会打满按 IP 的全局 API 限流并触发 429。
    expect(comparisonHook).not.toContain('getPricingComparison({')
  })

  it('keeps the shadow algorithm under an explicit retirement threshold', () => {
    const shadow = source('../lib/comparison-shadow.ts')
    expect(shadow).toContain(
      'SHADOW_PHASE_TWO_MIN_COMPARABLE_SAMPLES = 100'
    )
    expect(shadow).toContain('SHADOW_PHASE_TWO_MAX_MISMATCH_RATE = 0')
    expect(shadow).toContain('comparisonShadowEnabled()')
  })

  it('formats and compares ratios as decimal strings', () => {
    expect(formatBackendRatio('1')).toBe('1.0')
    expect(formatBackendRatio('0.7000000000000001')).toBe('0.7')
    expect(formatBackendRatio('NaN')).toBeNull()
    expect(backendRatioTitle('0.998')).toBe('0%')
    expect(backendRatioTitle('1.05')).toBe('+5%')
    expect(compareBackendRatios('0.2', '0.3')).toBeLessThan(0)
    expect(compareBackendRatios('0.10', '0.1')).toBe(0)
  })

  it('binds the result cache to model, channel, group and price version', () => {
    const model: PricingModel = {
      id: 1,
      model_name: 'example-model',
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
      channel_ids: [7],
      pricing_version: 'v1',
    }
    const key = pricingComparisonKey(model, FILTER_ALL, 7)
    expect(key).toContain('example-model')
    expect(pricingComparisonKey(model, FILTER_ALL, 7)).toBe(key)
    expect(pricingComparisonKey(model, 'vip', 7)).not.toBe(key)
    expect(pricingComparisonKey(model, FILTER_ALL, 8)).not.toBe(key)
    expect(
      pricingComparisonKey({ ...model, pricing_version: 'v2' }, FILTER_ALL, 7)
    ).not.toBe(key)
  })

  it('isolates keys by the backend price-condition scope', () => {
    const model: PricingModel = {
      id: 2,
      model_name: 'scoped-model',
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
      channel_ids: [9],
      pricing_version: 'v1',
      price_comparison_scope: 'USD per_1m_tokens tier=standard region=us-east-1',
    }
    const base = pricingComparisonKey(model, FILTER_ALL, 9)
    expect(base).not.toBe(
      pricingComparisonKey(
        { ...model, price_comparison_scope: 'USD per_1m_tokens tier=standard region=eu-west-1' },
        FILTER_ALL,
        9
      )
    )
    expect(base).not.toBe(
      pricingComparisonKey(
        { ...model, price_comparison_scope: 'USD per_1m_tokens tier=batch region=us-east-1' },
        FILTER_ALL,
        9
      )
    )
    expect(base).not.toBe(
      pricingComparisonKey(
        {
          ...model,
          price_comparison_scope:
            'USD per_1m_tokens tier=standard region=us-east-1 deployment=deployment-b',
        },
        FILTER_ALL,
        9
      )
    )
  })
})

describe('backendComparisonDimensionKey', () => {
  it('maps every displayed token dimension to its own backend dimension', () => {
    const cases: Array<[Parameters<typeof backendComparisonDimensionKey>[0], string | undefined]> = [
      ['input', 'input'],
      ['output', 'output'],
      ['cache', 'cache_read'],
      ['create_cache', 'cache_write'],
      ['image', 'image'],
      ['audio_input', 'audio_input'],
      ['audio_output', 'audio_output'],
      ['per_image', 'per_image'],
      ['per_second', 'per_second'],
      ['request', 'request'],
    ]
    for (const [type, expected] of cases) {
      expect(backendComparisonDimensionKey(type)).toBe(expected)
    }
  })

  it('keeps token image and per-image billing isolated', () => {
    expect(backendComparisonDimensionKey('image')).not.toBe(
      backendComparisonDimensionKey('per_image')
    )
  })
})
