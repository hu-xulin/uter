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
  CHANNEL_TYPE_NEW_API,
  CHANNEL_TYPE_UTER_BAILIAN,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_ROUTE,
} from '../../constants'
import { CHANNEL_TYPE_ADVANCED_CUSTOM } from '../advanced-custom'
import { getChannelTypeConfig } from '../channel-type-config'
import { getChannelTypeIcon } from '../channel-utils'

describe('channel type icon keys', () => {
  // `@lobehub/icons` has no "Uter" entry; the keys below must stay registered
  // in `CUSTOM_ICONS` (@/lib/lobe-icon) or every one of these channel types
  // renders the grey single-letter placeholder instead of a logo.
  test.each([
    [CHANNEL_TYPE_ADVANCED_CUSTOM, 'Uter'],
    [CHANNEL_TYPE_NEW_API, 'Uter'],
    [CHANNEL_TYPE_UTER_ROUTE, 'Uter'],
    // 独立品牌渠道：默认 logo 必须是自己的字形，不能复用共享 Uter 标，
    // 也不能沿用 68 曾经指向的 Qwen（阿里通用标）。
    [CHANNEL_TYPE_UTER_CLAUDE, 'UterClaude'],
    [CHANNEL_TYPE_UTER_GPT, 'UterGPT'],
    [CHANNEL_TYPE_UTER_BAILIAN, 'UterBailian'],
  ])('maps channel type %i to %s', (type, iconKey) => {
    expect(getChannelTypeIcon(type)).toBe(iconKey)
    expect(getChannelTypeConfig(type).icon).toBe(iconKey)
  })

  test('falls back to a real provider glyph for unknown types', () => {
    expect(getChannelTypeIcon(999_999)).toBe('OpenAI')
  })
})
