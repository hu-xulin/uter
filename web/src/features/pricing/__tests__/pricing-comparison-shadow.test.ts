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
import { renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { getPricingComparison } from '../api'
import {
  comparisonChannelID,
  compareShadowBadge,
} from '../lib/comparison-shadow'
import { getDiscountInfo } from '../lib/price'
import type { PricingComparisonResult, PricingModel } from '../types'
import { usePricingComparisonShadow } from '../hooks/use-pricing-comparison-shadow'

vi.mock('@/lib/api', () => ({
  api: { get: vi.fn(), post: vi.fn() },
}))

const backend = (
  ratio: string,
  basis = 'TOKEN_RATIO'
): PricingComparisonResult => ({
  model: 'example-model',
  dimensions: {},
  badge: { visible: true, ratio, basis },
  verification_status: 'VERIFIED',
  freshness_status: 'CURRENT_VERIFIED',
})

const batchResponse = (ratio: string) => ({
  data: {
    success: true,
    data: {
      results: [
        {
          model_name: 'example-model',
          channel_id: 42,
          result: backend(ratio),
        },
      ],
    },
  },
})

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

describe('pricing comparison shadow', () => {
  beforeEach(() => {
    vi.mocked(api.get).mockReset()
    vi.mocked(api.post).mockReset()
    vi.mocked(api.post).mockResolvedValue({ data: { success: true } })
  })

  it('compares the displayed two-decimal badge ratio', () => {
    const local = getDiscountInfo(model(), { 'example-model': { model_ratio: 1, official_usd_input: 2 } })
    expect(compareShadowBadge(local, backend('0.9000')).verdict).toBe('match')
    expect(compareShadowBadge(local, backend('0.8000')).verdict).toBe('mismatch')
  })

  it('records backend NOT_COMPARABLE as skipped instead of a fake pass', () => {
    const local = getDiscountInfo(model(), { 'example-model': { model_ratio: 1, official_usd_input: 2 } })
    const result = compareShadowBadge(local, {
      ...backend(''),
      badge: { visible: false, basis: 'NOT_COMPARABLE' },
    })
    expect(result.verdict).toBe('skipped')
    expect(result.reason).toBe('NOT_COMPARABLE')
  })

  it('builds the comparison API query with dimension and frozen time', async () => {
    const at = new Date('2026-12-04T10:30:00.000Z')
    vi.mocked(api.get).mockResolvedValueOnce({ data: { data: backend('0.9') } })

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

  it('persists every verdict so phase-two eligibility has a full denominator', async () => {
    vi.mocked(api.post).mockImplementation(async (url) =>
      url === '/api/pricing/comparison/batch'
        ? batchResponse('0.9')
        : { data: { success: true } }
    )

    const { unmount } = renderHook(() =>
      usePricingComparisonShadow(
        [model({ channel_ids: [42] })],
        { 'example-model': { model_ratio: 1, official_usd_input: 2 } },
        'all',
        true
      )
    )

    await waitFor(() => {
      expect(vi.mocked(api.post)).toHaveBeenCalledWith(
        '/api/pricing/comparison/shadow',
        expect.objectContaining({ verdict: expect.any(String) })
      )
    })
    expect(vi.mocked(api.post)).toHaveBeenCalledWith(
      '/api/pricing/comparison/shadow',
      expect.objectContaining({
        model: 'example-model',
        channel_id: 42,
        verdict: 'match',
        group: 'all',
      })
    )
    unmount()
  })

  it('reports mismatches with both ratios for audit', async () => {
    vi.mocked(api.post).mockImplementation(async (url) =>
      url === '/api/pricing/comparison/batch'
        ? batchResponse('0.8')
        : { data: { success: true } }
    )

    const { unmount } = renderHook(() =>
      usePricingComparisonShadow(
        [model({ channel_ids: [42] })],
        { 'example-model': { model_ratio: 1, official_usd_input: 2 } },
        'all',
        true
      )
    )

    await waitFor(() => {
      expect(vi.mocked(api.post)).toHaveBeenCalledWith(
        '/api/pricing/comparison/shadow',
        expect.objectContaining({ verdict: expect.any(String) })
      )
    })
    const reportCall = vi.mocked(api.post).mock.calls.find(
      ([url]) => url === '/api/pricing/comparison/shadow'
    )
    expect(reportCall).toBeDefined()
    const report = reportCall?.[1] as Record<string, unknown>
    expect(report.verdict).toBe('mismatch')
    expect(report.local_ratio).toBe('0.9')
    expect(report.backend_ratio).toBe('0.8')
    expect(report.reason).toBe('BADGE_RATIO_DIFFERS')
    unmount()
  })

  it('consumes the backend comparison result without changing local rendering', async () => {
    vi.mocked(api.post).mockImplementation(async (url) =>
      url === '/api/pricing/comparison/batch'
        ? batchResponse('0.9')
        : { data: { success: true } }
    )

    const { unmount } = renderHook(() =>
      usePricingComparisonShadow(
        [model({ channel_ids: [42] })],
        { 'example-model': { model_ratio: 1, official_usd_input: 2 } },
        'all',
        true
      )
    )

    await waitFor(() => {
      expect(vi.mocked(api.post)).toHaveBeenCalledWith(
        '/api/pricing/comparison/batch',
        expect.objectContaining({
          models: [{ model_name: 'example-model', channel_id: 42 }],
        })
      )
    })
    expect(comparisonChannelID(model({ channel_ids: [42] }))).toBe(42)
    unmount()
  })
})
