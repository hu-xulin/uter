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

import zh from '@/i18n/locales/zh.json'

import { CHANNEL_TYPES as MANAGED_CHANNEL_TYPES } from '../../channels/constants'
import { CHANNEL_TYPE_OPTIONS, CHANNEL_TYPES } from '../constants'
import { CHANNEL_TYPE_CONFIGS } from '../lib/channel-type-config'

const FIVE_UTER_TYPES = [1001, 1002, 1003, 1004, 1005] as const

describe('渠道设置仅暴露五个优特渠道', () => {
  it('用户可见渠道选项恰好是五个优特渠道，顺序固定', () => {
    expect(CHANNEL_TYPE_OPTIONS.map((option) => option.value)).toEqual([
      ...FIVE_UTER_TYPES,
    ])
  })

  it('五个渠道的编号与标签一一对应', () => {
    expect(CHANNEL_TYPES).toEqual({
      1001: 'Uter-API',
      1002: 'Uter-Router',
      1003: 'Uter-Claude',
      1004: 'Uter-GPT',
      1005: 'Uter-Bailian',
    })
    expect(
      Object.keys(CHANNEL_TYPE_CONFIGS)
        .map(Number)
        .sort((a, b) => a - b)
    ).toEqual([...FIVE_UTER_TYPES])
  })

  it('旧编号 64-68 与管理-渠道的类型编号都不再被优特渠道占用', () => {
    const managedTypes = new Set(Object.keys(MANAGED_CHANNEL_TYPES).map(Number))
    for (const legacyType of [64, 65, 66, 67, 68]) {
      expect(managedTypes.has(legacyType)).toBe(false)
      expect(
        CHANNEL_TYPES[legacyType as keyof typeof CHANNEL_TYPES]
      ).toBeUndefined()
      expect(CHANNEL_TYPE_CONFIGS[legacyType]).toBeUndefined()
    }
    for (const type of FIVE_UTER_TYPES) {
      expect(managedTypes.has(type)).toBe(false)
    }
  })

  it('非优特渠道编号不再存在于类型映射、选项和配置中', () => {
    for (const removedType of [
      0, 1, 2, 3, 14, 17, 24, 41, 43, 60, 61, 62, 63,
    ]) {
      expect(
        CHANNEL_TYPES[removedType as keyof typeof CHANNEL_TYPES]
      ).toBeUndefined()
      expect(CHANNEL_TYPE_CONFIGS[removedType]).toBeUndefined()
      expect(
        CHANNEL_TYPE_OPTIONS.some((option) => option.value === removedType)
      ).toBe(false)
    }
  })

  it('中文描述与中文标题使用同一品牌名称', () => {
    expect(zh.translation['Uter-API']).toBe('优特-API')
    expect(
      zh.translation[
        'Uter-API gateway: pick one group per channel and paste its key'
      ]
    ).toContain('优特-API')
    expect(zh.translation['Uter-Claude']).toBe('优特-Claude')
    expect(
      zh.translation[
        'Uter-Claude gateway: pick one group per channel and paste its key'
      ]
    ).toContain('优特-Claude')
  })
})
