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
  CHANNEL_TYPE_ALI,
  CHANNEL_TYPE_ADVANCED_CUSTOM,
  CHANNEL_TYPE_OPENAI,
  CHANNEL_TYPE_UTER_API,
  CHANNEL_TYPE_UTER_BAILIAN,
  CHANNEL_TYPE_UTER_CLAUDE,
  CHANNEL_TYPE_UTER_GPT,
  CHANNEL_TYPE_UTER_ROUTE,
  CHANNEL_TYPES,
  CHANNEL_TYPE_OPTIONS,
  isBailianFamilyChannelType,
} from '../../constants'

describe('Uter-Bailian independent channel (1005)', () => {
  test('uses the dedicated number 1005 with the Uter-Bailian label', () => {
    expect(CHANNEL_TYPE_UTER_BAILIAN).toBe(1005)
    expect(CHANNEL_TYPES[CHANNEL_TYPE_UTER_BAILIAN]).toBe('Uter-Bailian')
  })

  test('appears in the channel type options exactly once', () => {
    const matches = CHANNEL_TYPE_OPTIONS.filter(
      (option) => option.value === CHANNEL_TYPE_UTER_BAILIAN
    )
    expect(matches).toHaveLength(1)
    expect(matches[0].label).toBe('Uter-Bailian')
  })

  test('Bailian family includes legacy Ali (17) and the new brand (1005) only', () => {
    expect(isBailianFamilyChannelType(CHANNEL_TYPE_ALI)).toBe(true)
    expect(isBailianFamilyChannelType(CHANNEL_TYPE_UTER_BAILIAN)).toBe(true)
    // Neither the Uter relay family nor unrelated custom types are Bailian.
    expect(isBailianFamilyChannelType(CHANNEL_TYPE_UTER_API)).toBe(false)
    expect(isBailianFamilyChannelType(CHANNEL_TYPE_UTER_ROUTE)).toBe(false)
    expect(isBailianFamilyChannelType(CHANNEL_TYPE_UTER_CLAUDE)).toBe(false)
    expect(isBailianFamilyChannelType(CHANNEL_TYPE_UTER_GPT)).toBe(false)
    expect(isBailianFamilyChannelType(CHANNEL_TYPE_ADVANCED_CUSTOM)).toBe(false)
    expect(isBailianFamilyChannelType(CHANNEL_TYPE_OPENAI)).toBe(false)
  })
})
