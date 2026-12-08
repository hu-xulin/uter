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

import {
  backendVerifiedTierRatio,
  backendVerifiedVariableRatio,
} from '../lib/backend-comparison'
import type { PricingComparisonResult } from '../types'

const resultWith = (
  dimensions: PricingComparisonResult['dimensions']
): PricingComparisonResult => ({
  model: 'task-tier-model',
  dimensions,
  badge: { visible: false },
  verification_status: 'VERIFIED',
  freshness_status: 'CURRENT_VERIFIED',
})

describe('task tier and dynamic dimensions use backend comparison only', () => {
  const dimensionCases = [
    ['input', 'p'],
    ['output', 'c'],
    ['cache_read', 'cr'],
    ['cache_write', 'cc'],
    ['per_second', 'seconds'],
    ['per_image', 'image_count'],
  ] as const

  it.each(dimensionCases)(
    'maps %s dimension to variable %s',
    (dimension, variable) => {
      const result = resultWith({
        [dimension]: {
          official: '1',
          utter: '0.8',
          ratio: '0.8',
          status: 'VERIFIED',
        },
      })
      expect(backendVerifiedVariableRatio(result, variable)).toBe('0.8')
    }
  )

  it('never derives a tier ratio from a normal dimension', () => {
    const result = resultWith({
      input: { official: '1', utter: '0.8', ratio: '0.8', status: 'VERIFIED' },
    })
    expect(backendVerifiedTierRatio(result, '720p')).toBeUndefined()
  })

  it('accepts a backend tier dimension when one is provided', () => {
    const result = resultWith({
      'tier:720p': {
        official: '0.135135',
        utter: '0.081081',
        ratio: '0.6',
        status: 'VERIFIED',
      },
    })
    expect(backendVerifiedTierRatio(result, '720P')).toBe('0.6')
  })
})

describe('long cache write badge mapping', () => {
  it('maps cc1h to the backend cache_write_1h dimension', () => {
    const result = resultWith({
      cache_write_1h: {
        official: '8',
        utter: '3.2',
        ratio: '0.4',
        status: 'VERIFIED',
      },
    })
    expect(backendVerifiedVariableRatio(result, 'cc1h')).toBe('0.4')
  })

  it('maps cc12h to the backend cache_write_12h dimension', () => {
    const result = resultWith({
      cache_write_12h: {
        official: '8',
        utter: '2.4',
        ratio: '0.3',
        status: 'VERIFIED',
      },
    })
    expect(backendVerifiedVariableRatio(result, 'cc12h')).toBe('0.3')
  })

  it('never falls back to 5m cache_write when 1h is absent', () => {
    const result = resultWith({
      cache_write: {
        official: '1',
        utter: '0.8',
        ratio: '0.8',
        status: 'VERIFIED',
      },
    })
    expect(backendVerifiedVariableRatio(result, 'cc1h')).toBeUndefined()
  })
})
