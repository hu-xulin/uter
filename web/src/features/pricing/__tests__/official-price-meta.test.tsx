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

import { ModelPriceCell } from '../components/model-price-cell'
import { PriceMetricOfficial } from '../components/price-with-official'
import type { PricingComparisonResult, PricingModel } from '../types'

// 方案 §13.3：每张定价卡片必须显示官方价来源状态与生效时间。
// 这两项事实来自同一条官方价证据链，不能按展示需要自行推导；
// 状态缺失时 fail-closed 为 Unverified，不得静默当成已验证。
function model(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'official-meta-model',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 1,
    enable_groups: ['default'],
    ...overrides,
  }
}

function renderMetric(
  pricingModel: PricingModel,
  officialPreset?: Record<string, number>
) {
  return render(
    <PriceMetricOfficial
      model={pricingModel}
      type='input'
      label='Input'
      unit='/1M tokens'
      officialPreset={officialPreset}
    />
  )
}

function renderWithComparison(
  pricingModel: PricingModel,
  comparison: PricingComparisonResult,
  officialPreset?: Record<string, number>
) {
  return render(
    <PriceMetricOfficial
      model={pricingModel}
      type='input'
      label='Input'
      unit='/1M tokens'
      officialPreset={officialPreset}
      comparison={comparison}
    />
  )
}

describe('ModelPriceCell official metadata density', () => {
  it('hides repeated verification metadata in compact cells and allows detail panels to opt in', () => {
    const pricingModel = model({
      channel_official_verification_status: 'VERIFIED',
      channel_official_freshness_state: 'CURRENT_VERIFIED',
    })
    const { rerender } = render(<ModelPriceCell model={pricingModel} />)
    expect(screen.queryByTestId('official-price-meta')).toBeNull()
    rerender(<ModelPriceCell model={pricingModel} showOfficialMeta />)
    expect(screen.getAllByTestId('official-price-meta')).toHaveLength(2)
  })
})

describe('官方价卡片来源状态与生效时间', () => {
  it('显示已验证状态、新鲜度与生效时间', () => {
    renderMetric(
      model({
        channel_official_verification_status: 'VERIFIED',
        channel_official_freshness_state: 'CURRENT_VERIFIED',
        // 2026-03-08 08:30 UTC
        channel_official_effective_from: 1772953800,
      }),
      { model_ratio: 1, official_usd_input: 2 }
    )
    const meta = screen.getByTestId('official-price-meta')
    expect(meta.textContent).toContain('Official price status')
    expect(meta.textContent).toContain('Verified')
    expect(meta.textContent).toContain('Effective from')
  })

  it('过期价格必须显示 Stale，不能继续显示 Verified', () => {
    renderMetric(
      model({
        channel_official_verification_status: 'VERIFIED',
        channel_official_freshness_state: 'STALE',
      }),
      { model_ratio: 1, official_usd_input: 2 }
    )
    const meta = screen.getByTestId('official-price-meta')
    expect(meta.textContent).toContain('Stale')
    expect(meta.textContent).not.toContain('Current verified')
  })

  it('last-known-good 必须显式标出，不得冒充当前已验证价', () => {
    renderMetric(
      model({
        channel_official_verification_status: 'STALE',
        channel_official_freshness_state: 'LAST_KNOWN_GOOD',
      }),
      { model_ratio: 1, official_usd_input: 2 }
    )
    const meta = screen.getByTestId('official-price-meta')
    expect(meta.textContent).toContain('Last known good')
    expect(meta.textContent).toContain('Stale')
    expect(meta.textContent).not.toContain('Current verified')
  })

  it('状态缺失时 fail-closed 为 Unverified', () => {
    renderMetric(model(), { model_ratio: 1, official_usd_input: 2 })
    expect(screen.getByTestId('official-price-meta').textContent).toContain(
      'Unverified'
    )
  })

  it('官方价不可比（缺维度）时不展示来源状态，避免给不存在的价格背书', () => {
    renderMetric(
      model({
        channel_official_verification_status: 'VERIFIED',
        channel_official_freshness_state: 'CURRENT_VERIFIED',
      }),
      { completion_ratio: 5 }
    )
    expect(screen.queryByTestId('official-price-meta')).toBeNull()
  })

  // 状态展示与比较资格分离：历史金额可以继续展示并标注来源，
  // 但折扣/溢价只能来自后端统一比较结果，过期证据没有可用 ratio。
  it('LAST_KNOWN_GOOD 保留历史标签，后端无当前有效 ratio 时不得显示折扣', () => {
    const staleComparison: PricingComparisonResult = {
      model: 'official-meta-model',
      dimensions: {
        input: { official: '2', utter: '1', ratio: '0.5', status: 'STALE' },
      },
      badge: { visible: false, basis: 'NOT_COMPARABLE' },
      verification_status: 'STALE',
      freshness_status: 'LAST_KNOWN_GOOD',
    }
    renderWithComparison(
      model({
        channel_official_verification_status: 'STALE',
        channel_official_freshness_state: 'LAST_KNOWN_GOOD',
      }),
      staleComparison,
      { model_ratio: 1, official_usd_input: 2 }
    )

    const meta = screen.getByTestId('official-price-meta')
    expect(meta.textContent).toContain('Stale')
    expect(meta.textContent).toContain('Last known good')
    expect(meta.textContent).not.toContain('Verified')
    expect(document.body.textContent).not.toMatch(/-\d+%/)
    expect(document.body.textContent).not.toMatch(/x\d/)
  })

  it('折扣角标只读取后端 VERIFIED 维度结果，前端不本地重算', () => {
    const verifiedComparison: PricingComparisonResult = {
      model: 'official-meta-model',
      dimensions: {
        input: { official: '2', utter: '1', ratio: '0.5', status: 'VERIFIED' },
      },
      badge: { visible: true, ratio: '0.5' },
      verification_status: 'VERIFIED',
      freshness_status: 'CURRENT_VERIFIED',
    }
    renderWithComparison(
      model({
        channel_official_verification_status: 'VERIFIED',
        channel_official_freshness_state: 'CURRENT_VERIFIED',
      }),
      verifiedComparison,
      { model_ratio: 1, official_usd_input: 2 }
    )
    expect(document.body.textContent).toContain('-50%')
  })

  it.each([
    ['UNVERIFIED', 'Unverified'],
    ['NEEDS_REVIEW', 'Needs review'],
  ])('%s 状态必须如实显示，不得显示为 Verified', (status, label) => {
    renderMetric(
      model({
        channel_official_verification_status: status,
        channel_official_freshness_state: 'STALE',
      }),
      { model_ratio: 1, official_usd_input: 2 }
    )
    const meta = screen.getByTestId('official-price-meta')
    expect(meta.textContent).toContain(label)
    expect(meta.textContent).not.toContain('Official price status: Verified')
  })
})
