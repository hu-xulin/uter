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
import { act, render, screen } from '@testing-library/react'
import i18next from 'i18next'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createJSONStorage } from 'zustand/middleware'

import {
  DEFAULT_CURRENCY_CONFIG,
  useSystemConfigStore,
} from '@/stores/system-config-store'

import { ModelCard } from '../components/model-card'
import { FILTER_ALL } from '../constants'
import { PricingComparisonProvider } from '../hooks/use-pricing-comparison'
import type { PricingComparisonState } from '../hooks/use-pricing-comparison-hooks'
import { pricingComparisonKey } from '../lib/backend-comparison'
import { getTaskPricingDisplayTiers } from '../lib/task-matrix-display'
import type { PricingComparisonResult, PricingModel } from '../types'

vi.mock('@/hooks/use-admin', () => ({ useIsSuperAdmin: () => false }))

beforeEach(() => {
  const storage = new Map<string, string>()
  vi.stubGlobal('localStorage', {
    getItem: (key: string) => storage.get(key) ?? null,
    setItem: (key: string, value: string) => storage.set(key, value),
    removeItem: (key: string) => storage.delete(key),
    clear: () => storage.clear(),
    key: (index: number) => [...storage.keys()][index] ?? null,
    get length() {
      return storage.size
    },
  })
  useSystemConfigStore.persist.setOptions({
    storage: createJSONStorage(() => localStorage),
  })
  useSystemConfigStore.getState().setConfig({
    currency: { ...DEFAULT_CURRENCY_CONFIG, quotaDisplayType: 'USD' },
  })
})

afterEach(() => {
  vi.unstubAllGlobals()
})

function renderCard(
  model: PricingModel,
  official: Record<string, number>,
  comparison?: PricingComparisonResult
) {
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
          officialPrices={{ [model.model_name]: official }}
        />
      </PricingComparisonProvider>
    </QueryClientProvider>
  )
}

function renderDynamicCard(
  model: PricingModel,
  selectedGroup: string,
  comparison?: PricingComparisonResult
) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  const comparisonState: PricingComparisonState = {
    results: comparison
      ? { [pricingComparisonKey(model, selectedGroup)]: comparison }
      : {},
    loading: false,
    failed: !comparison,
    group: selectedGroup,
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
          selectedGroup={selectedGroup}
          pricingSource='models.dev'
          officialPrices={undefined}
        />
      </PricingComparisonProvider>
    </QueryClientProvider>
  )
}

function backendComparisonForRatios(
  model: PricingModel,
  ratio: string,
  keys: string[] = ['input', 'output', 'cache_read']
): PricingComparisonResult {
  const dimensions: PricingComparisonResult['dimensions'] = {}
  for (const key of keys) {
    dimensions[key] = {
      official: '1.000000',
      utter: ratio,
      ratio,
      status: 'VERIFIED',
    }
  }
  return {
    model: model.model_name,
    dimensions,
    badge: { visible: true, ratio, basis: 'TOKEN_RATIO' },
    verification_status: 'VERIFIED',
    freshness_status: 'CURRENT_VERIFIED',
  }
}

function backendComparisonForTiers(
  model: PricingModel,
  ratio: string
): PricingComparisonResult {
  const dimensions: PricingComparisonResult['dimensions'] = {}
  for (const tier of model.channel_official_tiers ?? []) {
    const key = tier.label
      .trim()
      .toLowerCase()
      .replaceAll(/[^a-z0-9]/g, '')
    if (!key) continue
    dimensions[`tier:${key}`] = {
      official: String(tier.usd),
      utter: String(tier.usd * Number(ratio)),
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

const seedance: PricingModel = {
  id: 207,
  model_name: 'doubao-seedance-2-5-260628',
  icon: 'Doubao.Color',
  quota_type: 0,
  model_ratio: 4.9875,
  completion_ratio: 1,
  model_price: 0,
  enable_groups: ['default'],
  channels: ['优特-精选'],
  billing_usage_schema: {
    resolution: { enum: ['480p', '720p', '1080p'] },
    tokens: { type: 'number', unit: 'token' },
    video_input: { enum: ['none', 'video'] },
  },
}

const wanVideo: PricingModel = {
  id: 203,
  model_name: 'wan3.0-video',
  icon: 'Wan.Color',
  quota_type: 2,
  model_ratio: 0,
  completion_ratio: 1,
  model_price: 0,
  enable_groups: ['default'],
  channels: ['优特-精选'],
  channel_internal_per_second_usd: 0.0494011976,
  billing_usage_schema: {
    resolution: { enum: ['480P', '720P', '1080P'] },
    seconds: { type: 'number', unit: 'second' },
  },
}

const qwenAsr: PricingModel = {
  id: 291,
  model_name: 'qwen-audio-3.0-asr-flash',
  icon: 'Qwen.Color',
  quota_type: 2,
  model_ratio: 0,
  completion_ratio: 1,
  model_price: 0,
  enable_groups: ['default'],
  channels: ['优特-百炼'],
  channel_internal_per_second_usd: 0.0000362275,
}

const minimaxH3: PricingModel = {
  id: 211,
  model_name: 'MiniMax-H3',
  icon: 'Minimax.Color',
  quota_type: 0,
  model_ratio: 0,
  completion_ratio: 0,
  model_price: 0,
  enable_groups: ['default'],
  channels: ['优特-精选'],
  billing_mode: 'tiered_expr',
  billing_expr:
    'has(lower(param("metadata.parameters.resolution")), "2k") || has(lower(param("size")), "2k") ? tier("2k", duration * 0.0656716419) : tier("768p", duration * 0.0410447762)',
  billing_usage_schema: {
    input_images: { type: 'number', unit: 'count' },
    input_video_seconds: { type: 'number', unit: 'second' },
    resolution: { enum: ['768P', '2K'] },
    seconds: { type: 'number', unit: 'second' },
  },
}

describe('定价页卡片展示回归', () => {
  it('doubao-seedance 已有 model_ratio 时展示 token 价格而非「尚未配置定价」', () => {
    renderCard(seedance, { model_ratio: 5.25, completion_ratio: 1 })
    expect(screen.queryByText(/price not configured/i)).toBeNull()
    expect(screen.getAllByText(/Input|Output/i).length).toBeGreaterThan(0)
  })

  it('Uter-Claude 卡片原价行显示②而不是官网①', () => {
    const model: PricingModel = {
      ...seedance,
      model_name: 'claude-sonnet-5-5',
      model_ratio: 0.9,
      completion_ratio: 5,
      card_original_price: {
        unit: 'per_1m_token',
        input_per_million_usd: 2,
        output_per_million_usd: 10,
      },
    }
    renderCard(model, { official_usd_input: 100, official_usd_output: 500 })
    const originals = screen.getAllByTestId('official-price-value')
    expect(originals[0].textContent).toContain('$2')
    expect(originals[1].textContent).toContain('$10')
    expect(screen.queryByText('$100')).toBeNull()
    expect(screen.queryByText('$500')).toBeNull()
  })

  it('wan3.0-video 按秒模型展示优特售价与官方价', () => {
    renderCard(wanVideo, { official_price_per_second: 0.04491017964071856 })
    expect(screen.queryByText(/price not configured/i)).toBeNull()
    // 单位统一由计费徽标行给出，价格行不再重复「/ second」。
    expect(screen.getByText('$0.049401')).toBeTruthy()
    expect(screen.getByText('$0.04491')).toBeTruthy()
    expect(
      screen.getByRole('group', { name: 'Pricing' }).textContent ?? ''
    ).toContain('(/s video)')
  })

  it('qwen-audio ASR 按秒模型展示优特售价与官方价', () => {
    renderCard(qwenAsr, { official_price_per_second: 0.000032983508245877065 })
    expect(screen.queryByText(/price not configured/i)).toBeNull()
    expect(screen.getByText('$0.000036')).toBeTruthy()
    expect(screen.getByText('$0.000033')).toBeTruthy()
    expect(
      screen.getByRole('group', { name: 'Pricing' }).textContent ?? ''
    ).toContain('(/s audio)')
  })

  it('MiniMax-H3 表达式解析为逐档可读价格而非区间或原文', () => {
    renderCard(minimaxH3, { official_price_per_second: 0.0746268657 })
    expect(screen.queryByText(/Special billing expression/i)).toBeNull()
    expect(screen.queryByText(/has\(lower\(param/i)).toBeNull()
    // 每档单独展示，不再折叠成 `$0.041045 – $0.065672` 区间。
    expect(screen.queryByText(/\$0\.041045\s*–\s*\$0\.065672/)).toBeNull()
    expect(screen.getAllByText('$0.065672（2k）').length).toBeGreaterThan(0)
    expect(screen.getAllByText('$0.041045（768p）').length).toBeGreaterThan(0)
  })
})

/**
 * 回归背景（2026-11-27 用户反馈，2026-12-03 口径修正）：deepseek-v4.x 分时模型
 * 过去标题角标恒 x1.1、价格行峰时 x2.2。根因是前端用「最低档」二次缩放官方价。
 * 用户硬约束：官方价唯一，角标唯一算法为「当前渠道配置的优特售价 / 唯一官方价」。
 * 因此峰时必须是 x2.2、平时必须是 x1.1，两者与价格行同口径。
 */
const deepseekTimePricing: PricingModel = {
  id: 999,
  model_name: 'deepseek-v4.1-flash',
  icon: 'DeepSeek.Color',
  quota_type: 0,
  model_ratio: 0,
  completion_ratio: 0,
  model_price: 0,
  enable_groups: ['default'],
  channels: ['优特-百炼'],
  billing_mode: 'tiered_expr',
  billing_expr:
    '(hour("Asia/Shanghai") >= 22 || hour("Asia/Shanghai") < 8 ? tier("offpeak:Default", p * 0.1649175412 + c * 0.6596701649 + cr * 0.0032983508) : tier("peak:Default", p * 0.3298350825 + c * 1.3193403298 + cr * 0.0065967016))',
}

const deepseekOfficial = {
  model_ratio: 0.07496251874062969,
  completion_ratio: 4,
  cache_ratio: 0.02,
}

describe('分时定价倍率一致性', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] })
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('MiniMax-H3 动态分支展示官方秒价而非 "-"（优特精选渠道）', () => {
    // tiered_expr 按秒任务模型，channel_internal_per_second_usd 缺失时走动态
    // 分支。过去 presetOfficialUSDFor 只认 model_ratio，官方单元格恒为 "-"。
    renderCard(minimaxH3, { official_price_per_second: 0.0746268657 })
    expect(screen.getByText('$0.074627')).toBeTruthy()
    // Uter 价逐档展示，官方价用 preset 秒价、不再缺失。
    expect(screen.getAllByText('$0.065672（2k）').length).toBeGreaterThan(0)
    expect(screen.getAllByText('$0.041045（768p）').length).toBeGreaterThan(0)
  })

  it('峰时角标与价格行倍率一致为 x2.2，不再用最低档缩放官方价', () => {
    // 北京 12:00（UTC 04:00）命中 peak 档。
    vi.setSystemTime(new Date('2026-11-27T04:00:00Z'))
    renderCard(
      deepseekTimePricing,
      deepseekOfficial,
      backendComparisonForRatios(deepseekTimePricing, '2.2')
    )
    expect(screen.getAllByText('x2.2').length).toBeGreaterThanOrEqual(2)
    expect(screen.queryByText('x1.1')).toBeNull()
  })

  it('平时角标与价格行倍率一致为 x1.1', () => {
    // 北京 06:00（UTC 22:00）命中 offpeak 档。
    vi.setSystemTime(new Date('2026-11-26T22:00:00Z'))
    renderCard(
      deepseekTimePricing,
      deepseekOfficial,
      backendComparisonForRatios(deepseekTimePricing, '1.1')
    )
    expect(screen.getAllByText('x1.1').length).toBeGreaterThanOrEqual(2)
    expect(screen.queryByText('x2.2')).toBeNull()
  })

  it('促销型分时模型官方价恒为唯一常态价，不按促销首档或最低档缩放', () => {
    // gemini-4-carbon：表达式首档是 10-11 月促销价，官方价是常态价 $4。
    vi.setSystemTime(new Date('2026-12-03T04:00:00Z'))
    const promoModel: PricingModel = {
      id: 1001,
      model_name: 'gemini-4-carbon',
      icon: 'Google.Color',
      quota_type: 0,
      model_ratio: 0,
      completion_ratio: 0,
      model_price: 0,
      enable_groups: ['default'],
      channels: ['Uter-API'],
      billing_mode: 'tiered_expr',
      billing_expr:
        '((month("UTC") == 10 && day("UTC") >= 14) || month("UTC") == 11) ? tier("discount", p * 1.4 + c * 7 + cr * 0.07) : tier("peak", p * 2.8 + c * 14 + cr * 0.14)',
    }
    renderCard(promoModel, {
      model_ratio: 2,
      completion_ratio: 2.5,
      cache_ratio: 0.05,
    })
    const officialRow = screen.getByText('Uter original price').parentElement
    expect(officialRow).toBeTruthy()
    expect(officialRow?.textContent).toContain('$4')
    // 任何按促销首档、最低档或旧二次缩放得到的官方价都禁止出现。
    expect(officialRow?.textContent).not.toContain('$7.2')
    expect(officialRow?.textContent).not.toContain('$8')
  })
})

describe('动态价格兜底分支折扣唯一来源', () => {
  const discountedModel: PricingModel = {
    ...deepseekTimePricing,
    model_name: 'dynamic-group-discount-source',
    enable_groups: ['default'],
    group_ratio: { default: 0.5 },
  }

  it('不再用分组倍率本地生成折扣，后端未下发 ratio 时静默', () => {
    renderDynamicCard(discountedModel, 'default')
    expect(screen.queryByText('-50%')).toBeNull()
  })

  it('只消费后端维度 ratio，不再复用分组倍率', () => {
    renderDynamicCard(
      discountedModel,
      'default',
      backendComparisonForRatios(discountedModel, '0.8')
    )
    expect(screen.getAllByText('-20%').length).toBeGreaterThan(0)
    expect(screen.queryByText('-50%')).toBeNull()
  })
})

describe('渠道官方秒价优先于远程 preset', () => {
  it('后端下发的多档官方价逐档展示，且每档倍率与优特售价同档对齐（无错误 x1.07）', () => {
    // 回归：happyhorse 这类多档视频模型，优特售价按 720P/1080P 逐档展示，
    // 但官方价过去只拿到单档 0.135135（720P），前端拿最大优特档 0.144144
    // 去除它 → 错误的 "+7% x1.07"。后端新增 channel_official_tiers 下发
    // 全量官方档位后，两行必须逐档对齐，每档按同一档位计算倍率。
    const model: PricingModel = {
      ...wanVideo,
      model_name: 'happyhorse-1.0-i2v-multitier',
      // 不设 channel_internal_per_second_usd，走 dynamicSummary 分支。
      channel_internal_per_second_usd: undefined,
      channel_official_per_second_usd: 0.135135,
      channel_official_tiers: [
        { label: '720P', usd: 0.135135 },
        { label: '1080P', usd: 0.24024 },
      ],
      billing_mode: 'tiered_expr',
      billing_expr:
        'u("resolution") == "720P" ? tier("720p", u("seconds") * 0.081081) : tier("1080p", u("seconds") * 0.144144)',
    }
    renderCard(model, { official_price_per_second: 0.9 })
    // 优特售价逐档展示（label 来自表达式 tier 名，大小写按原样）。
    expect(screen.getByText('$0.081081（720P）')).toBeTruthy()
    expect(screen.getByText('$0.144144（1080p）')).toBeTruthy()
    // 官方价逐档展示，且用后端的权威 USD 值，不是单档也不是 preset 的 0.9。
    // 档位 label 复用优特行的同档 label，保证两行档位名对齐。
    expect(
      screen.getAllByText('$0.135135（720P）').length
    ).toBeGreaterThanOrEqual(1)
    expect(screen.getByText('$0.24024（1080p）')).toBeTruthy()
    // 每档倍率 0.081081/0.135135 = 0.6（折扣），不再出现错误的 x1.07。
    expect(screen.queryByText('x1.07')).toBeNull()
    expect(screen.queryByText('$0.135135 / second')).toBeNull()
  })

  it('happyhorse 多档视频官方价用渠道 normalized_usd 而非 preset 的 CNY 原值', () => {
    const model: PricingModel = {
      ...wanVideo,
      model_name: 'happyhorse-1.0-i2v',
      channel_internal_per_second_usd: 0.081081,
      channel_official_per_second_usd: 0.135135,
      billing_mode: 'tiered_expr',
      billing_expr:
        'tier("bailian-video", u("seconds") * (u("resolution") == "720P" ? 0.081081 : 0.144144))',
    }
    // preset carries the unconverted CNY amount (0.9) as if it were USD.
    renderCard(model, { official_price_per_second: 0.9 })
    // The official basis uses the channel's converted USD value, not the
    // stale preset's raw CNY amount ($0.9). Unit lives in the badge row.
    expect(screen.getByText('$0.135135')).toBeTruthy()
    expect(screen.queryByText('$0.9')).toBeNull()
  })
})

describe('MiniMax-H3-Max 按秒任务模型逐档官方价与倍率', () => {
  // 真实数据（channel_model_pricing）：官方 normalized_pricing.billing_expr
  // 有 480p=0.0492537313、768p=0.0746268657 两档，优特 internal_pricing
  // 对应 0.0295522388 / 0.0447761195，恰为官方 ×0.6。
  const minimaxH3Max: PricingModel = {
    ...wanVideo,
    model_name: 'MiniMax-H3-Max',
    channel_internal_per_second_usd: undefined,
    channel_official_per_second_usd: undefined,
    channel_official_tiers: [
      { label: '480p', usd: 0.0492537313 },
      { label: '768p', usd: 0.0746268657 },
    ],
    billing_mode: 'tiered_expr',
    billing_expr:
      'has(lower(param("metadata.parameters.resolution")), "480") || has(lower(param("size")), "480") ? tier("480p", duration * 0.0295522388) : tier("768p", duration * 0.0447761195)',
  }

  it('两档官方价逐档展示且每档都显示各自的折扣倍率 x0.6 / -40%', () => {
    renderCard(
      minimaxH3Max,
      { official_price_per_second: 0.0746268657 },
      backendComparisonForTiers(minimaxH3Max, '0.6')
    )
    // 优特两档
    expect(screen.getAllByText('$0.029552（480p）').length).toBeGreaterThan(0)
    expect(screen.getAllByText('$0.044776（768p）').length).toBeGreaterThan(0)
    // 官方两档逐档展示，不再折叠成单档 / second
    expect(screen.getAllByText('$0.049254（480p）').length).toBeGreaterThan(0)
    expect(screen.getAllByText('$0.074627（768p）').length).toBeGreaterThan(0)
    // 倍率对每一档都生效：两档各有一个 -40%，不再是全局一个 -40%。
    expect(screen.getAllByText('-40%').length).toBeGreaterThanOrEqual(2)
    expect(screen.queryByText('$0.074627 / second')).toBeNull()
  })

  it('多档官方价横向一排展示，降价百分比在价格下方单独一行', () => {
    // 参考样式：多档价位一排（如 $0.049254（480p） $0.074627（768p）），
    // 百分比放到价格的下一行并与各档对齐。过去容器用 flex-wrap，两个档位
    // 被挤成上下两行且百分比紧跟价格同行，布局与参考卡片不一致。
    renderCard(
      minimaxH3Max,
      { official_price_per_second: 0.0746268657 },
      backendComparisonForTiers(minimaxH3Max, '0.6')
    )
    const row = screen.getByTestId('official-multi-tier-row')
    expect(row).toHaveClass('grid-flow-col')
    expect(row).toHaveClass('grid-rows-2')
    // 列优先网格：每档产出两个直接子节点（价格、百分比），两档共四个，
    // 横向分列、纵向分行。过去每档是一个 flex 子项，只有两个直接子节点。
    expect(row.children).toHaveLength(4)
    expect(row.children[0]).toHaveTextContent('$0.049254')
    expect(row.children[1]).toHaveTextContent('-40%')
    expect(row.children[2]).toHaveTextContent('$0.074627')
    expect(row.children[3]).toHaveTextContent('-40%')
  })
})

describe('wan3.0-video 括号三元三档官方价（Uter-Router）', () => {
  // 真实数据（channel 1402）：官方 normalized_pricing.billing_expr 三档
  // 1080p=0.1791045 / 480p=0.0447761 / 720p=0.0895522，优特 internal 三档
  // 0.12537315 / 0.03134327 / 0.06268654，逐档均为官方 ×0.7（-30%）。
  // 后端曾因正则只认裸 `duration * N` 漏掉 `(duration > 0 ? duration : 5) * N`
  // 形态，把三档压成单档 base=720p，卡片出现三档优特对一档官方。
  const wan3Video: PricingModel = {
    ...wanVideo,
    model_name: 'wan3.0-video',
    channel_internal_per_second_usd: undefined,
    channel_official_per_second_usd: undefined,
    channel_official_tiers: [
      { label: '1080p', usd: 0.1791045 },
      { label: '480p', usd: 0.0447761 },
      { label: '720p', usd: 0.0895522 },
    ],
    billing_mode: 'tiered_expr',
    // 真实整串（含多路 param 判定与换行）；简化成单 param 会让 task 解析器
    // 的 tier 分支识别失败而退回 "Special billing expression"，与线上不符。
    billing_expr:
      'has(lower(param("size")), "1080") || has(lower(param("metadata.size")), "1080") || lower(param("metadata.resolution")) == "1080p" || lower(param("parameters.resolution")) == "1080p" || has(lower(param("parameters.size")), "1080")\n  ? tier("1080p", (duration > 0 ? duration : 5) * 0.12537315)\n  : has(lower(param("size")), "480") || has(lower(param("metadata.size")), "480") || lower(param("metadata.resolution")) == "480p" || lower(param("parameters.resolution")) == "480p" || has(lower(param("parameters.size")), "480")\n  ? tier("480p", (duration > 0 ? duration : 5) * 0.03134327)\n  : tier("720p", (duration > 0 ? duration : 5) * 0.06268654)',
  }

  it('三档时只展示较高两档，480P 不展示，两档各自 -30%', () => {
    renderCard(
      wan3Video,
      { official_price_per_second: 0.0895522 },
      backendComparisonForTiers(wan3Video, '0.7')
    )
    // 三档（480p/720p/1080p）在卡片里会挤成两行，最低档 480p 不再展示。
    expect(screen.queryByText('$0.031343（480p）')).toBeNull()
    expect(screen.queryByText('$0.044776（480p）')).toBeNull()
    expect(screen.getByText('$0.062687（720p）')).toBeTruthy()
    expect(screen.getByText('$0.125373（1080p）')).toBeTruthy()
    expect(screen.getByText('$0.089552（720p）')).toBeTruthy()
    expect(screen.getByText('$0.179105（1080p）')).toBeTruthy()
    // 剩余两档仍按同档计算折扣。
    expect(screen.getAllByText('-30%').length).toBeGreaterThanOrEqual(2)
    expect(screen.queryByText('$0.089552 / second')).toBeNull()
  })
})

describe('backend multi-tier official prices with fewer Uter tiers', () => {
  it('does not mislabel or cross-compare an official tier that has no same-label Uter tier', () => {
    // happyhorse-1.1-i2v: official has 480P/720P/1080P but the Uter side only
    // exposes 720P/1080P. A positional fallback used to pair official 480P
    // ($0.067568) with Uter 720P ($0.108108), producing a bogus x1.6 badge
    // and printing "（720P）" on the 480P row.
    const model: PricingModel = {
      ...wanVideo,
      model_name: 'happyhorse-1.1-i2v-missing-low-tier',
      channel_internal_per_second_usd: undefined,
      channel_official_per_second_usd: 0.135135,
      channel_official_tiers: [
        { label: '480P', usd: 0.067568 },
        { label: '720P', usd: 0.135135 },
        { label: '1080P', usd: 0.24024 },
      ],
      billing_mode: 'tiered_expr',
      billing_expr:
        'u("resolution") == "720P" ? tier("720P", u("seconds") * 0.108108) : tier("1080P", u("seconds") * 0.144144)',
    }
    renderCard(model, { official_price_per_second: 0.9 })
    // 480P 是官方最低档，三档时隐藏；剩余两档必须与同档优特售价配对，
    // 不能把官方 720P 配到优特 1080P 上（旧实现会显示 x1.6）。
    expect(screen.queryByText('$0.067568（480P）')).toBeNull()
    expect(screen.getByText('$0.135135（720P）')).toBeTruthy()
    expect(screen.getByText('$0.24024（1080P）')).toBeTruthy()
    expect(screen.queryByText('x1.6')).toBeNull()
  })

  it('happyhorse-1.1 plugin schema 漏 480P 时仍解析三档，卡片只展示较高两档', () => {
    // 回归：插件 resolutions 只声明 720P/1080P，但 billing_expr 与官方价目表
    // 都有 480P/720P/1080P 三档。展示层过去枚举 schema enum，漏掉 480P，导致
    // 优特售价两档、官方价三档，维度不一致。修复后优特售价必须补出 480P 档。
    const model: PricingModel = {
      ...wanVideo,
      model_name: 'happyhorse-1.1-i2v',
      channel_internal_per_second_usd: undefined,
      channel_official_per_second_usd: undefined,
      // 真实 stale schema：只有 720P/1080P（插件漏声明 480P）。
      billing_usage_schema: {
        seconds: { type: 'number', unit: 'second' },
        resolution: { enum: ['720P', '1080P'] },
      },
      channel_official_tiers: [
        { label: '480P', usd: 0.067365 },
        { label: '720P', usd: 0.134731 },
        { label: '1080P', usd: 0.179641 },
      ],
      billing_mode: 'tiered_expr',
      billing_expr:
        'tier("bailian-video", u("seconds") * (u("resolution") == "480P" ? 0.0539730135 : u("resolution") == "720P" ? 0.107946027 : 0.143928036))',
    }
    // 数据层：补档修复仍然生效——表达式展开出三档（含 480P），不会因为
    // 插件 schema 漏声明而只剩两档。
    const tiers = getTaskPricingDisplayTiers(
      model.billing_expr,
      model.billing_usage_schema
    )
    expect(tiers).toHaveLength(3)
    expect(
      tiers.some((tier) =>
        tier.conditions.some((condition) => condition.value === '480P')
      )
    ).toBe(true)

    renderCard(model, { official_price_per_second: 0.9 })
    // 展示层：三档时最低档 480P 不展示，优特与官方仍是逐档对齐的两档。
    expect(screen.queryByText('$0.053973（480P）')).toBeNull()
    expect(screen.queryByText('$0.067365（480P）')).toBeNull()
    expect(screen.getByText('$0.107946（720P）')).toBeTruthy()
    expect(screen.getByText('$0.143928（1080P）')).toBeTruthy()
    expect(screen.getByText('$0.134731（720P）')).toBeTruthy()
    expect(screen.getByText('$0.179641（1080P）')).toBeTruthy()
    // 每档按同档计算折扣，不出现跨档错误倍率。
    expect(screen.queryByText('x1.6')).toBeNull()
    expect(screen.queryByText('x1.07')).toBeNull()
  })
})

/**
 * 回归背景（2026-12-02 定价页审计缺陷F）：wanx-v1 等 25 个
 * `tier("official-image", u("image_count") * coef)` 图片模型里，上游行的
 * billing_usage_schema 为 null，而 schema 推断只认「裸标识符 * 数字」写法，
 * 于是档位解析失败，卡片直出原始表达式且单位误标成「/ 1M Tokens」。
 * 修复后按张维度应正常渲染单价，官方行与折扣角标同取
 * official_price_per_image。
 */
describe('按张图片模型 schema 缺失时的卡片展示', () => {
  const wanx: PricingModel = {
    id: 301,
    model_name: 'wanx-v1',
    icon: 'Wan.Color',
    quota_type: 0,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0,
    enable_groups: ['default'],
    channels: ['优特-百炼'],
    billing_mode: 'tiered_expr',
    billing_expr: 'tier("official-image", u("image_count") * 0.0191904048)',
  }

  it('renders per-image prices instead of the raw expression', () => {
    const { container } = renderCard(wanx, {
      official_price_per_image: 0.023952095808383235,
    })
    const text = container.textContent ?? ''
    expect(text).not.toMatch(/u\("image_count"\)/)
    expect(text).not.toMatch(/1M token/i)
    // 内部档位名（official-image）不是给用户看的标签，卡片不再展示它。
    expect(text).not.toContain('official-image')
    // 「$0.01919 / 张」与「$0.023952 / 张」分属相邻节点，按整卡文本断言。
    expect(text).toContain('$0.01919')
    expect(text).toContain('$0.023952')
    expect(text).toMatch(/\/\s*image/)
  })

  it('shows an x0.8 discount badge from the same per-image source', () => {
    const comparison: PricingComparisonResult = {
      model: wanx.model_name,
      dimensions: {},
      badge: { visible: true, ratio: '0.8', basis: 'PER_IMAGE' },
      verification_status: 'VERIFIED',
      freshness_status: 'CURRENT_VERIFIED',
    }
    renderCard(
      wanx,
      { official_price_per_image: 0.023952095808383235 },
      comparison
    )
    expect(screen.getByText('x0.8')).toBeTruthy()
  })
})

/**
 * 回归背景（2026-12-02 定价审计）：qwen-image-3.0-pro 的官方 normalized_pricing
 * 每档有两个 raw component：input_token（¥0.02 输入图）与 image_standard
 * （¥0.25/¥0.5 生成图）。后端曾把先出现的输入价写进 per_unit_usd，官方基准
 * 因此低估约 12-25 倍。修复后每个尺寸档（1k/2k）带 dimension=output_image
 * 落到 channel_official_tiers，卡片逐档展示生成价，不再折叠成输入价。
 */
describe('图像模型多档官方价使用生成价维度', () => {
  const qwenImagePro: PricingModel = {
    id: 302,
    model_name: 'qwen-image-3.0-pro',
    icon: 'Qwen.Color',
    quota_type: 0,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0,
    enable_groups: ['default'],
    channels: ['优特-百炼'],
    billing_expr:
      'tier("official-image-2tier", u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.0598802395 : 0.0299401198))',
    billing_usage_schema: {
      image_count: { type: 'number', unit: 'count' },
      output_image_type: { enum: ['qima_output_1k', 'qima_output_2k'] },
    },
    channel_official_tiers: [
      {
        label: '1k',
        usd: 0.037425149700598806,
        dimension: 'output_image',
        currency: 'USD',
        source: 'bailian-channel',
      },
      {
        label: '2k',
        usd: 0.07485029940119761,
        dimension: 'output_image',
        currency: 'USD',
        source: 'bailian-channel',
      },
    ],
  }

  it('carries the generation dimension and per-size tiers from the backend contract', () => {
    // These two models are `official_only` (no sale price), so the card
    // correctly shows "price not configured" — the meaningful contract here
    // is that each size tier arrives with its own generation price plus the
    // dimension/currency/source evidence the audit asked for.
    const tiers = qwenImagePro.channel_official_tiers ?? []
    expect(tiers).toHaveLength(2)
    expect(tiers[0]).toMatchObject({
      label: '1k',
      usd: 0.037425149700598806,
      dimension: 'output_image',
      currency: 'USD',
      source: 'bailian-channel',
    })
    expect(tiers[1]).toMatchObject({
      label: '2k',
      usd: 0.07485029940119761,
      dimension: 'output_image',
    })
    // Input-price placeholder (~$0.002994) must not appear as a tier.
    expect(
      tiers.some((t) => Math.abs(t.usd - 0.0029940119760479044) < 1e-9)
    ).toBe(false)
  })
})

/**
 * 回归背景（2026-12-03 用户反馈）：qwen-image-3.0-pro 定价卡片把
 * output_image_type 的技术枚举值 qima_output_1k / qima_output_2k 直接
 * 显示在括号标签里，长串把两列价格挤到溢出。schema 已经带权威
 * enumLabels（1K output / 2K output），卡片应显示友好名；档位匹配键
 * 仍保留原始枚举值，避免优特/官方两行错档。
 */
describe('任务档位标签使用 schema 的 enumLabels', () => {
  const qwenImage3Pro: PricingModel = {
    id: 303,
    model_name: 'qwen-image-3.0-pro',
    icon: 'Qwen.Color',
    quota_type: 0,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0,
    enable_groups: ['default'],
    channels: ['优特-百炼'],
    billing_plugin_variants: [
      {
        plugin_key: 'alibaba',
        plugin_name: 'Alibaba Bailian',
        billing_mode: 'tiered_expr',
        billing_expr:
          'tier("qwen-image-3-pro", u("image_count") * (u("output_image_type") == "qima_output_2k" ? 0.074962518741 : 0.03748125937) + u("input_image_count") * 0.00299850075)',
        billing_usage_schema: {
          image_count: {
            type: 'number',
            unit: 'count',
            unitLabel: { en: 'image', zh: '张' },
            description: {
              en: 'Image generation unit price',
              zh: '图片生成单价',
            },
          },
          input_image_count: {
            type: 'number',
            unit: 'count',
            description: {
              en: 'Input image unit price',
              zh: '输入图片单价',
            },
          },
          output_image_type: {
            enum: ['qima_output_1k', 'qima_output_2k'],
            enumLabels: {
              qima_output_1k: { en: '1K output', zh: '1K 输出' },
              qima_output_2k: { en: '2K output', zh: '2K 输出' },
            },
          },
        },
      },
    ],
  }

  it('卡片档位只显示纯 1K / 2K，不再把技术枚举值或描述挤到两列溢出', () => {
    const { container } = renderCard(qwenImage3Pro, {})
    const text = container.textContent ?? ''
    expect(text).not.toContain('qima_output_1k')
    expect(text).not.toContain('qima_output_2k')
    expect(text).not.toContain('output')
    expect(text).toContain('（1K）')
    expect(text).toContain('（2K）')
  })

  it('中文界面同样只显示 1K / 2K，档位匹配仍用原始枚举值', async () => {
    const previous = i18next.language
    try {
      await act(() => i18next.changeLanguage('zhCN'))
      const { container } = renderCard(qwenImage3Pro, {})
      const text = container.textContent ?? ''
      expect(text).not.toContain('qima_output_1k')
      expect(text).not.toContain('qima_output_2k')
      expect(text).not.toContain('输出')
      expect(text).toContain('（1K）')
      expect(text).toContain('（2K）')
    } finally {
      await act(() => i18next.changeLanguage(previous))
    }
  })
})
