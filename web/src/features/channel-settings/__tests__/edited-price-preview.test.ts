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
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

import { describe, expect, it } from 'vitest'

const DRAWER = join(
  process.cwd(),
  'src/features/channel-settings/components/drawers/channel-mutate-drawer.tsx'
)

/**
 * 编辑 Uter-API 渠道时，用户在「获取模型」里新勾选的模型只存在于表单，
 * 尚未落库。已落库价格表看不到它们，所以编辑态必须同时渲染只读的目录
 * 预览，并按当前选中的模型集合裁剪，新模型的价格才会出现。
 */
describe('editing Uter-API shows catalog prices for newly selected models', () => {
  const source = readFileSync(DRAWER, 'utf8')

  const contract = (() => {
    const start = source.indexOf('let uterApiPreview: ReactNode = null')
    const end = source.indexOf('const pricingFetchSection = (', start)
    if (start < 0 || end < 0) return ''
    return source.slice(start, end)
  })()

  it('locates the pricing fetch section', () => {
    expect(contract.length).toBeGreaterThan(0)
  })

  it('renders the Uter-API catalog preview in both create and edit modes', () => {
    // 不能再有 `isUterApiTarget && !isEditing` 这类把编辑态排除在外的门控。
    expect(contract).toMatch(/if \(isUterApiTarget\)/)
    expect(contract).not.toMatch(/isUterApiTarget && !isEditing/)
    // 预览节点必须真正进入获取价格区块，而不是算了却被丢弃。
    const section = source.slice(source.indexOf('const pricingFetchSection'))
    expect(
      section.slice(0, section.indexOf('const autoUpdateSection'))
    ).toContain('{uterApiPreview}')
  })

  it('passes the current form selection to the edit-mode catalog preview', () => {
    const editBranch = contract.slice(
      contract.indexOf('isEditing ? ('),
      contract.indexOf(') : (', contract.indexOf('isEditing ? ('))
    )
    expect(editBranch).toContain('models={currentModelsArray}')
  })

  it('uses the edited channel billing group for the edit-mode preview', () => {
    const editBranch = contract.slice(
      contract.indexOf('isEditing ? ('),
      contract.indexOf(') : (', contract.indexOf('isEditing ? ('))
    )
    expect(editBranch).toContain('group={editingBillingGroup}')
  })

  it('keeps the create-mode catalog preview call unchanged', () => {
    // 创建态维持旧行为（整目录预览），不传 models；只新增品牌 type，
    // 让 Uter-Claude / Uter-GPT 读取各自的分组、密钥与价格目录。
    expect(contract).toContain(
      '<UterApiPricePreview\n        group={selectedUterapiGroupKey}\n        channelType={activeUterAPIType ?? undefined}\n        enabled={open}\n      />'
    )
  })
})
