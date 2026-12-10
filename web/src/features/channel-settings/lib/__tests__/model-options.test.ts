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
  CHANNEL_TYPE_OPENAI,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_BAILIAN,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_ROUTE,
} from '../../constants'
import { buildChannelModelOptions } from '../model-options'

type Case = {
  name: string
  channelType: number | null | undefined
  allModels: string[]
  upstreamModels: string[]
  detectedModels?: string[]
  selectedModels: string[]
  pluginModels?: string[]
  mappingTargets?: string[]
  expected: string[]
}

const SCOPED_TYPES: Array<[string, number]> = [
  ['Uter-API(1001)', CHANNEL_TYPE_UTER_API],
  ['Uter-Router(1002)', CHANNEL_TYPE_UTER_ROUTE],
  ['Uter-Claude(1003)', CHANNEL_TYPE_UTER_CLAUDE],
  ['Uter-GPT(1004)', CHANNEL_TYPE_UTER_GPT],
  ['Uter-Bailian(1005)', CHANNEL_TYPE_UTER_BAILIAN],
]

describe('buildChannelModelOptions — 跨渠道模型边界', () => {
  test.each<Case>([
    {
      name: 'Bailian 编辑态：全局 gpt-6-astra 不得进入候选',
      channelType: CHANNEL_TYPE_UTER_BAILIAN,
      allModels: ['gpt-6-astra', 'gpt-4o', 'MiniMax-M2.5'],
      upstreamModels: ['MiniMax-M2.5', 'glm-5'],
      detectedModels: ['glm-5', 'deepseek-v4-pro'],
      selectedModels: ['MiniMax-M2.5'],
      expected: [
        'MiniMax-M2.5',
        'glm-5',
        'deepseek-v4-pro',
      ],
    },
    {
      name: '空上游 + 空检测时仅保留已选/插件/映射目标，绝不回退全局',
      channelType: CHANNEL_TYPE_UTER_BAILIAN,
      allModels: ['gpt-6-astra', 'claude-sonnet-5'],
      upstreamModels: [],
      detectedModels: [],
      selectedModels: ['qwen-plus'],
      pluginModels: ['video-a-1'],
      mappingTargets: ['alias-target'],
      expected: ['qwen-plus', 'video-a-1', 'alias-target'],
    },
    {
      name: '上游获取结果为空但服务端检测到模型时以检测模型为边界',
      channelType: CHANNEL_TYPE_UTER_ROUTE,
      allModels: ['outside-model'],
      upstreamModels: [],
      detectedModels: ['detected-a', 'detected-b'],
      selectedModels: [],
      expected: ['detected-a', 'detected-b'],
    },
    {
      name: '去重与空值/空白过滤保持顺序稳定',
      channelType: CHANNEL_TYPE_UTER_API,
      allModels: ['outside'],
      upstreamModels: ['m1', ' m1 ', '', '  ', 'm2'],
      detectedModels: ['m2', 'm3'],
      selectedModels: ['m1', 'm4'],
      expected: ['m1', 'm2', 'm3', 'm4'],
    },
    {
      name: '其他渠道类型保持 new-api 通用全局候选',
      channelType: CHANNEL_TYPE_OPENAI,
      allModels: ['gpt-6-astra', 'gpt-4o'],
      upstreamModels: ['upstream-only'],
      detectedModels: ['detected-only'],
      selectedModels: ['gpt-4o'],
      pluginModels: ['video-a-1'],
      expected: ['gpt-6-astra', 'gpt-4o', 'video-a-1'],
    },
    {
      name: 'channelType 缺失时 fail-closed 到通用行为（不误删候选）',
      channelType: null,
      allModels: ['a', 'b'],
      upstreamModels: ['c'],
      selectedModels: [],
      expected: ['a', 'b'],
    },
  ])('$name', (c) => {
    expect(
      buildChannelModelOptions({
        channelType: c.channelType,
        allModels: c.allModels,
        upstreamModels: c.upstreamModels,
        detectedModels: c.detectedModels,
        selectedModels: c.selectedModels,
        pluginModels: c.pluginModels,
        mappingTargets: c.mappingTargets,
      })
    ).toEqual(c.expected)
  })

  test.each(SCOPED_TYPES)(
    '%s 一律排除全局模型且保留已选模型',
    (_label, type) => {
      const result = buildChannelModelOptions({
        channelType: type,
        allModels: ['cross-channel-model'],
        upstreamModels: ['scoped-a'],
        selectedModels: ['scoped-b'],
      })
      expect(result).toEqual(['scoped-a', 'scoped-b'])
      expect(result).not.toContain('cross-channel-model')
    }
  )

  test('已配置的重定向目标在 scoped 渠道编辑态不丢失', () => {
    const result = buildChannelModelOptions({
      channelType: CHANNEL_TYPE_UTER_ROUTE,
      allModels: ['cross-channel-model'],
      upstreamModels: ['upstream-a'],
      selectedModels: [],
      mappingTargets: ['alias-b'],
    })
    expect(result).toContain('alias-b')
    expect(result).not.toContain('cross-channel-model')
  })
})
