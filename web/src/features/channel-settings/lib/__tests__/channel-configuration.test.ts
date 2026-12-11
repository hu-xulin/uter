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
import { expect, test } from 'vitest'

import {
  CHANNEL_TYPE_TASK_PLUGIN,
  CHANNEL_TYPE_UTER,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
} from '../../constants'
import {
  providerTargetFromChannelType,
  shouldFetchCreatePricePreview,
  shouldFetchSavedPricePreview,
  type ChannelConfigurationSection,
} from '../channel-configuration'

const CHANNEL_TYPE_OPENAI = 1

// 编辑态加载已有渠道时必须还原出与创建态供应商选择器完全相同的 target，
// 否则依赖 isUterApiTarget / isUterRouteTarget 的界面分支会与创建态不一致。
test('every channel type maps to the same provider target used at creation', () => {
  expect(providerTargetFromChannelType(CHANNEL_TYPE_OPENAI)).toEqual({
    kind: 'builtin',
    type: CHANNEL_TYPE_OPENAI,
  })
  // type 60 是 Uter 中继，属于普通内置渠道，不能被误判为托管 Uter-API。
  expect(providerTargetFromChannelType(CHANNEL_TYPE_UTER)).toEqual({
    kind: 'builtin',
    type: CHANNEL_TYPE_UTER,
  })
  expect(
    providerTargetFromChannelType(CHANNEL_TYPE_TASK_PLUGIN, 'sora')
  ).toEqual({ kind: 'plugin', key: 'sora' })
  // 缺少插件 key 时仍返回 plugin 形态，不会退化成 builtin 61。
  expect(providerTargetFromChannelType(CHANNEL_TYPE_TASK_PLUGIN, '')).toEqual({
    kind: 'plugin',
    key: '',
  })
  // Uter family 三种品牌共用创建向导，但必须带上落库 type，否则编辑态
  // 无法还原 Uter-Claude / Uter-GPT 的独立供应商卡片。
  expect(providerTargetFromChannelType(CHANNEL_TYPE_UTER_API)).toEqual({
    kind: 'uterapi',
    type: CHANNEL_TYPE_UTER_API,
  })
  expect(providerTargetFromChannelType(CHANNEL_TYPE_UTER_CLAUDE)).toEqual({
    kind: 'uterapi',
    type: CHANNEL_TYPE_UTER_CLAUDE,
  })
  expect(providerTargetFromChannelType(CHANNEL_TYPE_UTER_GPT)).toEqual({
    kind: 'uterapi',
    type: CHANNEL_TYPE_UTER_GPT,
  })
  expect(providerTargetFromChannelType(CHANNEL_TYPE_UTER_ROUTE)).toEqual({
    kind: 'uterroute',
  })
})

// 1256 是 Uter-Router type 1002，历史上编辑时被还原成 builtin，导致编辑与创建
// 走不同界面分支。这里锁定该类型必须还原为 uterroute。
test('channel 1256 Uter-Router type restores to the managed route target', () => {
  const target = providerTargetFromChannelType(1002)
  expect(target).toEqual({ kind: 'uterroute' })
  expect(target.kind === 'uterroute').toBe(true)
})

// 六价预览触发时机回归：六步向导写入的 section 是 WIZARD_STEP_IDS
// ('connection'/'pricing'/...)，不再是旧的 'pricing_fetch'。旧门槛让
// price-preview 从未被调用、创建态六价表恒只有表头；且在「连接与模型」
// 选完模型后必须立即可用。矩阵覆盖 section 来源、有无模型、两类向导。
type PreviewCase = {
  input: ChannelConfigurationSection
  hasModels: boolean
  createWant: boolean
  savedWant: boolean
  note: string
}

test.each<PreviewCase>([
  // 创建态：连接/模型步骤选完模型即应加载；价格步骤也应加载。
  {
    input: 'connection',
    hasModels: true,
    createWant: true,
    savedWant: false,
    note: '连接步骤选中模型后立即加载创建态预览（用户裁决）',
  },
  {
    input: 'models',
    hasModels: true,
    createWant: true,
    savedWant: false,
    note: '内部 models section 归属连接步骤，同样立即加载',
  },
  {
    input: 'pricing',
    hasModels: true,
    createWant: true,
    savedWant: true,
    note: '价格步骤（向导实际写入值）两类预览都要加载',
  },
  {
    input: 'pricing_fetch',
    hasModels: true,
    createWant: true,
    savedWant: true,
    note: '旧内部名仍兼容，不改历史调用方语义',
  },
  {
    input: 'pricing_config',
    hasModels: true,
    createWant: true,
    savedWant: true,
    note: '旧内部 pricing_config 映射价格步骤',
  },
  {
    input: 'connection',
    hasModels: false,
    createWant: false,
    savedWant: false,
    note: '无模型时创建态不请求，保持 idle 空表',
  },
  {
    input: 'pricing',
    hasModels: false,
    createWant: false,
    savedWant: true,
    note: '编辑态只读预览按 section 触发，与模型数无关',
  },
  {
    input: 'auto_update',
    hasModels: true,
    createWant: false,
    savedWant: false,
    note: '检测与更新等非价格步骤不触发任何预览',
  },
  {
    input: 'routing',
    hasModels: true,
    createWant: false,
    savedWant: false,
    note: '路由步骤不触发',
  },
  {
    input: 'other',
    hasModels: true,
    createWant: false,
    savedWant: false,
    note: '其他与确认步骤不触发',
  },
])(
  '预览触发判定：$note',
  ({ input, hasModels, createWant, savedWant }) => {
    expect(
      shouldFetchCreatePricePreview(input, hasModels),
      `create@${input}/models=${hasModels}`
    ).toBe(createWant)
    expect(
      shouldFetchSavedPricePreview(input),
      `saved@${input}/models=${hasModels}`
    ).toBe(savedWant)
  }
)
