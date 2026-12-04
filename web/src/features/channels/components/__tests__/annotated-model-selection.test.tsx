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
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { afterEach, expect, test } from 'vitest'

import {
  PRICE_ANOMALY_CHANNEL_UNAVAILABLE,
  PRICE_ANOMALY_OFFICIAL_UNAVAILABLE,
  collectModelAnnotations,
  isModelAnnotated,
  selectableModels,
} from '../../lib'
import { UpstreamModelSelection } from '../upstream-model-selection'

afterEach(() => {
  cleanup()
})

test.each([
  ['无官方价', 'gpt-no-official', PRICE_ANOMALY_OFFICIAL_UNAVAILABLE],
  ['无渠道价', 'gpt-no-channel', PRICE_ANOMALY_CHANNEL_UNAVAILABLE],
])('%s标注：模型可见且带标注，但禁止新勾选', (_, model, code) => {
  render(
    <UpstreamModelSelection
      models={[model, 'gpt-healthy']}
      selected={['gpt-healthy']}
      existingModels={[]}
      showChanges={false}
      onChange={() => undefined}
      priceAnomalies={{ [model]: [code] }}
    />
  )
  expect(screen.getByText(model)).toBeVisible()
  const checkbox = screen.getByRole('checkbox', { name: model })
  expect(checkbox).toHaveAttribute('aria-disabled', 'true')
  expect(
    screen.getByRole('checkbox', { name: 'gpt-healthy' })
  ).not.toHaveAttribute('aria-disabled', 'true')
})

test('价格标注批量选择只纳入未标注模型，标注模型保留展示', async () => {
  const user = userEvent.setup()
  function Harness() {
    const [selected, setSelected] = useState<string[]>([])
    return (
      <>
        <UpstreamModelSelection
          models={['gpt-healthy', 'gpt-no-official', 'gpt-no-channel']}
          selected={selected}
          existingModels={[]}
          showChanges={false}
          onChange={setSelected}
          priceAnomalies={{
            'gpt-no-official': [PRICE_ANOMALY_OFFICIAL_UNAVAILABLE],
            'gpt-no-channel': [PRICE_ANOMALY_CHANNEL_UNAVAILABLE],
          }}
        />
        <output aria-label='picked'>{selected.join(',')}</output>
      </>
    )
  }
  render(<Harness />)
  await user.click(screen.getByRole('button', { name: 'Select all models' }))
  expect(screen.getByLabelText('picked')).toHaveTextContent('gpt-healthy')
  expect(screen.getByLabelText('picked')).not.toHaveTextContent(
    'gpt-no-official'
  )
  expect(screen.getByLabelText('picked')).not.toHaveTextContent(
    'gpt-no-channel'
  )
  // 标注模型依然渲染，方便运营看到标注原因。
  expect(screen.getByText('gpt-no-official')).toBeVisible()
  expect(screen.getByText('gpt-no-channel')).toBeVisible()
})

// 价格标注模型必须自动取消选中，且不允许手动选中。
// 输入来源（无官方价/无渠道价）× 值形态（前后空白）× 状态流（初始已选）
// 统一在此矩阵精确断言：净化后选中集合为空，复选框禁选且未勾选。
test.each([
  [
    '无官方价',
    {
      priceAnomalies: {
        'gpt-no-official': [PRICE_ANOMALY_OFFICIAL_UNAVAILABLE],
      },
    },
    ' gpt-no-official ',
  ],
  [
    '无渠道价',
    {
      priceAnomalies: { 'gpt-no-channel': [PRICE_ANOMALY_CHANNEL_UNAVAILABLE] },
    },
    'gpt-no-channel',
  ],
])(
  '已选中的%s模型被自动取消选中且恒禁选',
  async (_, annotationProps, savedModel) => {
    function Harness() {
      const [selected, setSelected] = useState<string[]>([savedModel])
      return (
        <>
          <UpstreamModelSelection
            models={[savedModel]}
            selected={selected}
            existingModels={[savedModel]}
            showChanges={false}
            onChange={setSelected}
            {...annotationProps}
          />
          <output aria-label='picked'>{selected.join(',')}</output>
        </>
      )
    }
    render(<Harness />)
    // 自动取消选中：受控父状态里的标注模型被剔除。
    expect(screen.getByLabelText('picked')).toHaveTextContent('')
    // 不允许手动选中：复选框恒禁选且未勾选（列表渲染用归一化名）。
    const checkbox = screen.getByRole('checkbox', { name: savedModel.trim() })
    expect(checkbox).toHaveAttribute('aria-disabled', 'true')
    expect(checkbox).not.toBeChecked()
  }
)

test('价格标注模型不允许手动勾选', async () => {
  const user = userEvent.setup()
  function Harness() {
    const [selected, setSelected] = useState<string[]>([])
    return (
      <>
        <UpstreamModelSelection
          models={['gpt-healthy', 'gpt-no-official', 'gpt-no-channel']}
          selected={selected}
          existingModels={[]}
          showChanges={false}
          onChange={setSelected}
          priceAnomalies={{
            'gpt-no-official': [PRICE_ANOMALY_OFFICIAL_UNAVAILABLE],
            'gpt-no-channel': [PRICE_ANOMALY_CHANNEL_UNAVAILABLE],
          }}
        />
        <output aria-label='picked'>{selected.join(',')}</output>
      </>
    )
  }
  render(<Harness />)
  for (const model of ['gpt-no-official', 'gpt-no-channel']) {
    const checkbox = screen.getByRole('checkbox', { name: model })
    expect(checkbox).toHaveAttribute('aria-disabled', 'true')
    await user.click(checkbox)
    expect(screen.getByLabelText('picked')).not.toHaveTextContent(model)
  }
  // 健康模型仍可正常勾选。
  await user.click(screen.getByRole('checkbox', { name: 'gpt-healthy' }))
  expect(screen.getByLabelText('picked')).toHaveTextContent('gpt-healthy')
})

test('collectModelAnnotations 只接受两类确认价格标注且忽略替换事实', () => {
  const result = collectModelAnnotations(
    { ' gpt-x ': ['OFFICIAL_PRICE_UNAVAILABLE', 'UNKNOWN_CODE'] },
    { 'gpt-y': 'different', 'gpt-empty': '' }
  )
  expect(isModelAnnotated('gpt-x', result)).toBe(true)
  expect(isModelAnnotated('gpt-y', result)).toBe(false)
  expect(isModelAnnotated('gpt-empty', result)).toBe(false)
  expect(result['gpt-x']).toEqual(['OFFICIAL_PRICE_UNAVAILABLE'])
  expect(selectableModels(['gpt-x', 'gpt-z'], result)).toEqual(['gpt-z'])
})
