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

import { getLobeIconNames } from '../lobe-icon'
import { resolveModelProvider } from '../model-provider'

// 每个 provider 规则登记的 icon 必须是图标注册表里真实存在的键，
// 否则用量日志徽标会静默回落首字母占位（getLobeIcon 对未知键返回 fallback）。
describe('provider 图标键可渲染', () => {
  const renderable = new Set(getLobeIconNames())

  // HappyOyster 在 @lobehub/icons 没有独立品牌，运营确认与 happyoyster 系列
  // 共用 HappyHorse 图标；登记不存在的 HappyOyster 会让徽标 logo 丢失。
  it('happyoyster 系列 provider 的图标键可渲染', () => {
    const provider = resolveModelProvider('happyoyster-1.0-adventure')
    expect(provider?.name).toBe('HappyOyster')
    expect(provider?.icon).toBe('HappyHorse')
    expect(renderable.has('HappyHorse')).toBe(true)
  })

  it('happyhorse 系列 provider 的图标键可渲染', () => {
    const provider = resolveModelProvider('happyhorse-1.1-t2v')
    expect(provider?.name).toBe('HappyHorse')
    expect(renderable.has(provider?.icon ?? '')).toBe(true)
  })

  it('所有已登记 provider 的图标键都在注册表内', () => {
    const modelNames = [
      'gpt-4o',
      'claude-3',
      'qwen-max',
      'tongyi-intent-detect-v3',
      'happyhorse-1.1-t2v',
      'happyoyster-1.0-adventure',
      'gemini-2',
      'yi-lightning',
    ]
    for (const name of modelNames) {
      const provider = resolveModelProvider(name)
      if (!provider?.icon) continue
      const base = provider.icon.split('.')[0]
      expect(
        renderable.has(base),
        `${name} 的图标键 ${provider.icon} 不可渲染`
      ).toBe(true)
    }
  })
})
