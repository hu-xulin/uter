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
import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { getPricingComparison } from '../api'
import { usePricingComparisonShadow } from '../hooks/use-pricing-comparison-shadow'
import { comparisonChannelID } from '../lib/comparison-shadow'
import type { PricingComparisonResult, PricingModel } from '../types'

vi.mock('@/lib/api', () => ({
  api: { get: vi.fn(), post: vi.fn() },
}))

const backend: PricingComparisonResult = {
  model: 'example-model',
  dimensions: {},
  badge: { visible: true, ratio: '0.9', basis: 'TOKEN_RATIO' },
  verification_status: 'VERIFIED',
  freshness_status: 'CURRENT_VERIFIED',
}

function model(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'example-model',
    quota_type: 0,
    model_ratio: 0.9,
    completion_ratio: 3,
    enable_groups: ['default'],
    group_ratio: { default: 1 },
    ...overrides,
  }
}

describe('pricing comparison shadow is retired', () => {
  beforeEach(() => {
    vi.mocked(api.get).mockReset()
    vi.mocked(api.post).mockReset()
  })

  it('does not run any local comparison or audit request', () => {
    renderHook(() =>
      usePricingComparisonShadow(
        [model({ channel_ids: [42] })],
        { 'example-model': { model_ratio: 1 } },
        'all',
        true
      )
    )
    expect(api.get).not.toHaveBeenCalled()
    expect(api.post).not.toHaveBeenCalled()
  })

  it('keeps the backend single-model API query contract', async () => {
    vi.mocked(api.get).mockResolvedValueOnce({ data: { data: backend } })
    const at = new Date('2026-12-04T10:30:00.000Z')

    await getPricingComparison({
      model: 'example-model',
      channelId: 42,
      group: 'all',
      dimension: 'input',
      at,
    })

    const url = vi.mocked(api.get).mock.calls[0][0]
    expect(url).toContain('/api/pricing/comparison?')
    expect(url).toContain('model=example-model')
    expect(url).toContain('channel_id=42')
    expect(url).toContain('dimension=input')
    expect(url).toContain('at=2026-12-04T10%3A30%3A00.000Z')
  })

  it('still resolves the stable channel ID for comparison cache keys', () => {
    expect(comparisonChannelID(model({ channel_ids: [42] }))).toBe(42)
    expect(
      comparisonChannelID(model({ channel_prices_by_id: { '7': {} as never } }))
    ).toBe(7)
  })
})
