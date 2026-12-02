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
export interface UterAPIPriceSeed {
  /** Normalized model names sent to the seed endpoint, in selection order. */
  models: string[]
  /** Stable identity for one seed; reordering the same set does not reseed. */
  signature: string
}

/**
 * Build the identity and payload for materializing a Uter.api price preview.
 * Both the create wizard and the edit drawer use this so adding or removing a
 * selected model always reseeds the channel-scoped price rows.
 */
export function prepareUterAPIPriceSeed(
  channelId: number | null | undefined,
  group: string,
  models: string[]
): UterAPIPriceSeed | null {
  if (channelId == null || channelId <= 0) return null
  const trimmedGroup = group.trim()
  if (!trimmedGroup) return null
  const normalized = [
    ...new Set(models.map((model) => String(model).trim()).filter(Boolean)),
  ]
  if (normalized.length === 0) return null
  return {
    models: normalized,
    signature: [channelId, trimmedGroup, ...[...normalized].sort()].join('|'),
  }
}
