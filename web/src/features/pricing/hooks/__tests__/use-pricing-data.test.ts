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
