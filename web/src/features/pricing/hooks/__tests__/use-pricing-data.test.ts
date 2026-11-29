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

import { mergePricingDescriptions } from '../use-pricing-data'

describe('mergePricingDescriptions', () => {
  it('keeps the initial rows untouched while locale copies are still loading', () => {
    const rows: Array<{
      model_name: string
      description: string
      descriptions?: Record<string, string>
    }> = [
      { model_name: 'alpha', description: 'English alpha' },
      { model_name: 'beta', description: 'English beta' },
    ]

    expect(mergePricingDescriptions(rows, undefined)).toBe(rows)
  })

  it('attaches locale copies by model name once they arrive', () => {
    const rows: Array<{
      model_name: string
      description: string
      descriptions?: Record<string, string>
    }> = [{ model_name: 'alpha', description: 'English alpha' }]

    const merged = mergePricingDescriptions(rows, {
      alpha: { en: 'English alpha', zh: '中文 alpha' },
    })

    expect(merged).toHaveLength(1)
    expect(merged[0].descriptions).toEqual({
      en: 'English alpha',
      zh: '中文 alpha',
    })
    expect(rows[0].descriptions).toBeUndefined()
  })

  it('preserves an existing copy when the lazy bundle has no entry', () => {
    const rows = [
      {
        model_name: 'alpha',
        description: 'English alpha',
        descriptions: { en: 'English alpha' },
      },
    ]

    const merged = mergePricingDescriptions(rows, { beta: { en: 'Beta' } })

    expect(merged[0].descriptions).toEqual({ en: 'English alpha' })
  })
})
