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
import { describe, expect, test } from 'vitest'

import {
  channelPricingIdentityChangedForEdit,
  isSavingNewConsoleCredentials,
  shouldBlockSubmitForPricing,
} from '../channel-submit-guard'

describe('isSavingNewConsoleCredentials', () => {
  test('三字段齐全才算新增凭据', () => {
    expect(
      isSavingNewConsoleCredentials({
        console_login_url: 'https://dreamrouter.ai',
        console_username: 'user',
        console_password: 'secret',
      })
    ).toBe(true)
  })

  test('缺任一字段都不算（与 form 写入条件一致）', () => {
    expect(
      isSavingNewConsoleCredentials({
        console_login_url: 'https://dreamrouter.ai',
        console_username: 'user',
        console_password: '',
      })
    ).toBe(false)
    expect(
      isSavingNewConsoleCredentials({
        console_login_url: '  ',
        console_username: 'user',
        console_password: 'secret',
      })
    ).toBe(false)
    expect(isSavingNewConsoleCredentials({})).toBe(false)
  })
})

// 与后端 controller/channel.go#channelEditPricingIdentityChanged 同构的矩阵。
// 每行都是一次真实编辑场景：internal 是渠道 22/23 这类「未改模型」的保存，
// 必须放行；其余是真正改变服务模型身份的编辑，必须拦。
const identityCases: Array<{
  name: string
  currentModels: string[]
  currentModelMapping: string
  initialModels: string[]
  initialModelMapping: string
  expected: boolean
}> = [
  {
    name: '渠道 22/23：只改名称，模型列表与重定向都未变',
    currentModels: [
      'sf-qwen3-8b',
      'sf-qwen2.5-7b-instruct',
      'sf-bge-m3',
      'sf-qwen3-32b',
    ],
    currentModelMapping: '',
    initialModels: [
      'sf-qwen3-8b',
      'sf-qwen2.5-7b-instruct',
      'sf-bge-m3',
      'sf-qwen3-32b',
    ],
    initialModelMapping: '',
    expected: false,
  },
  {
    name: '模型顺序变化不算身份变化（后端用 name set 比较）',
    currentModels: ['sf-bge-m3', 'sf-qwen3-8b'],
    currentModelMapping: '',
    initialModels: ['sf-qwen3-8b', 'sf-bge-m3'],
    initialModelMapping: '',
    expected: false,
  },
  {
    name: '模型名首尾空白不算身份变化',
    currentModels: [' sf-qwen3-8b ', 'sf-bge-m3'],
    currentModelMapping: '',
    initialModels: ['sf-qwen3-8b', 'sf-bge-m3'],
    initialModelMapping: '',
    expected: false,
  },
  {
    name: '空模型名不参与身份',
    currentModels: ['sf-qwen3-8b', '', '   '],
    currentModelMapping: '',
    initialModels: ['sf-qwen3-8b'],
    initialModelMapping: '',
    expected: false,
  },
  {
    name: '新增模型是身份变化',
    currentModels: ['sf-qwen3-8b', 'sf-bge-m3', 'groq-gpt-oss-20b'],
    currentModelMapping: '',
    initialModels: ['sf-qwen3-8b', 'sf-bge-m3'],
    initialModelMapping: '',
    expected: true,
  },
  {
    name: '删除模型是身份变化',
    currentModels: ['sf-qwen3-8b'],
    currentModelMapping: '',
    initialModels: ['sf-qwen3-8b', 'sf-bge-m3'],
    initialModelMapping: '',
    expected: true,
  },
  {
    name: '同名替换是身份变化',
    currentModels: ['sf-qwen3-8b', 'sf-qwen3-32b'],
    currentModelMapping: '',
    initialModels: ['sf-qwen3-8b', 'sf-bge-m3'],
    initialModelMapping: '',
    expected: true,
  },
  {
    name: '重定向键顺序变化不算身份变化（后端用 map 比较）',
    currentModels: ['alias-a', 'alias-b'],
    currentModelMapping: '{"alias-b":"up-b","alias-a":"up-a"}',
    initialModels: ['alias-a', 'alias-b'],
    initialModelMapping: '{"alias-a":"up-a","alias-b":"up-b"}',
    expected: false,
  },
  {
    name: '重定向目标改变是身份变化',
    currentModels: ['alias-a'],
    currentModelMapping: '{"alias-a":"up-b"}',
    initialModels: ['alias-a'],
    initialModelMapping: '{"alias-a":"up-a"}',
    expected: true,
  },
  {
    name: '新增重定向是身份变化',
    currentModels: ['alias-a'],
    currentModelMapping: '{"alias-a":"up-a"}',
    initialModels: ['alias-a'],
    initialModelMapping: '',
    expected: true,
  },
  {
    name: '空对象与空串等价（后端都归为 nil）',
    currentModels: ['alias-a'],
    currentModelMapping: '{}',
    initialModels: ['alias-a'],
    initialModelMapping: '',
    expected: false,
  },
  {
    name: '无效 JSON 与空串等价（后端 normalize 返回 nil）',
    currentModels: ['alias-a'],
    currentModelMapping: 'not-json',
    initialModels: ['alias-a'],
    initialModelMapping: '',
    expected: false,
  },
  {
    name: '重定向键值首尾空白不算变化',
    currentModels: ['alias-a'],
    currentModelMapping: '{ "alias-a" : " up-a " }',
    initialModels: ['alias-a'],
    initialModelMapping: '{"alias-a":"up-a"}',
    expected: false,
  },
  {
    name: '新建渠道（初始为空）必然算身份变化',
    currentModels: ['sf-qwen3-8b'],
    currentModelMapping: '',
    initialModels: [],
    initialModelMapping: '',
    expected: true,
  },
  {
    name: '编辑原本无模型的渠道并加入模型是身份变化',
    currentModels: ['sf-qwen3-8b'],
    currentModelMapping: '',
    initialModels: [],
    initialModelMapping: '',
    expected: true,
  },
]

describe('channelPricingIdentityChangedForEdit', () => {
  test.each(identityCases)('$name', (testCase) => {
    expect(
      channelPricingIdentityChangedForEdit({
        currentModels: testCase.currentModels,
        currentModelMapping: testCase.currentModelMapping,
        initialModels: testCase.initialModels,
        initialModelMapping: testCase.initialModelMapping,
      })
    ).toBe(testCase.expected)
  })
})

describe('shouldBlockSubmitForPricing', () => {
  test('身份未变时不拦截：渠道 22/23 编辑保存的回归锁', () => {
    // 7 条 needs_review 价格行属于内部渠道的运营置零售价，后端 UpdateChannel
    // 在模型身份未变时根本不做价格校验，前端不得替它拦截。
    expect(
      shouldBlockSubmitForPricing({
        hasPricingData: true,
        blockingCount: 7,
        pricingIdentityChanged: false,
        formData: {},
      })
    ).toBe(false)
  })

  test('身份变化且有待审价格时拦截（与后端 draftPublishBlockers 同构）', () => {
    expect(
      shouldBlockSubmitForPricing({
        hasPricingData: true,
        blockingCount: 7,
        pricingIdentityChanged: true,
        formData: {},
      })
    ).toBe(true)
  })

  test('携带新凭据时放行，打破凭据/价格死锁', () => {
    expect(
      shouldBlockSubmitForPricing({
        hasPricingData: true,
        blockingCount: 17,
        pricingIdentityChanged: true,
        formData: {
          console_login_url: 'https://dreamrouter.ai',
          console_username: 'user',
          console_password: 'secret',
        },
      })
    ).toBe(false)
  })

  test('无待审价格时不拦截', () => {
    expect(
      shouldBlockSubmitForPricing({
        hasPricingData: true,
        blockingCount: 0,
        pricingIdentityChanged: true,
        formData: {},
      })
    ).toBe(false)
    expect(
      shouldBlockSubmitForPricing({
        hasPricingData: false,
        blockingCount: 17,
        pricingIdentityChanged: true,
        formData: {},
      })
    ).toBe(false)
  })
})
