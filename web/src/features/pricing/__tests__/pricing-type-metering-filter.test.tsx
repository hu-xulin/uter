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
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { PricingSidebar } from '../components/pricing-sidebar'
import {
  filterByQuotaType,
  matchesQuotaType,
  normalizeQuotaType,
} from '../lib/filters'
import type { PricingFacetModels, PricingModel } from '../types'

function facetsOf(models: PricingModel[]): PricingFacetModels {
  return {
    channel: models,
    vendor: models,
    tag: models,
    quotaType: models,
    endpointType: models,
  }
}

const base: PricingModel = {
  id: 1,
  model_name: 'text-model',
  vendor_name: 'Vendor A',
  quota_type: 0,
  model_ratio: 1,
  completion_ratio: 1,
  enable_groups: ['default'],
  tags: 'Chat',
  category: 'chat',
  supported_endpoint_types: ['openai'],
}

/** 各计量口径各一个模型，外加一个分时模型，与徽标判定一一对应。 */
const models: PricingModel[] = [
  { ...base, id: 1, model_name: 'token-model' },
  { ...base, id: 2, model_name: 'request-model', quota_type: 1 },
  {
    ...base,
    id: 3,
    model_name: 'image-model',
    billing_usage_schema: { image_count: { type: 'number', unit: 'count' } },
  },
  {
    ...base,
    id: 4,
    model_name: 'video-model',
    category: 'video',
    channel_internal_per_second_usd: 0.05,
  },
  {
    ...base,
    id: 5,
    model_name: 'asr-model',
    category: 'realtime',
    channel_internal_per_second_usd: 0.00003,
  },
  {
    ...base,
    id: 6,
    model_name: 'time-tiered-model',
    billing_mode: 'tiered_expr',
    // 覆盖全天 if/else 的时间分支，任何时刻都至少命中一个 tier，
    // 避免测试结果随运行时刻漂移。
    billing_expr:
      'hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? tier("peak", p * 3) : tier("off_peak", p * 1.5)',
  },
]

function renderSidebar(quotaTypeFilter = 'all') {
  return render(
    <PricingSidebar
      quotaTypeFilter={quotaTypeFilter}
      endpointTypeFilter='all'
      vendorFilter='all'
      channelFilter='all'
      tagFilter='all'
      onQuotaTypeChange={vi.fn()}
      onEndpointTypeChange={vi.fn()}
      onVendorChange={vi.fn()}
      onChannelChange={vi.fn()}
      onTagChange={vi.fn()}
      vendors={[]}
      channels={[]}
      models={models}
      facetModels={facetsOf(models)}
      hasActiveFilters={false}
      onClearFilters={vi.fn()}
    />
  )
}

function pricingTypeButtons(): HTMLElement[] {
  const section = screen
    .getAllByRole('heading', { level: 4 })
    .map((h) => h.parentElement)
    .find((el) => el?.textContent?.includes('Pricing Type'))
  if (!section) throw new Error('Pricing Type section not found')
  return [...section.querySelectorAll('button')]
}

afterEach(cleanup)

describe('pricing type filter follows metering kinds', () => {
  it('merges video/audio second metering into a single "Second metering" option', () => {
    renderSidebar()
    const names = pricingTypeButtons().map((b) =>
      (b.getAttribute('title') ?? b.textContent ?? '').trim()
    )
    // 旧的业务分类「任务计费」不得再出现，必须拆成具体计量口径。
    expect(names.some((n) => /Task billing|任务计费/.test(n))).toBe(false)
    expect(names.some((n) => /Token metering/.test(n))).toBe(true)
    expect(names.some((n) => /Request metering/.test(n))).toBe(true)
    expect(names.some((n) => /Image metering/.test(n))).toBe(true)
    // 按秒视频/音频合并：只有一个不带括号限定的「按秒收费」选项。
    expect(names.filter((n) => /^Second metering$/.test(n))).toHaveLength(1)
    expect(names.some((n) => /Second metering \(video\)/.test(n))).toBe(false)
    expect(names.some((n) => /Second metering \(audio\)/.test(n))).toBe(false)
    // 分时收费单独成类，与计量口径选项并列。
    expect(names.filter((n) => /^Time-tiered$/.test(n))).toHaveLength(1)
  })

  it('counts the merged second option as video + audio union', () => {
    renderSidebar()
    const buttons = pricingTypeButtons()
    const findCount = (label: RegExp) => {
      const btn = buttons.find((b) => label.test(b.textContent ?? ''))
      return btn?.querySelector('span:last-child')?.textContent?.trim()
    }
    // 「所有类型」徽标是可选项数量，不是模型总数。
    expect(findCount(/All Types/)).toBe('5')
    expect(findCount(/Token metering/)).toBe('1')
    expect(findCount(/Request metering/)).toBe('1')
    expect(findCount(/Image metering/)).toBe('1')
    expect(findCount(/^Second metering/)).toBe('2')
    // 分时收费单独计数，且不再计入按量收费（互斥）。
    expect(findCount(/^Time-tiered/)).toBe('1')
  })

  it('filters by a concrete metering kind', () => {
    expect(filterByQuotaType(models, 'image').map((m) => m.id)).toEqual([3])
    // 旧 URL 字面量继续各自精确过滤。
    expect(filterByQuotaType(models, 'videoSecond').map((m) => m.id)).toEqual([
      4,
    ])
    expect(filterByQuotaType(models, 'audioSecond').map((m) => m.id)).toEqual([
      5,
    ])
    // 合并后的 second 命中视频+音频并集。
    expect(filterByQuotaType(models, 'second').map((m) => m.id)).toEqual([4, 5])
    // 分时模型只归入 time-tiered，不再计入按量收费（互斥回归）。
    expect(filterByQuotaType(models, 'time-tiered').map((m) => m.id)).toEqual([
      6,
    ])
    expect(filterByQuotaType(models, 'token').map((m) => m.id)).toEqual([1])
    expect(filterByQuotaType(models, 'request').map((m) => m.id)).toEqual([2])
  })

  it('keeps the legacy task URL value as the union of task metering kinds', () => {
    expect(filterByQuotaType(models, 'task').map((m) => m.id)).toEqual([
      3, 4, 5,
    ])
  })

  it('orders pricing types as token, time-tiered, request, image, second', () => {
    renderSidebar()
    const names = pricingTypeButtons()
      // FilterChip 带 aria-pressed；折叠标题按钮没有，借此排除。
      .filter((b) => b.hasAttribute('aria-pressed'))
      .map(
        (b) =>
          b.getAttribute('title')?.trim() ||
          (b.textContent ?? '').replace(/\s*\d+\s*$/, '').trim()
      )
      .filter((n) => n !== 'All Types')
    expect(names).toEqual([
      'Token metering',
      'Time-tiered',
      'Request metering',
      'Image metering',
      'Second metering',
    ])
  })

  it('normalizes legacy second URL values to the merged option', () => {
    expect(normalizeQuotaType('videoSecond')).toBe('second')
    expect(normalizeQuotaType('audioSecond')).toBe('second')
    expect(normalizeQuotaType('token')).toBe('token')
    expect(normalizeQuotaType('time-tiered')).toBe('time-tiered')
    expect(normalizeQuotaType('task')).toBe('task')
    expect(normalizeQuotaType(undefined)).toBe('all')
  })

  it('uses one predicate for sidebar counts and list filtering', () => {
    // 计数与过滤必须同源：对每个模型、每个分类，命中判定完全一致。
    for (const model of models) {
      for (const quotaType of [
        'token',
        'time-tiered',
        'request',
        'image',
        'second',
      ]) {
        const byCount = matchesQuotaType(model, quotaType)
        const byFilter = filterByQuotaType([model], quotaType).length === 1
        expect(byCount, `${model.model_name} / ${quotaType}`).toBe(byFilter)
      }
      // 分时与按量互斥：同一模型不可能两栏都命中。
      expect(
        matchesQuotaType(model, 'time-tiered') &&
          matchesQuotaType(model, 'token'),
        model.model_name
      ).toBe(false)
    }
  })
})
