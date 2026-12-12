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
  CHANNEL_SETTING_ID_BASE,
  CHANNEL_SETTING_ID_PREFIX,
  CHANNEL_SETTING_LEGACY_ID_BASE,
  formatChannelSettingId,
  parseChannelSettingId,
} from '../channel-setting-id'

describe('formatChannelSettingId', () => {
  it.each([
    [
      CHANNEL_SETTING_ID_BASE,
      `${CHANNEL_SETTING_ID_PREFIX} ${CHANNEL_SETTING_ID_BASE}`,
    ],
    [2001, 'UD 2001'],
    [9999, 'UD 9999'],
  ])(
    'formats settings id %i as display %s (space between prefix and number)',
    (input, expected) => {
      expect(formatChannelSettingId(input)).toBe(expected)
    }
  )

  it('separates prefix from number with exactly one space', () => {
    expect(formatChannelSettingId(2000)).toBe('UD 2000')
    expect(formatChannelSettingId(2000)).not.toBe('UD2000')
  })

  it.each([0, -1, 1001, 22, 23])(
    'leaves relay/non-positive id %i unprefixed',
    (input) => {
      expect(formatChannelSettingId(input)).toBe(String(input))
    }
  )

  it('leaves legacy nine-digit ids unprefixed (cannot be a compact settings id)', () => {
    expect(formatChannelSettingId(CHANNEL_SETTING_LEGACY_ID_BASE + 2)).toBe(
      String(CHANNEL_SETTING_LEGACY_ID_BASE + 2)
    )
  })
})

describe('parseChannelSettingId', () => {
  it.each([
    ['UD 2000', 2000],
    ['UD2000', 2000],
    ['ud 2001', 2001],
    ['ud2001', 2001],
    ['  UD 9999  ', 9999],
    [2002, 2002],
  ])('parses display id %s to %i (spaced and unspaced)', (input, expected) => {
    expect(parseChannelSettingId(input)).toBe(expected)
  })

  it.each([
    'UD 22',
    'UD22',
    'UD 100000002',
    'UD 1999',
    '2000',
    'garbage',
    '',
    '22',
  ])('rejects out-of-range or malformed id %s', (input) => {
    expect(parseChannelSettingId(input)).toBe(0)
  })
})

describe('format/parse roundtrip', () => {
  it.each([2000, 2001, 5000, 99999999])(
    'roundtrips id %i without loss',
    (id) => {
      expect(parseChannelSettingId(formatChannelSettingId(id))).toBe(id)
    }
  )
})
