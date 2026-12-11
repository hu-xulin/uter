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
import { CARD_BILLING_GROUPS } from '../lib/card-billing-kinds'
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

/** 每种计费种类各一个模型，与徽标判定一一对应。 */
const models: PricingModel[] = [
  { ...base, id: 1, model_name: 'token-model' },
  { ...base, id: 2, model_name: 'request-model', quota_type: 1 },
  {
    ...base,
    id: 3,
    model_name: 'image-model',
    category: 'image',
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

describe('pricing type filter follows the 9 merged billing groups', () => {
  /** 模型集合实际命中的显示组（同名计费种类合并后）。 */
  const hitGroups = CARD_BILLING_GROUPS.filter((group) =>
    models.some((model) =>
      group.members.some((member) => matchesQuotaType(model, member))
    )
  )

  it('lists the 9 merged billing groups and drops the legacy buckets', () => {
    renderSidebar()
    const names = pricingTypeButtons().map((b) =>
      (b.getAttribute('title') ?? b.textContent ?? '').trim()
    )
    // 旧的业务分类「任务计费」不得再出现（新文案是「任务收费」/ Task metering）。
    expect(names.some((n) => /Task billing|任务计费/.test(n))).toBe(false)
    // 侧栏只展示本测试模型集合实际命中的显示组；每组文案必须出现。
    for (const group of CARD_BILLING_GROUPS) {
      const hit = models.some((model) =>
        group.members.some((member) => matchesQuotaType(model, member))
      )
      if (!hit) continue
      expect(
        names.some((n) => n.includes(group.labelKey)),
        `侧栏缺少显示组 ${group.representative} 的文案 ${group.labelKey}`
      ).toBe(true)
    }
    // 同名合并：侧栏选项数 = 实际命中的组数，不得因 12 种标识重复成项。
    const chipNames = pricingTypeButtons()
      .filter((b) => b.hasAttribute('aria-pressed'))
      .map(
        (b) =>
          b.getAttribute('title')?.trim() ||
          (b.textContent ?? '').replace(/\s*\d+\s*$/, '').trim()
      )
      .filter((n) => n !== 'All Types')
    expect(chipNames).toHaveLength(hitGroups.length)
    // 旧的复合文案键已被新命名取代。
    expect(
      names.some((n) =>
        /Ratio-derived|per-second metering|per-request metering/.test(n)
      )
    ).toBe(false)
  })

  it('counts each merged billing group separately', () => {
    renderSidebar()
    const buttons = pricingTypeButtons()
    const findCount = (label: RegExp) => {
      const btn = buttons.find((b) => label.test(b.textContent ?? ''))
      return btn?.querySelector('span:last-child')?.textContent?.trim()
    }
    // 「所有类型」徽标是可选项数量（6 个模型命中 5 个组），不是模型总数。
    expect(findCount(/All Types/)).toBe(String(hitGroups.length))
    // 无表达式的普通 token 模型 → 分组收费（Group metering）。
    expect(findCount(/Group metering/)).toBe('1')
    // 按次绝对价 token_call → 任务收费（Task metering）。
    expect(findCount(/Task metering/)).toBe('1')
    // 图像按张 → 按张收费（Image metering）。
    expect(findCount(/Image metering/)).toBe('1')
    // 视频按秒 + 音频按秒合并为一个「按秒收费」（Second metering）。
    expect(findCount(/Second metering/)).toBe('2')
    // 分时收费单独计数，且不再计入分组收费（互斥）。
    expect(findCount(/Time-tiered/)).toBe('1')
  })

  it('filters by a concrete card billing kind', () => {
    expect(filterByQuotaType(models, 'image_call').map((m) => m.id)).toEqual([
      3,
    ])
    expect(filterByQuotaType(models, 'video_second').map((m) => m.id)).toEqual([
      4,
    ])
    expect(filterByQuotaType(models, 'audio_second').map((m) => m.id)).toEqual([
      5,
    ])
    // 分时模型只归入 token_time_gated，不再计入 token_ratio（互斥回归）。
    expect(
      filterByQuotaType(models, 'token_time_gated').map((m) => m.id)
    ).toEqual([6])
    expect(filterByQuotaType(models, 'token_ratio').map((m) => m.id)).toEqual([
      1,
    ])
    expect(filterByQuotaType(models, 'token_single')).toHaveLength(0)
    expect(filterByQuotaType(models, 'token_call').map((m) => m.id)).toEqual([
      2,
    ])
  })

  it('同名合并：组代表值命中组内全部计费种类', () => {
    // 「按秒收费」代表值 image_second 必须同时筛出视频按秒与音频按秒。
    expect(filterByQuotaType(models, 'image_second').map((m) => m.id)).toEqual([
      4, 5,
    ])
    // 「按次收费」代表值 video_call 同时覆盖视频/音频按次。
    expect(filterByQuotaType(models, 'video_call')).toHaveLength(0)
    // 非代表 kind 作为筛选值时仍精确匹配，旧链接不会串味。
    expect(filterByQuotaType(models, 'video_second').map((m) => m.id)).toEqual([
      4,
    ])
    expect(filterByQuotaType(models, 'audio_second').map((m) => m.id)).toEqual([
      5,
    ])
  })

  it('keeps legacy URL values working as the union of their kinds', () => {
    // 旧 URL 字面量继续各自精确过滤。
    expect(filterByQuotaType(models, 'videoSecond').map((m) => m.id)).toEqual([
      4,
    ])
    expect(filterByQuotaType(models, 'audioSecond').map((m) => m.id)).toEqual([
      5,
    ])
    // 合并后的 second 命中视频+音频并集。
    expect(filterByQuotaType(models, 'second').map((m) => m.id)).toEqual([4, 5])
    expect(filterByQuotaType(models, 'time-tiered').map((m) => m.id)).toEqual([
      6,
    ])
    expect(filterByQuotaType(models, 'token').map((m) => m.id)).toEqual([1])
    expect(filterByQuotaType(models, 'request').map((m) => m.id)).toEqual([2])
    // 旧聚合桶 task 展开为按张 + 按秒视频 + 按秒音频。
    expect(filterByQuotaType(models, 'task').map((m) => m.id)).toEqual([
      3, 4, 5,
    ])
  })

  it('orders pricing types by the merged groups catalog order', () => {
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
    // 侧栏顺序 = 合并后显示组顺序（只保留实际命中的组）。
    expect(names).toEqual(hitGroups.map((group) => group.labelKey))
  })

  it('normalizes legacy URL values to their representative billing group', () => {
    expect(normalizeQuotaType('videoSecond')).toBe('image_second')
    expect(normalizeQuotaType('audioSecond')).toBe('image_second')
    expect(normalizeQuotaType('token')).toBe('token_single')
    expect(normalizeQuotaType('request')).toBe('token_call')
    expect(normalizeQuotaType('image')).toBe('image_call')
    expect(normalizeQuotaType('second')).toBe('image_second')
    expect(normalizeQuotaType('time-tiered')).toBe('token_time_gated')
    expect(normalizeQuotaType('task')).toBe('image_call')
    expect(normalizeQuotaType(undefined)).toBe('all')
    // 同名组内非代表 kind 也归一化到组代表值。
    expect(normalizeQuotaType('video_second')).toBe('image_second')
    expect(normalizeQuotaType('audio_second')).toBe('image_second')
    expect(normalizeQuotaType('audio_call')).toBe('video_call')
    // 组代表值原样透传。
    expect(normalizeQuotaType('image_second')).toBe('image_second')
    expect(normalizeQuotaType('video_call')).toBe('video_call')
  })

  it('uses one predicate for sidebar counts and list filtering', () => {
    // 计数与过滤必须同源：对每个模型、每个显示组，命中判定完全一致。
    for (const model of models) {
      for (const group of CARD_BILLING_GROUPS) {
        const byCount = matchesQuotaType(model, group.representative)
        const byFilter =
          filterByQuotaType([model], group.representative).length === 1
        expect(byCount, `${model.model_name} / ${group.representative}`).toBe(
          byFilter
        )
      }
      // 一个模型只能命中一个显示组（互斥）。
      const hits = CARD_BILLING_GROUPS.filter((group) =>
        matchesQuotaType(model, group.representative)
      )
      expect(hits, model.model_name).toHaveLength(1)
    }
  })
})
