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
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { DiscountTag } from '../components/discount-tag'
import {
  backendMarkupText,
  backendVerifiedRawDimensionRatio,
} from '../lib/backend-comparison'
import type { PricingComparisonResult, PricingModel } from '../types'

function pricingModel(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'example-model',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 3,
    enable_groups: ['default'],
    group_ratio: { default: 1 },
    ...overrides,
  }
}

const official = (modelRatio: number) => ({
  'example-model': { model_ratio: modelRatio },
})

function backend(
  ratio: string,
  basis = 'TOKEN_RATIO'
): PricingComparisonResult {
  return {
    model: 'example-model',
    dimensions: {},
    badge: { visible: true, ratio, basis },
    verification_status: 'VERIFIED',
    freshness_status: 'CURRENT_VERIFIED',
  }
}

/** 后端明确拒绝比价时角标必须静默，不能被本地字段重新算出一个数。 */
function notComparable(): PricingComparisonResult {
  return {
    ...backend(''),
    badge: { visible: false, basis: 'NOT_COMPARABLE' },
  }
}

describe('DiscountTag consumes only the backend comparison result', () => {
  it('renders a discount from the backend decimal ratio', () => {
    render(
      <DiscountTag
        model={pricingModel({ model_ratio: 0.9 })}
        officialPrices={official(1)}
        comparison={backend('0.9000')}
      />
    )
    const badge = screen.getByText('x0.9')
    expect(badge).toHaveClass('bg-success-hover')
    expect(badge).toHaveClass('text-on-emphasis')
    expect(badge).not.toHaveClass('bg-success-soft')
    expect(badge).toHaveAttribute('title', '-10%')
  })

  it('writes discounts and markups with the same backend multiplier notation', () => {
    const { unmount } = render(
      <DiscountTag
        model={pricingModel({ model_ratio: 0.6 })}
        comparison={backend('0.6')}
      />
    )
    expect(screen.getByText('x0.6')).toBeVisible()
    unmount()

    render(
      <DiscountTag
        model={pricingModel({ model_ratio: 0.75 })}
        comparison={backend('0.75')}
      />
    )
    expect(screen.getByText('x0.75')).toBeVisible()
  })

  it('renders a markup from the backend ratio with destructive color', () => {
    render(
      <DiscountTag
        model={pricingModel({ model_ratio: 1.05 })}
        comparison={backend('1.05')}
      />
    )
    const badge = screen.getByText('x1.05')
    expect(badge).toHaveClass('bg-destructive-hover')
    expect(badge).toHaveClass('text-on-emphasis')
    expect(badge).not.toHaveClass('bg-success-hover')
    expect(badge).toHaveAttribute('title', '+5%')
  })

  it('renders a neutral x1.0 when the backend ratio rounds to one', () => {
    render(<DiscountTag model={pricingModel()} comparison={backend('1')} />)
    const badge = screen.getByText('x1.0')
    expect(badge).toHaveClass('bg-muted')
    expect(badge).toHaveClass('text-fg-secondary')
    expect(badge).not.toHaveClass('bg-destructive-hover')
    expect(badge).not.toHaveClass('bg-success-hover')
    expect(badge).toHaveAttribute('title', '0%')
  })

  it.each([
    ['1.002', 'x1.0'],
    ['0.998', 'x1.0'],
  ])('rounds backend ratio %s to %s without float noise', (ratio, expected) => {
    render(<DiscountTag model={pricingModel()} comparison={backend(ratio)} />)
    expect(screen.getByText(expected)).toBeVisible()
    expect(screen.getByText(expected)).toHaveAttribute('title', '0%')
  })

  it('never recomputes a badge from officialPrices when the backend result is missing', () => {
    const { container } = render(
      <DiscountTag
        model={pricingModel({ model_ratio: 0.9 })}
        officialPrices={official(1)}
      />
    )
    expect(container).toBeEmptyDOMElement()
  })

  it('stays silent when the backend result is NOT_COMPARABLE', () => {
    const { container } = render(
      <DiscountTag
        model={pricingModel({ model_ratio: 0.9 })}
        officialPrices={official(1)}
        comparison={notComparable()}
      />
    )
    expect(container).toBeEmptyDOMElement()
  })

  it('rejects a malformed backend ratio instead of falling back to local math', () => {
    const { container } = render(
      <DiscountTag
        model={pricingModel({ model_ratio: 0.9 })}
        officialPrices={official(1)}
        comparison={backend('NaN')}
      />
    )
    expect(container).toBeEmptyDOMElement()
  })

  it('uses the backend ratio even when it disagrees with model fields', () => {
    render(
      <DiscountTag
        model={pricingModel({ model_ratio: 0.9 })}
        officialPrices={official(1)}
        comparison={backend('1.2', 'PER_SECOND')}
      />
    )
    expect(screen.getByText('x1.2')).toBeVisible()
    expect(screen.queryByText('x0.9')).not.toBeInTheDocument()
  })

  it.each([
    {
      kind: '普通 token 模型',
      ratio: '0.7',
      basis: 'TOKEN_RATIO',
      expected: 'x0.7',
      title: '-30%',
    },
    {
      kind: '多档任务模型',
      ratio: '0.7000000000000001',
      basis: 'FIRST_TIER:720P',
      expected: 'x0.7',
      title: '-30%',
    },
    {
      kind: '分时模型',
      ratio: '0.55',
      basis: 'TOKEN_TIER',
      expected: 'x0.55',
      title: '-45%',
    },
    {
      kind: '图片模型',
      ratio: '0.25',
      basis: 'PER_IMAGE',
      expected: 'x0.25',
      title: '-75%',
    },
    {
      kind: '按秒视频模型',
      ratio: '0.7',
      basis: 'PER_SECOND',
      expected: 'x0.7',
      title: '-30%',
    },
  ])(
    'renders $kind exactly from the backend ratio',
    ({ ratio, basis, expected, title }) => {
      render(
        <DiscountTag
          model={pricingModel()}
          comparison={backend(ratio, basis)}
        />
      )
      const badge = screen.getByText(expected)
      expect(badge).toBeVisible()
      expect(badge).toHaveAttribute('title', title)
    }
  )
})

describe('backend-only markup text', () => {
  const resultFor = (ratio?: string): PricingComparisonResult => ({
    model: 'example-model',
    dimensions: {
      input: {
        official: '1.000000',
        utter: ratio ?? '',
        ratio,
        status: ratio ? 'VERIFIED' : 'UNVERIFIED',
      },
    },
    badge: { visible: Boolean(ratio), ratio },
    verification_status: 'VERIFIED',
    freshness_status: 'CURRENT_VERIFIED',
  })

  it.each([
    ['1.05', '1.05'],
    ['1.10', '1.1'],
    ['1.002', null],
    ['0.90', null],
    [undefined, null],
  ])('后端 ratio=%s → 溢价文本 %s', (ratio, expected) => {
    const raw = backendVerifiedRawDimensionRatio(resultFor(ratio), 'input')
    expect(backendMarkupText(raw)).toBe(expected)
  })
})
