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
// ============================================================================
// Channel Settings display ID
// ============================================================================

/**
 * Channel Settings rows live in their own numeric id range so they cannot
 * collide with relay channels in the shared per-channel tables. The UI shows
 * those ids with a "UD" prefix (id 2000 -> "UD2000") so a settings channel and
 * a relay channel are distinguishable when the operator says the number out
 * loud. Mirrors the user-ID "U100000001" convention: the database always keeps
 * the integer id; the prefix is display-only and never an API parameter.
 */

/** First id of the Channel Settings range (mirrors model.ChannelSettingIDBase). */
export const CHANNEL_SETTING_ID_BASE = 2000

/** Legacy upper bound of the compact settings range (mirrors the V5 base). */
export const CHANNEL_SETTING_LEGACY_ID_BASE = 100_000_000

/** Display prefix for Channel Settings ids — single source of truth. */
export const CHANNEL_SETTING_ID_PREFIX = 'UD'

/**
 * Format a channel id for display. Only ids inside the settings range get the
 * prefix; relay ids and non-positive values are returned as-is so an operator
 * never sees "UD 22" for a relay channel. A space separates the prefix from
 * the number ("UD 2000") so it reads as a label rather than one long token.
 */
export function formatChannelSettingId(id: number): string {
  if (!Number.isFinite(id) || id < CHANNEL_SETTING_ID_BASE) return String(id)
  if (id >= CHANNEL_SETTING_LEGACY_ID_BASE) return String(id)
  return `${CHANNEL_SETTING_ID_PREFIX} ${id}`
}

/**
 * Parse a display id ("UD 2000", "UD2000", "ud 2000", "2000") back to the
 * numeric id. Accepts both the spaced and unspaced forms so pasted values from
 * either shape resolve. Returns 0 for anything outside the settings range so a
 * relay id typed by mistake can never be resolved as a settings channel.
 */
export function parseChannelSettingId(value: string | number): number {
  if (typeof value === 'number') {
    return Number.isFinite(value) &&
      value >= CHANNEL_SETTING_ID_BASE &&
      value < CHANNEL_SETTING_LEGACY_ID_BASE
      ? Math.trunc(value)
      : 0
  }
  const trimmed = String(value).trim()
  if (!trimmed) return 0
  const match = /^ud\s*(\d+)$/i.exec(trimmed)
  if (!match) return 0
  const raw = Number(match[1])
  return Number.isFinite(raw) &&
    raw >= CHANNEL_SETTING_ID_BASE &&
    raw < CHANNEL_SETTING_LEGACY_ID_BASE
    ? Math.trunc(raw)
    : 0
}
