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
/**
 * Identity of a Bailian catalog auto-price job. The model set is part of the
 * key because BailianPricingRecords only writes rows for the models supplied
 * at apply time: selecting more models after an earlier apply must re-run it.
 * Order-independent so re-selecting the same set does not re-apply.
 */
export function bailianAutoPriceKey(
  channelId: number,
  models: readonly string[]
): string {
  const unique = [
    ...new Set(models.map((m) => String(m).trim()).filter(Boolean)),
  ]
  return `bailian:${channelId}:${unique.sort().join(',')}`
}
