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
import type { Channel } from '../types'

export type ChannelPricingVerificationState = 'passed' | 'pending' | 'failed'

const ACTIVE_MODES = new Set(['CHANNEL_SCOPED_ACTIVE', 'GLOBAL_LEGACY', ''])
const PENDING_MODE = 'CHANNEL_SCOPED_PENDING'

/**
 * Read the only authoritative pricing mode from the channel settings string.
 * An unreadable settings block is a verification failure rather than a pass:
 * the editor must not close while the saved state is unknown.
 */
export function channelPricingMode(channel: Channel): string | null {
  try {
    const parsed: unknown = JSON.parse(channel.settings || '{}')
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return null
    }
    const mode = (parsed as { pricing_mode?: unknown }).pricing_mode
    if (mode === undefined) return ''
    return typeof mode === 'string' ? mode : null
  } catch {
    return null
  }
}

export function channelPricingVerificationState(
  channel: Channel
): ChannelPricingVerificationState {
  const mode = channelPricingMode(channel)
  if (mode === PENDING_MODE) return 'pending'
  if (mode !== null && ACTIVE_MODES.has(mode)) return 'passed'
  return 'failed'
}
