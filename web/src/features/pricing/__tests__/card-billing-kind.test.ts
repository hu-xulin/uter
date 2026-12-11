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

import {
  CARD_BILLING_KINDS,
  backendCardBillingKind,
  cardBillingKindInfo,
  deriveCardBillingKind,
  exprHasContextBranch,
  exprHasImageDimension,
  exprHasTimeFunction,
  getCardBilling,
  isCardBillingKind,
  type CardBillingKind,
} from '../lib/card-billing-kind'
import type { PricingModel } from '../types'

function modelOf(partial: Partial<PricingModel>): PricingModel {
  return {
    id: 1,
    model_name: 'test-model',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 1,
    enable_groups: ['default'],
    ...partial,
  } as PricingModel
}

const SINGLE_TOKEN_EXPR = 'tier("base", p * 10 + c * 50 + cr * 1 + cc * 12.5)'
const CONTEXT_EXPR =
  'len <= 272000 ? tier("standard", p * 0.1 + c * 0.5) : tier("long_context", p * 0.2 + c * 0.75)'
const TIME_GATED_EXPR =
  '((month("UTC") == 10 && day("UTC") >= 14) || month("UTC") == 11) ? tier("discount", p * 2 + c * 10) : tier("peak", p * 4 + c * 20)'
const IMAGE_TOKEN_EXPR =
  'tier("base", p * 5 + c * 0 + cr * 1.25 + img * 8 + img_o * 30)'
const VIDEO_TASK_EXPR =
  'has(lower(param("metadata.parameters.resolution")), "480") ? tier("480p", p * 0.1) : tier("720p", p * 0.2)'

describe('卡片计费种类', () => {
  it('真源表覆盖全部计费种类且标识唯一', () => {
    const kinds = CARD_BILLING_KINDS.map((info) => info.kind)
    expect(new Set(kinds).size).toBe(kinds.length)
    for (const info of CARD_BILLING_KINDS) {
      expect(info.labelKey.length).toBeGreaterThan(0)
      expect(['token', 'request', 'image', 'second']).toContain(info.metering)
      expect(cardBillingKindInfo(info.kind)?.kind).toBe(info.kind)
    }
  })

  it('后端下发的计费种类优先于本地推导', () => {
    const model = modelOf({
      card_billing_kind: 'image_token',
      billing_expr: IMAGE_TOKEN_EXPR,
    })
    expect(backendCardBillingKind(model)).toBe('image_token')
    const billing = getCardBilling(model)
    expect(billing.kind).toBe('image_token')
    expect(billing.fromBackend).toBe(true)
  })

  it('后端未下发时回退本地推导', () => {
    const model = modelOf({ billing_expr: IMAGE_TOKEN_EXPR })
    const billing = getCardBilling(model)
    expect(billing.kind).toBe('image_token')
    expect(billing.fromBackend).toBe(false)
  })

  it('后端下发未知标识时按本地推导处理，不得直接采信', () => {
    const model = modelOf({
      card_billing_kind: 'not-a-real-kind',
      billing_expr: SINGLE_TOKEN_EXPR,
    })
    expect(isCardBillingKind('not-a-real-kind')).toBe(false)
    expect(backendCardBillingKind(model)).toBeUndefined()
    expect(getCardBilling(model).kind).toBe('token_single')
  })
})

describe('图像 token 维度必须与文本 token 区分', () => {
  it('含 img/img_o 维度的表达式判定为 image_token', () => {
    expect(
      deriveCardBillingKind(modelOf({ billing_expr: IMAGE_TOKEN_EXPR }))
    ).toBe('image_token')
    expect(exprHasImageDimension(IMAGE_TOKEN_EXPR)).toBe(true)
    expect(exprHasImageDimension(SINGLE_TOKEN_EXPR)).toBe(false)
  })

  it('图像维度优先于固定价判定', () => {
    // gpt-image-2 的 quota_type=1，但真实计费是图像 token 维度。
    expect(
      deriveCardBillingKind(
        modelOf({
          quota_type: 1,
          model_price: 0.211,
          billing_expr: IMAGE_TOKEN_EXPR,
        })
      )
    ).toBe('image_token')
  })

  it('文本 token 模型不得判定为 image_token', () => {
    expect(
      deriveCardBillingKind(modelOf({ billing_expr: SINGLE_TOKEN_EXPR }))
    ).not.toBe('image_token')
  })
})

describe('单档与上下文多档的区分', () => {
  it('单档表达式不得因引用 p 变量被误判为上下文多档', () => {
    expect(
      deriveCardBillingKind(modelOf({ billing_expr: SINGLE_TOKEN_EXPR }))
    ).toBe('token_single')
    expect(exprHasContextBranch(SINGLE_TOKEN_EXPR)).toBe(false)
  })

  it('多档且含长度比较的表达式判定为上下文多档', () => {
    expect(deriveCardBillingKind(modelOf({ billing_expr: CONTEXT_EXPR }))).toBe(
      'token_context'
    )
    expect(exprHasContextBranch(CONTEXT_EXPR)).toBe(true)
  })
})

describe('时段门控与任务分支', () => {
  it('引用时间函数的表达式判定为时段门控', () => {
    expect(
      deriveCardBillingKind(modelOf({ billing_expr: TIME_GATED_EXPR }))
    ).toBe('token_time_gated')
    expect(exprHasTimeFunction(TIME_GATED_EXPR)).toBe(true)
    expect(exprHasTimeFunction(SINGLE_TOKEN_EXPR)).toBe(false)
  })

  it('含请求参数分支的表达式判定为按秒档', () => {
    expect(
      deriveCardBillingKind(modelOf({ billing_expr: VIDEO_TASK_EXPR }))
    ).toBe('video_second')
  })
})

describe('按次与按秒按媒体族分流', () => {
  it('固定价按媒体族分流', () => {
    expect(
      deriveCardBillingKind(modelOf({ quota_type: 1, category: 'image' }))
    ).toBe('image_call')
    expect(
      deriveCardBillingKind(modelOf({ quota_type: 1, category: 'video' }))
    ).toBe('video_call')
    expect(
      deriveCardBillingKind(modelOf({ quota_type: 1, category: 'audio' }))
    ).toBe('audio_call')
    expect(
      deriveCardBillingKind(modelOf({ quota_type: 1, category: 'chat' }))
    ).toBe('token_call')
  })

  it('按秒价按媒体族分流', () => {
    expect(
      deriveCardBillingKind(
        modelOf({ channel_internal_per_second_usd: 0.02, category: 'video' })
      )
    ).toBe('video_second')
    expect(
      deriveCardBillingKind(
        modelOf({ channel_internal_per_second_usd: 0.01, category: 'audio' })
      )
    ).toBe('audio_second')
  })

  it('无表达式判定为纯倍率推导', () => {
    expect(deriveCardBillingKind(modelOf({}))).toBe('token_ratio')
  })
})

describe('规格七类与计费种类的对应关系', () => {
  // 与后端 model/card_billing_kind.go 的真源表保持同一映射。
  const EXPECTED: Record<string, CardBillingKind> = {
    single_token_expr: 'token_single',
    context_prompt_tiered: 'token_context',
    date_time_gated: 'token_time_gated',
    video_per_second: 'video_second',
    image_token_dim: 'image_token',
    per_call_absolute: 'token_call',
    ratio_derived: 'token_ratio',
  }

  it('七类形态各自有唯一对应的计费种类', () => {
    const kinds = Object.values(EXPECTED)
    expect(new Set(kinds).size).toBe(kinds.length)
    for (const kind of kinds) {
      expect(cardBillingKindInfo(kind)).toBeDefined()
    }
  })
})
