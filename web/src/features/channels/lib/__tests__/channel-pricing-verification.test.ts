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
  channelPricingMode,
  channelPricingVerificationState,
} from '../channel-pricing-verification'
import type { Channel } from '../../types'

const channelWithSettings = (settings: string): Channel =>
  ({ settings }) as Channel

describe('channelPricingVerificationState', () => {
  it.each([
    ['{"pricing_mode":"CHANNEL_SCOPED_ACTIVE"}', 'passed'],
    ['{"pricing_mode":"GLOBAL_LEGACY"}', 'passed'],
    ['{}', 'passed'],
    ['{"pricing_mode":"CHANNEL_SCOPED_PENDING"}', 'pending'],
    ['not-json', 'failed'],
    ['{"pricing_mode":"CHANNEL_SCOPED_UNKNOWN"}', 'failed'],
  ])('maps %s to %s', (settings, expected) => {
    expect(channelPricingVerificationState(channelWithSettings(settings))).toBe(
      expected
    )
  })

  it('returns null for an unreadable pricing mode', () => {
    expect(channelPricingMode(channelWithSettings('[]'))).toBeNull()
  })
})
