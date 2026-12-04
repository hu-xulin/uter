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
import i18next from 'i18next'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { ModelCard } from '../components/model-card'
import type { PricingModel } from '../types'

/**
 * 计费徽标单位后缀（2026-12-03 用户反馈）。
 *
 * 跟「按量计费 (/ 1M Tokens)」同一套逻辑：单位只写在计费徽标后面，官方价
 * 单元格不再重复。任务/动态计费按价格行真实计费维度取单位：
 *   image_count / count → （/ 1张 图片）
 *   seconds / second   → （/ 1秒 视频）
 * 过去只按表达式能否识别成 Task billing 猜单位，wan2.2-s2v-detect 被判成
 * Dynamic Pricing 后徽标没有任何单位，官方价却又重复写「/ 张」。
 */

function renderCard(model: PricingModel, official: Record<string, number>) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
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
    </QueryClientProvider>
  )
}

let previousLanguage: string

beforeEach(async () => {
  previousLanguage = i18next.language
  await i18next.changeLanguage('zhCN')
})

afterEach(async () => {
  await i18next.changeLanguage(previousLanguage)
})

const imageExpr = 'tier("official-image", u("image_count") * 0.05)'
const videoExpr =
  'tier("bailian-video", u("seconds") * (u("resolution") == "720P" ? 0.08 : 0.12))'

type UnitCase = {
  name: string
  model: PricingModel
  official: Record<string, number>
  expectedSuffix: string
  forbiddenOfficialUnit: string
}

const cases: UnitCase[] = [
  {
    name: '任务计费 + 图片单位 → （/ 1张 图片），官方价不重复 / 张',
    model: {
      id: 1,
      model_name: 'wan2.7-image-pro',
      quota_type: 0,
      model_ratio: 0,
      completion_ratio: 0,
      model_price: 0,
      enable_groups: ['default'],
      billing_mode: 'tiered_expr',
      billing_expr: imageExpr,
      billing_usage_schema: {
        image_count: { type: 'number', unit: 'count' },
      },
    } as unknown as PricingModel,
    official: { official_price_per_image: 0.0625 },
    expectedSuffix: '（/ 1张 图片）',
    forbiddenOfficialUnit: '/ 张',
  },
  {
    name: '动态计费 + 图片单位 → （/ 1张 图片），不得再挂 token 后缀',
    model: {
      id: 2,
      model_name: 'wan2.2-s2v-detect',
      quota_type: 0,
      model_ratio: 0,
      completion_ratio: 0,
      model_price: 0,
      enable_groups: ['default'],
      billing_mode: 'tiered_expr',
      billing_expr: imageExpr,
      // 没有 schema：withInferredUsageSchema 推断出 count，计费徽标为 Dynamic Pricing
    } as unknown as PricingModel,
    official: { official_price_per_image: 0.0625 },
    expectedSuffix: '（/ 1张 图片）',
    forbiddenOfficialUnit: '/ 张',
  },
  {
    name: '任务计费 + 视频秒单位 → （/ 1秒 视频）',
    model: {
      id: 3,
      model_name: 'wan2.7-t2v-2026-06-12',
      quota_type: 0,
      model_ratio: 0,
      completion_ratio: 0,
      model_price: 0,
      enable_groups: ['default'],
      billing_mode: 'tiered_expr',
      billing_expr: videoExpr,
      billing_usage_schema: {
        resolution: { enum: ['720P', '1080P'] },
        seconds: { type: 'number', unit: 'second' },
      },
    } as unknown as PricingModel,
    official: {},
    expectedSuffix: '（/ 1秒 视频）',
    forbiddenOfficialUnit: '/ 秒',
  },
]

describe('计费徽标单位后缀', () => {
  it.each(cases)('$name', (item) => {
    const { container } = renderCard(item.model, item.official)
    const text = container.textContent ?? ''
    expect(text).toContain(item.expectedSuffix)
    expect(text).not.toContain(item.forbiddenOfficialUnit)
    // 图片动态计费的模型过去会同时挂 token 后缀，两个单位互相矛盾。
    expect(text).not.toContain('（/ 1M Tokens）')
  })

  it('token 模型仍显示 1M Tokens 后缀', () => {
    const tokenModel = {
      id: 4,
      model_name: 'glm-5.3',
      quota_type: 0,
      model_ratio: 0.6,
      completion_ratio: 3.5,
      model_price: 0,
      enable_groups: ['default'],
    } as unknown as PricingModel
    const { container } = renderCard(tokenModel, {
      model_ratio: 1.2012,
      completion_ratio: 3.5,
    })
    const text = container.textContent ?? ''
    expect(text).toContain('（/ 1M Tokens）')
    expect(text).not.toContain('（/ 1张 图片）')
    expect(text).not.toContain('（/ 1秒 视频）')
  })

  it('按次计费模型：单位后缀并入徽标行，价格区不再有独立的「按次」表头', () => {
    const requestModel = {
      id: 5,
      model_name: 'gemini-3.1-flash-image-preview',
      quota_type: 1,
      model_ratio: 0,
      completion_ratio: 0,
      model_price: 0.0755,
      enable_groups: ['default'],
    } as unknown as PricingModel
    const { container } = renderCard(requestModel, {})
    const text = container.textContent ?? ''
    // 测试环境 i18next 未加载 zh 资源，徽标 t('Per Request') 回退为 key；
    // 单位后缀由 isChinese 生成为「（/ 1次）」，/ 后保留一个空格。
    // 二者在同一 flex 行，textContent 连续即为「按次计费（/ 1次）」。
    expect(text).toContain('Request metering（/ 1次）')
    // 价格区不再把「按次」作为单独表头渲染成第二行。
    expect(screen.queryByText('Per-request')).not.toBeInTheDocument()
  })

  it('分时计费与按量收费同层级：只显示「Time-tiered（/ 1M Tokens）」一个徽标', () => {
    const timePricedModel = {
      id: 6,
      model_name: 'gemini-4-carbon',
      quota_type: 0,
      model_ratio: 0,
      completion_ratio: 0,
      model_price: 0,
      enable_groups: ['default'],
      billing_mode: 'tiered_expr',
      billing_expr:
        'hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? tier("peak", p * 3) : tier("off_peak", p * 1.5)',
    } as unknown as PricingModel
    const { container } = renderCard(timePricedModel, {
      model_ratio: 8,
      completion_ratio: 40,
    })
    const text = container.textContent ?? ''
    // 分时计费取代主徽标文案，单位后缀仍按 token 计量口径给出，仅一个徽标。
    expect(text).toContain('Time-tiered（/ 1M Tokens）')
    expect(text).not.toContain('Token metering（/ 1M Tokens）')
    // 不再并列一个独立的「Time-tiered」子徽标节点。
    expect(screen.queryByText('Time-tiered')).not.toBeInTheDocument()
  })

  it('分时计费卡片不再展示「当前时段定价」说明文字', () => {
    const timePricedModel = {
      id: 7,
      model_name: 'gemini-4-carbon',
      quota_type: 0,
      model_ratio: 0,
      completion_ratio: 0,
      model_price: 0,
      enable_groups: ['default'],
      billing_mode: 'tiered_expr',
      billing_expr:
        'hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 18 ? tier("peak", p * 3) : tier("off_peak", p * 1.5)',
    } as unknown as PricingModel
    renderCard(timePricedModel, { model_ratio: 8, completion_ratio: 40 })
    expect(screen.queryByText('Current period price')).not.toBeInTheDocument()
  })
})
