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
import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { DiscountTag } from '../components/discount-tag'
import { backendBadgeViewFromResult } from '../lib/backend-comparison'
import type { PricingComparisonResult, PricingModel } from '../types'

const model: PricingModel = {
  id: 1,
  model_name: 'contract-model',
  quota_type: 0,
  model_ratio: 1,
  completion_ratio: 3,
  enable_groups: ['default'],
  group_ratio: { default: 1 },
}

function result(
  overrides: Partial<PricingComparisonResult> = {}
): PricingComparisonResult {
  return {
    model: 'contract-model',
    dimensions: {},
    badge: { visible: true, ratio: '0.8000', basis: 'TOKEN_RATIO' },
    verification_status: 'VERIFIED',
    freshness_status: 'CURRENT_VERIFIED',
    ...overrides,
  }
}

describe('前端角标状态契约：visible 不是唯一真源', () => {
  it('VERIFIED + CURRENT_VERIFIED + visible 才产出角标数据', () => {
    expect(backendBadgeViewFromResult(result())).toMatchObject({
      ratio: 0.8,
      text: '0.8',
    })
  })

  it('visible=true 但 UNVERIFIED 的矛盾响应被拒绝', () => {
    expect(
      backendBadgeViewFromResult(result({ verification_status: 'UNVERIFIED' }))
    ).toBeNull()
  })

  it('visible=true 但 STALE 的矛盾响应被拒绝', () => {
    expect(
      backendBadgeViewFromResult(result({ freshness_status: 'STALE' }))
    ).toBeNull()
  })

  it('visible=true 但状态字段缺失按未验证处理', () => {
    expect(
      backendBadgeViewFromResult(
        result({ verification_status: '', freshness_status: '' })
      )
    ).toBeNull()
  })

  it('状态大小写与空格归一化后仍可正确展示', () => {
    expect(
      backendBadgeViewFromResult(
        result({
          verification_status: ' verified ',
          freshness_status: 'current_verified',
        })
      )
    ).not.toBeNull()
  })

  it('NOT_COMPARABLE 响应不展示数值角标', () => {
    expect(
      backendBadgeViewFromResult(
        result({ badge: { visible: false, basis: 'NOT_COMPARABLE' } })
      )
    ).toBeNull()
  })

  it('DOM：矛盾响应不渲染 x0.8', () => {
    const { container } = render(
      <DiscountTag
        model={model}
        comparison={result({
          verification_status: 'UNVERIFIED',
          freshness_status: 'STALE',
        })}
      />
    )
    expect(container.textContent).not.toContain('x0.8')
  })

  it('DOM：状态与角标一致时渲染 x0.8', () => {
    const { container } = render(
      <DiscountTag model={model} comparison={result()} />
    )
    expect(container.textContent).toContain('x0.8')
  })
})
