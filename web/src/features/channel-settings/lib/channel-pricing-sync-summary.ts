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
import type { ChannelPricingSyncSummary } from '../api'

type PriceChange = ChannelPricingSyncSummary['price_changes'][number]

function priceValueChanged(
  oldValue: number | undefined,
  newValue: number | undefined
): boolean {
  if (oldValue == null && newValue == null) return false
  return oldValue !== newValue
}

// The persisted history records price writes, not only real movements. A
// scheduled refresh can rewrite the same input/output values; those rows must
// not be presented as price changes in the operator-facing sync summary.
export function hasChannelPriceChange(change: PriceChange): boolean {
  return (
    priceValueChanged(change.old_input_usd, change.new_input_usd) ||
    priceValueChanged(change.old_output_usd, change.new_output_usd)
  )
}

export function actualChannelPriceChanges(
  priceChanges: PriceChange[] | undefined
): PriceChange[] {
  return (priceChanges ?? []).filter(hasChannelPriceChange)
}
