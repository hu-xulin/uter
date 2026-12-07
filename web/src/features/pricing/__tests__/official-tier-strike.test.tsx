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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { ModelCard } from '../components/model-card'
import { FILTER_ALL } from '../constants'
import { PricingComparisonProvider } from '../hooks/use-pricing-comparison'
import type { PricingComparisonState } from '../hooks/use-pricing-comparison-hooks'
import { pricingComparisonKey } from '../lib/backend-comparison'
import type { PricingComparisonResult, PricingModel } from '../types'

/**
 * 多档任务计费官方价的划线口径（2026-12-03 用户反馈）。
 *
 * 统一规则（与 price-with-official / model-price-cell / 单档 preset 分支一致）：
 * 官方价行始终划线（表达「这一行是官方参考价」），与折扣方向无关：
 * - 同档优特价 < 同档官方价 → 划线 + 显示 -N%；
 * - 高于官方价 → 划线 + 显示 x1.05；
 * - 持平 → 划线，不显示倍率。
 * 唯一不划线的是「没有有效官方价」（缺维度显示 '-'）。
 *
 * 2026-12-03 用户裁定：折扣倍率 >= 1（x1.0/x1.05）同样要划线。
 *
 * 过去两个多档分支都不划线：
 *   - happyhorse / wan2.7 视频：有 -20% 但官方价没划线；
 *   - qwen-image-3.0 / -pro：表达式档位 `qima_output_1k` 与官方 label `1k`
 *     严格匹配失败，连 -20% 都没有。修复用同口径的后缀匹配，不按下标回退。
 */

function renderCard(model: PricingModel, comparison?: PricingComparisonResult) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  const comparisonState: PricingComparisonState = {
    results: comparison
      ? { [pricingComparisonKey(model, FILTER_ALL)]: comparison }
      : {},
    loading: false,
    failed: !comparison,
    group: FILTER_ALL,
    errors: {},
  }
  return render(
    <QueryClientProvider client={queryClient}>
      <PricingComparisonProvider value={comparisonState}>
        <ModelCard
          model={model}
          onClick={() => {}}
          priceRate={1}
          usdExchangeRate={1}
          tokenUnit='M'
          selectedGroup='all'
          pricingSource='models.dev'
          officialPrices={{ [model.model_name]: {} }}
        />
      </PricingComparisonProvider>
    </QueryClientProvider>
  )
}

const videoSchema = {
  resolution: { enum: ['480P', '720P', '1080P'] },
  seconds: { type: 'number', unit: 'second' },
}
const imageSchema = {
  image_count: { type: 'number', unit: 'count' },
  output_image_type: { enum: ['qima_output_1k', 'qima_output_2k'] },
}

type Direction = 'discount' | 'parity' | 'markup'

const directions: Array<{
  name: string
  direction: Direction
  expectedStrike: number
  expectedPercent: string | null
  expectedMarkup: string | null
}> = [
  {
    name: '八折：官方价划线并显示 -20%',
    direction: 'discount',
    expectedStrike: 2,
    expectedPercent: '-20%',
    expectedMarkup: null,
  },
  {
    name: '持平：官方价划线，不显示倍率',
    direction: 'parity',
    expectedStrike: 2,
    expectedPercent: null,
    expectedMarkup: null,
  },
  {
    name: '溢价 1.25：官方价划线，显示 x1.25',
    direction: 'markup',
    expectedStrike: 2,
    expectedPercent: null,
    expectedMarkup: 'x1.25',
  },
]

function factorFor(direction: Direction): number {
  if (direction === 'discount') return 0.8
  if (direction === 'parity') return 1
  return 1.25
}

function backendTierComparison(
  model: PricingModel,
  direction: Direction
): PricingComparisonResult {
  const ratio = factorFor(direction).toFixed(6)
  const dimensions: PricingComparisonResult['dimensions'] = {}
  for (const tier of model.channel_official_tiers ?? []) {
    const key = tier.label
      .trim()
      .toLowerCase()
      .replaceAll(/[^a-z0-9]/g, '')
    if (!key) continue
    dimensions[`tier:${key}`] = {
      official: String(tier.usd),
      utter: String(tier.usd * factorFor(direction)),
      ratio,
      status: 'VERIFIED',
    }
  }
  return {
    model: model.model_name,
    dimensions,
    badge: { visible: false },
    verification_status: 'VERIFIED',
    freshness_status: 'CURRENT_VERIFIED',
  }
}

/** 视频模型：表达式档位 480p/720p 与官方 label 严格相等。 */
function strictLabelTiers(direction: Direction): PricingModel {
  const official = 0.1
  const sale = official * factorFor(direction)
  return {
    id: 1,
    model_name: 'wan2.7-t2v-strike-test',
    quota_type: 2,
    model_ratio: 0,
    completion_ratio: 1,
    model_price: 0,
    enable_groups: ['default'],
    channels: ['优特-百炼'],
    billing_mode: 'tiered_expr',
    billing_expr: `has(lower(param("size")), "480") || has(lower(param("size")), "720") ? tier("480p", duration * ${sale}) : tier("720p", duration * ${sale * 1.5})`,
    billing_usage_schema: videoSchema,
    channel_official_tiers: [
      { label: '480p', usd: official },
      { label: '720p', usd: official * 1.5 },
    ],
  } as unknown as PricingModel
}

/** 图片模型：表达式档位 qima_output_1k/2k，官方 label 1k/2k，需后缀匹配。 */
function suffixLabelTiers(direction: Direction): PricingModel {
  const official = 0.1
  const sale = official * factorFor(direction)
  return {
    id: 2,
    model_name: 'qwen-image-3.0-strike-test',
    quota_type: 0,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0,
    enable_groups: ['default'],
    channels: ['优特-百炼'],
    billing_mode: 'tiered_expr',
    billing_expr: `tier("official-image-2tier", u("image_count") * (u("output_image_type") == "qima_output_2k" ? ${sale * 2} : ${sale}))`,
    billing_usage_schema: imageSchema,
    channel_official_tiers: [
      {
        label: '1k',
        usd: official,
        dimension: 'output_image',
        currency: 'USD',
        source: 'bailian-channel',
      },
      {
        label: '2k',
        usd: official * 2,
        dimension: 'output_image',
        currency: 'USD',
        source: 'bailian-channel',
      },
    ],
    channel_pricing_status: 'configured',
  } as unknown as PricingModel
}

function assertOfficialRow(
  item: (typeof directions)[number],
  build: (d: Direction) => PricingModel
) {
  const model = build(item.direction)
  renderCard(model, backendTierComparison(model, item.direction))
  const row = screen.getByTestId('official-multi-tier-row')
  const strikes = row.querySelectorAll('.line-through')
  expect(strikes).toHaveLength(item.expectedStrike)
  if (item.expectedPercent) {
    expect(row.textContent).toContain(item.expectedPercent)
  } else {
    expect(row.textContent).not.toMatch(/-\d+%/)
  }
  if (item.expectedMarkup) {
    expect(row.textContent).toContain(item.expectedMarkup)
  } else {
    expect(row.textContent).not.toContain('x1.')
  }
}

describe('多档官方价划线：档位 label 严格相等（视频）', () => {
  it.each(directions)('$name', (item) => {
    assertOfficialRow(item, strictLabelTiers)
  })
})

describe('多档官方价划线：条件值后缀匹配官方 label（图片）', () => {
  it.each(directions)('$name', (item) => {
    assertOfficialRow(item, suffixLabelTiers)
  })
})

it('后端未下发 per-tier dimension 时行内倍率静默', () => {
  renderCard(strictLabelTiers('discount'))
  const row = screen.getByTestId('official-multi-tier-row')
  expect(row.querySelectorAll('.line-through')).toHaveLength(2)
  expect(row.textContent).not.toMatch(/-\d+%/)
  expect(row.textContent).not.toContain('x1.')
})

/**
 * §10.7：每个官方档位必须展示自己的证据条件与来源；条件不同的档位
 * 不能共用同一份身份，也不能由前端按 label 猜测。
 */
it('多档官方价逐档展示证据条件与来源', () => {
  const model = strictLabelTiers('discount')
  model.channel_official_tiers = [
    {
      label: '480p',
      usd: 0.1,
      billing_unit: 'per_second',
      condition_key: 'time_band=offpeak',
      region: 'us',
      source_type: 'official',
      source_url: 'https://vendor.example/480p',
      verification_status: 'VERIFIED',
    },
    {
      label: '720p',
      usd: 0.15,
      billing_unit: 'per_second',
      condition_key: 'time_band=peak',
      region: 'us',
      source_type: 'official',
      source_url: 'https://vendor.example/720p',
      verification_status: 'VERIFIED',
    },
  ]
  renderCard(model)
  const row = screen.getByTestId('official-multi-tier-row')
  const titles = [...row.querySelectorAll('[title]')]
    .map((element) => element.getAttribute('title') ?? '')
    .filter((title) => title.includes('condition='))
  expect(titles).toHaveLength(2)
  expect(
    titles.some(
      (title) =>
        title.includes('condition=time_band=offpeak') &&
        title.includes('https://vendor.example/480p')
    )
  ).toBe(true)
  expect(
    titles.some(
      (title) =>
        title.includes('condition=time_band=peak') &&
        title.includes('https://vendor.example/720p')
    )
  ).toBe(true)
})
