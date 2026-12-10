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
import { useTranslation } from 'react-i18next'

import { getCurrencyLabel } from '@/lib/currency'
import { useSystemConfigStore } from '@/stores/system-config-store'

import { DEFAULT_TOKEN_UNIT } from '../constants'
import type { TokenUnit } from '../types'

/**
 * Single source for the price unit caption.
 *
 * The model table prints this in the column header while the pricing card
 * prints it as the cell footnote, so both must derive from the same key and the
 * same currency resolution — otherwise the header and the cells would drift.
 */
export function usePriceUnitCaption(
  tokenUnit: TokenUnit = DEFAULT_TOKEN_UNIT
) {
  const { t } = useTranslation()
  const currency = useSystemConfigStore((state) => state.config.currency)
  const currencyLabel =
    currency.quotaDisplayType === 'TOKENS' ? 'USD' : getCurrencyLabel()
  const unitCaption = t('{{currency}} / {{unit}} tokens', {
    currency: currencyLabel,
    unit: tokenUnit === 'K' ? '1K' : '1M',
  })
  return { currencyLabel, unitCaption }
}
